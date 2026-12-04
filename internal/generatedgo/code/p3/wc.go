package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_AesGcmSetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v110 int32
	_ = v110
	var v120 int32
	_ = v120
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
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
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v358 int32
	_ = v358
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v487 int32
	_ = v487
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v530 int32
	_ = v530
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v573 int32
	_ = v573
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v616 int32
	_ = v616
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v659 int32
	_ = v659
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v699 int32
	_ = v699
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v729 int32
	_ = v729
	var v738 int32
	_ = v738
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v794 int32
	_ = v794
	var v803 int32
	_ = v803
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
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
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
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
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v901 int32
	_ = v901
	var v907 int32
	_ = v907
	var v915 int32
	_ = v915
	var v924 int32
	_ = v924
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v948 int32
	_ = v948
	var v954 int32
	_ = v954
	var v962 int32
	_ = v962
	var v971 int32
	_ = v971
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v995 int32
	_ = v995
	var v1001 int32
	_ = v1001
	var v1009 int32
	_ = v1009
	var v1018 int32
	_ = v1018
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1056 int32
	_ = v1056
	var v1065 int32
	_ = v1065
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1089 int32
	_ = v1089
	var v1095 int32
	_ = v1095
	var v1103 int32
	_ = v1103
	var v1112 int32
	_ = v1112
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1129 int32
	_ = v1129
	var v1136 int32
	_ = v1136
	var v1142 int32
	_ = v1142
	var v1150 int32
	_ = v1150
	var v1159 int32
	_ = v1159
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1214 int32
	_ = v1214
	var v1223 int32
	_ = v1223
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1241 int32
	_ = v1241
	var v1262 int32
	_ = v1262
	var v1553 int32
	_ = v1553
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1565 int32
	_ = v1565
	var v1574 int32
	_ = v1574
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = int32(16)
	v10 = v8 - v9
	m.G0 = v10
	v12 = int32(-173)
	v14 = l2 - v9
	if base.Ui32(v9) < base.Ui32(v14) {
		v1574 = v12
	} else {
		if int32(1)<<(uint(v14)%32)&int32(65793) == int32(0) {
			v1574 = v12
		} else {
			if l0 == int32(0) {
				v1574 = v12
			} else {
				if l1 == int32(0) {
					v1574 = v12
				} else {
					v27 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v27
					v29, v29__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(308), v29, v29__h)
					base.Simd_p_v128_store(m, v10, v27, v7, v7__h)
					v46 = int32(-173)
					v47 = int32(16)
					v48 = l2 - v47
					if base.Ui32(v47) < base.Ui32(v48) {
						v1553 = v46
					} else {
						if int32(1)<<(uint(v48)%32)&int32(65793) == int32(0) {
							v1553 = v46
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = int32(0)
							v61 = int32(base.Ui32(l2) >> (uint(int32(2)) % 32))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v61 + int32(6)
							v66 = l0 + int32(248)
							if v10 != 0 {
								v67 = int32(0)
								base.Simd_p_fx0(m, v10, v66)
							} else {
								v71, v71__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v66, int32(0), v71, v71__h)
							}
							v74 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v74
							v77 = base.B2i32(l2 == v74)
							if v77 == v74 {
								base.MemoryCopy(m, l0, l1, l2)
							} else {
							}
							if v61 != 0 {
								if base.Ui32(int32(16)) <= base.Ui32(l2) {
									v84 = v61 & int32(60)
									v88 = l0
									v91 = v84
									for {
										v101 = int32(0)
										base.Simd_p_fx41(m, v88, v29, v29__h)
										v110 = v91 - int32(4)
										if v110 != 0 {
											v88 = v88 + int32(16)
											v91 = v110
											continue
										} else {
											break
										}
										break
									}
									if v61 == v84 {
									} else {
										v120 = v84
										v135 = l0 + v120<<(uint(int32(2))%32)
										v139 = v61 - v120
										for {
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
											v154 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(base.Ui32((v148^base.I32_rotr(v148, int32(16)))&int32(-16711936))>>(uint(v154)%32)) ^ base.I32_rotr(v148, v154)
											v163 = v139 - int32(1)
											if v163 != 0 {
												v135 = v135 + int32(4)
												v139 = v163
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v120 = v27
									v135 = l0 + v120<<(uint(int32(2))%32)
									v139 = v61 - v120
									for {
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
										v154 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(base.Ui32((v148^base.I32_rotr(v148, int32(16)))&int32(-16711936))>>(uint(v154)%32)) ^ base.I32_rotr(v148, v154)
										v163 = v139 - int32(1)
										if v163 != 0 {
											v135 = v135 + int32(4)
											v139 = v163
											continue
										} else {
											break
										}
										break
									}
								}
								if v77 == int32(0) {
									base.MemoryCopy(m, l0, l1, l2)
								} else {
								}
								if base.Ui32(int32(16)) <= base.Ui32(l2) {
									v187 = v61 & int32(60)
									v191 = l0
									v194 = v187
									for {
										v204 = int32(0)
										base.Simd_p_fx41(m, v191, v29, v29__h)
										v213 = v194 - int32(4)
										if v213 != 0 {
											v191 = v191 + int32(16)
											v194 = v213
											continue
										} else {
											break
										}
										break
									}
									if v187 == v61 {
									} else {
										v216 = v187
										v238 = l0 + v216<<(uint(int32(2))%32)
										v242 = v61 - v216
										for {
											v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
											v257 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = int32(base.Ui32((v251^base.I32_rotr(v251, int32(16)))&int32(-16711936))>>(uint(v257)%32)) ^ base.I32_rotr(v251, v257)
											v266 = v242 - int32(1)
											if v266 != 0 {
												v238 = v238 + int32(4)
												v242 = v266
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v216 = int32(0)
									v238 = l0 + v216<<(uint(int32(2))%32)
									v242 = v61 - v216
									for {
										v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
										v257 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = int32(base.Ui32((v251^base.I32_rotr(v251, int32(16)))&int32(-16711936))>>(uint(v257)%32)) ^ base.I32_rotr(v251, v257)
										v266 = v242 - int32(1)
										if v266 != 0 {
											v238 = v238 + int32(4)
											v242 = v266
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								if l2 == v74 {
								} else {
									base.MemoryCopy(m, l0, l1, l2)
								}
							}
							switch l2 - int32(16) {
							case 0:
								v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v287 = int32(15931136)
								v288 = int32(15933184)
								v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v290 = int32(14)
								v292 = int32(1020)
								v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v289)>>(uint(v290)%32))&v292)), 3, 1))))
								v296 = int32(24)
								v300 = int32(15934208)
								v301 = int32(6)
								v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v289)>>(uint(v301)%32))&v292)), 2, 1))))
								v307 = int32(16)
								v310 = int32(255)
								v312 = int32(2)
								v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v289&v310<<(uint(v312)%32))), 1, 1))))
								v316 = int32(8)
								v320 = int32(15932160)
								v321 = int32(22)
								v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v289)>>(uint(v321)%32))&v292)), 0, 1))))
								v327 = v286 ^ v295<<(uint(v296)%32) ^ v306<<(uint(v307)%32) ^ v315<<(uint(v316)%32) ^ v326
								v329 = v327 ^ int32(16777216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v329
								v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v332 = v329 ^ v331
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v332
								v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v335 = v334 ^ v332
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v335
								v337 = v289 ^ v335
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v337
								v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v337)>>(uint(v321)%32))&v292)), 0, 1))))
								v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v337)>>(uint(v301)%32))&v292)), 2, 1))))
								v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v337)>>(uint(v290)%32))&v292)), 3, 1))))
								v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v337&v310<<(uint(v312)%32))), 1, 1))))
								v372 = v327 ^ (v344 | (v350<<(uint(v307)%32) | v358<<(uint(v296)%32) | v367<<(uint(v316)%32)))
								v374 = v372 ^ int32(50331648)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v374
								v376 = v374 ^ v334
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v376
								v378 = v332 ^ v374
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v378
								v380 = v337 ^ v376
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v380
								v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v380)>>(uint(v321)%32))&v292)), 0, 1))))
								v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v380)>>(uint(v301)%32))&v292)), 2, 1))))
								v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v380)>>(uint(v290)%32))&v292)), 3, 1))))
								v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v380&v310<<(uint(v312)%32))), 1, 1))))
								v415 = v372 ^ (v387 | (v393<<(uint(v307)%32) | v401<<(uint(v296)%32) | v410<<(uint(v316)%32)))
								v417 = v415 ^ int32(117440512)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v417
								v419 = v417 ^ v378
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v419
								v421 = v419 ^ v337
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v421
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v419 ^ v376
								v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v421)>>(uint(v321)%32))&v292)), 0, 1))))
								v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v421)>>(uint(v301)%32))&v292)), 2, 1))))
								v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v421)>>(uint(v290)%32))&v292)), 3, 1))))
								v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v421&v310<<(uint(v312)%32))), 1, 1))))
								v458 = v415 ^ (v430 | (v436<<(uint(v307)%32) | v444<<(uint(v296)%32) | v453<<(uint(v316)%32)))
								v460 = v458 ^ int32(251658240)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v460
								v462 = v376 ^ v460
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v462
								v464 = v419 ^ v460
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v464
								v466 = v421 ^ v462
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v466
								v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v466)>>(uint(v321)%32))&v292)), 0, 1))))
								v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v466)>>(uint(v301)%32))&v292)), 2, 1))))
								v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v466)>>(uint(v290)%32))&v292)), 3, 1))))
								v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v466&v310<<(uint(v312)%32))), 1, 1))))
								v501 = v458 ^ (v473 | (v479<<(uint(v307)%32) | v487<<(uint(v296)%32) | v496<<(uint(v316)%32)))
								v503 = v501 ^ int32(520093696)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v503
								v505 = v503 ^ v464
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v505
								v507 = v505 ^ v421
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v507
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v505 ^ v462
								v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v507)>>(uint(v321)%32))&v292)), 0, 1))))
								v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v507)>>(uint(v301)%32))&v292)), 2, 1))))
								v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v507)>>(uint(v290)%32))&v292)), 3, 1))))
								v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v507&v310<<(uint(v312)%32))), 1, 1))))
								v544 = v501 ^ (v516 | (v522<<(uint(v307)%32) | v530<<(uint(v296)%32) | v539<<(uint(v316)%32)))
								v546 = v544 ^ int32(1056964608)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v546
								v548 = v462 ^ v546
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v548
								v550 = v505 ^ v546
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v550
								v552 = v507 ^ v548
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v552
								v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v552)>>(uint(v321)%32))&v292)), 0, 1))))
								v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v552)>>(uint(v301)%32))&v292)), 2, 1))))
								v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v552)>>(uint(v290)%32))&v292)), 3, 1))))
								v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v552&v310<<(uint(v312)%32))), 1, 1))))
								v587 = v544 ^ (v559 | (v565<<(uint(v307)%32) | v573<<(uint(v296)%32) | v582<<(uint(v316)%32)))
								v589 = v587 ^ int32(2130706432)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v589
								v591 = v589 ^ v550
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v591
								v593 = v507 ^ v591
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v593
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v548 ^ v591
								v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v593)>>(uint(v321)%32))&v292)), 0, 1))))
								v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v593)>>(uint(v301)%32))&v292)), 2, 1))))
								v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v593)>>(uint(v290)%32))&v292)), 3, 1))))
								v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v593&v310<<(uint(v312)%32))), 1, 1))))
								v630 = v587 ^ (v602 | (v608<<(uint(v307)%32) | v616<<(uint(v296)%32) | v625<<(uint(v316)%32)))
								v632 = v630 ^ int32(-16777216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v632
								v634 = v548 ^ v632
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v634
								v636 = v591 ^ v632
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v636
								v638 = v593 ^ v634
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v638
								v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v638)>>(uint(v321)%32))&v292)), 0, 1))))
								v651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v638)>>(uint(v301)%32))&v292)), 2, 1))))
								v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v638)>>(uint(v290)%32))&v292)), 3, 1))))
								v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v638&v310<<(uint(v312)%32))), 1, 1))))
								v673 = v630 ^ (v645 | (v651<<(uint(v307)%32) | v659<<(uint(v296)%32) | v668<<(uint(v316)%32)))
								v675 = v673 ^ int32(-469762048)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v675
								v677 = v675 ^ v636
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v677
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v634 ^ v677
								v686 = v593 ^ v677
								v1184 = v686
								v1185 = v686
								v1186 = v634
								v1187 = v677
								v1189 = int32(172)
								v1190 = v673
								v1191 = int32(168)
								v1192 = int32(164)
								v1193 = int32(156)
								v1194 = int32(-771751936)
								v1196 = int32(160)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1193)), 0, 4))) = v1185
								v1200 = int32(15931136)
								v1203 = int32(1020)
								v1206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(6))%32))&v1203)), 3074, 1))))
								v1214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(14))%32))&v1203)), 2051, 1))))
								v1223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+v1185&int32(255)<<(uint(int32(2))%32))), 1, 1))))
								v1232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(22))%32))&v1203)), 1024, 1))))
								v1235 = v1190 ^ (v1206<<(uint(int32(16))%32) | v1214<<(uint(int32(24))%32) | v1223<<(uint(int32(8))%32) | v1232) ^ v1194
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1196)), 0, 4))) = v1235
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1192)), 0, 4))) = v1235 ^ v1187
								v1241 = v1235 ^ v1186
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1191)), 0, 4))) = v1241
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1189)), 0, 4))) = v1184 ^ v1241
							default:
							case 8:
								v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v838 = int32(15931136)
								v839 = int32(15933184)
								v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v841 = int32(14)
								v843 = int32(1020)
								v846 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v840)>>(uint(v841)%32))&v843)), 3, 1))))
								v847 = int32(24)
								v851 = int32(15934208)
								v852 = int32(6)
								v857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v840)>>(uint(v852)%32))&v843)), 2, 1))))
								v858 = int32(16)
								v861 = int32(255)
								v863 = int32(2)
								v866 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v840&v861<<(uint(v863)%32))), 1, 1))))
								v867 = int32(8)
								v871 = int32(15932160)
								v872 = int32(22)
								v877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v840)>>(uint(v872)%32))&v843)), 0, 1))))
								v878 = v837 ^ v846<<(uint(v847)%32) ^ v857<<(uint(v858)%32) ^ v866<<(uint(v867)%32) ^ v877
								v880 = v878 ^ int32(16777216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v880
								v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v883 = v880 ^ v882
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v883
								v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v886 = v885 ^ v883
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v886
								v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v889 = v888 ^ v886
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v889
								v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v892 = v891 ^ v889
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v892
								v894 = v840 ^ v892
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v894
								v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v894)>>(uint(v872)%32))&v843)), 0, 1))))
								v907 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v894)>>(uint(v852)%32))&v843)), 2, 1))))
								v915 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v894)>>(uint(v841)%32))&v843)), 3, 1))))
								v924 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v894&v861<<(uint(v863)%32))), 1, 1))))
								v929 = v878 ^ (v901 | (v907<<(uint(v858)%32) | v915<<(uint(v847)%32) | v924<<(uint(v867)%32)))
								v931 = v929 ^ int32(50331648)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v931
								v933 = v931 ^ v885
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v933
								v935 = v883 ^ v931
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v935
								v937 = v933 ^ v891
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v937
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v933 ^ v889
								v941 = v894 ^ v937
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v941
								v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v941)>>(uint(v872)%32))&v843)), 0, 1))))
								v954 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v941)>>(uint(v852)%32))&v843)), 2, 1))))
								v962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v941)>>(uint(v841)%32))&v843)), 3, 1))))
								v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v941&v861<<(uint(v863)%32))), 1, 1))))
								v976 = v929 ^ (v948 | (v954<<(uint(v858)%32) | v962<<(uint(v847)%32) | v971<<(uint(v867)%32)))
								v978 = v976 ^ int32(117440512)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v978
								v980 = v978 ^ v935
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v980
								v982 = v889 ^ v980
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v982
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v933 ^ v980
								v986 = v894 ^ v982
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v986
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v982 ^ v937
								v995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v986)>>(uint(v872)%32))&v843)), 0, 1))))
								v1001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v986)>>(uint(v852)%32))&v843)), 2, 1))))
								v1009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v986)>>(uint(v841)%32))&v843)), 3, 1))))
								v1018 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v986&v861<<(uint(v863)%32))), 1, 1))))
								v1023 = v976 ^ (v995 | (v1001<<(uint(v858)%32) | v1009<<(uint(v847)%32) | v1018<<(uint(v867)%32)))
								v1025 = v1023 ^ int32(251658240)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v1025
								v1027 = v1025 ^ v891
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v1027
								v1029 = v933 ^ v1025
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v1029
								v1031 = v980 ^ v1025
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v1031
								v1033 = v986 ^ v1027
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v1033
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v982 ^ v1029
								v1042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v1033)>>(uint(v872)%32))&v843)), 0, 1))))
								v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v1033)>>(uint(v852)%32))&v843)), 2, 1))))
								v1056 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v1033)>>(uint(v841)%32))&v843)), 3, 1))))
								v1065 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v1033&v861<<(uint(v863)%32))), 1, 1))))
								v1070 = v1023 ^ (v1042 | (v1048<<(uint(v858)%32) | v1056<<(uint(v847)%32) | v1065<<(uint(v867)%32)))
								v1072 = v1070 ^ int32(520093696)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v1072
								v1074 = v1031 ^ v1072
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v1074
								v1076 = v894 ^ v1074
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v1076
								v1078 = v982 ^ v1074
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v1078
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v1074 ^ v1029
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v1078 ^ v1027
								v1089 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v1076)>>(uint(v872)%32))&v843)), 0, 1))))
								v1095 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v1076)>>(uint(v852)%32))&v843)), 2, 1))))
								v1103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v1076)>>(uint(v841)%32))&v843)), 3, 1))))
								v1112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v1076&v861<<(uint(v863)%32))), 1, 1))))
								v1117 = v1070 ^ (v1089 | (v1095<<(uint(v858)%32) | v1103<<(uint(v847)%32) | v1112<<(uint(v867)%32)))
								v1119 = v1117 ^ int32(1056964608)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v1119
								v1121 = v1119 ^ v1029
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v1121
								v1123 = v1119 ^ v1074
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v1123
								v1125 = v1121 ^ v1027
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v1125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v1121 ^ v1078
								v1129 = v1076 ^ v1125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v1129
								v1136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v1129)>>(uint(v872)%32))&v843)), 0, 1))))
								v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v1129)>>(uint(v852)%32))&v843)), 2, 1))))
								v1150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v1129)>>(uint(v841)%32))&v843)), 3, 1))))
								v1159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v1129&v861<<(uint(v863)%32))), 1, 1))))
								v1164 = v1117 ^ (v1136 | (v1142<<(uint(v858)%32) | v1150<<(uint(v847)%32) | v1159<<(uint(v867)%32)))
								v1166 = v1164 ^ int32(2130706432)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v1166
								v1168 = v1166 ^ v1123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v1168
								v1170 = v1168 ^ v1078
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v1170
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v1121 ^ v1168
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v1170 ^ v1125
								v1184 = v1170
								v1185 = v1170 ^ v1076
								v1186 = v1121
								v1187 = v1168
								v1189 = int32(204)
								v1190 = v1164
								v1191 = int32(200)
								v1192 = int32(196)
								v1193 = int32(188)
								v1194 = int32(-16777216)
								v1196 = int32(192)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1193)), 0, 4))) = v1185
								v1200 = int32(15931136)
								v1203 = int32(1020)
								v1206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(6))%32))&v1203)), 3074, 1))))
								v1214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(14))%32))&v1203)), 2051, 1))))
								v1223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+v1185&int32(255)<<(uint(int32(2))%32))), 1, 1))))
								v1232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(22))%32))&v1203)), 1024, 1))))
								v1235 = v1190 ^ (v1206<<(uint(int32(16))%32) | v1214<<(uint(int32(24))%32) | v1223<<(uint(int32(8))%32) | v1232) ^ v1194
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1196)), 0, 4))) = v1235
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1192)), 0, 4))) = v1235 ^ v1187
								v1241 = v1235 ^ v1186
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1191)), 0, 4))) = v1241
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1189)), 0, 4))) = v1184 ^ v1241
							case 16:
								v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v692 = v689
								v693 = int32(-192)
								v699 = int32(15935232)
								for {
									v707 = l0 + v693
									v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4)))
									v711 = int32(15931136)
									v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(220))), 0, 4)))
									v717 = int32(1020)
									v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+int32(base.Ui32(v714)>>(uint(int32(14))%32))&v717)), 2051, 1))))
									v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+int32(base.Ui32(v714)>>(uint(int32(6))%32))&v717)), 3074, 1))))
									v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+v714&int32(255)<<(uint(int32(2))%32))), 1, 1))))
									v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+int32(base.Ui32(v714)>>(uint(int32(22))%32))&v717)), 1024, 1))))
									v749 = v710 ^ (v720<<(uint(int32(24))%32) ^ v692 ^ v729<<(uint(int32(16))%32) ^ v738<<(uint(int32(8))%32) ^ v747)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(224))), 0, 4))) = v749
									v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(196))), 0, 4)))
									v756 = v755 ^ v749
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(228))), 0, 4))) = v756
									v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(200))), 0, 4)))
									v763 = v762 ^ v756
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(232))), 0, 4))) = v763
									v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(204))), 0, 4)))
									v770 = v769 ^ v763
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(236))), 0, 4))) = v770
									if v693 == int32(0) {
										break
									} else {
										v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(208))), 0, 4)))
										v779 = int32(15931136)
										v782 = int32(1020)
										v785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+int32(base.Ui32(v770)>>(uint(int32(22))%32))&v782)), 2051, 1))))
										v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+int32(base.Ui32(v770)>>(uint(int32(14))%32))&v782)), 3074, 1))))
										v803 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+int32(base.Ui32(v770)>>(uint(int32(6))%32))&v782)), 1, 1))))
										v812 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+v770&int32(255)<<(uint(int32(2))%32))), 1024, 1))))
										v813 = v778 ^ v785<<(uint(int32(24))%32) ^ v794<<(uint(int32(16))%32) ^ v803<<(uint(int32(8))%32) ^ v812
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(240))), 0, 4))) = v813
										v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(212))), 0, 4)))
										v820 = v819 ^ v813
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(244))), 0, 4))) = v820
										v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(216))), 0, 4)))
										v827 = v826 ^ v820
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(248))), 0, 4))) = v827
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(252))), 0, 4))) = v714 ^ v827
										v692 = v749
										v693 = v693 + int32(32)
										v699 = v699 + int32(4)
										continue
									}
									break
								}
							}
							v1262 = base.AtomicFence(m)
							v1553 = int32(0)
						}
					}
					if v1553 != 0 {
						v1574 = v1553
					} else {
						v1560 = int32(-226)
						v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
						if base.Ui32(int32(15)) < base.Ui32(v1561) {
							v1574 = v1560
						} else {
							v1565 = int32(base.Ui32(v1561) >> (uint(int32(1)) % 32))
							if v1565 == int32(0) {
								v1574 = v1560
							} else {
								F_AesEncrypt_C(m, l0, v10, l0+int32(292), v1565, int32(18998072))
								mBase = m.M
								v1574 = int32(0)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v1574
}
func F_wc_BufferKeyDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	v10, v10__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = int32(-173)
	if l0 == int32(0) {
		v266 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return v266
L2:
	;
	if l1 == int32(0) {
		v266 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 == int32(0) {
		v266 = v16
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v23 == int32(0) {
		v266 = v16
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(-132)
	v28 = l0 + int32(104)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v31 = l0 + int32(20)
	v32 = int32(0)
	v38 = int32(-173)
	if v28 == v32 {
		v152 = v38
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v152 != 0 {
		v266 = v26
		goto L1
	} else {
		goto L28
	}
L7:
	;
	goto L6
L8:
	;
	if v28 == int32(0) {
		v152 = v38
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v31 == int32(0) {
		v152 = v38
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v29 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v141
	v152 = int32(0)
	goto L7
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v47 == int32(0) {
		v152 = v38
		goto L7
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if v29&int32(1) != 0 {
		v152 = v38
		goto L7
	} else {
		goto L18
	}
L15:
	;
	v50 = int32(-154)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v53 = v51 - int32(48)
	if base.Ui32(int32(54)) < base.Ui32(v53&int32(255)) {
		v152 = v50
		goto L7
	} else {
		goto L16
	}
L16:
	;
	if int64(1)<<(uint(base.I64_extend_i32_u(v53))%64)&int64(562949945162752) != int64(0) {
		v152 = v50
		goto L7
	} else {
		goto L17
	}
L17:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53&int32(255)+int32(15943200))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v69)
	v141 = int32(1)
	goto L11
L18:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if base.Ui32(v75) < base.Ui32(int32(base.Ui32(v29)>>(uint(int32(1))%32))) {
		v152 = int32(-132)
		goto L7
	} else {
		goto L19
	}
L19:
	;
	if v29 == int32(0) {
		v141 = v32
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v81 = v28
	v82 = v29
	v86 = v32
	goto L21
L21:
	;
	v91 = int32(-154)
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v94 = v92 - int32(48)
	v96 = v94 & int32(255)
	if base.Ui32(int32(54)) < base.Ui32(v96) {
		v152 = v91
		goto L7
	} else {
		goto L23
	}
L22:
	;
	v141 = v133
	goto L11
L23:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(1))), 0, 1))))
	v103 = v101 - int32(48)
	v105 = v103 & int32(255)
	if base.Ui32(int32(54)) < base.Ui32(v105) {
		v152 = v91
		goto L7
	} else {
		goto L24
	}
L24:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949945162752))>>(uint(base.I64_extend_i32_u(v94))%64)))&int32(1) != 0 {
		v152 = v91
		goto L7
	} else {
		goto L25
	}
L25:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949945162752))>>(uint(base.I64_extend_i32_u(v103))%64)))&int32(1) != 0 {
		v152 = v91
		goto L7
	} else {
		goto L26
	}
L26:
	;
	v121 = int32(15943200)
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v96)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v105)), 0, 1))))
	v128 = v123<<(uint(int32(4))%32) | v127
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v86)), 0, 1))) = uint8(v128)
	v130 = int32(2)
	v133 = v86 + int32(1)
	v135 = v82 - v130
	if v135 != 0 {
		v81 = v81 + v130
		v82 = v135
		v86 = v133
		goto L21
	} else {
		goto L27
	}
L27:
	;
	goto L22
L28:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if base.Ui32(v158) < base.Ui32(int32(8)) {
		v266 = v26
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v161, v161__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(16), v161, v161__h)
	v164 = int32(0)
	base.Simd_p_v128_store(m, v14, v164, v10, v10__h)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v172 = F_wc_PBKDF1_ex(m, v14, v168, v164, v164, l3, l4, v28, int32(8), int32(1), l5, v164)
	mBase = m.M
	goto L30
L30:
	;
	if v172 != 0 {
		v266 = v172
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v174 == int32(8) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v179 = m.G0
	v181 = v179 - int32(144)
	m.G0 = v181
	v183 = int32(-173)
	if l1 == int32(0) {
		v193 = v183
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v198 = v174
	v199 = int32(0)
	goto L34
L34:
	;
	if v198 == int32(7) {
		goto L41
	} else {
		goto L42
	}
L35:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v198 = v197
	v199 = v193
	goto L34
L36:
	;
	m.G0 = v181 + int32(144)
	goto L35
L37:
	;
	if l1 == int32(0) {
		v193 = v183
		goto L36
	} else {
		goto L38
	}
L38:
	;
	if v14 == int32(0) {
		v193 = v183
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v191 = F_wc_Des_SetKey(m, v181, v14, v28, int32(1))
	mBase = m.M
	if v191 != 0 {
		v193 = v191
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v192 = F_wc_Des_CbcDecrypt(m, v181, l1, l1, l2)
	mBase = m.M
	v193 = v192
	goto L36
L41:
	;
	v202 = int32(0)
	v204 = m.G0
	v206 = v204 - int32(416)
	m.G0 = v206
	v210 = F_wc_Des3Init(m, v206, v202, int32(-2))
	mBase = m.M
	if v210 == v202 {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v224 = v199
	v225 = v198
	goto L43
L43:
	;
	if v225 == int32(2) {
		goto L51
	} else {
		goto L52
	}
L44:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v224 = v219
	v225 = v223
	goto L43
L45:
	;
	v214 = F_wc_Des3_SetKey(m, v206, v14, v28, int32(1))
	mBase = m.M
	if v214 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v219 = v210
	goto L47
L47:
	;
	m.G0 = v206 + int32(416)
	goto L44
L48:
	;
	v217 = F_wc_Des3_CbcDecrypt(m, v206, l1, l1, l2)
	mBase = m.M
	v218 = v217
	goto L50
L49:
	;
	v218 = v214
	goto L50
L50:
	;
	v219 = v218
	goto L47
L51:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v231 = m.G0
	v233 = v231 - int32(336)
	m.G0 = v233
	v235 = int32(-173)
	if l1 == int32(0) {
		v254 = v235
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v258 = v224
	goto L53
L53:
	;
	v259 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v14, int32(16), v10, v10__h)
	base.Simd_p_v128_store(m, v14, int32(0), v10, v10__h)
	v264 = base.AtomicFence(m)
	v266 = v258
	goto L1
L54:
	;
	v258 = v254
	goto L53
L55:
	;
	m.G0 = v233 + int32(336)
	goto L54
L56:
	;
	if l1 == int32(0) {
		v254 = v235
		goto L55
	} else {
		goto L57
	}
L57:
	;
	if v14 == int32(0) {
		v254 = v235
		goto L55
	} else {
		goto L58
	}
L58:
	;
	if v28 == int32(0) {
		v254 = v235
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v246 = F_wc_AesInit(m, v233, int32(0), int32(-2))
	mBase = m.M
	if v246 != 0 {
		v254 = v246
		goto L55
	} else {
		goto L60
	}
L60:
	;
	v248 = F_wc_AesSetKey(m, v233, v14, v228, v28, int32(1))
	mBase = m.M
	if v248 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v251 = F_wc_AesCbcDecrypt(m, v233, l1, l1, l2)
	mBase = m.M
	v252 = v251
	goto L63
L62:
	;
	v252 = v248
	goto L63
L63:
	;
	F_wc_AesFree(m, v233)
	mBase = m.M
	v254 = v252
	goto L55
}
func F_wc_BufferKeyEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v125 int64
	_ = v125
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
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
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	v10 = m.G0
	v12 = v10 - int32(448)
	m.G0 = v12
	v14 = int32(-173)
	if l0 == int32(0) {
		v221 = v14
	} else {
		if l1 == int32(0) {
			v221 = v14
		} else {
			if l3 == int32(0) {
				v221 = v14
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v21 == int32(0) {
					v221 = v14
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if base.Ui32(v24) < base.Ui32(int32(8)) {
						v221 = v14
					} else {
						v27, v27__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v12, int32(16), v27, v27__h)
						v31 = int32(0)
						base.Simd_p_v128_store(m, v12, v31, v27, v27__h)
						v34 = l0 + int32(104)
						v40 = F_wc_PBKDF1_ex(m, v12, v21, v31, v31, l3, l4, v34, int32(8), int32(1), l5, v31)
						mBase = m.M
						if v40 != 0 {
							v221 = v40
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v42 == int32(8) {
								v46 = v12 + int32(32)
								v47 = int32(0)
								if v46 == v47 {
									if v46 == int32(0) {
									} else {
										v56 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v56
									}
								} else {
									if v34 == int32(0) {
										if v46 == int32(0) {
										} else {
											v56 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v56
										}
									} else {
										v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
										v56 = v53
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v56
									}
								}
								F_DesSetKey(m, v12, v47, v12+int32(48))
								mBase = m.M
								v67 = F_wc_Des_CbcEncrypt(m, v12+int32(32), l1, l1, l2)
								mBase = m.M
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v70 = v69
								v71 = v67
							} else {
								v70 = v42
								v71 = int32(0)
							}
							if v70 == int32(7) {
								v75 = v12 + int32(32)
								v76 = int32(0)
								if v75 == v76 {
									v83 = int32(-173)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 400, 4))) = v76
									v83 = int32(0)
								}
								if v83 == int32(0) {
									v87 = v12 + int32(32)
									v88 = int32(0)
									v90 = int32(-173)
									if v87 == v88 {
										v130 = v90
									} else {
										if v12 == int32(0) {
											v130 = v90
										} else {
											v97 = int32(0)
											base.MemoryFill(m, v87, v97, int32(128))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 392, 4))) = v97
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 384, 4))) = v97
											F_DesSetKey(m, v12+v97, v88, v87)
											mBase = m.M
											F_DesSetKey(m, v12+int32(8), int32(1), v12+int32(160))
											mBase = m.M
											F_DesSetKey(m, v12+int32(16), v88, v12+int32(288))
											mBase = m.M
											if v34 != 0 {
												v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
												v127 = v125
											} else {
												v127 = int64(0)
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 384, 8))) = v127
											v130 = int32(0)
										}
									}
									if v130 == int32(0) {
										v135 = F_wc_Des3_CbcEncrypt(m, v12+int32(32), l1, l1, l2)
										mBase = m.M
										v136 = v135
									} else {
										v136 = v130
									}
									v137 = v136
								} else {
									v137 = v83
								}
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v139 = v137
								v140 = v138
							} else {
								v139 = v71
								v140 = v70
							}
							if v140 != int32(2) {
								v209 = v139
							} else {
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v145 = v12 + int32(32)
								v146 = int32(0)
								if v145 == v146 {
									v156 = int32(-173)
								} else {
									v151 = int32(0)
									base.MemoryFill(m, v145, v151, int32(332))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 332, 4))) = v146
									v156 = v151
								}
								if v156 != 0 {
									v209 = v156
								} else {
									v158 = v12 + int32(32)
									v159 = int32(0)
									v161 = int32(-173)
									if v158 == v159 {
										v167 = v161
									} else {
										if base.Ui32(int32(240)) < base.Ui32(v143) {
											v167 = v161
										} else {
											v166 = F_wc_AesSetKeyLocal(m, v158, v12, v143, v34, v159)
											mBase = m.M
											v167 = v166
										}
									}
									if v167 == int32(0) {
										v172 = F_wc_AesCbcEncrypt(m, v12+int32(32), l1, l1, l2)
										mBase = m.M
										v173 = v172
									} else {
										v173 = v167
									}
									v175 = v12 + int32(32)
									if v175 != 0 {
										v178 = base.AtomicFence(m)
										v180 = v175 & int32(3)
										if v180 == int32(0) {
											base.MemoryFill(m, v175, int32(0), int32(336))
										} else {
											v187 = int32(4) - v180
											if v187 != 0 {
												base.MemoryFill(m, v175, int32(0), v187)
											} else {
											}
											v190 = v175 + v187
											v191 = int32(0)
											base.MemoryFill(m, v190, v191, int32(332))
											if v180 == v191 {
											} else {
												if v180 == int32(0) {
												} else {
													base.MemoryFill(m, v190+int32(332), int32(0), v180)
												}
											}
										}
										v204 = base.AtomicFence(m)
									} else {
									}
									v209 = v173
								}
							}
							v210 = base.AtomicFence(m)
							v211, v211__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v12, int32(16), v211, v211__h)
							base.Simd_p_v128_store(m, v12, int32(0), v211, v211__h)
							v217 = base.AtomicFence(m)
							v221 = v209
						}
					}
				}
			}
		}
	}
	m.G0 = v12 + int32(448)
	return v221
}
func F_wc_ChaCha20Poly1305_Decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	v11 = m.G0
	v13 = v11 - int32(176)
	m.G0 = v13
	v15 = int32(-173)
	if l0 == int32(0) {
		v297 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(176)
	return v297
L2:
	;
	if l1 == int32(0) {
		v297 = v15
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = int32(0)
	if base.B2i32(l4 == v20)&base.B2i32(l5 != v20) != 0 {
		v297 = v15
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l6 == int32(0) {
		v297 = v15
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l7 == int32(0) {
		v297 = v15
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v29, v29__h = 0x0, 0x0
	v30 = int32(0)
	base.Simd_p_v128_store(m, v13, v30, v29, v29__h)
	v33 = v13 + int32(16)
	v38 = m.G0
	v40 = v38 - int32(32)
	m.G0 = v40
	v42 = int32(-173)
	if v33 == v30 {
		v82 = v42
		goto L11
	} else {
		goto L12
	}
L7:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v272) {
		goto L87
	} else {
		goto L88
	}
L8:
	;
	v297 = int32(0)
	goto L1
L9:
	;
	v220 = base.AtomicFence(m)
	if l7&int32(3) == int32(0) {
		v272 = l5
		v273 = l7
		goto L7
	} else {
		goto L73
	}
L10:
	;
	if v82 != 0 {
		v219 = v82
		goto L9
	} else {
		goto L21
	}
L11:
	;
	m.G0 = v40 + int32(32)
	goto L10
L12:
	;
	if l0 == int32(0) {
		v82 = v42
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if l1 == int32(0) {
		v82 = v42
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v49 = int32(0)
	base.MemoryFill(m, v33, v49, int32(160))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 157, 1))) = uint8(int32(0))
	v55, v55__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v40, int32(16), v55, v55__h)
	base.Simd_p_v128_store(m, v40, v49, v29, v29__h)
	v61 = F_wc_Chacha_SetKey(m, v33, l0, int32(32))
	mBase = m.M
	if v61 != 0 {
		v75 = v61
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v76 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v40, int32(16), v29, v29__h)
	base.Simd_p_v128_store(m, v40, int32(0), v29, v29__h)
	v81 = base.AtomicFence(m)
	v82 = v75
	goto L11
L16:
	;
	v63 = F_wc_Chacha_SetIV(m, v33, l1, int32(0))
	mBase = m.M
	if v63 != 0 {
		v75 = v63
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v65 = F_wc_Chacha_Process(m, v33, v40, v40, int32(32))
	mBase = m.M
	if v65 != 0 {
		v75 = v65
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v69 = F_wc_Poly1305SetKey(m, v13+int32(84), v40, int32(32))
	mBase = m.M
	if v69 != 0 {
		v75 = v69
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v71 = F_wc_Chacha_SetIV(m, v33, l1, int32(1))
	mBase = m.M
	if v71 != 0 {
		v75 = v71
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v72 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 156, 1))) = uint8(v72)
	v75 = int32(0)
	goto L15
L21:
	;
	if l2 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 1))))
	v90 = int32(1)
	if base.Ui32(v90) < base.Ui32((v89-v90)&int32(255)) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	if l3 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v219 = int32(-173)
	goto L9
L25:
	;
	v219 = int32(-192)
	goto L9
L26:
	;
	goto L27
L27:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4)))
	if base.Ui32(v97^int32(-1)) < base.Ui32(l3) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v219 = int32(-274)
	goto L9
L29:
	;
	goto L30
L30:
	;
	if l2 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v116 = v13 + int32(16)
	v118 = int32(-173)
	if v116 == int32(0) {
		v168 = v118
		goto L36
	} else {
		goto L37
	}
L32:
	;
	if l3 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v108 = F_wc_Poly1305Update(m, v13+int32(84), l2, l3)
	mBase = m.M
	if v108 != 0 {
		v219 = v108
		goto L9
	} else {
		goto L34
	}
L34:
	;
	v109 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 1))) = uint8(v109)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = v111 + l3
	goto L31
L35:
	;
	if v170 != 0 {
		v219 = v170
		goto L9
	} else {
		goto L58
	}
L36:
	;
	v170 = v168
	goto L35
L37:
	;
	if l4 == int32(0) {
		v168 = v118
		goto L36
	} else {
		goto L38
	}
L38:
	;
	if l7 == int32(0) {
		v168 = v118
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 156, 1))))
	if base.Ui32(int32(2)) < base.Ui32((v125-int32(1))&int32(255)) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v170 = int32(-192)
	goto L35
L41:
	;
	goto L42
L42:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 152, 4)))
	if base.Ui32(v133^int32(-1)) < base.Ui32(l5) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v170 = int32(-274)
	goto L35
L44:
	;
	goto L45
L45:
	;
	if v125&int32(255) != int32(2) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 157, 1))))
	if v151&int32(1) != 0 {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v142 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 156, 1))) = uint8(v142)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 148, 4)))
	v147 = F_wc_Poly1305_Pad(m, v13+int32(84), v146)
	mBase = m.M
	v148 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 156, 1))) = uint8(v148)
	if v147 != 0 {
		v168 = v147
		goto L36
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	if v163 != 0 {
		v168 = v163
		goto L36
	} else {
		goto L57
	}
L52:
	;
	v154 = F_wc_Chacha_Process(m, v116, l7, l4, l5)
	mBase = m.M
	if v154 != 0 {
		v168 = v154
		goto L36
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v160 = F_wc_Poly1305Update(m, v13+int32(84), l4, l5)
	mBase = m.M
	if v160 != 0 {
		v168 = v160
		goto L36
	} else {
		goto L56
	}
L55:
	;
	v157 = F_wc_Poly1305Update(m, v13+int32(84), l7, l5)
	mBase = m.M
	v163 = v157
	goto L51
L56:
	;
	v161 = F_wc_Chacha_Process(m, v116, l7, l4, l5)
	mBase = m.M
	v163 = v161
	goto L51
L57:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 152, 4))) = v164 + l5
	v168 = int32(0)
	goto L36
L58:
	;
	v172 = v13 + int32(16)
	v175 = int32(-173)
	if v172 == int32(0) {
		v208 = v175
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v208 != 0 {
		v219 = v208
		goto L9
	} else {
		goto L71
	}
L60:
	;
	goto L59
L61:
	;
	if v13 == int32(0) {
		v208 = v175
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 156, 1))))
	if v181&int32(254) != int32(2) {
		v208 = int32(-192)
		goto L60
	} else {
		goto L63
	}
L63:
	;
	if v181 == int32(2) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v203 = base.AtomicFence(m)
	base.MemoryFill(m, v172, int32(0), int32(160))
	v207 = base.AtomicFence(m)
	v208 = v201
	goto L60
L65:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 148, 4)))
	v191 = F_wc_Poly1305_Pad(m, v13+int32(84), v190)
	mBase = m.M
	if v191 != 0 {
		v201 = v191
		goto L64
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v194 = v13 + int32(84)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 152, 4)))
	v196 = F_wc_Poly1305_Pad(m, v194, v195)
	mBase = m.M
	if v196 != 0 {
		v201 = v196
		goto L64
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 148, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 152, 4)))
	v199 = F_wc_Poly1305_EncodeSizes(m, v194, v197, v198)
	mBase = m.M
	if v199 != 0 {
		v201 = v199
		goto L64
	} else {
		goto L70
	}
L70:
	;
	v200 = F_wc_Poly1305Final(m, v194, v13)
	mBase = m.M
	v201 = v200
	goto L64
L71:
	;
	v210 = int32(0)
	v211, v211__h = base.Simd_p_v128_load(m, v13, v210)
	v213, v213__h = base.Simd_p_v128_load(m, l6, v210)
	__sv1, __sv1__h = base.Simd_p_i8x16_ne(v211, v211__h, v213, v213__h)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) == v210 {
		goto L8
	} else {
		goto L72
	}
L72:
	;
	v219 = int32(-213)
	goto L9
L73:
	;
	if l5 == int32(0) {
		v297 = v219
		goto L1
	} else {
		goto L74
	}
L74:
	;
	v227 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 1))) = uint8(v227)
	v229 = int32(1)
	v230 = l5 - v229
	v232 = l7 + v229
	if v232&int32(3) == v227 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v272 = v230
	v273 = v232
	goto L7
L76:
	;
	goto L77
L77:
	;
	if v230 == int32(0) {
		v297 = v219
		goto L1
	} else {
		goto L78
	}
L78:
	;
	v239 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 1, 1))) = uint8(v239)
	v241 = int32(2)
	v242 = l5 - v241
	v244 = l7 + v241
	if v244&int32(3) == v239 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v272 = v242
	v273 = v244
	goto L7
L80:
	;
	goto L81
L81:
	;
	if v242 == int32(0) {
		v297 = v219
		goto L1
	} else {
		goto L82
	}
L82:
	;
	v251 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 2, 1))) = uint8(v251)
	v253 = int32(3)
	v254 = l5 - v253
	v256 = l7 + v253
	if v256&v253 == v251 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v272 = v254
	v273 = v256
	goto L7
L84:
	;
	goto L85
L85:
	;
	if v254 == int32(0) {
		v297 = v219
		goto L1
	} else {
		goto L86
	}
L86:
	;
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 3, 1))) = uint8(v263)
	v265 = int32(4)
	v272 = l5 - v265
	v273 = l7 + v265
	goto L7
L87:
	;
	v277 = v272 & int32(-4)
	if v277 != 0 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v284 = v272
	v285 = v273
	goto L89
L89:
	;
	if v284 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	base.MemoryFill(m, v273, int32(0), v277)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v284 = v272 & int32(3)
	v285 = v277 + v273
	goto L89
L93:
	;
	v292 = base.AtomicFence(m)
	v297 = v219
	goto L1
L94:
	;
	if v284 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	base.MemoryFill(m, v285, int32(0), v284)
	goto L93
}
func F_wc_ChaCha20Poly1305_Encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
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
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	v11 = m.G0
	v13 = v11 - int32(160)
	m.G0 = v13
	v15 = int32(-173)
	if l0 == int32(0) {
		v202 = v15
	} else {
		if l1 == int32(0) {
			v202 = v15
		} else {
			v20 = int32(0)
			if base.B2i32(l4 == v20)&base.B2i32(l5 != v20) != 0 {
				v202 = v15
			} else {
				if l6 == int32(0) {
					v202 = v15
				} else {
					if l7 == int32(0) {
						v202 = v15
					} else {
						v32, v32__h = 0x0, 0x0
						v33 = m.G0
						v35 = v33 - int32(32)
						m.G0 = v35
						v37 = int32(-173)
						if v13 == int32(0) {
							v77 = v37
						} else {
							if l0 == int32(0) {
								v77 = v37
							} else {
								if l1 == int32(0) {
									v77 = v37
								} else {
									v44 = int32(0)
									base.MemoryFill(m, v13, v44, int32(160))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))) = uint8(int32(1))
									v50, v50__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v35, int32(16), v50, v50__h)
									base.Simd_p_v128_store(m, v35, v44, v32, v32__h)
									v56 = F_wc_Chacha_SetKey(m, v13, l0, int32(32))
									mBase = m.M
									if v56 != 0 {
										v70 = v56
									} else {
										v58 = F_wc_Chacha_SetIV(m, v13, l1, int32(0))
										mBase = m.M
										if v58 != 0 {
											v70 = v58
										} else {
											v60 = F_wc_Chacha_Process(m, v13, v35, v35, int32(32))
											mBase = m.M
											if v60 != 0 {
												v70 = v60
											} else {
												v64 = F_wc_Poly1305SetKey(m, v13+int32(68), v35, int32(32))
												mBase = m.M
												if v64 != 0 {
													v70 = v64
												} else {
													v66 = F_wc_Chacha_SetIV(m, v13, l1, int32(1))
													mBase = m.M
													if v66 != 0 {
														v70 = v66
													} else {
														v67 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v67)
														v70 = int32(0)
													}
												}
											}
										}
									}
									v71 = base.AtomicFence(m)
									base.Simd_p_v128_store(m, v35, int32(16), v32, v32__h)
									base.Simd_p_v128_store(m, v35, int32(0), v32, v32__h)
									v76 = base.AtomicFence(m)
									v77 = v70
								}
							}
						}
						m.G0 = v35 + int32(32)
						if v77 != 0 {
							v202 = v77
						} else {
							if l2 == int32(0) {
								if l3 != 0 {
									v202 = int32(-173)
								} else {
									v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
									v86 = int32(1)
									if base.Ui32(v86) < base.Ui32((v85-v86)&int32(255)) {
										v202 = int32(-192)
									} else {
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
										if base.Ui32(v93^int32(-1)) < base.Ui32(l3) {
											v202 = int32(-274)
										} else {
											if l2 == int32(0) {
												v112 = int32(-173)
												if v13 == int32(0) {
													v162 = v112
													v164 = v162
												} else {
													if l4 == int32(0) {
														v162 = v112
														v164 = v162
													} else {
														if l6 == int32(0) {
															v162 = v112
															v164 = v162
														} else {
															v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
															if base.Ui32(int32(2)) < base.Ui32((v119-int32(1))&int32(255)) {
																v164 = int32(-192)
															} else {
																v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																if base.Ui32(v127^int32(-1)) < base.Ui32(l5) {
																	v164 = int32(-274)
																} else {
																	if v119&int32(255) != int32(2) {
																		v136 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v136)
																		v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																		if v145&int32(1) != 0 {
																			v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																			mBase = m.M
																			if v148 != 0 {
																				v162 = v148
																			} else {
																				v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																				mBase = m.M
																				v157 = v151
																				if v157 != 0 {
																					v162 = v157
																				} else {
																					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																					v162 = int32(0)
																				}
																			}
																		} else {
																			v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																			mBase = m.M
																			if v154 != 0 {
																				v162 = v154
																			} else {
																				v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																				mBase = m.M
																				v157 = v155
																				if v157 != 0 {
																					v162 = v157
																				} else {
																					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																					v162 = int32(0)
																				}
																			}
																		}
																	} else {
																		v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																		v141 = F_wc_Poly1305_Pad(m, v13+int32(68), v140)
																		mBase = m.M
																		v142 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v142)
																		if v141 != 0 {
																			v162 = v141
																		} else {
																			v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																			if v145&int32(1) != 0 {
																				v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																				mBase = m.M
																				if v148 != 0 {
																					v162 = v148
																				} else {
																					v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																					mBase = m.M
																					v157 = v151
																					if v157 != 0 {
																						v162 = v157
																					} else {
																						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																						v162 = int32(0)
																					}
																				}
																			} else {
																				v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																				mBase = m.M
																				if v154 != 0 {
																					v162 = v154
																				} else {
																					v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																					mBase = m.M
																					v157 = v155
																					if v157 != 0 {
																						v162 = v157
																					} else {
																						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																						v162 = int32(0)
																					}
																				}
																			}
																		}
																	}
																	v164 = v162
																}
															}
														}
													}
												}
												if v164 != 0 {
													v202 = v164
												} else {
													v167 = int32(-173)
													if v13 == int32(0) {
														v200 = v167
													} else {
														if l7 == int32(0) {
															v200 = v167
														} else {
															v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
															if v173&int32(254) != int32(2) {
																v200 = int32(-192)
															} else {
																if v173 == int32(2) {
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																	v183 = F_wc_Poly1305_Pad(m, v13+int32(68), v182)
																	mBase = m.M
																	if v183 != 0 {
																		v193 = v183
																	} else {
																		v186 = v13 + int32(68)
																		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																		v188 = F_wc_Poly1305_Pad(m, v186, v187)
																		mBase = m.M
																		if v188 != 0 {
																			v193 = v188
																		} else {
																			v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																			v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																			mBase = m.M
																			if v191 != 0 {
																				v193 = v191
																			} else {
																				v192 = F_wc_Poly1305Final(m, v186, l7)
																				mBase = m.M
																				v193 = v192
																			}
																		}
																	}
																} else {
																	v186 = v13 + int32(68)
																	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																	v188 = F_wc_Poly1305_Pad(m, v186, v187)
																	mBase = m.M
																	if v188 != 0 {
																		v193 = v188
																	} else {
																		v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																		v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																		mBase = m.M
																		if v191 != 0 {
																			v193 = v191
																		} else {
																			v192 = F_wc_Poly1305Final(m, v186, l7)
																			mBase = m.M
																			v193 = v192
																		}
																	}
																}
																v195 = base.AtomicFence(m)
																base.MemoryFill(m, v13, int32(0), int32(160))
																v199 = base.AtomicFence(m)
																v200 = v193
															}
														}
													}
													v202 = v200
												}
											} else {
												if l3 == int32(0) {
													v112 = int32(-173)
													if v13 == int32(0) {
														v162 = v112
														v164 = v162
													} else {
														if l4 == int32(0) {
															v162 = v112
															v164 = v162
														} else {
															if l6 == int32(0) {
																v162 = v112
																v164 = v162
															} else {
																v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
																if base.Ui32(int32(2)) < base.Ui32((v119-int32(1))&int32(255)) {
																	v164 = int32(-192)
																} else {
																	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																	if base.Ui32(v127^int32(-1)) < base.Ui32(l5) {
																		v164 = int32(-274)
																	} else {
																		if v119&int32(255) != int32(2) {
																			v136 = int32(3)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v136)
																			v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																			if v145&int32(1) != 0 {
																				v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																				mBase = m.M
																				if v148 != 0 {
																					v162 = v148
																				} else {
																					v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																					mBase = m.M
																					v157 = v151
																					if v157 != 0 {
																						v162 = v157
																					} else {
																						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																						v162 = int32(0)
																					}
																				}
																			} else {
																				v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																				mBase = m.M
																				if v154 != 0 {
																					v162 = v154
																				} else {
																					v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																					mBase = m.M
																					v157 = v155
																					if v157 != 0 {
																						v162 = v157
																					} else {
																						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																						v162 = int32(0)
																					}
																				}
																			}
																		} else {
																			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																			v141 = F_wc_Poly1305_Pad(m, v13+int32(68), v140)
																			mBase = m.M
																			v142 = int32(3)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v142)
																			if v141 != 0 {
																				v162 = v141
																			} else {
																				v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																				if v145&int32(1) != 0 {
																					v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																					mBase = m.M
																					if v148 != 0 {
																						v162 = v148
																					} else {
																						v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																						mBase = m.M
																						v157 = v151
																						if v157 != 0 {
																							v162 = v157
																						} else {
																							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																							v162 = int32(0)
																						}
																					}
																				} else {
																					v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																					mBase = m.M
																					if v154 != 0 {
																						v162 = v154
																					} else {
																						v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																						mBase = m.M
																						v157 = v155
																						if v157 != 0 {
																							v162 = v157
																						} else {
																							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																							v162 = int32(0)
																						}
																					}
																				}
																			}
																		}
																		v164 = v162
																	}
																}
															}
														}
													}
													if v164 != 0 {
														v202 = v164
													} else {
														v167 = int32(-173)
														if v13 == int32(0) {
															v200 = v167
														} else {
															if l7 == int32(0) {
																v200 = v167
															} else {
																v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
																if v173&int32(254) != int32(2) {
																	v200 = int32(-192)
																} else {
																	if v173 == int32(2) {
																		v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																		v183 = F_wc_Poly1305_Pad(m, v13+int32(68), v182)
																		mBase = m.M
																		if v183 != 0 {
																			v193 = v183
																		} else {
																			v186 = v13 + int32(68)
																			v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																			v188 = F_wc_Poly1305_Pad(m, v186, v187)
																			mBase = m.M
																			if v188 != 0 {
																				v193 = v188
																			} else {
																				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																				v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																				mBase = m.M
																				if v191 != 0 {
																					v193 = v191
																				} else {
																					v192 = F_wc_Poly1305Final(m, v186, l7)
																					mBase = m.M
																					v193 = v192
																				}
																			}
																		}
																	} else {
																		v186 = v13 + int32(68)
																		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																		v188 = F_wc_Poly1305_Pad(m, v186, v187)
																		mBase = m.M
																		if v188 != 0 {
																			v193 = v188
																		} else {
																			v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																			v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																			mBase = m.M
																			if v191 != 0 {
																				v193 = v191
																			} else {
																				v192 = F_wc_Poly1305Final(m, v186, l7)
																				mBase = m.M
																				v193 = v192
																			}
																		}
																	}
																	v195 = base.AtomicFence(m)
																	base.MemoryFill(m, v13, int32(0), int32(160))
																	v199 = base.AtomicFence(m)
																	v200 = v193
																}
															}
														}
														v202 = v200
													}
												} else {
													v104 = F_wc_Poly1305Update(m, v13+int32(68), l2, l3)
													mBase = m.M
													if v104 != 0 {
														v202 = v104
													} else {
														v105 = int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v105)
														v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4))) = v107 + l3
														v112 = int32(-173)
														if v13 == int32(0) {
															v162 = v112
															v164 = v162
														} else {
															if l4 == int32(0) {
																v162 = v112
																v164 = v162
															} else {
																if l6 == int32(0) {
																	v162 = v112
																	v164 = v162
																} else {
																	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
																	if base.Ui32(int32(2)) < base.Ui32((v119-int32(1))&int32(255)) {
																		v164 = int32(-192)
																	} else {
																		v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																		if base.Ui32(v127^int32(-1)) < base.Ui32(l5) {
																			v164 = int32(-274)
																		} else {
																			if v119&int32(255) != int32(2) {
																				v136 = int32(3)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v136)
																				v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																				if v145&int32(1) != 0 {
																					v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																					mBase = m.M
																					if v148 != 0 {
																						v162 = v148
																					} else {
																						v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																						mBase = m.M
																						v157 = v151
																						if v157 != 0 {
																							v162 = v157
																						} else {
																							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																							v162 = int32(0)
																						}
																					}
																				} else {
																					v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																					mBase = m.M
																					if v154 != 0 {
																						v162 = v154
																					} else {
																						v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																						mBase = m.M
																						v157 = v155
																						if v157 != 0 {
																							v162 = v157
																						} else {
																							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																							v162 = int32(0)
																						}
																					}
																				}
																			} else {
																				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																				v141 = F_wc_Poly1305_Pad(m, v13+int32(68), v140)
																				mBase = m.M
																				v142 = int32(3)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v142)
																				if v141 != 0 {
																					v162 = v141
																				} else {
																					v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																					if v145&int32(1) != 0 {
																						v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																						mBase = m.M
																						if v148 != 0 {
																							v162 = v148
																						} else {
																							v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																							mBase = m.M
																							v157 = v151
																							if v157 != 0 {
																								v162 = v157
																							} else {
																								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																								v162 = int32(0)
																							}
																						}
																					} else {
																						v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																						mBase = m.M
																						if v154 != 0 {
																							v162 = v154
																						} else {
																							v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																							mBase = m.M
																							v157 = v155
																							if v157 != 0 {
																								v162 = v157
																							} else {
																								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																								v162 = int32(0)
																							}
																						}
																					}
																				}
																			}
																			v164 = v162
																		}
																	}
																}
															}
														}
														if v164 != 0 {
															v202 = v164
														} else {
															v167 = int32(-173)
															if v13 == int32(0) {
																v200 = v167
															} else {
																if l7 == int32(0) {
																	v200 = v167
																} else {
																	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
																	if v173&int32(254) != int32(2) {
																		v200 = int32(-192)
																	} else {
																		if v173 == int32(2) {
																			v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																			v183 = F_wc_Poly1305_Pad(m, v13+int32(68), v182)
																			mBase = m.M
																			if v183 != 0 {
																				v193 = v183
																			} else {
																				v186 = v13 + int32(68)
																				v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																				v188 = F_wc_Poly1305_Pad(m, v186, v187)
																				mBase = m.M
																				if v188 != 0 {
																					v193 = v188
																				} else {
																					v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																					v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																					mBase = m.M
																					if v191 != 0 {
																						v193 = v191
																					} else {
																						v192 = F_wc_Poly1305Final(m, v186, l7)
																						mBase = m.M
																						v193 = v192
																					}
																				}
																			}
																		} else {
																			v186 = v13 + int32(68)
																			v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																			v188 = F_wc_Poly1305_Pad(m, v186, v187)
																			mBase = m.M
																			if v188 != 0 {
																				v193 = v188
																			} else {
																				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																				v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																				mBase = m.M
																				if v191 != 0 {
																					v193 = v191
																				} else {
																					v192 = F_wc_Poly1305Final(m, v186, l7)
																					mBase = m.M
																					v193 = v192
																				}
																			}
																		}
																		v195 = base.AtomicFence(m)
																		base.MemoryFill(m, v13, int32(0), int32(160))
																		v199 = base.AtomicFence(m)
																		v200 = v193
																	}
																}
															}
															v202 = v200
														}
													}
												}
											}
										}
									}
								}
							} else {
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
								v86 = int32(1)
								if base.Ui32(v86) < base.Ui32((v85-v86)&int32(255)) {
									v202 = int32(-192)
								} else {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
									if base.Ui32(v93^int32(-1)) < base.Ui32(l3) {
										v202 = int32(-274)
									} else {
										if l2 == int32(0) {
											v112 = int32(-173)
											if v13 == int32(0) {
												v162 = v112
												v164 = v162
											} else {
												if l4 == int32(0) {
													v162 = v112
													v164 = v162
												} else {
													if l6 == int32(0) {
														v162 = v112
														v164 = v162
													} else {
														v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
														if base.Ui32(int32(2)) < base.Ui32((v119-int32(1))&int32(255)) {
															v164 = int32(-192)
														} else {
															v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
															if base.Ui32(v127^int32(-1)) < base.Ui32(l5) {
																v164 = int32(-274)
															} else {
																if v119&int32(255) != int32(2) {
																	v136 = int32(3)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v136)
																	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																	if v145&int32(1) != 0 {
																		v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																		mBase = m.M
																		if v148 != 0 {
																			v162 = v148
																		} else {
																			v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																			mBase = m.M
																			v157 = v151
																			if v157 != 0 {
																				v162 = v157
																			} else {
																				v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																				v162 = int32(0)
																			}
																		}
																	} else {
																		v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																		mBase = m.M
																		if v154 != 0 {
																			v162 = v154
																		} else {
																			v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																			mBase = m.M
																			v157 = v155
																			if v157 != 0 {
																				v162 = v157
																			} else {
																				v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																				v162 = int32(0)
																			}
																		}
																	}
																} else {
																	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																	v141 = F_wc_Poly1305_Pad(m, v13+int32(68), v140)
																	mBase = m.M
																	v142 = int32(3)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v142)
																	if v141 != 0 {
																		v162 = v141
																	} else {
																		v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																		if v145&int32(1) != 0 {
																			v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																			mBase = m.M
																			if v148 != 0 {
																				v162 = v148
																			} else {
																				v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																				mBase = m.M
																				v157 = v151
																				if v157 != 0 {
																					v162 = v157
																				} else {
																					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																					v162 = int32(0)
																				}
																			}
																		} else {
																			v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																			mBase = m.M
																			if v154 != 0 {
																				v162 = v154
																			} else {
																				v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																				mBase = m.M
																				v157 = v155
																				if v157 != 0 {
																					v162 = v157
																				} else {
																					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																					v162 = int32(0)
																				}
																			}
																		}
																	}
																}
																v164 = v162
															}
														}
													}
												}
											}
											if v164 != 0 {
												v202 = v164
											} else {
												v167 = int32(-173)
												if v13 == int32(0) {
													v200 = v167
												} else {
													if l7 == int32(0) {
														v200 = v167
													} else {
														v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
														if v173&int32(254) != int32(2) {
															v200 = int32(-192)
														} else {
															if v173 == int32(2) {
																v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																v183 = F_wc_Poly1305_Pad(m, v13+int32(68), v182)
																mBase = m.M
																if v183 != 0 {
																	v193 = v183
																} else {
																	v186 = v13 + int32(68)
																	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																	v188 = F_wc_Poly1305_Pad(m, v186, v187)
																	mBase = m.M
																	if v188 != 0 {
																		v193 = v188
																	} else {
																		v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																		v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																		mBase = m.M
																		if v191 != 0 {
																			v193 = v191
																		} else {
																			v192 = F_wc_Poly1305Final(m, v186, l7)
																			mBase = m.M
																			v193 = v192
																		}
																	}
																}
															} else {
																v186 = v13 + int32(68)
																v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																v188 = F_wc_Poly1305_Pad(m, v186, v187)
																mBase = m.M
																if v188 != 0 {
																	v193 = v188
																} else {
																	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																	v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																	mBase = m.M
																	if v191 != 0 {
																		v193 = v191
																	} else {
																		v192 = F_wc_Poly1305Final(m, v186, l7)
																		mBase = m.M
																		v193 = v192
																	}
																}
															}
															v195 = base.AtomicFence(m)
															base.MemoryFill(m, v13, int32(0), int32(160))
															v199 = base.AtomicFence(m)
															v200 = v193
														}
													}
												}
												v202 = v200
											}
										} else {
											if l3 == int32(0) {
												v112 = int32(-173)
												if v13 == int32(0) {
													v162 = v112
													v164 = v162
												} else {
													if l4 == int32(0) {
														v162 = v112
														v164 = v162
													} else {
														if l6 == int32(0) {
															v162 = v112
															v164 = v162
														} else {
															v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
															if base.Ui32(int32(2)) < base.Ui32((v119-int32(1))&int32(255)) {
																v164 = int32(-192)
															} else {
																v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																if base.Ui32(v127^int32(-1)) < base.Ui32(l5) {
																	v164 = int32(-274)
																} else {
																	if v119&int32(255) != int32(2) {
																		v136 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v136)
																		v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																		if v145&int32(1) != 0 {
																			v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																			mBase = m.M
																			if v148 != 0 {
																				v162 = v148
																			} else {
																				v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																				mBase = m.M
																				v157 = v151
																				if v157 != 0 {
																					v162 = v157
																				} else {
																					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																					v162 = int32(0)
																				}
																			}
																		} else {
																			v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																			mBase = m.M
																			if v154 != 0 {
																				v162 = v154
																			} else {
																				v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																				mBase = m.M
																				v157 = v155
																				if v157 != 0 {
																					v162 = v157
																				} else {
																					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																					v162 = int32(0)
																				}
																			}
																		}
																	} else {
																		v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																		v141 = F_wc_Poly1305_Pad(m, v13+int32(68), v140)
																		mBase = m.M
																		v142 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v142)
																		if v141 != 0 {
																			v162 = v141
																		} else {
																			v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																			if v145&int32(1) != 0 {
																				v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																				mBase = m.M
																				if v148 != 0 {
																					v162 = v148
																				} else {
																					v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																					mBase = m.M
																					v157 = v151
																					if v157 != 0 {
																						v162 = v157
																					} else {
																						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																						v162 = int32(0)
																					}
																				}
																			} else {
																				v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																				mBase = m.M
																				if v154 != 0 {
																					v162 = v154
																				} else {
																					v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																					mBase = m.M
																					v157 = v155
																					if v157 != 0 {
																						v162 = v157
																					} else {
																						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																						v162 = int32(0)
																					}
																				}
																			}
																		}
																	}
																	v164 = v162
																}
															}
														}
													}
												}
												if v164 != 0 {
													v202 = v164
												} else {
													v167 = int32(-173)
													if v13 == int32(0) {
														v200 = v167
													} else {
														if l7 == int32(0) {
															v200 = v167
														} else {
															v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
															if v173&int32(254) != int32(2) {
																v200 = int32(-192)
															} else {
																if v173 == int32(2) {
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																	v183 = F_wc_Poly1305_Pad(m, v13+int32(68), v182)
																	mBase = m.M
																	if v183 != 0 {
																		v193 = v183
																	} else {
																		v186 = v13 + int32(68)
																		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																		v188 = F_wc_Poly1305_Pad(m, v186, v187)
																		mBase = m.M
																		if v188 != 0 {
																			v193 = v188
																		} else {
																			v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																			v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																			mBase = m.M
																			if v191 != 0 {
																				v193 = v191
																			} else {
																				v192 = F_wc_Poly1305Final(m, v186, l7)
																				mBase = m.M
																				v193 = v192
																			}
																		}
																	}
																} else {
																	v186 = v13 + int32(68)
																	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																	v188 = F_wc_Poly1305_Pad(m, v186, v187)
																	mBase = m.M
																	if v188 != 0 {
																		v193 = v188
																	} else {
																		v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																		v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																		mBase = m.M
																		if v191 != 0 {
																			v193 = v191
																		} else {
																			v192 = F_wc_Poly1305Final(m, v186, l7)
																			mBase = m.M
																			v193 = v192
																		}
																	}
																}
																v195 = base.AtomicFence(m)
																base.MemoryFill(m, v13, int32(0), int32(160))
																v199 = base.AtomicFence(m)
																v200 = v193
															}
														}
													}
													v202 = v200
												}
											} else {
												v104 = F_wc_Poly1305Update(m, v13+int32(68), l2, l3)
												mBase = m.M
												if v104 != 0 {
													v202 = v104
												} else {
													v105 = int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v105)
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4))) = v107 + l3
													v112 = int32(-173)
													if v13 == int32(0) {
														v162 = v112
														v164 = v162
													} else {
														if l4 == int32(0) {
															v162 = v112
															v164 = v162
														} else {
															if l6 == int32(0) {
																v162 = v112
																v164 = v162
															} else {
																v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
																if base.Ui32(int32(2)) < base.Ui32((v119-int32(1))&int32(255)) {
																	v164 = int32(-192)
																} else {
																	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																	if base.Ui32(v127^int32(-1)) < base.Ui32(l5) {
																		v164 = int32(-274)
																	} else {
																		if v119&int32(255) != int32(2) {
																			v136 = int32(3)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v136)
																			v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																			if v145&int32(1) != 0 {
																				v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																				mBase = m.M
																				if v148 != 0 {
																					v162 = v148
																				} else {
																					v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																					mBase = m.M
																					v157 = v151
																					if v157 != 0 {
																						v162 = v157
																					} else {
																						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																						v162 = int32(0)
																					}
																				}
																			} else {
																				v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																				mBase = m.M
																				if v154 != 0 {
																					v162 = v154
																				} else {
																					v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																					mBase = m.M
																					v157 = v155
																					if v157 != 0 {
																						v162 = v157
																					} else {
																						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																						v162 = int32(0)
																					}
																				}
																			}
																		} else {
																			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																			v141 = F_wc_Poly1305_Pad(m, v13+int32(68), v140)
																			mBase = m.M
																			v142 = int32(3)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))) = uint8(v142)
																			if v141 != 0 {
																				v162 = v141
																			} else {
																				v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 157, 1))))
																				if v145&int32(1) != 0 {
																					v148 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																					mBase = m.M
																					if v148 != 0 {
																						v162 = v148
																					} else {
																						v151 = F_wc_Poly1305Update(m, v13+int32(68), l6, l5)
																						mBase = m.M
																						v157 = v151
																						if v157 != 0 {
																							v162 = v157
																						} else {
																							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																							v162 = int32(0)
																						}
																					}
																				} else {
																					v154 = F_wc_Poly1305Update(m, v13+int32(68), l4, l5)
																					mBase = m.M
																					if v154 != 0 {
																						v162 = v154
																					} else {
																						v155 = F_wc_Chacha_Process(m, v13, l6, l4, l5)
																						mBase = m.M
																						v157 = v155
																						if v157 != 0 {
																							v162 = v157
																						} else {
																							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v158 + l5
																							v162 = int32(0)
																						}
																					}
																				}
																			}
																		}
																		v164 = v162
																	}
																}
															}
														}
													}
													if v164 != 0 {
														v202 = v164
													} else {
														v167 = int32(-173)
														if v13 == int32(0) {
															v200 = v167
														} else {
															if l7 == int32(0) {
																v200 = v167
															} else {
																v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 1))))
																if v173&int32(254) != int32(2) {
																	v200 = int32(-192)
																} else {
																	if v173 == int32(2) {
																		v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																		v183 = F_wc_Poly1305_Pad(m, v13+int32(68), v182)
																		mBase = m.M
																		if v183 != 0 {
																			v193 = v183
																		} else {
																			v186 = v13 + int32(68)
																			v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																			v188 = F_wc_Poly1305_Pad(m, v186, v187)
																			mBase = m.M
																			if v188 != 0 {
																				v193 = v188
																			} else {
																				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																				v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																				mBase = m.M
																				if v191 != 0 {
																					v193 = v191
																				} else {
																					v192 = F_wc_Poly1305Final(m, v186, l7)
																					mBase = m.M
																					v193 = v192
																				}
																			}
																		}
																	} else {
																		v186 = v13 + int32(68)
																		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																		v188 = F_wc_Poly1305_Pad(m, v186, v187)
																		mBase = m.M
																		if v188 != 0 {
																			v193 = v188
																		} else {
																			v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
																			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
																			v191 = F_wc_Poly1305_EncodeSizes(m, v186, v189, v190)
																			mBase = m.M
																			if v191 != 0 {
																				v193 = v191
																			} else {
																				v192 = F_wc_Poly1305Final(m, v186, l7)
																				mBase = m.M
																				v193 = v192
																			}
																		}
																	}
																	v195 = base.AtomicFence(m)
																	base.MemoryFill(m, v13, int32(0), int32(160))
																	v199 = base.AtomicFence(m)
																	v200 = v193
																}
															}
														}
														v202 = v200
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
	m.G0 = v13 + int32(160)
	return v202
}
func F_wc_ChaCha20Poly1305_UpdateAad(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v5 = int32(-173)
	if l0 == int32(0) {
		v41 = v5
		return v41
	} else {
		if l2 != 0 {
			v9 = l1
		} else {
			v9 = int32(1)
		}
		if v9 == int32(0) {
			v41 = v5
			return v41
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
			v13 = int32(1)
			if base.Ui32(v13) < base.Ui32((v12-v13)&int32(255)) {
				return int32(-192)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				if base.Ui32(v21^int32(-1)) < base.Ui32(l2) {
					return int32(-274)
				} else {
					v27 = int32(0)
					if l1 == v27 {
						v41 = v27
					} else {
						if l2 == int32(0) {
							v41 = v27
						} else {
							v34 = F_wc_Poly1305Update(m, l0+int32(68), l1, l2)
							mBase = m.M
							if v34 != 0 {
								v41 = v34
							} else {
								v35 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v35)
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v37 + l2
								v41 = int32(0)
							}
						}
					}
					return v41
				}
			}
		}
	}
}
func F_wc_Des3_SetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h uint64
	_, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v119, v119__h uint64
	_, _ = v119, v119__h
	var v133 int32
	_ = v133
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v290 int64
	_ = v290
	var v291 int64
	_ = v291
	var v294 int64
	_ = v294
	var v295 int64
	_ = v295
	var v298 int64
	_ = v298
	var v299 int64
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383, v383__h uint64
	_, _ = v383, v383__h
	var v387, v387__h uint64
	_, _ = v387, v387__h
	var v389, v389__h uint64
	_, _ = v389, v389__h
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v400 int32
	_ = v400
	var v411, v411__h uint64
	_, _ = v411, v411__h
	var v414, v414__h uint64
	_, _ = v414, v414__h
	var v417, v417__h uint64
	_, _ = v417, v417__h
	var v420, v420__h uint64
	_, _ = v420, v420__h
	var v422, v422__h uint64
	_, _ = v422, v422__h
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v439, v439__h uint64
	_, _ = v439, v439__h
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v445, v445__h uint64
	_, _ = v445, v445__h
	var v459 int32
	_ = v459
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v611 int32
	_ = v611
	var v616 int64
	_ = v616
	var v617 int64
	_ = v617
	var v620 int64
	_ = v620
	var v621 int64
	_ = v621
	var v624 int64
	_ = v624
	var v625 int64
	_ = v625
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v696 int32
	_ = v696
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711, v711__h uint64
	_, _ = v711, v711__h
	var v715, v715__h uint64
	_, _ = v715, v715__h
	var v717, v717__h uint64
	_, _ = v717, v717__h
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v728 int32
	_ = v728
	var v739, v739__h uint64
	_, _ = v739, v739__h
	var v742, v742__h uint64
	_, _ = v742, v742__h
	var v745, v745__h uint64
	_, _ = v745, v745__h
	var v748, v748__h uint64
	_, _ = v748, v748__h
	var v750, v750__h uint64
	_, _ = v750, v750__h
	var v764, v764__h uint64
	_, _ = v764, v764__h
	var v767, v767__h uint64
	_, _ = v767, v767__h
	var v770, v770__h uint64
	_, _ = v770, v770__h
	var v773, v773__h uint64
	_, _ = v773, v773__h
	var v787 int32
	_ = v787
	var v802 int32
	_ = v802
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v876 int32
	_ = v876
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v892 int32
	_ = v892
	var v896 int32
	_ = v896
	var v899 int32
	_ = v899
	var v904 int32
	_ = v904
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v932 int32
	_ = v932
	var v939 int32
	_ = v939
	var v944 int64
	_ = v944
	var v945 int64
	_ = v945
	var v948 int64
	_ = v948
	var v949 int64
	_ = v949
	var v952 int64
	_ = v952
	var v953 int64
	_ = v953
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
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
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v998 int64
	_ = v998
	var v1000 int64
	_ = v1000
	var v1003 int32
	_ = v1003
	v6 = int32(-173)
	if l0 == int32(0) {
		v1003 = v6
	} else {
		if l1 == int32(0) {
			v1003 = v6
		} else {
			if l3 < int32(0) {
				v1003 = v6
			} else {
				v13 = int32(0)
				base.MemoryFill(m, l0, v13, int32(128))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v13
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = v13
				if l3 != 0 {
					v22 = int32(16)
				} else {
					v22 = v13
				}
				v23 = l1 + v22
				v24 = int32(0)
				v35 = m.G0
				v37 = v35 - int32(128)
				v42 = v24
				for {
					v53 = int32(15943488)
					v56 = int32(0)
					v61, v61__h, v63, v63__h = base.Simd_p_fx46(m, v42, 0xffffffffffffffff, 0xffffffffffffffff, 0x700000007, 0x700000007)
					v64 = int32(3)
					v66 = int32(2)
					v74 = int32(1)
					v94, v94__h, v96, v96__h = base.Simd_p_fx47(m, v53+base.Simd_p_i32x4_extract_lane(v63, v63__h, v56)<<(uint(v66)%32), v53+base.Simd_p_i32x4_extract_lane(v63, v63__h, v74)<<(uint(v66)%32), v53+base.Simd_p_i32x4_extract_lane(v63, v63__h, v66)<<(uint(v66)%32), v53+base.Simd_p_i32x4_extract_lane(v63, v63__h, v64)<<(uint(v66)%32), v61, v61__h)
					v110, v110__h = base.Simd_p_v128_load8_splat(m, v23+base.Simd_p_i32x4_extract_lane(v96, v96__h, v56), v56)
					v113, v113__h = base.Simd_p_v128_load8_lane(m, v23+base.Simd_p_i32x4_extract_lane(v96, v96__h, v74), v56, v74, v110, v110__h)
					v116, v116__h = base.Simd_p_v128_load8_lane(m, v23+base.Simd_p_i32x4_extract_lane(v96, v96__h, v66), v56, v66, v113, v113__h)
					v119, v119__h = base.Simd_p_v128_load8_lane(m, v23+base.Simd_p_i32x4_extract_lane(v96, v96__h, v64), v56, v64, v116, v116__h)
					__sv1, __sv1__h = base.Simd_p_fx48(m, v94, v94__h, v119, v119__h, 0x0, 0x0, v96, v96__h, 0x101010101010101, 0x101010101010101)
					base.Simd_p_v128_store32_lane(m, v37+v42, v56, v56, __sv1, __sv1__h)
					v133 = v42 + int32(4)
					if v133 != int32(56) {
						v42 = v133
						continue
					} else {
						break
					}
					break
				}
				v148 = v24
				for {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 8))) = int64(0)
					v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(15943520))), 0, 1))))
					v160 = int32(0)
					for {
						v174 = v160 + v37
						v175 = int32(56)
						v177 = v160 + v158
						v178 = int32(28)
						if base.Ui32(v160) < base.Ui32(v178) {
							v184 = v178
						} else {
							v184 = v175
						}
						if base.Ui32(v177) < base.Ui32(v184) {
							v186 = v177
						} else {
							v186 = v177 - v178
						}
						v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v186)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v175)), 0, 1))) = uint8(v188)
						v193 = v177 + int32(1)
						if base.Ui32(v193) < base.Ui32(v184) {
							v197 = v193
						} else {
							v197 = v177 - int32(27)
						}
						v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v197)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(57))), 0, 1))) = uint8(v199)
						v202 = v160 + int32(2)
						if v202 != int32(56) {
							v160 = v202
							continue
						} else {
							break
						}
						break
					}
					v206 = int32(0)
					for {
						v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(15943536))), 0, 1))))
						v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(56)+v222-int32(1))), 0, 1))))
						if v226 != 0 {
							v227 = int32(255)
							v229 = int32(6)
							v230 = base.I32_div_u_s(v206&v227, v229)
							v231 = v37 + int32(112) + v230
							v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
							v238 = int32(2)
							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v206-v230*v229)&v227<<(uint(v238)%32)+int32(15943488))), 0, 4)))
							v245 = v232 | int32(base.Ui32(v242)>>(uint(v238)%32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v245)
						} else {
						}
						v250 = v206 + int32(1)
						if v250 != int32(48) {
							v206 = v250
							continue
						} else {
							break
						}
						break
					}
					v255 = l0 + v148<<(uint(int32(3))%32)
					v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 118, 1))))
					v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 114, 1))))
					v258 = int32(16)
					v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 1))))
					v261 = int32(24)
					v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 116, 1))))
					v265 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v256 | (v257<<(uint(v258)%32) | v260<<(uint(v261)%32) | v264<<(uint(v265)%32))
					v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 119, 1))))
					v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 115, 1))))
					v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 113, 1))))
					v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 117, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v270 | (v271<<(uint(v258)%32) | v274<<(uint(v261)%32) | v278<<(uint(v265)%32))
					v285 = v148 + int32(1)
					if v285 != v258 {
						v148 = v285
						continue
					} else {
						break
					}
					break
				}
				if l3 == int32(1) {
					v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v291
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v290
					v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v295
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v294
					v298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
					v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v299
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v298
					v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
					v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v303
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v302
					v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
					v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v307
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v306
					v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
					v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v311
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v310
					v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v315
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v314
					v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v319
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v318
					v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v323
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v322
					v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
					v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v327
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v326
					v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
					v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v331
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v330
					v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
					v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v335
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v334
					v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v339
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v338
				} else {
				}
				v345 = l1 + int32(8)
				v346 = int32(0)
				v348 = int32(128)
				v349 = l0 + v348
				v361 = m.G0
				v363 = v361 - v348
				v368 = v346
				for {
					v379 = int32(15943488)
					v382 = int32(0)
					v387, v387__h, v389, v389__h = base.Simd_p_fx46(m, v368, 0xffffffffffffffff, 0xffffffffffffffff, 0x700000007, 0x700000007)
					v390 = int32(3)
					v392 = int32(2)
					v400 = int32(1)
					v420, v420__h, v422, v422__h = base.Simd_p_fx47(m, v379+base.Simd_p_i32x4_extract_lane(v389, v389__h, v382)<<(uint(v392)%32), v379+base.Simd_p_i32x4_extract_lane(v389, v389__h, v400)<<(uint(v392)%32), v379+base.Simd_p_i32x4_extract_lane(v389, v389__h, v392)<<(uint(v392)%32), v379+base.Simd_p_i32x4_extract_lane(v389, v389__h, v390)<<(uint(v392)%32), v387, v387__h)
					v436, v436__h = base.Simd_p_v128_load8_splat(m, v345+base.Simd_p_i32x4_extract_lane(v422, v422__h, v382), v382)
					v439, v439__h = base.Simd_p_v128_load8_lane(m, v345+base.Simd_p_i32x4_extract_lane(v422, v422__h, v400), v382, v400, v436, v436__h)
					v442, v442__h = base.Simd_p_v128_load8_lane(m, v345+base.Simd_p_i32x4_extract_lane(v422, v422__h, v392), v382, v392, v439, v439__h)
					v445, v445__h = base.Simd_p_v128_load8_lane(m, v345+base.Simd_p_i32x4_extract_lane(v422, v422__h, v390), v382, v390, v442, v442__h)
					__sv2, __sv2__h = base.Simd_p_fx48(m, v420, v420__h, v445, v445__h, 0x0, 0x0, v422, v422__h, 0x101010101010101, 0x101010101010101)
					base.Simd_p_v128_store32_lane(m, v363+v368, v382, v382, __sv2, __sv2__h)
					v459 = v368 + int32(4)
					if v459 != int32(56) {
						v368 = v459
						continue
					} else {
						break
					}
					break
				}
				v474 = v346
				for {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 112, 8))) = int64(0)
					v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(15943520))), 0, 1))))
					v486 = int32(0)
					for {
						v500 = v486 + v363
						v501 = int32(56)
						v503 = v486 + v484
						v504 = int32(28)
						if base.Ui32(v486) < base.Ui32(v504) {
							v510 = v504
						} else {
							v510 = v501
						}
						if base.Ui32(v503) < base.Ui32(v510) {
							v512 = v503
						} else {
							v512 = v503 - v504
						}
						v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+v512)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v501)), 0, 1))) = uint8(v514)
						v519 = v503 + int32(1)
						if base.Ui32(v519) < base.Ui32(v510) {
							v523 = v519
						} else {
							v523 = v503 - int32(27)
						}
						v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+v523)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+int32(57))), 0, 1))) = uint8(v525)
						v528 = v486 + int32(2)
						if v528 != int32(56) {
							v486 = v528
							continue
						} else {
							break
						}
						break
					}
					v532 = int32(0)
					for {
						v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532+int32(15943536))), 0, 1))))
						v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(56)+v548-int32(1))), 0, 1))))
						if v552 != 0 {
							v553 = int32(255)
							v555 = int32(6)
							v556 = base.I32_div_u_s(v532&v553, v555)
							v557 = v363 + int32(112) + v556
							v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 1))))
							v564 = int32(2)
							v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v532-v556*v555)&v553<<(uint(v564)%32)+int32(15943488))), 0, 4)))
							v571 = v558 | int32(base.Ui32(v568)>>(uint(v564)%32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 1))) = uint8(v571)
						} else {
						}
						v576 = v532 + int32(1)
						if v576 != int32(48) {
							v532 = v576
							continue
						} else {
							break
						}
						break
					}
					v581 = v349 + v474<<(uint(int32(3))%32)
					v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 118, 1))))
					v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 114, 1))))
					v584 = int32(16)
					v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 112, 1))))
					v587 = int32(24)
					v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 116, 1))))
					v591 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4))) = v582 | (v583<<(uint(v584)%32) | v586<<(uint(v587)%32) | v590<<(uint(v591)%32))
					v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 119, 1))))
					v597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 115, 1))))
					v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 113, 1))))
					v604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 117, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 4, 4))) = v596 | (v597<<(uint(v584)%32) | v600<<(uint(v587)%32) | v604<<(uint(v591)%32))
					v611 = v474 + int32(1)
					if v611 != v584 {
						v474 = v611
						continue
					} else {
						break
					}
					break
				}
				if base.B2i32(l3 == v346) == int32(1) {
					v616 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 8)))
					v617 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 120, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 8))) = v617
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 120, 8))) = v616
					v620 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 8)))
					v621 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 112, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 8))) = v621
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 112, 8))) = v620
					v624 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 16, 8)))
					v625 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 104, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 16, 8))) = v625
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 104, 8))) = v624
					v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 96, 4)))
					v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 96, 4))) = v629
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 24, 4))) = v628
					v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 100, 4)))
					v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 100, 4))) = v633
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 28, 4))) = v632
					v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 88, 4)))
					v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 88, 4))) = v637
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 32, 4))) = v636
					v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 92, 4)))
					v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 92, 4))) = v641
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 36, 4))) = v640
					v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 80, 4)))
					v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 80, 4))) = v645
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 40, 4))) = v644
					v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 84, 4)))
					v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 84, 4))) = v649
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 44, 4))) = v648
					v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 72, 4)))
					v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 72, 4))) = v653
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 48, 4))) = v652
					v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 76, 4)))
					v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 76, 4))) = v657
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 52, 4))) = v656
					v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 64, 4)))
					v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 64, 4))) = v661
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 56, 4))) = v660
					v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 68, 4)))
					v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 60, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 68, 4))) = v665
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 60, 4))) = v664
				} else {
				}
				if l3 != int32(1) {
					v674 = int32(16)
				} else {
					v674 = int32(0)
				}
				v675 = l1 + v674
				v677 = l0 + int32(256)
				v678 = int32(0)
				v689 = m.G0
				v691 = v689 - int32(128)
				v696 = v678
				for {
					v707 = int32(15943488)
					v710 = int32(0)
					v715, v715__h, v717, v717__h = base.Simd_p_fx46(m, v696, 0xffffffffffffffff, 0xffffffffffffffff, 0x700000007, 0x700000007)
					v718 = int32(3)
					v720 = int32(2)
					v728 = int32(1)
					v748, v748__h, v750, v750__h = base.Simd_p_fx47(m, v707+base.Simd_p_i32x4_extract_lane(v717, v717__h, v710)<<(uint(v720)%32), v707+base.Simd_p_i32x4_extract_lane(v717, v717__h, v728)<<(uint(v720)%32), v707+base.Simd_p_i32x4_extract_lane(v717, v717__h, v720)<<(uint(v720)%32), v707+base.Simd_p_i32x4_extract_lane(v717, v717__h, v718)<<(uint(v720)%32), v715, v715__h)
					v764, v764__h = base.Simd_p_v128_load8_splat(m, v675+base.Simd_p_i32x4_extract_lane(v750, v750__h, v710), v710)
					v767, v767__h = base.Simd_p_v128_load8_lane(m, v675+base.Simd_p_i32x4_extract_lane(v750, v750__h, v728), v710, v728, v764, v764__h)
					v770, v770__h = base.Simd_p_v128_load8_lane(m, v675+base.Simd_p_i32x4_extract_lane(v750, v750__h, v720), v710, v720, v767, v767__h)
					v773, v773__h = base.Simd_p_v128_load8_lane(m, v675+base.Simd_p_i32x4_extract_lane(v750, v750__h, v718), v710, v718, v770, v770__h)
					__sv3, __sv3__h = base.Simd_p_fx48(m, v748, v748__h, v773, v773__h, 0x0, 0x0, v750, v750__h, 0x101010101010101, 0x101010101010101)
					base.Simd_p_v128_store32_lane(m, v691+v696, v710, v710, __sv3, __sv3__h)
					v787 = v696 + int32(4)
					if v787 != int32(56) {
						v696 = v787
						continue
					} else {
						break
					}
					break
				}
				v802 = v678
				for {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 112, 8))) = int64(0)
					v812 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(15943520))), 0, 1))))
					v814 = int32(0)
					for {
						v828 = v814 + v691
						v829 = int32(56)
						v831 = v814 + v812
						v832 = int32(28)
						if base.Ui32(v814) < base.Ui32(v832) {
							v838 = v832
						} else {
							v838 = v829
						}
						if base.Ui32(v831) < base.Ui32(v838) {
							v840 = v831
						} else {
							v840 = v831 - v832
						}
						v842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v840)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+v829)), 0, 1))) = uint8(v842)
						v847 = v831 + int32(1)
						if base.Ui32(v847) < base.Ui32(v838) {
							v851 = v847
						} else {
							v851 = v831 - int32(27)
						}
						v853 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v851)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+int32(57))), 0, 1))) = uint8(v853)
						v856 = v814 + int32(2)
						if v856 != int32(56) {
							v814 = v856
							continue
						} else {
							break
						}
						break
					}
					v860 = int32(0)
					for {
						v876 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+int32(15943536))), 0, 1))))
						v880 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+int32(56)+v876-int32(1))), 0, 1))))
						if v880 != 0 {
							v881 = int32(255)
							v883 = int32(6)
							v884 = base.I32_div_u_s(v860&v881, v883)
							v885 = v691 + int32(112) + v884
							v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 1))))
							v892 = int32(2)
							v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v860-v884*v883)&v881<<(uint(v892)%32)+int32(15943488))), 0, 4)))
							v899 = v886 | int32(base.Ui32(v896)>>(uint(v892)%32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 1))) = uint8(v899)
						} else {
						}
						v904 = v860 + int32(1)
						if v904 != int32(48) {
							v860 = v904
							continue
						} else {
							break
						}
						break
					}
					v909 = v677 + v802<<(uint(int32(3))%32)
					v910 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 118, 1))))
					v911 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 114, 1))))
					v912 = int32(16)
					v914 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 112, 1))))
					v915 = int32(24)
					v918 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 116, 1))))
					v919 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 4))) = v910 | (v911<<(uint(v912)%32) | v914<<(uint(v915)%32) | v918<<(uint(v919)%32))
					v924 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 119, 1))))
					v925 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 115, 1))))
					v928 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 113, 1))))
					v932 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 117, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 4, 4))) = v924 | (v925<<(uint(v912)%32) | v928<<(uint(v915)%32) | v932<<(uint(v919)%32))
					v939 = v802 + int32(1)
					if v939 != v912 {
						v802 = v939
						continue
					} else {
						break
					}
					break
				}
				if l3 == int32(1) {
					v944 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 8)))
					v945 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 120, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 8))) = v945
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 120, 8))) = v944
					v948 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 8, 8)))
					v949 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 112, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 8, 8))) = v949
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 112, 8))) = v948
					v952 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 16, 8)))
					v953 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 104, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 16, 8))) = v953
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 104, 8))) = v952
					v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 96, 4)))
					v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 96, 4))) = v957
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 24, 4))) = v956
					v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 100, 4)))
					v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 100, 4))) = v961
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 28, 4))) = v960
					v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 88, 4)))
					v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 88, 4))) = v965
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 32, 4))) = v964
					v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 92, 4)))
					v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 92, 4))) = v969
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 36, 4))) = v968
					v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 80, 4)))
					v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 80, 4))) = v973
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 40, 4))) = v972
					v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 84, 4)))
					v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 84, 4))) = v977
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 44, 4))) = v976
					v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 72, 4)))
					v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 72, 4))) = v981
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 48, 4))) = v980
					v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 76, 4)))
					v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 76, 4))) = v985
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 52, 4))) = v984
					v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 64, 4)))
					v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 64, 4))) = v989
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 56, 4))) = v988
					v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 68, 4)))
					v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 60, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 68, 4))) = v993
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 60, 4))) = v992
				} else {
				}
				if l2 != 0 {
					v998 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					v1000 = v998
				} else {
					v1000 = int64(0)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v1000
				v1003 = int32(0)
			}
		}
	}
	return v1003
}
func F_wc_Des_CbcEncryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	v8 = m.G0
	v10 = v8 - int32(144)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v36 = v12
	} else {
		if l1 == int32(0) {
			v36 = v12
		} else {
			if l3 == int32(0) {
				v36 = v12
			} else {
				v19 = int32(0)
				if v10 == v19 {
					if v10 == int32(0) {
					} else {
						v28 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v28
					}
				} else {
					if l4 == int32(0) {
						if v10 == int32(0) {
						} else {
							v28 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v28
						}
					} else {
						v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						v28 = v25
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v28
					}
				}
				F_DesSetKey(m, l3, v19, v10+int32(16))
				mBase = m.M
				v35 = F_wc_Des_CbcEncrypt(m, v10, l0, l1, l2)
				mBase = m.M
				v36 = v35
			}
		}
	}
	m.G0 = v10 + int32(144)
	return v36
}
func F_wc_DhAgree_Sync(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v404 int64
	_ = v404
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v437 int64
	_ = v437
	var v438 int64
	_ = v438
	var v440 int64
	_ = v440
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int64
	_ = v447
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v471 int32
	_ = v471
	var v478 int32
	_ = v478
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v604 int64
	_ = v604
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v637 int64
	_ = v637
	var v638 int64
	_ = v638
	var v640 int64
	_ = v640
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int64
	_ = v647
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v671 int32
	_ = v671
	var v678 int32
	_ = v678
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v698 int32
	_ = v698
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v721 int32
	_ = v721
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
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
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v792 int32
	_ = v792
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v824 int32
	_ = v824
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v858 int32
	_ = v858
	var v866 int32
	_ = v866
	var v874 int32
	_ = v874
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v899 int32
	_ = v899
	var v906 int32
	_ = v906
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v947 int32
	_ = v947
	var v953 int32
	_ = v953
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v985 int32
	_ = v985
	var v1002 int32
	_ = v1002
	var v1013 int32
	_ = v1013
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1029 int32
	_ = v1029
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1045 int32
	_ = v1045
	var v1050 int32
	_ = v1050
	var v1056 int32
	_ = v1056
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1082 int32
	_ = v1082
	var v1088 int32
	_ = v1088
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1112 int32
	_ = v1112
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1120 int32
	_ = v1120
	var v1125 int32
	_ = v1125
	var v1136 int32
	_ = v1136
	var v1147 int32
	_ = v1147
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1176 int32
	_ = v1176
	var v1188 int32
	_ = v1188
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1198 int32
	_ = v1198
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1220 int32
	_ = v1220
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1249 int32
	_ = v1249
	var v1252 int32
	_ = v1252
	var v1259 int32
	_ = v1259
	var v1262 int32
	_ = v1262
	var v1269 int32
	_ = v1269
	var v1272 int32
	_ = v1272
	var v1279 int32
	_ = v1279
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1290 int32
	_ = v1290
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1325 int32
	_ = v1325
	var v1333 int32
	_ = v1333
	var v1341 int32
	_ = v1341
	var v1345 int32
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1367 int32
	_ = v1367
	var v1370 int32
	_ = v1370
	var v1377 int32
	_ = v1377
	var v1380 int32
	_ = v1380
	var v1387 int32
	_ = v1387
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1398 int32
	_ = v1398
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1413 int32
	_ = v1413
	var v1417 int32
	_ = v1417
	var v1426 int32
	_ = v1426
	v11 = m.G0
	v13 = v11 - int32(6192)
	m.G0 = v13
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v15 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(6192)
	return v1426
L2:
	;
	v27 = m.G0
	v29 = v27 - int32(6192)
	m.G0 = v29
	v31 = int32(-173)
	if l0 == int32(0) {
		v135 = v31
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v18&int32(1) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v1426 = int32(-98)
	goto L1
L5:
	;
	if v135 != 0 {
		goto L55
	} else {
		goto L56
	}
L6:
	;
	m.G0 = v29 + int32(6192)
	goto L5
L7:
	;
	if l5 == int32(0) {
		v135 = v31
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v41 = int32(0)
	v44 = F_sp_init_multi(m, v29+int32(4128), v29+int32(2064), v29, v41, v41, v41)
	mBase = m.M
	if v44 != 0 {
		v135 = int32(-110)
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v47 = F_sp_read_unsigned_bin(m, v29+int32(4128), l5, l6)
	mBase = m.M
	goto L13
L10:
	;
	F_sp_clear(m, v29+int32(4128))
	mBase = m.M
	F_sp_clear(m, v29+int32(2064))
	mBase = m.M
	F_sp_clear(m, v29)
	mBase = m.M
	v135 = v125
	goto L6
L11:
	;
	if v97|int32(1) != 0 {
		v125 = v97
		goto L10
	} else {
		goto L40
	}
L12:
	;
	v71 = F_sp_cmp_d(m, v29+int32(4128), int32(2))
	mBase = m.M
	if v71 == int32(-1) {
		goto L28
	} else {
		goto L29
	}
L13:
	;
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v54 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v57 = F_sp_copy(m, l0+int32(4120), v29)
	mBase = m.M
	if v57|v47 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if v47 != 0 {
		v97 = int32(-111)
		goto L11
	} else {
		goto L27
	}
L20:
	;
	if v47 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v64 = int32(-111)
	goto L23
L22:
	;
	v64 = int32(0)
	goto L23
L23:
	;
	if v57 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v65 = int32(-110)
	goto L26
L25:
	;
	v65 = v64
	goto L26
L26:
	;
	v97 = v65
	goto L11
L27:
	;
	goto L12
L28:
	;
	v125 = int32(-120)
	goto L10
L29:
	;
	goto L30
L30:
	;
	v77 = F_sp_copy(m, l0, v29+int32(2064))
	mBase = m.M
	if v77 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v125 = int32(-110)
	goto L10
L32:
	;
	goto L33
L33:
	;
	v80 = v29 + int32(2064)
	v84 = F_sp_sub_d(m, v80, int32(2), v80)
	mBase = m.M
	if v84 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v125 = int32(-114)
	goto L10
L35:
	;
	goto L36
L36:
	;
	v92 = F_sp_cmp(m, v29+int32(4128), v29+int32(2064))
	mBase = m.M
	if v92 == int32(1) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v95 = int32(-120)
	goto L39
L38:
	;
	v95 = int32(0)
	goto L39
L39:
	;
	v97 = v95
	goto L11
L40:
	;
	goto L42
L41:
	;
	v105 = F_sp_copy(m, l0, v29+int32(2064))
	mBase = m.M
	if v105 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v99 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v125 = int32(0)
	goto L10
L44:
	;
	v106 = int32(-110)
	goto L46
L45:
	;
	v106 = int32(0)
	goto L46
L46:
	;
	v125 = v106
	goto L10
L55:
	;
	v1426 = int32(-243)
	goto L1
L56:
	;
	goto L57
L57:
	;
	v141 = v13 + int32(2064)
	v143 = v13 + int32(4128)
	if v141 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L78
L59:
	;
	v147 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v147)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v147
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 1))) = uint8(v147)
	v153 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 2, 2))) = uint16(v153)
	goto L61
L60:
	;
	goto L61
L61:
	;
	if v143 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v155 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))) = uint16(v155)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4))) = v155
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 1))) = uint8(v155)
	v161 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v161)
	goto L64
L63:
	;
	goto L64
L64:
	;
	if v13 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v163 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v163)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v163
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v163)
	v169 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 2))) = uint16(v169)
	goto L67
L66:
	;
	goto L67
L67:
	;
	goto L69
L69:
	;
	goto L70
L70:
	;
	goto L72
L72:
	;
	goto L73
L73:
	;
	goto L75
L75:
	;
	goto L76
L76:
	;
	goto L58
L78:
	;
	goto L79
L79:
	;
	if l7 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v198 = v13 + int32(2064)
	if v198 != 0 {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	goto L82
L82:
	;
	v283 = int32(-111)
	v285 = v13 + int32(2064)
	v292 = m.G0
	v294 = v292 - int32(16)
	v295 = int32(-98)
	if v285 == int32(0) {
		v478 = v295
		goto L111
	} else {
		goto L112
	}
L83:
	;
	goto L82
L84:
	;
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 2, 2))))
	v204 = v202 << (uint(int32(2)) % 32)
	v205 = base.AtomicFence(m)
	v207 = v13 + int32(2072)
	if v207&int32(3) == int32(0) {
		v250 = v204
		v251 = v207
		goto L88
	} else {
		goto L89
	}
L85:
	;
	goto L86
L86:
	;
	goto L83
L87:
	;
	v274 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 2))) = uint16(v274)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4))) = v274
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 1))) = uint8(v274)
	goto L86
L88:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v250) {
		goto L100
	} else {
		goto L101
	}
L89:
	;
	if v202 == int32(0) {
		goto L87
	} else {
		goto L90
	}
L90:
	;
	v214 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 1))) = uint8(v214)
	v217 = v13 + int32(2073)
	if v217&int32(3) == v214 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v250 = v204 - int32(1)
	v251 = v217
	goto L88
L92:
	;
	goto L93
L93:
	;
	v224 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 9, 1))) = uint8(v224)
	v227 = v13 + int32(2074)
	if v227&int32(3) == v224 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v250 = v204 - int32(2)
	v251 = v227
	goto L88
L95:
	;
	goto L96
L96:
	;
	v234 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 10, 1))) = uint8(v234)
	v237 = v13 + int32(2075)
	if v237&int32(3) == v234 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v250 = v204 - int32(3)
	v251 = v237
	goto L88
L98:
	;
	goto L99
L99:
	;
	v244 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 11, 1))) = uint8(v244)
	v250 = v204 - int32(4)
	v251 = v13 + int32(2076)
	goto L88
L100:
	;
	v255 = v250 & int32(-4)
	if v255 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v261 = v250
	v262 = v251
	goto L102
L102:
	;
	if v261 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	base.MemoryFill(m, v251, int32(0), v255)
	goto L105
L104:
	;
	goto L105
L105:
	;
	v261 = v250 & int32(3)
	v262 = v251 + v255
	goto L102
L106:
	;
	v270 = base.AtomicFence(m)
	goto L87
L107:
	;
	if v261 == int32(0) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	base.MemoryFill(m, v262, int32(0), v261)
	goto L106
L109:
	;
	if v13 != 0 {
		goto L314
	} else {
		goto L315
	}
L110:
	;
	if v478 != 0 {
		v1233 = v283
		goto L109
	} else {
		goto L139
	}
L111:
	;
	goto L110
L112:
	;
	if l4 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v299 = l3
	goto L115
L114:
	;
	v299 = int32(1)
	goto L115
L115:
	;
	if v299 == int32(0) {
		v478 = v295
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 2, 2))))
	if base.Ui32(v302<<(uint(int32(2))%32)) < base.Ui32(l4) {
		v478 = v295
		goto L111
	} else {
		goto L117
	}
L117:
	;
	v307 = l4 + int32(3)
	v309 = int32(base.Ui32(v307) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))) = uint16(v309)
	v312 = l4 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l4) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v320 = v307
	v324 = v13 + int32(2072)
	goto L121
L119:
	;
	v354 = v312
	goto L120
L120:
	;
	v358 = int32(0)
	if v358 <= v354 {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v320-int32(7))), 0, 4)))
	v335 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4))) = int32(base.Ui32((v329^base.I32_rotr(v329, int32(16)))&int32(-16711936))>>(uint(v335)%32)) ^ base.I32_rotr(v329, v335)
	v341 = int32(4)
	v344 = v320 - v341
	if base.Ui32(int32(6)) < base.Ui32(v344) {
		v320 = v344
		v324 = v324 + v341
		goto L121
	} else {
		goto L123
	}
L122:
	;
	v354 = v344 - int32(4)
	goto L120
L123:
	;
	goto L122
L124:
	;
	v362 = v13 + int32(2072)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v309<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v354 - int32(1) {
	case 0:
		goto L128
	case 1:
		goto L129
	default:
		goto L127
	}
L125:
	;
	v387 = v309
	goto L126
L126:
	;
	v388 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))) = uint16(v388)
	v391 = v387 & v388
	if v391 == int32(0) {
		v471 = v358
		goto L130
	} else {
		goto L131
	}
L127:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v312)), 0, 1))) = uint8(v383)
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))))
	v387 = v385
	goto L126
L128:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v362-int32(2))), 0, 1))) = uint8(v380)
	goto L127
L129:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v362-int32(3))), 0, 1))) = uint8(v375)
	goto L128
L130:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))) = uint16(v471)
	v478 = int32(0)
	goto L111
L131:
	;
	if v387&int32(1) != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v396 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v400 = v391 - int32(1)
	v404 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(2072)+v400<<(uint(int32(2))%32))), 0, 4))))
	v410 = v396 & base.I32_wrap_i64(int64(base.Ui64(v404-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))) = uint16(v410)
	v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v414 = v400
	v415 = v412 + v387
	goto L134
L133:
	;
	v414 = v391
	v415 = v387
	goto L134
L134:
	;
	if v387&int32(65535) == int32(1) {
		v471 = v415
		goto L130
	} else {
		goto L135
	}
L135:
	;
	v420 = int32(2)
	v428 = v285 + v414<<(uint(v420)%32)
	v430 = v414 + v420
	v432 = v415
	goto L136
L136:
	;
	v434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v437 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+int32(4))), 0, 4))))
	v438 = int64(1)
	v440 = int64(32)
	v443 = v434 & base.I32_wrap_i64(int64(base.Ui64(v437-v438)>>(uint(v440)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))) = uint16(v443)
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v447 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4))))
	v453 = v446 & base.I32_wrap_i64(int64(base.Ui64(v447-v438)>>(uint(v440)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))) = uint16(v453)
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v459 = v457 + (v445 + v432)
	v460 = int32(2)
	v461 = v430 - v460
	if v460 < v461 {
		v428 = v428 - int32(8)
		v430 = v461
		v432 = v459
		goto L136
	} else {
		goto L138
	}
L137:
	;
	v471 = v459
	goto L130
L138:
	;
	goto L137
L139:
	;
	v485 = v13 + int32(4128)
	v492 = m.G0
	v494 = v492 - int32(16)
	v495 = int32(-98)
	if v485 == int32(0) {
		v678 = v495
		goto L141
	} else {
		goto L142
	}
L140:
	;
	if v678 != 0 {
		v1233 = v283
		goto L109
	} else {
		goto L169
	}
L141:
	;
	goto L140
L142:
	;
	if l6 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v499 = l5
	goto L145
L144:
	;
	v499 = int32(1)
	goto L145
L145:
	;
	if v499 == int32(0) {
		v678 = v495
		goto L141
	} else {
		goto L146
	}
L146:
	;
	v502 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 2, 2))))
	if base.Ui32(v502<<(uint(int32(2))%32)) < base.Ui32(l6) {
		v678 = v495
		goto L141
	} else {
		goto L147
	}
L147:
	;
	v507 = l6 + int32(3)
	v509 = int32(base.Ui32(v507) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 2))) = uint16(v509)
	v512 = l6 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l6) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v520 = v507
	v524 = v13 + int32(4136)
	goto L151
L149:
	;
	v554 = v512
	goto L150
L150:
	;
	v558 = int32(0)
	if v558 <= v554 {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v520-int32(7))), 0, 4)))
	v535 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4))) = int32(base.Ui32((v529^base.I32_rotr(v529, int32(16)))&int32(-16711936))>>(uint(v535)%32)) ^ base.I32_rotr(v529, v535)
	v541 = int32(4)
	v544 = v520 - v541
	if base.Ui32(int32(6)) < base.Ui32(v544) {
		v520 = v544
		v524 = v524 + v541
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v554 = v544 - int32(4)
	goto L150
L153:
	;
	goto L152
L154:
	;
	v562 = v13 + int32(4136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562+v509<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v554 - int32(1) {
	case 0:
		goto L158
	case 1:
		goto L159
	default:
		goto L157
	}
L155:
	;
	v587 = v509
	goto L156
L156:
	;
	v588 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))) = uint16(v588)
	v591 = v587 & v588
	if v591 == int32(0) {
		v671 = v558
		goto L160
	} else {
		goto L161
	}
L157:
	;
	v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562+v512)), 0, 1))) = uint8(v583)
	v585 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 2))))
	v587 = v585
	goto L156
L158:
	;
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v562-int32(2))), 0, 1))) = uint8(v580)
	goto L157
L159:
	;
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v562-int32(3))), 0, 1))) = uint8(v575)
	goto L158
L160:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 2))) = uint16(v671)
	v678 = int32(0)
	goto L141
L161:
	;
	if v587&int32(1) != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))))
	v600 = v591 - int32(1)
	v604 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4136)+v600<<(uint(int32(2))%32))), 0, 4))))
	v610 = v596 & base.I32_wrap_i64(int64(base.Ui64(v604-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))) = uint16(v610)
	v612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))))
	v614 = v600
	v615 = v612 + v587
	goto L164
L163:
	;
	v614 = v591
	v615 = v587
	goto L164
L164:
	;
	if v587&int32(65535) == int32(1) {
		v671 = v615
		goto L160
	} else {
		goto L165
	}
L165:
	;
	v620 = int32(2)
	v628 = v485 + v614<<(uint(v620)%32)
	v630 = v614 + v620
	v632 = v615
	goto L166
L166:
	;
	v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))))
	v637 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(4))), 0, 4))))
	v638 = int64(1)
	v640 = int64(32)
	v643 = v634 & base.I32_wrap_i64(int64(base.Ui64(v637-v638)>>(uint(v640)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))) = uint16(v643)
	v645 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))))
	v646 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))))
	v647 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4))))
	v653 = v646 & base.I32_wrap_i64(int64(base.Ui64(v647-v638)>>(uint(v640)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))) = uint16(v653)
	v657 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 14, 2))))
	v659 = v657 + (v645 + v632)
	v660 = int32(2)
	v661 = v630 - v660
	if v660 < v661 {
		v628 = v628 - int32(8)
		v630 = v661
		v632 = v659
		goto L166
	} else {
		goto L168
	}
L167:
	;
	v671 = v659
	goto L160
L168:
	;
	goto L167
L169:
	;
	if l7 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	if v772 != 0 {
		goto L204
	} else {
		goto L205
	}
L171:
	;
	v690 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v690 != 0 {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	goto L173
L173:
	;
	v756 = v13 + int32(4128)
	v758 = v13 + int32(2064)
	v760 = int32(-98)
	if v756 == int32(0) {
		v771 = v760
		goto L199
	} else {
		goto L200
	}
L174:
	;
	v691 = l0 + int32(4120)
	goto L176
L175:
	;
	v691 = l0
	goto L176
L176:
	;
	if v691 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v753 = base.I32_div_s(v749+int32(31), int32(32))
	v754 = F_sp_exptmod_ex(m, v13+int32(4128), v13+int32(2064), v753, l0, v13)
	mBase = m.M
	v772 = v754
	goto L170
L178:
	;
	v749 = int32(0)
	goto L177
L179:
	;
	goto L180
L180:
	;
	v698 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 2))))
	if v698 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v749 = int32(0)
	goto L177
L182:
	;
	goto L183
L183:
	;
	v711 = v698<<(uint(int32(2))%32) + v691 + int32(4)
	v713 = v698 << (uint(int32(5)) % 32)
	v714 = v698 + int32(1)
	goto L185
L184:
	;
	if base.Ui32(v715) <= base.Ui32(int32(65535)) {
		goto L189
	} else {
		goto L190
	}
L185:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
	if v715 != 0 {
		goto L184
	} else {
		goto L187
	}
L186:
	;
	v749 = int32(0)
	goto L177
L187:
	;
	v721 = v714 - int32(1)
	if int32(2) <= v721 {
		v711 = v711 - int32(4)
		v713 = v713 - int32(32)
		v714 = v721
		goto L185
	} else {
		goto L188
	}
L188:
	;
	goto L186
L189:
	;
	v749 = v713 - base.I32_clz(v715)
	goto L177
L190:
	;
	goto L191
L191:
	;
	if int32(0) <= v715 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v732 = v715
	v733 = v713
	goto L195
L193:
	;
	v743 = v713
	goto L194
L194:
	;
	v749 = v743
	goto L177
L195:
	;
	v735 = int32(1)
	v736 = v733 - v735
	v738 = v732 << (uint(v735) % 32)
	if int32(0) <= v738 {
		v732 = v738
		v733 = v736
		goto L195
	} else {
		goto L197
	}
L196:
	;
	v743 = v736
	goto L194
L197:
	;
	goto L196
L198:
	;
	v772 = v771
	goto L170
L199:
	;
	goto L198
L200:
	;
	if v758 == int32(0) {
		v771 = v760
		goto L199
	} else {
		goto L201
	}
L201:
	;
	if l0 == int32(0) {
		v771 = v760
		goto L199
	} else {
		goto L202
	}
L202:
	;
	if v13 == int32(0) {
		v771 = v760
		goto L199
	} else {
		goto L203
	}
L203:
	;
	v769 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 2))))
	v770 = F_sp_exptmod_ex(m, v756, v758, v769, l0, v13)
	mBase = m.M
	v771 = v770
	goto L199
L204:
	;
	v1233 = int32(-112)
	goto L109
L205:
	;
	goto L206
L206:
	;
	v774 = int32(1)
	v776 = int32(-1)
	if v13 == int32(0) {
		v799 = v776
		goto L208
	} else {
		goto L209
	}
L207:
	;
	if v802 == int32(0) {
		goto L224
	} else {
		goto L225
	}
L208:
	;
	v802 = v799
	goto L207
L209:
	;
	v779 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	if v779 == int32(1) {
		v799 = v776
		goto L208
	} else {
		goto L210
	}
L210:
	;
	v782 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v782) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v802 = int32(1)
	goto L207
L212:
	;
	goto L213
L213:
	;
	if v782 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	goto L217
L215:
	;
	goto L216
L216:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if base.Ui32(v774) < base.Ui32(v792) {
		v799 = int32(1)
		goto L208
	} else {
		goto L220
	}
L217:
	;
	goto L219
L219:
	;
	v802 = int32(-1)
	goto L207
L220:
	;
	if base.Ui32(v792) < base.Ui32(v774) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v797 = int32(-1)
	goto L223
L222:
	;
	v797 = int32(0)
	goto L223
L223:
	;
	v799 = v797
	goto L208
L224:
	;
	v1233 = int32(-98)
	goto L109
L225:
	;
	goto L226
L226:
	;
	if l7 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v807 = int32(0)
	v814 = m.G0
	v816 = v814 - int32(16)
	v817 = int32(-98)
	if v13 == v807 {
		v899 = v817
		goto L231
	} else {
		goto L232
	}
L228:
	;
	goto L229
L229:
	;
	v906 = int32(0)
	v918 = int32(-98)
	if v13 == v906 {
		v1147 = v918
		goto L245
	} else {
		goto L246
	}
L230:
	;
	v1233 = v899
	goto L109
L231:
	;
	goto L230
L232:
	;
	if l1 == int32(0) {
		v899 = v817
		goto L231
	} else {
		goto L233
	}
L233:
	;
	if v806 < int32(0) {
		v899 = v817
		goto L231
	} else {
		goto L234
	}
L234:
	;
	v824 = int32(0)
	if v806 == v824 {
		v899 = v824
		goto L231
	} else {
		goto L235
	}
L235:
	;
	v834 = int32(255)
	v835 = v806 - int32(4)
	v836 = v807
	goto L237
L236:
	;
	v899 = int32(0)
	goto L231
L237:
	;
	v842 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	v843 = l1 + v835
	v846 = int32(2)
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8)+v836<<(uint(v846)%32))), 0, 4)))
	v850 = v849 & v834
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843+int32(3))), 0, 1))) = uint8(v850)
	v858 = int32(base.Ui32(v842-v836-v846)>>(uint(int32(31))%32)) - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 15, 1))) = uint8(v858)
	if v835 == int32(-3) {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 15, 1))))
	goto L236
L239:
	;
	goto L238
L240:
	;
	v866 = int32(base.Ui32(v849)>>(uint(int32(8))%32)) & v834
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843+int32(2))), 0, 1))) = uint8(v866)
	if v835 == int32(-2) {
		goto L239
	} else {
		goto L241
	}
L241:
	;
	v874 = int32(base.Ui32(v849)>>(uint(int32(16))%32)) & v834
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843+int32(1))), 0, 1))) = uint8(v874)
	if v835 == int32(-1) {
		goto L239
	} else {
		goto L242
	}
L242:
	;
	v880 = int32(base.Ui32(v849)>>(uint(int32(24))%32)) & v834
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 1))) = uint8(v880)
	v882 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 15, 1))))
	v883 = v834 & v882
	v888 = v835 - int32(4)
	if v888 != int32(-4) {
		v834 = v883
		v835 = v888
		v836 = v883&int32(1) + v836
		goto L237
	} else {
		goto L243
	}
L243:
	;
	goto L236
L244:
	;
	if v1169 != 0 {
		v1233 = v1169
		goto L109
	} else {
		goto L292
	}
L245:
	;
	v1169 = v1147
	goto L244
L246:
	;
	v921 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if v921 == int32(0) {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	if l1 == int32(0) {
		v1147 = v918
		goto L245
	} else {
		goto L263
	}
L248:
	;
	v985 = v906
	goto L247
L249:
	;
	goto L250
L250:
	;
	v935 = v921 << (uint(int32(5)) % 32)
	v936 = v921 + int32(1)
	v937 = v921<<(uint(int32(2))%32) + v13 + int32(4)
	goto L252
L251:
	;
	if base.Ui32(v947) <= base.Ui32(int32(65535)) {
		goto L256
	} else {
		goto L257
	}
L252:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 4)))
	if v947 != 0 {
		goto L251
	} else {
		goto L254
	}
L253:
	;
	v985 = int32(0)
	goto L247
L254:
	;
	v953 = v936 - int32(1)
	if int32(2) <= v953 {
		v935 = v935 - int32(32)
		v936 = v953
		v937 = v937 - int32(4)
		goto L252
	} else {
		goto L255
	}
L255:
	;
	goto L253
L256:
	;
	v985 = v935 - base.I32_clz(v947)
	goto L247
L257:
	;
	goto L258
L258:
	;
	if v947 < int32(0) {
		v985 = v935
		goto L247
	} else {
		goto L259
	}
L259:
	;
	v965 = v935
	v968 = v947
	goto L260
L260:
	;
	v977 = int32(1)
	v978 = v965 - v977
	v980 = v968 << (uint(v977) % 32)
	if int32(0) <= v980 {
		v965 = v978
		v968 = v980
		goto L260
	} else {
		goto L262
	}
L261:
	;
	v985 = v978
	goto L247
L262:
	;
	goto L261
L263:
	;
	v1002 = (v985 + int32(7)) >> (uint(int32(3)) % 32)
	if v1002 < int32(0) {
		v1147 = v918
		goto L245
	} else {
		goto L264
	}
L264:
	;
	if v1002 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	v1136 = int32(0)
	if v1125 == v1136 {
		v1147 = v1136
		goto L245
	} else {
		goto L291
	}
L266:
	;
	if v1002 != 0 {
		v1125 = v1002
		goto L265
	} else {
		goto L290
	}
L267:
	;
	if v921 == int32(0) {
		goto L266
	} else {
		goto L268
	}
L268:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1002-int32(1))), 0, 1))) = uint8(v1013)
	v1016 = int32(base.Ui32(v1013) >> (uint(int32(8)) % 32))
	v1017 = int32(2)
	v1020 = int32(base.Ui32(v1002+v1017) >> (uint(v1017) % 32))
	if v1020 != 0 {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	v1112 = int32(-98)
	if v1102 != 0 {
		goto L284
	} else {
		goto L285
	}
L270:
	;
	v1029 = int32(0)
	v1033 = v1029
	v1035 = v1016
	v1036 = v1013
	v1037 = v1029
	v1039 = int32(-1)
	v1040 = l1 - int32(5)
	goto L273
L271:
	;
	v1088 = v1016
	goto L272
L272:
	;
	v1102 = v1088
	v1104 = v1020
	goto L269
L273:
	;
	v1045 = v1002 + v1040
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045+int32(3))), 0, 1))) = uint8(v1035)
	v1050 = int32(base.Ui32(v1036) >> (uint(int32(16)) % 32))
	if v1033 == v1002-int32(2) {
		v1102 = v1050
		v1104 = v1037
		goto L269
	} else {
		goto L275
	}
L274:
	;
	v1088 = v1082
	goto L272
L275:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045+int32(2))), 0, 1))) = uint8(v1050)
	v1056 = int32(base.Ui32(v1036) >> (uint(int32(24)) % 32))
	if base.Ui32(v1002+v1039) < base.Ui32(int32(3)) {
		v1102 = v1056
		v1104 = v1037
		goto L269
	} else {
		goto L276
	}
L276:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045+int32(1))), 0, 1))) = uint8(v1056)
	if v1033 == v1002-int32(4) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1102 = int32(0)
	v1104 = v1037
	goto L269
L278:
	;
	goto L279
L279:
	;
	v1066 = v1037 + int32(1)
	v1067 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if base.Ui32(v1067) <= base.Ui32(v1066) {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v1125 = v1002 - v1033 - int32(4)
	goto L265
L281:
	;
	goto L282
L282:
	;
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033+(v13+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 0, 1))) = uint8(v1073)
	v1075 = int32(4)
	v1082 = int32(base.Ui32(v1073) >> (uint(int32(8)) % 32))
	if v1066 != v1020 {
		v1033 = v1033 + v1075
		v1035 = v1082
		v1036 = v1073
		v1037 = v1066
		v1039 = v1039 - v1075
		v1040 = v1040 - v1075
		goto L273
	} else {
		goto L283
	}
L283:
	;
	goto L274
L284:
	;
	v1115 = v1112
	goto L286
L285:
	;
	v1115 = int32(0)
	goto L286
L286:
	;
	v1116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if base.Ui32(v1104) < base.Ui32(v1116-int32(1)) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1120 = v1112
	goto L289
L288:
	;
	v1120 = v1115
	goto L289
L289:
	;
	v1169 = v1120
	goto L244
L290:
	;
	v1169 = int32(0)
	goto L244
L291:
	;
	base.MemoryFill(m, l1, int32(0), v1125)
	v1147 = v1136
	goto L245
L292:
	;
	v1170 = int32(0)
	if v13 == v1170 {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1230
	v1233 = int32(0)
	goto L109
L294:
	;
	v1230 = int32(0)
	goto L293
L295:
	;
	goto L296
L296:
	;
	v1176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if v1176 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	v1230 = (v1220 + int32(7)) >> (uint(int32(3)) % 32)
	goto L293
L298:
	;
	v1220 = v1170
	goto L297
L299:
	;
	goto L300
L300:
	;
	v1188 = v1176<<(uint(int32(2))%32) + v13 + int32(4)
	v1190 = v1176 << (uint(int32(5)) % 32)
	v1191 = v1176 + int32(1)
	goto L302
L301:
	;
	if base.Ui32(v1192) <= base.Ui32(int32(65535)) {
		goto L306
	} else {
		goto L307
	}
L302:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1188)), 0, 4)))
	if v1192 != 0 {
		goto L301
	} else {
		goto L304
	}
L303:
	;
	v1220 = int32(0)
	goto L297
L304:
	;
	v1198 = v1191 - int32(1)
	if int32(2) <= v1198 {
		v1188 = v1188 - int32(4)
		v1190 = v1190 - int32(32)
		v1191 = v1198
		goto L302
	} else {
		goto L305
	}
L305:
	;
	goto L303
L306:
	;
	v1220 = v1190 - base.I32_clz(v1192)
	goto L297
L307:
	;
	goto L308
L308:
	;
	if v1192 < int32(0) {
		v1220 = v1190
		goto L297
	} else {
		goto L309
	}
L309:
	;
	v1209 = v1192
	v1210 = v1190
	goto L310
L310:
	;
	v1212 = int32(1)
	v1213 = v1210 - v1212
	v1215 = v1209 << (uint(v1212) % 32)
	if int32(0) <= v1215 {
		v1209 = v1215
		v1210 = v1213
		goto L310
	} else {
		goto L312
	}
L311:
	;
	v1220 = v1213
	goto L297
L312:
	;
	goto L311
L313:
	;
	v1319 = v13 + int32(4128)
	if v1319 != 0 {
		goto L340
	} else {
		goto L341
	}
L314:
	;
	v1237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 2))))
	v1239 = v1237 << (uint(int32(2)) % 32)
	v1240 = base.AtomicFence(m)
	v1242 = v13 + int32(8)
	if v1242&int32(3) == int32(0) {
		v1285 = v1239
		v1286 = v1242
		goto L318
	} else {
		goto L319
	}
L315:
	;
	goto L316
L316:
	;
	goto L313
L317:
	;
	v1309 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v1309)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v1309
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v1309)
	goto L316
L318:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1285) {
		goto L330
	} else {
		goto L331
	}
L319:
	;
	if v1237 == int32(0) {
		goto L317
	} else {
		goto L320
	}
L320:
	;
	v1249 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))) = uint8(v1249)
	v1252 = v13 + int32(9)
	if v1252&int32(3) == v1249 {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1285 = v1239 - int32(1)
	v1286 = v1252
	goto L318
L322:
	;
	goto L323
L323:
	;
	v1259 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 9, 1))) = uint8(v1259)
	v1262 = v13 + int32(10)
	if v1262&int32(3) == v1259 {
		goto L324
	} else {
		goto L325
	}
L324:
	;
	v1285 = v1239 - int32(2)
	v1286 = v1262
	goto L318
L325:
	;
	goto L326
L326:
	;
	v1269 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10, 1))) = uint8(v1269)
	v1272 = v13 + int32(11)
	if v1272&int32(3) == v1269 {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v1285 = v1239 - int32(3)
	v1286 = v1272
	goto L318
L328:
	;
	goto L329
L329:
	;
	v1279 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))) = uint8(v1279)
	v1285 = v1239 - int32(4)
	v1286 = v13 + int32(12)
	goto L318
L330:
	;
	v1290 = v1285 & int32(-4)
	if v1290 != 0 {
		goto L333
	} else {
		goto L334
	}
L331:
	;
	v1296 = v1285
	v1297 = v1286
	goto L332
L332:
	;
	if v1296 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L333:
	;
	base.MemoryFill(m, v1286, int32(0), v1290)
	goto L335
L334:
	;
	goto L335
L335:
	;
	v1296 = v1285 & int32(3)
	v1297 = v1286 + v1290
	goto L332
L336:
	;
	v1305 = base.AtomicFence(m)
	goto L317
L337:
	;
	if v1296 == int32(0) {
		goto L336
	} else {
		goto L338
	}
L338:
	;
	base.MemoryFill(m, v1297, int32(0), v1296)
	goto L336
L339:
	;
	v1341 = v13 + int32(2064)
	if v1341 != 0 {
		goto L347
	} else {
		goto L348
	}
L340:
	;
	v1321 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 0, 2))))
	if v1321 == int32(0) {
		goto L343
	} else {
		goto L344
	}
L341:
	;
	goto L342
L342:
	;
	goto L339
L343:
	;
	v1333 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 0, 2))) = uint16(v1333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 8, 4))) = v1333
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 4, 1))) = uint8(v1333)
	goto L342
L344:
	;
	v1325 = v1321 << (uint(int32(2)) % 32)
	if v1325 == int32(0) {
		goto L343
	} else {
		goto L345
	}
L345:
	;
	base.MemoryFill(m, v13+int32(4136), int32(0), v1325)
	goto L343
L346:
	;
	v1426 = v1233
	goto L1
L347:
	;
	v1345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 2, 2))))
	v1347 = v1345 << (uint(int32(2)) % 32)
	v1348 = base.AtomicFence(m)
	v1350 = v13 + int32(2072)
	if v1350&int32(3) == int32(0) {
		v1393 = v1347
		v1394 = v1350
		goto L351
	} else {
		goto L352
	}
L348:
	;
	goto L349
L349:
	;
	goto L346
L350:
	;
	v1417 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 2))) = uint16(v1417)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 8, 4))) = v1417
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 4, 1))) = uint8(v1417)
	goto L349
L351:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1393) {
		goto L363
	} else {
		goto L364
	}
L352:
	;
	if v1345 == int32(0) {
		goto L350
	} else {
		goto L353
	}
L353:
	;
	v1357 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 8, 1))) = uint8(v1357)
	v1360 = v13 + int32(2073)
	if v1360&int32(3) == v1357 {
		goto L354
	} else {
		goto L355
	}
L354:
	;
	v1393 = v1347 - int32(1)
	v1394 = v1360
	goto L351
L355:
	;
	goto L356
L356:
	;
	v1367 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 9, 1))) = uint8(v1367)
	v1370 = v13 + int32(2074)
	if v1370&int32(3) == v1367 {
		goto L357
	} else {
		goto L358
	}
L357:
	;
	v1393 = v1347 - int32(2)
	v1394 = v1370
	goto L351
L358:
	;
	goto L359
L359:
	;
	v1377 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 10, 1))) = uint8(v1377)
	v1380 = v13 + int32(2075)
	if v1380&int32(3) == v1377 {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v1393 = v1347 - int32(3)
	v1394 = v1380
	goto L351
L361:
	;
	goto L362
L362:
	;
	v1387 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 11, 1))) = uint8(v1387)
	v1393 = v1347 - int32(4)
	v1394 = v13 + int32(2076)
	goto L351
L363:
	;
	v1398 = v1393 & int32(-4)
	if v1398 != 0 {
		goto L366
	} else {
		goto L367
	}
L364:
	;
	v1404 = v1393
	v1405 = v1394
	goto L365
L365:
	;
	if v1404 == int32(0) {
		goto L369
	} else {
		goto L370
	}
L366:
	;
	base.MemoryFill(m, v1394, int32(0), v1398)
	goto L368
L367:
	;
	goto L368
L368:
	;
	v1404 = v1393 & int32(3)
	v1405 = v1394 + v1398
	goto L365
L369:
	;
	v1413 = base.AtomicFence(m)
	goto L350
L370:
	;
	if v1404 == int32(0) {
		goto L369
	} else {
		goto L371
	}
L371:
	;
	base.MemoryFill(m, v1405, int32(0), v1404)
	goto L369
}
func F_wc_DhAgree_ct(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	v10 = int32(-173)
	if l0 == int32(0) {
		v168 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v168
L2:
	;
	if l1 == int32(0) {
		v168 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v168 = v10
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v168 = v10
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l5 == int32(0) {
		v168 = v10
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v22 = int32(0)
	if l0 == v22 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v83) < base.Ui32(v82) {
		v168 = int32(-132)
		goto L1
	} else {
		goto L27
	}
L8:
	;
	v82 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v28 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v82 = (v72 + int32(7)) >> (uint(int32(3)) % 32)
	goto L7
L12:
	;
	v72 = v22
	goto L11
L13:
	;
	goto L14
L14:
	;
	v40 = v28<<(uint(int32(2))%32) + l0 + int32(4)
	v42 = v28 << (uint(int32(5)) % 32)
	v43 = v28 + int32(1)
	goto L16
L15:
	;
	if base.Ui32(v44) <= base.Ui32(int32(65535)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v44 != 0 {
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v72 = int32(0)
	goto L11
L18:
	;
	v50 = v43 - int32(1)
	if int32(2) <= v50 {
		v40 = v40 - int32(4)
		v42 = v42 - int32(32)
		v43 = v50
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v72 = v42 - base.I32_clz(v44)
	goto L11
L21:
	;
	goto L22
L22:
	;
	if v44 < int32(0) {
		v72 = v42
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v61 = v44
	v62 = v42
	goto L24
L24:
	;
	v64 = int32(1)
	v65 = v62 - v64
	v67 = v61 << (uint(v64) % 32)
	if int32(0) <= v67 {
		v61 = v67
		v62 = v65
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v72 = v65
	goto L11
L26:
	;
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v82
	v89 = m.G0
	v91 = v89 - int32(6192)
	m.G0 = v91
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v93 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v168 = v164
	goto L1
L29:
	;
	m.G0 = v91 + int32(6192)
	goto L28
L30:
	;
	v100 = int32(0)
	v103 = F__ffc_validate_public_key(m, l0, l5, l6, v100, v100, int32(1))
	mBase = m.M
	if v103 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v96&int32(1) != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v164 = int32(-98)
	goto L29
L33:
	;
	v164 = int32(-243)
	goto L29
L34:
	;
	goto L35
L35:
	;
	v109 = int32(0)
	v112 = F_sp_init_multi(m, v91+int32(2064), v91+int32(4128), v91, v109, v109, v109)
	mBase = m.M
	if v112 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v164 = int32(-110)
	goto L29
L37:
	;
	goto L38
L38:
	;
	goto L39
L39:
	;
	F_sp_forcezero(m, v91+int32(2064))
	mBase = m.M
	goto L41
L41:
	;
	v117 = int32(-111)
	v120 = F_sp_read_unsigned_bin(m, v91+int32(2064), l3, l4)
	mBase = m.M
	if v120 != 0 {
		v156 = v117
		goto L42
	} else {
		goto L43
	}
L42:
	;
	F_sp_forcezero(m, v91)
	mBase = m.M
	F_sp_clear(m, v91+int32(4128))
	mBase = m.M
	F_sp_forcezero(m, v91+int32(2064))
	mBase = m.M
	v164 = v156
	goto L29
L43:
	;
	v123 = F_sp_read_unsigned_bin(m, v91+int32(4128), l5, l6)
	mBase = m.M
	if v123 != 0 {
		v156 = v117
		goto L42
	} else {
		goto L44
	}
L44:
	;
	goto L46
L45:
	;
	if v137 != 0 {
		goto L52
	} else {
		goto L53
	}
L46:
	;
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v130 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v131 = l0 + int32(4120)
	goto L51
L50:
	;
	v131 = l0
	goto L51
L51:
	;
	v132 = F_sp_count_bits(m, v131)
	mBase = m.M
	v136 = base.I32_div_s(v132+int32(31), int32(32))
	v137 = F_sp_exptmod_ex(m, v91+int32(4128), v91+int32(2064), v136, l0, v91)
	mBase = m.M
	goto L45
L52:
	;
	v156 = int32(-112)
	goto L42
L53:
	;
	goto L54
L54:
	;
	v146 = F_sp_cmp_d(m, v91, int32(1))
	mBase = m.M
	if v146 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v156 = int32(-98)
	goto L42
L56:
	;
	goto L57
L57:
	;
	goto L58
L58:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v151 = F_sp_to_unsigned_bin_len_ct(m, v91, l1, v150)
	mBase = m.M
	v156 = v151
	goto L42
}
func F_wc_DhCheckKeyPair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v204 int64
	_ = v204
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int64
	_ = v237
	var v238 int64
	_ = v238
	var v240 int64
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v404 int64
	_ = v404
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v437 int64
	_ = v437
	var v438 int64
	_ = v438
	var v440 int64
	_ = v440
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int64
	_ = v447
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v471 int32
	_ = v471
	var v478 int32
	_ = v478
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v697 int32
	_ = v697
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v717 int32
	_ = v717
	var v724 int32
	_ = v724
	v8 = m.G0
	v10 = v8 - int32(6192)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v724 = v12
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(6192)
	return v724
L2:
	;
	if l1 == int32(0) {
		v724 = v12
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 == int32(0) {
		v724 = v12
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v19 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v27 = v10 + int32(4128)
	v29 = v10 + int32(2064)
	if v27 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v22&int32(1) != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v724 = int32(-98)
	goto L1
L8:
	;
	goto L28
L9:
	;
	v33 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v33
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 1))) = uint8(v33)
	v39 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2, 2))) = uint16(v39)
	goto L11
L10:
	;
	goto L11
L11:
	;
	if v29 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v41 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 2))) = uint16(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v41
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 1))) = uint8(v41)
	v47 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2, 2))) = uint16(v47)
	goto L14
L13:
	;
	goto L14
L14:
	;
	if v10 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v49 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v49)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v49
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v49)
	v55 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))) = uint16(v55)
	goto L17
L16:
	;
	goto L17
L17:
	;
	goto L19
L19:
	;
	goto L20
L20:
	;
	goto L22
L22:
	;
	goto L23
L23:
	;
	goto L25
L25:
	;
	goto L26
L26:
	;
	goto L8
L28:
	;
	goto L29
L29:
	;
	v83 = int32(-111)
	v85 = v10 + int32(4128)
	v92 = m.G0
	v94 = v92 - int32(16)
	v95 = int32(-98)
	if v85 == int32(0) {
		v278 = v95
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v597 = v10 + int32(2064)
	if v597 != 0 {
		goto L128
	} else {
		goto L129
	}
L31:
	;
	if v278 != 0 {
		v595 = v83
		goto L30
	} else {
		goto L60
	}
L32:
	;
	goto L31
L33:
	;
	if l2 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v99 = l1
	goto L36
L35:
	;
	v99 = int32(1)
	goto L36
L36:
	;
	if v99 == int32(0) {
		v278 = v95
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 2))))
	if base.Ui32(v102<<(uint(int32(2))%32)) < base.Ui32(l2) {
		v278 = v95
		goto L32
	} else {
		goto L38
	}
L38:
	;
	v107 = l2 + int32(3)
	v109 = int32(base.Ui32(v107) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))) = uint16(v109)
	v112 = l2 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l2) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v120 = v107
	v124 = v10 + int32(4136)
	goto L42
L40:
	;
	v154 = v112
	goto L41
L41:
	;
	v158 = int32(0)
	if v158 <= v154 {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v120-int32(7))), 0, 4)))
	v135 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(base.Ui32((v129^base.I32_rotr(v129, int32(16)))&int32(-16711936))>>(uint(v135)%32)) ^ base.I32_rotr(v129, v135)
	v141 = int32(4)
	v144 = v120 - v141
	if base.Ui32(int32(6)) < base.Ui32(v144) {
		v120 = v144
		v124 = v124 + v141
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v154 = v144 - int32(4)
	goto L41
L44:
	;
	goto L43
L45:
	;
	v162 = v10 + int32(4136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v109<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v154 - int32(1) {
	case 0:
		goto L49
	case 1:
		goto L50
	default:
		goto L48
	}
L46:
	;
	v187 = v109
	goto L47
L47:
	;
	v188 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))) = uint16(v188)
	v191 = v187 & v188
	if v191 == int32(0) {
		v271 = v158
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v112)), 0, 1))) = uint8(v183)
	v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))))
	v187 = v185
	goto L47
L49:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v162-int32(2))), 0, 1))) = uint8(v180)
	goto L48
L50:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v162-int32(3))), 0, 1))) = uint8(v175)
	goto L49
L51:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))) = uint16(v271)
	v278 = int32(0)
	goto L32
L52:
	;
	if v187&int32(1) != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))))
	v200 = v191 - int32(1)
	v204 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4136)+v200<<(uint(int32(2))%32))), 0, 4))))
	v210 = v196 & base.I32_wrap_i64(int64(base.Ui64(v204-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))) = uint16(v210)
	v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))))
	v214 = v200
	v215 = v212 + v187
	goto L55
L54:
	;
	v214 = v191
	v215 = v187
	goto L55
L55:
	;
	if v187&int32(65535) == int32(1) {
		v271 = v215
		goto L51
	} else {
		goto L56
	}
L56:
	;
	v220 = int32(2)
	v228 = v85 + v214<<(uint(v220)%32)
	v230 = v214 + v220
	v232 = v215
	goto L57
L57:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))))
	v237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(4))), 0, 4))))
	v238 = int64(1)
	v240 = int64(32)
	v243 = v234 & base.I32_wrap_i64(int64(base.Ui64(v237-v238)>>(uint(v240)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))) = uint16(v243)
	v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))))
	v246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))))
	v247 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))))
	v253 = v246 & base.I32_wrap_i64(int64(base.Ui64(v247-v238)>>(uint(v240)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))) = uint16(v253)
	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 14, 2))))
	v259 = v257 + (v245 + v232)
	v260 = int32(2)
	v261 = v230 - v260
	if v260 < v261 {
		v228 = v228 - int32(8)
		v230 = v261
		v232 = v259
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v271 = v259
	goto L51
L59:
	;
	goto L58
L60:
	;
	v285 = v10 + int32(2064)
	v292 = m.G0
	v294 = v292 - int32(16)
	v295 = int32(-98)
	if v285 == int32(0) {
		v478 = v295
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v478 != 0 {
		v595 = v83
		goto L30
	} else {
		goto L90
	}
L62:
	;
	goto L61
L63:
	;
	if l4 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v299 = l3
	goto L66
L65:
	;
	v299 = int32(1)
	goto L66
L66:
	;
	if v299 == int32(0) {
		v478 = v295
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 2, 2))))
	if base.Ui32(v302<<(uint(int32(2))%32)) < base.Ui32(l4) {
		v478 = v295
		goto L62
	} else {
		goto L68
	}
L68:
	;
	v307 = l4 + int32(3)
	v309 = int32(base.Ui32(v307) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))) = uint16(v309)
	v312 = l4 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l4) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v320 = v307
	v324 = v10 + int32(2072)
	goto L72
L70:
	;
	v354 = v312
	goto L71
L71:
	;
	v358 = int32(0)
	if v358 <= v354 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v320-int32(7))), 0, 4)))
	v335 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4))) = int32(base.Ui32((v329^base.I32_rotr(v329, int32(16)))&int32(-16711936))>>(uint(v335)%32)) ^ base.I32_rotr(v329, v335)
	v341 = int32(4)
	v344 = v320 - v341
	if base.Ui32(int32(6)) < base.Ui32(v344) {
		v320 = v344
		v324 = v324 + v341
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v354 = v344 - int32(4)
	goto L71
L74:
	;
	goto L73
L75:
	;
	v362 = v10 + int32(2072)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v309<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v354 - int32(1) {
	case 0:
		goto L79
	case 1:
		goto L80
	default:
		goto L78
	}
L76:
	;
	v387 = v309
	goto L77
L77:
	;
	v388 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))) = uint16(v388)
	v391 = v387 & v388
	if v391 == int32(0) {
		v471 = v358
		goto L81
	} else {
		goto L82
	}
L78:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v312)), 0, 1))) = uint8(v383)
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))))
	v387 = v385
	goto L77
L79:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v362-int32(2))), 0, 1))) = uint8(v380)
	goto L78
L80:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v362-int32(3))), 0, 1))) = uint8(v375)
	goto L79
L81:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))) = uint16(v471)
	v478 = int32(0)
	goto L62
L82:
	;
	if v387&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v396 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v400 = v391 - int32(1)
	v404 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(2072)+v400<<(uint(int32(2))%32))), 0, 4))))
	v410 = v396 & base.I32_wrap_i64(int64(base.Ui64(v404-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))) = uint16(v410)
	v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v414 = v400
	v415 = v412 + v387
	goto L85
L84:
	;
	v414 = v391
	v415 = v387
	goto L85
L85:
	;
	if v387&int32(65535) == int32(1) {
		v471 = v415
		goto L81
	} else {
		goto L86
	}
L86:
	;
	v420 = int32(2)
	v428 = v285 + v414<<(uint(v420)%32)
	v430 = v414 + v420
	v432 = v415
	goto L87
L87:
	;
	v434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v437 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+int32(4))), 0, 4))))
	v438 = int64(1)
	v440 = int64(32)
	v443 = v434 & base.I32_wrap_i64(int64(base.Ui64(v437-v438)>>(uint(v440)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))) = uint16(v443)
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v447 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4))))
	v453 = v446 & base.I32_wrap_i64(int64(base.Ui64(v447-v438)>>(uint(v440)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))) = uint16(v453)
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 14, 2))))
	v459 = v457 + (v445 + v432)
	v460 = int32(2)
	v461 = v430 - v460
	if v460 < v461 {
		v428 = v428 - int32(8)
		v430 = v461
		v432 = v459
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v471 = v459
	goto L81
L89:
	;
	goto L88
L90:
	;
	v486 = l0 + int32(2060)
	v488 = v10 + int32(2064)
	v490 = int32(-98)
	if v486 == int32(0) {
		v501 = v490
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if v501 != 0 {
		v595 = int32(-112)
		goto L30
	} else {
		goto L97
	}
L92:
	;
	goto L91
L93:
	;
	if v488 == int32(0) {
		v501 = v490
		goto L92
	} else {
		goto L94
	}
L94:
	;
	if l0 == int32(0) {
		v501 = v490
		goto L92
	} else {
		goto L95
	}
L95:
	;
	if v10 == int32(0) {
		v501 = v490
		goto L92
	} else {
		goto L96
	}
L96:
	;
	v499 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))))
	v500 = F_sp_exptmod_ex(m, v486, v488, v499, l0, v10)
	mBase = m.M
	v501 = v500
	goto L92
L97:
	;
	v505 = v10 + int32(4128)
	if v10 == v505 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	if v593 != 0 {
		goto L124
	} else {
		goto L125
	}
L99:
	;
	v593 = int32(0)
	goto L98
L100:
	;
	goto L101
L101:
	;
	v513 = int32(-1)
	if v10 == int32(0) {
		v582 = v513
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v593 = v582
	goto L98
L103:
	;
	if v505 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v593 = int32(1)
	goto L98
L105:
	;
	goto L106
L106:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 1))))
	if base.Ui32(v520) < base.Ui32(v519) {
		v582 = v513
		goto L102
	} else {
		goto L107
	}
L107:
	;
	v522 = int32(1)
	if base.Ui32(v519) < base.Ui32(v520) {
		v582 = v522
		goto L102
	} else {
		goto L108
	}
L108:
	;
	v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	v525 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 2))))
	if base.Ui32(v525) < base.Ui32(v524) {
		v570 = v522
		goto L109
	} else {
		goto L110
	}
L109:
	;
	if v519 == int32(1) {
		goto L121
	} else {
		goto L122
	}
L110:
	;
	if base.Ui32(v524) < base.Ui32(v525) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v570 = int32(-1)
	goto L109
L112:
	;
	v528 = int32(0)
	if v524 == v528 {
		v570 = v528
		goto L109
	} else {
		goto L113
	}
L113:
	;
	v536 = v524<<(uint(int32(2))%32) + int32(4)
	v539 = v10 + v536
	v540 = v505 + v536
	v545 = v524 + int32(1)
	goto L114
L114:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4)))
	if base.Ui32(v547) < base.Ui32(v546) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v570 = v528
	goto L109
L116:
	;
	v570 = int32(1)
	goto L109
L117:
	;
	goto L118
L118:
	;
	if base.Ui32(v546) < base.Ui32(v547) {
		goto L111
	} else {
		goto L119
	}
L119:
	;
	v551 = int32(4)
	v556 = v545 - int32(1)
	if int32(2) <= v556 {
		v539 = v539 - v551
		v540 = v540 - v551
		v545 = v556
		goto L114
	} else {
		goto L120
	}
L120:
	;
	goto L115
L121:
	;
	v578 = int32(0) - v570
	goto L123
L122:
	;
	v578 = v570
	goto L123
L123:
	;
	v582 = v578
	goto L102
L124:
	;
	v594 = int32(-120)
	goto L126
L125:
	;
	v594 = int32(0)
	goto L126
L126:
	;
	v595 = v594
	goto L30
L127:
	;
	v683 = v10 + int32(4128)
	if v683 != 0 {
		goto L154
	} else {
		goto L155
	}
L128:
	;
	v601 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 2, 2))))
	v603 = v601 << (uint(int32(2)) % 32)
	v604 = base.AtomicFence(m)
	v606 = v10 + int32(2072)
	if v606&int32(3) == int32(0) {
		v649 = v603
		v650 = v606
		goto L132
	} else {
		goto L133
	}
L129:
	;
	goto L130
L130:
	;
	goto L127
L131:
	;
	v673 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 2))) = uint16(v673)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 8, 4))) = v673
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 4, 1))) = uint8(v673)
	goto L130
L132:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v649) {
		goto L144
	} else {
		goto L145
	}
L133:
	;
	if v601 == int32(0) {
		goto L131
	} else {
		goto L134
	}
L134:
	;
	v613 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 8, 1))) = uint8(v613)
	v616 = v10 + int32(2073)
	if v616&int32(3) == v613 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v649 = v603 - int32(1)
	v650 = v616
	goto L132
L136:
	;
	goto L137
L137:
	;
	v623 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 9, 1))) = uint8(v623)
	v626 = v10 + int32(2074)
	if v626&int32(3) == v623 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v649 = v603 - int32(2)
	v650 = v626
	goto L132
L139:
	;
	goto L140
L140:
	;
	v633 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 10, 1))) = uint8(v633)
	v636 = v10 + int32(2075)
	if v636&int32(3) == v633 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v649 = v603 - int32(3)
	v650 = v636
	goto L132
L142:
	;
	goto L143
L143:
	;
	v643 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 11, 1))) = uint8(v643)
	v649 = v603 - int32(4)
	v650 = v10 + int32(2076)
	goto L132
L144:
	;
	v654 = v649 & int32(-4)
	if v654 != 0 {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v660 = v649
	v661 = v650
	goto L146
L146:
	;
	if v660 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L147:
	;
	base.MemoryFill(m, v650, int32(0), v654)
	goto L149
L148:
	;
	goto L149
L149:
	;
	v660 = v649 & int32(3)
	v661 = v650 + v654
	goto L146
L150:
	;
	v669 = base.AtomicFence(m)
	goto L131
L151:
	;
	if v660 == int32(0) {
		goto L150
	} else {
		goto L152
	}
L152:
	;
	base.MemoryFill(m, v661, int32(0), v660)
	goto L150
L153:
	;
	if v10 != 0 {
		goto L161
	} else {
		goto L162
	}
L154:
	;
	v685 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 2))))
	if v685 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	goto L156
L156:
	;
	goto L153
L157:
	;
	v697 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 2))) = uint16(v697)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 8, 4))) = v697
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 1))) = uint8(v697)
	goto L156
L158:
	;
	v689 = v685 << (uint(int32(2)) % 32)
	if v689 == int32(0) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	base.MemoryFill(m, v10+int32(4136), int32(0), v689)
	goto L157
L160:
	;
	v724 = v595
	goto L1
L161:
	;
	v705 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if v705 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	goto L163
L163:
	;
	goto L160
L164:
	;
	v717 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v717)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v717
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v717)
	goto L163
L165:
	;
	v709 = v705 << (uint(int32(2)) % 32)
	if v709 == int32(0) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	base.MemoryFill(m, v10+int32(8), int32(0), v709)
	goto L164
}
func F_wc_DhCheckPrivKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int64
	_ = v194
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v230 int64
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v392 int64
	_ = v392
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v425 int64
	_ = v425
	var v426 int64
	_ = v426
	var v428 int64
	_ = v428
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int64
	_ = v435
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v500 int32
	_ = v500
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v582 int32
	_ = v582
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v681 int32
	_ = v681
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v814 int32
	_ = v814
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v856 int32
	_ = v856
	var v868 int32
	_ = v868
	var v873 int32
	_ = v873
	var v881 int32
	_ = v881
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v904 int32
	_ = v904
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v938 int32
	_ = v938
	var v946 int32
	_ = v946
	var v950 int32
	_ = v950
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1013 int32
	_ = v1013
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1039 int32
	_ = v1039
	var v1043 int32
	_ = v1043
	var v1053 int32
	_ = v1053
	var v1057 int32
	_ = v1057
	var v1065 int32
	_ = v1065
	var v1072 int32
	_ = v1072
	v8 = m.G0
	v10 = v8 - int32(4128)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v1072 = v12
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(4128)
	return v1072
L2:
	;
	if l1 == int32(0) {
		v1072 = v12
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = v10 + int32(2064)
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L23
L5:
	;
	v24 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v24
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))) = uint8(v24)
	v30 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 2))) = uint16(v30)
	goto L7
L6:
	;
	goto L7
L7:
	;
	if v10 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v32 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v32
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v32)
	v38 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))) = uint16(v38)
	goto L10
L9:
	;
	goto L10
L10:
	;
	goto L12
L12:
	;
	goto L13
L13:
	;
	goto L15
L15:
	;
	goto L16
L16:
	;
	goto L18
L18:
	;
	goto L19
L19:
	;
	goto L21
L21:
	;
	goto L22
L22:
	;
	goto L4
L23:
	;
	v73 = int32(-111)
	v75 = v10 + int32(2064)
	v82 = m.G0
	v84 = v82 - int32(16)
	v85 = int32(-98)
	if v75 == int32(0) {
		v268 = v85
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v967 = v10 + int32(2064)
	if v967 != 0 {
		goto L235
	} else {
		goto L236
	}
L25:
	;
	if v268 != 0 {
		v965 = v73
		goto L24
	} else {
		goto L54
	}
L26:
	;
	goto L25
L27:
	;
	if l2 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v89 = l1
	goto L30
L29:
	;
	v89 = int32(1)
	goto L30
L30:
	;
	if v89 == int32(0) {
		v268 = v85
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2, 2))))
	if base.Ui32(v92<<(uint(int32(2))%32)) < base.Ui32(l2) {
		v268 = v85
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v97 = l2 + int32(3)
	v99 = int32(base.Ui32(v97) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v99)
	v102 = l2 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l2) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v110 = v97
	v114 = v10 + int32(2072)
	goto L36
L34:
	;
	v144 = v102
	goto L35
L35:
	;
	v148 = int32(0)
	if v148 <= v144 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v110-int32(7))), 0, 4)))
	v125 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(base.Ui32((v119^base.I32_rotr(v119, int32(16)))&int32(-16711936))>>(uint(v125)%32)) ^ base.I32_rotr(v119, v125)
	v131 = int32(4)
	v134 = v110 - v131
	if base.Ui32(int32(6)) < base.Ui32(v134) {
		v110 = v134
		v114 = v114 + v131
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v144 = v134 - int32(4)
	goto L35
L38:
	;
	goto L37
L39:
	;
	v152 = v10 + int32(2072)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v99<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v144 - int32(1) {
	case 0:
		goto L43
	case 1:
		goto L44
	default:
		goto L42
	}
L40:
	;
	v177 = v99
	goto L41
L41:
	;
	v178 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))) = uint16(v178)
	v181 = v177 & v178
	if v181 == int32(0) {
		v261 = v148
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v102)), 0, 1))) = uint8(v173)
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	v177 = v175
	goto L41
L43:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v152-int32(2))), 0, 1))) = uint8(v170)
	goto L42
L44:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v152-int32(3))), 0, 1))) = uint8(v165)
	goto L43
L45:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v261)
	v268 = int32(0)
	goto L26
L46:
	;
	if v177&int32(1) != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))))
	v190 = v181 - int32(1)
	v194 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(2072)+v190<<(uint(int32(2))%32))), 0, 4))))
	v200 = v186 & base.I32_wrap_i64(int64(base.Ui64(v194-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))) = uint16(v200)
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))))
	v204 = v190
	v205 = v202 + v177
	goto L49
L48:
	;
	v204 = v181
	v205 = v177
	goto L49
L49:
	;
	if v177&int32(65535) == int32(1) {
		v261 = v205
		goto L45
	} else {
		goto L50
	}
L50:
	;
	v210 = int32(2)
	v218 = v75 + v204<<(uint(v210)%32)
	v220 = v204 + v210
	v222 = v205
	goto L51
L51:
	;
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))))
	v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(4))), 0, 4))))
	v228 = int64(1)
	v230 = int64(32)
	v233 = v224 & base.I32_wrap_i64(int64(base.Ui64(v227-v228)>>(uint(v230)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))) = uint16(v233)
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))))
	v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))))
	v237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))))
	v243 = v236 & base.I32_wrap_i64(int64(base.Ui64(v237-v228)>>(uint(v230)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))) = uint16(v243)
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 14, 2))))
	v249 = v247 + (v235 + v222)
	v250 = int32(2)
	v251 = v220 - v250
	if v250 < v251 {
		v218 = v218 - int32(8)
		v220 = v251
		v222 = v249
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v261 = v249
	goto L45
L53:
	;
	goto L52
L54:
	;
	if l3 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v519 = int32(0)
	v521 = v10 + int32(2064)
	v524 = int32(-1)
	if v521 == v519 {
		v547 = v524
		goto L108
	} else {
		goto L109
	}
L56:
	;
	v280 = m.G0
	v282 = v280 - int32(16)
	v283 = int32(-98)
	if v10 == int32(0) {
		v466 = v283
		goto L60
	} else {
		goto L61
	}
L57:
	;
	goto L58
L58:
	;
	v472 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v472 == int32(0) {
		goto L55
	} else {
		goto L89
	}
L59:
	;
	if v466 != 0 {
		v965 = v73
		goto L24
	} else {
		goto L88
	}
L60:
	;
	goto L59
L61:
	;
	if l4 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v287 = l3
	goto L64
L63:
	;
	v287 = int32(1)
	goto L64
L64:
	;
	if v287 == int32(0) {
		v466 = v283
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v290 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))))
	if base.Ui32(v290<<(uint(int32(2))%32)) < base.Ui32(l4) {
		v466 = v283
		goto L60
	} else {
		goto L66
	}
L66:
	;
	v295 = l4 + int32(3)
	v297 = int32(base.Ui32(v295) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v297)
	v300 = l4 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l4) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v308 = v295
	v312 = v10 + int32(8)
	goto L70
L68:
	;
	v342 = v300
	goto L69
L69:
	;
	v346 = int32(0)
	if v346 <= v342 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v308-int32(7))), 0, 4)))
	v323 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = int32(base.Ui32((v317^base.I32_rotr(v317, int32(16)))&int32(-16711936))>>(uint(v323)%32)) ^ base.I32_rotr(v317, v323)
	v329 = int32(4)
	v332 = v308 - v329
	if base.Ui32(int32(6)) < base.Ui32(v332) {
		v308 = v332
		v312 = v312 + v329
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v342 = v332 - int32(4)
	goto L69
L72:
	;
	goto L71
L73:
	;
	v350 = v10 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+v297<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v342 - int32(1) {
	case 0:
		goto L77
	case 1:
		goto L78
	default:
		goto L76
	}
L74:
	;
	v375 = v297
	goto L75
L75:
	;
	v376 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))) = uint16(v376)
	v379 = v375 & v376
	if v379 == int32(0) {
		v459 = v346
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+v300)), 0, 1))) = uint8(v371)
	v373 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	v375 = v373
	goto L75
L77:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v350-int32(2))), 0, 1))) = uint8(v368)
	goto L76
L78:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v350-int32(3))), 0, 1))) = uint8(v363)
	goto L77
L79:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v459)
	v466 = int32(0)
	goto L60
L80:
	;
	if v375&int32(1) != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))))
	v388 = v379 - int32(1)
	v392 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8)+v388<<(uint(int32(2))%32))), 0, 4))))
	v398 = v384 & base.I32_wrap_i64(int64(base.Ui64(v392-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))) = uint16(v398)
	v400 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))))
	v402 = v388
	v403 = v400 + v375
	goto L83
L82:
	;
	v402 = v379
	v403 = v375
	goto L83
L83:
	;
	if v375&int32(65535) == int32(1) {
		v459 = v403
		goto L79
	} else {
		goto L84
	}
L84:
	;
	v408 = int32(2)
	v416 = v10 + v402<<(uint(v408)%32)
	v418 = v402 + v408
	v420 = v403
	goto L85
L85:
	;
	v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))))
	v425 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+int32(4))), 0, 4))))
	v426 = int64(1)
	v428 = int64(32)
	v431 = v422 & base.I32_wrap_i64(int64(base.Ui64(v425-v426)>>(uint(v428)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))) = uint16(v431)
	v433 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))))
	v434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))))
	v435 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4))))
	v441 = v434 & base.I32_wrap_i64(int64(base.Ui64(v435-v426)>>(uint(v428)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))) = uint16(v441)
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 14, 2))))
	v447 = v445 + (v433 + v420)
	v448 = int32(2)
	v449 = v418 - v448
	if v448 < v449 {
		v416 = v416 - int32(8)
		v418 = v449
		v420 = v447
		goto L85
	} else {
		goto L87
	}
L86:
	;
	v459 = v447
	goto L79
L87:
	;
	goto L86
L88:
	;
	goto L55
L89:
	;
	v476 = l0 + int32(4120)
	v477 = int32(0)
	v486 = base.B2i32(v476 == v477) | base.B2i32(v10 == v477)
	if v486 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	if v514 == int32(0) {
		goto L55
	} else {
		goto L106
	}
L91:
	;
	v487 = int32(-98)
	goto L93
L92:
	;
	v487 = v477
	goto L93
L93:
	;
	v489 = base.B2i32(v476 == v10)
	if v476 == v10 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v490 = v487
	goto L96
L95:
	;
	v490 = int32(-98)
	goto L96
L96:
	;
	if v476 == v10 {
		v514 = v490
		goto L97
	} else {
		goto L98
	}
L97:
	;
	goto L90
L98:
	;
	if v486 != 0 {
		v514 = v490
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v492 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 2))))
	v493 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))))
	if base.Ui32(v493) < base.Ui32(v492) {
		v514 = int32(-98)
		goto L97
	} else {
		goto L100
	}
L100:
	;
	if v492 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v509)
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v511)
	v514 = int32(0)
	goto L97
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(0)
	goto L101
L103:
	;
	goto L104
L104:
	;
	v500 = v492 << (uint(int32(2)) % 32)
	if v500 == int32(0) {
		goto L101
	} else {
		goto L105
	}
L105:
	;
	base.MemoryCopy(m, v10+int32(8), l0+int32(4128), v500)
	goto L101
L106:
	;
	v965 = int32(-110)
	goto L24
L107:
	;
	if v550 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L108:
	;
	v550 = v547
	goto L107
L109:
	;
	v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 4, 1))))
	if v527 == int32(1) {
		v547 = v524
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v530 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v530) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v550 = int32(1)
	goto L107
L112:
	;
	goto L113
L113:
	;
	if v530 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	goto L118
L115:
	;
	goto L116
L116:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 8, 4)))
	if base.Ui32(v519) < base.Ui32(v540) {
		v547 = int32(1)
		goto L108
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v550 = int32(0)
	goto L107
L120:
	;
	if base.Ui32(v540) < base.Ui32(v519) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v545 = int32(-1)
	goto L123
L122:
	;
	v545 = int32(0)
	goto L123
L123:
	;
	v547 = v545
	goto L108
L124:
	;
	v965 = int32(-120)
	goto L24
L125:
	;
	goto L126
L126:
	;
	v554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if v554 == int32(0) {
		v965 = v519
		goto L24
	} else {
		goto L127
	}
L127:
	;
	v558 = l0 + int32(4120)
	v559 = int32(0)
	v568 = base.B2i32(v558 == v559) | base.B2i32(v10 == v559)
	if v568 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v596 != 0 {
		goto L144
	} else {
		goto L145
	}
L129:
	;
	v569 = int32(-98)
	goto L131
L130:
	;
	v569 = v559
	goto L131
L131:
	;
	v571 = base.B2i32(v558 == v10)
	if v558 == v10 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v572 = v569
	goto L134
L133:
	;
	v572 = int32(-98)
	goto L134
L134:
	;
	if v558 == v10 {
		v596 = v572
		goto L135
	} else {
		goto L136
	}
L135:
	;
	goto L128
L136:
	;
	if v568 != 0 {
		v596 = v572
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v574 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 2))))
	v575 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))))
	if base.Ui32(v575) < base.Ui32(v574) {
		v596 = int32(-98)
		goto L135
	} else {
		goto L138
	}
L138:
	;
	if v574 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v591 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v591)
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v593)
	v596 = int32(0)
	goto L135
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(0)
	goto L139
L141:
	;
	goto L142
L142:
	;
	v582 = v574 << (uint(int32(2)) % 32)
	if v582 == int32(0) {
		goto L139
	} else {
		goto L143
	}
L143:
	;
	base.MemoryCopy(m, v10+int32(8), l0+int32(4128), v582)
	goto L139
L144:
	;
	v965 = int32(-110)
	goto L24
L145:
	;
	goto L146
L146:
	;
	v599 = int32(1)
	v605 = int32(-98)
	if v10 == int32(0) {
		v856 = v605
		goto L148
	} else {
		goto L149
	}
L147:
	;
	if v868 != 0 {
		goto L202
	} else {
		goto L203
	}
L148:
	;
	v868 = v856
	goto L147
L149:
	;
	if v10 == int32(0) {
		v856 = v605
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v610 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	v611 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
	switch v611 {
	case 0:
		goto L153
	case 1:
		goto L154
	default:
		goto L152
	}
L151:
	;
	v856 = int32(0)
	goto L148
L152:
	;
	if base.Ui32(v610&int32(65535)) <= base.Ui32(int32(1)) {
		goto L176
	} else {
		goto L177
	}
L153:
	;
	v713 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))))
	if base.Ui32(v713) < base.Ui32(v610&int32(65535)) {
		v856 = v605
		goto L148
	} else {
		goto L174
	}
L154:
	;
	v612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))))
	if base.Ui32(v612) <= base.Ui32(v610&int32(65535)) {
		v856 = v605
		goto L148
	} else {
		goto L155
	}
L155:
	;
	v616 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v616)
	v618 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if v618 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v599
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(int32(1))
	v868 = int32(0)
	goto L147
L157:
	;
	goto L158
L158:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v618)
	v628 = v599 + v626
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v628
	if base.Ui32(v626) <= base.Ui32(v628) {
		v681 = int32(0)
		goto L159
	} else {
		goto L160
	}
L159:
	;
	if v10 == v10 {
		goto L151
	} else {
		goto L169
	}
L160:
	;
	v632 = int32(1)
	v633 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if base.Ui32(v633) < base.Ui32(int32(2)) {
		v660 = v632
		v662 = v633
		goto L161
	} else {
		goto L162
	}
L161:
	;
	if v660 != v662 {
		v681 = v660
		goto L159
	} else {
		goto L167
	}
L162:
	;
	v638 = int32(12)
	v640 = v632
	goto L163
L163:
	;
	v645 = v638 + v10
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	v649 = v647 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4))) = v649
	v651 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if v649 != 0 {
		v660 = v640
		v662 = v651
		goto L161
	} else {
		goto L165
	}
L164:
	;
	v660 = v655
	v662 = v651
	goto L161
L165:
	;
	v655 = v640 + int32(1)
	if base.Ui32(v655) < base.Ui32(v651) {
		v638 = v638 + int32(4)
		v640 = v655
		goto L163
	} else {
		goto L166
	}
L166:
	;
	goto L164
L167:
	;
	v666 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))))
	if base.Ui32(v666) <= base.Ui32(v660) {
		v856 = v605
		goto L148
	} else {
		goto L168
	}
L168:
	;
	v668 = int32(1)
	v669 = v618 + v668
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v669)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8)+v660<<(uint(int32(2))%32))), 0, 4))) = v668
	v681 = v660
	goto L159
L169:
	;
	v688 = v681 + int32(1)
	v689 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if base.Ui32(v689) <= base.Ui32(v688) {
		goto L151
	} else {
		goto L170
	}
L170:
	;
	v696 = v688
	v699 = v681<<(uint(int32(2))%32) + int32(12)
	goto L171
L171:
	;
	v703 = v10 + v699
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4))) = v705
	v710 = v696 + int32(1)
	v711 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if base.Ui32(v710) < base.Ui32(v711) {
		v696 = v710
		v699 = v699 + int32(4)
		goto L171
	} else {
		goto L173
	}
L172:
	;
	goto L151
L173:
	;
	goto L172
L174:
	;
	goto L152
L175:
	;
	v836 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v836)
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v599 - v838
	goto L151
L176:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if base.Ui32(v721) < base.Ui32(v599) {
		goto L175
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v723 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v723)
	v725 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v725)
	if v725 == v723 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	goto L178
L180:
	;
	v729 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v729
	v868 = v729
	goto L147
L181:
	;
	goto L182
L182:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v732 - v599
	if base.Ui32(v599) <= base.Ui32(v732) {
		v775 = int32(1)
		goto L183
	} else {
		goto L184
	}
L183:
	;
	if v10 == v10 {
		goto L191
	} else {
		goto L192
	}
L184:
	;
	v737 = int32(2)
	v738 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if base.Ui32(v738) < base.Ui32(v737) {
		v775 = v737
		goto L183
	} else {
		goto L185
	}
L185:
	;
	v744 = int32(12)
	v746 = int32(1)
	goto L186
L186:
	;
	v751 = v744 + v10
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 4))) = v753 - int32(1)
	if v753 != 0 {
		v764 = v746
		goto L188
	} else {
		goto L189
	}
L187:
	;
	v775 = v764 + int32(1)
	goto L183
L188:
	;
	goto L187
L189:
	;
	v760 = v746 + int32(1)
	v761 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if base.Ui32(v760) < base.Ui32(v761) {
		v744 = v744 + int32(4)
		v746 = v760
		goto L186
	} else {
		goto L190
	}
L190:
	;
	v764 = v760
	goto L188
L191:
	;
	v814 = v725<<(uint(int32(2))%32) + v10 + int32(4)
	v818 = v725
	goto L198
L192:
	;
	v777 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if base.Ui32(v777) <= base.Ui32(v775) {
		goto L191
	} else {
		goto L193
	}
L193:
	;
	v784 = v775<<(uint(int32(2))%32) + int32(8)
	v786 = v775
	goto L194
L194:
	;
	v791 = v784 + v10
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 4))) = v793
	v798 = v786 + int32(1)
	v799 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if base.Ui32(v798) < base.Ui32(v799) {
		v784 = v784 + int32(4)
		v786 = v798
		goto L194
	} else {
		goto L196
	}
L195:
	;
	goto L191
L196:
	;
	goto L195
L197:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v834)
	goto L151
L198:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 4)))
	if v822 != 0 {
		v834 = v818
		goto L197
	} else {
		goto L200
	}
L199:
	;
	v834 = int32(0)
	goto L197
L200:
	;
	if base.B2i32(v818 < int32(2)) == int32(0) {
		v814 = v814 - int32(4)
		v818 = v818 - int32(1)
		goto L198
	} else {
		goto L201
	}
L201:
	;
	goto L199
L202:
	;
	v965 = int32(-114)
	goto L24
L203:
	;
	goto L204
L204:
	;
	v873 = v10 + int32(2064)
	if v873 == v10 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	if v961 == int32(1) {
		goto L231
	} else {
		goto L232
	}
L206:
	;
	v961 = int32(0)
	goto L205
L207:
	;
	goto L208
L208:
	;
	v881 = int32(-1)
	if v873 == int32(0) {
		v950 = v881
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v961 = v950
	goto L205
L210:
	;
	if v10 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v961 = int32(1)
	goto L205
L212:
	;
	goto L213
L213:
	;
	v887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 4, 1))))
	v888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
	if base.Ui32(v888) < base.Ui32(v887) {
		v950 = v881
		goto L209
	} else {
		goto L214
	}
L214:
	;
	v890 = int32(1)
	if base.Ui32(v887) < base.Ui32(v888) {
		v950 = v890
		goto L209
	} else {
		goto L215
	}
L215:
	;
	v892 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 0, 2))))
	v893 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if base.Ui32(v893) < base.Ui32(v892) {
		v938 = v890
		goto L216
	} else {
		goto L217
	}
L216:
	;
	if v887 == int32(1) {
		goto L228
	} else {
		goto L229
	}
L217:
	;
	if base.Ui32(v892) < base.Ui32(v893) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v938 = int32(-1)
	goto L216
L219:
	;
	v896 = int32(0)
	if v892 == v896 {
		v938 = v896
		goto L216
	} else {
		goto L220
	}
L220:
	;
	v904 = v892<<(uint(int32(2))%32) + int32(4)
	v907 = v873 + v904
	v908 = v10 + v904
	v913 = v892 + int32(1)
	goto L221
L221:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 0, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 0, 4)))
	if base.Ui32(v915) < base.Ui32(v914) {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	v938 = v896
	goto L216
L223:
	;
	v938 = int32(1)
	goto L216
L224:
	;
	goto L225
L225:
	;
	if base.Ui32(v914) < base.Ui32(v915) {
		goto L218
	} else {
		goto L226
	}
L226:
	;
	v919 = int32(4)
	v924 = v913 - int32(1)
	if int32(2) <= v924 {
		v907 = v907 - v919
		v908 = v908 - v919
		v913 = v924
		goto L221
	} else {
		goto L227
	}
L227:
	;
	goto L222
L228:
	;
	v946 = int32(0) - v938
	goto L230
L229:
	;
	v946 = v938
	goto L230
L230:
	;
	v950 = v946
	goto L209
L231:
	;
	v964 = int32(-263)
	goto L233
L232:
	;
	v964 = int32(0)
	goto L233
L233:
	;
	v965 = v964
	goto L24
L234:
	;
	if v10 != 0 {
		goto L261
	} else {
		goto L262
	}
L235:
	;
	v971 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 2, 2))))
	v973 = v971 << (uint(int32(2)) % 32)
	v974 = base.AtomicFence(m)
	v976 = v10 + int32(2072)
	if v976&int32(3) == int32(0) {
		v1019 = v973
		v1020 = v976
		goto L239
	} else {
		goto L240
	}
L236:
	;
	goto L237
L237:
	;
	goto L234
L238:
	;
	v1043 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))) = uint16(v1043)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 8, 4))) = v1043
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 4, 1))) = uint8(v1043)
	goto L237
L239:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1019) {
		goto L251
	} else {
		goto L252
	}
L240:
	;
	if v971 == int32(0) {
		goto L238
	} else {
		goto L241
	}
L241:
	;
	v983 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 8, 1))) = uint8(v983)
	v986 = v10 + int32(2073)
	if v986&int32(3) == v983 {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1019 = v973 - int32(1)
	v1020 = v986
	goto L239
L243:
	;
	goto L244
L244:
	;
	v993 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 9, 1))) = uint8(v993)
	v996 = v10 + int32(2074)
	if v996&int32(3) == v993 {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v1019 = v973 - int32(2)
	v1020 = v996
	goto L239
L246:
	;
	goto L247
L247:
	;
	v1003 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 10, 1))) = uint8(v1003)
	v1006 = v10 + int32(2075)
	if v1006&int32(3) == v1003 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v1019 = v973 - int32(3)
	v1020 = v1006
	goto L239
L249:
	;
	goto L250
L250:
	;
	v1013 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 11, 1))) = uint8(v1013)
	v1019 = v973 - int32(4)
	v1020 = v10 + int32(2076)
	goto L239
L251:
	;
	v1024 = v1019 & int32(-4)
	if v1024 != 0 {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	v1030 = v1019
	v1031 = v1020
	goto L253
L253:
	;
	if v1030 == int32(0) {
		goto L257
	} else {
		goto L258
	}
L254:
	;
	base.MemoryFill(m, v1020, int32(0), v1024)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v1030 = v1019 & int32(3)
	v1031 = v1020 + v1024
	goto L253
L257:
	;
	v1039 = base.AtomicFence(m)
	goto L238
L258:
	;
	if v1030 == int32(0) {
		goto L257
	} else {
		goto L259
	}
L259:
	;
	base.MemoryFill(m, v1031, int32(0), v1030)
	goto L257
L260:
	;
	v1072 = v965
	goto L1
L261:
	;
	v1053 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if v1053 == int32(0) {
		goto L264
	} else {
		goto L265
	}
L262:
	;
	goto L263
L263:
	;
	goto L260
L264:
	;
	v1065 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v1065)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v1065
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v1065)
	goto L263
L265:
	;
	v1057 = v1053 << (uint(int32(2)) % 32)
	if v1057 == int32(0) {
		goto L264
	} else {
		goto L266
	}
L266:
	;
	base.MemoryFill(m, v10+int32(8), int32(0), v1057)
	goto L264
}
func F_wc_DhGenerateParams(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int64
	_ = v246
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int64
	_ = v279
	var v280 int64
	_ = v280
	var v282 int64
	_ = v282
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int64
	_ = v289
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v626 int32
	_ = v626
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v649 int32
	_ = v649
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v707 int32
	_ = v707
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v918 int32
	_ = v918
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v934 int32
	_ = v934
	var v946 int32
	_ = v946
	var v954 int32
	_ = v954
	var v961 int32
	_ = v961
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v978 int32
	_ = v978
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1012 int32
	_ = v1012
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
	var v1027 int32
	_ = v1027
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1102 int32
	_ = v1102
	var v1105 int32
	_ = v1105
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1187 int32
	_ = v1187
	var v1190 int32
	_ = v1190
	var v1195 int32
	_ = v1195
	var v1206 int32
	_ = v1206
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1222 int32
	_ = v1222
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1261 int32
	_ = v1261
	var v1264 int32
	_ = v1264
	var v1274 int32
	_ = v1274
	var v1279 int32
	_ = v1279
	var v1281 int32
	_ = v1281
	var v1284 int32
	_ = v1284
	var v1288 int32
	_ = v1288
	var v1294 int32
	_ = v1294
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1311 int32
	_ = v1311
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1327 int32
	_ = v1327
	var v1333 int32
	_ = v1333
	var v1335 int32
	_ = v1335
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1355 int32
	_ = v1355
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1376 int32
	_ = v1376
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1385 int32
	_ = v1385
	var v1387 int32
	_ = v1387
	var v1391 int32
	_ = v1391
	var v1399 int32
	_ = v1399
	var v1407 int32
	_ = v1407
	var v1411 int32
	_ = v1411
	var v1419 int32
	_ = v1419
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1441 int32
	_ = v1441
	var v1449 int32
	_ = v1449
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1459 int32
	_ = v1459
	var v1466 int32
	_ = v1466
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1471 int32
	_ = v1471
	var v1478 int32
	_ = v1478
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1483 int32
	_ = v1483
	var v1490 int32
	_ = v1490
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1495 int32
	_ = v1495
	var v1502 int32
	_ = v1502
	var v1504 int32
	_ = v1504
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1514 int32
	_ = v1514
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1529 int32
	_ = v1529
	var v1536 int32
	_ = v1536
	var v1541 int32
	_ = v1541
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1553 int32
	_ = v1553
	var v1561 int32
	_ = v1561
	var v1569 int32
	_ = v1569
	var v1571 int32
	_ = v1571
	var v1575 int32
	_ = v1575
	var v1583 int32
	_ = v1583
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(6208)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v4
	base.MemoryFill(m, v12+int32(4144), v4, int32(2060))
	base.MemoryFill(m, v12+int32(16), v4, int32(4120))
	if l0 == v4 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v1547 = v12 + int32(4144)
	if v1547 != 0 {
		goto L405
	} else {
		goto L406
	}
L2:
	;
	if v1453 == int32(0) {
		v1541 = v1452
		goto L1
	} else {
		goto L374
	}
L3:
	;
	v1385 = l2 + int32(4120)
	if v1385 != 0 {
		goto L354
	} else {
		goto L355
	}
L4:
	;
	v1371 = int32(-173)
	v1372 = int32(0)
	if l2 == v1372 {
		v1541 = v1371
		goto L1
	} else {
		goto L352
	}
L5:
	;
	if l2 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if l1 == int32(1024) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v40 = int32(20)
	goto L9
L8:
	;
	if l1 == int32(3072) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v45 = int32(base.Ui32(l1)>>(uint(int32(3))%32))&int32(8191) - v40
	v46 = F_wolfSSL_Malloc(m, v45)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v40 = int32(32)
	goto L9
L11:
	;
	if l1 == int32(2048) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v1376 = int32(0)
	v1379 = int32(-173)
	v1380 = v4
	goto L3
L13:
	;
	return int32(0)
L14:
	;
	if v46 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v1376 = v45
	v1379 = int32(-125)
	v1380 = int32(0)
	goto L3
L16:
	;
	goto L17
L17:
	;
	v54 = F_wc_RNG_GenerateBlock(m, l0, v46, v45)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	if v54 != 0 {
		v1376 = v45
		v1379 = v54
		v1380 = v46
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v58 = v56 | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v58)
	v62 = v45 + v46 - int32(1)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v65 = v63 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v65)
	v68 = v12 + int32(4144)
	v70 = v12 + int32(16)
	v72 = l2 + int32(4120)
	v74 = l2 + int32(2060)
	if v68 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L40
L21:
	;
	v76 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))) = uint16(v76)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = v76
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 1))) = uint8(v76)
	v82 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2, 2))) = uint16(v82)
	goto L23
L22:
	;
	goto L23
L23:
	;
	if v70 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v84 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))) = uint16(v84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v84
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))) = uint8(v84)
	v90 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2, 2))) = uint16(v90)
	goto L26
L25:
	;
	goto L26
L26:
	;
	if l2 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v92 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v92
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v92)
	v98 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))) = uint16(v98)
	goto L29
L28:
	;
	goto L29
L29:
	;
	if v72 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v100 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))) = uint16(v100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v100
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v100)
	v106 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2, 2))) = uint16(v106)
	goto L32
L31:
	;
	goto L32
L32:
	;
	if v74 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v108 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v108
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v108)
	v114 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))) = uint16(v114)
	goto L35
L34:
	;
	goto L35
L35:
	;
	goto L37
L37:
	;
	goto L38
L38:
	;
	goto L20
L40:
	;
	goto L41
L41:
	;
	v126 = int32(16)
	v127 = v12 + v126
	v134 = m.G0
	v136 = v134 - v126
	v137 = int32(-98)
	if v127 == int32(0) {
		v320 = v137
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v320 != 0 {
		goto L71
	} else {
		goto L72
	}
L43:
	;
	goto L42
L44:
	;
	if v45 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v141 = v46
	goto L47
L46:
	;
	v141 = int32(1)
	goto L47
L47:
	;
	if v141 == int32(0) {
		v320 = v137
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2, 2))))
	if base.Ui32(v144<<(uint(int32(2))%32)) < base.Ui32(v45) {
		v320 = v137
		goto L43
	} else {
		goto L49
	}
L49:
	;
	v149 = v45 + int32(3)
	v151 = int32(base.Ui32(v149) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))) = uint16(v151)
	v154 = v45 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v45) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v162 = v149
	v166 = v12 + int32(24)
	goto L53
L51:
	;
	v196 = v154
	goto L52
L52:
	;
	v200 = int32(0)
	if v200 <= v196 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v162-int32(7))), 0, 4)))
	v177 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = int32(base.Ui32((v171^base.I32_rotr(v171, int32(16)))&int32(-16711936))>>(uint(v177)%32)) ^ base.I32_rotr(v171, v177)
	v183 = int32(4)
	v186 = v162 - v183
	if base.Ui32(int32(6)) < base.Ui32(v186) {
		v162 = v186
		v166 = v166 + v183
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v196 = v186 - int32(4)
	goto L52
L55:
	;
	goto L54
L56:
	;
	v204 = v12 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v151<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v196 - int32(1) {
	case 0:
		goto L60
	case 1:
		goto L61
	default:
		goto L59
	}
L57:
	;
	v229 = v151
	goto L58
L58:
	;
	v230 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))) = uint16(v230)
	v233 = v229 & v230
	if v233 == int32(0) {
		v313 = v200
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v154)), 0, 1))) = uint8(v225)
	v227 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))))
	v229 = v227
	goto L58
L60:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v204-int32(2))), 0, 1))) = uint8(v222)
	goto L59
L61:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v204-int32(3))), 0, 1))) = uint8(v217)
	goto L60
L62:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))) = uint16(v313)
	v320 = int32(0)
	goto L43
L63:
	;
	if v229&int32(1) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))))
	v242 = v233 - int32(1)
	v246 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24)+v242<<(uint(int32(2))%32))), 0, 4))))
	v252 = v238 & base.I32_wrap_i64(int64(base.Ui64(v246-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))) = uint16(v252)
	v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))))
	v256 = v242
	v257 = v254 + v229
	goto L66
L65:
	;
	v256 = v233
	v257 = v229
	goto L66
L66:
	;
	if v229&int32(65535) == int32(1) {
		v313 = v257
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v262 = int32(2)
	v270 = v127 + v256<<(uint(v262)%32)
	v272 = v256 + v262
	v274 = v257
	goto L68
L68:
	;
	v276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))))
	v279 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+int32(4))), 0, 4))))
	v280 = int64(1)
	v282 = int64(32)
	v285 = v276 & base.I32_wrap_i64(int64(base.Ui64(v279-v280)>>(uint(v282)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))) = uint16(v285)
	v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))))
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))))
	v289 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))))
	v295 = v288 & base.I32_wrap_i64(int64(base.Ui64(v289-v280)>>(uint(v282)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))) = uint16(v295)
	v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 14, 2))))
	v301 = v299 + (v287 + v274)
	v302 = int32(2)
	v303 = v272 - v302
	if v302 < v303 {
		v270 = v270 - int32(8)
		v272 = v303
		v274 = v301
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v313 = v301
	goto L62
L70:
	;
	goto L69
L71:
	;
	v1376 = v45
	v1379 = int32(-111)
	v1380 = v46
	goto L3
L72:
	;
	goto L73
L73:
	;
	v328 = F_sp_rand_prime(m, v72, v40, l0, int32(0))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L13
	} else {
		goto L74
	}
L74:
	;
	if v328 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v1376 = v45
	v1379 = int32(-251)
	v1380 = v46
	goto L3
L76:
	;
	goto L77
L77:
	;
	v332 = v12 + int32(16)
	v336 = int32(-98)
	if v72 == int32(0) {
		v371 = v336
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v371 != 0 {
		goto L94
	} else {
		goto L95
	}
L79:
	;
	goto L78
L80:
	;
	if v332 == int32(0) {
		v371 = v336
		goto L79
	} else {
		goto L81
	}
L81:
	;
	if l2 == int32(0) {
		v371 = v336
		goto L79
	} else {
		goto L82
	}
L82:
	;
	v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v344 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 2))))
	v345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))))
	if base.Ui32(v343) < base.Ui32(v344+v345) {
		v371 = v336
		goto L79
	} else {
		goto L83
	}
L83:
	;
	if v344 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v368)
	v371 = int32(0)
	goto L79
L85:
	;
	v349 = v345
	goto L87
L86:
	;
	v349 = int32(0)
	goto L87
L87:
	;
	if v349 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v352 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v352)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v352
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v352)
	v368 = v352
	goto L84
L89:
	;
	goto L90
L90:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))))
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 1))))
	F__sp_mul(m, v72, v332, l2)
	mBase = m.M
	v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v364 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v365 = v359 ^ v360
	goto L93
L92:
	;
	v365 = int32(0)
	goto L93
L93:
	;
	v368 = v365
	goto L84
L94:
	;
	v1376 = v45
	v1379 = int32(-116)
	v1380 = v46
	goto L3
L95:
	;
	goto L96
L96:
	;
	v375 = int32(-115)
	v376 = int32(1)
	v377 = int32(0)
	v382 = int32(-98)
	if l2 == v377 {
		v626 = v382
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v638 != 0 {
		v1376 = v45
		v1379 = v375
		v1380 = v46
		goto L3
	} else {
		goto L151
	}
L98:
	;
	v638 = v626
	goto L97
L99:
	;
	if l2 == int32(0) {
		v626 = v382
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	switch v388 {
	case 0:
		goto L103
	case 1:
		goto L102
	default:
		goto L101
	}
L101:
	;
	if base.Ui32(v387&int32(65535)) <= base.Ui32(int32(1)) {
		goto L125
	} else {
		goto L126
	}
L102:
	;
	v490 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v490) < base.Ui32(v387&int32(65535)) {
		v626 = v382
		goto L98
	} else {
		goto L123
	}
L103:
	;
	v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v389) <= base.Ui32(v387&int32(65535)) {
		v626 = v382
		goto L98
	} else {
		goto L104
	}
L104:
	;
	v393 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v393)
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v395 == v393 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v376
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(int32(1))
	v638 = int32(0)
	goto L97
L106:
	;
	goto L107
L107:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v395)
	v405 = v376 + v403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v405
	if base.Ui32(v403) <= base.Ui32(v405) {
		v460 = v377
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v462 = int32(0)
	if l2 == l2 {
		v626 = v462
		goto L98
	} else {
		goto L118
	}
L109:
	;
	v408 = int32(1)
	v409 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v409) < base.Ui32(int32(2)) {
		v438 = v409
		v439 = v408
		goto L110
	} else {
		goto L111
	}
L110:
	;
	if v438 != v439 {
		v460 = v439
		goto L108
	} else {
		goto L116
	}
L111:
	;
	v416 = int32(12)
	v419 = v408
	goto L112
L112:
	;
	v421 = l2 + v416
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	v425 = v423 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4))) = v425
	v427 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v425 != 0 {
		v438 = v427
		v439 = v419
		goto L110
	} else {
		goto L114
	}
L113:
	;
	v438 = v427
	v439 = v431
	goto L110
L114:
	;
	v431 = v419 + int32(1)
	if base.Ui32(v431) < base.Ui32(v427) {
		v416 = v416 + int32(4)
		v419 = v431
		goto L112
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	v442 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v442) <= base.Ui32(v439) {
		v626 = v382
		goto L98
	} else {
		goto L117
	}
L117:
	;
	v444 = int32(1)
	v445 = v395 + v444
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v445)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8)+v439<<(uint(int32(2))%32))), 0, 4))) = v444
	v460 = v439
	goto L108
L118:
	;
	v465 = v460 + int32(1)
	v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v466) <= base.Ui32(v465) {
		v626 = v462
		goto L98
	} else {
		goto L119
	}
L119:
	;
	v475 = v460<<(uint(int32(2))%32) + int32(12)
	v477 = v465
	goto L120
L120:
	;
	v480 = l2 + v475
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4))) = v482
	v487 = v477 + int32(1)
	v488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v487) < base.Ui32(v488) {
		v475 = v475 + int32(4)
		v477 = v487
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v626 = v462
	goto L98
L122:
	;
	goto L121
L123:
	;
	goto L101
L124:
	;
	v614 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v614)
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(base.B2i32(v376 != v617))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v376 - v617
	v626 = v614
	goto L98
L125:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v498) <= base.Ui32(v376) {
		goto L124
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v500 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v500)
	v502 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v502)
	if v502 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L127
L129:
	;
	v506 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v506
	v638 = v506
	goto L97
L130:
	;
	goto L131
L131:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v509 - v376
	if base.Ui32(v376) <= base.Ui32(v509) {
		v552 = int32(1)
		goto L132
	} else {
		goto L133
	}
L132:
	;
	if l2 == l2 {
		goto L140
	} else {
		goto L141
	}
L133:
	;
	v514 = int32(2)
	v515 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v515) < base.Ui32(v514) {
		v552 = v514
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v524 = int32(12)
	v525 = int32(1)
	goto L135
L135:
	;
	v528 = l2 + v524
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4))) = v530 - int32(1)
	if v530 != 0 {
		v541 = v525
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v552 = v541 + int32(1)
	goto L132
L137:
	;
	goto L136
L138:
	;
	v537 = v525 + int32(1)
	v538 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v537) < base.Ui32(v538) {
		v524 = v524 + int32(4)
		v525 = v537
		goto L135
	} else {
		goto L139
	}
L139:
	;
	v541 = v537
	goto L137
L140:
	;
	v591 = v502<<(uint(int32(2))%32) + l2 + int32(4)
	v594 = v502
	goto L147
L141:
	;
	v554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v554) <= base.Ui32(v552) {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v564 = v552<<(uint(int32(2))%32) + int32(8)
	v565 = v552
	goto L143
L143:
	;
	v568 = l2 + v564
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4))) = v570
	v575 = v565 + int32(1)
	v576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v575) < base.Ui32(v576) {
		v564 = v564 + int32(4)
		v565 = v575
		goto L143
	} else {
		goto L145
	}
L144:
	;
	goto L140
L145:
	;
	goto L144
L146:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v610)
	v638 = int32(0)
	goto L97
L147:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
	if v599 != 0 {
		v610 = v594
		goto L146
	} else {
		goto L149
	}
L148:
	;
	v610 = int32(0)
	goto L146
L149:
	;
	if base.B2i32(v594 < int32(2)) == int32(0) {
		v591 = v591 - int32(4)
		v594 = v594 - int32(1)
		goto L147
	} else {
		goto L150
	}
L150:
	;
	goto L148
L151:
	;
	v641 = F_sp_add(m, v72, v72, v12+int32(4144))
	mBase = m.M
	if v641 != 0 {
		v1376 = v45
		v1379 = v375
		v1380 = v46
		goto L3
	} else {
		goto L152
	}
L152:
	;
	v649 = int32(0)
	goto L153
L153:
	;
	v657 = F_sp_prime_is_prime_ex(m, l2, int32(8), v12+int32(12), l0)
	mBase = m.M
	v658 = m.ExcPending
	if v658 != 0 {
		goto L13
	} else {
		goto L156
	}
L154:
	;
	if v674 != 0 {
		goto L167
	} else {
		goto L168
	}
L155:
	;
	goto L154
L156:
	;
	if v657 != 0 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v659 = int32(-251)
	goto L159
L158:
	;
	v659 = int32(0)
	goto L159
L159:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v660 == int32(1) {
		v674 = v659
		v675 = v649
		goto L155
	} else {
		goto L160
	}
L160:
	;
	v665 = F_sp_add(m, v12+int32(4144), l2, l2)
	mBase = m.M
	v668 = v649 + base.B2i32(v665 == int32(0))
	if v665 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v670 = int32(-115)
	goto L163
L162:
	;
	v670 = v659
	goto L163
L163:
	;
	if v670 != 0 {
		v674 = v670
		v675 = v668
		goto L155
	} else {
		goto L164
	}
L164:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v671 != int32(1) {
		v649 = v668
		goto L153
	} else {
		goto L165
	}
L165:
	;
	v674 = v670
	v675 = v668
	goto L155
L166:
	;
	if v74 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L167:
	;
	if v674 != 0 {
		v1376 = v45
		v1379 = v674
		v1380 = v46
		goto L3
	} else {
		goto L225
	}
L168:
	;
	if v675 == int32(0) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v680 = v12 + int32(16)
	v682 = v675 << (uint(int32(1)) % 32)
	v685 = int32(0)
	v690 = int32(-98)
	if v680 == v685 {
		v934 = v690
		goto L171
	} else {
		goto L172
	}
L170:
	;
	if v946 == int32(0) {
		goto L166
	} else {
		goto L224
	}
L171:
	;
	v946 = v934
	goto L170
L172:
	;
	if v680 == int32(0) {
		v934 = v690
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v695 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 4, 1))))
	switch v696 {
	case 0:
		goto L176
	case 1:
		goto L175
	default:
		goto L174
	}
L174:
	;
	if base.Ui32(v695&int32(65535)) <= base.Ui32(int32(1)) {
		goto L198
	} else {
		goto L199
	}
L175:
	;
	v798 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 2, 2))))
	if base.Ui32(v798) < base.Ui32(v695&int32(65535)) {
		v934 = v690
		goto L171
	} else {
		goto L196
	}
L176:
	;
	v697 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 2, 2))))
	if base.Ui32(v697) <= base.Ui32(v695&int32(65535)) {
		v934 = v690
		goto L171
	} else {
		goto L177
	}
L177:
	;
	v701 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 4, 1))) = uint8(v701)
	v703 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if v703 == v701 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4))) = v682
	v707 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))) = uint16(base.B2i32(v682 != v707))
	v946 = v707
	goto L170
L179:
	;
	goto L180
L180:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))) = uint16(v703)
	v713 = v682 + v711
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4))) = v713
	if base.Ui32(v711) <= base.Ui32(v713) {
		v768 = v685
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v770 = int32(0)
	if v680 == v680 {
		v934 = v770
		goto L171
	} else {
		goto L191
	}
L182:
	;
	v716 = int32(1)
	v717 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if base.Ui32(v717) < base.Ui32(int32(2)) {
		v746 = v717
		v747 = v716
		goto L183
	} else {
		goto L184
	}
L183:
	;
	if v746 != v747 {
		v768 = v747
		goto L181
	} else {
		goto L189
	}
L184:
	;
	v724 = int32(12)
	v727 = v716
	goto L185
L185:
	;
	v729 = v680 + v724
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	v733 = v731 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4))) = v733
	v735 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if v733 != 0 {
		v746 = v735
		v747 = v727
		goto L183
	} else {
		goto L187
	}
L186:
	;
	v746 = v735
	v747 = v739
	goto L183
L187:
	;
	v739 = v727 + int32(1)
	if base.Ui32(v739) < base.Ui32(v735) {
		v724 = v724 + int32(4)
		v727 = v739
		goto L185
	} else {
		goto L188
	}
L188:
	;
	goto L186
L189:
	;
	v750 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 2, 2))))
	if base.Ui32(v750) <= base.Ui32(v747) {
		v934 = v690
		goto L171
	} else {
		goto L190
	}
L190:
	;
	v752 = int32(1)
	v753 = v703 + v752
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))) = uint16(v753)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24)+v747<<(uint(int32(2))%32))), 0, 4))) = v752
	v768 = v747
	goto L181
L191:
	;
	v773 = v768 + int32(1)
	v774 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if base.Ui32(v774) <= base.Ui32(v773) {
		v934 = v770
		goto L171
	} else {
		goto L192
	}
L192:
	;
	v783 = v768<<(uint(int32(2))%32) + int32(12)
	v785 = v773
	goto L193
L193:
	;
	v788 = v680 + v783
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 4))) = v790
	v795 = v785 + int32(1)
	v796 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if base.Ui32(v795) < base.Ui32(v796) {
		v783 = v783 + int32(4)
		v785 = v795
		goto L193
	} else {
		goto L195
	}
L194:
	;
	v934 = v770
	goto L171
L195:
	;
	goto L194
L196:
	;
	goto L174
L197:
	;
	v922 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 4, 1))) = uint8(v922)
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))) = uint16(base.B2i32(v682 != v925))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4))) = v682 - v925
	v934 = v922
	goto L171
L198:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4)))
	if base.Ui32(v806) <= base.Ui32(v682) {
		goto L197
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	v808 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 4, 1))) = uint8(v808)
	v810 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))) = uint16(v810)
	if v810 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	goto L200
L202:
	;
	v814 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4))) = v814
	v946 = v814
	goto L170
L203:
	;
	goto L204
L204:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4))) = v817 - v682
	if base.Ui32(v682) <= base.Ui32(v817) {
		v860 = int32(1)
		goto L205
	} else {
		goto L206
	}
L205:
	;
	if v680 == v680 {
		goto L213
	} else {
		goto L214
	}
L206:
	;
	v822 = int32(2)
	v823 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if base.Ui32(v823) < base.Ui32(v822) {
		v860 = v822
		goto L205
	} else {
		goto L207
	}
L207:
	;
	v832 = int32(12)
	v833 = int32(1)
	goto L208
L208:
	;
	v836 = v680 + v832
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 0, 4))) = v838 - int32(1)
	if v838 != 0 {
		v849 = v833
		goto L210
	} else {
		goto L211
	}
L209:
	;
	v860 = v849 + int32(1)
	goto L205
L210:
	;
	goto L209
L211:
	;
	v845 = v833 + int32(1)
	v846 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if base.Ui32(v845) < base.Ui32(v846) {
		v832 = v832 + int32(4)
		v833 = v845
		goto L208
	} else {
		goto L212
	}
L212:
	;
	v849 = v845
	goto L210
L213:
	;
	v899 = v810<<(uint(int32(2))%32) + v680 + int32(4)
	v902 = v810
	goto L220
L214:
	;
	v862 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if base.Ui32(v862) <= base.Ui32(v860) {
		goto L213
	} else {
		goto L215
	}
L215:
	;
	v872 = v860<<(uint(int32(2))%32) + int32(8)
	v873 = v860
	goto L216
L216:
	;
	v876 = v680 + v872
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4))) = v878
	v883 = v873 + int32(1)
	v884 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	if base.Ui32(v883) < base.Ui32(v884) {
		v872 = v872 + int32(4)
		v873 = v883
		goto L216
	} else {
		goto L218
	}
L217:
	;
	goto L213
L218:
	;
	goto L217
L219:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))) = uint16(v918)
	v946 = int32(0)
	goto L170
L220:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 4)))
	if v907 != 0 {
		v918 = v902
		goto L219
	} else {
		goto L222
	}
L221:
	;
	v918 = int32(0)
	goto L219
L222:
	;
	if base.B2i32(v902 < int32(2)) == int32(0) {
		v899 = v899 - int32(4)
		v902 = v902 - int32(1)
		goto L220
	} else {
		goto L223
	}
L223:
	;
	goto L221
L224:
	;
	v1376 = v45
	v1379 = int32(-115)
	v1380 = v46
	goto L3
L225:
	;
	goto L166
L226:
	;
	if v961 != 0 {
		goto L230
	} else {
		goto L231
	}
L227:
	;
	v961 = int32(-98)
	goto L226
L228:
	;
	goto L229
L229:
	;
	v954 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v954)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(int32(1))
	v961 = v954
	goto L226
L230:
	;
	v1376 = v45
	v1379 = int32(-121)
	v1380 = v46
	goto L3
L231:
	;
	goto L232
L232:
	;
	goto L233
L233:
	;
	v972 = int32(1)
	v973 = int32(0)
	v978 = int32(-98)
	if v74 == v973 {
		v1222 = v978
		goto L236
	} else {
		goto L237
	}
L234:
	;
	v1288 = v12 + int32(4144)
	v1294 = m.G0
	if v1288 == int32(0) {
		goto L320
	} else {
		goto L321
	}
L235:
	;
	if v1234 != 0 {
		goto L289
	} else {
		goto L290
	}
L236:
	;
	v1234 = v1222
	goto L235
L237:
	;
	if v74 == int32(0) {
		v1222 = v978
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v983 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	v984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))))
	switch v984 {
	case 0:
		goto L241
	case 1:
		goto L240
	default:
		goto L239
	}
L239:
	;
	if base.Ui32(v983&int32(65535)) <= base.Ui32(int32(1)) {
		goto L263
	} else {
		goto L264
	}
L240:
	;
	v1086 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
	if base.Ui32(v1086) < base.Ui32(v983&int32(65535)) {
		v1222 = v978
		goto L236
	} else {
		goto L261
	}
L241:
	;
	v985 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
	if base.Ui32(v985) <= base.Ui32(v983&int32(65535)) {
		v1222 = v978
		goto L236
	} else {
		goto L242
	}
L242:
	;
	v989 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v989)
	v991 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if v991 == v989 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v972
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(int32(1))
	v1234 = int32(0)
	goto L235
L244:
	;
	goto L245
L245:
	;
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v991)
	v1001 = v972 + v999
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v1001
	if base.Ui32(v999) <= base.Ui32(v1001) {
		v1056 = v973
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v1058 = int32(0)
	if v74 == v74 {
		v1222 = v1058
		goto L236
	} else {
		goto L256
	}
L247:
	;
	v1004 = int32(1)
	v1005 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if base.Ui32(v1005) < base.Ui32(int32(2)) {
		v1034 = v1005
		v1035 = v1004
		goto L248
	} else {
		goto L249
	}
L248:
	;
	if v1034 != v1035 {
		v1056 = v1035
		goto L246
	} else {
		goto L254
	}
L249:
	;
	v1012 = int32(12)
	v1015 = v1004
	goto L250
L250:
	;
	v1017 = v74 + v1012
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4)))
	v1021 = v1019 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4))) = v1021
	v1023 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if v1021 != 0 {
		v1034 = v1023
		v1035 = v1015
		goto L248
	} else {
		goto L252
	}
L251:
	;
	v1034 = v1023
	v1035 = v1027
	goto L248
L252:
	;
	v1027 = v1015 + int32(1)
	if base.Ui32(v1027) < base.Ui32(v1023) {
		v1012 = v1012 + int32(4)
		v1015 = v1027
		goto L250
	} else {
		goto L253
	}
L253:
	;
	goto L251
L254:
	;
	v1038 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
	if base.Ui32(v1038) <= base.Ui32(v1035) {
		v1222 = v978
		goto L236
	} else {
		goto L255
	}
L255:
	;
	v1040 = int32(1)
	v1041 = v991 + v1040
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v1041)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(2068)+v1035<<(uint(int32(2))%32))), 0, 4))) = v1040
	v1056 = v1035
	goto L246
L256:
	;
	v1061 = v1056 + int32(1)
	v1062 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if base.Ui32(v1062) <= base.Ui32(v1061) {
		v1222 = v1058
		goto L236
	} else {
		goto L257
	}
L257:
	;
	v1071 = v1056<<(uint(int32(2))%32) + int32(12)
	v1073 = v1061
	goto L258
L258:
	;
	v1076 = v74 + v1071
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 0, 4))) = v1078
	v1083 = v1073 + int32(1)
	v1084 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if base.Ui32(v1083) < base.Ui32(v1084) {
		v1071 = v1071 + int32(4)
		v1073 = v1083
		goto L258
	} else {
		goto L260
	}
L259:
	;
	v1222 = v1058
	goto L236
L260:
	;
	goto L259
L261:
	;
	goto L239
L262:
	;
	v1210 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v1210)
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(base.B2i32(v972 != v1213))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v972 - v1213
	v1222 = v1210
	goto L236
L263:
	;
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	if base.Ui32(v1094) <= base.Ui32(v972) {
		goto L262
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	v1096 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v1096)
	v1098 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v1098)
	if v1098 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	goto L265
L267:
	;
	v1102 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v1102
	v1234 = v1102
	goto L235
L268:
	;
	goto L269
L269:
	;
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v1105 - v972
	if base.Ui32(v972) <= base.Ui32(v1105) {
		v1148 = int32(1)
		goto L270
	} else {
		goto L271
	}
L270:
	;
	if v74 == v74 {
		goto L278
	} else {
		goto L279
	}
L271:
	;
	v1110 = int32(2)
	v1111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if base.Ui32(v1111) < base.Ui32(v1110) {
		v1148 = v1110
		goto L270
	} else {
		goto L272
	}
L272:
	;
	v1120 = int32(12)
	v1121 = int32(1)
	goto L273
L273:
	;
	v1124 = v74 + v1120
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 4))) = v1126 - int32(1)
	if v1126 != 0 {
		v1137 = v1121
		goto L275
	} else {
		goto L276
	}
L274:
	;
	v1148 = v1137 + int32(1)
	goto L270
L275:
	;
	goto L274
L276:
	;
	v1133 = v1121 + int32(1)
	v1134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if base.Ui32(v1133) < base.Ui32(v1134) {
		v1120 = v1120 + int32(4)
		v1121 = v1133
		goto L273
	} else {
		goto L277
	}
L277:
	;
	v1137 = v1133
	goto L275
L278:
	;
	v1187 = v1098<<(uint(int32(2))%32) + v74 + int32(4)
	v1190 = v1098
	goto L285
L279:
	;
	v1150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if base.Ui32(v1150) <= base.Ui32(v1148) {
		goto L278
	} else {
		goto L280
	}
L280:
	;
	v1160 = v1148<<(uint(int32(2))%32) + int32(8)
	v1161 = v1148
	goto L281
L281:
	;
	v1164 = v74 + v1160
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 0, 4))) = v1166
	v1171 = v1161 + int32(1)
	v1172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if base.Ui32(v1171) < base.Ui32(v1172) {
		v1160 = v1160 + int32(4)
		v1161 = v1171
		goto L281
	} else {
		goto L283
	}
L282:
	;
	goto L278
L283:
	;
	goto L282
L284:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v1206)
	v1234 = int32(0)
	goto L235
L285:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 0, 4)))
	if v1195 != 0 {
		v1206 = v1190
		goto L284
	} else {
		goto L287
	}
L286:
	;
	v1206 = int32(0)
	goto L284
L287:
	;
	if base.B2i32(v1190 < int32(2)) == int32(0) {
		v1187 = v1187 - int32(4)
		v1190 = v1190 - int32(1)
		goto L285
	} else {
		goto L288
	}
L288:
	;
	goto L286
L289:
	;
	v1376 = v45
	v1379 = int32(-115)
	v1380 = v46
	goto L3
L290:
	;
	goto L291
L291:
	;
	v1237 = v12 + int32(16)
	v1239 = v12 + int32(4144)
	v1241 = int32(-98)
	if v74 == int32(0) {
		v1252 = v1241
		goto L293
	} else {
		goto L294
	}
L292:
	;
	if v1252 != 0 {
		goto L298
	} else {
		goto L299
	}
L293:
	;
	goto L292
L294:
	;
	if v1237 == int32(0) {
		v1252 = v1241
		goto L293
	} else {
		goto L295
	}
L295:
	;
	if l2 == int32(0) {
		v1252 = v1241
		goto L293
	} else {
		goto L296
	}
L296:
	;
	if v1239 == int32(0) {
		v1252 = v1241
		goto L293
	} else {
		goto L297
	}
L297:
	;
	v1250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 2))))
	v1251 = F_sp_exptmod_ex(m, v74, v1237, v1250, l2, v1239)
	mBase = m.M
	v1252 = v1251
	goto L293
L298:
	;
	v1376 = v45
	v1379 = int32(-112)
	v1380 = v46
	goto L3
L299:
	;
	goto L300
L300:
	;
	v1255 = v12 + int32(4144)
	v1256 = int32(1)
	v1258 = int32(-1)
	if v1255 == int32(0) {
		v1281 = v1258
		goto L302
	} else {
		goto L303
	}
L301:
	;
	if v1284 == int32(0) {
		goto L233
	} else {
		goto L318
	}
L302:
	;
	v1284 = v1281
	goto L301
L303:
	;
	v1261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 4, 1))))
	if v1261 == int32(1) {
		v1281 = v1258
		goto L302
	} else {
		goto L304
	}
L304:
	;
	v1264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v1264) {
		goto L305
	} else {
		goto L306
	}
L305:
	;
	v1284 = int32(1)
	goto L301
L306:
	;
	goto L307
L307:
	;
	if v1264 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L308:
	;
	goto L311
L309:
	;
	goto L310
L310:
	;
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 8, 4)))
	if base.Ui32(v1256) < base.Ui32(v1274) {
		v1281 = int32(1)
		goto L302
	} else {
		goto L314
	}
L311:
	;
	goto L313
L313:
	;
	v1284 = int32(-1)
	goto L301
L314:
	;
	if base.Ui32(v1274) < base.Ui32(v1256) {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v1279 = int32(-1)
	goto L317
L316:
	;
	v1279 = int32(0)
	goto L317
L317:
	;
	v1281 = v1279
	goto L302
L318:
	;
	goto L234
L319:
	;
	v1449 = v45
	v1452 = int32(0)
	v1453 = v46
	goto L2
L320:
	;
	goto L319
L321:
	;
	if v74 == int32(0) {
		goto L320
	} else {
		goto L322
	}
L322:
	;
	v1300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 2, 2))))
	v1301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	if base.Ui32(v1300) < base.Ui32(v1301) {
		goto L320
	} else {
		goto L323
	}
L323:
	;
	v1303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 0, 2))))
	v1304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
	if base.Ui32(v1304) < base.Ui32(v1303) {
		goto L320
	} else {
		goto L324
	}
L324:
	;
	v1307 = int32(2)
	if base.Ui32(v1303) < base.Ui32(v1307) {
		goto L325
	} else {
		goto L326
	}
L325:
	;
	v1311 = int32(3)
	goto L327
L326:
	;
	v1311 = v1303 + v1307
	goto L327
L327:
	;
	v1318 = v1294 - (v1311<<(uint(int32(2))%32)+int32(15))&int32(1048560)
	v1319 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 0, 2))))
	if base.Ui32(v1319) <= base.Ui32(int32(513)) {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v1324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
	v1325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 2, 2))))
	v1327 = int32(2)
	if base.Ui32(v1319) < base.Ui32(v1327) {
		goto L331
	} else {
		goto L332
	}
L329:
	;
	goto L330
L330:
	;
	goto L349
L331:
	;
	v1333 = int32(12)
	goto L333
L332:
	;
	v1333 = v1319<<(uint(v1327)%32) + int32(8)
	goto L333
L333:
	;
	v1335 = v1333 & int32(65532)
	if v1335 != 0 {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	base.MemoryCopy(m, v1318, v1288, v1335)
	goto L336
L335:
	;
	goto L336
L336:
	;
	v1338 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	v1339 = int32(2)
	if base.Ui32(v1338) < base.Ui32(v1339) {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	v1345 = int32(12)
	goto L339
L338:
	;
	v1345 = v1338<<(uint(v1339)%32) + int32(8)
	goto L339
L339:
	;
	if v1345 != 0 {
		goto L340
	} else {
		goto L341
	}
L340:
	;
	base.MemoryCopy(m, v1288, v74, v1345)
	goto L342
L341:
	;
	goto L342
L342:
	;
	v1348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 0, 2))))
	v1349 = int32(2)
	if base.Ui32(v1348) < base.Ui32(v1349) {
		goto L343
	} else {
		goto L344
	}
L343:
	;
	v1355 = int32(12)
	goto L345
L344:
	;
	v1355 = v1348<<(uint(v1349)%32) + int32(8)
	goto L345
L345:
	;
	if v1355 != 0 {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	base.MemoryCopy(m, v74, v1318, v1355)
	goto L348
L347:
	;
	goto L348
L348:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 2, 2))) = uint16(v1325)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))) = uint16(v1324)
	goto L330
L349:
	;
	goto L351
L351:
	;
	goto L320
L352:
	;
	v1376 = v1372
	v1379 = v1371
	v1380 = v4
	goto L3
L353:
	;
	if l2 != 0 {
		goto L361
	} else {
		goto L362
	}
L354:
	;
	v1387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 0, 2))))
	if v1387 == int32(0) {
		goto L357
	} else {
		goto L358
	}
L355:
	;
	goto L356
L356:
	;
	goto L353
L357:
	;
	v1399 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 0, 2))) = uint16(v1399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 8, 4))) = v1399
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 4, 1))) = uint8(v1399)
	goto L356
L358:
	;
	v1391 = v1387 << (uint(int32(2)) % 32)
	if v1391 == int32(0) {
		goto L357
	} else {
		goto L359
	}
L359:
	;
	base.MemoryFill(m, l2+int32(4128), int32(0), v1391)
	goto L357
L360:
	;
	v1427 = l2 + int32(2060)
	if v1427 != 0 {
		goto L368
	} else {
		goto L369
	}
L361:
	;
	v1407 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v1407 == int32(0) {
		goto L364
	} else {
		goto L365
	}
L362:
	;
	goto L363
L363:
	;
	goto L360
L364:
	;
	v1419 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v1419)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v1419
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v1419)
	goto L363
L365:
	;
	v1411 = v1407 << (uint(int32(2)) % 32)
	if v1411 == int32(0) {
		goto L364
	} else {
		goto L366
	}
L366:
	;
	base.MemoryFill(m, l2+int32(8), int32(0), v1411)
	goto L364
L367:
	;
	v1449 = v1376
	v1452 = v1379
	v1453 = v1380
	goto L2
L368:
	;
	v1429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 0, 2))))
	if v1429 == int32(0) {
		goto L371
	} else {
		goto L372
	}
L369:
	;
	goto L370
L370:
	;
	goto L367
L371:
	;
	v1441 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 0, 2))) = uint16(v1441)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 8, 4))) = v1441
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 4, 1))) = uint8(v1441)
	goto L370
L372:
	;
	v1433 = v1429 << (uint(int32(2)) % 32)
	if v1433 == int32(0) {
		goto L371
	} else {
		goto L373
	}
L373:
	;
	base.MemoryFill(m, l2+int32(2068), int32(0), v1433)
	goto L371
L374:
	;
	v1459 = base.AtomicFence(m)
	if v1453&int32(3) == int32(0) {
		goto L377
	} else {
		goto L378
	}
L375:
	;
	if l2 == int32(0) {
		v1541 = v1452
		goto L1
	} else {
		goto L402
	}
L376:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1509) {
		goto L393
	} else {
		goto L394
	}
L377:
	;
	v1508 = v1453
	v1509 = v1449
	goto L376
L378:
	;
	goto L379
L379:
	;
	if v1449 == int32(0) {
		goto L375
	} else {
		goto L380
	}
L380:
	;
	v1466 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 0, 1))) = uint8(v1466)
	v1468 = int32(1)
	v1469 = v1449 - v1468
	v1471 = v1453 + v1468
	if v1471&int32(3) == v1466 {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v1508 = v1471
	v1509 = v1469
	goto L376
L382:
	;
	goto L383
L383:
	;
	if v1469 == int32(0) {
		goto L375
	} else {
		goto L384
	}
L384:
	;
	v1478 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1, 1))) = uint8(v1478)
	v1480 = int32(2)
	v1481 = v1449 - v1480
	v1483 = v1453 + v1480
	if v1483&int32(3) == v1478 {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v1508 = v1483
	v1509 = v1481
	goto L376
L386:
	;
	goto L387
L387:
	;
	if v1481 == int32(0) {
		goto L375
	} else {
		goto L388
	}
L388:
	;
	v1490 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 2, 1))) = uint8(v1490)
	v1492 = int32(3)
	v1493 = v1449 - v1492
	v1495 = v1453 + v1492
	if v1495&v1492 == v1490 {
		goto L389
	} else {
		goto L390
	}
L389:
	;
	v1508 = v1495
	v1509 = v1493
	goto L376
L390:
	;
	goto L391
L391:
	;
	if v1493 == int32(0) {
		goto L375
	} else {
		goto L392
	}
L392:
	;
	v1502 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 3, 1))) = uint8(v1502)
	v1504 = int32(4)
	v1508 = v1453 + v1504
	v1509 = v1449 - v1504
	goto L376
L393:
	;
	v1514 = v1509 & int32(-4)
	if v1514 != 0 {
		goto L396
	} else {
		goto L397
	}
L394:
	;
	v1520 = v1508
	v1521 = v1509
	goto L395
L395:
	;
	if v1521 == int32(0) {
		goto L399
	} else {
		goto L400
	}
L396:
	;
	base.MemoryFill(m, v1508, int32(0), v1514)
	goto L398
L397:
	;
	goto L398
L398:
	;
	v1520 = v1508 + v1514
	v1521 = v1509 & int32(3)
	goto L395
L399:
	;
	v1529 = base.AtomicFence(m)
	goto L375
L400:
	;
	if v1521 == int32(0) {
		goto L399
	} else {
		goto L401
	}
L401:
	;
	base.MemoryFill(m, v1520, int32(0), v1521)
	goto L399
L402:
	;
	F_wolfSSL_Free(m, v1453)
	mBase = m.M
	v1536 = m.ExcPending
	if v1536 != 0 {
		goto L13
	} else {
		goto L403
	}
L403:
	;
	v1541 = v1452
	goto L1
L404:
	;
	v1569 = v12 + int32(16)
	if v1569 != 0 {
		goto L412
	} else {
		goto L413
	}
L405:
	;
	v1549 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547)), 0, 2))))
	if v1549 == int32(0) {
		goto L408
	} else {
		goto L409
	}
L406:
	;
	goto L407
L407:
	;
	goto L404
L408:
	;
	v1561 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547)), 0, 2))) = uint16(v1561)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547)), 8, 4))) = v1561
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547)), 4, 1))) = uint8(v1561)
	goto L407
L409:
	;
	v1553 = v1549 << (uint(int32(2)) % 32)
	if v1553 == int32(0) {
		goto L408
	} else {
		goto L410
	}
L410:
	;
	base.MemoryFill(m, v12+int32(4152), int32(0), v1553)
	goto L408
L411:
	;
	m.G0 = v12 + int32(6208)
	return v1541
L412:
	;
	v1571 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569)), 0, 2))))
	if v1571 == int32(0) {
		goto L415
	} else {
		goto L416
	}
L413:
	;
	goto L414
L414:
	;
	goto L411
L415:
	;
	v1583 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569)), 0, 2))) = uint16(v1583)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569)), 8, 4))) = v1583
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569)), 4, 1))) = uint8(v1583)
	goto L414
L416:
	;
	v1575 = v1571 << (uint(int32(2)) % 32)
	if v1575 == int32(0) {
		goto L415
	} else {
		goto L417
	}
L417:
	;
	base.MemoryFill(m, v12+int32(24), int32(0), v1575)
	goto L415
}
func F_wc_ERR_print_errors_fp(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v14 = F___pthread_mutex_lock(m, int32(18998096))
	mBase = m.M
	if v14 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v15 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v15 = int32(-106)
	goto L4
L3:
	;
	v15 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v19 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	m.G0 = v9 + int32(16)
	return
L8:
	;
	v21 = v19
	goto L11
L9:
	;
	goto L10
L10:
	;
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v45
	v59 = F___pthread_mutex_unlock(m, int32(18998096))
	mBase = m.M
	goto L18
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v28 = v21 + int32(12)
	v29 = F_strlen(m, v28)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v29
	v34 = F_fprintf(m, l0, int32(8935120), v9)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	F_wolfSSL_Free(m, v21)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v26 != 0 {
		v21 = v26
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	goto L7
L18:
	;
	goto L20
L20:
	;
	goto L17
}
func F_wc_EccPrivateKeyToPKCS8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_eccToPKCS8(m, l0, l1, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wc_EncodeSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(192)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v5
	base.MemoryFill(m, v9+int32(80), v5, int32(100))
	switch l3 - int32(2092137208) {
	case 0:
		v35 = int32(15939967)
		v37 = v35
		v38 = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v38
		v40 = v37
	case 1:
		v35 = int32(15939994)
		v37 = v35
		v38 = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v38
		v40 = v37
	case 2, 5:
		v40 = v5
	case 3:
		v35 = int32(15939958)
		v37 = v35
		v38 = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v38
		v40 = v37
	case 4:
		v35 = int32(15939985)
		v37 = v35
		v38 = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v38
		v40 = v37
	case 6:
		v35 = int32(15939949)
		v37 = v35
		v38 = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v38
		v40 = v37
	case 7:
		v35 = int32(15939976)
		v37 = v35
		v38 = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v38
		v40 = v37
	default:
		if l3 == int32(55217117) {
			v37 = int32(15939936)
			v38 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v38
			v40 = v37
		} else {
			if l3 != int32(2097410353) {
				v40 = v5
			} else {
				v37 = int32(15939944)
				v38 = int32(5)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v38
				v40 = v37
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v40
	if l0 == l1 {
		if l2 != 0 {
			base.MemoryCopy(m, v9, l1, l2)
		} else {
		}
		v44 = v9
	} else {
		v44 = l1
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = v44
	v47 = int32(0)
	v54 = F_SizeASN_Items(m, int32(15940752), v9+int32(80), int32(5), v9+int32(76))
	mBase = m.M
	if v54 == v47 {
		v61 = F_SetASN_Items(m, int32(15940752), v9+int32(80), int32(5), l0)
		mBase = m.M
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
		v63 = v62
	} else {
		v63 = v47
	}
	m.G0 = v9 + int32(192)
	return v63
}
func F_wc_EncryptedInfoParse(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v461 int32
	_ = v461
	var v470 int32
	_ = v470
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = int32(-173)
	if l0 == int32(0) {
		v470 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v470
L2:
	;
	if l1 == int32(0) {
		v470 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v470 = v16
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(int32(75)) < base.Ui32(l2) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v29 = int32(-1)
	goto L7
L6:
	;
	v29 = v23
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v29
	v31 = int32(15941887)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v39 = v32&int32(76) | l2&(v35^int32(-1))
	v42 = F_strlen(m, v31)
	mBase = m.M
	if v42 == int32(0) {
		v70 = v24
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v70 == int32(0) {
		v470 = v23
		goto L1
	} else {
		goto L21
	}
L9:
	;
	goto L8
L10:
	;
	if base.Ui32(v39) < base.Ui32(v42) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v70 = int32(0)
	goto L9
L12:
	;
	v46 = v24
	v48 = v39
	goto L13
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v51 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L14:
	;
	goto L11
L15:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941887, 0, 1))))
	if v54 == v51 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v56 = F_memcmp(m, v46, v31, v42)
	mBase = m.M
	if v56 == int32(0) {
		v70 = v46
		goto L9
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v59 = int32(1)
	v62 = v48 - v59
	if base.Ui32(v42) <= base.Ui32(v62) {
		v46 = v46 + v59
		v48 = v62
		goto L13
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	goto L14
L21:
	;
	v77 = l2 + v24
	if base.Ui32(v77) <= base.Ui32(v70) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v470 = int32(-132)
	goto L1
L23:
	;
	goto L24
L24:
	;
	v82 = v77 - v70
	if base.Ui32(int32(75)) < base.Ui32(v82) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v85 = int32(-1)
	goto L27
L26:
	;
	v85 = int32(0)
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v85
	v87 = int32(15941897)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v95 = v88&int32(76) | v82&(v91^int32(-1))
	v98 = F_strlen(m, v87)
	mBase = m.M
	if v98 == int32(0) {
		v126 = v70
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v126 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L29:
	;
	goto L28
L30:
	;
	if base.Ui32(v95) < base.Ui32(v98) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v126 = int32(0)
	goto L29
L32:
	;
	v102 = v70
	v104 = v95
	goto L33
L33:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v107 == int32(0) {
		goto L31
	} else {
		goto L35
	}
L34:
	;
	goto L31
L35:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941897, 0, 1))))
	if v110 == v107 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v112 = F_memcmp(m, v102, v87, v98)
	mBase = m.M
	if v112 == int32(0) {
		v126 = v102
		goto L29
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v115 = int32(1)
	v118 = v104 - v115
	if base.Ui32(v98) <= base.Ui32(v118) {
		v102 = v102 + v115
		v104 = v118
		goto L33
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	goto L34
L41:
	;
	v470 = int32(-132)
	goto L1
L42:
	;
	goto L43
L43:
	;
	v134 = int32(8)
	v136 = v126 + v134
	if base.Ui32(v77) <= base.Ui32(v136) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v470 = int32(-132)
	goto L1
L45:
	;
	goto L46
L46:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	if v139 == int32(58) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v142 = int32(9)
	v144 = v126 + v142
	if base.Ui32(v77) <= base.Ui32(v144) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v148 = v134
	v149 = v139
	goto L49
L49:
	;
	v157 = v126 + v148 + base.B2i32(v149&int32(255) == int32(32))
	v158 = v77 - v157
	if base.Ui32(int32(75)) < base.Ui32(v158) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v470 = int32(-132)
	goto L1
L51:
	;
	goto L52
L52:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	v148 = v142
	v149 = v147
	goto L49
L53:
	;
	v161 = int32(-1)
	goto L55
L54:
	;
	v161 = int32(0)
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v161
	v163 = int32(8864757)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v171 = v158&(v164^int32(-1)) | v168&int32(76)
	v174 = F_strlen(m, v163)
	mBase = m.M
	if v174 == int32(0) {
		v202 = v157
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if base.Ui32(v202) <= base.Ui32(v157) {
		goto L69
	} else {
		goto L70
	}
L57:
	;
	goto L56
L58:
	;
	if base.Ui32(v171) < base.Ui32(v174) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v202 = int32(0)
	goto L57
L60:
	;
	v178 = v157
	v180 = v171
	goto L61
L61:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	if v183 == int32(0) {
		goto L59
	} else {
		goto L63
	}
L62:
	;
	goto L59
L63:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8864757, 0, 1))))
	if v186 == v183 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v188 = F_memcmp(m, v178, v163, v174)
	mBase = m.M
	if v188 == int32(0) {
		v202 = v178
		goto L57
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v191 = int32(1)
	v194 = v180 - v191
	if base.Ui32(v174) <= base.Ui32(v194) {
		v178 = v178 + v191
		v180 = v194
		goto L61
	} else {
		goto L68
	}
L67:
	;
	goto L66
L68:
	;
	goto L62
L69:
	;
	v470 = int32(-132)
	goto L1
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(v77) <= base.Ui32(v202) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v470 = int32(-132)
	goto L1
L73:
	;
	goto L74
L74:
	;
	v213 = v77 - v202
	if base.Ui32(int32(75)) < base.Ui32(v213) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v216 = int32(-1)
	goto L77
L76:
	;
	v216 = int32(0)
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v216
	v218 = int32(8931157)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v226 = v219&int32(76) | v213&(v222^int32(-1))
	v229 = F_strlen(m, v218)
	mBase = m.M
	if v229 == int32(0) {
		v257 = v202
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v262 = v202 - v157
	if int32(79) < v262 {
		goto L91
	} else {
		goto L92
	}
L79:
	;
	goto L78
L80:
	;
	if base.Ui32(v226) < base.Ui32(v229) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v257 = int32(0)
	goto L79
L82:
	;
	v233 = v202
	v235 = v226
	goto L83
L83:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	if v238 == int32(0) {
		goto L81
	} else {
		goto L85
	}
L84:
	;
	goto L81
L85:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8931157, 0, 1))))
	if v241 == v238 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v243 = F_memcmp(m, v233, v218, v229)
	mBase = m.M
	if v243 == int32(0) {
		v257 = v233
		goto L79
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v246 = int32(1)
	v249 = v235 - v246
	if base.Ui32(v229) <= base.Ui32(v249) {
		v233 = v233 + v246
		v235 = v249
		goto L83
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	goto L84
L91:
	;
	v470 = int32(-132)
	goto L1
L92:
	;
	goto L93
L93:
	;
	v267 = l0 + int32(24)
	if v262 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	base.MemoryCopy(m, v267, v157, v262)
	goto L96
L95:
	;
	goto L96
L96:
	;
	v270 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v267)), 0, 1))) = uint8(v270)
	v273 = int32(-173)
	if l0 == v270 {
		v364 = v273
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v366 != 0 {
		v470 = v366
		goto L1
	} else {
		goto L131
	}
L98:
	;
	v366 = v364
	goto L97
L99:
	;
	if v267 == int32(0) {
		v364 = v273
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v279 = F_strcmp(m, v267, int32(15941794))
	mBase = m.M
	if v279 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(34359738376)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v285 != 0 {
		v364 = int32(0)
		goto L98
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v290 = F_strcmp(m, v267, int32(15941802))
	mBase = m.M
	if v290 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(8)
	v366 = int32(0)
	goto L97
L105:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(103079215111)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v296 != 0 {
		v364 = int32(0)
		goto L98
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v301 = F_strcmp(m, v267, int32(15941815))
	mBase = m.M
	if v301 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(8)
	v366 = int32(0)
	goto L97
L109:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(68719476738)
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v307 != 0 {
		v364 = int32(0)
		goto L98
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v312 = F_strcmp(m, v267, int32(15941827))
	mBase = m.M
	if v312 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	v366 = int32(0)
	goto L97
L113:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(103079215106)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v318 != 0 {
		v364 = int32(0)
		goto L98
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v323 = F_strcmp(m, v267, int32(15941839))
	mBase = m.M
	if v323 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	v366 = int32(0)
	goto L97
L117:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(137438953474)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v329 != 0 {
		v364 = int32(0)
		goto L98
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v334 = F_strcmp(m, v267, int32(15941851))
	mBase = m.M
	if v334 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	v366 = int32(0)
	goto L97
L121:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(68719476740)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v340 != 0 {
		v364 = int32(0)
		goto L98
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v345 = F_strcmp(m, v267, int32(15941863))
	mBase = m.M
	if v345 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	v366 = int32(0)
	goto L97
L125:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(103079215108)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v351 != 0 {
		v364 = int32(0)
		goto L98
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v357 = F_strcmp(m, v267, int32(15941875))
	mBase = m.M
	if v357 != 0 {
		v364 = int32(-174)
		goto L98
	} else {
		goto L129
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	v366 = int32(0)
	goto L97
L129:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(137438953476)
	v360 = int32(0)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v361 != 0 {
		v364 = v360
		goto L98
	} else {
		goto L130
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	v364 = v360
	goto L98
L131:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(v213) < base.Ui32(v367+int32(1)) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v470 = int32(-132)
	goto L1
L133:
	;
	goto L134
L134:
	;
	if v257 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v216
	v375 = int32(8953108)
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v383 = v376&int32(76) | v213&(v379^int32(-1))
	v386 = F_strlen(m, v375)
	mBase = m.M
	if v386 == int32(0) {
		v414 = v202
		goto L139
	} else {
		goto L140
	}
L136:
	;
	v419 = v257
	goto L137
L137:
	;
	if base.Ui32(v419) <= base.Ui32(v202) {
		goto L151
	} else {
		goto L152
	}
L138:
	;
	v419 = v414
	goto L137
L139:
	;
	goto L138
L140:
	;
	if base.Ui32(v383) < base.Ui32(v386) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v414 = int32(0)
	goto L139
L142:
	;
	v390 = v202
	v392 = v383
	goto L143
L143:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	if v395 == int32(0) {
		goto L141
	} else {
		goto L145
	}
L144:
	;
	goto L141
L145:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8953108, 0, 1))))
	if v398 == v395 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v400 = F_memcmp(m, v390, v375, v386)
	mBase = m.M
	if v400 == int32(0) {
		v414 = v390
		goto L139
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v403 = int32(1)
	v406 = v392 - v403
	if base.Ui32(v386) <= base.Ui32(v406) {
		v390 = v390 + v403
		v392 = v406
		goto L143
	} else {
		goto L150
	}
L149:
	;
	goto L148
L150:
	;
	goto L144
L151:
	;
	v470 = int32(-132)
	goto L1
L152:
	;
	goto L153
L153:
	;
	v423 = v202 + int32(1)
	v424 = v419 - v423
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v424
	if base.Ui32(int32(32)) < base.Ui32(v424) {
		v470 = int32(-132)
		goto L1
	} else {
		goto L154
	}
L154:
	;
	if v424 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	base.MemoryCopy(m, l0+int32(104), v423, v424)
	goto L157
L156:
	;
	goto L157
L157:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
	v434 = v432 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(v434)
	if base.Ui32(v77) <= base.Ui32(v419) {
		v461 = v419
		goto L158
	} else {
		goto L159
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v461
	v470 = int32(0)
	goto L1
L159:
	;
	v444 = v419
	goto L160
L160:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
	switch v448 - int32(10) {
	case 0, 3:
		goto L162
	default:
		v461 = v444
		goto L158
	}
L161:
	;
	v461 = v77
	goto L158
L162:
	;
	v452 = v444 + int32(1)
	if v452 != v77 {
		v444 = v452
		goto L160
	} else {
		goto L163
	}
L163:
	;
	goto L161
}
func F_wc_ErrorString(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	v3 = int32(1008)
	v4 = l0 + v3
	if base.Ui32(v3) < base.Ui32(v4) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v14 = int32(80)
	if (l1^v13)&int32(3) != 0 {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v13 = int32(8535001)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4<<(uint(int32(2))%32)+int32(18537872))), 0, 4)))
	v13 = v12
	goto L1
L5:
	;
	v190 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 79, 1))) = uint8(v190)
	return
L6:
	;
	if v181 != 0 {
		goto L51
	} else {
		goto L52
	}
L7:
	;
	v181 = int32(0)
	v183 = v174
	goto L6
L8:
	;
	v155 = v147
	v156 = v148
	v157 = v149
	goto L45
L9:
	;
	if v137 == int32(0) {
		v174 = v138
		goto L7
	} else {
		goto L44
	}
L10:
	;
	v137 = v14
	v138 = l1
	v139 = v13
	goto L9
L11:
	;
	goto L12
L12:
	;
	if v13&int32(3) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v101 == int32(0) {
		v174 = v99
		goto L7
	} else {
		goto L35
	}
L14:
	;
	v98 = v14
	v99 = l1
	v100 = v13
	v101 = int32(1)
	goto L13
L15:
	;
	goto L16
L16:
	;
	goto L18
L18:
	;
	goto L19
L19:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v31)
	if v31 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v181 = v14
	v183 = l1
	goto L6
L21:
	;
	goto L22
L22:
	;
	v35 = int32(1)
	v36 = l1 + v35
	v38 = int32(79)
	v42 = v13 + v35
	if v42&int32(3) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v98 = v38
	v99 = v36
	v100 = v42
	v101 = int32(1)
	goto L13
L24:
	;
	goto L25
L25:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v49)
	if v49 == int32(0) {
		v181 = v38
		v183 = v36
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v53 = int32(2)
	v54 = l1 + v53
	v56 = int32(78)
	v60 = v13 + v53
	if v60&int32(3) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v98 = v56
	v99 = v54
	v100 = v60
	v101 = int32(1)
	goto L13
L28:
	;
	goto L29
L29:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v67)
	if v67 == int32(0) {
		v181 = v56
		v183 = v54
		goto L6
	} else {
		goto L30
	}
L30:
	;
	v71 = int32(3)
	v72 = l1 + v71
	v74 = int32(77)
	v78 = v13 + v71
	if v78&v71 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v98 = v74
	v99 = v72
	v100 = v78
	v101 = int32(1)
	goto L13
L32:
	;
	goto L33
L33:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v85)
	if v85 == int32(0) {
		v181 = v74
		v183 = v72
		goto L6
	} else {
		goto L34
	}
L34:
	;
	v89 = int32(4)
	v98 = int32(76)
	v99 = l1 + v89
	v100 = v13 + v89
	v101 = int32(1)
	goto L13
L35:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v105 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v181 = v98
	v183 = v99
	goto L6
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(v98) < base.Ui32(int32(4)) {
		v137 = v98
		v138 = v99
		v139 = v100
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v112 = v98
	v113 = v99
	v114 = v100
	goto L40
L40:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v122 = int32(-2139062144)
	if (int32(16843008)-v119|v119)&v122 != v122 {
		v147 = v112
		v148 = v113
		v149 = v114
		goto L8
	} else {
		goto L42
	}
L41:
	;
	v137 = v132
	v138 = v128
	v139 = v130
	goto L9
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v119
	v127 = int32(4)
	v128 = v113 + v127
	v130 = v114 + v127
	v132 = v112 - v127
	if base.Ui32(int32(3)) < base.Ui32(v132) {
		v112 = v132
		v113 = v128
		v114 = v130
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v147 = v137
	v148 = v138
	v149 = v139
	goto L8
L45:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v161)
	if v161 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v174 = v166
	goto L7
L47:
	;
	v181 = v155
	v183 = v156
	goto L6
L48:
	;
	goto L49
L49:
	;
	v165 = int32(1)
	v166 = v156 + v165
	v170 = v155 - v165
	if v170 != 0 {
		v155 = v170
		v156 = v166
		v157 = v157 + v165
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	base.MemoryFill(m, v183, int32(0), v181)
	goto L53
L52:
	;
	goto L53
L53:
	;
	goto L5
}
func F_wc_FreeRng(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	v2 = int32(0)
	if l0 == v2 {
		return int32(-173)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v9 != 0 {
			v10 = base.AtomicFence(m)
			v12 = v9 & int32(3)
			if v12 == int32(0) {
				base.MemoryFill(m, v9, int32(0), int32(128))
			} else {
				v19 = int32(4) - v12
				if v19 != 0 {
					base.MemoryFill(m, v9, int32(0), v19)
				} else {
				}
				v22 = v9 + v19
				v23 = int32(0)
				base.MemoryFill(m, v22, v23, int32(124))
				if v12 == v23 {
				} else {
					base.MemoryFill(m, v22+int32(124), int32(0), v12)
				}
			}
			v33 = base.AtomicFence(m)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v97 != 0 {
				F_wolfSSL_Free(m, v97)
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					return int32(0)
				} else {
					v102 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v102
					if v34|(v35|(v36|(v37|(v38|(v39|(v40|(v41|(v42|(v43|(v44|(v45|(v46|(v47|(v48|(v49|(v50|(v51|(v52|(v53|(v54|(v55|(v56|(v57|(v58|(v59|(v60|(v61|(v62|(v63|(v64|v65)))))))))))))))))))))))))))))) != 0 {
						v106 = int32(-199)
					} else {
						v106 = v102
					}
					v108 = v106
					v110 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v110)
					return v108
				}
			} else {
				v102 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v102
				if v34|(v35|(v36|(v37|(v38|(v39|(v40|(v41|(v42|(v43|(v44|(v45|(v46|(v47|(v48|(v49|(v50|(v51|(v52|(v53|(v54|(v55|(v56|(v57|(v58|(v59|(v60|(v61|(v62|(v63|(v64|v65)))))))))))))))))))))))))))))) != 0 {
					v106 = int32(-199)
				} else {
					v106 = v102
				}
				v108 = v106
				v110 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v110)
				return v108
			}
		} else {
			v108 = v2
			v110 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v110)
			return v108
		}
	}
}
func F_wc_GetPubX509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v4
	v9 = F_DecodeCertInternal(m, l0, l1, v4, l2, int32(1), v4)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if int32(0) <= v9 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v9
		} else {
		}
		return v9
	}
}
func F_wc_HKDF_Expand_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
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
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v359 int32
	_ = v359
	v12, v12__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(656)
	m.G0 = v17
	v19 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v19)
	v21 = int32(-173)
	v23 = l0 - int32(3)
	if base.Ui32(int32(5)) < base.Ui32(v23) {
		v359 = v21
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(656)
	return v359
L2:
	;
	if l5 == int32(0) {
		v359 = v21
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15988472)+v23)), 0, 1))))
	v32 = base.I32_div_u_s(l6, v31)
	if base.Ui32(int32(255)) < base.Ui32(v32+base.B2i32(l6 != v32*v31)) {
		v359 = v21
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v40 = int32(0)
	base.MemoryFill(m, v17+int32(16), v40, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 560, 4))) = l7
	v44, v44__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(576), v44, v44__h)
	base.Simd_p_v128_store(m, v17, int32(592), v12, v12__h)
	base.Simd_p_v128_store(m, v17, int32(608), v12, v12__h)
	base.Simd_p_v128_store(m, v17, int32(624), v12, v12__h)
	if l6 == v40 {
		v321 = v40
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v326 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v17, int32(624), v12, v12__h)
	base.Simd_p_v128_store(m, v17, int32(608), v12, v12__h)
	base.Simd_p_v128_store(m, v17, int32(592), v12, v12__h)
	base.Simd_p_v128_store(m, v17, int32(576), v12, v12__h)
	v335 = base.AtomicFence(m)
	v337 = v17 + int32(16)
	if v337 != 0 {
		goto L113
	} else {
		goto L114
	}
L6:
	;
	v65 = int32(0)
	v71 = int32(1)
	goto L7
L7:
	;
	v75 = F_wc_HmacSetKey_ex(m, v17+int32(16), l0, l1, l2, int32(1))
	mBase = m.M
	if v75 != 0 {
		v321 = v75
		goto L5
	} else {
		goto L9
	}
L8:
	;
	v321 = v288
	goto L5
L9:
	;
	v77 = v17 + int32(16)
	v79 = v17 + int32(576)
	if v71&int32(255) != int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v85 = v31
	goto L12
L11:
	;
	v85 = int32(0)
	goto L12
L12:
	;
	v87 = int32(-173)
	if v77 == int32(0) {
		v117 = v87
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v119 != 0 {
		v321 = v119
		goto L5
	} else {
		goto L31
	}
L14:
	;
	v119 = v117
	goto L13
L15:
	;
	if v85 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v91 = v79
	goto L18
L17:
	;
	v91 = int32(1)
	goto L18
L18:
	;
	if v91 == int32(0) {
		v117 = v87
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v94 = int32(0)
	if v85 == v94 {
		v117 = v94
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 549, 1))))
	if v97 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 548, 1))))
	v103 = F_HmacKeyHashUpdate(m, v100, v77, v17+int32(240))
	mBase = m.M
	if v103 != 0 {
		v117 = v103
		goto L14
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 548, 1))))
	switch v108 - int32(3) {
	case 0:
		goto L30
	case 1:
		goto L29
	case 2:
		goto L28
	case 3:
		goto L27
	case 4:
		goto L26
	case 5:
		goto L25
	default:
		v117 = int32(0)
		goto L14
	}
L24:
	;
	v104 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 549, 1))) = uint8(v104)
	goto L23
L25:
	;
	v116 = F_wc_Sha512Update(m, v77, v79, v85)
	mBase = m.M
	v117 = v116
	goto L14
L26:
	;
	v115 = F_wc_Sha512Update(m, v77, v79, v85)
	mBase = m.M
	v119 = v115
	goto L13
L27:
	;
	v114 = F_wc_Sha256Update(m, v77, v79, v85)
	mBase = m.M
	v119 = v114
	goto L13
L28:
	;
	v113 = F_wc_Sha256Update(m, v77, v79, v85)
	mBase = m.M
	v119 = v113
	goto L13
L29:
	;
	v112 = F_wc_ShaUpdate(m, v77, v79, v85)
	mBase = m.M
	v119 = v112
	goto L13
L30:
	;
	v111 = F_wc_Md5Update(m, v77, v79, v85)
	mBase = m.M
	v119 = v111
	goto L13
L31:
	;
	v121 = v17 + int32(16)
	v123 = int32(-173)
	if v121 == int32(0) {
		v153 = v123
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v155 != 0 {
		v321 = v155
		goto L5
	} else {
		goto L50
	}
L33:
	;
	v155 = v153
	goto L32
L34:
	;
	if l4 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v127 = l3
	goto L37
L36:
	;
	v127 = int32(1)
	goto L37
L37:
	;
	if v127 == int32(0) {
		v153 = v123
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v130 = int32(0)
	if l4 == v130 {
		v153 = v130
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 549, 1))))
	if v133 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 548, 1))))
	v139 = F_HmacKeyHashUpdate(m, v136, v121, v17+int32(240))
	mBase = m.M
	if v139 != 0 {
		v153 = v139
		goto L33
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 548, 1))))
	switch v144 - int32(3) {
	case 0:
		goto L49
	case 1:
		goto L48
	case 2:
		goto L47
	case 3:
		goto L46
	case 4:
		goto L45
	case 5:
		goto L44
	default:
		v153 = int32(0)
		goto L33
	}
L43:
	;
	v140 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 549, 1))) = uint8(v140)
	goto L42
L44:
	;
	v152 = F_wc_Sha512Update(m, v121, l3, l4)
	mBase = m.M
	v153 = v152
	goto L33
L45:
	;
	v151 = F_wc_Sha512Update(m, v121, l3, l4)
	mBase = m.M
	v155 = v151
	goto L32
L46:
	;
	v150 = F_wc_Sha256Update(m, v121, l3, l4)
	mBase = m.M
	v155 = v150
	goto L32
L47:
	;
	v149 = F_wc_Sha256Update(m, v121, l3, l4)
	mBase = m.M
	v155 = v149
	goto L32
L48:
	;
	v148 = F_wc_ShaUpdate(m, v121, l3, l4)
	mBase = m.M
	v155 = v148
	goto L32
L49:
	;
	v147 = F_wc_Md5Update(m, v121, l3, l4)
	mBase = m.M
	v155 = v147
	goto L32
L50:
	;
	v157 = v17 + int32(16)
	v159 = v17 + int32(15)
	v160 = int32(1)
	v162 = int32(-173)
	if v157 == int32(0) {
		v192 = v162
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v194 != 0 {
		v321 = v194
		goto L5
	} else {
		goto L69
	}
L52:
	;
	v194 = v192
	goto L51
L53:
	;
	goto L54
L54:
	;
	goto L56
L56:
	;
	if v159 == int32(0) {
		v192 = v162
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L58
L58:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 549, 1))))
	if v172 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 548, 1))))
	v178 = F_HmacKeyHashUpdate(m, v175, v157, v17+int32(240))
	mBase = m.M
	if v178 != 0 {
		v192 = v178
		goto L52
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 548, 1))))
	switch v183 - int32(3) {
	case 0:
		goto L68
	case 1:
		goto L67
	case 2:
		goto L66
	case 3:
		goto L65
	case 4:
		goto L64
	case 5:
		goto L63
	default:
		v192 = int32(0)
		goto L52
	}
L62:
	;
	v179 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 549, 1))) = uint8(v179)
	goto L61
L63:
	;
	v191 = F_wc_Sha512Update(m, v157, v159, v160)
	mBase = m.M
	v192 = v191
	goto L52
L64:
	;
	v190 = F_wc_Sha512Update(m, v157, v159, v160)
	mBase = m.M
	v194 = v190
	goto L51
L65:
	;
	v189 = F_wc_Sha256Update(m, v157, v159, v160)
	mBase = m.M
	v194 = v189
	goto L51
L66:
	;
	v188 = F_wc_Sha256Update(m, v157, v159, v160)
	mBase = m.M
	v194 = v188
	goto L51
L67:
	;
	v187 = F_wc_ShaUpdate(m, v157, v159, v160)
	mBase = m.M
	v194 = v187
	goto L51
L68:
	;
	v186 = F_wc_Md5Update(m, v157, v159, v160)
	mBase = m.M
	v194 = v186
	goto L51
L69:
	;
	v196 = v17 + int32(16)
	v198 = v17 + int32(576)
	v201 = int32(-173)
	if v196 == int32(0) {
		v286 = v201
		goto L71
	} else {
		goto L72
	}
L70:
	;
	if v286 != 0 {
		v321 = v286
		goto L5
	} else {
		goto L104
	}
L71:
	;
	goto L70
L72:
	;
	if v198 == int32(0) {
		v286 = v201
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 549, 1))))
	if v206 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 548, 1))))
	v212 = F_HmacKeyHashUpdate(m, v209, v196, v17+int32(240))
	mBase = m.M
	if v212 != 0 {
		v286 = v212
		goto L71
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 548, 1))))
	switch v217 - int32(3) {
	case 0:
		goto L84
	case 1:
		goto L83
	case 2:
		goto L82
	case 3:
		goto L81
	case 4:
		goto L80
	case 5:
		goto L79
	default:
		v286 = int32(-173)
		goto L71
	}
L77:
	;
	v213 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 549, 1))) = uint8(v213)
	goto L76
L78:
	;
	if v282 != 0 {
		v286 = v282
		goto L71
	} else {
		goto L103
	}
L79:
	;
	v271 = v17 + int32(496)
	v272 = F_wc_Sha512Final(m, v196, v271)
	mBase = m.M
	if v272 != 0 {
		v286 = v272
		goto L71
	} else {
		goto L100
	}
L80:
	;
	v261 = v17 + int32(496)
	v262 = F_wc_Sha384Final(m, v196, v261)
	mBase = m.M
	if v262 != 0 {
		v286 = v262
		goto L71
	} else {
		goto L97
	}
L81:
	;
	v251 = v17 + int32(496)
	v252 = F_wc_Sha256Final(m, v196, v251)
	mBase = m.M
	if v252 != 0 {
		v286 = v252
		goto L71
	} else {
		goto L94
	}
L82:
	;
	v241 = v17 + int32(496)
	v242 = F_wc_Sha224Final(m, v196, v241)
	mBase = m.M
	if v242 != 0 {
		v286 = v242
		goto L71
	} else {
		goto L91
	}
L83:
	;
	v231 = v17 + int32(496)
	v232 = F_wc_ShaFinal(m, v196, v231)
	mBase = m.M
	if v232 != 0 {
		v286 = v232
		goto L71
	} else {
		goto L88
	}
L84:
	;
	v221 = v17 + int32(496)
	v222 = F_wc_Md5Final(m, v196, v221)
	mBase = m.M
	if v222 != 0 {
		v286 = v222
		goto L71
	} else {
		goto L85
	}
L85:
	;
	v226 = F_wc_Md5Update(m, v196, v17+int32(368), int32(64))
	mBase = m.M
	if v226 != 0 {
		v286 = v226
		goto L71
	} else {
		goto L86
	}
L86:
	;
	v228 = F_wc_Md5Update(m, v196, v221, int32(16))
	mBase = m.M
	if v228 != 0 {
		v286 = v228
		goto L71
	} else {
		goto L87
	}
L87:
	;
	v229 = F_wc_Md5Final(m, v196, v198)
	mBase = m.M
	v282 = v229
	goto L78
L88:
	;
	v236 = F_wc_ShaUpdate(m, v196, v17+int32(368), int32(64))
	mBase = m.M
	if v236 != 0 {
		v286 = v236
		goto L71
	} else {
		goto L89
	}
L89:
	;
	v238 = F_wc_ShaUpdate(m, v196, v231, int32(20))
	mBase = m.M
	if v238 != 0 {
		v286 = v238
		goto L71
	} else {
		goto L90
	}
L90:
	;
	v239 = F_wc_ShaFinal(m, v196, v198)
	mBase = m.M
	v282 = v239
	goto L78
L91:
	;
	v246 = F_wc_Sha256Update(m, v196, v17+int32(368), int32(64))
	mBase = m.M
	if v246 != 0 {
		v286 = v246
		goto L71
	} else {
		goto L92
	}
L92:
	;
	v248 = F_wc_Sha256Update(m, v196, v241, int32(28))
	mBase = m.M
	if v248 != 0 {
		v286 = v248
		goto L71
	} else {
		goto L93
	}
L93:
	;
	v249 = F_wc_Sha224Final(m, v196, v198)
	mBase = m.M
	v282 = v249
	goto L78
L94:
	;
	v256 = F_wc_Sha256Update(m, v196, v17+int32(368), int32(64))
	mBase = m.M
	if v256 != 0 {
		v286 = v256
		goto L71
	} else {
		goto L95
	}
L95:
	;
	v258 = F_wc_Sha256Update(m, v196, v251, int32(32))
	mBase = m.M
	if v258 != 0 {
		v286 = v258
		goto L71
	} else {
		goto L96
	}
L96:
	;
	v259 = F_wc_Sha256Final(m, v196, v198)
	mBase = m.M
	v282 = v259
	goto L78
L97:
	;
	v266 = F_wc_Sha512Update(m, v196, v17+int32(368), int32(128))
	mBase = m.M
	if v266 != 0 {
		v286 = v266
		goto L71
	} else {
		goto L98
	}
L98:
	;
	v268 = F_wc_Sha512Update(m, v196, v261, int32(48))
	mBase = m.M
	if v268 != 0 {
		v286 = v268
		goto L71
	} else {
		goto L99
	}
L99:
	;
	v269 = F_wc_Sha384Final(m, v196, v198)
	mBase = m.M
	v282 = v269
	goto L78
L100:
	;
	v276 = F_wc_Sha512Update(m, v196, v17+int32(368), int32(128))
	mBase = m.M
	if v276 != 0 {
		v286 = v276
		goto L71
	} else {
		goto L101
	}
L101:
	;
	v278 = F_wc_Sha512Update(m, v196, v271, int32(64))
	mBase = m.M
	if v278 != 0 {
		v286 = v278
		goto L71
	} else {
		goto L102
	}
L102:
	;
	v279 = F_wc_Sha512Final(m, v196, v198)
	mBase = m.M
	v282 = v279
	goto L78
L103:
	;
	v283 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 549, 1))) = uint8(v283)
	v286 = v283
	goto L71
L104:
	;
	v288 = int32(0)
	v291 = l6 - v65
	if base.Ui32(v31) <= base.Ui32(v291) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v293 = int32(-1)
	goto L107
L106:
	;
	v293 = v288
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 652, 4))) = v293
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 652, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 652, 4)))
	v301 = v295&v31 | v291&(v297^int32(-1))
	if v301 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	base.MemoryCopy(m, l5+v65, v17+int32(576), v301)
	goto L110
L109:
	;
	goto L110
L110:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))))
	v308 = v306 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v308)
	v310 = v65 + v301
	if base.Ui32(v310) < base.Ui32(l6) {
		v65 = v310
		v71 = v308
		goto L7
	} else {
		goto L111
	}
L111:
	;
	goto L8
L112:
	;
	v359 = v321
	goto L1
L113:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 548, 1))))
	switch v338 - int32(5) {
	case 0:
		goto L120
	case 1:
		goto L119
	case 2:
		goto L118
	case 3:
		goto L117
	default:
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	goto L112
L116:
	;
	v345 = base.AtomicFence(m)
	base.MemoryFill(m, v337, int32(0), int32(552))
	v349 = base.AtomicFence(m)
	goto L115
L117:
	;
	F_wc_Sha512Free(m, v337)
	mBase = m.M
	goto L116
L118:
	;
	F_wc_Sha512Free(m, v337)
	mBase = m.M
	goto L116
L119:
	;
	F_wc_Sha224Free(m, v337)
	mBase = m.M
	goto L116
L120:
	;
	F_wc_Sha224Free(m, v337)
	mBase = m.M
	goto L116
}
func F_wc_HKDF_Extract_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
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
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	v11 = m.G0
	v13 = v11 - int32(624)
	m.G0 = v13
	v17 = l0 - int32(3)
	if base.Ui32(v17) <= base.Ui32(int32(5)) {
		if l1 == int32(0) {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(15988472))), 0, 1))))
			if v24 != 0 {
				base.MemoryFill(m, v13+int32(560), int32(0), v24)
			} else {
			}
			v31 = v13 + int32(560)
			v32 = v24
		} else {
			v31 = l1
			v32 = l2
		}
		base.MemoryFill(m, v13, int32(0), int32(552))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 4))) = l6
		v38 = F_wc_HmacSetKey_ex(m, v13, l0, v31, v32, int32(1))
		mBase = m.M
		if v38 != 0 {
			v162 = v38
		} else {
			v40 = int32(-173)
			if v13 == int32(0) {
				v70 = v40
				v72 = v70
			} else {
				if l4 != 0 {
					v44 = l3
				} else {
					v44 = int32(1)
				}
				if v44 == int32(0) {
					v70 = v40
					v72 = v70
				} else {
					v47 = int32(0)
					if l4 == v47 {
						v70 = v47
						v72 = v70
					} else {
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))))
						if v50 == int32(0) {
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
							v56 = F_HmacKeyHashUpdate(m, v53, v13, v13+int32(224))
							mBase = m.M
							if v56 != 0 {
								v70 = v56
								v72 = v70
							} else {
								v57 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v57)
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
								switch v61 - int32(3) {
								case 0:
									v64 = F_wc_Md5Update(m, v13, l3, l4)
									mBase = m.M
									v72 = v64
								case 1:
									v65 = F_wc_ShaUpdate(m, v13, l3, l4)
									mBase = m.M
									v72 = v65
								case 2:
									v66 = F_wc_Sha256Update(m, v13, l3, l4)
									mBase = m.M
									v72 = v66
								case 3:
									v67 = F_wc_Sha256Update(m, v13, l3, l4)
									mBase = m.M
									v72 = v67
								case 4:
									v68 = F_wc_Sha512Update(m, v13, l3, l4)
									mBase = m.M
									v72 = v68
								case 5:
									v69 = F_wc_Sha512Update(m, v13, l3, l4)
									mBase = m.M
									v70 = v69
									v72 = v70
								default:
									v70 = int32(0)
									v72 = v70
								}
							}
						} else {
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
							switch v61 - int32(3) {
							case 0:
								v64 = F_wc_Md5Update(m, v13, l3, l4)
								mBase = m.M
								v72 = v64
							case 1:
								v65 = F_wc_ShaUpdate(m, v13, l3, l4)
								mBase = m.M
								v72 = v65
							case 2:
								v66 = F_wc_Sha256Update(m, v13, l3, l4)
								mBase = m.M
								v72 = v66
							case 3:
								v67 = F_wc_Sha256Update(m, v13, l3, l4)
								mBase = m.M
								v72 = v67
							case 4:
								v68 = F_wc_Sha512Update(m, v13, l3, l4)
								mBase = m.M
								v72 = v68
							case 5:
								v69 = F_wc_Sha512Update(m, v13, l3, l4)
								mBase = m.M
								v70 = v69
								v72 = v70
							default:
								v70 = int32(0)
								v72 = v70
							}
						}
					}
				}
			}
			if v72 != 0 {
				v162 = v72
			} else {
				v75 = int32(-173)
				if v13 == int32(0) {
					v160 = v75
				} else {
					if l5 == int32(0) {
						v160 = v75
					} else {
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))))
						if v80 == int32(0) {
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
							v86 = F_HmacKeyHashUpdate(m, v83, v13, v13+int32(224))
							mBase = m.M
							if v86 != 0 {
								v160 = v86
							} else {
								v87 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v87)
								v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
								switch v91 - int32(3) {
								case 0:
									v95 = v13 + int32(480)
									v96 = F_wc_Md5Final(m, v13, v95)
									mBase = m.M
									if v96 != 0 {
										v160 = v96
									} else {
										v100 = F_wc_Md5Update(m, v13, v13+int32(352), int32(64))
										mBase = m.M
										if v100 != 0 {
											v160 = v100
										} else {
											v102 = F_wc_Md5Update(m, v13, v95, int32(16))
											mBase = m.M
											if v102 != 0 {
												v160 = v102
											} else {
												v103 = F_wc_Md5Final(m, v13, l5)
												mBase = m.M
												v156 = v103
												if v156 != 0 {
													v160 = v156
												} else {
													v157 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
													v160 = v157
												}
											}
										}
									}
								case 1:
									v105 = v13 + int32(480)
									v106 = F_wc_ShaFinal(m, v13, v105)
									mBase = m.M
									if v106 != 0 {
										v160 = v106
									} else {
										v110 = F_wc_ShaUpdate(m, v13, v13+int32(352), int32(64))
										mBase = m.M
										if v110 != 0 {
											v160 = v110
										} else {
											v112 = F_wc_ShaUpdate(m, v13, v105, int32(20))
											mBase = m.M
											if v112 != 0 {
												v160 = v112
											} else {
												v113 = F_wc_ShaFinal(m, v13, l5)
												mBase = m.M
												v156 = v113
												if v156 != 0 {
													v160 = v156
												} else {
													v157 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
													v160 = v157
												}
											}
										}
									}
								case 2:
									v115 = v13 + int32(480)
									v116 = F_wc_Sha224Final(m, v13, v115)
									mBase = m.M
									if v116 != 0 {
										v160 = v116
									} else {
										v120 = F_wc_Sha256Update(m, v13, v13+int32(352), int32(64))
										mBase = m.M
										if v120 != 0 {
											v160 = v120
										} else {
											v122 = F_wc_Sha256Update(m, v13, v115, int32(28))
											mBase = m.M
											if v122 != 0 {
												v160 = v122
											} else {
												v123 = F_wc_Sha224Final(m, v13, l5)
												mBase = m.M
												v156 = v123
												if v156 != 0 {
													v160 = v156
												} else {
													v157 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
													v160 = v157
												}
											}
										}
									}
								case 3:
									v125 = v13 + int32(480)
									v126 = F_wc_Sha256Final(m, v13, v125)
									mBase = m.M
									if v126 != 0 {
										v160 = v126
									} else {
										v130 = F_wc_Sha256Update(m, v13, v13+int32(352), int32(64))
										mBase = m.M
										if v130 != 0 {
											v160 = v130
										} else {
											v132 = F_wc_Sha256Update(m, v13, v125, int32(32))
											mBase = m.M
											if v132 != 0 {
												v160 = v132
											} else {
												v133 = F_wc_Sha256Final(m, v13, l5)
												mBase = m.M
												v156 = v133
												if v156 != 0 {
													v160 = v156
												} else {
													v157 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
													v160 = v157
												}
											}
										}
									}
								case 4:
									v135 = v13 + int32(480)
									v136 = F_wc_Sha384Final(m, v13, v135)
									mBase = m.M
									if v136 != 0 {
										v160 = v136
									} else {
										v140 = F_wc_Sha512Update(m, v13, v13+int32(352), int32(128))
										mBase = m.M
										if v140 != 0 {
											v160 = v140
										} else {
											v142 = F_wc_Sha512Update(m, v13, v135, int32(48))
											mBase = m.M
											if v142 != 0 {
												v160 = v142
											} else {
												v143 = F_wc_Sha384Final(m, v13, l5)
												mBase = m.M
												v156 = v143
												if v156 != 0 {
													v160 = v156
												} else {
													v157 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
													v160 = v157
												}
											}
										}
									}
								case 5:
									v145 = v13 + int32(480)
									v146 = F_wc_Sha512Final(m, v13, v145)
									mBase = m.M
									if v146 != 0 {
										v160 = v146
									} else {
										v150 = F_wc_Sha512Update(m, v13, v13+int32(352), int32(128))
										mBase = m.M
										if v150 != 0 {
											v160 = v150
										} else {
											v152 = F_wc_Sha512Update(m, v13, v145, int32(64))
											mBase = m.M
											if v152 != 0 {
												v160 = v152
											} else {
												v153 = F_wc_Sha512Final(m, v13, l5)
												mBase = m.M
												v156 = v153
												if v156 != 0 {
													v160 = v156
												} else {
													v157 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
													v160 = v157
												}
											}
										}
									}
								default:
									v160 = int32(-173)
								}
							}
						} else {
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
							switch v91 - int32(3) {
							case 0:
								v95 = v13 + int32(480)
								v96 = F_wc_Md5Final(m, v13, v95)
								mBase = m.M
								if v96 != 0 {
									v160 = v96
								} else {
									v100 = F_wc_Md5Update(m, v13, v13+int32(352), int32(64))
									mBase = m.M
									if v100 != 0 {
										v160 = v100
									} else {
										v102 = F_wc_Md5Update(m, v13, v95, int32(16))
										mBase = m.M
										if v102 != 0 {
											v160 = v102
										} else {
											v103 = F_wc_Md5Final(m, v13, l5)
											mBase = m.M
											v156 = v103
											if v156 != 0 {
												v160 = v156
											} else {
												v157 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
												v160 = v157
											}
										}
									}
								}
							case 1:
								v105 = v13 + int32(480)
								v106 = F_wc_ShaFinal(m, v13, v105)
								mBase = m.M
								if v106 != 0 {
									v160 = v106
								} else {
									v110 = F_wc_ShaUpdate(m, v13, v13+int32(352), int32(64))
									mBase = m.M
									if v110 != 0 {
										v160 = v110
									} else {
										v112 = F_wc_ShaUpdate(m, v13, v105, int32(20))
										mBase = m.M
										if v112 != 0 {
											v160 = v112
										} else {
											v113 = F_wc_ShaFinal(m, v13, l5)
											mBase = m.M
											v156 = v113
											if v156 != 0 {
												v160 = v156
											} else {
												v157 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
												v160 = v157
											}
										}
									}
								}
							case 2:
								v115 = v13 + int32(480)
								v116 = F_wc_Sha224Final(m, v13, v115)
								mBase = m.M
								if v116 != 0 {
									v160 = v116
								} else {
									v120 = F_wc_Sha256Update(m, v13, v13+int32(352), int32(64))
									mBase = m.M
									if v120 != 0 {
										v160 = v120
									} else {
										v122 = F_wc_Sha256Update(m, v13, v115, int32(28))
										mBase = m.M
										if v122 != 0 {
											v160 = v122
										} else {
											v123 = F_wc_Sha224Final(m, v13, l5)
											mBase = m.M
											v156 = v123
											if v156 != 0 {
												v160 = v156
											} else {
												v157 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
												v160 = v157
											}
										}
									}
								}
							case 3:
								v125 = v13 + int32(480)
								v126 = F_wc_Sha256Final(m, v13, v125)
								mBase = m.M
								if v126 != 0 {
									v160 = v126
								} else {
									v130 = F_wc_Sha256Update(m, v13, v13+int32(352), int32(64))
									mBase = m.M
									if v130 != 0 {
										v160 = v130
									} else {
										v132 = F_wc_Sha256Update(m, v13, v125, int32(32))
										mBase = m.M
										if v132 != 0 {
											v160 = v132
										} else {
											v133 = F_wc_Sha256Final(m, v13, l5)
											mBase = m.M
											v156 = v133
											if v156 != 0 {
												v160 = v156
											} else {
												v157 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
												v160 = v157
											}
										}
									}
								}
							case 4:
								v135 = v13 + int32(480)
								v136 = F_wc_Sha384Final(m, v13, v135)
								mBase = m.M
								if v136 != 0 {
									v160 = v136
								} else {
									v140 = F_wc_Sha512Update(m, v13, v13+int32(352), int32(128))
									mBase = m.M
									if v140 != 0 {
										v160 = v140
									} else {
										v142 = F_wc_Sha512Update(m, v13, v135, int32(48))
										mBase = m.M
										if v142 != 0 {
											v160 = v142
										} else {
											v143 = F_wc_Sha384Final(m, v13, l5)
											mBase = m.M
											v156 = v143
											if v156 != 0 {
												v160 = v156
											} else {
												v157 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
												v160 = v157
											}
										}
									}
								}
							case 5:
								v145 = v13 + int32(480)
								v146 = F_wc_Sha512Final(m, v13, v145)
								mBase = m.M
								if v146 != 0 {
									v160 = v146
								} else {
									v150 = F_wc_Sha512Update(m, v13, v13+int32(352), int32(128))
									mBase = m.M
									if v150 != 0 {
										v160 = v150
									} else {
										v152 = F_wc_Sha512Update(m, v13, v145, int32(64))
										mBase = m.M
										if v152 != 0 {
											v160 = v152
										} else {
											v153 = F_wc_Sha512Final(m, v13, l5)
											mBase = m.M
											v156 = v153
											if v156 != 0 {
												v160 = v156
											} else {
												v157 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v157)
												v160 = v157
											}
										}
									}
								}
							default:
								v160 = int32(-173)
							}
						}
					}
				}
				v162 = v160
			}
		}
		if v13 != 0 {
			v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
			switch v163 - int32(5) {
			case 0:
				F_wc_Sha224Free(m, v13)
				mBase = m.M
			case 1:
				F_wc_Sha224Free(m, v13)
				mBase = m.M
			case 2:
				F_wc_Sha512Free(m, v13)
				mBase = m.M
			case 3:
				F_wc_Sha512Free(m, v13)
				mBase = m.M
			default:
			}
			v170 = base.AtomicFence(m)
			base.MemoryFill(m, v13, int32(0), int32(552))
			v174 = base.AtomicFence(m)
		} else {
		}
		v177 = v162
	} else {
		v177 = int32(-173)
	}
	m.G0 = v13 + int32(624)
	return v177
}
func F_wc_HashInit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	v3 = int32(0)
	v4 = int32(-2)
	if l0 == v3 {
		v23 = int32(-173)
		v25 = v23
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = l1
		switch l1 - int32(1) {
		case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
			v23 = int32(-232)
			v25 = v23
		case 2:
			v14 = F_wc_InitMd5_ex(m, l0, v3, v4)
			mBase = m.M
			v25 = v14
		case 3:
			v15 = F_wc_InitSha_ex(m, l0, v3, v4)
			mBase = m.M
			v25 = v15
		case 4:
			v16 = F_wc_InitSha224_ex(m, l0, v3, v4)
			mBase = m.M
			v25 = v16
		case 5:
			v17 = F_wc_InitSha256_ex(m, l0, v3, v4)
			mBase = m.M
			v25 = v17
		case 6:
			v18 = F_wc_InitSha384_ex(m, l0, v3, v4)
			mBase = m.M
			v25 = v18
		case 7:
			v19 = F_wc_InitSha512_ex(m, l0, v3, v4)
			mBase = m.M
			v25 = v19
		case 15:
			v20 = F_wc_InitSha512_224_ex(m, l0, v3, v4)
			mBase = m.M
			v25 = v20
		case 16:
			v21 = F_wc_InitSha512_256_ex(m, l0, v3, v4)
			mBase = m.M
			v25 = v21
		default:
			v23 = int32(-173)
			v25 = v23
		}
	}
	return v25
}
func F_wc_HmacFinal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v106 int32
	_ = v106
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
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
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v201 int32
	_ = v201
	var v202, v202__h uint64
	_, _ = v202, v202__h
	var v205 int32
	_ = v205
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v209 int32
	_ = v209
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v320, v320__h uint64
	_, _ = v320, v320__h
	var v323 int32
	_ = v323
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v327 int32
	_ = v327
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v331 int32
	_ = v331
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v361 int32
	_ = v361
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v427, v427__h uint64
	_, _ = v427, v427__h
	var v428 int32
	_ = v428
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v484 int32
	_ = v484
	var v496 int32
	_ = v496
	var v508 int32
	_ = v508
	var v520 int32
	_ = v520
	var v532 int32
	_ = v532
	var v542 int32
	_ = v542
	var v545 int64
	_ = v545
	var v547 int32
	_ = v547
	var v548, v548__h uint64
	_, _ = v548, v548__h
	var v556, v556__h uint64
	_, _ = v556, v556__h
	var v559, v559__h uint64
	_, _ = v559, v559__h
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v588 int32
	_ = v588
	var v600 int32
	_ = v600
	var v612 int32
	_ = v612
	var v624 int32
	_ = v624
	var v636 int32
	_ = v636
	var v648 int32
	_ = v648
	var v658 int32
	_ = v658
	var v661 int64
	_ = v661
	var v663 int32
	_ = v663
	var v664, v664__h uint64
	_, _ = v664, v664__h
	var v672, v672__h uint64
	_, _ = v672, v672__h
	var v675, v675__h uint64
	_, _ = v675, v675__h
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v700 int32
	_ = v700
	var v712 int32
	_ = v712
	var v724 int32
	_ = v724
	var v736 int32
	_ = v736
	var v748 int32
	_ = v748
	var v760 int32
	_ = v760
	var v772 int32
	_ = v772
	var v785, v785__h uint64
	_, _ = v785, v785__h
	var v788 int32
	_ = v788
	var v789, v789__h uint64
	_, _ = v789, v789__h
	var v792, v792__h uint64
	_, _ = v792, v792__h
	var v795, v795__h uint64
	_, _ = v795, v795__h
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v841 int32
	_ = v841
	var v853 int32
	_ = v853
	var v865 int32
	_ = v865
	var v877 int32
	_ = v877
	var v889 int32
	_ = v889
	var v901 int32
	_ = v901
	var v914, v914__h uint64
	_, _ = v914, v914__h
	var v917 int32
	_ = v917
	var v918, v918__h uint64
	_, _ = v918, v918__h
	var v921, v921__h uint64
	_, _ = v921, v921__h
	var v924, v924__h uint64
	_, _ = v924, v924__h
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v943, v943__h uint64
	_, _ = v943, v943__h
	var v946 int32
	_ = v946
	var v947, v947__h uint64
	_, _ = v947, v947__h
	var v950 int32
	_ = v950
	var v951, v951__h uint64
	_, _ = v951, v951__h
	var v954, v954__h uint64
	_, _ = v954, v954__h
	var v957, v957__h uint64
	_, _ = v957, v957__h
	var v960, v960__h uint64
	_, _ = v960, v960__h
	var v963, v963__h uint64
	_, _ = v963, v963__h
	var v969, v969__h uint64
	_, _ = v969, v969__h
	var v972 int32
	_ = v972
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v987, v987__h uint64
	_, _ = v987, v987__h
	var v990 int32
	_ = v990
	var v991, v991__h uint64
	_, _ = v991, v991__h
	var v994 int32
	_ = v994
	var v995, v995__h uint64
	_, _ = v995, v995__h
	var v998, v998__h uint64
	_, _ = v998, v998__h
	var v1001, v1001__h uint64
	_, _ = v1001, v1001__h
	var v1004, v1004__h uint64
	_, _ = v1004, v1004__h
	var v1007, v1007__h uint64
	_, _ = v1007, v1007__h
	var v1013, v1013__h uint64
	_, _ = v1013, v1013__h
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1025 int32
	_ = v1025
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
	var v1038 int32
	_ = v1038
	var v1039, v1039__h uint64
	_, _ = v1039, v1039__h
	var v1042, v1042__h uint64
	_, _ = v1042, v1042__h
	var v1045, v1045__h uint64
	_, _ = v1045, v1045__h
	var v1048, v1048__h uint64
	_, _ = v1048, v1048__h
	var v1051, v1051__h uint64
	_, _ = v1051, v1051__h
	var v1057, v1057__h uint64
	_, _ = v1057, v1057__h
	var v1060 int32
	_ = v1060
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1075, v1075__h uint64
	_, _ = v1075, v1075__h
	var v1078 int32
	_ = v1078
	var v1079, v1079__h uint64
	_, _ = v1079, v1079__h
	var v1082 int32
	_ = v1082
	var v1083, v1083__h uint64
	_, _ = v1083, v1083__h
	var v1086 int32
	_ = v1086
	var v1087, v1087__h uint64
	_, _ = v1087, v1087__h
	var v1090, v1090__h uint64
	_, _ = v1090, v1090__h
	var v1093, v1093__h uint64
	_, _ = v1093, v1093__h
	var v1096, v1096__h uint64
	_, _ = v1096, v1096__h
	var v1099, v1099__h uint64
	_, _ = v1099, v1099__h
	var v1105, v1105__h uint64
	_, _ = v1105, v1105__h
	var v1108 int32
	_ = v1108
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1115 int32
	_ = v1115
	v5 = int32(-173)
	if l0 == int32(0) {
		v1115 = v5
	} else {
		if l1 == int32(0) {
			v1115 = v5
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
			if v10 == int32(0) {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
				v15 = l0 + int32(224)
				switch v13 - int32(3) {
				case 0:
					v20 = F_wc_Md5Update(m, l0, v15, int32(64))
					mBase = m.M
					v33 = v20
				case 1:
					v22 = F_wc_ShaUpdate(m, l0, v15, int32(64))
					mBase = m.M
					v33 = v22
				case 2:
					v24 = F_wc_Sha256Update(m, l0, v15, int32(64))
					mBase = m.M
					v33 = v24
				case 3:
					v26 = F_wc_Sha256Update(m, l0, v15, int32(64))
					mBase = m.M
					v33 = v26
				case 4:
					v28 = F_wc_Sha512Update(m, l0, v15, int32(128))
					mBase = m.M
					v33 = v28
				case 5:
					v30 = F_wc_Sha512Update(m, l0, v15, int32(128))
					mBase = m.M
					v31 = v30
					v33 = v31
				default:
					v31 = int32(0)
					v33 = v31
				}
				if v33 != 0 {
					v1115 = v33
				} else {
					v34 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v34)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					switch v38 - int32(3) {
					case 0:
						v42 = l0 + int32(480)
						v47 = int32(-173)
						if l0 == int32(0) {
							v117 = v47
						} else {
							if v42 == int32(0) {
								v117 = v47
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if base.Ui32(int32(63)) < base.Ui32(v53) {
									v117 = int32(-132)
								} else {
									v57 = l0 + int32(12)
									v59 = int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v53)), 0, 1))) = uint8(v59)
									v62 = v53 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62
									if base.Ui32(int32(56)) <= base.Ui32(v53) {
										if v53 == int32(63) {
										} else {
											v69 = v53 ^ int32(63)
											if v69 == int32(0) {
											} else {
												base.MemoryFill(m, v62+v57, int32(0), v69)
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
										F_Transform_1(m, l0, v57)
										mBase = m.M
										v79 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v79
										v82 = v79
									} else {
										v82 = v62
									}
									v86 = int32(56) - v82
									if v86 != 0 {
										base.MemoryFill(m, v82+v57, int32(0), v86)
									} else {
									}
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v91 = int32(3)
									v92 = v90 << (uint(v91) % 32)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v92
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v92
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v100 = v95<<(uint(v91)%32) | int32(base.Ui32(v90)>>(uint(int32(29))%32))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v100
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v100
									F_Transform_1(m, l0, v57)
									mBase = m.M
									v104 = int32(76)
									v106 = int32(0)
									v105, v105__h = base.Simd_p_fx523(m, l0, v104, v42, v106)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v106
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									v112, v112__h = 0xefcdab8967452301, 0x1032547698badcfe
									base.Simd_p_v128_store(m, l0, v104, v112, v112__h)
									v117 = int32(0)
								}
							}
						}
						if v117 != 0 {
							v1115 = v117
						} else {
							v120 = l0 + int32(352)
							v121 = int32(64)
							v127 = m.G0
							v129 = v127 - int32(16)
							m.G0 = v129
							v131 = int32(-173)
							if l0 == int32(0) {
								v239 = v131
							} else {
								if v120 == int32(0) {
									v239 = v131
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if base.Ui32(int32(63)) < base.Ui32(v139) {
										v239 = int32(-132)
									} else {
										v142 = int32(0)
										if v120|v121 == v142 {
											v239 = v142
										} else {
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v147 = v146 + v121
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v147
											if base.Ui32(v147) < base.Ui32(v146) {
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v150 + int32(1)
											} else {
											}
											v155 = l0 + int32(12)
											if v139 == int32(0) {
												v183 = v120
												v184 = v121
											} else {
												v161 = int32(64) - v139
												if base.Ui32(v161) <= base.Ui32(v121) {
													v163 = int32(-1)
												} else {
													v163 = int32(0)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v163
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
												v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
												v171 = v165&v161 | v121&(v167^int32(-1))
												if v171 != 0 {
													base.MemoryCopy(m, v155+v139, v120, v171)
												} else {
												}
												v174 = v171 + v139
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v174
												v176 = v121 - v171
												v177 = v120 + v171
												if v174 != int32(64) {
													v183 = v177
													v184 = v176
												} else {
													F_Transform_1(m, l0, v155)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
													v183 = v177
													v184 = v176
												}
											}
											if base.Ui32(int32(64)) <= base.Ui32(v184) {
												v190 = v183
												v191 = v184
												for {
													v197 = int32(48)
													v201 = int32(32)
													v205 = int32(16)
													v209 = int32(0)
													v198, v198__h, v202, v202__h, v206, v206__h, v210, v210__h = base.Simd_p_fx19(m, v190, v197, v155, v201, v205, v209)
													F_Transform_1(m, l0, v155)
													mBase = m.M
													v214 = int32(-64)
													v215 = v190 - v214
													v217 = v191 + v214
													if base.Ui32(int32(63)) < base.Ui32(v217) {
														v190 = v215
														v191 = v217
														continue
													} else {
														break
													}
													break
												}
												v221 = v215
												v222 = v217
											} else {
												v221 = v183
												v222 = v184
											}
											if v222 == int32(0) {
												v239 = v142
											} else {
												if v222 != 0 {
													base.MemoryCopy(m, v155, v221, v222)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v222
												v239 = v142
											}
										}
									}
								}
							}
							m.G0 = v129 + int32(16)
							if v239 != 0 {
								v1115 = v239
							} else {
								v243 = int32(16)
								v249 = m.G0
								v251 = v249 - v243
								m.G0 = v251
								v253 = int32(-173)
								if l0 == int32(0) {
									v361 = v253
								} else {
									if v42 == int32(0) {
										v361 = v253
									} else {
										v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if base.Ui32(int32(63)) < base.Ui32(v261) {
											v361 = int32(-132)
										} else {
											v264 = int32(0)
											if v42|v243 == v264 {
												v361 = v264
											} else {
												v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v269 = v268 + v243
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v269
												if base.Ui32(v269) < base.Ui32(v268) {
													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v272 + int32(1)
												} else {
												}
												v277 = l0 + int32(12)
												if v261 == int32(0) {
													v305 = v42
													v306 = v243
												} else {
													v283 = int32(64) - v261
													if base.Ui32(v283) <= base.Ui32(v243) {
														v285 = int32(-1)
													} else {
														v285 = int32(0)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 12, 4))) = v285
													v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 12, 4)))
													v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 12, 4)))
													v293 = v287&v283 | v243&(v289^int32(-1))
													if v293 != 0 {
														base.MemoryCopy(m, v277+v261, v42, v293)
													} else {
													}
													v296 = v293 + v261
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v296
													v298 = v243 - v293
													v299 = v42 + v293
													if v296 != int32(64) {
														v305 = v299
														v306 = v298
													} else {
														F_Transform_1(m, l0, v277)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
														v305 = v299
														v306 = v298
													}
												}
												if base.Ui32(int32(64)) <= base.Ui32(v306) {
													v312 = v305
													v313 = v306
													for {
														v319 = int32(48)
														v323 = int32(32)
														v327 = int32(16)
														v331 = int32(0)
														v320, v320__h, v324, v324__h, v328, v328__h, v332, v332__h = base.Simd_p_fx19(m, v312, v319, v277, v323, v327, v331)
														F_Transform_1(m, l0, v277)
														mBase = m.M
														v336 = int32(-64)
														v337 = v312 - v336
														v339 = v313 + v336
														if base.Ui32(int32(63)) < base.Ui32(v339) {
															v312 = v337
															v313 = v339
															continue
														} else {
															break
														}
														break
													}
													v343 = v337
													v344 = v339
												} else {
													v343 = v305
													v344 = v306
												}
												if v344 == int32(0) {
													v361 = v264
												} else {
													if v344 != 0 {
														base.MemoryCopy(m, v277, v343, v344)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
													v361 = v264
												}
											}
										}
									}
								}
								m.G0 = v251 + int32(16)
								if v361 != 0 {
									v1115 = v361
								} else {
									v369 = int32(-173)
									if l0 == int32(0) {
										v439 = v369
									} else {
										if l1 == int32(0) {
											v439 = v369
										} else {
											v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if base.Ui32(int32(63)) < base.Ui32(v375) {
												v439 = int32(-132)
											} else {
												v379 = l0 + int32(12)
												v381 = int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v375)), 0, 1))) = uint8(v381)
												v384 = v375 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v384
												if base.Ui32(int32(56)) <= base.Ui32(v375) {
													if v375 == int32(63) {
													} else {
														v391 = v375 ^ int32(63)
														if v391 == int32(0) {
														} else {
															base.MemoryFill(m, v384+v379, int32(0), v391)
														}
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
													F_Transform_1(m, l0, v379)
													mBase = m.M
													v401 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v401
													v404 = v401
												} else {
													v404 = v384
												}
												v408 = int32(56) - v404
												if v408 != 0 {
													base.MemoryFill(m, v404+v379, int32(0), v408)
												} else {
												}
												v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v413 = int32(3)
												v414 = v412 << (uint(v413) % 32)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v414
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v414
												v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v422 = v417<<(uint(v413)%32) | int32(base.Ui32(v412)>>(uint(int32(29))%32))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v422
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v422
												F_Transform_1(m, l0, v379)
												mBase = m.M
												v426 = int32(76)
												v428 = int32(0)
												v427, v427__h = base.Simd_p_fx523(m, l0, v426, l1, v428)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v428
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
												v434, v434__h = 0xefcdab8967452301, 0x1032547698badcfe
												base.Simd_p_v128_store(m, l0, v426, v434, v434__h)
												v439 = int32(0)
											}
										}
									}
									v1111 = v439
									if v1111 != 0 {
										v1115 = v1111
									} else {
										v1112 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
										v1115 = v1112
									}
								}
							}
						}
					case 1:
						v442 = l0 + int32(480)
						v443 = F_wc_ShaFinal(m, l0, v442)
						mBase = m.M
						if v443 != 0 {
							v1115 = v443
						} else {
							v447 = F_wc_ShaUpdate(m, l0, l0+int32(352), int32(64))
							mBase = m.M
							if v447 != 0 {
								v1115 = v447
							} else {
								v449 = F_wc_ShaUpdate(m, l0, v442, int32(20))
								mBase = m.M
								if v449 != 0 {
									v1115 = v449
								} else {
									v450 = F_wc_ShaFinal(m, l0, l1)
									mBase = m.M
									v1111 = v450
									if v1111 != 0 {
										v1115 = v1111
									} else {
										v1112 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
										v1115 = v1112
									}
								}
							}
						}
					case 2:
						v452 = l0 + int32(480)
						v454 = int32(-173)
						if l0 == int32(0) {
							v562 = v454
						} else {
							if v452 == int32(0) {
								v562 = v454
							} else {
								v459 = F_Sha256Final(m, l0)
								mBase = m.M
								if v459 != 0 {
									v562 = v459
								} else {
									v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v461 = int32(16)
									v464 = int32(-16711936)
									v466 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v460^base.I32_rotr(v460, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v460, v466)
									v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v472^base.I32_rotr(v472, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v472, v466)
									v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v484^base.I32_rotr(v484, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v484, v466)
									v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v496^base.I32_rotr(v496, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v496, v466)
									v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v508^base.I32_rotr(v508, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v508, v466)
									v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v520^base.I32_rotr(v520, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v520, v466)
									v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v542 = int32(base.Ui32((v532^base.I32_rotr(v532, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v532, v466)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v542
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 24, 4))) = v542
									v545 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 16, 8))) = v545
									v547 = int32(0)
									v548, v548__h = base.Simd_p_fx119(m, l0, v547, v452)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v547
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
									v556, v556__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
									base.Simd_p_v128_store(m, l0, v547, v556, v556__h)
									v559, v559__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
									base.Simd_p_v128_store(m, l0, v461, v559, v559__h)
									v562 = v547
								}
							}
						}
						if v562 != 0 {
							v1115 = v562
						} else {
							v566 = F_wc_Sha256Update(m, l0, l0+int32(352), int32(64))
							mBase = m.M
							if v566 != 0 {
								v1115 = v566
							} else {
								v568 = F_wc_Sha256Update(m, l0, v452, int32(28))
								mBase = m.M
								if v568 != 0 {
									v1115 = v568
								} else {
									v570 = int32(-173)
									if l0 == int32(0) {
										v678 = v570
									} else {
										if l1 == int32(0) {
											v678 = v570
										} else {
											v575 = F_Sha256Final(m, l0)
											mBase = m.M
											if v575 != 0 {
												v678 = v575
											} else {
												v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v577 = int32(16)
												v580 = int32(-16711936)
												v582 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v576^base.I32_rotr(v576, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v576, v582)
												v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v588^base.I32_rotr(v588, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v588, v582)
												v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v600^base.I32_rotr(v600, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v600, v582)
												v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v612^base.I32_rotr(v612, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v612, v582)
												v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v624^base.I32_rotr(v624, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v624, v582)
												v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v636^base.I32_rotr(v636, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v636, v582)
												v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												v658 = int32(base.Ui32((v648^base.I32_rotr(v648, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v648, v582)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v658
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v658
												v661 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v661
												v663 = int32(0)
												v664, v664__h = base.Simd_p_fx119(m, l0, v663, l1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v663
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
												v672, v672__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
												base.Simd_p_v128_store(m, l0, v663, v672, v672__h)
												v675, v675__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
												base.Simd_p_v128_store(m, l0, v577, v675, v675__h)
												v678 = v663
											}
										}
									}
									v1111 = v678
									if v1111 != 0 {
										v1115 = v1111
									} else {
										v1112 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
										v1115 = v1112
									}
								}
							}
						}
					case 3:
						v680 = l0 + int32(480)
						v682 = int32(-173)
						if l0 == int32(0) {
							v803 = v682
						} else {
							if v680 == int32(0) {
								v803 = v682
							} else {
								v687 = F_Sha256Final(m, l0)
								mBase = m.M
								if v687 != 0 {
									v803 = v687
								} else {
									v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v689 = int32(16)
									v692 = int32(-16711936)
									v694 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v688^base.I32_rotr(v688, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v688, v694)
									v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v700^base.I32_rotr(v700, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v700, v694)
									v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v712^base.I32_rotr(v712, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v712, v694)
									v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v724^base.I32_rotr(v724, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v724, v694)
									v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v736^base.I32_rotr(v736, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v736, v694)
									v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v748^base.I32_rotr(v748, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v748, v694)
									v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v760^base.I32_rotr(v760, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v760, v694)
									v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v772^base.I32_rotr(v772, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v772, v694)
									v788 = int32(0)
									v792, v792__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
									v795, v795__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
									v785, v785__h, v789, v789__h = base.Simd_p_fx381(m, l0, v689, v680, v788, v792, v792__h, v795, v795__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v788
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
									v803 = v788
								}
							}
						}
						if v803 != 0 {
							v1115 = v803
						} else {
							v807 = F_wc_Sha256Update(m, l0, l0+int32(352), int32(64))
							mBase = m.M
							if v807 != 0 {
								v1115 = v807
							} else {
								v809 = F_wc_Sha256Update(m, l0, v680, int32(32))
								mBase = m.M
								if v809 != 0 {
									v1115 = v809
								} else {
									v811 = int32(-173)
									if l0 == int32(0) {
										v932 = v811
									} else {
										if l1 == int32(0) {
											v932 = v811
										} else {
											v816 = F_Sha256Final(m, l0)
											mBase = m.M
											if v816 != 0 {
												v932 = v816
											} else {
												v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												v818 = int32(16)
												v821 = int32(-16711936)
												v823 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v817^base.I32_rotr(v817, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v817, v823)
												v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v829^base.I32_rotr(v829, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v829, v823)
												v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v841^base.I32_rotr(v841, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v841, v823)
												v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v853^base.I32_rotr(v853, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v853, v823)
												v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v865^base.I32_rotr(v865, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v865, v823)
												v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v877^base.I32_rotr(v877, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v877, v823)
												v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v889^base.I32_rotr(v889, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v889, v823)
												v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v901^base.I32_rotr(v901, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v901, v823)
												v917 = int32(0)
												v921, v921__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
												v924, v924__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
												v914, v914__h, v918, v918__h = base.Simd_p_fx381(m, l0, v818, l1, v917, v921, v921__h, v924, v924__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v917
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
												v932 = v917
											}
										}
									}
									v1111 = v932
									if v1111 != 0 {
										v1115 = v1111
									} else {
										v1112 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
										v1115 = v1112
									}
								}
							}
						}
					case 4:
						v934 = l0 + int32(480)
						v936 = int32(-173)
						if l0 == int32(0) {
							v972 = v936
						} else {
							if v934 == int32(0) {
								v972 = v936
							} else {
								v941 = F_Sha512Final(m, l0)
								mBase = m.M
								if v941 != 0 {
									v972 = v941
								} else {
									v942 = int32(32)
									v946 = int32(16)
									v950 = int32(0)
									v954, v954__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
									v957, v957__h = 0x67332667ffc00b31, 0x8eb44a8768581511
									v960, v960__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
									v963, v963__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
									v943, v943__h, v947, v947__h, v951, v951__h = base.Simd_p_fx524(m, l0, v942, v934, v946, v950, v954, v954__h, v957, v957__h, v960, v960__h, v963, v963__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v950
									v969, v969__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(200), v969, v969__h)
									v972 = v950
								}
							}
						}
						if v972 != 0 {
							v1115 = v972
						} else {
							v976 = F_wc_Sha512Update(m, l0, l0+int32(352), int32(128))
							mBase = m.M
							if v976 != 0 {
								v1115 = v976
							} else {
								v978 = F_wc_Sha512Update(m, l0, v934, int32(48))
								mBase = m.M
								if v978 != 0 {
									v1115 = v978
								} else {
									v980 = int32(-173)
									if l0 == int32(0) {
										v1016 = v980
									} else {
										if l1 == int32(0) {
											v1016 = v980
										} else {
											v985 = F_Sha512Final(m, l0)
											mBase = m.M
											if v985 != 0 {
												v1016 = v985
											} else {
												v986 = int32(32)
												v990 = int32(16)
												v994 = int32(0)
												v998, v998__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
												v1001, v1001__h = 0x67332667ffc00b31, 0x8eb44a8768581511
												v1004, v1004__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
												v1007, v1007__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
												v987, v987__h, v991, v991__h, v995, v995__h = base.Simd_p_fx524(m, l0, v986, l1, v990, v994, v998, v998__h, v1001, v1001__h, v1004, v1004__h, v1007, v1007__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v994
												v1013, v1013__h = 0x0, 0x0
												base.Simd_p_v128_store(m, l0, int32(200), v1013, v1013__h)
												v1016 = v994
											}
										}
									}
									v1111 = v1016
									if v1111 != 0 {
										v1115 = v1111
									} else {
										v1112 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
										v1115 = v1112
									}
								}
							}
						}
					case 5:
						v1018 = l0 + int32(480)
						v1020 = int32(-173)
						if l0 == int32(0) {
							v1060 = v1020
						} else {
							if v1018 == int32(0) {
								v1060 = v1020
							} else {
								v1025 = F_Sha512Final(m, l0)
								mBase = m.M
								if v1025 != 0 {
									v1060 = v1025
								} else {
									v1026 = int32(48)
									v1030 = int32(32)
									v1034 = int32(16)
									v1038 = int32(0)
									v1042, v1042__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
									v1045, v1045__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
									v1048, v1048__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
									v1051, v1051__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
									v1027, v1027__h, v1031, v1031__h, v1035, v1035__h, v1039, v1039__h = base.Simd_p_fx513(m, l0, v1026, v1018, v1030, v1034, v1038, v1042, v1042__h, v1045, v1045__h, v1048, v1048__h, v1051, v1051__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v1038
									v1057, v1057__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(200), v1057, v1057__h)
									v1060 = v1038
								}
							}
						}
						if v1060 != 0 {
							v1115 = v1060
						} else {
							v1064 = F_wc_Sha512Update(m, l0, l0+int32(352), int32(128))
							mBase = m.M
							if v1064 != 0 {
								v1115 = v1064
							} else {
								v1066 = F_wc_Sha512Update(m, l0, v1018, int32(64))
								mBase = m.M
								if v1066 != 0 {
									v1115 = v1066
								} else {
									v1068 = int32(-173)
									if l0 == int32(0) {
										v1108 = v1068
									} else {
										if l1 == int32(0) {
											v1108 = v1068
										} else {
											v1073 = F_Sha512Final(m, l0)
											mBase = m.M
											if v1073 != 0 {
												v1108 = v1073
											} else {
												v1074 = int32(48)
												v1078 = int32(32)
												v1082 = int32(16)
												v1086 = int32(0)
												v1090, v1090__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
												v1093, v1093__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
												v1096, v1096__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
												v1099, v1099__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
												v1075, v1075__h, v1079, v1079__h, v1083, v1083__h, v1087, v1087__h = base.Simd_p_fx513(m, l0, v1074, l1, v1078, v1082, v1086, v1090, v1090__h, v1093, v1093__h, v1096, v1096__h, v1099, v1099__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v1086
												v1105, v1105__h = 0x0, 0x0
												base.Simd_p_v128_store(m, l0, int32(200), v1105, v1105__h)
												v1108 = v1086
											}
										}
									}
									v1111 = v1108
									if v1111 != 0 {
										v1115 = v1111
									} else {
										v1112 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
										v1115 = v1112
									}
								}
							}
						}
					default:
						v1115 = int32(-173)
					}
				}
			} else {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
				switch v38 - int32(3) {
				case 0:
					v42 = l0 + int32(480)
					v47 = int32(-173)
					if l0 == int32(0) {
						v117 = v47
					} else {
						if v42 == int32(0) {
							v117 = v47
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if base.Ui32(int32(63)) < base.Ui32(v53) {
								v117 = int32(-132)
							} else {
								v57 = l0 + int32(12)
								v59 = int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v53)), 0, 1))) = uint8(v59)
								v62 = v53 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62
								if base.Ui32(int32(56)) <= base.Ui32(v53) {
									if v53 == int32(63) {
									} else {
										v69 = v53 ^ int32(63)
										if v69 == int32(0) {
										} else {
											base.MemoryFill(m, v62+v57, int32(0), v69)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
									F_Transform_1(m, l0, v57)
									mBase = m.M
									v79 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v79
									v82 = v79
								} else {
									v82 = v62
								}
								v86 = int32(56) - v82
								if v86 != 0 {
									base.MemoryFill(m, v82+v57, int32(0), v86)
								} else {
								}
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v91 = int32(3)
								v92 = v90 << (uint(v91) % 32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v92
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v92
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v100 = v95<<(uint(v91)%32) | int32(base.Ui32(v90)>>(uint(int32(29))%32))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v100
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v100
								F_Transform_1(m, l0, v57)
								mBase = m.M
								v104 = int32(76)
								v106 = int32(0)
								v105, v105__h = base.Simd_p_fx523(m, l0, v104, v42, v106)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v106
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								v112, v112__h = 0xefcdab8967452301, 0x1032547698badcfe
								base.Simd_p_v128_store(m, l0, v104, v112, v112__h)
								v117 = int32(0)
							}
						}
					}
					if v117 != 0 {
						v1115 = v117
					} else {
						v120 = l0 + int32(352)
						v121 = int32(64)
						v127 = m.G0
						v129 = v127 - int32(16)
						m.G0 = v129
						v131 = int32(-173)
						if l0 == int32(0) {
							v239 = v131
						} else {
							if v120 == int32(0) {
								v239 = v131
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if base.Ui32(int32(63)) < base.Ui32(v139) {
									v239 = int32(-132)
								} else {
									v142 = int32(0)
									if v120|v121 == v142 {
										v239 = v142
									} else {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v147 = v146 + v121
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v147
										if base.Ui32(v147) < base.Ui32(v146) {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v150 + int32(1)
										} else {
										}
										v155 = l0 + int32(12)
										if v139 == int32(0) {
											v183 = v120
											v184 = v121
										} else {
											v161 = int32(64) - v139
											if base.Ui32(v161) <= base.Ui32(v121) {
												v163 = int32(-1)
											} else {
												v163 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v163
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
											v171 = v165&v161 | v121&(v167^int32(-1))
											if v171 != 0 {
												base.MemoryCopy(m, v155+v139, v120, v171)
											} else {
											}
											v174 = v171 + v139
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v174
											v176 = v121 - v171
											v177 = v120 + v171
											if v174 != int32(64) {
												v183 = v177
												v184 = v176
											} else {
												F_Transform_1(m, l0, v155)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
												v183 = v177
												v184 = v176
											}
										}
										if base.Ui32(int32(64)) <= base.Ui32(v184) {
											v190 = v183
											v191 = v184
											for {
												v197 = int32(48)
												v201 = int32(32)
												v205 = int32(16)
												v209 = int32(0)
												v198, v198__h, v202, v202__h, v206, v206__h, v210, v210__h = base.Simd_p_fx19(m, v190, v197, v155, v201, v205, v209)
												F_Transform_1(m, l0, v155)
												mBase = m.M
												v214 = int32(-64)
												v215 = v190 - v214
												v217 = v191 + v214
												if base.Ui32(int32(63)) < base.Ui32(v217) {
													v190 = v215
													v191 = v217
													continue
												} else {
													break
												}
												break
											}
											v221 = v215
											v222 = v217
										} else {
											v221 = v183
											v222 = v184
										}
										if v222 == int32(0) {
											v239 = v142
										} else {
											if v222 != 0 {
												base.MemoryCopy(m, v155, v221, v222)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v222
											v239 = v142
										}
									}
								}
							}
						}
						m.G0 = v129 + int32(16)
						if v239 != 0 {
							v1115 = v239
						} else {
							v243 = int32(16)
							v249 = m.G0
							v251 = v249 - v243
							m.G0 = v251
							v253 = int32(-173)
							if l0 == int32(0) {
								v361 = v253
							} else {
								if v42 == int32(0) {
									v361 = v253
								} else {
									v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if base.Ui32(int32(63)) < base.Ui32(v261) {
										v361 = int32(-132)
									} else {
										v264 = int32(0)
										if v42|v243 == v264 {
											v361 = v264
										} else {
											v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v269 = v268 + v243
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v269
											if base.Ui32(v269) < base.Ui32(v268) {
												v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v272 + int32(1)
											} else {
											}
											v277 = l0 + int32(12)
											if v261 == int32(0) {
												v305 = v42
												v306 = v243
											} else {
												v283 = int32(64) - v261
												if base.Ui32(v283) <= base.Ui32(v243) {
													v285 = int32(-1)
												} else {
													v285 = int32(0)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 12, 4))) = v285
												v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 12, 4)))
												v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 12, 4)))
												v293 = v287&v283 | v243&(v289^int32(-1))
												if v293 != 0 {
													base.MemoryCopy(m, v277+v261, v42, v293)
												} else {
												}
												v296 = v293 + v261
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v296
												v298 = v243 - v293
												v299 = v42 + v293
												if v296 != int32(64) {
													v305 = v299
													v306 = v298
												} else {
													F_Transform_1(m, l0, v277)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
													v305 = v299
													v306 = v298
												}
											}
											if base.Ui32(int32(64)) <= base.Ui32(v306) {
												v312 = v305
												v313 = v306
												for {
													v319 = int32(48)
													v323 = int32(32)
													v327 = int32(16)
													v331 = int32(0)
													v320, v320__h, v324, v324__h, v328, v328__h, v332, v332__h = base.Simd_p_fx19(m, v312, v319, v277, v323, v327, v331)
													F_Transform_1(m, l0, v277)
													mBase = m.M
													v336 = int32(-64)
													v337 = v312 - v336
													v339 = v313 + v336
													if base.Ui32(int32(63)) < base.Ui32(v339) {
														v312 = v337
														v313 = v339
														continue
													} else {
														break
													}
													break
												}
												v343 = v337
												v344 = v339
											} else {
												v343 = v305
												v344 = v306
											}
											if v344 == int32(0) {
												v361 = v264
											} else {
												if v344 != 0 {
													base.MemoryCopy(m, v277, v343, v344)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
												v361 = v264
											}
										}
									}
								}
							}
							m.G0 = v251 + int32(16)
							if v361 != 0 {
								v1115 = v361
							} else {
								v369 = int32(-173)
								if l0 == int32(0) {
									v439 = v369
								} else {
									if l1 == int32(0) {
										v439 = v369
									} else {
										v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if base.Ui32(int32(63)) < base.Ui32(v375) {
											v439 = int32(-132)
										} else {
											v379 = l0 + int32(12)
											v381 = int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v375)), 0, 1))) = uint8(v381)
											v384 = v375 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v384
											if base.Ui32(int32(56)) <= base.Ui32(v375) {
												if v375 == int32(63) {
												} else {
													v391 = v375 ^ int32(63)
													if v391 == int32(0) {
													} else {
														base.MemoryFill(m, v384+v379, int32(0), v391)
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
												F_Transform_1(m, l0, v379)
												mBase = m.M
												v401 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v401
												v404 = v401
											} else {
												v404 = v384
											}
											v408 = int32(56) - v404
											if v408 != 0 {
												base.MemoryFill(m, v404+v379, int32(0), v408)
											} else {
											}
											v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v413 = int32(3)
											v414 = v412 << (uint(v413) % 32)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v414
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v414
											v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v422 = v417<<(uint(v413)%32) | int32(base.Ui32(v412)>>(uint(int32(29))%32))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v422
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v422
											F_Transform_1(m, l0, v379)
											mBase = m.M
											v426 = int32(76)
											v428 = int32(0)
											v427, v427__h = base.Simd_p_fx523(m, l0, v426, l1, v428)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v428
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
											v434, v434__h = 0xefcdab8967452301, 0x1032547698badcfe
											base.Simd_p_v128_store(m, l0, v426, v434, v434__h)
											v439 = int32(0)
										}
									}
								}
								v1111 = v439
								if v1111 != 0 {
									v1115 = v1111
								} else {
									v1112 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
									v1115 = v1112
								}
							}
						}
					}
				case 1:
					v442 = l0 + int32(480)
					v443 = F_wc_ShaFinal(m, l0, v442)
					mBase = m.M
					if v443 != 0 {
						v1115 = v443
					} else {
						v447 = F_wc_ShaUpdate(m, l0, l0+int32(352), int32(64))
						mBase = m.M
						if v447 != 0 {
							v1115 = v447
						} else {
							v449 = F_wc_ShaUpdate(m, l0, v442, int32(20))
							mBase = m.M
							if v449 != 0 {
								v1115 = v449
							} else {
								v450 = F_wc_ShaFinal(m, l0, l1)
								mBase = m.M
								v1111 = v450
								if v1111 != 0 {
									v1115 = v1111
								} else {
									v1112 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
									v1115 = v1112
								}
							}
						}
					}
				case 2:
					v452 = l0 + int32(480)
					v454 = int32(-173)
					if l0 == int32(0) {
						v562 = v454
					} else {
						if v452 == int32(0) {
							v562 = v454
						} else {
							v459 = F_Sha256Final(m, l0)
							mBase = m.M
							if v459 != 0 {
								v562 = v459
							} else {
								v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v461 = int32(16)
								v464 = int32(-16711936)
								v466 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v460^base.I32_rotr(v460, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v460, v466)
								v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v472^base.I32_rotr(v472, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v472, v466)
								v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v484^base.I32_rotr(v484, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v484, v466)
								v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v496^base.I32_rotr(v496, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v496, v466)
								v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v508^base.I32_rotr(v508, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v508, v466)
								v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v520^base.I32_rotr(v520, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v520, v466)
								v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v542 = int32(base.Ui32((v532^base.I32_rotr(v532, v461))&v464)>>(uint(v466)%32)) ^ base.I32_rotr(v532, v466)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v542
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 24, 4))) = v542
								v545 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 16, 8))) = v545
								v547 = int32(0)
								v548, v548__h = base.Simd_p_fx119(m, l0, v547, v452)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v547
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
								v556, v556__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
								base.Simd_p_v128_store(m, l0, v547, v556, v556__h)
								v559, v559__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
								base.Simd_p_v128_store(m, l0, v461, v559, v559__h)
								v562 = v547
							}
						}
					}
					if v562 != 0 {
						v1115 = v562
					} else {
						v566 = F_wc_Sha256Update(m, l0, l0+int32(352), int32(64))
						mBase = m.M
						if v566 != 0 {
							v1115 = v566
						} else {
							v568 = F_wc_Sha256Update(m, l0, v452, int32(28))
							mBase = m.M
							if v568 != 0 {
								v1115 = v568
							} else {
								v570 = int32(-173)
								if l0 == int32(0) {
									v678 = v570
								} else {
									if l1 == int32(0) {
										v678 = v570
									} else {
										v575 = F_Sha256Final(m, l0)
										mBase = m.M
										if v575 != 0 {
											v678 = v575
										} else {
											v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v577 = int32(16)
											v580 = int32(-16711936)
											v582 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v576^base.I32_rotr(v576, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v576, v582)
											v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v588^base.I32_rotr(v588, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v588, v582)
											v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v600^base.I32_rotr(v600, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v600, v582)
											v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v612^base.I32_rotr(v612, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v612, v582)
											v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v624^base.I32_rotr(v624, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v624, v582)
											v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v636^base.I32_rotr(v636, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v636, v582)
											v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v658 = int32(base.Ui32((v648^base.I32_rotr(v648, v577))&v580)>>(uint(v582)%32)) ^ base.I32_rotr(v648, v582)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v658
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v658
											v661 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v661
											v663 = int32(0)
											v664, v664__h = base.Simd_p_fx119(m, l0, v663, l1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v663
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
											v672, v672__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
											base.Simd_p_v128_store(m, l0, v663, v672, v672__h)
											v675, v675__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
											base.Simd_p_v128_store(m, l0, v577, v675, v675__h)
											v678 = v663
										}
									}
								}
								v1111 = v678
								if v1111 != 0 {
									v1115 = v1111
								} else {
									v1112 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
									v1115 = v1112
								}
							}
						}
					}
				case 3:
					v680 = l0 + int32(480)
					v682 = int32(-173)
					if l0 == int32(0) {
						v803 = v682
					} else {
						if v680 == int32(0) {
							v803 = v682
						} else {
							v687 = F_Sha256Final(m, l0)
							mBase = m.M
							if v687 != 0 {
								v803 = v687
							} else {
								v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v689 = int32(16)
								v692 = int32(-16711936)
								v694 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v688^base.I32_rotr(v688, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v688, v694)
								v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v700^base.I32_rotr(v700, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v700, v694)
								v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v712^base.I32_rotr(v712, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v712, v694)
								v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v724^base.I32_rotr(v724, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v724, v694)
								v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v736^base.I32_rotr(v736, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v736, v694)
								v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v748^base.I32_rotr(v748, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v748, v694)
								v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v760^base.I32_rotr(v760, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v760, v694)
								v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v772^base.I32_rotr(v772, v689))&v692)>>(uint(v694)%32)) ^ base.I32_rotr(v772, v694)
								v788 = int32(0)
								v792, v792__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
								v795, v795__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
								v785, v785__h, v789, v789__h = base.Simd_p_fx381(m, l0, v689, v680, v788, v792, v792__h, v795, v795__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v788
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
								v803 = v788
							}
						}
					}
					if v803 != 0 {
						v1115 = v803
					} else {
						v807 = F_wc_Sha256Update(m, l0, l0+int32(352), int32(64))
						mBase = m.M
						if v807 != 0 {
							v1115 = v807
						} else {
							v809 = F_wc_Sha256Update(m, l0, v680, int32(32))
							mBase = m.M
							if v809 != 0 {
								v1115 = v809
							} else {
								v811 = int32(-173)
								if l0 == int32(0) {
									v932 = v811
								} else {
									if l1 == int32(0) {
										v932 = v811
									} else {
										v816 = F_Sha256Final(m, l0)
										mBase = m.M
										if v816 != 0 {
											v932 = v816
										} else {
											v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v818 = int32(16)
											v821 = int32(-16711936)
											v823 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v817^base.I32_rotr(v817, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v817, v823)
											v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v829^base.I32_rotr(v829, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v829, v823)
											v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v841^base.I32_rotr(v841, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v841, v823)
											v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v853^base.I32_rotr(v853, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v853, v823)
											v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v865^base.I32_rotr(v865, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v865, v823)
											v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v877^base.I32_rotr(v877, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v877, v823)
											v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v889^base.I32_rotr(v889, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v889, v823)
											v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v901^base.I32_rotr(v901, v818))&v821)>>(uint(v823)%32)) ^ base.I32_rotr(v901, v823)
											v917 = int32(0)
											v921, v921__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
											v924, v924__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
											v914, v914__h, v918, v918__h = base.Simd_p_fx381(m, l0, v818, l1, v917, v921, v921__h, v924, v924__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v917
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
											v932 = v917
										}
									}
								}
								v1111 = v932
								if v1111 != 0 {
									v1115 = v1111
								} else {
									v1112 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
									v1115 = v1112
								}
							}
						}
					}
				case 4:
					v934 = l0 + int32(480)
					v936 = int32(-173)
					if l0 == int32(0) {
						v972 = v936
					} else {
						if v934 == int32(0) {
							v972 = v936
						} else {
							v941 = F_Sha512Final(m, l0)
							mBase = m.M
							if v941 != 0 {
								v972 = v941
							} else {
								v942 = int32(32)
								v946 = int32(16)
								v950 = int32(0)
								v954, v954__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
								v957, v957__h = 0x67332667ffc00b31, 0x8eb44a8768581511
								v960, v960__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
								v963, v963__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
								v943, v943__h, v947, v947__h, v951, v951__h = base.Simd_p_fx524(m, l0, v942, v934, v946, v950, v954, v954__h, v957, v957__h, v960, v960__h, v963, v963__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v950
								v969, v969__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(200), v969, v969__h)
								v972 = v950
							}
						}
					}
					if v972 != 0 {
						v1115 = v972
					} else {
						v976 = F_wc_Sha512Update(m, l0, l0+int32(352), int32(128))
						mBase = m.M
						if v976 != 0 {
							v1115 = v976
						} else {
							v978 = F_wc_Sha512Update(m, l0, v934, int32(48))
							mBase = m.M
							if v978 != 0 {
								v1115 = v978
							} else {
								v980 = int32(-173)
								if l0 == int32(0) {
									v1016 = v980
								} else {
									if l1 == int32(0) {
										v1016 = v980
									} else {
										v985 = F_Sha512Final(m, l0)
										mBase = m.M
										if v985 != 0 {
											v1016 = v985
										} else {
											v986 = int32(32)
											v990 = int32(16)
											v994 = int32(0)
											v998, v998__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
											v1001, v1001__h = 0x67332667ffc00b31, 0x8eb44a8768581511
											v1004, v1004__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
											v1007, v1007__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
											v987, v987__h, v991, v991__h, v995, v995__h = base.Simd_p_fx524(m, l0, v986, l1, v990, v994, v998, v998__h, v1001, v1001__h, v1004, v1004__h, v1007, v1007__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v994
											v1013, v1013__h = 0x0, 0x0
											base.Simd_p_v128_store(m, l0, int32(200), v1013, v1013__h)
											v1016 = v994
										}
									}
								}
								v1111 = v1016
								if v1111 != 0 {
									v1115 = v1111
								} else {
									v1112 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
									v1115 = v1112
								}
							}
						}
					}
				case 5:
					v1018 = l0 + int32(480)
					v1020 = int32(-173)
					if l0 == int32(0) {
						v1060 = v1020
					} else {
						if v1018 == int32(0) {
							v1060 = v1020
						} else {
							v1025 = F_Sha512Final(m, l0)
							mBase = m.M
							if v1025 != 0 {
								v1060 = v1025
							} else {
								v1026 = int32(48)
								v1030 = int32(32)
								v1034 = int32(16)
								v1038 = int32(0)
								v1042, v1042__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
								v1045, v1045__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
								v1048, v1048__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
								v1051, v1051__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
								v1027, v1027__h, v1031, v1031__h, v1035, v1035__h, v1039, v1039__h = base.Simd_p_fx513(m, l0, v1026, v1018, v1030, v1034, v1038, v1042, v1042__h, v1045, v1045__h, v1048, v1048__h, v1051, v1051__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v1038
								v1057, v1057__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(200), v1057, v1057__h)
								v1060 = v1038
							}
						}
					}
					if v1060 != 0 {
						v1115 = v1060
					} else {
						v1064 = F_wc_Sha512Update(m, l0, l0+int32(352), int32(128))
						mBase = m.M
						if v1064 != 0 {
							v1115 = v1064
						} else {
							v1066 = F_wc_Sha512Update(m, l0, v1018, int32(64))
							mBase = m.M
							if v1066 != 0 {
								v1115 = v1066
							} else {
								v1068 = int32(-173)
								if l0 == int32(0) {
									v1108 = v1068
								} else {
									if l1 == int32(0) {
										v1108 = v1068
									} else {
										v1073 = F_Sha512Final(m, l0)
										mBase = m.M
										if v1073 != 0 {
											v1108 = v1073
										} else {
											v1074 = int32(48)
											v1078 = int32(32)
											v1082 = int32(16)
											v1086 = int32(0)
											v1090, v1090__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
											v1093, v1093__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
											v1096, v1096__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
											v1099, v1099__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
											v1075, v1075__h, v1079, v1079__h, v1083, v1083__h, v1087, v1087__h = base.Simd_p_fx513(m, l0, v1074, l1, v1078, v1082, v1086, v1090, v1090__h, v1093, v1093__h, v1096, v1096__h, v1099, v1099__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v1086
											v1105, v1105__h = 0x0, 0x0
											base.Simd_p_v128_store(m, l0, int32(200), v1105, v1105__h)
											v1108 = v1086
										}
									}
								}
								v1111 = v1108
								if v1111 != 0 {
									v1115 = v1111
								} else {
									v1112 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1112)
									v1115 = v1112
								}
							}
						}
					}
				default:
					v1115 = int32(-173)
				}
			}
		}
	}
	return v1115
}
func F_wc_InitSha224_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15, v15__h uint64
	_, _ = v15, v15__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v8
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
		v12, v12__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, l0, int32(16), v12, v12__h)
		v15, v15__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		base.Simd_p_v128_store(m, l0, v8, v15, v15__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
		return v8
	}
}
func F_wc_InitSha256(m *base.Module, l0 int32) int32 {
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v12, v12__h uint64
	_, _ = v12, v12__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6, v6__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
		v9, v9__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		v10 = int32(0)
		base.Simd_p_v128_store(m, l0, v10, v9, v9__h)
		v12, v12__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(96), v12, v12__h)
		return v10
	}
}
func F_wc_InitSha384(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int32
	_ = v16
	var v22, v22__h uint64
	_, _ = v22, v22__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6, v6__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, l0, int32(48), v6, v6__h)
		v9, v9__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, l0, int32(32), v9, v9__h)
		v12, v12__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, l0, int32(16), v12, v12__h)
		v15, v15__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v16 = int32(0)
		base.Simd_p_v128_store(m, l0, v16, v15, v15__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v16
		v22, v22__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v22, v22__h)
		return v16
	}
}
func F_wc_InitSha512_3(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(0)
		base.MemoryFill(m, l0-int32(-64), v8, int32(160))
		v11, v11__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
		base.Simd_p_v128_store(m, l0, int32(48), v11, v11__h)
		v14, v14__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
		base.Simd_p_v128_store(m, l0, int32(32), v14, v14__h)
		v17, v17__h = 0x2393b86b6f53b151, 0x963877195940eabd
		base.Simd_p_v128_store(m, l0, int32(16), v17, v17__h)
		v20, v20__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
		base.Simd_p_v128_store(m, l0, v8, v20, v20__h)
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v23, v23__h)
		return v8
	}
}
func F_wc_Md5GetHash(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v298 int32
	_ = v298
	var v311 int32
	_ = v311
	var v320 int32
	_ = v320
	var v329 int32
	_ = v329
	var v338 int32
	_ = v338
	var v351 int32
	_ = v351
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v390 int32
	_ = v390
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v452 int32
	_ = v452
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v517 int32
	_ = v517
	var v524 int32
	_ = v524
	var v535 int32
	_ = v535
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v606 int32
	_ = v606
	var v620 int32
	_ = v620
	var v630 int32
	_ = v630
	var v640 int32
	_ = v640
	var v650 int32
	_ = v650
	var v664 int32
	_ = v664
	var v674 int32
	_ = v674
	var v684 int32
	_ = v684
	var v694 int32
	_ = v694
	var v707 int32
	_ = v707
	var v720 int32
	_ = v720
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v863 int32
	_ = v863
	var v872 int32
	_ = v872
	var v881 int32
	_ = v881
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v905 int32
	_ = v905
	var v914 int32
	_ = v914
	var v923 int32
	_ = v923
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v947 int32
	_ = v947
	var v956 int32
	_ = v956
	var v965 int32
	_ = v965
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1014 int32
	_ = v1014
	var v1027 int32
	_ = v1027
	var v1036 int32
	_ = v1036
	var v1045 int32
	_ = v1045
	var v1054 int32
	_ = v1054
	var v1067 int32
	_ = v1067
	var v1076 int32
	_ = v1076
	var v1085 int32
	_ = v1085
	var v1094 int32
	_ = v1094
	var v1106 int32
	_ = v1106
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1125 int32
	_ = v1125
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1159 int32
	_ = v1159
	var v1161 int32
	_ = v1161
	var v1168 int32
	_ = v1168
	var v1179 int32
	_ = v1179
	var v1187 int32
	_ = v1187
	var v1197 int32
	_ = v1197
	var v1204 int32
	_ = v1204
	var v1215 int32
	_ = v1215
	var v1223 int32
	_ = v1223
	var v1233 int32
	_ = v1233
	var v1240 int32
	_ = v1240
	var v1251 int32
	_ = v1251
	var v1261 int32
	_ = v1261
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1290 int32
	_ = v1290
	var v1292 int32
	_ = v1292
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1310 int32
	_ = v1310
	var v1312 int32
	_ = v1312
	var v1322 int32
	_ = v1322
	var v1336 int32
	_ = v1336
	var v1346 int32
	_ = v1346
	var v1356 int32
	_ = v1356
	var v1366 int32
	_ = v1366
	var v1380 int32
	_ = v1380
	var v1390 int32
	_ = v1390
	var v1400 int32
	_ = v1400
	var v1410 int32
	_ = v1410
	var v1423 int32
	_ = v1423
	var v1436 int32
	_ = v1436
	var v1453, v1453__h uint64
	_, _ = v1453, v1453__h
	var v1458 int32
	_ = v1458
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v1458 = v11
	} else {
		if l1 == int32(0) {
			v1458 = v11
		} else {
			base.MemoryCopy(m, v9, l0, int32(96))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			if base.Ui32(int32(63)) < base.Ui32(v19) {
				v1458 = int32(-132)
			} else {
				v23 = v9 + int32(12)
				v25 = int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v19)), 0, 1))) = uint8(v25)
				v28 = v19 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v28
				if base.Ui32(int32(56)) <= base.Ui32(v19) {
					if v19 == int32(63) {
					} else {
						v35 = v19 ^ int32(63)
						if v35 == int32(0) {
						} else {
							base.MemoryFill(m, v28+v23, int32(0), v35)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(64)
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
					v88 = int32(7)
					v90 = base.I32_rotl(v72+v77+(v79&(v80^v81)^v80)-int32(680876936), v88) + v79
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
					v103 = int32(12)
					v105 = base.I32_rotl(v75+v80+(v90&(v79^v81)^v81)-int32(389564586), v103) + v90
					v112 = int32(17)
					v114 = base.I32_rotl(v81+v94+(v105&(v90^v79)^v79)+int32(606105819), v112) + v105
					v121 = int32(22)
					v123 = base.I32_rotl(v79+v92+(v114&(v90^v105)^v90)-int32(1044525330), v121) + v114
					v132 = base.I32_rotl(v69+v90+(v123&(v105^v114)^v105)-int32(176418897), v88) + v123
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
					v147 = base.I32_rotl(v105+v76+(v132&(v123^v114)^v114)+int32(1200080426), v103) + v132
					v156 = base.I32_rotl(v136+v114+(v147&(v123^v132)^v123)-int32(1473231341), v112) + v147
					v165 = base.I32_rotl(v134+v123+(v156&(v147^v132)^v132)-int32(45705983), v121) + v156
					v174 = base.I32_rotl(v70+v132+(v165&(v156^v147)^v147)+int32(1770035416), v88) + v165
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4)))
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
					v189 = base.I32_rotl(v147+v73+(v174&(v156^v165)^v156)-int32(1958414417), v103) + v174
					v198 = base.I32_rotl(v178+v156+(v189&(v165^v174)^v165)-int32(42063), v112) + v189
					v207 = base.I32_rotl(v176+v165+(v198&(v189^v174)^v174)-int32(1990404162), v121) + v198
					v216 = base.I32_rotl(v71+v174+(v207&(v189^v198)^v189)+int32(1804603682), v88) + v207
					v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
					v231 = base.I32_rotl(v189+v74+(v216&(v198^v207)^v198)-int32(40341101), v103) + v216
					v240 = base.I32_rotl(v220+v198+(v231&(v207^v216)^v207)-int32(1502002290), v112) + v231
					v249 = base.I32_rotl(v218+v207+(v240&(v216^v231)^v216)+int32(1236535329), v121) + v240
					v256 = int32(5)
					v258 = base.I32_rotl(v75+v216+((v249^v240)&v231^v240)-int32(165796510), v256) + v249
					v269 = int32(9)
					v271 = base.I32_rotl(v231+v136+((v249^v258)&v240^v249)-int32(1069501632), v269) + v258
					v278 = int32(14)
					v280 = base.I32_rotl(v240+v176+((v271^v258)&v249^v258)+int32(643717713), v278) + v271
					v287 = int32(20)
					v289 = base.I32_rotl(v249+v72+((v280^v271)&v258^v271)-int32(373897302), v287) + v280
					v298 = base.I32_rotl(v76+v258+((v289^v280)&v271^v280)-int32(701558691), v256) + v289
					v311 = base.I32_rotl(v271+v178+((v289^v298)&v280^v289)+int32(38016083), v269) + v298
					v320 = base.I32_rotl(v280+v218+((v311^v298)&v289^v298)-int32(660478335), v278) + v311
					v329 = base.I32_rotl(v289+v69+((v320^v311)&v298^v311)-int32(405537848), v287) + v320
					v338 = base.I32_rotl(v73+v298+((v329^v320)&v311^v320)+int32(568446438), v256) + v329
					v351 = base.I32_rotl(v311+v220+((v329^v338)&v320^v329)-int32(1019803690), v269) + v338
					v360 = base.I32_rotl(v320+v92+((v351^v338)&v329^v338)-int32(187363961), v278) + v351
					v369 = base.I32_rotl(v329+v70+((v360^v351)&v338^v351)+int32(1163531501), v287) + v360
					v378 = base.I32_rotl(v74+v338+((v369^v360)&v351^v360)-int32(1444681467), v256) + v369
					v390 = base.I32_rotl(v351+v94+((v369^v378)&v360^v369)-int32(51403784), v269) + v378
					v399 = base.I32_rotl(v360+v134+((v390^v378)&v369^v378)+int32(1735328473), v278) + v390
					v400 = v399 ^ v390
					v409 = base.I32_rotl(v369+v71+(v400&v378^v390)-int32(1926607734), v287) + v399
					v414 = int32(4)
					v416 = base.I32_rotl(v76+v378+(v400^v409)-int32(378558), v414) + v409
					v425 = int32(11)
					v427 = base.I32_rotl(v390+v70+(v409^v399^v416)-int32(2022574463), v425) + v416
					v433 = int32(16)
					v435 = base.I32_rotl(v399+v176+(v427^(v409^v416))+int32(1839030562), v433) + v427
					v443 = int32(23)
					v445 = base.I32_rotl(v409+v220+(v427^v416^v435)-int32(35309556), v443) + v435
					v452 = base.I32_rotl(v75+v416+(v435^v427^v445)-int32(1530992060), v414) + v445
					v463 = base.I32_rotl(v427+v69+(v445^v435^v452)+int32(1272893353), v425) + v452
					v471 = base.I32_rotl(v435+v134+(v463^(v445^v452))-int32(155497632), v433) + v463
					v481 = base.I32_rotl(v445+v178+(v463^v452^v471)-int32(1094730640), v443) + v471
					v488 = base.I32_rotl(v74+v452+(v471^v463^v481)+int32(681279174), v414) + v481
					v499 = base.I32_rotl(v463+v72+(v481^v471^v488)-int32(358537222), v425) + v488
					v507 = base.I32_rotl(v471+v92+(v499^(v481^v488))-int32(722521979), v433) + v499
					v517 = base.I32_rotl(v481+v136+(v499^v488^v507)+int32(76029189), v443) + v507
					v524 = base.I32_rotl(v73+v488+(v507^v499^v517)-int32(640364487), v414) + v517
					v535 = base.I32_rotl(v499+v71+(v517^v507^v524)-int32(421815835), v425) + v524
					v545 = base.I32_rotl(v507+v218+(v517^v524^v535)+int32(530742520), v433) + v535
					v552 = base.I32_rotl(v517+v94+(v535^v524^v545)-int32(995338651), v443) + v545
					v553 = int32(-1)
					v560 = int32(6)
					v562 = base.I32_rotl(v72+v524+(v552|(v535^v553)^v545)-int32(198630844), v560) + v552
					v574 = int32(10)
					v576 = base.I32_rotl(v535+v134+(v562|(v545^v553)^v552)+int32(1126891415), v574) + v562
					v584 = int32(15)
					v586 = base.I32_rotl(v545+v220+(v576|(v552^v553)^v562)-int32(1416354905), v584) + v576
					v594 = int32(21)
					v596 = base.I32_rotl(v552+v76+(v586|(v562^v553)^v576)-int32(57434055), v594) + v586
					v606 = base.I32_rotl(v71+v562+(v596|(v576^v553)^v586)+int32(1700485571), v560) + v596
					v620 = base.I32_rotl(v576+v92+(v606|(v586^v553)^v596)-int32(1894986606), v574) + v606
					v630 = base.I32_rotl(v586+v178+(v620|(v596^v553)^v606)-int32(1051523), v584) + v620
					v640 = base.I32_rotl(v596+v75+(v630|(v606^v553)^v620)-int32(2054922799), v594) + v630
					v650 = base.I32_rotl(v70+v606+(v640|(v620^v553)^v630)+int32(1873313359), v560) + v640
					v664 = base.I32_rotl(v620+v218+(v650|(v630^v553)^v640)-int32(30611744), v574) + v650
					v674 = base.I32_rotl(v630+v136+(v664|(v640^v553)^v650)-int32(1560198380), v584) + v664
					v684 = base.I32_rotl(v640+v74+(v674|(v650^v553)^v664)+int32(1309151649), v594) + v674
					v694 = base.I32_rotl(v69+v650+(v684|(v664^v553)^v674)-int32(145523070), v560) + v684
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v694 + v77
					v707 = base.I32_rotl(v664+v176+(v694|(v674^v553)^v684)-int32(1120210379), v574) + v694
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v80 + v707
					v720 = base.I32_rotl(v674+v94+(v707|(v684^v553)^v694)+int32(718787259), v584) + v707
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v81 + v720
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v720 + v79 + base.I32_rotl(v684+v73+(v720|(v694^v553)^v707)-int32(343485551), v594)
					v736 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v736
					v739 = v736
				} else {
					v739 = v28
				}
				v743 = int32(56) - v739
				if v743 != 0 {
					base.MemoryFill(m, v739+v23, int32(0), v743)
				} else {
				}
				v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				v748 = int32(3)
				v749 = v747 << (uint(v748) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v749
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v749
				v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v757 = v752<<(uint(v748)%32) | int32(base.Ui32(v747)>>(uint(int32(29))%32))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v757
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v757
				v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
				v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
				v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
				v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
				v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4)))
				v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
				v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
				v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
				v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
				v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
				v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
				v804 = int32(7)
				v806 = base.I32_rotl(v788+v793+(v795&(v796^v797)^v796)-int32(680876936), v804) + v795
				v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
				v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
				v819 = int32(12)
				v821 = base.I32_rotl(v791+v796+(v806&(v795^v797)^v797)-int32(389564586), v819) + v806
				v828 = int32(17)
				v830 = base.I32_rotl(v797+v810+(v821&(v806^v795)^v795)+int32(606105819), v828) + v821
				v837 = int32(22)
				v839 = base.I32_rotl(v795+v808+(v830&(v806^v821)^v806)-int32(1044525330), v837) + v830
				v848 = base.I32_rotl(v785+v806+(v839&(v821^v830)^v821)-int32(176418897), v804) + v839
				v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
				v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
				v863 = base.I32_rotl(v821+v792+(v848&(v839^v830)^v830)+int32(1200080426), v819) + v848
				v872 = base.I32_rotl(v852+v830+(v863&(v839^v848)^v839)-int32(1473231341), v828) + v863
				v881 = base.I32_rotl(v850+v839+(v872&(v863^v848)^v848)-int32(45705983), v837) + v872
				v890 = base.I32_rotl(v786+v848+(v881&(v872^v863)^v863)+int32(1770035416), v804) + v881
				v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4)))
				v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
				v905 = base.I32_rotl(v863+v789+(v890&(v872^v881)^v872)-int32(1958414417), v819) + v890
				v914 = base.I32_rotl(v894+v872+(v905&(v881^v890)^v881)-int32(42063), v828) + v905
				v923 = base.I32_rotl(v892+v881+(v914&(v905^v890)^v890)-int32(1990404162), v837) + v914
				v932 = base.I32_rotl(v787+v890+(v923&(v905^v914)^v905)+int32(1804603682), v804) + v923
				v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
				v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
				v947 = base.I32_rotl(v905+v790+(v932&(v914^v923)^v914)-int32(40341101), v819) + v932
				v956 = base.I32_rotl(v936+v914+(v947&(v923^v932)^v923)-int32(1502002290), v828) + v947
				v965 = base.I32_rotl(v934+v923+(v956&(v932^v947)^v932)+int32(1236535329), v837) + v956
				v972 = int32(5)
				v974 = base.I32_rotl(v791+v932+((v965^v956)&v947^v956)-int32(165796510), v972) + v965
				v985 = int32(9)
				v987 = base.I32_rotl(v947+v852+((v965^v974)&v956^v965)-int32(1069501632), v985) + v974
				v994 = int32(14)
				v996 = base.I32_rotl(v956+v892+((v987^v974)&v965^v974)+int32(643717713), v994) + v987
				v1003 = int32(20)
				v1005 = base.I32_rotl(v965+v788+((v996^v987)&v974^v987)-int32(373897302), v1003) + v996
				v1014 = base.I32_rotl(v792+v974+((v1005^v996)&v987^v996)-int32(701558691), v972) + v1005
				v1027 = base.I32_rotl(v987+v894+((v1005^v1014)&v996^v1005)+int32(38016083), v985) + v1014
				v1036 = base.I32_rotl(v996+v934+((v1027^v1014)&v1005^v1014)-int32(660478335), v994) + v1027
				v1045 = base.I32_rotl(v1005+v785+((v1036^v1027)&v1014^v1027)-int32(405537848), v1003) + v1036
				v1054 = base.I32_rotl(v789+v1014+((v1045^v1036)&v1027^v1036)+int32(568446438), v972) + v1045
				v1067 = base.I32_rotl(v1027+v936+((v1045^v1054)&v1036^v1045)-int32(1019803690), v985) + v1054
				v1076 = base.I32_rotl(v1036+v808+((v1067^v1054)&v1045^v1054)-int32(187363961), v994) + v1067
				v1085 = base.I32_rotl(v1045+v786+((v1076^v1067)&v1054^v1067)+int32(1163531501), v1003) + v1076
				v1094 = base.I32_rotl(v790+v1054+((v1085^v1076)&v1067^v1076)-int32(1444681467), v972) + v1085
				v1106 = base.I32_rotl(v1067+v810+((v1085^v1094)&v1076^v1085)-int32(51403784), v985) + v1094
				v1115 = base.I32_rotl(v1076+v850+((v1106^v1094)&v1085^v1094)+int32(1735328473), v994) + v1106
				v1116 = v1115 ^ v1106
				v1125 = base.I32_rotl(v1085+v787+(v1116&v1094^v1106)-int32(1926607734), v1003) + v1115
				v1130 = int32(4)
				v1132 = base.I32_rotl(v792+v1094+(v1116^v1125)-int32(378558), v1130) + v1125
				v1141 = int32(11)
				v1143 = base.I32_rotl(v1106+v786+(v1125^v1115^v1132)-int32(2022574463), v1141) + v1132
				v1149 = int32(16)
				v1151 = base.I32_rotl(v1115+v892+(v1143^(v1125^v1132))+int32(1839030562), v1149) + v1143
				v1159 = int32(23)
				v1161 = base.I32_rotl(v1125+v936+(v1143^v1132^v1151)-int32(35309556), v1159) + v1151
				v1168 = base.I32_rotl(v791+v1132+(v1151^v1143^v1161)-int32(1530992060), v1130) + v1161
				v1179 = base.I32_rotl(v1143+v785+(v1161^v1151^v1168)+int32(1272893353), v1141) + v1168
				v1187 = base.I32_rotl(v1151+v850+(v1179^(v1161^v1168))-int32(155497632), v1149) + v1179
				v1197 = base.I32_rotl(v1161+v894+(v1179^v1168^v1187)-int32(1094730640), v1159) + v1187
				v1204 = base.I32_rotl(v790+v1168+(v1187^v1179^v1197)+int32(681279174), v1130) + v1197
				v1215 = base.I32_rotl(v1179+v788+(v1197^v1187^v1204)-int32(358537222), v1141) + v1204
				v1223 = base.I32_rotl(v1187+v808+(v1215^(v1197^v1204))-int32(722521979), v1149) + v1215
				v1233 = base.I32_rotl(v1197+v852+(v1215^v1204^v1223)+int32(76029189), v1159) + v1223
				v1240 = base.I32_rotl(v789+v1204+(v1223^v1215^v1233)-int32(640364487), v1130) + v1233
				v1251 = base.I32_rotl(v1215+v787+(v1233^v1223^v1240)-int32(421815835), v1141) + v1240
				v1261 = base.I32_rotl(v1223+v934+(v1233^v1240^v1251)+int32(530742520), v1149) + v1251
				v1268 = base.I32_rotl(v1233+v810+(v1251^v1240^v1261)-int32(995338651), v1159) + v1261
				v1269 = int32(-1)
				v1276 = int32(6)
				v1278 = base.I32_rotl(v788+v1240+(v1268|(v1251^v1269)^v1261)-int32(198630844), v1276) + v1268
				v1290 = int32(10)
				v1292 = base.I32_rotl(v1251+v850+(v1278|(v1261^v1269)^v1268)+int32(1126891415), v1290) + v1278
				v1300 = int32(15)
				v1302 = base.I32_rotl(v1261+v936+(v1292|(v1268^v1269)^v1278)-int32(1416354905), v1300) + v1292
				v1310 = int32(21)
				v1312 = base.I32_rotl(v1268+v792+(v1302|(v1278^v1269)^v1292)-int32(57434055), v1310) + v1302
				v1322 = base.I32_rotl(v787+v1278+(v1312|(v1292^v1269)^v1302)+int32(1700485571), v1276) + v1312
				v1336 = base.I32_rotl(v1292+v808+(v1322|(v1302^v1269)^v1312)-int32(1894986606), v1290) + v1322
				v1346 = base.I32_rotl(v1302+v894+(v1336|(v1312^v1269)^v1322)-int32(1051523), v1300) + v1336
				v1356 = base.I32_rotl(v1312+v791+(v1346|(v1322^v1269)^v1336)-int32(2054922799), v1310) + v1346
				v1366 = base.I32_rotl(v786+v1322+(v1356|(v1336^v1269)^v1346)+int32(1873313359), v1276) + v1356
				v1380 = base.I32_rotl(v1336+v934+(v1366|(v1346^v1269)^v1356)-int32(30611744), v1290) + v1366
				v1390 = base.I32_rotl(v1346+v852+(v1380|(v1356^v1269)^v1366)-int32(1560198380), v1300) + v1380
				v1400 = base.I32_rotl(v1356+v790+(v1390|(v1366^v1269)^v1380)+int32(1309151649), v1310) + v1390
				v1410 = base.I32_rotl(v785+v1366+(v1400|(v1380^v1269)^v1390)-int32(145523070), v1276) + v1400
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v1410 + v793
				v1423 = base.I32_rotl(v1380+v892+(v1410|(v1390^v1269)^v1400)-int32(1120210379), v1290) + v1410
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v796 + v1423
				v1436 = base.I32_rotl(v1390+v810+(v1423|(v1400^v1269)^v1410)+int32(718787259), v1300) + v1423
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v797 + v1436
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v1436 + v795 + base.I32_rotl(v1400+v789+(v1436|(v1410^v1269)^v1423)-int32(343485551), v1310)
				base.Simd_p_fx24(m, v9, l1)
				v1458 = int32(0)
			}
		}
	}
	m.G0 = v9 + int32(96)
	return v1458
}
func F_wc_PBKDF1_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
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
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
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
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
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
	var v199 int32
	_ = v199
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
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
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v360 int32
	_ = v360
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v418 int32
	_ = v418
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v445 int32
	_ = v445
	v17, v17__h = 0x0, 0x0
	v21 = m.G0
	v23 = v21 - int32(320)
	m.G0 = v23
	v25 = int32(-173)
	if l0 == int32(0) {
		v445 = v25
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v23 + int32(320)
	return v445
L2:
	;
	if l1|l3|l5|l7 < int32(0) {
		v445 = v25
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(l9-int32(1)) < base.Ui32(int32(20)) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v42 = v38 - int32(1)
	if base.Ui32(v42) <= base.Ui32(int32(19)) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v38 = l9
	goto L7
L6:
	;
	v38 = int32(0)
	goto L7
L7:
	;
	goto L4
L8:
	;
	if v50 < int32(0) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42<<(uint(int32(2))%32)+int32(15990304))), 0, 4)))
	v50 = v49
	goto L11
L10:
	;
	v50 = int32(-173)
	goto L11
L11:
	;
	goto L8
L12:
	;
	v445 = v50
	goto L1
L13:
	;
	goto L14
L14:
	;
	v53 = int32(-2)
	if v23 == int32(0) {
		v72 = int32(-173)
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v74 != 0 {
		v445 = v74
		goto L1
	} else {
		goto L27
	}
L16:
	;
	v74 = v72
	goto L15
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 228, 4))) = l10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 4))) = v38
	switch v38 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v72 = int32(-232)
		goto L16
	case 2:
		goto L26
	case 3:
		goto L25
	case 4:
		goto L24
	case 5:
		goto L23
	case 6:
		goto L22
	case 7:
		goto L21
	case 15:
		goto L20
	case 16:
		goto L19
	default:
		goto L18
	}
L18:
	;
	v72 = int32(-173)
	goto L16
L19:
	;
	v70 = F_wc_InitSha512_256_ex(m, v23, l10, v53)
	mBase = m.M
	v74 = v70
	goto L15
L20:
	;
	v69 = F_wc_InitSha512_224_ex(m, v23, l10, v53)
	mBase = m.M
	v74 = v69
	goto L15
L21:
	;
	v68 = F_wc_InitSha512_ex(m, v23, l10, v53)
	mBase = m.M
	v74 = v68
	goto L15
L22:
	;
	v67 = F_wc_InitSha384_ex(m, v23, l10, v53)
	mBase = m.M
	v74 = v67
	goto L15
L23:
	;
	v66 = F_wc_InitSha256_ex(m, v23, l10, v53)
	mBase = m.M
	v74 = v66
	goto L15
L24:
	;
	v65 = F_wc_InitSha224_ex(m, v23, l10, v53)
	mBase = m.M
	v74 = v65
	goto L15
L25:
	;
	v64 = F_wc_InitSha_ex(m, v23, l10, v53)
	mBase = m.M
	v74 = v64
	goto L15
L26:
	;
	v63 = F_wc_InitMd5_ex(m, v23, l10, v53)
	mBase = m.M
	v74 = v63
	goto L15
L27:
	;
	v75 = l1 + l3
	if v75 <= int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	if v23 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L29:
	;
	v381 = v360
	v385 = int32(0)
	goto L28
L30:
	;
	v360 = int32(0)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v92 = int32(0)
	v98 = l1
	v99 = l3
	goto L33
L33:
	;
	if v92 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v360 = v348
	goto L29
L35:
	;
	v105 = v23 + int32(240)
	v107 = int32(-173)
	if v23 == int32(0) {
		v126 = v107
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L37
L37:
	;
	v131 = int32(-173)
	if v23 == int32(0) {
		v150 = v131
		goto L56
	} else {
		goto L57
	}
L38:
	;
	if v128 != 0 {
		v381 = v92
		v385 = v128
		goto L28
	} else {
		goto L54
	}
L39:
	;
	v128 = v126
	goto L38
L40:
	;
	if v50 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v111 = v105
	goto L43
L42:
	;
	v111 = int32(1)
	goto L43
L43:
	;
	if v111 == int32(0) {
		v126 = v107
		goto L39
	} else {
		goto L44
	}
L44:
	;
	switch v38 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v126 = int32(-232)
		goto L39
	case 2:
		goto L53
	case 3:
		goto L52
	case 4:
		goto L51
	case 5:
		goto L50
	case 6:
		goto L49
	case 7:
		goto L48
	case 15:
		goto L47
	case 16:
		goto L46
	default:
		goto L45
	}
L45:
	;
	v126 = int32(-173)
	goto L39
L46:
	;
	v124 = F_wc_Sha512Update(m, v23, v105, v50)
	mBase = m.M
	v128 = v124
	goto L38
L47:
	;
	v123 = F_wc_Sha512Update(m, v23, v105, v50)
	mBase = m.M
	v128 = v123
	goto L38
L48:
	;
	v122 = F_wc_Sha512Update(m, v23, v105, v50)
	mBase = m.M
	v128 = v122
	goto L38
L49:
	;
	v121 = F_wc_Sha512Update(m, v23, v105, v50)
	mBase = m.M
	v128 = v121
	goto L38
L50:
	;
	v120 = F_wc_Sha256Update(m, v23, v105, v50)
	mBase = m.M
	v128 = v120
	goto L38
L51:
	;
	v119 = F_wc_Sha256Update(m, v23, v105, v50)
	mBase = m.M
	v128 = v119
	goto L38
L52:
	;
	v118 = F_wc_ShaUpdate(m, v23, v105, v50)
	mBase = m.M
	v128 = v118
	goto L38
L53:
	;
	v117 = F_wc_Md5Update(m, v23, v105, v50)
	mBase = m.M
	v128 = v117
	goto L38
L54:
	;
	goto L37
L55:
	;
	if v152 != 0 {
		v381 = v92
		v385 = v152
		goto L28
	} else {
		goto L71
	}
L56:
	;
	v152 = v150
	goto L55
L57:
	;
	if l5 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v135 = l4
	goto L60
L59:
	;
	v135 = int32(1)
	goto L60
L60:
	;
	if v135 == int32(0) {
		v150 = v131
		goto L56
	} else {
		goto L61
	}
L61:
	;
	switch v38 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v150 = int32(-232)
		goto L56
	case 2:
		goto L70
	case 3:
		goto L69
	case 4:
		goto L68
	case 5:
		goto L67
	case 6:
		goto L66
	case 7:
		goto L65
	case 15:
		goto L64
	case 16:
		goto L63
	default:
		goto L62
	}
L62:
	;
	v150 = int32(-173)
	goto L56
L63:
	;
	v148 = F_wc_Sha512Update(m, v23, l4, l5)
	mBase = m.M
	v152 = v148
	goto L55
L64:
	;
	v147 = F_wc_Sha512Update(m, v23, l4, l5)
	mBase = m.M
	v152 = v147
	goto L55
L65:
	;
	v146 = F_wc_Sha512Update(m, v23, l4, l5)
	mBase = m.M
	v152 = v146
	goto L55
L66:
	;
	v145 = F_wc_Sha512Update(m, v23, l4, l5)
	mBase = m.M
	v152 = v145
	goto L55
L67:
	;
	v144 = F_wc_Sha256Update(m, v23, l4, l5)
	mBase = m.M
	v152 = v144
	goto L55
L68:
	;
	v143 = F_wc_Sha256Update(m, v23, l4, l5)
	mBase = m.M
	v152 = v143
	goto L55
L69:
	;
	v142 = F_wc_ShaUpdate(m, v23, l4, l5)
	mBase = m.M
	v152 = v142
	goto L55
L70:
	;
	v141 = F_wc_Md5Update(m, v23, l4, l5)
	mBase = m.M
	v152 = v141
	goto L55
L71:
	;
	if l6 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v154 = int32(-173)
	if v23 == int32(0) {
		v173 = v154
		goto L76
	} else {
		goto L77
	}
L73:
	;
	goto L74
L74:
	;
	v178 = v23 + int32(240)
	v180 = int32(-173)
	if v23 == int32(0) {
		v197 = v180
		goto L93
	} else {
		goto L94
	}
L75:
	;
	if v175 != 0 {
		v381 = v92
		v385 = v175
		goto L28
	} else {
		goto L91
	}
L76:
	;
	v175 = v173
	goto L75
L77:
	;
	if l7 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v158 = l6
	goto L80
L79:
	;
	v158 = int32(1)
	goto L80
L80:
	;
	if v158 == int32(0) {
		v173 = v154
		goto L76
	} else {
		goto L81
	}
L81:
	;
	switch v38 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v173 = int32(-232)
		goto L76
	case 2:
		goto L90
	case 3:
		goto L89
	case 4:
		goto L88
	case 5:
		goto L87
	case 6:
		goto L86
	case 7:
		goto L85
	case 15:
		goto L84
	case 16:
		goto L83
	default:
		goto L82
	}
L82:
	;
	v173 = int32(-173)
	goto L76
L83:
	;
	v171 = F_wc_Sha512Update(m, v23, l6, l7)
	mBase = m.M
	v175 = v171
	goto L75
L84:
	;
	v170 = F_wc_Sha512Update(m, v23, l6, l7)
	mBase = m.M
	v175 = v170
	goto L75
L85:
	;
	v169 = F_wc_Sha512Update(m, v23, l6, l7)
	mBase = m.M
	v175 = v169
	goto L75
L86:
	;
	v168 = F_wc_Sha512Update(m, v23, l6, l7)
	mBase = m.M
	v175 = v168
	goto L75
L87:
	;
	v167 = F_wc_Sha256Update(m, v23, l6, l7)
	mBase = m.M
	v175 = v167
	goto L75
L88:
	;
	v166 = F_wc_Sha256Update(m, v23, l6, l7)
	mBase = m.M
	v175 = v166
	goto L75
L89:
	;
	v165 = F_wc_ShaUpdate(m, v23, l6, l7)
	mBase = m.M
	v175 = v165
	goto L75
L90:
	;
	v164 = F_wc_Md5Update(m, v23, l6, l7)
	mBase = m.M
	v175 = v164
	goto L75
L91:
	;
	goto L74
L92:
	;
	if v199 != 0 {
		v381 = v92
		v385 = v199
		goto L28
	} else {
		goto L105
	}
L93:
	;
	v199 = v197
	goto L92
L94:
	;
	if v178 == int32(0) {
		v197 = v180
		goto L93
	} else {
		goto L95
	}
L95:
	;
	switch v38 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v197 = int32(-232)
		goto L93
	case 2:
		goto L104
	case 3:
		goto L103
	case 4:
		goto L102
	case 5:
		goto L101
	case 6:
		goto L100
	case 7:
		goto L99
	case 15:
		goto L98
	case 16:
		goto L97
	default:
		goto L96
	}
L96:
	;
	v197 = int32(-173)
	goto L93
L97:
	;
	v195 = F_wc_Sha512_256Final(m, v23, v178)
	mBase = m.M
	v199 = v195
	goto L92
L98:
	;
	v194 = F_wc_Sha512_224Final(m, v23, v178)
	mBase = m.M
	v199 = v194
	goto L92
L99:
	;
	v193 = F_wc_Sha512Final(m, v23, v178)
	mBase = m.M
	v199 = v193
	goto L92
L100:
	;
	v192 = F_wc_Sha384Final(m, v23, v178)
	mBase = m.M
	v199 = v192
	goto L92
L101:
	;
	v191 = F_wc_Sha256Final(m, v23, v178)
	mBase = m.M
	v199 = v191
	goto L92
L102:
	;
	v190 = F_wc_Sha224Final(m, v23, v178)
	mBase = m.M
	v199 = v190
	goto L92
L103:
	;
	v189 = F_wc_ShaFinal(m, v23, v178)
	mBase = m.M
	v199 = v189
	goto L92
L104:
	;
	v188 = F_wc_Md5Final(m, v23, v178)
	mBase = m.M
	v199 = v188
	goto L92
L105:
	;
	if base.B2i32(l8 < int32(2)) == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v212 = l8 - int32(1)
	goto L109
L107:
	;
	goto L108
L108:
	;
	if v98 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L109:
	;
	v223 = v23 + int32(240)
	v225 = int32(-173)
	if v23 == int32(0) {
		v244 = v225
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L108
L111:
	;
	if v246 != 0 {
		v381 = v92
		v385 = v246
		goto L28
	} else {
		goto L127
	}
L112:
	;
	v246 = v244
	goto L111
L113:
	;
	if v50 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v229 = v223
	goto L116
L115:
	;
	v229 = int32(1)
	goto L116
L116:
	;
	if v229 == int32(0) {
		v244 = v225
		goto L112
	} else {
		goto L117
	}
L117:
	;
	switch v38 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v244 = int32(-232)
		goto L112
	case 2:
		goto L126
	case 3:
		goto L125
	case 4:
		goto L124
	case 5:
		goto L123
	case 6:
		goto L122
	case 7:
		goto L121
	case 15:
		goto L120
	case 16:
		goto L119
	default:
		goto L118
	}
L118:
	;
	v244 = int32(-173)
	goto L112
L119:
	;
	v242 = F_wc_Sha512Update(m, v23, v223, v50)
	mBase = m.M
	v246 = v242
	goto L111
L120:
	;
	v241 = F_wc_Sha512Update(m, v23, v223, v50)
	mBase = m.M
	v246 = v241
	goto L111
L121:
	;
	v240 = F_wc_Sha512Update(m, v23, v223, v50)
	mBase = m.M
	v246 = v240
	goto L111
L122:
	;
	v239 = F_wc_Sha512Update(m, v23, v223, v50)
	mBase = m.M
	v246 = v239
	goto L111
L123:
	;
	v238 = F_wc_Sha256Update(m, v23, v223, v50)
	mBase = m.M
	v246 = v238
	goto L111
L124:
	;
	v237 = F_wc_Sha256Update(m, v23, v223, v50)
	mBase = m.M
	v246 = v237
	goto L111
L125:
	;
	v236 = F_wc_ShaUpdate(m, v23, v223, v50)
	mBase = m.M
	v246 = v236
	goto L111
L126:
	;
	v235 = F_wc_Md5Update(m, v23, v223, v50)
	mBase = m.M
	v246 = v235
	goto L111
L127:
	;
	v248 = v23 + int32(240)
	v250 = int32(-173)
	if v23 == int32(0) {
		v267 = v250
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v269 != 0 {
		v381 = v92
		v385 = v269
		goto L28
	} else {
		goto L141
	}
L129:
	;
	v269 = v267
	goto L128
L130:
	;
	if v248 == int32(0) {
		v267 = v250
		goto L129
	} else {
		goto L131
	}
L131:
	;
	switch v38 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v267 = int32(-232)
		goto L129
	case 2:
		goto L140
	case 3:
		goto L139
	case 4:
		goto L138
	case 5:
		goto L137
	case 6:
		goto L136
	case 7:
		goto L135
	case 15:
		goto L134
	case 16:
		goto L133
	default:
		goto L132
	}
L132:
	;
	v267 = int32(-173)
	goto L129
L133:
	;
	v265 = F_wc_Sha512_256Final(m, v23, v248)
	mBase = m.M
	v269 = v265
	goto L128
L134:
	;
	v264 = F_wc_Sha512_224Final(m, v23, v248)
	mBase = m.M
	v269 = v264
	goto L128
L135:
	;
	v263 = F_wc_Sha512Final(m, v23, v248)
	mBase = m.M
	v269 = v263
	goto L128
L136:
	;
	v262 = F_wc_Sha384Final(m, v23, v248)
	mBase = m.M
	v269 = v262
	goto L128
L137:
	;
	v261 = F_wc_Sha256Final(m, v23, v248)
	mBase = m.M
	v269 = v261
	goto L128
L138:
	;
	v260 = F_wc_Sha224Final(m, v23, v248)
	mBase = m.M
	v269 = v260
	goto L128
L139:
	;
	v259 = F_wc_ShaFinal(m, v23, v248)
	mBase = m.M
	v269 = v259
	goto L128
L140:
	;
	v258 = F_wc_Md5Final(m, v23, v248)
	mBase = m.M
	v269 = v258
	goto L128
L141:
	;
	v271 = v212 - int32(1)
	if v271 != 0 {
		v212 = v271
		goto L109
	} else {
		goto L142
	}
L142:
	;
	goto L110
L143:
	;
	if v99 == int32(0) {
		v348 = v315
		v350 = v99
		goto L153
	} else {
		goto L154
	}
L144:
	;
	v315 = v92
	v317 = int32(0)
	v318 = v50
	goto L143
L145:
	;
	goto L146
L146:
	;
	if base.Ui32(v50) <= base.Ui32(v98) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v298 = int32(-1)
	goto L149
L148:
	;
	v298 = int32(0)
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 316, 4))) = v298
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 316, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 316, 4)))
	v306 = v300&v50 | v98&(v302^int32(-1))
	if v306 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	base.MemoryCopy(m, l0+(l1-v98), v23+int32(240), v306)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v315 = v92 + v306
	v317 = v98 - v306
	v318 = v50 - v306
	goto L143
L153:
	;
	if v348 < v75 {
		v92 = v348
		v98 = v317
		v99 = v350
		goto L33
	} else {
		goto L162
	}
L154:
	;
	if v318 == int32(0) {
		v348 = v315
		v350 = v99
		goto L153
	} else {
		goto L155
	}
L155:
	;
	if base.Ui32(v318) <= base.Ui32(v99) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v326 = int32(-1)
	goto L158
L157:
	;
	v326 = int32(0)
	goto L158
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 316, 4))) = v326
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 316, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 316, 4)))
	v334 = v328&v318 | v99&(v330^int32(-1))
	if l2 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v348 = v315 + v334
	v350 = v99 - v334
	goto L153
L160:
	;
	if v334 == int32(0) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	base.MemoryCopy(m, l2+(l3-v99), v23+int32(240)+(v50-v318), v334)
	goto L159
L162:
	;
	goto L34
L163:
	;
	v418 = base.AtomicFence(m)
	v419, v419__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(288), v419, v419__h)
	base.Simd_p_v128_store(m, v23, int32(272), v17, v17__h)
	base.Simd_p_v128_store(m, v23, int32(256), v17, v17__h)
	base.Simd_p_v128_store(m, v23, int32(240), v17, v17__h)
	v428 = base.AtomicFence(m)
	if v385 != 0 {
		v445 = v385
		goto L1
	} else {
		goto L175
	}
L164:
	;
	goto L163
L165:
	;
	switch v38 - int32(1) {
	case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		goto L164
	case 2:
		goto L174
	case 3:
		goto L173
	case 4:
		goto L172
	case 5:
		goto L171
	case 6:
		goto L170
	case 7:
		goto L169
	case 15:
		goto L168
	case 16:
		goto L167
	default:
		goto L166
	}
L166:
	;
	goto L164
L167:
	;
	F_wc_Sha512_224Free(m, v23)
	mBase = m.M
	goto L163
L168:
	;
	F_wc_Sha512_224Free(m, v23)
	mBase = m.M
	goto L163
L169:
	;
	F_wc_Sha512Free(m, v23)
	mBase = m.M
	goto L163
L170:
	;
	F_wc_Sha512Free(m, v23)
	mBase = m.M
	goto L163
L171:
	;
	F_wc_Sha224Free(m, v23)
	mBase = m.M
	goto L163
L172:
	;
	F_wc_Sha224Free(m, v23)
	mBase = m.M
	goto L163
L173:
	;
	goto L163
L174:
	;
	goto L163
L175:
	;
	if v381 != v75 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v432 = int32(-132)
	goto L178
L177:
	;
	v432 = int32(0)
	goto L178
L178:
	;
	v445 = v432
	goto L1
}
func F_wc_Poly1305Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v179 int32
	_ = v179
	var v182 int64
	_ = v182
	var v183 int32
	_ = v183
	var v186 int64
	_ = v186
	var v187 int64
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
	var v194 int64
	_ = v194
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int64
	_ = v232
	var v234 int32
	_ = v234
	var v238 int64
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int64
	_ = v249
	var v254 int32
	_ = v254
	var v258 int64
	_ = v258
	var v264 int32
	_ = v264
	var v268 int64
	_ = v268
	var v306 int64
	_ = v306
	var v307 int64
	_ = v307
	var v309 int64
	_ = v309
	var v311 int64
	_ = v311
	var v316 int64
	_ = v316
	var v321 int64
	_ = v321
	var v326 int64
	_ = v326
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v380 int32
	_ = v380
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v416 int64
	_ = v416
	var v417 int32
	_ = v417
	var v420 int64
	_ = v420
	var v421 int32
	_ = v421
	var v424 int64
	_ = v424
	var v425 int64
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
	var v432 int64
	_ = v432
	var v433 int64
	_ = v433
	var v434 int64
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v470 int64
	_ = v470
	var v472 int32
	_ = v472
	var v476 int64
	_ = v476
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v487 int64
	_ = v487
	var v492 int32
	_ = v492
	var v496 int64
	_ = v496
	var v502 int32
	_ = v502
	var v506 int64
	_ = v506
	var v544 int64
	_ = v544
	var v545 int64
	_ = v545
	var v547 int64
	_ = v547
	var v549 int64
	_ = v549
	var v554 int64
	_ = v554
	var v559 int64
	_ = v559
	var v564 int64
	_ = v564
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v669 int32
	_ = v669
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v697 int32
	_ = v697
	var v707 int32
	_ = v707
	var v718 int32
	_ = v718
	v10 = int32(-173)
	if l0 == int32(0) {
		v718 = v10
	} else {
		if l2 != 0 {
			v14 = l1
		} else {
			v14 = int32(1)
		}
		if v14 == int32(0) {
			v718 = v10
		} else {
			v17 = int32(0)
			if l2 == v17 {
				v718 = v17
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				if v20 != 0 {
					v22 = int32(16) - v20
					if base.Ui32(v22) < base.Ui32(l2) {
						v24 = v22
					} else {
						v24 = l2
					}
					v25 = int32(16)
					if v20 != v25 {
						v29 = v24 & int32(3)
						v30 = int32(0)
						if base.Ui32(int32(4)) <= base.Ui32(v24) {
							v38 = v30
							for {
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v49 = l1 + v38
								v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v38+v44)+int32(60))), 0, 1))) = uint8(v50)
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(1))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v38+v52)+int32(61))), 0, 1))) = uint8(v59)
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(2))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v38+v61)+int32(62))), 0, 1))) = uint8(v68)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(3))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v38+v70)+int32(63))), 0, 1))) = uint8(v77)
								v80 = v38 + int32(4)
								if v24&int32(-4) != v80 {
									v38 = v80
									continue
								} else {
									break
								}
								break
							}
							if v29 == int32(0) {
							} else {
								v87 = v80
								v100 = l0 + v87 + int32(60)
								v101 = l1 + v87
								v102 = v29
								for {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v106)), 0, 1))) = uint8(v108)
									v110 = int32(1)
									v115 = v102 - v110
									if v115 != 0 {
										v100 = v100 + v110
										v101 = v101 + v110
										v102 = v115
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v87 = v30
							v100 = l0 + v87 + int32(60)
							v101 = l1 + v87
							v102 = v29
							for {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v106)), 0, 1))) = uint8(v108)
								v110 = int32(1)
								v115 = v102 - v110
								if v115 != 0 {
									v100 = v100 + v110
									v101 = v101 + v110
									v102 = v115
									continue
								} else {
									break
								}
								break
							}
						}
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						v135 = v125
					} else {
						v135 = v25
					}
					v136 = v135 + v24
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v136
					if base.Ui32(v136) < base.Ui32(int32(16)) {
						v718 = v17
					} else {
						v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
						if v169 != 0 {
							v170 = int32(0)
						} else {
							v170 = int32(16777216)
						}
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v172 = int32(5)
						v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v178 = base.I64_extend_i32_u(v175 * v172)
						v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v182 = base.I64_extend_i32_u(v179 * v172)
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v186 = base.I64_extend_i32_u(v183 * v172)
						v187 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v194 = base.I64_extend_i32_u(v179)
						v195 = base.I64_extend_i32_u(v175)
						v196 = base.I64_extend_i32_u(v171)
						v198 = l0 + int32(60)
						v199 = int32(16)
						v206 = v192
						v210 = v188
						v211 = v189
						v212 = v190
						v213 = v191
						for {
							v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(3))), 0, 4)))
							v229 = int32(67108863)
							v232 = base.I64_extend_i32_u(int32(base.Ui32(v226)>>(uint(int32(2))%32))&v229 + v213)
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
							v238 = base.I64_extend_i32_u(v234&v229 + v206)
							v241 = int32(6)
							v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v241)), 0, 4)))
							v249 = base.I64_extend_i32_u(int32(base.Ui32(v243)>>(uint(int32(4))%32))&v229 + v212)
							v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(9))), 0, 4)))
							v258 = base.I64_extend_i32_u(int32(base.Ui32(v254)>>(uint(v241)%32)) + v211)
							v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(12))), 0, 4)))
							v268 = base.I64_extend_i32_u(v210 + v170 + int32(base.Ui32(v264)>>(uint(int32(8))%32)))
							v306 = v232*v186 + v238*v187 + v249*v182 + v258*v178 + v268*base.I64_extend_i32_u(v171*v172)
							v307 = int64(26)
							v309 = int64(4294967295)
							v311 = v232*v187 + v238*v196 + v249*v186 + v258*v182 + v268*v178 + int64(base.Ui64(v306)>>(uint(v307)%64))&v309
							v316 = v232*v196 + v238*v195 + v249*v187 + v258*v186 + v268*v182 + int64(base.Ui64(v311)>>(uint(v307)%64))&v309
							v321 = v232*v195 + v238*v194 + v249*v196 + v258*v187 + v268*v186 + int64(base.Ui64(v316)>>(uint(v307)%64))&v309
							v326 = v232*v194 + v238*base.I64_extend_i32_u(v183) + v249*v195 + v258*v196 + v268*v187 + int64(base.Ui64(v321)>>(uint(v307)%64))&v309
							v335 = base.I32_wrap_i64(int64(base.Ui64(v326)>>(uint(v307)%64)))*int32(5) + base.I32_wrap_i64(v306)&v229
							v341 = int32(base.Ui32(v335)>>(uint(int32(26))%32)) + base.I32_wrap_i64(v311)&v229
							v344 = base.I32_wrap_i64(v316) & v229
							v347 = base.I32_wrap_i64(v321) & v229
							v350 = base.I32_wrap_i64(v326) & v229
							v352 = v335 & v229
							v353 = int32(16)
							v356 = v199 - v353
							if base.Ui32(int32(15)) < base.Ui32(v356) {
								v198 = v198 + v353
								v199 = v356
								v206 = v352
								v210 = v350
								v211 = v347
								v212 = v344
								v213 = v341
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v350
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v347
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v344
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v341
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v352
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
						v369 = l1 + v24
						v370 = l2 - v24
						if base.Ui32(int32(16)) <= base.Ui32(v370) {
							v380 = v370 & int32(-16)
							v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
							if v407 != 0 {
								v408 = int32(0)
							} else {
								v408 = int32(16777216)
							}
							v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v410 = int32(5)
							v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v416 = base.I64_extend_i32_u(v413 * v410)
							v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v420 = base.I64_extend_i32_u(v417 * v410)
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v424 = base.I64_extend_i32_u(v421 * v410)
							v425 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
							v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v432 = base.I64_extend_i32_u(v417)
							v433 = base.I64_extend_i32_u(v413)
							v434 = base.I64_extend_i32_u(v409)
							v436 = v369
							v437 = v380
							v444 = v430
							v448 = v426
							v449 = v427
							v450 = v428
							v451 = v429
							for {
								v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(3))), 0, 4)))
								v467 = int32(67108863)
								v470 = base.I64_extend_i32_u(int32(base.Ui32(v464)>>(uint(int32(2))%32))&v467 + v451)
								v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
								v476 = base.I64_extend_i32_u(v472&v467 + v444)
								v479 = int32(6)
								v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+v479)), 0, 4)))
								v487 = base.I64_extend_i32_u(int32(base.Ui32(v481)>>(uint(int32(4))%32))&v467 + v450)
								v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(9))), 0, 4)))
								v496 = base.I64_extend_i32_u(int32(base.Ui32(v492)>>(uint(v479)%32)) + v449)
								v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(12))), 0, 4)))
								v506 = base.I64_extend_i32_u(v448 + v408 + int32(base.Ui32(v502)>>(uint(int32(8))%32)))
								v544 = v470*v424 + v476*v425 + v487*v420 + v496*v416 + v506*base.I64_extend_i32_u(v409*v410)
								v545 = int64(26)
								v547 = int64(4294967295)
								v549 = v470*v425 + v476*v434 + v487*v424 + v496*v420 + v506*v416 + int64(base.Ui64(v544)>>(uint(v545)%64))&v547
								v554 = v470*v434 + v476*v433 + v487*v425 + v496*v424 + v506*v420 + int64(base.Ui64(v549)>>(uint(v545)%64))&v547
								v559 = v470*v433 + v476*v432 + v487*v434 + v496*v425 + v506*v424 + int64(base.Ui64(v554)>>(uint(v545)%64))&v547
								v564 = v470*v432 + v476*base.I64_extend_i32_u(v421) + v487*v433 + v496*v434 + v506*v425 + int64(base.Ui64(v559)>>(uint(v545)%64))&v547
								v573 = base.I32_wrap_i64(int64(base.Ui64(v564)>>(uint(v545)%64)))*int32(5) + base.I32_wrap_i64(v544)&v467
								v579 = int32(base.Ui32(v573)>>(uint(int32(26))%32)) + base.I32_wrap_i64(v549)&v467
								v582 = base.I32_wrap_i64(v554) & v467
								v585 = base.I32_wrap_i64(v559) & v467
								v588 = base.I32_wrap_i64(v564) & v467
								v590 = v573 & v467
								v591 = int32(16)
								v594 = v437 - v591
								if base.Ui32(int32(15)) < base.Ui32(v594) {
									v436 = v436 + v591
									v437 = v594
									v444 = v590
									v448 = v588
									v449 = v585
									v450 = v582
									v451 = v579
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v588
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v585
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v582
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v579
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v590
							v605 = v369 + v380
							v606 = v370 & int32(15)
						} else {
							v605 = v369
							v606 = v370
						}
						if v606 == int32(0) {
							v718 = v17
						} else {
							v611 = v606 & int32(3)
							v612 = int32(0)
							if base.Ui32(int32(4)) <= base.Ui32(v606) {
								v620 = v612
								for {
									v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									v631 = v605 + v620
									v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v620+v626)+int32(60))), 0, 1))) = uint8(v632)
									v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(1))), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v620+v634)+int32(61))), 0, 1))) = uint8(v641)
									v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(2))), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v620+v643)+int32(62))), 0, 1))) = uint8(v650)
									v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(3))), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v620+v652)+int32(63))), 0, 1))) = uint8(v659)
									v662 = v620 + int32(4)
									if v606&int32(12) != v662 {
										v620 = v662
										continue
									} else {
										break
									}
									break
								}
								if v611 == int32(0) {
								} else {
									v669 = v662
									v682 = l0 + v669 + int32(60)
									v683 = v605 + v669
									v684 = v611
									for {
										v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
										v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+v688)), 0, 1))) = uint8(v690)
										v692 = int32(1)
										v697 = v684 - v692
										if v697 != 0 {
											v682 = v682 + v692
											v683 = v683 + v692
											v684 = v697
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v669 = v612
								v682 = l0 + v669 + int32(60)
								v683 = v605 + v669
								v684 = v611
								for {
									v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+v688)), 0, 1))) = uint8(v690)
									v692 = int32(1)
									v697 = v684 - v692
									if v697 != 0 {
										v682 = v682 + v692
										v683 = v683 + v692
										v684 = v697
										continue
									} else {
										break
									}
									break
								}
							}
							v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v707 + v606
							v718 = int32(0)
						}
					}
				} else {
					v369 = l1
					v370 = l2
					if base.Ui32(int32(16)) <= base.Ui32(v370) {
						v380 = v370 & int32(-16)
						v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
						if v407 != 0 {
							v408 = int32(0)
						} else {
							v408 = int32(16777216)
						}
						v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v410 = int32(5)
						v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v416 = base.I64_extend_i32_u(v413 * v410)
						v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v420 = base.I64_extend_i32_u(v417 * v410)
						v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v424 = base.I64_extend_i32_u(v421 * v410)
						v425 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
						v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v432 = base.I64_extend_i32_u(v417)
						v433 = base.I64_extend_i32_u(v413)
						v434 = base.I64_extend_i32_u(v409)
						v436 = v369
						v437 = v380
						v444 = v430
						v448 = v426
						v449 = v427
						v450 = v428
						v451 = v429
						for {
							v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(3))), 0, 4)))
							v467 = int32(67108863)
							v470 = base.I64_extend_i32_u(int32(base.Ui32(v464)>>(uint(int32(2))%32))&v467 + v451)
							v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
							v476 = base.I64_extend_i32_u(v472&v467 + v444)
							v479 = int32(6)
							v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+v479)), 0, 4)))
							v487 = base.I64_extend_i32_u(int32(base.Ui32(v481)>>(uint(int32(4))%32))&v467 + v450)
							v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(9))), 0, 4)))
							v496 = base.I64_extend_i32_u(int32(base.Ui32(v492)>>(uint(v479)%32)) + v449)
							v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(12))), 0, 4)))
							v506 = base.I64_extend_i32_u(v448 + v408 + int32(base.Ui32(v502)>>(uint(int32(8))%32)))
							v544 = v470*v424 + v476*v425 + v487*v420 + v496*v416 + v506*base.I64_extend_i32_u(v409*v410)
							v545 = int64(26)
							v547 = int64(4294967295)
							v549 = v470*v425 + v476*v434 + v487*v424 + v496*v420 + v506*v416 + int64(base.Ui64(v544)>>(uint(v545)%64))&v547
							v554 = v470*v434 + v476*v433 + v487*v425 + v496*v424 + v506*v420 + int64(base.Ui64(v549)>>(uint(v545)%64))&v547
							v559 = v470*v433 + v476*v432 + v487*v434 + v496*v425 + v506*v424 + int64(base.Ui64(v554)>>(uint(v545)%64))&v547
							v564 = v470*v432 + v476*base.I64_extend_i32_u(v421) + v487*v433 + v496*v434 + v506*v425 + int64(base.Ui64(v559)>>(uint(v545)%64))&v547
							v573 = base.I32_wrap_i64(int64(base.Ui64(v564)>>(uint(v545)%64)))*int32(5) + base.I32_wrap_i64(v544)&v467
							v579 = int32(base.Ui32(v573)>>(uint(int32(26))%32)) + base.I32_wrap_i64(v549)&v467
							v582 = base.I32_wrap_i64(v554) & v467
							v585 = base.I32_wrap_i64(v559) & v467
							v588 = base.I32_wrap_i64(v564) & v467
							v590 = v573 & v467
							v591 = int32(16)
							v594 = v437 - v591
							if base.Ui32(int32(15)) < base.Ui32(v594) {
								v436 = v436 + v591
								v437 = v594
								v444 = v590
								v448 = v588
								v449 = v585
								v450 = v582
								v451 = v579
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v588
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v585
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v582
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v579
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v590
						v605 = v369 + v380
						v606 = v370 & int32(15)
					} else {
						v605 = v369
						v606 = v370
					}
					if v606 == int32(0) {
						v718 = v17
					} else {
						v611 = v606 & int32(3)
						v612 = int32(0)
						if base.Ui32(int32(4)) <= base.Ui32(v606) {
							v620 = v612
							for {
								v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v631 = v605 + v620
								v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v620+v626)+int32(60))), 0, 1))) = uint8(v632)
								v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(1))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v620+v634)+int32(61))), 0, 1))) = uint8(v641)
								v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(2))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v620+v643)+int32(62))), 0, 1))) = uint8(v650)
								v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(3))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v620+v652)+int32(63))), 0, 1))) = uint8(v659)
								v662 = v620 + int32(4)
								if v606&int32(12) != v662 {
									v620 = v662
									continue
								} else {
									break
								}
								break
							}
							if v611 == int32(0) {
							} else {
								v669 = v662
								v682 = l0 + v669 + int32(60)
								v683 = v605 + v669
								v684 = v611
								for {
									v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+v688)), 0, 1))) = uint8(v690)
									v692 = int32(1)
									v697 = v684 - v692
									if v697 != 0 {
										v682 = v682 + v692
										v683 = v683 + v692
										v684 = v697
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v669 = v612
							v682 = l0 + v669 + int32(60)
							v683 = v605 + v669
							v684 = v611
							for {
								v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+v688)), 0, 1))) = uint8(v690)
								v692 = int32(1)
								v697 = v684 - v692
								if v697 != 0 {
									v682 = v682 + v692
									v683 = v683 + v692
									v684 = v697
									continue
								} else {
									break
								}
								break
							}
						}
						v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v707 + v606
						v718 = int32(0)
					}
				}
			}
		}
	}
	return v718
}
func F_wc_Poly1305_Pad(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	if l0 == int32(0) {
		v27 = int32(-173)
	} else {
		v11 = int32(0)
		if l1 == v11 {
			v27 = v11
		} else {
			v14 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 7, 8))) = v14
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v14
			v18 = int32(0)
			v22 = (v18 - l1) & int32(15)
			if v22 == v18 {
				v27 = v18
			} else {
				v25 = F_wc_Poly1305Update(m, l0, v6, v22)
				mBase = m.M
				v27 = v25
			}
		}
	}
	m.G0 = v6 + int32(16)
	return v27
}
func F_wc_RsaKeyToPublicDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(208)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v4
	v12 = int32(-173)
	if l0 == v4 {
		v46 = v12
		v47 = v4
	} else {
		if l1 != 0 {
			if l2 < int32(6) {
				v46 = v12
				v47 = int32(0)
			} else {
				v20 = v8 + int32(16)
				base.MemoryFill(m, v20, int32(0), int32(180))
				v24 = int32(8)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v24)
				v26 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 113, 1))) = uint8(v26)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 4))) = int32(15940108)
				v30 = int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = v30
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 1))) = uint8(v24)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 164, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 184, 4))) = l0 + int32(2060)
				v44 = F_SizeASN_Items(m, int32(15940656), v20, v30, v8+int32(12))
				mBase = m.M
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v46 = v44
				v47 = v45
			}
		} else {
			v20 = v8 + int32(16)
			base.MemoryFill(m, v20, int32(0), int32(180))
			v24 = int32(8)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v24)
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 113, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 4))) = int32(15940108)
			v30 = int32(9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = v30
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 164, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 184, 4))) = l0 + int32(2060)
			v44 = F_SizeASN_Items(m, int32(15940656), v20, v30, v8+int32(12))
			mBase = m.M
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v46 = v44
			v47 = v45
		}
	}
	if base.Ui32(l2) < base.Ui32(v47) {
		v51 = int32(-132)
	} else {
		v51 = int32(0)
	}
	if v46 != 0 {
		v52 = v46
	} else {
		v52 = v51
	}
	if l1 != 0 {
		v53 = v52
	} else {
		v53 = v46
	}
	if l1 == int32(0) {
	} else {
		if v53 != 0 {
		} else {
			v60 = F_SetASN_Items(m, int32(15940656), v8+int32(16), int32(9), l1)
			mBase = m.M
		}
	}
	m.G0 = v8 + int32(208)
	if v53 != 0 {
		v64 = v53
	} else {
		v64 = v47
	}
	return v64
}
func F_wc_RsaPublicKeyDecodeRaw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int64
	_ = v150
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int64
	_ = v183
	var v184 int64
	_ = v184
	var v186 int64
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v364 int64
	_ = v364
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int64
	_ = v397
	var v398 int64
	_ = v398
	var v400 int64
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int64
	_ = v407
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v483 int32
	_ = v483
	var v491 int32
	_ = v491
	v7 = int32(-173)
	if l0 == int32(0) {
		v491 = v7
		return v491
	} else {
		if l2 == int32(0) {
			v491 = v7
			return v491
		} else {
			if l4 == int32(0) {
				v491 = v7
				return v491
			} else {
				v14 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16488, 4))) = v14
				if l4 == v14 {
					v28 = int32(-98)
				} else {
					v19 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v19)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v19
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))) = uint8(v19)
					v25 = int32(513)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))) = uint16(v25)
					v28 = v19
				}
				if v28 != 0 {
					return int32(-110)
				} else {
					v31 = int32(-142)
					v38 = m.G0
					v40 = v38 - int32(16)
					v41 = int32(-98)
					if l4 == int32(0) {
						v224 = v41
					} else {
						if l1 != 0 {
							v45 = l0
						} else {
							v45 = int32(1)
						}
						if v45 == int32(0) {
							v224 = v41
						} else {
							v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
							if base.Ui32(v48<<(uint(int32(2))%32)) < base.Ui32(l1) {
								v224 = v41
							} else {
								v53 = l1 + int32(3)
								v55 = int32(base.Ui32(v53) >> (uint(int32(2)) % 32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v55)
								v58 = l1 - int32(1)
								if base.Ui32(int32(4)) <= base.Ui32(l1) {
									v66 = v53
									v70 = l4 + int32(8)
									for {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v66-int32(7))), 0, 4)))
										v81 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(base.Ui32((v75^base.I32_rotr(v75, int32(16)))&int32(-16711936))>>(uint(v81)%32)) ^ base.I32_rotr(v75, v81)
										v87 = int32(4)
										v90 = v66 - v87
										if base.Ui32(int32(6)) < base.Ui32(v90) {
											v66 = v90
											v70 = v70 + v87
											continue
										} else {
											break
										}
										break
									}
									v100 = v90 - int32(4)
								} else {
									v100 = v58
								}
								v104 = int32(0)
								if v104 <= v100 {
									v108 = l4 + int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v55<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
									switch v100 - int32(1) {
									case 0:
										v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v108-int32(2))), 0, 1))) = uint8(v126)
									case 1:
										v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v108-int32(3))), 0, 1))) = uint8(v121)
										v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v108-int32(2))), 0, 1))) = uint8(v126)
									default:
									}
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v58)), 0, 1))) = uint8(v129)
									v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
									v133 = v131
								} else {
									v133 = v55
								}
								v134 = int32(65535)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))) = uint16(v134)
								v137 = v133 & v134
								if v137 == int32(0) {
									v217 = v104
								} else {
									if v133&int32(1) != 0 {
										v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
										v146 = v137 - int32(1)
										v150 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(8)+v146<<(uint(int32(2))%32))), 0, 4))))
										v156 = v142 & base.I32_wrap_i64(int64(base.Ui64(v150-int64(1))>>(uint(int64(32))%64)))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))) = uint16(v156)
										v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
										v160 = v146
										v161 = v158 + v133
									} else {
										v160 = v137
										v161 = v133
									}
									if v133&int32(65535) == int32(1) {
										v217 = v161
									} else {
										v166 = int32(2)
										v174 = l4 + v160<<(uint(v166)%32)
										v176 = v160 + v166
										v178 = v161
										for {
											v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
											v183 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(4))), 0, 4))))
											v184 = int64(1)
											v186 = int64(32)
											v189 = v180 & base.I32_wrap_i64(int64(base.Ui64(v183-v184)>>(uint(v186)%64)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))) = uint16(v189)
											v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
											v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
											v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))))
											v199 = v192 & base.I32_wrap_i64(int64(base.Ui64(v193-v184)>>(uint(v186)%64)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))) = uint16(v199)
											v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
											v205 = v203 + (v191 + v178)
											v206 = int32(2)
											v207 = v176 - v206
											if v206 < v207 {
												v174 = v174 - int32(8)
												v176 = v207
												v178 = v205
												continue
											} else {
												break
											}
											break
										}
										v217 = v205
									}
								}
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v217)
								v224 = int32(0)
							}
						}
					}
					if v224 != 0 {
						v468 = l4
						v469 = v31
						if v468 != 0 {
							v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 2))))
							if v471 == int32(0) {
							} else {
								v475 = v471 << (uint(int32(2)) % 32)
								if v475 == int32(0) {
								} else {
									base.MemoryFill(m, v468+int32(8), int32(0), v475)
								}
							}
							v483 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 2))) = uint16(v483)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4))) = v483
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 1))) = uint8(v483)
						} else {
						}
						v491 = v469
						return v491
					} else {
						v231 = l4 + int32(2060)
						if v231 == int32(0) {
							v244 = int32(-98)
						} else {
							v235 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))) = uint16(v235)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4))) = v235
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 1))) = uint8(v235)
							v241 = int32(513)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 2, 2))) = uint16(v241)
							v244 = v235
						}
						if v244 != 0 {
							v468 = l4
							v469 = int32(-110)
							if v468 != 0 {
								v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 2))))
								if v471 == int32(0) {
								} else {
									v475 = v471 << (uint(int32(2)) % 32)
									if v475 == int32(0) {
									} else {
										base.MemoryFill(m, v468+int32(8), int32(0), v475)
									}
								}
								v483 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 2))) = uint16(v483)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4))) = v483
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 1))) = uint8(v483)
							} else {
							}
							v491 = v469
							return v491
						} else {
							v252 = m.G0
							v254 = v252 - int32(16)
							v255 = int32(-98)
							if v231 == int32(0) {
								v438 = v255
							} else {
								if l3 != 0 {
									v259 = l2
								} else {
									v259 = int32(1)
								}
								if v259 == int32(0) {
									v438 = v255
								} else {
									v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 2, 2))))
									if base.Ui32(v262<<(uint(int32(2))%32)) < base.Ui32(l3) {
										v438 = v255
									} else {
										v267 = l3 + int32(3)
										v269 = int32(base.Ui32(v267) >> (uint(int32(2)) % 32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))) = uint16(v269)
										v272 = l3 - int32(1)
										if base.Ui32(int32(4)) <= base.Ui32(l3) {
											v280 = v267
											v284 = l4 + int32(2068)
											for {
												v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v280-int32(7))), 0, 4)))
												v295 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4))) = int32(base.Ui32((v289^base.I32_rotr(v289, int32(16)))&int32(-16711936))>>(uint(v295)%32)) ^ base.I32_rotr(v289, v295)
												v301 = int32(4)
												v304 = v280 - v301
												if base.Ui32(int32(6)) < base.Ui32(v304) {
													v280 = v304
													v284 = v284 + v301
													continue
												} else {
													break
												}
												break
											}
											v314 = v304 - int32(4)
										} else {
											v314 = v272
										}
										v318 = int32(0)
										if v318 <= v314 {
											v322 = l4 + int32(2068)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v269<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
											switch v314 - int32(1) {
											case 0:
												v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v322-int32(2))), 0, 1))) = uint8(v340)
											case 1:
												v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v322-int32(3))), 0, 1))) = uint8(v335)
												v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v322-int32(2))), 0, 1))) = uint8(v340)
											default:
											}
											v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v272)), 0, 1))) = uint8(v343)
											v345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))))
											v347 = v345
										} else {
											v347 = v269
										}
										v348 = int32(65535)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))) = uint16(v348)
										v351 = v347 & v348
										if v351 == int32(0) {
											v431 = v318
										} else {
											if v347&int32(1) != 0 {
												v356 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))))
												v360 = v351 - int32(1)
												v364 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(2068)+v360<<(uint(int32(2))%32))), 0, 4))))
												v370 = v356 & base.I32_wrap_i64(int64(base.Ui64(v364-int64(1))>>(uint(int64(32))%64)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))) = uint16(v370)
												v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))))
												v374 = v360
												v375 = v372 + v347
											} else {
												v374 = v351
												v375 = v347
											}
											if v347&int32(65535) == int32(1) {
												v431 = v375
											} else {
												v380 = int32(2)
												v388 = v231 + v374<<(uint(v380)%32)
												v390 = v374 + v380
												v392 = v375
												for {
													v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))))
													v397 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+int32(4))), 0, 4))))
													v398 = int64(1)
													v400 = int64(32)
													v403 = v394 & base.I32_wrap_i64(int64(base.Ui64(v397-v398)>>(uint(v400)%64)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))) = uint16(v403)
													v405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))))
													v406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))))
													v407 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))))
													v413 = v406 & base.I32_wrap_i64(int64(base.Ui64(v407-v398)>>(uint(v400)%64)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))) = uint16(v413)
													v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 14, 2))))
													v419 = v417 + (v405 + v392)
													v420 = int32(2)
													v421 = v390 - v420
													if v420 < v421 {
														v388 = v388 - int32(8)
														v390 = v421
														v392 = v419
														continue
													} else {
														break
													}
													break
												}
												v431 = v419
											}
										}
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))) = uint16(v431)
										v438 = int32(0)
									}
								}
							}
							if v438 == int32(0) {
								return int32(0)
							} else {
								if l4 != 0 {
									v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
									if v449 == int32(0) {
									} else {
										v453 = v449 << (uint(int32(2)) % 32)
										if v453 == int32(0) {
										} else {
											base.MemoryFill(m, l4+int32(8), int32(0), v453)
										}
									}
									v461 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v461)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v461
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))) = uint8(v461)
								} else {
								}
								v468 = v231
								v469 = v31
								if v468 != 0 {
									v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 2))))
									if v471 == int32(0) {
									} else {
										v475 = v471 << (uint(int32(2)) % 32)
										if v475 == int32(0) {
										} else {
											base.MemoryFill(m, v468+int32(8), int32(0), v475)
										}
									}
									v483 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 2))) = uint16(v483)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4))) = v483
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 1))) = uint8(v483)
								} else {
								}
								v491 = v469
								return v491
							}
						}
					}
				}
			}
		}
	}
}
func F_wc_Sha384GetHash(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(224)
	m.G0 = v7
	v9 = int32(-173)
	if l0 == int32(0) {
		v33 = v9
	} else {
		if l1 == int32(0) {
			v33 = v9
		} else {
			v14 = base.AtomicFence(m)
			base.MemoryCopy(m, v7, l0, int32(224))
			v17 = F_Sha512Final(m, v7)
			if v17 == int32(0) {
				v20 = int32(32)
				v24 = int32(16)
				v28 = int32(0)
				base.Simd_p_fx38(m, v7, l1)
			} else {
			}
			v32 = base.AtomicFence(m)
			v33 = v17
		}
	}
	m.G0 = v7 + int32(224)
	return v33
}
func F_wc_SignCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(0)
	v16, v16__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(8), v16, v16__h)
	if l0 < int32(0) {
		v54 = l0
		m.G0 = v12 + int32(32)
		return v54
	} else {
		v22 = F_wolfSSL_Malloc(m, int32(1024))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v22
			if v22 == int32(0) {
				v54 = int32(-125)
				m.G0 = v12 + int32(32)
				return v54
			} else {
				v33 = F_MakeSignature(m, v12+int32(4), l2, l0, v22, l4, l5, int32(0), l6, l1)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					if v33 < int32(0) {
						v44 = v33
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						v46 = v45
						v47 = v44
					} else {
						if l3 < l0+v33+int32(12) {
							v44 = int32(-132)
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							v46 = v45
							v47 = v44
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							v43 = F_AddSignature(m, l2, l0, v42, v33, l1)
							mBase = m.M
							v46 = v42
							v47 = v43
						}
					}
					if v46 == int32(0) {
						v54 = v47
						m.G0 = v12 + int32(32)
						return v54
					} else {
						F_wolfSSL_Free(m, v46)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v54 = v47
							m.G0 = v12 + int32(32)
							return v54
						}
					}
				}
			}
		}
	}
}
func F_wc_Tls13_HKDF_Extract(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	switch l5 - int32(6) {
	case 0:
		v14 = int32(32)
		if l4 != 0 {
			v17 = l4
		} else {
			if v14 != 0 {
				base.MemoryFill(m, l3, int32(0), v14)
			} else {
			}
			v17 = v14
		}
		v22 = m.G0
		v24 = v22 - int32(624)
		m.G0 = v24
		v28 = l5 - int32(3)
		if base.Ui32(v28) <= base.Ui32(int32(5)) {
			if l1 == int32(0) {
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(15988472))), 0, 1))))
				if v35 != 0 {
					base.MemoryFill(m, v24+int32(560), int32(0), v35)
				} else {
				}
				v42 = v24 + int32(560)
				v43 = v35
			} else {
				v42 = l1
				v43 = l2
			}
			base.MemoryFill(m, v24, int32(0), int32(552))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 544, 4))) = int32(0)
			v49 = F_wc_HmacSetKey_ex(m, v24, l5, v42, v43, int32(1))
			mBase = m.M
			if v49 != 0 {
				v52 = v49
			} else {
				v50 = F_wc_HmacUpdate(m, v24, l3, v17)
				mBase = m.M
				if v50 != 0 {
					v52 = v50
				} else {
					v51 = F_wc_HmacFinal(m, v24, l0)
					mBase = m.M
					v52 = v51
				}
			}
			F_wc_HmacFree(m, v24)
			mBase = m.M
			v56 = v52
		} else {
			v56 = int32(-173)
		}
		m.G0 = v24 + int32(624)
		v61 = v56
	case 1:
		v14 = int32(48)
		if l4 != 0 {
			v17 = l4
		} else {
			if v14 != 0 {
				base.MemoryFill(m, l3, int32(0), v14)
			} else {
			}
			v17 = v14
		}
		v22 = m.G0
		v24 = v22 - int32(624)
		m.G0 = v24
		v28 = l5 - int32(3)
		if base.Ui32(v28) <= base.Ui32(int32(5)) {
			if l1 == int32(0) {
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(15988472))), 0, 1))))
				if v35 != 0 {
					base.MemoryFill(m, v24+int32(560), int32(0), v35)
				} else {
				}
				v42 = v24 + int32(560)
				v43 = v35
			} else {
				v42 = l1
				v43 = l2
			}
			base.MemoryFill(m, v24, int32(0), int32(552))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 544, 4))) = int32(0)
			v49 = F_wc_HmacSetKey_ex(m, v24, l5, v42, v43, int32(1))
			mBase = m.M
			if v49 != 0 {
				v52 = v49
			} else {
				v50 = F_wc_HmacUpdate(m, v24, l3, v17)
				mBase = m.M
				if v50 != 0 {
					v52 = v50
				} else {
					v51 = F_wc_HmacFinal(m, v24, l0)
					mBase = m.M
					v52 = v51
				}
			}
			F_wc_HmacFree(m, v24)
			mBase = m.M
			v56 = v52
		} else {
			v56 = int32(-173)
		}
		m.G0 = v24 + int32(624)
		v61 = v56
	default:
		v61 = int32(-173)
	}
	return v61
}
func F_wc_UnLockMutex(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = F___pthread_mutex_unlock(m, l0)
	if v4 != 0 {
		v5 = int32(-106)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wc_ed25519ph_sign_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v9 int32
	_ = v9
	v9 = F_wc_ed25519_sign_msg_ex(m, l0, l1, l2, l3, l4, int32(1), l5, l6)
	return v9
}
func F_wc_hash2mgf(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v3 = int32(4)
	v4 = l0 - v3
	if base.Ui32(v4) <= base.Ui32(v3) {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(15989280))), 0, 1))))
		v10 = v9
	} else {
		v10 = int32(0)
	}
	return v10
}

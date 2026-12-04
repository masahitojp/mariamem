package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_AesCbcDecryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	v9 = m.G0
	v11 = v9 - int32(336)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v78 = v13
	} else {
		if l1 == int32(0) {
			v78 = v13
		} else {
			if l3 == int32(0) {
				v78 = v13
			} else {
				if l5 == int32(0) {
					v78 = v13
				} else {
					v22 = int32(0)
					if v11 == v22 {
						v32 = int32(-173)
					} else {
						v27 = int32(0)
						base.MemoryFill(m, v11, v27, int32(332))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 332, 4))) = v22
						v32 = v27
					}
					if v32 != 0 {
						v78 = v32
					} else {
						v35 = int32(-173)
						if v11 == int32(0) {
							v41 = v35
						} else {
							if base.Ui32(int32(240)) < base.Ui32(l4) {
								v41 = v35
							} else {
								v40 = F_wc_AesSetKeyLocal(m, v11, l3, l4, l5, int32(1))
								mBase = m.M
								v41 = v40
							}
						}
						if v41 == int32(0) {
							v44 = F_wc_AesCbcDecrypt(m, v11, l0, l1, l2)
							mBase = m.M
							v45 = v44
						} else {
							v45 = v41
						}
						if v11 != 0 {
							v48 = base.AtomicFence(m)
							v50 = v11 & int32(3)
							if v50 == int32(0) {
								base.MemoryFill(m, v11, int32(0), int32(336))
							} else {
								v57 = int32(4) - v50
								if v57 != 0 {
									base.MemoryFill(m, v11, int32(0), v57)
								} else {
								}
								v60 = v11 + v57
								v61 = int32(0)
								base.MemoryFill(m, v60, v61, int32(332))
								if v50 == v61 {
								} else {
									if v50 == int32(0) {
									} else {
										base.MemoryFill(m, v60+int32(332), int32(0), v50)
									}
								}
							}
							v74 = base.AtomicFence(m)
						} else {
						}
						v78 = v45
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(336)
	return v78
}
func F_wc_AesFree(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	if l0 != 0 {
		v4 = base.AtomicFence(m)
		v6 = l0 & int32(3)
		if v6 == int32(0) {
			base.MemoryFill(m, l0, int32(0), int32(336))
		} else {
			v13 = int32(4) - v6
			if v13 != 0 {
				base.MemoryFill(m, l0, int32(0), v13)
			} else {
			}
			v16 = l0 + v13
			v17 = int32(0)
			base.MemoryFill(m, v16, v17, int32(332))
			if v6 == v17 {
			} else {
				if v6 == int32(0) {
				} else {
					base.MemoryFill(m, v16+int32(332), int32(0), v6)
				}
			}
		}
		v30 = base.AtomicFence(m)
	} else {
	}
	return
}
func F_wc_AesGcmEncrypt_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v86 int32
	_ = v86
	v13 = int32(-173)
	if l0 == int32(0) {
		v86 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v86
L2:
	;
	if l3 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if l1 == int32(0) {
		v86 = v13
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	if l4 == int32(0) {
		v86 = v13
		goto L1
	} else {
		goto L8
	}
L6:
	;
	if l2 == int32(0) {
		v86 = v13
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if l5 != v22 {
		v86 = v13
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if l9 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v25 = l8
	goto L12
L11:
	;
	v25 = int32(1)
	goto L12
L12:
	;
	if v25 == int32(0) {
		v86 = v13
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v30 = v28 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v30
	if v30 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v36 = v34 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v36
	if v36 == int32(0) {
		v86 = int32(-260)
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v44 = l0 + int32(248)
	if l5 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	base.MemoryCopy(m, l4, v44, l5)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v46 = F_wc_AesGcmEncrypt(m, l0, l1, l2, l3, v44, l5, l6, l7, l8, l9)
	mBase = m.M
	if v46 != 0 {
		v86 = v46
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v47 = int32(0)
	if l5 <= v47 {
		v86 = v47
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v57 = l5
	goto L23
L23:
	;
	v64 = l0 + int32(247) + v57
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v67 = v65 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v67)
	if v67&int32(255) == v67 {
		v86 = v47
		goto L1
	} else {
		goto L25
	}
L24:
	;
	v86 = v47
	goto L1
L25:
	;
	v72 = int32(1)
	if v72 < v57 {
		v57 = v57 - v72
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
}
func F_wc_AesGcmSetExtIV(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v5 = int32(-173)
	if l0 == int32(0) {
		v31 = v5
	} else {
		if l1 == int32(0) {
			v31 = v5
		} else {
			if base.Ui32(int32(16)) < base.Ui32(l2) {
				v31 = v5
			} else {
				if int32(1)<<(uint(l2)%32)&int32(69888) == int32(0) {
					v31 = v5
				} else {
					if l2 != 0 {
						base.MemoryCopy(m, l0+int32(248), l1, l2)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = l2
					v22 = int32(0)
					if l2 != int32(12) {
						v27 = int32(-1)
					} else {
						v27 = v22
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = int32(0)
					v31 = v22
				}
			}
		}
	}
	return v31
}
func F_wc_AesSetKeyLocal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v178, v178__h uint64
	_, _ = v178, v178__h
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v329 int32
	_ = v329
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v372 int32
	_ = v372
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v415 int32
	_ = v415
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v458 int32
	_ = v458
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v501 int32
	_ = v501
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v544 int32
	_ = v544
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v587 int32
	_ = v587
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v630 int32
	_ = v630
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v670 int32
	_ = v670
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v700 int32
	_ = v700
	var v709 int32
	_ = v709
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v765 int32
	_ = v765
	var v774 int32
	_ = v774
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v872 int32
	_ = v872
	var v878 int32
	_ = v878
	var v886 int32
	_ = v886
	var v895 int32
	_ = v895
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v912 int32
	_ = v912
	var v919 int32
	_ = v919
	var v925 int32
	_ = v925
	var v933 int32
	_ = v933
	var v942 int32
	_ = v942
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v966 int32
	_ = v966
	var v972 int32
	_ = v972
	var v980 int32
	_ = v980
	var v989 int32
	_ = v989
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1013 int32
	_ = v1013
	var v1019 int32
	_ = v1019
	var v1027 int32
	_ = v1027
	var v1036 int32
	_ = v1036
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1060 int32
	_ = v1060
	var v1066 int32
	_ = v1066
	var v1074 int32
	_ = v1074
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1100 int32
	_ = v1100
	var v1107 int32
	_ = v1107
	var v1113 int32
	_ = v1113
	var v1121 int32
	_ = v1121
	var v1130 int32
	_ = v1130
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1185 int32
	_ = v1185
	var v1194 int32
	_ = v1194
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1212 int32
	_ = v1212
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1260 int32
	_ = v1260
	var v1261, v1261__h uint64
	_, _ = v1261, v1261__h
	var v1263, v1263__h uint64
	_, _ = v1263, v1263__h
	var v1268 int32
	_ = v1268
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1335 int32
	_ = v1335
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1348 int32
	_ = v1348
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1361 int32
	_ = v1361
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1376 int32
	_ = v1376
	var v1380 int32
	_ = v1380
	var v1386 int32
	_ = v1386
	var v1390 int32
	_ = v1390
	var v1397 int32
	_ = v1397
	var v1401 int32
	_ = v1401
	var v1408 int32
	_ = v1408
	var v1412 int32
	_ = v1412
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1423 int32
	_ = v1423
	var v1427 int32
	_ = v1427
	var v1433 int32
	_ = v1433
	var v1437 int32
	_ = v1437
	var v1444 int32
	_ = v1444
	var v1448 int32
	_ = v1448
	var v1455 int32
	_ = v1455
	var v1459 int32
	_ = v1459
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1470 int32
	_ = v1470
	var v1474 int32
	_ = v1474
	var v1480 int32
	_ = v1480
	var v1484 int32
	_ = v1484
	var v1491 int32
	_ = v1491
	var v1495 int32
	_ = v1495
	var v1502 int32
	_ = v1502
	var v1506 int32
	_ = v1506
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1524 int32
	_ = v1524
	v15, v15__h = 0x0, 0x0
	v17 = int32(-173)
	v18 = int32(16)
	v19 = l2 - v18
	if base.Ui32(v18) < base.Ui32(v19) {
		v1524 = v17
	} else {
		if int32(1)<<(uint(v19)%32)&int32(65793) == int32(0) {
			v1524 = v17
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = int32(0)
			v32 = int32(base.Ui32(l2) >> (uint(int32(2)) % 32))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v32 + int32(6)
			v37 = l0 + int32(248)
			if l3 != 0 {
				v38 = int32(0)
				base.Simd_p_fx0(m, l3, v37)
			} else {
				v42, v42__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v37, int32(0), v42, v42__h)
			}
			v45 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v45
			v48 = base.B2i32(l2 == v45)
			if v48 == v45 {
				base.MemoryCopy(m, l0, l1, l2)
			} else {
			}
			if v32 != 0 {
				if base.Ui32(int32(16)) <= base.Ui32(l2) {
					v55 = v32 & int32(60)
					v59 = l0
					v62 = v55
					for {
						v72 = int32(0)
						base.Simd_p_fx41(m, v59, v15, v15__h)
						v81 = v62 - int32(4)
						if v81 != 0 {
							v59 = v59 + int32(16)
							v62 = v81
							continue
						} else {
							break
						}
						break
					}
					if v32 == v55 {
					} else {
						v91 = v55
						v106 = l0 + v91<<(uint(int32(2))%32)
						v110 = v32 - v91
						for {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
							v125 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(base.Ui32((v119^base.I32_rotr(v119, int32(16)))&int32(-16711936))>>(uint(v125)%32)) ^ base.I32_rotr(v119, v125)
							v134 = v110 - int32(1)
							if v134 != 0 {
								v106 = v106 + int32(4)
								v110 = v134
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v91 = int32(0)
					v106 = l0 + v91<<(uint(int32(2))%32)
					v110 = v32 - v91
					for {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
						v125 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(base.Ui32((v119^base.I32_rotr(v119, int32(16)))&int32(-16711936))>>(uint(v125)%32)) ^ base.I32_rotr(v119, v125)
						v134 = v110 - int32(1)
						if v134 != 0 {
							v106 = v106 + int32(4)
							v110 = v134
							continue
						} else {
							break
						}
						break
					}
				}
				if v48 == int32(0) {
					base.MemoryCopy(m, l0, l1, l2)
				} else {
				}
				if base.Ui32(int32(16)) <= base.Ui32(l2) {
					v158 = v32 & int32(60)
					v162 = l0
					v165 = v158
					for {
						v175 = int32(0)
						base.Simd_p_fx41(m, v162, v15, v15__h)
						v184 = v165 - int32(4)
						if v184 != 0 {
							v162 = v162 + int32(16)
							v165 = v184
							continue
						} else {
							break
						}
						break
					}
					if v158 == v32 {
					} else {
						v187 = v158
						v209 = l0 + v187<<(uint(int32(2))%32)
						v213 = v32 - v187
						for {
							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
							v228 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = int32(base.Ui32((v222^base.I32_rotr(v222, int32(16)))&int32(-16711936))>>(uint(v228)%32)) ^ base.I32_rotr(v222, v228)
							v237 = v213 - int32(1)
							if v237 != 0 {
								v209 = v209 + int32(4)
								v213 = v237
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v187 = int32(0)
					v209 = l0 + v187<<(uint(int32(2))%32)
					v213 = v32 - v187
					for {
						v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
						v228 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = int32(base.Ui32((v222^base.I32_rotr(v222, int32(16)))&int32(-16711936))>>(uint(v228)%32)) ^ base.I32_rotr(v222, v228)
						v237 = v213 - int32(1)
						if v237 != 0 {
							v209 = v209 + int32(4)
							v213 = v237
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				if l2 == v45 {
				} else {
					base.MemoryCopy(m, l0, l1, l2)
				}
			}
			switch l2 - int32(16) {
			case 0:
				v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v258 = int32(15931136)
				v259 = int32(15933184)
				v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v261 = int32(14)
				v263 = int32(1020)
				v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v260)>>(uint(v261)%32))&v263)), 3, 1))))
				v267 = int32(24)
				v271 = int32(15934208)
				v272 = int32(6)
				v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v260)>>(uint(v272)%32))&v263)), 2, 1))))
				v278 = int32(16)
				v281 = int32(255)
				v283 = int32(2)
				v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v260&v281<<(uint(v283)%32))), 1, 1))))
				v287 = int32(8)
				v291 = int32(15932160)
				v292 = int32(22)
				v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v260)>>(uint(v292)%32))&v263)), 0, 1))))
				v298 = v257 ^ v266<<(uint(v267)%32) ^ v277<<(uint(v278)%32) ^ v286<<(uint(v287)%32) ^ v297
				v300 = v298 ^ int32(16777216)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v300
				v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v303 = v300 ^ v302
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v303
				v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v306 = v305 ^ v303
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v306
				v308 = v260 ^ v306
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v308
				v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v308)>>(uint(v292)%32))&v263)), 0, 1))))
				v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v308)>>(uint(v272)%32))&v263)), 2, 1))))
				v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v308)>>(uint(v261)%32))&v263)), 3, 1))))
				v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v308&v281<<(uint(v283)%32))), 1, 1))))
				v343 = v298 ^ (v315 | (v321<<(uint(v278)%32) | v329<<(uint(v267)%32) | v338<<(uint(v287)%32)))
				v345 = v343 ^ int32(50331648)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v345
				v347 = v345 ^ v305
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v347
				v349 = v303 ^ v345
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v349
				v351 = v308 ^ v347
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v351
				v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v351)>>(uint(v292)%32))&v263)), 0, 1))))
				v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v351)>>(uint(v272)%32))&v263)), 2, 1))))
				v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v351)>>(uint(v261)%32))&v263)), 3, 1))))
				v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v351&v281<<(uint(v283)%32))), 1, 1))))
				v386 = v343 ^ (v358 | (v364<<(uint(v278)%32) | v372<<(uint(v267)%32) | v381<<(uint(v287)%32)))
				v388 = v386 ^ int32(117440512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v388
				v390 = v388 ^ v349
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v390
				v392 = v390 ^ v308
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v392
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v390 ^ v347
				v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v392)>>(uint(v292)%32))&v263)), 0, 1))))
				v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v392)>>(uint(v272)%32))&v263)), 2, 1))))
				v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v392)>>(uint(v261)%32))&v263)), 3, 1))))
				v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v392&v281<<(uint(v283)%32))), 1, 1))))
				v429 = v386 ^ (v401 | (v407<<(uint(v278)%32) | v415<<(uint(v267)%32) | v424<<(uint(v287)%32)))
				v431 = v429 ^ int32(251658240)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v431
				v433 = v347 ^ v431
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v433
				v435 = v390 ^ v431
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v435
				v437 = v392 ^ v433
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v437
				v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v437)>>(uint(v292)%32))&v263)), 0, 1))))
				v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v437)>>(uint(v272)%32))&v263)), 2, 1))))
				v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v437)>>(uint(v261)%32))&v263)), 3, 1))))
				v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v437&v281<<(uint(v283)%32))), 1, 1))))
				v472 = v429 ^ (v444 | (v450<<(uint(v278)%32) | v458<<(uint(v267)%32) | v467<<(uint(v287)%32)))
				v474 = v472 ^ int32(520093696)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v474
				v476 = v474 ^ v435
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v476
				v478 = v476 ^ v392
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v478
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v476 ^ v433
				v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v478)>>(uint(v292)%32))&v263)), 0, 1))))
				v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v478)>>(uint(v272)%32))&v263)), 2, 1))))
				v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v478)>>(uint(v261)%32))&v263)), 3, 1))))
				v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v478&v281<<(uint(v283)%32))), 1, 1))))
				v515 = v472 ^ (v487 | (v493<<(uint(v278)%32) | v501<<(uint(v267)%32) | v510<<(uint(v287)%32)))
				v517 = v515 ^ int32(1056964608)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v517
				v519 = v433 ^ v517
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v519
				v521 = v476 ^ v517
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v521
				v523 = v478 ^ v519
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v523
				v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v523)>>(uint(v292)%32))&v263)), 0, 1))))
				v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v523)>>(uint(v272)%32))&v263)), 2, 1))))
				v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v523)>>(uint(v261)%32))&v263)), 3, 1))))
				v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v523&v281<<(uint(v283)%32))), 1, 1))))
				v558 = v515 ^ (v530 | (v536<<(uint(v278)%32) | v544<<(uint(v267)%32) | v553<<(uint(v287)%32)))
				v560 = v558 ^ int32(2130706432)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v560
				v562 = v560 ^ v521
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v562
				v564 = v478 ^ v562
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v564
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v519 ^ v562
				v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v564)>>(uint(v292)%32))&v263)), 0, 1))))
				v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v564)>>(uint(v272)%32))&v263)), 2, 1))))
				v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v564)>>(uint(v261)%32))&v263)), 3, 1))))
				v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v564&v281<<(uint(v283)%32))), 1, 1))))
				v601 = v558 ^ (v573 | (v579<<(uint(v278)%32) | v587<<(uint(v267)%32) | v596<<(uint(v287)%32)))
				v603 = v601 ^ int32(-16777216)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v603
				v605 = v519 ^ v603
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v605
				v607 = v562 ^ v603
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v607
				v609 = v564 ^ v605
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v609
				v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(base.Ui32(v609)>>(uint(v292)%32))&v263)), 0, 1))))
				v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(base.Ui32(v609)>>(uint(v272)%32))&v263)), 2, 1))))
				v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(base.Ui32(v609)>>(uint(v261)%32))&v263)), 3, 1))))
				v639 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v609&v281<<(uint(v283)%32))), 1, 1))))
				v644 = v601 ^ (v616 | (v622<<(uint(v278)%32) | v630<<(uint(v267)%32) | v639<<(uint(v287)%32)))
				v646 = v644 ^ int32(-469762048)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v646
				v648 = v646 ^ v607
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v648
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v605 ^ v648
				v657 = v564 ^ v648
				v1155 = v657
				v1156 = v657
				v1157 = v605
				v1158 = v648
				v1160 = int32(172)
				v1161 = v644
				v1162 = int32(168)
				v1163 = int32(164)
				v1164 = int32(156)
				v1165 = int32(-771751936)
				v1167 = int32(160)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1164)), 0, 4))) = v1156
				v1171 = int32(15931136)
				v1174 = int32(1020)
				v1177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+int32(base.Ui32(v1156)>>(uint(int32(6))%32))&v1174)), 3074, 1))))
				v1185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+int32(base.Ui32(v1156)>>(uint(int32(14))%32))&v1174)), 2051, 1))))
				v1194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+v1156&int32(255)<<(uint(int32(2))%32))), 1, 1))))
				v1203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+int32(base.Ui32(v1156)>>(uint(int32(22))%32))&v1174)), 1024, 1))))
				v1206 = v1161 ^ (v1177<<(uint(int32(16))%32) | v1185<<(uint(int32(24))%32) | v1194<<(uint(int32(8))%32) | v1203) ^ v1165
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1167)), 0, 4))) = v1206
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1163)), 0, 4))) = v1206 ^ v1158
				v1212 = v1206 ^ v1157
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1162)), 0, 4))) = v1212
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1160)), 0, 4))) = v1155 ^ v1212
			default:
			case 8:
				v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v809 = int32(15931136)
				v810 = int32(15933184)
				v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v812 = int32(14)
				v814 = int32(1020)
				v817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+int32(base.Ui32(v811)>>(uint(v812)%32))&v814)), 3, 1))))
				v818 = int32(24)
				v822 = int32(15934208)
				v823 = int32(6)
				v828 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(base.Ui32(v811)>>(uint(v823)%32))&v814)), 2, 1))))
				v829 = int32(16)
				v832 = int32(255)
				v834 = int32(2)
				v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v811&v832<<(uint(v834)%32))), 1, 1))))
				v838 = int32(8)
				v842 = int32(15932160)
				v843 = int32(22)
				v848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+int32(base.Ui32(v811)>>(uint(v843)%32))&v814)), 0, 1))))
				v849 = v808 ^ v817<<(uint(v818)%32) ^ v828<<(uint(v829)%32) ^ v837<<(uint(v838)%32) ^ v848
				v851 = v849 ^ int32(16777216)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v851
				v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v854 = v851 ^ v853
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v854
				v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v857 = v856 ^ v854
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v857
				v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v860 = v859 ^ v857
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v860
				v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v863 = v862 ^ v860
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v863
				v865 = v811 ^ v863
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v865
				v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+int32(base.Ui32(v865)>>(uint(v843)%32))&v814)), 0, 1))))
				v878 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(base.Ui32(v865)>>(uint(v823)%32))&v814)), 2, 1))))
				v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+int32(base.Ui32(v865)>>(uint(v812)%32))&v814)), 3, 1))))
				v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v865&v832<<(uint(v834)%32))), 1, 1))))
				v900 = v849 ^ (v872 | (v878<<(uint(v829)%32) | v886<<(uint(v818)%32) | v895<<(uint(v838)%32)))
				v902 = v900 ^ int32(50331648)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v902
				v904 = v902 ^ v856
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v904
				v906 = v854 ^ v902
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v906
				v908 = v904 ^ v862
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v908
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v904 ^ v860
				v912 = v865 ^ v908
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v912
				v919 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+int32(base.Ui32(v912)>>(uint(v843)%32))&v814)), 0, 1))))
				v925 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(base.Ui32(v912)>>(uint(v823)%32))&v814)), 2, 1))))
				v933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+int32(base.Ui32(v912)>>(uint(v812)%32))&v814)), 3, 1))))
				v942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v912&v832<<(uint(v834)%32))), 1, 1))))
				v947 = v900 ^ (v919 | (v925<<(uint(v829)%32) | v933<<(uint(v818)%32) | v942<<(uint(v838)%32)))
				v949 = v947 ^ int32(117440512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v949
				v951 = v949 ^ v906
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v951
				v953 = v860 ^ v951
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v953
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v904 ^ v951
				v957 = v865 ^ v953
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v957
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v953 ^ v908
				v966 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+int32(base.Ui32(v957)>>(uint(v843)%32))&v814)), 0, 1))))
				v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(base.Ui32(v957)>>(uint(v823)%32))&v814)), 2, 1))))
				v980 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+int32(base.Ui32(v957)>>(uint(v812)%32))&v814)), 3, 1))))
				v989 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v957&v832<<(uint(v834)%32))), 1, 1))))
				v994 = v947 ^ (v966 | (v972<<(uint(v829)%32) | v980<<(uint(v818)%32) | v989<<(uint(v838)%32)))
				v996 = v994 ^ int32(251658240)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v996
				v998 = v996 ^ v862
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v998
				v1000 = v904 ^ v996
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v1000
				v1002 = v951 ^ v996
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v1002
				v1004 = v957 ^ v998
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v1004
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v953 ^ v1000
				v1013 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+int32(base.Ui32(v1004)>>(uint(v843)%32))&v814)), 0, 1))))
				v1019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(base.Ui32(v1004)>>(uint(v823)%32))&v814)), 2, 1))))
				v1027 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+int32(base.Ui32(v1004)>>(uint(v812)%32))&v814)), 3, 1))))
				v1036 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v1004&v832<<(uint(v834)%32))), 1, 1))))
				v1041 = v994 ^ (v1013 | (v1019<<(uint(v829)%32) | v1027<<(uint(v818)%32) | v1036<<(uint(v838)%32)))
				v1043 = v1041 ^ int32(520093696)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v1043
				v1045 = v1002 ^ v1043
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v1045
				v1047 = v865 ^ v1045
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v1047
				v1049 = v953 ^ v1045
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v1049
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v1045 ^ v1000
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v1049 ^ v998
				v1060 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+int32(base.Ui32(v1047)>>(uint(v843)%32))&v814)), 0, 1))))
				v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(base.Ui32(v1047)>>(uint(v823)%32))&v814)), 2, 1))))
				v1074 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+int32(base.Ui32(v1047)>>(uint(v812)%32))&v814)), 3, 1))))
				v1083 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v1047&v832<<(uint(v834)%32))), 1, 1))))
				v1088 = v1041 ^ (v1060 | (v1066<<(uint(v829)%32) | v1074<<(uint(v818)%32) | v1083<<(uint(v838)%32)))
				v1090 = v1088 ^ int32(1056964608)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v1090
				v1092 = v1090 ^ v1000
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v1092
				v1094 = v1090 ^ v1045
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v1094
				v1096 = v1092 ^ v998
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v1096
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v1092 ^ v1049
				v1100 = v1047 ^ v1096
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v1100
				v1107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+int32(base.Ui32(v1100)>>(uint(v843)%32))&v814)), 0, 1))))
				v1113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+int32(base.Ui32(v1100)>>(uint(v823)%32))&v814)), 2, 1))))
				v1121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+int32(base.Ui32(v1100)>>(uint(v812)%32))&v814)), 3, 1))))
				v1130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v1100&v832<<(uint(v834)%32))), 1, 1))))
				v1135 = v1088 ^ (v1107 | (v1113<<(uint(v829)%32) | v1121<<(uint(v818)%32) | v1130<<(uint(v838)%32)))
				v1137 = v1135 ^ int32(2130706432)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v1137
				v1139 = v1137 ^ v1094
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v1139
				v1141 = v1139 ^ v1049
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v1141
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v1092 ^ v1139
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v1141 ^ v1096
				v1155 = v1141
				v1156 = v1141 ^ v1047
				v1157 = v1092
				v1158 = v1139
				v1160 = int32(204)
				v1161 = v1135
				v1162 = int32(200)
				v1163 = int32(196)
				v1164 = int32(188)
				v1165 = int32(-16777216)
				v1167 = int32(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1164)), 0, 4))) = v1156
				v1171 = int32(15931136)
				v1174 = int32(1020)
				v1177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+int32(base.Ui32(v1156)>>(uint(int32(6))%32))&v1174)), 3074, 1))))
				v1185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+int32(base.Ui32(v1156)>>(uint(int32(14))%32))&v1174)), 2051, 1))))
				v1194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+v1156&int32(255)<<(uint(int32(2))%32))), 1, 1))))
				v1203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+int32(base.Ui32(v1156)>>(uint(int32(22))%32))&v1174)), 1024, 1))))
				v1206 = v1161 ^ (v1177<<(uint(int32(16))%32) | v1185<<(uint(int32(24))%32) | v1194<<(uint(int32(8))%32) | v1203) ^ v1165
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1167)), 0, 4))) = v1206
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1163)), 0, 4))) = v1206 ^ v1158
				v1212 = v1206 ^ v1157
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1162)), 0, 4))) = v1212
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1160)), 0, 4))) = v1155 ^ v1212
			case 16:
				v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v663 = v660
				v664 = int32(-192)
				v670 = int32(15935232)
				for {
					v678 = l0 + v664
					v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4)))
					v682 = int32(15931136)
					v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(220))), 0, 4)))
					v688 = int32(1020)
					v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+int32(base.Ui32(v685)>>(uint(int32(14))%32))&v688)), 2051, 1))))
					v700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+int32(base.Ui32(v685)>>(uint(int32(6))%32))&v688)), 3074, 1))))
					v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+v685&int32(255)<<(uint(int32(2))%32))), 1, 1))))
					v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682+int32(base.Ui32(v685)>>(uint(int32(22))%32))&v688)), 1024, 1))))
					v720 = v681 ^ (v691<<(uint(int32(24))%32) ^ v663 ^ v700<<(uint(int32(16))%32) ^ v709<<(uint(int32(8))%32) ^ v718)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(224))), 0, 4))) = v720
					v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(196))), 0, 4)))
					v727 = v726 ^ v720
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(228))), 0, 4))) = v727
					v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(200))), 0, 4)))
					v734 = v733 ^ v727
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(232))), 0, 4))) = v734
					v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(204))), 0, 4)))
					v741 = v740 ^ v734
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(236))), 0, 4))) = v741
					if v664 == int32(0) {
						break
					} else {
						v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(208))), 0, 4)))
						v750 = int32(15931136)
						v753 = int32(1020)
						v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750+int32(base.Ui32(v741)>>(uint(int32(22))%32))&v753)), 2051, 1))))
						v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750+int32(base.Ui32(v741)>>(uint(int32(14))%32))&v753)), 3074, 1))))
						v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750+int32(base.Ui32(v741)>>(uint(int32(6))%32))&v753)), 1, 1))))
						v783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750+v741&int32(255)<<(uint(int32(2))%32))), 1024, 1))))
						v784 = v749 ^ v756<<(uint(int32(24))%32) ^ v765<<(uint(int32(16))%32) ^ v774<<(uint(int32(8))%32) ^ v783
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(240))), 0, 4))) = v784
						v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(212))), 0, 4)))
						v791 = v790 ^ v784
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(244))), 0, 4))) = v791
						v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(216))), 0, 4)))
						v798 = v797 ^ v791
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(248))), 0, 4))) = v798
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(252))), 0, 4))) = v685 ^ v798
						v663 = v720
						v664 = v664 + int32(32)
						v670 = v670 + int32(4)
						continue
					}
					break
				}
			}
			v1233 = base.AtomicFence(m)
			v1234 = int32(0)
			if l4 != int32(1) {
				v1524 = v1234
			} else {
				v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
				v1239 = v1237 << (uint(int32(2)) % 32)
				if v1239 != 0 {
					v1240 = int32(4)
					v1246 = v1239
					v1247 = l0 + v1237<<(uint(v1240)%32)
					v1250 = l0
					v1251 = v1240
					for {
						v1260 = int32(0)
						base.Simd_p_fx8(m, v1250, v1247)
						v1268 = int32(16)
						v1272 = int32(4)
						v1273 = v1246 - v1272
						if base.Ui32(v1251) < base.Ui32(v1273) {
							v1246 = v1273
							v1247 = v1247 - v1268
							v1250 = v1250 + v1268
							v1251 = v1251 + v1272
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v1293 = base.AtomicFence(m)
				v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
				if base.Ui32(v1294) < base.Ui32(int32(2)) {
					v1524 = v1234
				} else {
					v1304 = int32(1)
					v1306 = l0 + int32(28)
					for {
						v1316 = int32(15936304)
						v1317 = int32(15932160)
						v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 4)))
						v1319 = int32(14)
						v1321 = int32(1020)
						v1324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1318)>>(uint(v1319)%32))&v1321)), 0, 1))))
						v1325 = int32(2)
						v1328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316+v1324<<(uint(v1325)%32))), 0, 4)))
						v1329 = int32(15935280)
						v1330 = int32(22)
						v1335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1318)>>(uint(v1330)%32))&v1321)), 0, 1))))
						v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+v1335<<(uint(v1325)%32))), 0, 4)))
						v1342 = int32(15937328)
						v1343 = int32(6)
						v1348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1318)>>(uint(v1343)%32))&v1321)), 0, 1))))
						v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342+v1348<<(uint(v1325)%32))), 0, 4)))
						v1355 = int32(15938352)
						v1356 = int32(255)
						v1361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+v1318&v1356<<(uint(v1325)%32))), 0, 1))))
						v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355+v1361<<(uint(v1325)%32))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1306)), 0, 4))) = v1328 ^ v1339 ^ v1352 ^ v1365
						v1369 = v1306 - int32(12)
						v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 0, 4)))
						v1376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1370)>>(uint(v1319)%32))&v1321)), 0, 1))))
						v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316+v1376<<(uint(v1325)%32))), 0, 4)))
						v1386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1370)>>(uint(v1330)%32))&v1321)), 0, 1))))
						v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+v1386<<(uint(v1325)%32))), 0, 4)))
						v1397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1370)>>(uint(v1343)%32))&v1321)), 0, 1))))
						v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342+v1397<<(uint(v1325)%32))), 0, 4)))
						v1408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+v1370&v1356<<(uint(v1325)%32))), 0, 1))))
						v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355+v1408<<(uint(v1325)%32))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 0, 4))) = v1380 ^ v1390 ^ v1401 ^ v1412
						v1416 = v1306 - int32(8)
						v1417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 0, 4)))
						v1423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1417)>>(uint(v1319)%32))&v1321)), 0, 1))))
						v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316+v1423<<(uint(v1325)%32))), 0, 4)))
						v1433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1417)>>(uint(v1330)%32))&v1321)), 0, 1))))
						v1437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+v1433<<(uint(v1325)%32))), 0, 4)))
						v1444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1417)>>(uint(v1343)%32))&v1321)), 0, 1))))
						v1448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342+v1444<<(uint(v1325)%32))), 0, 4)))
						v1455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+v1417&v1356<<(uint(v1325)%32))), 0, 1))))
						v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355+v1455<<(uint(v1325)%32))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 0, 4))) = v1427 ^ v1437 ^ v1448 ^ v1459
						v1463 = v1306 - int32(4)
						v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1463)), 0, 4)))
						v1470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1464)>>(uint(v1319)%32))&v1321)), 0, 1))))
						v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316+v1470<<(uint(v1325)%32))), 0, 4)))
						v1480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1464)>>(uint(v1330)%32))&v1321)), 0, 1))))
						v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+v1480<<(uint(v1325)%32))), 0, 4)))
						v1491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+int32(base.Ui32(v1464)>>(uint(v1343)%32))&v1321)), 0, 1))))
						v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342+v1491<<(uint(v1325)%32))), 0, 4)))
						v1502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317+v1464&v1356<<(uint(v1325)%32))), 0, 1))))
						v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355+v1502<<(uint(v1325)%32))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1463)), 0, 4))) = v1474 ^ v1484 ^ v1495 ^ v1506
						v1512 = v1304 + int32(1)
						v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
						if base.Ui32(v1512) < base.Ui32(v1513) {
							v1304 = v1512
							v1306 = v1306 + int32(16)
							continue
						} else {
							break
						}
						break
					}
					v1524 = v1234
				}
			}
		}
	}
	return v1524
}
func F_wc_CertFree(m *base.Module, l0 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	if l0 != 0 {
		v6 = base.AtomicFence(m)
		if l0&int32(3) == int32(0) {
			v67 = int32(4480)
			v68 = l0
			v70 = v67 & int32(-4)
			if v70 != 0 {
				base.MemoryFill(m, v68, int32(0), v70)
			} else {
			}
			v77 = v67 & int32(3)
			v78 = v68 + v70
		} else {
			v18, v18__h = base.Simd_p_fx209(m, (l0^int32(-1))&int32(3), 0x100000000, 0x300000002)
			if base.Simd_p_i32x4_extract_lane(v18, v18__h, int32(0))&int32(1) != 0 {
				v23 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v23)
			} else {
			}
			v25 = int32(1)
			if base.Simd_p_i32x4_extract_lane(v18, v18__h, v25)&v25 != 0 {
				v31 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1))), 0, 1))) = uint8(v31)
			} else {
			}
			if base.Simd_p_i32x4_extract_lane(v18, v18__h, int32(2))&int32(1) != 0 {
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(2))), 0, 1))) = uint8(v39)
			} else {
			}
			if base.Simd_p_i32x4_extract_lane(v18, v18__h, int32(3))&int32(1) != 0 {
				v49 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(3))), 0, 1))) = uint8(v49)
			} else {
			}
			v51 = int32(4)
			v52 = l0&int32(-4) + v51
			v58, v58__h = base.Simd_p_fx210(m, 0xffffffff0000117f, 0xffffffffffffffff, 0x1180, 0x0, v18, v18__h)
			__sv1, __sv1__h = base.Simd_p_fx97(m, v58, v58__h)
			v63 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
			if base.Ui32(v63) < base.Ui32(v51) {
				v77 = v63
				v78 = v52
			} else {
				v67 = v63
				v68 = v52
				v70 = v67 & int32(-4)
				if v70 != 0 {
					base.MemoryFill(m, v68, int32(0), v70)
				} else {
				}
				v77 = v67 & int32(3)
				v78 = v68 + v70
			}
		}
		if v77 == int32(0) {
		} else {
			if v77 == int32(0) {
			} else {
				base.MemoryFill(m, v78, int32(0), v77)
			}
		}
		v86 = base.AtomicFence(m)
		F_wolfSSL_Free(m, l0)
		mBase = m.M
		v88 = m.ExcPending
		if v88 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wc_Chacha_SetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	v6 = m.G0
	v8 = v6 - int32(32)
	v9 = int32(-173)
	if l0 == int32(0) {
		v71 = v9
	} else {
		if l1 == int32(0) {
			v71 = v9
		} else {
			switch l2 - int32(16) {
			case 0, 16:
				if l1&int32(3) != 0 {
					if l2 != 0 {
						base.MemoryCopy(m, v8, l1, l2)
					} else {
					}
					v19 = v8
				} else {
					v19 = l1
				}
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v20
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v22
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v24
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v26
				v28 = int32(0)
				v32 = base.B2i32(l2 == int32(32))
				if l2 == int32(32) {
					v33 = int32(16)
				} else {
					v33 = v28
				}
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v33)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v35
				if l2 == int32(32) {
					v39 = int32(20)
				} else {
					v39 = int32(4)
				}
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v39)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v41
				if l2 == int32(32) {
					v45 = int32(24)
				} else {
					v45 = int32(8)
				}
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v45)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v47
				if l2 == int32(32) {
					v51 = int32(28)
				} else {
					v51 = int32(12)
				}
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v51)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1797285236)
				if l2 == int32(32) {
					v60 = int32(2036477234)
				} else {
					v60 = int32(2036477238)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v60
				if l2 == int32(32) {
					v64 = int32(857760878)
				} else {
					v64 = int32(824206446)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v64
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1634760805)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v53
				v71 = v28
			default:
				v71 = v9
			}
		}
	}
	return v71
}
func F_wc_DhAgree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	v9 = int32(-173)
	if l0 == int32(0) {
		v102 = v9
	} else {
		if l1 == int32(0) {
			v102 = v9
		} else {
			if l2 == int32(0) {
				v102 = v9
			} else {
				if l3 == int32(0) {
					v102 = v9
				} else {
					if l5 == int32(0) {
						v102 = v9
					} else {
						v23 = m.G0
						v25 = v23 - int32(6192)
						m.G0 = v25
						v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
						if v27 == int32(0) {
							v34 = int32(0)
							v37 = F__ffc_validate_public_key(m, l0, l5, l6, v34, v34, int32(1))
							mBase = m.M
							if v37 != 0 {
								v98 = int32(-243)
							} else {
								v43 = int32(0)
								v46 = F_sp_init_multi(m, v25+int32(2064), v25+int32(4128), v25, v43, v43, v43)
								mBase = m.M
								if v46 != 0 {
									v98 = int32(-110)
								} else {
									v51 = int32(-111)
									v54 = F_sp_read_unsigned_bin(m, v25+int32(2064), l3, l4)
									mBase = m.M
									if v54 != 0 {
										v90 = v51
									} else {
										v57 = F_sp_read_unsigned_bin(m, v25+int32(4128), l5, l6)
										mBase = m.M
										if v57 != 0 {
											v90 = v51
										} else {
											v76 = F_sp_exptmod(m, v25+int32(4128), v25+int32(2064), l0, v25)
											mBase = m.M
											if v76 != 0 {
												v90 = int32(-112)
											} else {
												v80 = F_sp_cmp_d(m, v25, int32(1))
												mBase = m.M
												if v80 == int32(0) {
													v90 = int32(-98)
												} else {
													v86 = F_sp_to_unsigned_bin(m, v25, l1)
													mBase = m.M
													if v86 != 0 {
														v90 = v86
													} else {
														v87 = F_sp_unsigned_bin_size(m, v25)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v87
														v90 = int32(0)
													}
												}
											}
										}
									}
									F_sp_forcezero(m, v25)
									mBase = m.M
									F_sp_clear(m, v25+int32(4128))
									mBase = m.M
									F_sp_forcezero(m, v25+int32(2064))
									mBase = m.M
									v98 = v90
								}
							}
						} else {
							v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
							if v30&int32(1) != 0 {
								v34 = int32(0)
								v37 = F__ffc_validate_public_key(m, l0, l5, l6, v34, v34, int32(1))
								mBase = m.M
								if v37 != 0 {
									v98 = int32(-243)
								} else {
									v43 = int32(0)
									v46 = F_sp_init_multi(m, v25+int32(2064), v25+int32(4128), v25, v43, v43, v43)
									mBase = m.M
									if v46 != 0 {
										v98 = int32(-110)
									} else {
										v51 = int32(-111)
										v54 = F_sp_read_unsigned_bin(m, v25+int32(2064), l3, l4)
										mBase = m.M
										if v54 != 0 {
											v90 = v51
										} else {
											v57 = F_sp_read_unsigned_bin(m, v25+int32(4128), l5, l6)
											mBase = m.M
											if v57 != 0 {
												v90 = v51
											} else {
												v76 = F_sp_exptmod(m, v25+int32(4128), v25+int32(2064), l0, v25)
												mBase = m.M
												if v76 != 0 {
													v90 = int32(-112)
												} else {
													v80 = F_sp_cmp_d(m, v25, int32(1))
													mBase = m.M
													if v80 == int32(0) {
														v90 = int32(-98)
													} else {
														v86 = F_sp_to_unsigned_bin(m, v25, l1)
														mBase = m.M
														if v86 != 0 {
															v90 = v86
														} else {
															v87 = F_sp_unsigned_bin_size(m, v25)
															mBase = m.M
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v87
															v90 = int32(0)
														}
													}
												}
											}
										}
										F_sp_forcezero(m, v25)
										mBase = m.M
										F_sp_clear(m, v25+int32(4128))
										mBase = m.M
										F_sp_forcezero(m, v25+int32(2064))
										mBase = m.M
										v98 = v90
									}
								}
							} else {
								v98 = int32(-98)
							}
						}
						m.G0 = v25 + int32(6192)
						v102 = v98
					}
				}
			}
		}
	}
	return v102
}
func F_wc_DhSetCheckKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F__DhSetKey(m, l0, l1, l2, l3, l4, l5, l6, l7, l8)
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_wc_EccPublicKeyDerSize(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = int32(0)
	v6 = F_SetEccPublicKey(m, v3, l0, v3, l1, v3)
	return v6
}
func F_wc_FileLoad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	v6 = int32(-173)
	if l0 == int32(0) {
		v62 = v6
		return v62
	} else {
		if l1 == int32(0) {
			v62 = v6
			return v62
		} else {
			if l2 == int32(0) {
				v62 = v6
				return v62
			} else {
				v13 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
				v18 = F_fopen(m, l0, int32(8707663))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v18 == int32(0) {
						return int32(-244)
					} else {
						v26 = int32(-244)
						v29 = F_fseek(m, v18, int32(0), int32(2))
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							if v29 != 0 {
								v57 = v26
								v59 = F_fclose(m, v18)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return int32(0)
								} else {
									v62 = v57
									return v62
								}
							} else {
								v31 = F_ftell(m, v18)
								mBase = m.M
								if v31 < int32(0) {
									v57 = v26
									v59 = F_fclose(m, v18)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v62 = v57
										return v62
									}
								} else {
									v34 = int32(0)
									v36 = F_fseek(m, v18, v34, v34)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										if v36 != 0 {
											v57 = v26
											v59 = F_fclose(m, v18)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												v62 = v57
												return v62
											}
										} else {
											if v31 == int32(0) {
												v57 = int32(-132)
												v59 = F_fclose(m, v18)
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return int32(0)
												} else {
													v62 = v57
													return v62
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v31
												v42 = F_wolfSSL_Malloc(m, v31)
												mBase = m.M
												v43 = m.ExcPending
												if v43 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
													if v42 == int32(0) {
														v57 = int32(-125)
														v59 = F_fclose(m, v18)
														mBase = m.M
														v60 = m.ExcPending
														if v60 != 0 {
															return int32(0)
														} else {
															v62 = v57
															return v62
														}
													} else {
														v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v52 = F_fread(m, v42, int32(1), v51, v18)
														mBase = m.M
														v53 = m.ExcPending
														if v53 != 0 {
															return int32(0)
														} else {
															v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															if v52 != v54 {
																v56 = int32(-1)
															} else {
																v56 = int32(0)
															}
															v57 = v56
															v59 = F_fclose(m, v18)
															mBase = m.M
															v60 = m.ExcPending
															if v60 != 0 {
																return int32(0)
															} else {
																v62 = v57
																return v62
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
func F_wc_GetErrorString(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	v2 = int32(1008)
	v3 = l0 + v2
	if base.Ui32(v2) < base.Ui32(v3) {
		return int32(8535001)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3<<(uint(int32(2))%32)+int32(18537872))), 0, 4)))
		return v12
	}
}
func F_wc_HKDF_Extract(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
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
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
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
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	v10 = m.G0
	v12 = v10 - int32(624)
	m.G0 = v12
	v16 = l0 - int32(3)
	if base.Ui32(v16) <= base.Ui32(int32(5)) {
		if l1 == int32(0) {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(15988472))), 0, 1))))
			if v23 != 0 {
				base.MemoryFill(m, v12+int32(560), int32(0), v23)
			} else {
			}
			v30 = v12 + int32(560)
			v31 = v23
		} else {
			v30 = l1
			v31 = l2
		}
		base.MemoryFill(m, v12, int32(0), int32(552))
		v36 = F_wc_HmacSetKey_ex(m, v12, l0, v30, v31, int32(1))
		mBase = m.M
		if v36 != 0 {
			v160 = v36
		} else {
			v38 = int32(-173)
			if v12 == int32(0) {
				v68 = v38
				v70 = v68
			} else {
				if l4 != 0 {
					v42 = l3
				} else {
					v42 = int32(1)
				}
				if v42 == int32(0) {
					v68 = v38
					v70 = v68
				} else {
					v45 = int32(0)
					if l4 == v45 {
						v68 = v45
						v70 = v68
					} else {
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))))
						if v48 == int32(0) {
							v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 1))))
							v54 = F_HmacKeyHashUpdate(m, v51, v12, v12+int32(224))
							mBase = m.M
							if v54 != 0 {
								v68 = v54
								v70 = v68
							} else {
								v55 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v55)
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 1))))
								switch v59 - int32(3) {
								case 0:
									v62 = F_wc_Md5Update(m, v12, l3, l4)
									mBase = m.M
									v70 = v62
								case 1:
									v63 = F_wc_ShaUpdate(m, v12, l3, l4)
									mBase = m.M
									v70 = v63
								case 2:
									v64 = F_wc_Sha256Update(m, v12, l3, l4)
									mBase = m.M
									v70 = v64
								case 3:
									v65 = F_wc_Sha256Update(m, v12, l3, l4)
									mBase = m.M
									v70 = v65
								case 4:
									v66 = F_wc_Sha512Update(m, v12, l3, l4)
									mBase = m.M
									v70 = v66
								case 5:
									v67 = F_wc_Sha512Update(m, v12, l3, l4)
									mBase = m.M
									v68 = v67
									v70 = v68
								default:
									v68 = int32(0)
									v70 = v68
								}
							}
						} else {
							v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 1))))
							switch v59 - int32(3) {
							case 0:
								v62 = F_wc_Md5Update(m, v12, l3, l4)
								mBase = m.M
								v70 = v62
							case 1:
								v63 = F_wc_ShaUpdate(m, v12, l3, l4)
								mBase = m.M
								v70 = v63
							case 2:
								v64 = F_wc_Sha256Update(m, v12, l3, l4)
								mBase = m.M
								v70 = v64
							case 3:
								v65 = F_wc_Sha256Update(m, v12, l3, l4)
								mBase = m.M
								v70 = v65
							case 4:
								v66 = F_wc_Sha512Update(m, v12, l3, l4)
								mBase = m.M
								v70 = v66
							case 5:
								v67 = F_wc_Sha512Update(m, v12, l3, l4)
								mBase = m.M
								v68 = v67
								v70 = v68
							default:
								v68 = int32(0)
								v70 = v68
							}
						}
					}
				}
			}
			if v70 != 0 {
				v160 = v70
			} else {
				v73 = int32(-173)
				if v12 == int32(0) {
					v158 = v73
				} else {
					if l5 == int32(0) {
						v158 = v73
					} else {
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))))
						if v78 == int32(0) {
							v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 1))))
							v84 = F_HmacKeyHashUpdate(m, v81, v12, v12+int32(224))
							mBase = m.M
							if v84 != 0 {
								v158 = v84
							} else {
								v85 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v85)
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 1))))
								switch v89 - int32(3) {
								case 0:
									v93 = v12 + int32(480)
									v94 = F_wc_Md5Final(m, v12, v93)
									mBase = m.M
									if v94 != 0 {
										v158 = v94
									} else {
										v98 = F_wc_Md5Update(m, v12, v12+int32(352), int32(64))
										mBase = m.M
										if v98 != 0 {
											v158 = v98
										} else {
											v100 = F_wc_Md5Update(m, v12, v93, int32(16))
											mBase = m.M
											if v100 != 0 {
												v158 = v100
											} else {
												v101 = F_wc_Md5Final(m, v12, l5)
												mBase = m.M
												v154 = v101
												if v154 != 0 {
													v158 = v154
												} else {
													v155 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
													v158 = v155
												}
											}
										}
									}
								case 1:
									v103 = v12 + int32(480)
									v104 = F_wc_ShaFinal(m, v12, v103)
									mBase = m.M
									if v104 != 0 {
										v158 = v104
									} else {
										v108 = F_wc_ShaUpdate(m, v12, v12+int32(352), int32(64))
										mBase = m.M
										if v108 != 0 {
											v158 = v108
										} else {
											v110 = F_wc_ShaUpdate(m, v12, v103, int32(20))
											mBase = m.M
											if v110 != 0 {
												v158 = v110
											} else {
												v111 = F_wc_ShaFinal(m, v12, l5)
												mBase = m.M
												v154 = v111
												if v154 != 0 {
													v158 = v154
												} else {
													v155 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
													v158 = v155
												}
											}
										}
									}
								case 2:
									v113 = v12 + int32(480)
									v114 = F_wc_Sha224Final(m, v12, v113)
									mBase = m.M
									if v114 != 0 {
										v158 = v114
									} else {
										v118 = F_wc_Sha256Update(m, v12, v12+int32(352), int32(64))
										mBase = m.M
										if v118 != 0 {
											v158 = v118
										} else {
											v120 = F_wc_Sha256Update(m, v12, v113, int32(28))
											mBase = m.M
											if v120 != 0 {
												v158 = v120
											} else {
												v121 = F_wc_Sha224Final(m, v12, l5)
												mBase = m.M
												v154 = v121
												if v154 != 0 {
													v158 = v154
												} else {
													v155 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
													v158 = v155
												}
											}
										}
									}
								case 3:
									v123 = v12 + int32(480)
									v124 = F_wc_Sha256Final(m, v12, v123)
									mBase = m.M
									if v124 != 0 {
										v158 = v124
									} else {
										v128 = F_wc_Sha256Update(m, v12, v12+int32(352), int32(64))
										mBase = m.M
										if v128 != 0 {
											v158 = v128
										} else {
											v130 = F_wc_Sha256Update(m, v12, v123, int32(32))
											mBase = m.M
											if v130 != 0 {
												v158 = v130
											} else {
												v131 = F_wc_Sha256Final(m, v12, l5)
												mBase = m.M
												v154 = v131
												if v154 != 0 {
													v158 = v154
												} else {
													v155 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
													v158 = v155
												}
											}
										}
									}
								case 4:
									v133 = v12 + int32(480)
									v134 = F_wc_Sha384Final(m, v12, v133)
									mBase = m.M
									if v134 != 0 {
										v158 = v134
									} else {
										v138 = F_wc_Sha512Update(m, v12, v12+int32(352), int32(128))
										mBase = m.M
										if v138 != 0 {
											v158 = v138
										} else {
											v140 = F_wc_Sha512Update(m, v12, v133, int32(48))
											mBase = m.M
											if v140 != 0 {
												v158 = v140
											} else {
												v141 = F_wc_Sha384Final(m, v12, l5)
												mBase = m.M
												v154 = v141
												if v154 != 0 {
													v158 = v154
												} else {
													v155 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
													v158 = v155
												}
											}
										}
									}
								case 5:
									v143 = v12 + int32(480)
									v144 = F_wc_Sha512Final(m, v12, v143)
									mBase = m.M
									if v144 != 0 {
										v158 = v144
									} else {
										v148 = F_wc_Sha512Update(m, v12, v12+int32(352), int32(128))
										mBase = m.M
										if v148 != 0 {
											v158 = v148
										} else {
											v150 = F_wc_Sha512Update(m, v12, v143, int32(64))
											mBase = m.M
											if v150 != 0 {
												v158 = v150
											} else {
												v151 = F_wc_Sha512Final(m, v12, l5)
												mBase = m.M
												v154 = v151
												if v154 != 0 {
													v158 = v154
												} else {
													v155 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
													v158 = v155
												}
											}
										}
									}
								default:
									v158 = int32(-173)
								}
							}
						} else {
							v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 1))))
							switch v89 - int32(3) {
							case 0:
								v93 = v12 + int32(480)
								v94 = F_wc_Md5Final(m, v12, v93)
								mBase = m.M
								if v94 != 0 {
									v158 = v94
								} else {
									v98 = F_wc_Md5Update(m, v12, v12+int32(352), int32(64))
									mBase = m.M
									if v98 != 0 {
										v158 = v98
									} else {
										v100 = F_wc_Md5Update(m, v12, v93, int32(16))
										mBase = m.M
										if v100 != 0 {
											v158 = v100
										} else {
											v101 = F_wc_Md5Final(m, v12, l5)
											mBase = m.M
											v154 = v101
											if v154 != 0 {
												v158 = v154
											} else {
												v155 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
												v158 = v155
											}
										}
									}
								}
							case 1:
								v103 = v12 + int32(480)
								v104 = F_wc_ShaFinal(m, v12, v103)
								mBase = m.M
								if v104 != 0 {
									v158 = v104
								} else {
									v108 = F_wc_ShaUpdate(m, v12, v12+int32(352), int32(64))
									mBase = m.M
									if v108 != 0 {
										v158 = v108
									} else {
										v110 = F_wc_ShaUpdate(m, v12, v103, int32(20))
										mBase = m.M
										if v110 != 0 {
											v158 = v110
										} else {
											v111 = F_wc_ShaFinal(m, v12, l5)
											mBase = m.M
											v154 = v111
											if v154 != 0 {
												v158 = v154
											} else {
												v155 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
												v158 = v155
											}
										}
									}
								}
							case 2:
								v113 = v12 + int32(480)
								v114 = F_wc_Sha224Final(m, v12, v113)
								mBase = m.M
								if v114 != 0 {
									v158 = v114
								} else {
									v118 = F_wc_Sha256Update(m, v12, v12+int32(352), int32(64))
									mBase = m.M
									if v118 != 0 {
										v158 = v118
									} else {
										v120 = F_wc_Sha256Update(m, v12, v113, int32(28))
										mBase = m.M
										if v120 != 0 {
											v158 = v120
										} else {
											v121 = F_wc_Sha224Final(m, v12, l5)
											mBase = m.M
											v154 = v121
											if v154 != 0 {
												v158 = v154
											} else {
												v155 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
												v158 = v155
											}
										}
									}
								}
							case 3:
								v123 = v12 + int32(480)
								v124 = F_wc_Sha256Final(m, v12, v123)
								mBase = m.M
								if v124 != 0 {
									v158 = v124
								} else {
									v128 = F_wc_Sha256Update(m, v12, v12+int32(352), int32(64))
									mBase = m.M
									if v128 != 0 {
										v158 = v128
									} else {
										v130 = F_wc_Sha256Update(m, v12, v123, int32(32))
										mBase = m.M
										if v130 != 0 {
											v158 = v130
										} else {
											v131 = F_wc_Sha256Final(m, v12, l5)
											mBase = m.M
											v154 = v131
											if v154 != 0 {
												v158 = v154
											} else {
												v155 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
												v158 = v155
											}
										}
									}
								}
							case 4:
								v133 = v12 + int32(480)
								v134 = F_wc_Sha384Final(m, v12, v133)
								mBase = m.M
								if v134 != 0 {
									v158 = v134
								} else {
									v138 = F_wc_Sha512Update(m, v12, v12+int32(352), int32(128))
									mBase = m.M
									if v138 != 0 {
										v158 = v138
									} else {
										v140 = F_wc_Sha512Update(m, v12, v133, int32(48))
										mBase = m.M
										if v140 != 0 {
											v158 = v140
										} else {
											v141 = F_wc_Sha384Final(m, v12, l5)
											mBase = m.M
											v154 = v141
											if v154 != 0 {
												v158 = v154
											} else {
												v155 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
												v158 = v155
											}
										}
									}
								}
							case 5:
								v143 = v12 + int32(480)
								v144 = F_wc_Sha512Final(m, v12, v143)
								mBase = m.M
								if v144 != 0 {
									v158 = v144
								} else {
									v148 = F_wc_Sha512Update(m, v12, v12+int32(352), int32(128))
									mBase = m.M
									if v148 != 0 {
										v158 = v148
									} else {
										v150 = F_wc_Sha512Update(m, v12, v143, int32(64))
										mBase = m.M
										if v150 != 0 {
											v158 = v150
										} else {
											v151 = F_wc_Sha512Final(m, v12, l5)
											mBase = m.M
											v154 = v151
											if v154 != 0 {
												v158 = v154
											} else {
												v155 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 549, 1))) = uint8(v155)
												v158 = v155
											}
										}
									}
								}
							default:
								v158 = int32(-173)
							}
						}
					}
				}
				v160 = v158
			}
		}
		if v12 != 0 {
			v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 1))))
			switch v161 - int32(5) {
			case 0:
				F_wc_Sha224Free(m, v12)
				mBase = m.M
			case 1:
				F_wc_Sha224Free(m, v12)
				mBase = m.M
			case 2:
				F_wc_Sha512Free(m, v12)
				mBase = m.M
			case 3:
				F_wc_Sha512Free(m, v12)
				mBase = m.M
			default:
			}
			v168 = base.AtomicFence(m)
			base.MemoryFill(m, v12, int32(0), int32(552))
			v172 = base.AtomicFence(m)
		} else {
		}
		v175 = v160
	} else {
		v175 = int32(-173)
	}
	m.G0 = v12 + int32(624)
	return v175
}
func F_wc_InitMutex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v25 int64
	_ = v25
	var v29 int64
	_ = v29
	v8 = m.G0
	v10 = v8 - int32(32)
	v11 = int32(16)
	v12 = v10 + v11
	v13 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v13
	v16 = v10 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v13
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v21
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 8))) = v25
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11)), 0, 8))) = v29
	return int32(0)
}
func F_wc_InitRngNonce_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__InitRng(m, l0, l1, l2, l3)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wc_InitSha384_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18 int32
	_ = v18
	var v23, v23__h uint64
	_, _ = v23, v23__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8, v8__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, l0, int32(48), v8, v8__h)
		v11, v11__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, l0, int32(32), v11, v11__h)
		v14, v14__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, l0, int32(16), v14, v14__h)
		v17, v17__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v18 = int32(0)
		base.Simd_p_v128_store(m, l0, v18, v17, v17__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l1
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v23, v23__h)
		return v18
	}
}
func F_wc_OidGetHash(m *base.Module, l0 int32) int32 {
	switch l0 - int32(2092137208) {
	case 0:
		return int32(7)
	case 1:
		return int32(8)
	case 2, 4, 5:
		return int32(0)
	case 3:
		return int32(6)
	case 6:
		return int32(5)
	default:
		if l0 == int32(55217117) {
			return int32(3)
		} else {
			if l0 != int32(2097410353) {
				return int32(0)
			} else {
				return int32(4)
			}
		}
	}
}
func F_wc_PRF_TLS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v14 = m.G0
	v16 = v14 - int32(128)
	m.G0 = v16
	if l8 != 0 {
		v18 = l5 + l7
		if base.Ui32(int32(128)) < base.Ui32(v18) {
			v36 = int32(-132)
		} else {
			if l5 != 0 {
				base.MemoryCopy(m, v16, l4, l5)
			} else {
			}
			if l7 != 0 {
				base.MemoryCopy(m, l5+v16, l6, l7)
			} else {
			}
			v24 = int32(4)
			if l9 <= v24 {
				v28 = v24
			} else {
				v28 = l9
			}
			if l9 == int32(8) {
				v31 = v24
			} else {
				v31 = v28
			}
			v32 = F_wc_PRF(m, l0, l1, l2, l3, v16, v18, v31, l10, l11)
			v36 = v32
		}
	} else {
		v33 = F_wc_PRF_TLSv1(m, l0, l1, l2, l3, l4, l5, l6, l7, l10, l11)
		v36 = v33
	}
	m.G0 = v16 + int32(128)
	return v36
}
func F_wc_ParseCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_ParseCert(m, l0, l1, l2, l3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wc_Poly1305_EncodeSizes(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l0 != 0 {
		v9 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
		v16 = F_wc_Poly1305Update(m, l0, v7, int32(16))
		mBase = m.M
		v18 = v16
	} else {
		v18 = int32(-173)
	}
	m.G0 = v7 + int32(16)
	return v18
}
func F_wc_Poly1305_EncodeSizes64(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l0 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = l2
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = l1
		v12 = F_wc_Poly1305Update(m, l0, v7, int32(16))
		mBase = m.M
		v14 = v12
	} else {
		v14 = int32(-173)
	}
	m.G0 = v7 + int32(16)
	return v14
}
func F_wc_ReadDirFirst(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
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
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v463 int32
	_ = v463
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v666 int32
	_ = v666
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v720 int32
	_ = v720
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v863 int32
	_ = v863
	var v872 int32
	_ = v872
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v889 int32
	_ = v889
	var v915 int32
	_ = v915
	var v923 int32
	_ = v923
	v14 = m.G0
	v16 = v14 - int32(416)
	m.G0 = v16
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v20 = int32(-173)
	if l0 == int32(0) {
		v889 = v20
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v16 + int32(416)
	return v889
L5:
	;
	v23 = int32(0)
	base.MemoryFill(m, l0, v23, int32(416))
	if l1 == v23 {
		v889 = v20
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v28 = F_strlen(m, l1)
	mBase = m.M
	v29 = F_opendir(m, l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29
	if v29 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v889 = int32(-244)
	goto L4
L10:
	;
	goto L11
L11:
	;
	v37 = F_readdir(m, v29)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v37
	if v37 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v872 == int32(0) {
		v889 = v863
		goto L4
	} else {
		goto L244
	}
L14:
	;
	v863 = int32(-1)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v43 = int32(1)
	v44 = v28 + v43
	v46 = l0 + int32(152)
	v47 = v46 + v28
	v49 = v47 + v43
	v51 = v16 + int32(8)
	if l2 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v889 = int32(0)
	goto L4
L18:
	;
	v57 = v37
	goto L21
L19:
	;
	goto L20
L20:
	;
	v451 = v37
	goto L132
L21:
	;
	v69 = F_strlen(m, v57+int32(9))
	mBase = m.M
	if int32(258) < v69+v28 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v863 = int32(-244)
	goto L13
L24:
	;
	goto L25
L25:
	;
	if (v46^l1)&int32(3) != 0 {
		goto L31
	} else {
		goto L32
	}
L26:
	;
	v249 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v249)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v253 = v251 + int32(9)
	v255 = v69 + int32(1)
	if (v49^v253)&int32(3) != 0 {
		goto L80
	} else {
		goto L81
	}
L27:
	;
	if v240 != 0 {
		goto L72
	} else {
		goto L73
	}
L28:
	;
	v240 = int32(0)
	v242 = v233
	goto L27
L29:
	;
	v214 = v206
	v215 = v207
	v216 = v208
	goto L66
L30:
	;
	if v196 == int32(0) {
		v233 = v197
		goto L28
	} else {
		goto L65
	}
L31:
	;
	v196 = v44
	v197 = v46
	v198 = l1
	goto L30
L32:
	;
	goto L33
L33:
	;
	v82 = int32(0)
	v83 = base.B2i32(v44 != v82)
	if l1&int32(3) == v82 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v160 == int32(0) {
		v233 = v158
		goto L28
	} else {
		goto L56
	}
L35:
	;
	v157 = v44
	v158 = v46
	v159 = l1
	v160 = v83
	goto L34
L36:
	;
	goto L37
L37:
	;
	if v44 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v157 = v44
	v158 = v46
	v159 = l1
	v160 = v83
	goto L34
L39:
	;
	goto L40
L40:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v90)
	if v90 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v240 = v44
	v242 = v46
	goto L27
L42:
	;
	goto L43
L43:
	;
	v94 = int32(1)
	v95 = l0 + int32(153)
	v97 = v44 - v94
	v98 = int32(0)
	v101 = l1 + v94
	if v101&int32(3) == v98 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v157 = v97
	v158 = v95
	v159 = v101
	v160 = base.B2i32(v97 != v98)
	goto L34
L45:
	;
	if v97 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v108)
	if v108 == int32(0) {
		v240 = v97
		v242 = v95
		goto L27
	} else {
		goto L47
	}
L47:
	;
	v112 = int32(2)
	v113 = l0 + int32(154)
	v115 = v44 - v112
	v116 = int32(0)
	v119 = l1 + v112
	if v119&int32(3) == v116 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v157 = v115
	v158 = v113
	v159 = v119
	v160 = base.B2i32(v115 != v116)
	goto L34
L49:
	;
	if v115 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v126)
	if v126 == int32(0) {
		v240 = v115
		v242 = v113
		goto L27
	} else {
		goto L51
	}
L51:
	;
	v130 = int32(3)
	v131 = l0 + int32(155)
	v133 = v44 - v130
	v134 = int32(0)
	v137 = l1 + v130
	if v137&v130 == v134 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v157 = v133
	v158 = v131
	v159 = v137
	v160 = base.B2i32(v133 != v134)
	goto L34
L53:
	;
	if v133 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))) = uint8(v144)
	if v144 == int32(0) {
		v240 = v133
		v242 = v131
		goto L27
	} else {
		goto L55
	}
L55:
	;
	v148 = int32(4)
	v153 = v44 - v148
	v157 = v153
	v158 = l0 + int32(156)
	v159 = l1 + v148
	v160 = base.B2i32(v153 != int32(0))
	goto L34
L56:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	if v164 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v240 = v157
	v242 = v158
	goto L27
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v157) < base.Ui32(int32(4)) {
		v196 = v157
		v197 = v158
		v198 = v159
		goto L30
	} else {
		goto L60
	}
L60:
	;
	v171 = v157
	v172 = v158
	v173 = v159
	goto L61
L61:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v181 = int32(-2139062144)
	if (int32(16843008)-v178|v178)&v181 != v181 {
		v206 = v171
		v207 = v172
		v208 = v173
		goto L29
	} else {
		goto L63
	}
L62:
	;
	v196 = v191
	v197 = v187
	v198 = v189
	goto L30
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = v178
	v186 = int32(4)
	v187 = v172 + v186
	v189 = v173 + v186
	v191 = v171 - v186
	if base.Ui32(int32(3)) < base.Ui32(v191) {
		v171 = v191
		v172 = v187
		v173 = v189
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v206 = v196
	v207 = v197
	v208 = v198
	goto L29
L66:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))) = uint8(v220)
	if v220 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v233 = v225
	goto L28
L68:
	;
	v240 = v214
	v242 = v215
	goto L27
L69:
	;
	goto L70
L70:
	;
	v224 = int32(1)
	v225 = v215 + v224
	v229 = v214 - v224
	if v229 != 0 {
		v214 = v229
		v215 = v225
		v216 = v216 + v224
		goto L66
	} else {
		goto L71
	}
L71:
	;
	goto L67
L72:
	;
	base.MemoryFill(m, v242, int32(0), v240)
	goto L74
L73:
	;
	goto L74
L74:
	;
	goto L26
L75:
	;
	base.MemoryFill(m, v16, int32(0), int32(416))
	v434 = F_stat(m, v46, v51)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L7
	} else {
		goto L125
	}
L76:
	;
	if v422 != 0 {
		goto L121
	} else {
		goto L122
	}
L77:
	;
	v422 = int32(0)
	v424 = v415
	goto L76
L78:
	;
	v396 = v388
	v397 = v389
	v398 = v390
	goto L115
L79:
	;
	if v378 == int32(0) {
		v415 = v379
		goto L77
	} else {
		goto L114
	}
L80:
	;
	v378 = v255
	v379 = v49
	v380 = v253
	goto L79
L81:
	;
	goto L82
L82:
	;
	v264 = int32(0)
	v265 = base.B2i32(v255 != v264)
	if v253&int32(3) == v264 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v342 == int32(0) {
		v415 = v340
		goto L77
	} else {
		goto L105
	}
L84:
	;
	v339 = v255
	v340 = v49
	v341 = v253
	v342 = v265
	goto L83
L85:
	;
	goto L86
L86:
	;
	if v255 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v339 = v255
	v340 = v49
	v341 = v253
	v342 = v265
	goto L83
L88:
	;
	goto L89
L89:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v272)
	if v272 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v422 = v255
	v424 = v49
	goto L76
L91:
	;
	goto L92
L92:
	;
	v277 = v47 + int32(2)
	v279 = v255 - int32(1)
	v280 = int32(0)
	v283 = v251 + int32(10)
	if v283&int32(3) == v280 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v339 = v279
	v340 = v277
	v341 = v283
	v342 = base.B2i32(v279 != v280)
	goto L83
L94:
	;
	if v279 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v290)
	if v290 == int32(0) {
		v422 = v279
		v424 = v277
		goto L76
	} else {
		goto L96
	}
L96:
	;
	v915 = int32(3)
	v295 = v47 + v915
	v297 = v255 - int32(2)
	v298 = int32(0)
	v301 = v251 + int32(11)
	if v301&v915 == v298 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v339 = v297
	v340 = v295
	v341 = v301
	v342 = base.B2i32(v297 != v298)
	goto L83
L98:
	;
	if v297 == int32(0) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v308)
	if v308 == int32(0) {
		v422 = v297
		v424 = v295
		goto L76
	} else {
		goto L100
	}
L100:
	;
	v312 = int32(3)
	v313 = v47 + int32(4)
	v315 = v255 - v312
	v316 = int32(0)
	v319 = v251 + int32(12)
	if v319&v312 == v316 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v339 = v315
	v340 = v313
	v341 = v319
	v342 = base.B2i32(v315 != v316)
	goto L83
L102:
	;
	if v315 == int32(0) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v326)
	if v326 == int32(0) {
		v422 = v315
		v424 = v313
		goto L76
	} else {
		goto L104
	}
L104:
	;
	v335 = v255 - int32(4)
	v339 = v335
	v340 = v47 + int32(5)
	v341 = v251 + int32(13)
	v342 = base.B2i32(v335 != int32(0))
	goto L83
L105:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))))
	if v346 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v422 = v339
	v424 = v340
	goto L76
L107:
	;
	goto L108
L108:
	;
	if base.Ui32(v339) < base.Ui32(int32(4)) {
		v378 = v339
		v379 = v340
		v380 = v341
		goto L79
	} else {
		goto L109
	}
L109:
	;
	v353 = v339
	v354 = v340
	v355 = v341
	goto L110
L110:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v363 = int32(-2139062144)
	if (int32(16843008)-v360|v360)&v363 != v363 {
		v388 = v353
		v389 = v354
		v390 = v355
		goto L78
	} else {
		goto L112
	}
L111:
	;
	v378 = v373
	v379 = v369
	v380 = v371
	goto L79
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4))) = v360
	v368 = int32(4)
	v369 = v354 + v368
	v371 = v355 + v368
	v373 = v353 - v368
	if base.Ui32(int32(3)) < base.Ui32(v373) {
		v353 = v373
		v354 = v369
		v355 = v371
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v388 = v378
	v389 = v379
	v390 = v380
	goto L78
L115:
	;
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v402)
	if v402 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v415 = v407
	goto L77
L117:
	;
	v422 = v396
	v424 = v397
	goto L76
L118:
	;
	goto L119
L119:
	;
	v406 = int32(1)
	v407 = v397 + v406
	v411 = v396 - v406
	if v411 != 0 {
		v396 = v411
		v397 = v407
		v398 = v398 + v406
		goto L115
	} else {
		goto L120
	}
L120:
	;
	goto L116
L121:
	;
	base.MemoryFill(m, v424, int32(0), v422)
	goto L123
L122:
	;
	goto L123
L123:
	;
	goto L75
L124:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v445 = F_readdir(m, v444)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L7
	} else {
		goto L130
	}
L125:
	;
	if v434 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v443 = int32(-244)
	goto L124
L127:
	;
	goto L128
L128:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if v438&int32(57344) == int32(32768) {
		goto L17
	} else {
		goto L129
	}
L129:
	;
	v443 = int32(-1)
	goto L124
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v445
	if v445 != 0 {
		v57 = v445
		goto L21
	} else {
		goto L131
	}
L131:
	;
	v863 = v443
	goto L13
L132:
	;
	v463 = F_strlen(m, v451+int32(9))
	mBase = m.M
	if int32(258) < v463+v28 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v46
	goto L17
L134:
	;
	v863 = int32(-244)
	goto L13
L135:
	;
	goto L136
L136:
	;
	if (v46^l1)&int32(3) != 0 {
		goto L142
	} else {
		goto L143
	}
L137:
	;
	v643 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v643)
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v647 = v645 + int32(9)
	v649 = v463 + int32(1)
	if (v49^v647)&int32(3) != 0 {
		goto L191
	} else {
		goto L192
	}
L138:
	;
	if v634 != 0 {
		goto L183
	} else {
		goto L184
	}
L139:
	;
	v634 = int32(0)
	v636 = v627
	goto L138
L140:
	;
	v608 = v600
	v609 = v601
	v610 = v602
	goto L177
L141:
	;
	if v590 == int32(0) {
		v627 = v591
		goto L139
	} else {
		goto L176
	}
L142:
	;
	v590 = v44
	v591 = v46
	v592 = l1
	goto L141
L143:
	;
	goto L144
L144:
	;
	v476 = int32(0)
	v477 = base.B2i32(v44 != v476)
	if l1&int32(3) == v476 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	if v554 == int32(0) {
		v627 = v552
		goto L139
	} else {
		goto L167
	}
L146:
	;
	v551 = v44
	v552 = v46
	v553 = l1
	v554 = v477
	goto L145
L147:
	;
	goto L148
L148:
	;
	if v44 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v551 = v44
	v552 = v46
	v553 = l1
	v554 = v477
	goto L145
L150:
	;
	goto L151
L151:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v484)
	if v484 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v634 = v44
	v636 = v46
	goto L138
L153:
	;
	goto L154
L154:
	;
	v488 = int32(1)
	v489 = l0 + int32(153)
	v491 = v44 - v488
	v492 = int32(0)
	v495 = l1 + v488
	if v495&int32(3) == v492 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v551 = v491
	v552 = v489
	v553 = v495
	v554 = base.B2i32(v491 != v492)
	goto L145
L156:
	;
	if v491 == int32(0) {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 1))) = uint8(v502)
	if v502 == int32(0) {
		v634 = v491
		v636 = v489
		goto L138
	} else {
		goto L158
	}
L158:
	;
	v506 = int32(2)
	v507 = l0 + int32(154)
	v509 = v44 - v506
	v510 = int32(0)
	v513 = l1 + v506
	if v513&int32(3) == v510 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v551 = v509
	v552 = v507
	v553 = v513
	v554 = base.B2i32(v509 != v510)
	goto L145
L160:
	;
	if v509 == int32(0) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 1))) = uint8(v520)
	if v520 == int32(0) {
		v634 = v509
		v636 = v507
		goto L138
	} else {
		goto L162
	}
L162:
	;
	v524 = int32(3)
	v525 = l0 + int32(155)
	v527 = v44 - v524
	v528 = int32(0)
	v531 = l1 + v524
	if v531&v524 == v528 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v551 = v527
	v552 = v525
	v553 = v531
	v554 = base.B2i32(v527 != v528)
	goto L145
L164:
	;
	if v527 == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 1))) = uint8(v538)
	if v538 == int32(0) {
		v634 = v527
		v636 = v525
		goto L138
	} else {
		goto L166
	}
L166:
	;
	v542 = int32(4)
	v547 = v44 - v542
	v551 = v547
	v552 = l0 + int32(156)
	v553 = l1 + v542
	v554 = base.B2i32(v547 != int32(0))
	goto L145
L167:
	;
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
	if v558 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v634 = v551
	v636 = v552
	goto L138
L169:
	;
	goto L170
L170:
	;
	if base.Ui32(v551) < base.Ui32(int32(4)) {
		v590 = v551
		v591 = v552
		v592 = v553
		goto L141
	} else {
		goto L171
	}
L171:
	;
	v565 = v551
	v566 = v552
	v567 = v553
	goto L172
L172:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4)))
	v575 = int32(-2139062144)
	if (int32(16843008)-v572|v572)&v575 != v575 {
		v600 = v565
		v601 = v566
		v602 = v567
		goto L140
	} else {
		goto L174
	}
L173:
	;
	v590 = v585
	v591 = v581
	v592 = v583
	goto L141
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 4))) = v572
	v580 = int32(4)
	v581 = v566 + v580
	v583 = v567 + v580
	v585 = v565 - v580
	if base.Ui32(int32(3)) < base.Ui32(v585) {
		v565 = v585
		v566 = v581
		v567 = v583
		goto L172
	} else {
		goto L175
	}
L175:
	;
	goto L173
L176:
	;
	v600 = v590
	v601 = v591
	v602 = v592
	goto L140
L177:
	;
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 1))) = uint8(v614)
	if v614 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	v627 = v619
	goto L139
L179:
	;
	v634 = v608
	v636 = v609
	goto L138
L180:
	;
	goto L181
L181:
	;
	v618 = int32(1)
	v619 = v609 + v618
	v623 = v608 - v618
	if v623 != 0 {
		v608 = v623
		v609 = v619
		v610 = v610 + v618
		goto L177
	} else {
		goto L182
	}
L182:
	;
	goto L178
L183:
	;
	base.MemoryFill(m, v636, int32(0), v634)
	goto L185
L184:
	;
	goto L185
L185:
	;
	goto L137
L186:
	;
	base.MemoryFill(m, v16, int32(0), int32(416))
	v828 = F_stat(m, v46, v51)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L7
	} else {
		goto L237
	}
L187:
	;
	if v816 != 0 {
		goto L232
	} else {
		goto L233
	}
L188:
	;
	v816 = int32(0)
	v818 = v809
	goto L187
L189:
	;
	v790 = v782
	v791 = v783
	v792 = v784
	goto L226
L190:
	;
	if v772 == int32(0) {
		v809 = v773
		goto L188
	} else {
		goto L225
	}
L191:
	;
	v772 = v649
	v773 = v49
	v774 = v647
	goto L190
L192:
	;
	goto L193
L193:
	;
	v658 = int32(0)
	v659 = base.B2i32(v649 != v658)
	if v647&int32(3) == v658 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	if v736 == int32(0) {
		v809 = v734
		goto L188
	} else {
		goto L216
	}
L195:
	;
	v733 = v649
	v734 = v49
	v735 = v647
	v736 = v659
	goto L194
L196:
	;
	goto L197
L197:
	;
	if v649 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v733 = v649
	v734 = v49
	v735 = v647
	v736 = v659
	goto L194
L199:
	;
	goto L200
L200:
	;
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v666)
	if v666 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v816 = v649
	v818 = v49
	goto L187
L202:
	;
	goto L203
L203:
	;
	v671 = v47 + int32(2)
	v673 = v649 - int32(1)
	v674 = int32(0)
	v677 = v645 + int32(10)
	if v677&int32(3) == v674 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v733 = v673
	v734 = v671
	v735 = v677
	v736 = base.B2i32(v673 != v674)
	goto L194
L205:
	;
	if v673 == int32(0) {
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v684 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 1))) = uint8(v684)
	if v684 == int32(0) {
		v816 = v673
		v818 = v671
		goto L187
	} else {
		goto L207
	}
L207:
	;
	v923 = int32(3)
	v689 = v47 + v923
	v691 = v649 - int32(2)
	v692 = int32(0)
	v695 = v645 + int32(11)
	if v695&v923 == v692 {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v733 = v691
	v734 = v689
	v735 = v695
	v736 = base.B2i32(v691 != v692)
	goto L194
L209:
	;
	if v691 == int32(0) {
		goto L208
	} else {
		goto L210
	}
L210:
	;
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 1))) = uint8(v702)
	if v702 == int32(0) {
		v816 = v691
		v818 = v689
		goto L187
	} else {
		goto L211
	}
L211:
	;
	v706 = int32(3)
	v707 = v47 + int32(4)
	v709 = v649 - v706
	v710 = int32(0)
	v713 = v645 + int32(12)
	if v713&v706 == v710 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v733 = v709
	v734 = v707
	v735 = v713
	v736 = base.B2i32(v709 != v710)
	goto L194
L213:
	;
	if v709 == int32(0) {
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 1))) = uint8(v720)
	if v720 == int32(0) {
		v816 = v709
		v818 = v707
		goto L187
	} else {
		goto L215
	}
L215:
	;
	v729 = v649 - int32(4)
	v733 = v729
	v734 = v47 + int32(5)
	v735 = v645 + int32(13)
	v736 = base.B2i32(v729 != int32(0))
	goto L194
L216:
	;
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 1))))
	if v740 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v816 = v733
	v818 = v734
	goto L187
L218:
	;
	goto L219
L219:
	;
	if base.Ui32(v733) < base.Ui32(int32(4)) {
		v772 = v733
		v773 = v734
		v774 = v735
		goto L190
	} else {
		goto L220
	}
L220:
	;
	v747 = v733
	v748 = v734
	v749 = v735
	goto L221
L221:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 4)))
	v757 = int32(-2139062144)
	if (int32(16843008)-v754|v754)&v757 != v757 {
		v782 = v747
		v783 = v748
		v784 = v749
		goto L189
	} else {
		goto L223
	}
L222:
	;
	v772 = v767
	v773 = v763
	v774 = v765
	goto L190
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 0, 4))) = v754
	v762 = int32(4)
	v763 = v748 + v762
	v765 = v749 + v762
	v767 = v747 - v762
	if base.Ui32(int32(3)) < base.Ui32(v767) {
		v747 = v767
		v748 = v763
		v749 = v765
		goto L221
	} else {
		goto L224
	}
L224:
	;
	goto L222
L225:
	;
	v782 = v772
	v783 = v773
	v784 = v774
	goto L189
L226:
	;
	v796 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 1))) = uint8(v796)
	if v796 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L227:
	;
	v809 = v801
	goto L188
L228:
	;
	v816 = v790
	v818 = v791
	goto L187
L229:
	;
	goto L230
L230:
	;
	v800 = int32(1)
	v801 = v791 + v800
	v805 = v790 - v800
	if v805 != 0 {
		v790 = v805
		v791 = v801
		v792 = v792 + v800
		goto L226
	} else {
		goto L231
	}
L231:
	;
	goto L227
L232:
	;
	base.MemoryFill(m, v818, int32(0), v816)
	goto L234
L233:
	;
	goto L234
L234:
	;
	goto L186
L235:
	;
	goto L133
L236:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v839 = F_readdir(m, v838)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L7
	} else {
		goto L242
	}
L237:
	;
	if v828 != 0 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v837 = int32(-244)
	goto L236
L239:
	;
	goto L240
L240:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if v832&int32(57344) == int32(32768) {
		goto L235
	} else {
		goto L241
	}
L241:
	;
	v837 = int32(-1)
	goto L236
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v839
	if v839 == int32(0) {
		v863 = v837
		goto L13
	} else {
		goto L243
	}
L243:
	;
	v451 = v839
	goto L132
L244:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 16, 4)))
	F___wrap_free(m, v877)
	mBase = m.M
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 32, 4)))
	F___wrap_free(m, v879)
	mBase = m.M
	F___wrap_free(m, v872)
	mBase = m.M
	v882 = F___wrap_close(m, v876)
	mBase = m.M
	goto L245
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v889 = v863
	goto L4
}
func F_wc_RsaExportKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h
	mBase := m.M
	_ = mBase
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v208 int32
	_ = v208
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v342 int32
	_ = v342
	var v353 int32
	_ = v353
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v538 int32
	_ = v538
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v656 int32
	_ = v656
	var v661 int32
	_ = v661
	var v672 int32
	_ = v672
	var v683 int32
	_ = v683
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v759 int32
	_ = v759
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v815 int32
	_ = v815
	var v821 int32
	_ = v821
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v853 int32
	_ = v853
	var v870 int32
	_ = v870
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v924 int32
	_ = v924
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v950 int32
	_ = v950
	var v956 int32
	_ = v956
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v988 int32
	_ = v988
	var v993 int32
	_ = v993
	var v1004 int32
	_ = v1004
	var v1015 int32
	_ = v1015
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1047 int32
	_ = v1047
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1069 int32
	_ = v1069
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1091 int32
	_ = v1091
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1106 int32
	_ = v1106
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1147 int32
	_ = v1147
	var v1153 int32
	_ = v1153
	var v1165 int32
	_ = v1165
	var v1168 int32
	_ = v1168
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1185 int32
	_ = v1185
	var v1202 int32
	_ = v1202
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1229 int32
	_ = v1229
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1245 int32
	_ = v1245
	var v1250 int32
	_ = v1250
	var v1256 int32
	_ = v1256
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1282 int32
	_ = v1282
	var v1288 int32
	_ = v1288
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1336 int32
	_ = v1336
	var v1347 int32
	_ = v1347
	var v1369 int32
	_ = v1369
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1380 int32
	_ = v1380
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1402 int32
	_ = v1402
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1424 int32
	_ = v1424
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1437 int32
	_ = v1437
	var v1449 int32
	_ = v1449
	var v1452 int32
	_ = v1452
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1468 int32
	_ = v1468
	var v1478 int32
	_ = v1478
	var v1484 int32
	_ = v1484
	var v1496 int32
	_ = v1496
	var v1499 int32
	_ = v1499
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1511 int32
	_ = v1511
	var v1516 int32
	_ = v1516
	var v1533 int32
	_ = v1533
	var v1544 int32
	_ = v1544
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1551 int32
	_ = v1551
	var v1560 int32
	_ = v1560
	var v1564 int32
	_ = v1564
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1576 int32
	_ = v1576
	var v1581 int32
	_ = v1581
	var v1587 int32
	_ = v1587
	var v1597 int32
	_ = v1597
	var v1598 int32
	_ = v1598
	var v1604 int32
	_ = v1604
	var v1606 int32
	_ = v1606
	var v1613 int32
	_ = v1613
	var v1619 int32
	_ = v1619
	var v1633 int32
	_ = v1633
	var v1635 int32
	_ = v1635
	var v1643 int32
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1651 int32
	_ = v1651
	var v1656 int32
	_ = v1656
	var v1667 int32
	_ = v1667
	var v1678 int32
	_ = v1678
	var v1700 int32
	_ = v1700
	var v1706 int32
	_ = v1706
	v13, v13__h = 0x0, 0x0
	v16 = int32(-173)
	v18 = int32(1)
	v20 = int32(2)
	v22 = int32(3)
	v26, v26__h = 0xffff0000ffff, 0xffff0000ffff
	__sv5, __sv5__h = base.Simd_p_i32x4_splat(l0)
	__sv4, __sv4__h = base.Simd_p_i32x4_replace_lane(__sv5, __sv5__h, v18, l1)
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v20, l2)
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v22, l3)
	__sv9, __sv9__h = base.Simd_p_i32x4_splat(l4)
	__sv8, __sv8__h = base.Simd_p_i32x4_replace_lane(__sv9, __sv9__h, v18, l5)
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v20, l6)
	__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v22, l7)
	__sv1, __sv1__h = base.Simd_p_fx384(m, __sv2, __sv2__h, v13, v13__h, v26, v26__h, __sv6, __sv6__h)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		v1706 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v1706
L2:
	;
	if l8 == int32(0) {
		v1706 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l9 == int32(0) {
		v1706 = v16
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l10 == int32(0) {
		v1706 = v16
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v46 = l0 + int32(2060)
	v47 = int32(0)
	if v46 == v47 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v108) < base.Ui32(v107) {
		goto L26
	} else {
		goto L27
	}
L7:
	;
	v107 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
	if v53 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v107 = (v97 + int32(7)) >> (uint(int32(3)) % 32)
	goto L6
L11:
	;
	v97 = v47
	goto L10
L12:
	;
	goto L13
L13:
	;
	v65 = v53<<(uint(int32(2))%32) + v46 + int32(4)
	v67 = v53 << (uint(int32(5)) % 32)
	v68 = v53 + int32(1)
	goto L15
L14:
	;
	if base.Ui32(v69) <= base.Ui32(int32(65535)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v69 != 0 {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v97 = int32(0)
	goto L10
L17:
	;
	v75 = v68 - int32(1)
	if int32(2) <= v75 {
		v65 = v65 - int32(4)
		v67 = v67 - int32(32)
		v68 = v75
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v97 = v67 - base.I32_clz(v69)
	goto L10
L20:
	;
	goto L21
L21:
	;
	if v69 < int32(0) {
		v97 = v67
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v86 = v69
	v87 = v67
	goto L23
L23:
	;
	v89 = int32(1)
	v90 = v87 - v89
	v92 = v86 << (uint(v89) % 32)
	if int32(0) <= v92 {
		v86 = v92
		v87 = v90
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v97 = v90
	goto L10
L25:
	;
	goto L24
L26:
	;
	return int32(-131)
L27:
	;
	goto L28
L28:
	;
	v112 = int32(0)
	v124 = int32(-98)
	if v46 == v112 {
		v353 = v124
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v375 != 0 {
		v1706 = v375
		goto L1
	} else {
		goto L77
	}
L30:
	;
	v375 = v353
	goto L29
L31:
	;
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
	if v127 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if l1 == int32(0) {
		v353 = v124
		goto L30
	} else {
		goto L48
	}
L33:
	;
	v191 = v112
	goto L32
L34:
	;
	goto L35
L35:
	;
	v141 = v127 << (uint(int32(5)) % 32)
	v142 = v127 + int32(1)
	v143 = v127<<(uint(int32(2))%32) + v46 + int32(4)
	goto L37
L36:
	;
	if base.Ui32(v153) <= base.Ui32(int32(65535)) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v153 != 0 {
		goto L36
	} else {
		goto L39
	}
L38:
	;
	v191 = int32(0)
	goto L32
L39:
	;
	v159 = v142 - int32(1)
	if int32(2) <= v159 {
		v141 = v141 - int32(32)
		v142 = v159
		v143 = v143 - int32(4)
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v191 = v141 - base.I32_clz(v153)
	goto L32
L42:
	;
	goto L43
L43:
	;
	if v153 < int32(0) {
		v191 = v141
		goto L32
	} else {
		goto L44
	}
L44:
	;
	v171 = v141
	v174 = v153
	goto L45
L45:
	;
	v183 = int32(1)
	v184 = v171 - v183
	v186 = v174 << (uint(v183) % 32)
	if int32(0) <= v186 {
		v171 = v184
		v174 = v186
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v191 = v184
	goto L32
L47:
	;
	goto L46
L48:
	;
	v208 = (v191 + int32(7)) >> (uint(int32(3)) % 32)
	if v208 < int32(0) {
		v353 = v124
		goto L30
	} else {
		goto L49
	}
L49:
	;
	if v208 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v342 = int32(0)
	if v331 == v342 {
		v353 = v342
		goto L30
	} else {
		goto L76
	}
L51:
	;
	if v208 != 0 {
		v331 = v208
		goto L50
	} else {
		goto L75
	}
L52:
	;
	if v127 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v208-int32(1))), 0, 1))) = uint8(v219)
	v222 = int32(base.Ui32(v219) >> (uint(int32(8)) % 32))
	v223 = int32(2)
	v226 = int32(base.Ui32(v208+v223) >> (uint(v223) % 32))
	if v226 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v318 = int32(-98)
	if v308 != 0 {
		goto L69
	} else {
		goto L70
	}
L55:
	;
	v235 = int32(0)
	v239 = v235
	v241 = v222
	v242 = v219
	v243 = v235
	v245 = int32(-1)
	v246 = l1 - int32(5)
	goto L58
L56:
	;
	v294 = v222
	goto L57
L57:
	;
	v308 = v294
	v310 = v226
	goto L54
L58:
	;
	v251 = v208 + v246
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(3))), 0, 1))) = uint8(v241)
	v256 = int32(base.Ui32(v242) >> (uint(int32(16)) % 32))
	if v239 == v208-int32(2) {
		v308 = v256
		v310 = v243
		goto L54
	} else {
		goto L60
	}
L59:
	;
	v294 = v288
	goto L57
L60:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(2))), 0, 1))) = uint8(v256)
	v262 = int32(base.Ui32(v242) >> (uint(int32(24)) % 32))
	if base.Ui32(v208+v245) < base.Ui32(int32(3)) {
		v308 = v262
		v310 = v243
		goto L54
	} else {
		goto L61
	}
L61:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(1))), 0, 1))) = uint8(v262)
	if v239 == v208-int32(4) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v308 = int32(0)
	v310 = v243
	goto L54
L63:
	;
	goto L64
L64:
	;
	v272 = v243 + int32(1)
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
	if base.Ui32(v273) <= base.Ui32(v272) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v331 = v208 - v239 - int32(4)
	goto L50
L66:
	;
	goto L67
L67:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+(l0+int32(2072)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))) = uint8(v279)
	v281 = int32(4)
	v288 = int32(base.Ui32(v279) >> (uint(int32(8)) % 32))
	if v272 != v226 {
		v239 = v239 + v281
		v241 = v288
		v242 = v279
		v243 = v272
		v245 = v245 - v281
		v246 = v246 - v281
		goto L58
	} else {
		goto L68
	}
L68:
	;
	goto L59
L69:
	;
	v321 = v318
	goto L71
L70:
	;
	v321 = int32(0)
	goto L71
L71:
	;
	v322 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
	if base.Ui32(v310) < base.Ui32(v322-int32(1)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v326 = v318
	goto L74
L73:
	;
	v326 = v321
	goto L74
L74:
	;
	v375 = v326
	goto L29
L75:
	;
	v375 = int32(0)
	goto L29
L76:
	;
	base.MemoryFill(m, l1, int32(0), v331)
	v353 = v342
	goto L30
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v107
	v377 = int32(0)
	if l0 == v377 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v438) < base.Ui32(v437) {
		goto L98
	} else {
		goto L99
	}
L79:
	;
	v437 = int32(0)
	goto L78
L80:
	;
	goto L81
L81:
	;
	v383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v383 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v437 = (v427 + int32(7)) >> (uint(int32(3)) % 32)
	goto L78
L83:
	;
	v427 = v377
	goto L82
L84:
	;
	goto L85
L85:
	;
	v395 = v383<<(uint(int32(2))%32) + l0 + int32(4)
	v397 = v383 << (uint(int32(5)) % 32)
	v398 = v383 + int32(1)
	goto L87
L86:
	;
	if base.Ui32(v399) <= base.Ui32(int32(65535)) {
		goto L91
	} else {
		goto L92
	}
L87:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	if v399 != 0 {
		goto L86
	} else {
		goto L89
	}
L88:
	;
	v427 = int32(0)
	goto L82
L89:
	;
	v405 = v398 - int32(1)
	if int32(2) <= v405 {
		v395 = v395 - int32(4)
		v397 = v397 - int32(32)
		v398 = v405
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	v427 = v397 - base.I32_clz(v399)
	goto L82
L92:
	;
	goto L93
L93:
	;
	if v399 < int32(0) {
		v427 = v397
		goto L82
	} else {
		goto L94
	}
L94:
	;
	v416 = v399
	v417 = v397
	goto L95
L95:
	;
	v419 = int32(1)
	v420 = v417 - v419
	v422 = v416 << (uint(v419) % 32)
	if int32(0) <= v422 {
		v416 = v422
		v417 = v420
		goto L95
	} else {
		goto L97
	}
L96:
	;
	v427 = v420
	goto L82
L97:
	;
	goto L96
L98:
	;
	return int32(-131)
L99:
	;
	goto L100
L100:
	;
	v442 = int32(0)
	v454 = int32(-98)
	if l0 == v442 {
		v683 = v454
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v705 != 0 {
		v1706 = v705
		goto L1
	} else {
		goto L149
	}
L102:
	;
	v705 = v683
	goto L101
L103:
	;
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v457 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	if l3 == int32(0) {
		v683 = v454
		goto L102
	} else {
		goto L120
	}
L105:
	;
	v521 = v442
	goto L104
L106:
	;
	goto L107
L107:
	;
	v471 = v457 << (uint(int32(5)) % 32)
	v472 = v457 + int32(1)
	v473 = v457<<(uint(int32(2))%32) + l0 + int32(4)
	goto L109
L108:
	;
	if base.Ui32(v483) <= base.Ui32(int32(65535)) {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	if v483 != 0 {
		goto L108
	} else {
		goto L111
	}
L110:
	;
	v521 = int32(0)
	goto L104
L111:
	;
	v489 = v472 - int32(1)
	if int32(2) <= v489 {
		v471 = v471 - int32(32)
		v472 = v489
		v473 = v473 - int32(4)
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	v521 = v471 - base.I32_clz(v483)
	goto L104
L114:
	;
	goto L115
L115:
	;
	if v483 < int32(0) {
		v521 = v471
		goto L104
	} else {
		goto L116
	}
L116:
	;
	v501 = v471
	v504 = v483
	goto L117
L117:
	;
	v513 = int32(1)
	v514 = v501 - v513
	v516 = v504 << (uint(v513) % 32)
	if int32(0) <= v516 {
		v501 = v514
		v504 = v516
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v521 = v514
	goto L104
L119:
	;
	goto L118
L120:
	;
	v538 = (v521 + int32(7)) >> (uint(int32(3)) % 32)
	if v538 < int32(0) {
		v683 = v454
		goto L102
	} else {
		goto L121
	}
L121:
	;
	if v538 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v672 = int32(0)
	if v661 == v672 {
		v683 = v672
		goto L102
	} else {
		goto L148
	}
L123:
	;
	if v538 != 0 {
		v661 = v538
		goto L122
	} else {
		goto L147
	}
L124:
	;
	if v457 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v538-int32(1))), 0, 1))) = uint8(v549)
	v552 = int32(base.Ui32(v549) >> (uint(int32(8)) % 32))
	v553 = int32(2)
	v556 = int32(base.Ui32(v538+v553) >> (uint(v553) % 32))
	if v556 != 0 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v648 = int32(-98)
	if v638 != 0 {
		goto L141
	} else {
		goto L142
	}
L127:
	;
	v565 = int32(0)
	v569 = v565
	v571 = v552
	v572 = v549
	v573 = v565
	v575 = int32(-1)
	v576 = l3 - int32(5)
	goto L130
L128:
	;
	v624 = v552
	goto L129
L129:
	;
	v638 = v624
	v640 = v556
	goto L126
L130:
	;
	v581 = v538 + v576
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581+int32(3))), 0, 1))) = uint8(v571)
	v586 = int32(base.Ui32(v572) >> (uint(int32(16)) % 32))
	if v569 == v538-int32(2) {
		v638 = v586
		v640 = v573
		goto L126
	} else {
		goto L132
	}
L131:
	;
	v624 = v618
	goto L129
L132:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581+int32(2))), 0, 1))) = uint8(v586)
	v592 = int32(base.Ui32(v572) >> (uint(int32(24)) % 32))
	if base.Ui32(v538+v575) < base.Ui32(int32(3)) {
		v638 = v592
		v640 = v573
		goto L126
	} else {
		goto L133
	}
L133:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581+int32(1))), 0, 1))) = uint8(v592)
	if v569 == v538-int32(4) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v638 = int32(0)
	v640 = v573
	goto L126
L135:
	;
	goto L136
L136:
	;
	v602 = v573 + int32(1)
	v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v603) <= base.Ui32(v602) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v661 = v538 - v569 - int32(4)
	goto L122
L138:
	;
	goto L139
L139:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+(l0+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))) = uint8(v609)
	v611 = int32(4)
	v618 = int32(base.Ui32(v609) >> (uint(int32(8)) % 32))
	if v602 != v556 {
		v569 = v569 + v611
		v571 = v618
		v572 = v609
		v573 = v602
		v575 = v575 - v611
		v576 = v576 - v611
		goto L130
	} else {
		goto L140
	}
L140:
	;
	goto L131
L141:
	;
	v651 = v648
	goto L143
L142:
	;
	v651 = int32(0)
	goto L143
L143:
	;
	v652 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v640) < base.Ui32(v652-int32(1)) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v656 = v648
	goto L146
L145:
	;
	v656 = v651
	goto L146
L146:
	;
	v705 = v656
	goto L101
L147:
	;
	v705 = int32(0)
	goto L101
L148:
	;
	base.MemoryFill(m, l3, int32(0), v661)
	v683 = v672
	goto L102
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v437
	v708 = l0 + int32(4120)
	v709 = int32(0)
	if v708 == v709 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	if base.Ui32(v770) < base.Ui32(v769) {
		goto L170
	} else {
		goto L171
	}
L151:
	;
	v769 = int32(0)
	goto L150
L152:
	;
	goto L153
L153:
	;
	v715 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 2))))
	if v715 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	v769 = (v759 + int32(7)) >> (uint(int32(3)) % 32)
	goto L150
L155:
	;
	v759 = v709
	goto L154
L156:
	;
	goto L157
L157:
	;
	v727 = v715<<(uint(int32(2))%32) + v708 + int32(4)
	v729 = v715 << (uint(int32(5)) % 32)
	v730 = v715 + int32(1)
	goto L159
L158:
	;
	if base.Ui32(v731) <= base.Ui32(int32(65535)) {
		goto L163
	} else {
		goto L164
	}
L159:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 4)))
	if v731 != 0 {
		goto L158
	} else {
		goto L161
	}
L160:
	;
	v759 = int32(0)
	goto L154
L161:
	;
	v737 = v730 - int32(1)
	if int32(2) <= v737 {
		v727 = v727 - int32(4)
		v729 = v729 - int32(32)
		v730 = v737
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L160
L163:
	;
	v759 = v729 - base.I32_clz(v731)
	goto L154
L164:
	;
	goto L165
L165:
	;
	if v731 < int32(0) {
		v759 = v729
		goto L154
	} else {
		goto L166
	}
L166:
	;
	v748 = v731
	v749 = v729
	goto L167
L167:
	;
	v751 = int32(1)
	v752 = v749 - v751
	v754 = v748 << (uint(v751) % 32)
	if int32(0) <= v754 {
		v748 = v754
		v749 = v752
		goto L167
	} else {
		goto L169
	}
L168:
	;
	v759 = v752
	goto L154
L169:
	;
	goto L168
L170:
	;
	return int32(-131)
L171:
	;
	goto L172
L172:
	;
	v774 = int32(0)
	v786 = int32(-98)
	if v708 == v774 {
		v1015 = v786
		goto L174
	} else {
		goto L175
	}
L173:
	;
	if v1037 != 0 {
		v1706 = v1037
		goto L1
	} else {
		goto L221
	}
L174:
	;
	v1037 = v1015
	goto L173
L175:
	;
	v789 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 2))))
	if v789 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if l5 == int32(0) {
		v1015 = v786
		goto L174
	} else {
		goto L192
	}
L177:
	;
	v853 = v774
	goto L176
L178:
	;
	goto L179
L179:
	;
	v803 = v789 << (uint(int32(5)) % 32)
	v804 = v789 + int32(1)
	v805 = v789<<(uint(int32(2))%32) + v708 + int32(4)
	goto L181
L180:
	;
	if base.Ui32(v815) <= base.Ui32(int32(65535)) {
		goto L185
	} else {
		goto L186
	}
L181:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	if v815 != 0 {
		goto L180
	} else {
		goto L183
	}
L182:
	;
	v853 = int32(0)
	goto L176
L183:
	;
	v821 = v804 - int32(1)
	if int32(2) <= v821 {
		v803 = v803 - int32(32)
		v804 = v821
		v805 = v805 - int32(4)
		goto L181
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	v853 = v803 - base.I32_clz(v815)
	goto L176
L186:
	;
	goto L187
L187:
	;
	if v815 < int32(0) {
		v853 = v803
		goto L176
	} else {
		goto L188
	}
L188:
	;
	v833 = v803
	v836 = v815
	goto L189
L189:
	;
	v845 = int32(1)
	v846 = v833 - v845
	v848 = v836 << (uint(v845) % 32)
	if int32(0) <= v848 {
		v833 = v846
		v836 = v848
		goto L189
	} else {
		goto L191
	}
L190:
	;
	v853 = v846
	goto L176
L191:
	;
	goto L190
L192:
	;
	v870 = (v853 + int32(7)) >> (uint(int32(3)) % 32)
	if v870 < int32(0) {
		v1015 = v786
		goto L174
	} else {
		goto L193
	}
L193:
	;
	if v870 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v1004 = int32(0)
	if v993 == v1004 {
		v1015 = v1004
		goto L174
	} else {
		goto L220
	}
L195:
	;
	if v870 != 0 {
		v993 = v870
		goto L194
	} else {
		goto L219
	}
L196:
	;
	if v789 == int32(0) {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v870-int32(1))), 0, 1))) = uint8(v881)
	v884 = int32(base.Ui32(v881) >> (uint(int32(8)) % 32))
	v885 = int32(2)
	v888 = int32(base.Ui32(v870+v885) >> (uint(v885) % 32))
	if v888 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	v980 = int32(-98)
	if v970 != 0 {
		goto L213
	} else {
		goto L214
	}
L199:
	;
	v897 = int32(0)
	v901 = v897
	v903 = v884
	v904 = v881
	v905 = v897
	v907 = int32(-1)
	v908 = l5 - int32(5)
	goto L202
L200:
	;
	v956 = v884
	goto L201
L201:
	;
	v970 = v956
	v972 = v888
	goto L198
L202:
	;
	v913 = v870 + v908
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913+int32(3))), 0, 1))) = uint8(v903)
	v918 = int32(base.Ui32(v904) >> (uint(int32(16)) % 32))
	if v901 == v870-int32(2) {
		v970 = v918
		v972 = v905
		goto L198
	} else {
		goto L204
	}
L203:
	;
	v956 = v950
	goto L201
L204:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913+int32(2))), 0, 1))) = uint8(v918)
	v924 = int32(base.Ui32(v904) >> (uint(int32(24)) % 32))
	if base.Ui32(v870+v907) < base.Ui32(int32(3)) {
		v970 = v924
		v972 = v905
		goto L198
	} else {
		goto L205
	}
L205:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913+int32(1))), 0, 1))) = uint8(v924)
	if v901 == v870-int32(4) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v970 = int32(0)
	v972 = v905
	goto L198
L207:
	;
	goto L208
L208:
	;
	v934 = v905 + int32(1)
	v935 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 2))))
	if base.Ui32(v935) <= base.Ui32(v934) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v993 = v870 - v901 - int32(4)
	goto L194
L210:
	;
	goto L211
L211:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901+(l0+int32(4132)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 0, 1))) = uint8(v941)
	v943 = int32(4)
	v950 = int32(base.Ui32(v941) >> (uint(int32(8)) % 32))
	if v934 != v888 {
		v901 = v901 + v943
		v903 = v950
		v904 = v941
		v905 = v934
		v907 = v907 - v943
		v908 = v908 - v943
		goto L202
	} else {
		goto L212
	}
L212:
	;
	goto L203
L213:
	;
	v983 = v980
	goto L215
L214:
	;
	v983 = int32(0)
	goto L215
L215:
	;
	v984 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 2))))
	if base.Ui32(v972) < base.Ui32(v984-int32(1)) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v988 = v980
	goto L218
L217:
	;
	v988 = v983
	goto L218
L218:
	;
	v1037 = v988
	goto L173
L219:
	;
	v1037 = int32(0)
	goto L173
L220:
	;
	base.MemoryFill(m, l5, int32(0), v993)
	v1015 = v1004
	goto L174
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v769
	v1040 = l0 + int32(6180)
	v1041 = int32(0)
	if v1040 == v1041 {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
	if base.Ui32(v1102) < base.Ui32(v1101) {
		goto L242
	} else {
		goto L243
	}
L223:
	;
	v1101 = int32(0)
	goto L222
L224:
	;
	goto L225
L225:
	;
	v1047 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 2))))
	if v1047 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	v1101 = (v1091 + int32(7)) >> (uint(int32(3)) % 32)
	goto L222
L227:
	;
	v1091 = v1041
	goto L226
L228:
	;
	goto L229
L229:
	;
	v1059 = v1047<<(uint(int32(2))%32) + v1040 + int32(4)
	v1061 = v1047 << (uint(int32(5)) % 32)
	v1062 = v1047 + int32(1)
	goto L231
L230:
	;
	if base.Ui32(v1063) <= base.Ui32(int32(65535)) {
		goto L235
	} else {
		goto L236
	}
L231:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4)))
	if v1063 != 0 {
		goto L230
	} else {
		goto L233
	}
L232:
	;
	v1091 = int32(0)
	goto L226
L233:
	;
	v1069 = v1062 - int32(1)
	if int32(2) <= v1069 {
		v1059 = v1059 - int32(4)
		v1061 = v1061 - int32(32)
		v1062 = v1069
		goto L231
	} else {
		goto L234
	}
L234:
	;
	goto L232
L235:
	;
	v1091 = v1061 - base.I32_clz(v1063)
	goto L226
L236:
	;
	goto L237
L237:
	;
	if v1063 < int32(0) {
		v1091 = v1061
		goto L226
	} else {
		goto L238
	}
L238:
	;
	v1080 = v1063
	v1081 = v1061
	goto L239
L239:
	;
	v1083 = int32(1)
	v1084 = v1081 - v1083
	v1086 = v1080 << (uint(v1083) % 32)
	if int32(0) <= v1086 {
		v1080 = v1086
		v1081 = v1084
		goto L239
	} else {
		goto L241
	}
L240:
	;
	v1091 = v1084
	goto L226
L241:
	;
	goto L240
L242:
	;
	return int32(-131)
L243:
	;
	goto L244
L244:
	;
	v1106 = int32(0)
	v1118 = int32(-98)
	if v1040 == v1106 {
		v1347 = v1118
		goto L246
	} else {
		goto L247
	}
L245:
	;
	if v1369 != 0 {
		v1706 = v1369
		goto L1
	} else {
		goto L293
	}
L246:
	;
	v1369 = v1347
	goto L245
L247:
	;
	v1121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 2))))
	if v1121 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	if l7 == int32(0) {
		v1347 = v1118
		goto L246
	} else {
		goto L264
	}
L249:
	;
	v1185 = v1106
	goto L248
L250:
	;
	goto L251
L251:
	;
	v1135 = v1121 << (uint(int32(5)) % 32)
	v1136 = v1121 + int32(1)
	v1137 = v1121<<(uint(int32(2))%32) + v1040 + int32(4)
	goto L253
L252:
	;
	if base.Ui32(v1147) <= base.Ui32(int32(65535)) {
		goto L257
	} else {
		goto L258
	}
L253:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 0, 4)))
	if v1147 != 0 {
		goto L252
	} else {
		goto L255
	}
L254:
	;
	v1185 = int32(0)
	goto L248
L255:
	;
	v1153 = v1136 - int32(1)
	if int32(2) <= v1153 {
		v1135 = v1135 - int32(32)
		v1136 = v1153
		v1137 = v1137 - int32(4)
		goto L253
	} else {
		goto L256
	}
L256:
	;
	goto L254
L257:
	;
	v1185 = v1135 - base.I32_clz(v1147)
	goto L248
L258:
	;
	goto L259
L259:
	;
	if v1147 < int32(0) {
		v1185 = v1135
		goto L248
	} else {
		goto L260
	}
L260:
	;
	v1165 = v1135
	v1168 = v1147
	goto L261
L261:
	;
	v1177 = int32(1)
	v1178 = v1165 - v1177
	v1180 = v1168 << (uint(v1177) % 32)
	if int32(0) <= v1180 {
		v1165 = v1178
		v1168 = v1180
		goto L261
	} else {
		goto L263
	}
L262:
	;
	v1185 = v1178
	goto L248
L263:
	;
	goto L262
L264:
	;
	v1202 = (v1185 + int32(7)) >> (uint(int32(3)) % 32)
	if v1202 < int32(0) {
		v1347 = v1118
		goto L246
	} else {
		goto L265
	}
L265:
	;
	if v1202 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	v1336 = int32(0)
	if v1325 == v1336 {
		v1347 = v1336
		goto L246
	} else {
		goto L292
	}
L267:
	;
	if v1202 != 0 {
		v1325 = v1202
		goto L266
	} else {
		goto L291
	}
L268:
	;
	if v1121 == int32(0) {
		goto L267
	} else {
		goto L269
	}
L269:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v1202-int32(1))), 0, 1))) = uint8(v1213)
	v1216 = int32(base.Ui32(v1213) >> (uint(int32(8)) % 32))
	v1217 = int32(2)
	v1220 = int32(base.Ui32(v1202+v1217) >> (uint(v1217) % 32))
	if v1220 != 0 {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	v1312 = int32(-98)
	if v1302 != 0 {
		goto L285
	} else {
		goto L286
	}
L271:
	;
	v1229 = int32(0)
	v1233 = v1229
	v1235 = v1216
	v1236 = v1213
	v1237 = v1229
	v1239 = int32(-1)
	v1240 = l7 - int32(5)
	goto L274
L272:
	;
	v1288 = v1216
	goto L273
L273:
	;
	v1302 = v1288
	v1304 = v1220
	goto L270
L274:
	;
	v1245 = v1202 + v1240
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245+int32(3))), 0, 1))) = uint8(v1235)
	v1250 = int32(base.Ui32(v1236) >> (uint(int32(16)) % 32))
	if v1233 == v1202-int32(2) {
		v1302 = v1250
		v1304 = v1237
		goto L270
	} else {
		goto L276
	}
L275:
	;
	v1288 = v1282
	goto L273
L276:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245+int32(2))), 0, 1))) = uint8(v1250)
	v1256 = int32(base.Ui32(v1236) >> (uint(int32(24)) % 32))
	if base.Ui32(v1202+v1239) < base.Ui32(int32(3)) {
		v1302 = v1256
		v1304 = v1237
		goto L270
	} else {
		goto L277
	}
L277:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245+int32(1))), 0, 1))) = uint8(v1256)
	if v1233 == v1202-int32(4) {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v1302 = int32(0)
	v1304 = v1237
	goto L270
L279:
	;
	goto L280
L280:
	;
	v1266 = v1237 + int32(1)
	v1267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 2))))
	if base.Ui32(v1267) <= base.Ui32(v1266) {
		goto L281
	} else {
		goto L282
	}
L281:
	;
	v1325 = v1202 - v1233 - int32(4)
	goto L266
L282:
	;
	goto L283
L283:
	;
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233+(l0+int32(6192)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 0, 1))) = uint8(v1273)
	v1275 = int32(4)
	v1282 = int32(base.Ui32(v1273) >> (uint(int32(8)) % 32))
	if v1266 != v1220 {
		v1233 = v1233 + v1275
		v1235 = v1282
		v1236 = v1273
		v1237 = v1266
		v1239 = v1239 - v1275
		v1240 = v1240 - v1275
		goto L274
	} else {
		goto L284
	}
L284:
	;
	goto L275
L285:
	;
	v1315 = v1312
	goto L287
L286:
	;
	v1315 = int32(0)
	goto L287
L287:
	;
	v1316 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 2))))
	if base.Ui32(v1304) < base.Ui32(v1316-int32(1)) {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1320 = v1312
	goto L290
L289:
	;
	v1320 = v1315
	goto L290
L290:
	;
	v1369 = v1320
	goto L245
L291:
	;
	v1369 = int32(0)
	goto L245
L292:
	;
	base.MemoryFill(m, l7, int32(0), v1325)
	v1347 = v1336
	goto L246
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v1101
	v1373 = l0 + int32(8240)
	v1374 = int32(0)
	if v1373 == v1374 {
		goto L295
	} else {
		goto L296
	}
L294:
	;
	v1435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4)))
	if base.Ui32(v1435) < base.Ui32(v1434) {
		v1706 = int32(-131)
		goto L1
	} else {
		goto L314
	}
L295:
	;
	v1434 = int32(0)
	goto L294
L296:
	;
	goto L297
L297:
	;
	v1380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 0, 2))))
	if v1380 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	v1434 = (v1424 + int32(7)) >> (uint(int32(3)) % 32)
	goto L294
L299:
	;
	v1424 = v1374
	goto L298
L300:
	;
	goto L301
L301:
	;
	v1392 = v1380<<(uint(int32(2))%32) + v1373 + int32(4)
	v1394 = v1380 << (uint(int32(5)) % 32)
	v1395 = v1380 + int32(1)
	goto L303
L302:
	;
	if base.Ui32(v1396) <= base.Ui32(int32(65535)) {
		goto L307
	} else {
		goto L308
	}
L303:
	;
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4)))
	if v1396 != 0 {
		goto L302
	} else {
		goto L305
	}
L304:
	;
	v1424 = int32(0)
	goto L298
L305:
	;
	v1402 = v1395 - int32(1)
	if int32(2) <= v1402 {
		v1392 = v1392 - int32(4)
		v1394 = v1394 - int32(32)
		v1395 = v1402
		goto L303
	} else {
		goto L306
	}
L306:
	;
	goto L304
L307:
	;
	v1424 = v1394 - base.I32_clz(v1396)
	goto L298
L308:
	;
	goto L309
L309:
	;
	if v1396 < int32(0) {
		v1424 = v1394
		goto L298
	} else {
		goto L310
	}
L310:
	;
	v1413 = v1396
	v1414 = v1394
	goto L311
L311:
	;
	v1416 = int32(1)
	v1417 = v1414 - v1416
	v1419 = v1413 << (uint(v1416) % 32)
	if int32(0) <= v1419 {
		v1413 = v1419
		v1414 = v1417
		goto L311
	} else {
		goto L313
	}
L312:
	;
	v1424 = v1417
	goto L298
L313:
	;
	goto L312
L314:
	;
	v1437 = int32(0)
	v1449 = int32(-98)
	if v1373 == v1437 {
		v1678 = v1449
		goto L316
	} else {
		goto L317
	}
L315:
	;
	if v1700 != 0 {
		v1706 = v1700
		goto L1
	} else {
		goto L363
	}
L316:
	;
	v1700 = v1678
	goto L315
L317:
	;
	v1452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 0, 2))))
	if v1452 == int32(0) {
		goto L319
	} else {
		goto L320
	}
L318:
	;
	if l9 == int32(0) {
		v1678 = v1449
		goto L316
	} else {
		goto L334
	}
L319:
	;
	v1516 = v1437
	goto L318
L320:
	;
	goto L321
L321:
	;
	v1466 = v1452 << (uint(int32(5)) % 32)
	v1467 = v1452 + int32(1)
	v1468 = v1452<<(uint(int32(2))%32) + v1373 + int32(4)
	goto L323
L322:
	;
	if base.Ui32(v1478) <= base.Ui32(int32(65535)) {
		goto L327
	} else {
		goto L328
	}
L323:
	;
	v1478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1468)), 0, 4)))
	if v1478 != 0 {
		goto L322
	} else {
		goto L325
	}
L324:
	;
	v1516 = int32(0)
	goto L318
L325:
	;
	v1484 = v1467 - int32(1)
	if int32(2) <= v1484 {
		v1466 = v1466 - int32(32)
		v1467 = v1484
		v1468 = v1468 - int32(4)
		goto L323
	} else {
		goto L326
	}
L326:
	;
	goto L324
L327:
	;
	v1516 = v1466 - base.I32_clz(v1478)
	goto L318
L328:
	;
	goto L329
L329:
	;
	if v1478 < int32(0) {
		v1516 = v1466
		goto L318
	} else {
		goto L330
	}
L330:
	;
	v1496 = v1466
	v1499 = v1478
	goto L331
L331:
	;
	v1508 = int32(1)
	v1509 = v1496 - v1508
	v1511 = v1499 << (uint(v1508) % 32)
	if int32(0) <= v1511 {
		v1496 = v1509
		v1499 = v1511
		goto L331
	} else {
		goto L333
	}
L332:
	;
	v1516 = v1509
	goto L318
L333:
	;
	goto L332
L334:
	;
	v1533 = (v1516 + int32(7)) >> (uint(int32(3)) % 32)
	if v1533 < int32(0) {
		v1678 = v1449
		goto L316
	} else {
		goto L335
	}
L335:
	;
	if v1533 == int32(0) {
		goto L337
	} else {
		goto L338
	}
L336:
	;
	v1667 = int32(0)
	if v1656 == v1667 {
		v1678 = v1667
		goto L316
	} else {
		goto L362
	}
L337:
	;
	if v1533 != 0 {
		v1656 = v1533
		goto L336
	} else {
		goto L361
	}
L338:
	;
	if v1452 == int32(0) {
		goto L337
	} else {
		goto L339
	}
L339:
	;
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9+v1533-int32(1))), 0, 1))) = uint8(v1544)
	v1547 = int32(base.Ui32(v1544) >> (uint(int32(8)) % 32))
	v1548 = int32(2)
	v1551 = int32(base.Ui32(v1533+v1548) >> (uint(v1548) % 32))
	if v1551 != 0 {
		goto L341
	} else {
		goto L342
	}
L340:
	;
	v1643 = int32(-98)
	if v1633 != 0 {
		goto L355
	} else {
		goto L356
	}
L341:
	;
	v1560 = int32(0)
	v1564 = v1560
	v1566 = v1547
	v1567 = v1544
	v1568 = v1560
	v1570 = int32(-1)
	v1571 = l9 - int32(5)
	goto L344
L342:
	;
	v1619 = v1547
	goto L343
L343:
	;
	v1633 = v1619
	v1635 = v1551
	goto L340
L344:
	;
	v1576 = v1533 + v1571
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576+int32(3))), 0, 1))) = uint8(v1566)
	v1581 = int32(base.Ui32(v1567) >> (uint(int32(16)) % 32))
	if v1564 == v1533-int32(2) {
		v1633 = v1581
		v1635 = v1568
		goto L340
	} else {
		goto L346
	}
L345:
	;
	v1619 = v1613
	goto L343
L346:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576+int32(2))), 0, 1))) = uint8(v1581)
	v1587 = int32(base.Ui32(v1567) >> (uint(int32(24)) % 32))
	if base.Ui32(v1533+v1570) < base.Ui32(int32(3)) {
		v1633 = v1587
		v1635 = v1568
		goto L340
	} else {
		goto L347
	}
L347:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576+int32(1))), 0, 1))) = uint8(v1587)
	if v1564 == v1533-int32(4) {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1633 = int32(0)
	v1635 = v1568
	goto L340
L349:
	;
	goto L350
L350:
	;
	v1597 = v1568 + int32(1)
	v1598 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 0, 2))))
	if base.Ui32(v1598) <= base.Ui32(v1597) {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	v1656 = v1533 - v1564 - int32(4)
	goto L336
L352:
	;
	goto L353
L353:
	;
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564+(l0+int32(8252)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576)), 0, 1))) = uint8(v1604)
	v1606 = int32(4)
	v1613 = int32(base.Ui32(v1604) >> (uint(int32(8)) % 32))
	if v1597 != v1551 {
		v1564 = v1564 + v1606
		v1566 = v1613
		v1567 = v1604
		v1568 = v1597
		v1570 = v1570 - v1606
		v1571 = v1571 - v1606
		goto L344
	} else {
		goto L354
	}
L354:
	;
	goto L345
L355:
	;
	v1646 = v1643
	goto L357
L356:
	;
	v1646 = int32(0)
	goto L357
L357:
	;
	v1647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 0, 2))))
	if base.Ui32(v1635) < base.Ui32(v1647-int32(1)) {
		goto L358
	} else {
		goto L359
	}
L358:
	;
	v1651 = v1643
	goto L360
L359:
	;
	v1651 = v1646
	goto L360
L360:
	;
	v1700 = v1651
	goto L315
L361:
	;
	v1700 = int32(0)
	goto L315
L362:
	;
	base.MemoryFill(m, l9, int32(0), v1656)
	v1678 = v1667
	goto L316
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = v1434
	v1706 = int32(0)
	goto L1
}
func F_wc_RsaFlattenPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v316 int32
	_ = v316
	var v327 int32
	_ = v327
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v511 int32
	_ = v511
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v591 int32
	_ = v591
	var v597 int32
	_ = v597
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v645 int32
	_ = v645
	var v656 int32
	_ = v656
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	v9 = int32(-173)
	if l0 == int32(0) {
		v682 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v682
L2:
	;
	if l1 == int32(0) {
		v682 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v682 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v682 = v9
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l4 == int32(0) {
		v682 = v9
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v22 = l0 + int32(2060)
	v23 = int32(0)
	if v22 == v23 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v84) < base.Ui32(v83) {
		v682 = int32(-131)
		goto L1
	} else {
		goto L27
	}
L8:
	;
	v83 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))))
	if v29 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v83 = (v73 + int32(7)) >> (uint(int32(3)) % 32)
	goto L7
L12:
	;
	v73 = v23
	goto L11
L13:
	;
	goto L14
L14:
	;
	v41 = v29<<(uint(int32(2))%32) + v22 + int32(4)
	v43 = v29 << (uint(int32(5)) % 32)
	v44 = v29 + int32(1)
	goto L16
L15:
	;
	if base.Ui32(v45) <= base.Ui32(int32(65535)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v45 != 0 {
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v73 = int32(0)
	goto L11
L18:
	;
	v51 = v44 - int32(1)
	if int32(2) <= v51 {
		v41 = v41 - int32(4)
		v43 = v43 - int32(32)
		v44 = v51
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v73 = v43 - base.I32_clz(v45)
	goto L11
L21:
	;
	goto L22
L22:
	;
	if v45 < int32(0) {
		v73 = v43
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v62 = v45
	v63 = v43
	goto L24
L24:
	;
	v65 = int32(1)
	v66 = v63 - v65
	v68 = v62 << (uint(v65) % 32)
	if int32(0) <= v68 {
		v62 = v68
		v63 = v66
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v73 = v66
	goto L11
L26:
	;
	goto L25
L27:
	;
	v86 = int32(0)
	v98 = int32(-98)
	if v22 == v86 {
		v327 = v98
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v349 != 0 {
		v682 = v349
		goto L1
	} else {
		goto L76
	}
L29:
	;
	v349 = v327
	goto L28
L30:
	;
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))))
	if v101 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if l1 == int32(0) {
		v327 = v98
		goto L29
	} else {
		goto L47
	}
L32:
	;
	v165 = v86
	goto L31
L33:
	;
	goto L34
L34:
	;
	v115 = v101 << (uint(int32(5)) % 32)
	v116 = v101 + int32(1)
	v117 = v101<<(uint(int32(2))%32) + v22 + int32(4)
	goto L36
L35:
	;
	if base.Ui32(v127) <= base.Ui32(int32(65535)) {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v127 != 0 {
		goto L35
	} else {
		goto L38
	}
L37:
	;
	v165 = int32(0)
	goto L31
L38:
	;
	v133 = v116 - int32(1)
	if int32(2) <= v133 {
		v115 = v115 - int32(32)
		v116 = v133
		v117 = v117 - int32(4)
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v165 = v115 - base.I32_clz(v127)
	goto L31
L41:
	;
	goto L42
L42:
	;
	if v127 < int32(0) {
		v165 = v115
		goto L31
	} else {
		goto L43
	}
L43:
	;
	v145 = v115
	v148 = v127
	goto L44
L44:
	;
	v157 = int32(1)
	v158 = v145 - v157
	v160 = v148 << (uint(v157) % 32)
	if int32(0) <= v160 {
		v145 = v158
		v148 = v160
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v165 = v158
	goto L31
L46:
	;
	goto L45
L47:
	;
	v182 = (v165 + int32(7)) >> (uint(int32(3)) % 32)
	if v182 < int32(0) {
		v327 = v98
		goto L29
	} else {
		goto L48
	}
L48:
	;
	if v182 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v316 = int32(0)
	if v305 == v316 {
		v327 = v316
		goto L29
	} else {
		goto L75
	}
L50:
	;
	if v182 != 0 {
		v305 = v182
		goto L49
	} else {
		goto L74
	}
L51:
	;
	if v101 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v182-int32(1))), 0, 1))) = uint8(v193)
	v196 = int32(base.Ui32(v193) >> (uint(int32(8)) % 32))
	v197 = int32(2)
	v200 = int32(base.Ui32(v182+v197) >> (uint(v197) % 32))
	if v200 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v292 = int32(-98)
	if v282 != 0 {
		goto L68
	} else {
		goto L69
	}
L54:
	;
	v209 = int32(0)
	v213 = v209
	v215 = v196
	v216 = v193
	v217 = v209
	v219 = int32(-1)
	v220 = l1 - int32(5)
	goto L57
L55:
	;
	v268 = v196
	goto L56
L56:
	;
	v282 = v268
	v284 = v200
	goto L53
L57:
	;
	v225 = v182 + v220
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(3))), 0, 1))) = uint8(v215)
	v230 = int32(base.Ui32(v216) >> (uint(int32(16)) % 32))
	if v213 == v182-int32(2) {
		v282 = v230
		v284 = v217
		goto L53
	} else {
		goto L59
	}
L58:
	;
	v268 = v262
	goto L56
L59:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(2))), 0, 1))) = uint8(v230)
	v236 = int32(base.Ui32(v216) >> (uint(int32(24)) % 32))
	if base.Ui32(v182+v219) < base.Ui32(int32(3)) {
		v282 = v236
		v284 = v217
		goto L53
	} else {
		goto L60
	}
L60:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(1))), 0, 1))) = uint8(v236)
	if v213 == v182-int32(4) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v282 = int32(0)
	v284 = v217
	goto L53
L62:
	;
	goto L63
L63:
	;
	v246 = v217 + int32(1)
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))))
	if base.Ui32(v247) <= base.Ui32(v246) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v305 = v182 - v213 - int32(4)
	goto L49
L65:
	;
	goto L66
L66:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+(l0+int32(2072)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v253)
	v255 = int32(4)
	v262 = int32(base.Ui32(v253) >> (uint(int32(8)) % 32))
	if v246 != v200 {
		v213 = v213 + v255
		v215 = v262
		v216 = v253
		v217 = v246
		v219 = v219 - v255
		v220 = v220 - v255
		goto L57
	} else {
		goto L67
	}
L67:
	;
	goto L58
L68:
	;
	v295 = v292
	goto L70
L69:
	;
	v295 = int32(0)
	goto L70
L70:
	;
	v296 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))))
	if base.Ui32(v284) < base.Ui32(v296-int32(1)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v300 = v292
	goto L73
L72:
	;
	v300 = v295
	goto L73
L73:
	;
	v349 = v300
	goto L28
L74:
	;
	v349 = int32(0)
	goto L28
L75:
	;
	base.MemoryFill(m, l1, int32(0), v305)
	v327 = v316
	goto L29
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
	v352 = int32(0)
	if l0 == v352 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v413) < base.Ui32(v412) {
		v682 = int32(-131)
		goto L1
	} else {
		goto L97
	}
L78:
	;
	v412 = int32(0)
	goto L77
L79:
	;
	goto L80
L80:
	;
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v358 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v412 = (v402 + int32(7)) >> (uint(int32(3)) % 32)
	goto L77
L82:
	;
	v402 = v352
	goto L81
L83:
	;
	goto L84
L84:
	;
	v370 = v358<<(uint(int32(2))%32) + l0 + int32(4)
	v372 = v358 << (uint(int32(5)) % 32)
	v373 = v358 + int32(1)
	goto L86
L85:
	;
	if base.Ui32(v374) <= base.Ui32(int32(65535)) {
		goto L90
	} else {
		goto L91
	}
L86:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	if v374 != 0 {
		goto L85
	} else {
		goto L88
	}
L87:
	;
	v402 = int32(0)
	goto L81
L88:
	;
	v380 = v373 - int32(1)
	if int32(2) <= v380 {
		v370 = v370 - int32(4)
		v372 = v372 - int32(32)
		v373 = v380
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v402 = v372 - base.I32_clz(v374)
	goto L81
L91:
	;
	goto L92
L92:
	;
	if v374 < int32(0) {
		v402 = v372
		goto L81
	} else {
		goto L93
	}
L93:
	;
	v391 = v374
	v392 = v372
	goto L94
L94:
	;
	v394 = int32(1)
	v395 = v392 - v394
	v397 = v391 << (uint(v394) % 32)
	if int32(0) <= v397 {
		v391 = v397
		v392 = v395
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v402 = v395
	goto L81
L96:
	;
	goto L95
L97:
	;
	v415 = int32(0)
	v427 = int32(-98)
	if l0 == v415 {
		v656 = v427
		goto L99
	} else {
		goto L100
	}
L98:
	;
	if v678 != 0 {
		v682 = v678
		goto L1
	} else {
		goto L146
	}
L99:
	;
	v678 = v656
	goto L98
L100:
	;
	v430 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v430 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if l3 == int32(0) {
		v656 = v427
		goto L99
	} else {
		goto L117
	}
L102:
	;
	v494 = v415
	goto L101
L103:
	;
	goto L104
L104:
	;
	v444 = v430 << (uint(int32(5)) % 32)
	v445 = v430 + int32(1)
	v446 = v430<<(uint(int32(2))%32) + l0 + int32(4)
	goto L106
L105:
	;
	if base.Ui32(v456) <= base.Ui32(int32(65535)) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	if v456 != 0 {
		goto L105
	} else {
		goto L108
	}
L107:
	;
	v494 = int32(0)
	goto L101
L108:
	;
	v462 = v445 - int32(1)
	if int32(2) <= v462 {
		v444 = v444 - int32(32)
		v445 = v462
		v446 = v446 - int32(4)
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v494 = v444 - base.I32_clz(v456)
	goto L101
L111:
	;
	goto L112
L112:
	;
	if v456 < int32(0) {
		v494 = v444
		goto L101
	} else {
		goto L113
	}
L113:
	;
	v474 = v444
	v477 = v456
	goto L114
L114:
	;
	v486 = int32(1)
	v487 = v474 - v486
	v489 = v477 << (uint(v486) % 32)
	if int32(0) <= v489 {
		v474 = v487
		v477 = v489
		goto L114
	} else {
		goto L116
	}
L115:
	;
	v494 = v487
	goto L101
L116:
	;
	goto L115
L117:
	;
	v511 = (v494 + int32(7)) >> (uint(int32(3)) % 32)
	if v511 < int32(0) {
		v656 = v427
		goto L99
	} else {
		goto L118
	}
L118:
	;
	if v511 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v645 = int32(0)
	if v634 == v645 {
		v656 = v645
		goto L99
	} else {
		goto L145
	}
L120:
	;
	if v511 != 0 {
		v634 = v511
		goto L119
	} else {
		goto L144
	}
L121:
	;
	if v430 == int32(0) {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v511-int32(1))), 0, 1))) = uint8(v522)
	v525 = int32(base.Ui32(v522) >> (uint(int32(8)) % 32))
	v526 = int32(2)
	v529 = int32(base.Ui32(v511+v526) >> (uint(v526) % 32))
	if v529 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v621 = int32(-98)
	if v611 != 0 {
		goto L138
	} else {
		goto L139
	}
L124:
	;
	v538 = int32(0)
	v542 = v538
	v544 = v525
	v545 = v522
	v546 = v538
	v548 = int32(-1)
	v549 = l3 - int32(5)
	goto L127
L125:
	;
	v597 = v525
	goto L126
L126:
	;
	v611 = v597
	v613 = v529
	goto L123
L127:
	;
	v554 = v511 + v549
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+int32(3))), 0, 1))) = uint8(v544)
	v559 = int32(base.Ui32(v545) >> (uint(int32(16)) % 32))
	if v542 == v511-int32(2) {
		v611 = v559
		v613 = v546
		goto L123
	} else {
		goto L129
	}
L128:
	;
	v597 = v591
	goto L126
L129:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+int32(2))), 0, 1))) = uint8(v559)
	v565 = int32(base.Ui32(v545) >> (uint(int32(24)) % 32))
	if base.Ui32(v511+v548) < base.Ui32(int32(3)) {
		v611 = v565
		v613 = v546
		goto L123
	} else {
		goto L130
	}
L130:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+int32(1))), 0, 1))) = uint8(v565)
	if v542 == v511-int32(4) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v611 = int32(0)
	v613 = v546
	goto L123
L132:
	;
	goto L133
L133:
	;
	v575 = v546 + int32(1)
	v576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v576) <= base.Ui32(v575) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v634 = v511 - v542 - int32(4)
	goto L119
L135:
	;
	goto L136
L136:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+(l0+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 1))) = uint8(v582)
	v584 = int32(4)
	v591 = int32(base.Ui32(v582) >> (uint(int32(8)) % 32))
	if v575 != v529 {
		v542 = v542 + v584
		v544 = v591
		v545 = v582
		v546 = v575
		v548 = v548 - v584
		v549 = v549 - v584
		goto L127
	} else {
		goto L137
	}
L137:
	;
	goto L128
L138:
	;
	v624 = v621
	goto L140
L139:
	;
	v624 = int32(0)
	goto L140
L140:
	;
	v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v613) < base.Ui32(v625-int32(1)) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v629 = v621
	goto L143
L142:
	;
	v629 = v624
	goto L143
L143:
	;
	v678 = v629
	goto L98
L144:
	;
	v678 = int32(0)
	goto L98
L145:
	;
	base.MemoryFill(m, l3, int32(0), v634)
	v656 = v645
	goto L99
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v412
	v682 = int32(0)
	goto L1
}
func F_wc_RsaFunction(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = F_wc_RsaFunction_ex(m, l0, l1, l2, l3, l4, l5, l6, int32(1))
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_wc_RsaFunction_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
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
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v421 int32
	_ = v421
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v483 int32
	_ = v483
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v506 int32
	_ = v506
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v554 int32
	_ = v554
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v612 int32
	_ = v612
	var v619 int32
	_ = v619
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v642 int32
	_ = v642
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v681 int32
	_ = v681
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v704 int32
	_ = v704
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v726 int32
	_ = v726
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v743 int32
	_ = v743
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v766 int32
	_ = v766
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v788 int32
	_ = v788
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v805 int32
	_ = v805
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v828 int32
	_ = v828
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v867 int32
	_ = v867
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v890 int32
	_ = v890
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v912 int32
	_ = v912
	var v918 int32
	_ = v918
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v938 int32
	_ = v938
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v961 int32
	_ = v961
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v983 int32
	_ = v983
	var v989 int32
	_ = v989
	var v996 int32
	_ = v996
	var v1003 int32
	_ = v1003
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1026 int32
	_ = v1026
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1065 int32
	_ = v1065
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1088 int32
	_ = v1088
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1110 int32
	_ = v1110
	var v1116 int32
	_ = v1116
	var v1120 int32
	_ = v1120
	var v1127 int32
	_ = v1127
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1150 int32
	_ = v1150
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1172 int32
	_ = v1172
	var v1178 int32
	_ = v1178
	var v1182 int32
	_ = v1182
	var v1189 int32
	_ = v1189
	var v1202 int32
	_ = v1202
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1212 int32
	_ = v1212
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1234 int32
	_ = v1234
	var v1240 int32
	_ = v1240
	var v1244 int32
	_ = v1244
	var v1251 int32
	_ = v1251
	var v1264 int32
	_ = v1264
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1274 int32
	_ = v1274
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1296 int32
	_ = v1296
	var v1302 int32
	_ = v1302
	var v1307 int32
	_ = v1307
	var v1310 int32
	_ = v1310
	var v1316 int32
	_ = v1316
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1328 int32
	_ = v1328
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1344 int32
	_ = v1344
	var v1351 int32
	_ = v1351
	var v1359 int32
	_ = v1359
	var v1367 int32
	_ = v1367
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1374 int32
	_ = v1374
	var v1377 int32
	_ = v1377
	var v1382 int32
	_ = v1382
	var v1384 int32
	_ = v1384
	var v1387 int32
	_ = v1387
	var v1395 int32
	_ = v1395
	var v1399 int32
	_ = v1399
	var v1404 int32
	_ = v1404
	var v1410 int32
	_ = v1410
	var v1416 int32
	_ = v1416
	var v1419 int32
	_ = v1419
	var v1429 int32
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1437 int32
	_ = v1437
	var v1450 int32
	_ = v1450
	var v1455 int32
	_ = v1455
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1466 int32
	_ = v1466
	var v1471 int32
	_ = v1471
	var v1475 int32
	_ = v1475
	var v1479 int64
	_ = v1479
	var v1485 int32
	_ = v1485
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1495 int32
	_ = v1495
	var v1503 int32
	_ = v1503
	var v1505 int32
	_ = v1505
	var v1507 int32
	_ = v1507
	var v1509 int32
	_ = v1509
	var v1512 int64
	_ = v1512
	var v1513 int64
	_ = v1513
	var v1515 int64
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1522 int64
	_ = v1522
	var v1528 int32
	_ = v1528
	var v1532 int32
	_ = v1532
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1546 int32
	_ = v1546
	var v1553 int32
	_ = v1553
	var v1563 int32
	_ = v1563
	var v1566 int32
	_ = v1566
	var v1570 int32
	_ = v1570
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1579 int32
	_ = v1579
	var v1581 int32
	_ = v1581
	var v1583 int32
	_ = v1583
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1592 int32
	_ = v1592
	var v1595 int32
	_ = v1595
	var v1597 int32
	_ = v1597
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1610 int32
	_ = v1610
	var v1612 int32
	_ = v1612
	var v1619 int32
	_ = v1619
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1632 int32
	_ = v1632
	var v1634 int32
	_ = v1634
	var v1641 int32
	_ = v1641
	var v1649 int32
	_ = v1649
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1659 int32
	_ = v1659
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1665 int32
	_ = v1665
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1683 int32
	_ = v1683
	var v1686 int32
	_ = v1686
	var v1689 int32
	_ = v1689
	var v1692 int32
	_ = v1692
	var v1695 int32
	_ = v1695
	var v1697 int32
	_ = v1697
	var v1699 int32
	_ = v1699
	var v1708 int32
	_ = v1708
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1712 int32
	_ = v1712
	var v1714 int32
	_ = v1714
	var v1716 int32
	_ = v1716
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1729 int32
	_ = v1729
	var v1731 int32
	_ = v1731
	var v1733 int32
	_ = v1733
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1762 int32
	_ = v1762
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1771 int32
	_ = v1771
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1780 int32
	_ = v1780
	var v1784 int32
	_ = v1784
	var v1787 int32
	_ = v1787
	var v1794 int32
	_ = v1794
	var v1795 int32
	_ = v1795
	var v1799 int32
	_ = v1799
	var v1800 int32
	_ = v1800
	var v1803 int32
	_ = v1803
	var v1806 int32
	_ = v1806
	var v1810 int32
	_ = v1810
	var v1817 int32
	_ = v1817
	var v1819 int32
	_ = v1819
	var v1824 int32
	_ = v1824
	var v1829 int32
	_ = v1829
	var v1834 int32
	_ = v1834
	var v1838 int32
	_ = v1838
	var v1839 int32
	_ = v1839
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1855 int32
	_ = v1855
	var v1857 int32
	_ = v1857
	var v1863 int32
	_ = v1863
	var v1868 int32
	_ = v1868
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1888 int32
	_ = v1888
	var v1894 int32
	_ = v1894
	var v1907 int32
	_ = v1907
	var v1910 int32
	_ = v1910
	var v1912 int32
	_ = v1912
	var v1913 int32
	_ = v1913
	var v1915 int32
	_ = v1915
	var v1921 int32
	_ = v1921
	var v1926 int32
	_ = v1926
	var v1930 int32
	_ = v1930
	var v1936 int32
	_ = v1936
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1944 int32
	_ = v1944
	var v1946 int32
	_ = v1946
	var v1948 int32
	_ = v1948
	var v1951 int32
	_ = v1951
	var v1952 int32
	_ = v1952
	var v1954 int32
	_ = v1954
	var v1955 int32
	_ = v1955
	var v1960 int32
	_ = v1960
	var v1963 int32
	_ = v1963
	var v1964 int32
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1967 int32
	_ = v1967
	var v1968 int32
	_ = v1968
	var v1978 int32
	_ = v1978
	var v1979 int32
	_ = v1979
	var v1984 int32
	_ = v1984
	var v1994 int32
	_ = v1994
	var v2003 int32
	_ = v2003
	var v2010 int32
	_ = v2010
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2023 int32
	_ = v2023
	var v2026 int32
	_ = v2026
	var v2033 int32
	_ = v2033
	var v2034 int32
	_ = v2034
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2042 int32
	_ = v2042
	var v2045 int32
	_ = v2045
	var v2051 int32
	_ = v2051
	var v2058 int32
	_ = v2058
	var v2063 int32
	_ = v2063
	var v2064 int32
	_ = v2064
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2072 int32
	_ = v2072
	var v2075 int32
	_ = v2075
	var v2076 int32
	_ = v2076
	var v2080 int32
	_ = v2080
	var v2086 int32
	_ = v2086
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2095 int32
	_ = v2095
	var v2099 int32
	_ = v2099
	var v2102 int32
	_ = v2102
	var v2109 int32
	_ = v2109
	var v2110 int32
	_ = v2110
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2118 int32
	_ = v2118
	var v2121 int32
	_ = v2121
	var v2125 int32
	_ = v2125
	var v2126 int32
	_ = v2126
	var v2130 int32
	_ = v2130
	var v2135 int32
	_ = v2135
	var v2138 int32
	_ = v2138
	var v2141 int32
	_ = v2141
	var v2144 int32
	_ = v2144
	var v2150 int32
	_ = v2150
	var v2152 int32
	_ = v2152
	var v2153 int32
	_ = v2153
	var v2159 int32
	_ = v2159
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2164 int32
	_ = v2164
	var v2171 int32
	_ = v2171
	var v2174 int32
	_ = v2174
	var v2181 int32
	_ = v2181
	var v2184 int32
	_ = v2184
	var v2191 int32
	_ = v2191
	var v2194 int32
	_ = v2194
	var v2201 int32
	_ = v2201
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2212 int32
	_ = v2212
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2227 int32
	_ = v2227
	var v2231 int32
	_ = v2231
	var v2243 int32
	_ = v2243
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2248 int32
	_ = v2248
	var v2255 int32
	_ = v2255
	var v2258 int32
	_ = v2258
	var v2265 int32
	_ = v2265
	var v2268 int32
	_ = v2268
	var v2275 int32
	_ = v2275
	var v2278 int32
	_ = v2278
	var v2285 int32
	_ = v2285
	var v2291 int32
	_ = v2291
	var v2292 int32
	_ = v2292
	var v2296 int32
	_ = v2296
	var v2302 int32
	_ = v2302
	var v2303 int32
	_ = v2303
	var v2311 int32
	_ = v2311
	var v2315 int32
	_ = v2315
	var v2334 int32
	_ = v2334
	var v2335 int32
	_ = v2335
	var v2343 int32
	_ = v2343
	var v2345 int32
	_ = v2345
	var v2346 int32
	_ = v2346
	var v2353 int32
	_ = v2353
	var v2363 int32
	_ = v2363
	var v2364 int32
	_ = v2364
	var v2365 int32
	_ = v2365
	var v2371 int32
	_ = v2371
	var v2372 int32
	_ = v2372
	var v2375 int32
	_ = v2375
	var v2378 int32
	_ = v2378
	var v2379 int32
	_ = v2379
	var v2387 int32
	_ = v2387
	var v2395 int32
	_ = v2395
	var v2403 int32
	_ = v2403
	var v2409 int32
	_ = v2409
	var v2411 int32
	_ = v2411
	var v2412 int32
	_ = v2412
	var v2417 int32
	_ = v2417
	var v2420 int32
	_ = v2420
	var v2428 int32
	_ = v2428
	var v2435 int32
	_ = v2435
	var v2439 int32
	_ = v2439
	var v2445 int32
	_ = v2445
	var v2447 int32
	_ = v2447
	var v2448 int32
	_ = v2448
	var v2450 int32
	_ = v2450
	var v2457 int32
	_ = v2457
	var v2460 int32
	_ = v2460
	var v2467 int32
	_ = v2467
	var v2470 int32
	_ = v2470
	var v2477 int32
	_ = v2477
	var v2480 int32
	_ = v2480
	var v2487 int32
	_ = v2487
	var v2493 int32
	_ = v2493
	var v2494 int32
	_ = v2494
	var v2498 int32
	_ = v2498
	var v2504 int32
	_ = v2504
	var v2505 int32
	_ = v2505
	var v2513 int32
	_ = v2513
	var v2517 int32
	_ = v2517
	var v2531 int32
	_ = v2531
	var v2540 int32
	_ = v2540
	var v2542 int32
	_ = v2542
	var v2545 int32
	_ = v2545
	var v2548 int32
	_ = v2548
	var v2553 int32
	_ = v2553
	var v2558 int32
	_ = v2558
	var v2560 int32
	_ = v2560
	var v2561 int32
	_ = v2561
	var v2563 int32
	_ = v2563
	var v2570 int32
	_ = v2570
	var v2572 int32
	_ = v2572
	var v2573 int32
	_ = v2573
	var v2575 int32
	_ = v2575
	var v2582 int32
	_ = v2582
	var v2584 int32
	_ = v2584
	var v2585 int32
	_ = v2585
	var v2587 int32
	_ = v2587
	var v2594 int32
	_ = v2594
	var v2596 int32
	_ = v2596
	var v2600 int32
	_ = v2600
	var v2602 int32
	_ = v2602
	var v2607 int32
	_ = v2607
	var v2613 int32
	_ = v2613
	var v2614 int32
	_ = v2614
	var v2622 int32
	_ = v2622
	var v2627 int32
	_ = v2627
	var v2628 int32
	_ = v2628
	var v2630 int32
	_ = v2630
	var v2631 int32
	_ = v2631
	var v2634 int32
	_ = v2634
	var v2644 int32
	_ = v2644
	v14 = int32(-173)
	if l3 == int32(0) {
		v2644 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v2644
L2:
	;
	if l2 == int32(0) {
		v2644 = v14
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l1 == int32(0) {
		v2644 = v14
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l0 == int32(0) {
		v2644 = v14
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l5 == int32(0) {
		v2644 = v14
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if l4 == int32(-1) {
		v2644 = v14
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v27 == int32(0) {
		v2644 = v14
		goto L1
	} else {
		goto L8
	}
L8:
	;
	switch l4 - int32(1) {
	case 0:
		goto L11
	default:
		goto L9
	case 2:
		goto L12
	}
L9:
	;
	v89 = int32(0)
	if l5 == v89 {
		goto L37
	} else {
		goto L38
	}
L10:
	;
	v42 = m.G0
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v45 = v43 << (uint(int32(3)) % 32)
	v50 = v42 - (v45+int32(27))&int32(1048560)
	m.G0 = v50
	v53 = v45 + int32(12)
	if v53 != 0 {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16492, 4)))
	if v35 != int32(4) {
		goto L9
	} else {
		goto L14
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16492, 4)))
	if v32 == int32(4) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	goto L10
L15:
	;
	if v85 != 0 {
		v2644 = v85
		goto L1
	} else {
		goto L34
	}
L16:
	;
	base.MemoryFill(m, v50, int32(0), v53)
	goto L18
L17:
	;
	goto L18
L18:
	;
	v57 = int32(1)
	v61 = F_sp_init_size(m, v50, v43<<(uint(v57)%32)|v57)
	mBase = m.M
	if v61 != 0 {
		v85 = int32(-110)
		goto L19
	} else {
		goto L20
	}
L19:
	;
	F_sp_clear(m, v50)
	mBase = m.M
	m.G0 = v42
	goto L15
L20:
	;
	v62 = F_sp_read_unsigned_bin(m, v50, l0, l1)
	mBase = m.M
	if l7 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v77 = F_sp_add_d(m, v50, int32(1), v50)
	mBase = m.M
	if v77 != 0 {
		v85 = int32(-115)
		goto L19
	} else {
		goto L30
	}
L22:
	;
	if v62 == int32(0) {
		goto L21
	} else {
		goto L26
	}
L23:
	;
	if v62 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v65 = int32(1)
	v66 = F_sp_cmp_d(m, v50, v65)
	mBase = m.M
	if v66 == v65 {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v85 = int32(-253)
	goto L19
L26:
	;
	if v62 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v74 = int32(-111)
	goto L29
L28:
	;
	v74 = int32(0)
	goto L29
L29:
	;
	v85 = v74
	goto L19
L30:
	;
	v80 = F_sp_cmp(m, v50, l5)
	mBase = m.M
	if v80 != int32(-1) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v83 = int32(-253)
	goto L33
L32:
	;
	v83 = int32(0)
	goto L33
L33:
	;
	v85 = v83
	goto L19
L34:
	;
	goto L9
L35:
	;
	if int32(0) <= v2531 {
		v2644 = v2531
		goto L1
	} else {
		goto L850
	}
L36:
	;
	if v149 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L37:
	;
	v149 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v95 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v149 = (v139 + int32(7)) >> (uint(int32(3)) % 32)
	goto L36
L41:
	;
	v139 = v89
	goto L40
L42:
	;
	goto L43
L43:
	;
	v107 = v95<<(uint(int32(2))%32) + l5 + int32(4)
	v109 = v95 << (uint(int32(5)) % 32)
	v110 = v95 + int32(1)
	goto L45
L44:
	;
	if base.Ui32(v111) <= base.Ui32(int32(65535)) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v111 != 0 {
		goto L44
	} else {
		goto L47
	}
L46:
	;
	v139 = int32(0)
	goto L40
L47:
	;
	v117 = v110 - int32(1)
	if int32(2) <= v117 {
		v107 = v107 - int32(4)
		v109 = v109 - int32(32)
		v110 = v117
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v139 = v109 - base.I32_clz(v111)
	goto L40
L50:
	;
	goto L51
L51:
	;
	if v111 < int32(0) {
		v139 = v109
		goto L40
	} else {
		goto L52
	}
L52:
	;
	v128 = v111
	v129 = v109
	goto L53
L53:
	;
	v131 = int32(1)
	v132 = v129 - v131
	v134 = v128 << (uint(v131) % 32)
	if int32(0) <= v134 {
		v128 = v134
		v129 = v132
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v139 = v132
	goto L40
L55:
	;
	goto L54
L56:
	;
	v2531 = v149
	goto L35
L57:
	;
	goto L58
L58:
	;
	if base.Ui32(v149) < base.Ui32(l1) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v2531 = int32(-173)
	goto L35
L60:
	;
	goto L61
L61:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v154) < base.Ui32(v149) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v2531 = int32(-131)
	goto L35
L63:
	;
	goto L64
L64:
	;
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v157 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	if l5 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L66:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 1))))
	if v160&int32(1) != 0 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v2531 = int32(-98)
	goto L35
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v149
	v1325 = m.G0
	v1326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v1328 = v1326 << (uint(int32(3)) % 32)
	v1333 = v1325 - (v1328+int32(27))&int32(1048560)
	m.G0 = v1333
	v1336 = v1328 + int32(12)
	if v1336 != 0 {
		goto L484
	} else {
		goto L485
	}
L69:
	;
	if v1316 != int32(-234) {
		v2531 = v1316
		goto L35
	} else {
		goto L483
	}
L70:
	;
	if l5 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L71:
	;
	if v221 != int32(2048) {
		goto L70
	} else {
		goto L92
	}
L72:
	;
	v221 = int32(0)
	goto L71
L73:
	;
	goto L74
L74:
	;
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v170 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v221 = int32(0)
	goto L71
L76:
	;
	goto L77
L77:
	;
	v183 = v170<<(uint(int32(2))%32) + l5 + int32(4)
	v185 = v170 << (uint(int32(5)) % 32)
	v186 = v170 + int32(1)
	goto L79
L78:
	;
	if base.Ui32(v187) <= base.Ui32(int32(65535)) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	if v187 != 0 {
		goto L78
	} else {
		goto L81
	}
L80:
	;
	v221 = int32(0)
	goto L71
L81:
	;
	v193 = v186 - int32(1)
	if int32(2) <= v193 {
		v183 = v183 - int32(4)
		v185 = v185 - int32(32)
		v186 = v193
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	v221 = v185 - base.I32_clz(v187)
	goto L71
L84:
	;
	goto L85
L85:
	;
	if int32(0) <= v187 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v204 = v187
	v205 = v185
	goto L89
L87:
	;
	v215 = v185
	goto L88
L88:
	;
	v221 = v215
	goto L71
L89:
	;
	v207 = int32(1)
	v208 = v205 - v207
	v210 = v204 << (uint(v207) % 32)
	if int32(0) <= v210 {
		v204 = v210
		v205 = v208
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v215 = v208
	goto L88
L91:
	;
	goto L90
L92:
	;
	switch l4 {
	case 0, 1:
		goto L93
	case 2, 3:
		goto L94
	default:
		goto L70
	}
L93:
	;
	v542 = F_sp_RsaPublic_2048(m, l0, l1, l5+int32(2060), l5, l2, l3)
	mBase = m.M
	v1316 = v542
	goto L69
L94:
	;
	if l6 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v2531 = int32(-236)
	goto L35
L96:
	;
	goto L97
L97:
	;
	v228 = l5 + int32(6180)
	if v228 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	if v286 != int32(1024) {
		goto L70
	} else {
		goto L119
	}
L99:
	;
	v286 = int32(0)
	goto L98
L100:
	;
	goto L101
L101:
	;
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 2))))
	if v235 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v286 = int32(0)
	goto L98
L103:
	;
	goto L104
L104:
	;
	v248 = v235<<(uint(int32(2))%32) + v228 + int32(4)
	v250 = v235 << (uint(int32(5)) % 32)
	v251 = v235 + int32(1)
	goto L106
L105:
	;
	if base.Ui32(v252) <= base.Ui32(int32(65535)) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v252 != 0 {
		goto L105
	} else {
		goto L108
	}
L107:
	;
	v286 = int32(0)
	goto L98
L108:
	;
	v258 = v251 - int32(1)
	if int32(2) <= v258 {
		v248 = v248 - int32(4)
		v250 = v250 - int32(32)
		v251 = v258
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v286 = v250 - base.I32_clz(v252)
	goto L98
L111:
	;
	goto L112
L112:
	;
	if int32(0) <= v252 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v269 = v252
	v270 = v250
	goto L116
L114:
	;
	v280 = v250
	goto L115
L115:
	;
	v286 = v280
	goto L98
L116:
	;
	v272 = int32(1)
	v273 = v270 - v272
	v275 = v269 << (uint(v272) % 32)
	if int32(0) <= v275 {
		v269 = v275
		v270 = v273
		goto L116
	} else {
		goto L118
	}
L117:
	;
	v280 = v273
	goto L115
L118:
	;
	goto L117
L119:
	;
	v290 = l5 + int32(8240)
	if v290 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	if v348 != int32(1024) {
		goto L70
	} else {
		goto L141
	}
L121:
	;
	v348 = int32(0)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 2))))
	if v297 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v348 = int32(0)
	goto L120
L125:
	;
	goto L126
L126:
	;
	v310 = v297<<(uint(int32(2))%32) + v290 + int32(4)
	v312 = v297 << (uint(int32(5)) % 32)
	v313 = v297 + int32(1)
	goto L128
L127:
	;
	if base.Ui32(v314) <= base.Ui32(int32(65535)) {
		goto L132
	} else {
		goto L133
	}
L128:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if v314 != 0 {
		goto L127
	} else {
		goto L130
	}
L129:
	;
	v348 = int32(0)
	goto L120
L130:
	;
	v320 = v313 - int32(1)
	if int32(2) <= v320 {
		v310 = v310 - int32(4)
		v312 = v312 - int32(32)
		v313 = v320
		goto L128
	} else {
		goto L131
	}
L131:
	;
	goto L129
L132:
	;
	v348 = v312 - base.I32_clz(v314)
	goto L120
L133:
	;
	goto L134
L134:
	;
	if int32(0) <= v314 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v331 = v314
	v332 = v312
	goto L138
L136:
	;
	v342 = v312
	goto L137
L137:
	;
	v348 = v342
	goto L120
L138:
	;
	v334 = int32(1)
	v335 = v332 - v334
	v337 = v331 << (uint(v334) % 32)
	if int32(0) <= v337 {
		v331 = v337
		v332 = v335
		goto L138
	} else {
		goto L140
	}
L139:
	;
	v342 = v335
	goto L137
L140:
	;
	goto L139
L141:
	;
	v352 = l5 + int32(10300)
	if v352 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	if v410 <= int32(0) {
		goto L70
	} else {
		goto L163
	}
L143:
	;
	v410 = int32(0)
	goto L142
L144:
	;
	goto L145
L145:
	;
	v359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 2))))
	if v359 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v410 = int32(0)
	goto L142
L147:
	;
	goto L148
L148:
	;
	v372 = v359<<(uint(int32(2))%32) + v352 + int32(4)
	v374 = v359 << (uint(int32(5)) % 32)
	v375 = v359 + int32(1)
	goto L150
L149:
	;
	if base.Ui32(v376) <= base.Ui32(int32(65535)) {
		goto L154
	} else {
		goto L155
	}
L150:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	if v376 != 0 {
		goto L149
	} else {
		goto L152
	}
L151:
	;
	v410 = int32(0)
	goto L142
L152:
	;
	v382 = v375 - int32(1)
	if int32(2) <= v382 {
		v372 = v372 - int32(4)
		v374 = v374 - int32(32)
		v375 = v382
		goto L150
	} else {
		goto L153
	}
L153:
	;
	goto L151
L154:
	;
	v410 = v374 - base.I32_clz(v376)
	goto L142
L155:
	;
	goto L156
L156:
	;
	if int32(0) <= v376 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v393 = v376
	v394 = v374
	goto L160
L158:
	;
	v404 = v374
	goto L159
L159:
	;
	v410 = v404
	goto L142
L160:
	;
	v396 = int32(1)
	v397 = v394 - v396
	v399 = v393 << (uint(v396) % 32)
	if int32(0) <= v399 {
		v393 = v399
		v394 = v397
		goto L160
	} else {
		goto L162
	}
L161:
	;
	v404 = v397
	goto L159
L162:
	;
	goto L161
L163:
	;
	v414 = l5 + int32(12360)
	if v414 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v472 <= int32(0) {
		goto L70
	} else {
		goto L185
	}
L165:
	;
	v472 = int32(0)
	goto L164
L166:
	;
	goto L167
L167:
	;
	v421 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 2))))
	if v421 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v472 = int32(0)
	goto L164
L169:
	;
	goto L170
L170:
	;
	v434 = v421<<(uint(int32(2))%32) + v414 + int32(4)
	v436 = v421 << (uint(int32(5)) % 32)
	v437 = v421 + int32(1)
	goto L172
L171:
	;
	if base.Ui32(v438) <= base.Ui32(int32(65535)) {
		goto L176
	} else {
		goto L177
	}
L172:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	if v438 != 0 {
		goto L171
	} else {
		goto L174
	}
L173:
	;
	v472 = int32(0)
	goto L164
L174:
	;
	v444 = v437 - int32(1)
	if int32(2) <= v444 {
		v434 = v434 - int32(4)
		v436 = v436 - int32(32)
		v437 = v444
		goto L172
	} else {
		goto L175
	}
L175:
	;
	goto L173
L176:
	;
	v472 = v436 - base.I32_clz(v438)
	goto L164
L177:
	;
	goto L178
L178:
	;
	if int32(0) <= v438 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v455 = v438
	v456 = v436
	goto L182
L180:
	;
	v466 = v436
	goto L181
L181:
	;
	v472 = v466
	goto L164
L182:
	;
	v458 = int32(1)
	v459 = v456 - v458
	v461 = v455 << (uint(v458) % 32)
	if int32(0) <= v461 {
		v455 = v461
		v456 = v459
		goto L182
	} else {
		goto L184
	}
L183:
	;
	v466 = v459
	goto L181
L184:
	;
	goto L183
L185:
	;
	v476 = l5 + int32(14420)
	if v476 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	if v534 <= int32(0) {
		goto L70
	} else {
		goto L207
	}
L187:
	;
	v534 = int32(0)
	goto L186
L188:
	;
	goto L189
L189:
	;
	v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 2))))
	if v483 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v534 = int32(0)
	goto L186
L191:
	;
	goto L192
L192:
	;
	v496 = v483<<(uint(int32(2))%32) + v476 + int32(4)
	v498 = v483 << (uint(int32(5)) % 32)
	v499 = v483 + int32(1)
	goto L194
L193:
	;
	if base.Ui32(v500) <= base.Ui32(int32(65535)) {
		goto L198
	} else {
		goto L199
	}
L194:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4)))
	if v500 != 0 {
		goto L193
	} else {
		goto L196
	}
L195:
	;
	v534 = int32(0)
	goto L186
L196:
	;
	v506 = v499 - int32(1)
	if int32(2) <= v506 {
		v496 = v496 - int32(4)
		v498 = v498 - int32(32)
		v499 = v506
		goto L194
	} else {
		goto L197
	}
L197:
	;
	goto L195
L198:
	;
	v534 = v498 - base.I32_clz(v500)
	goto L186
L199:
	;
	goto L200
L200:
	;
	if int32(0) <= v500 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v517 = v500
	v518 = v498
	goto L204
L202:
	;
	v528 = v498
	goto L203
L203:
	;
	v534 = v528
	goto L186
L204:
	;
	v520 = int32(1)
	v521 = v518 - v520
	v523 = v517 << (uint(v520) % 32)
	if int32(0) <= v523 {
		v517 = v523
		v518 = v521
		goto L204
	} else {
		goto L206
	}
L205:
	;
	v528 = v521
	goto L203
L206:
	;
	goto L205
L207:
	;
	v539 = F_sp_RsaPrivate_2048(m, l0, l1, l5+int32(4120), v228, v290, v352, v414, v476, l5, l2, l3)
	mBase = m.M
	v1316 = v539
	goto L69
L208:
	;
	if l5 == int32(0) {
		goto L347
	} else {
		goto L348
	}
L209:
	;
	if v605 != int32(3072) {
		goto L208
	} else {
		goto L230
	}
L210:
	;
	v605 = int32(0)
	goto L209
L211:
	;
	goto L212
L212:
	;
	v554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v554 == int32(0) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v605 = int32(0)
	goto L209
L214:
	;
	goto L215
L215:
	;
	v567 = v554<<(uint(int32(2))%32) + l5 + int32(4)
	v569 = v554 << (uint(int32(5)) % 32)
	v570 = v554 + int32(1)
	goto L217
L216:
	;
	if base.Ui32(v571) <= base.Ui32(int32(65535)) {
		goto L221
	} else {
		goto L222
	}
L217:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4)))
	if v571 != 0 {
		goto L216
	} else {
		goto L219
	}
L218:
	;
	v605 = int32(0)
	goto L209
L219:
	;
	v577 = v570 - int32(1)
	if int32(2) <= v577 {
		v567 = v567 - int32(4)
		v569 = v569 - int32(32)
		v570 = v577
		goto L217
	} else {
		goto L220
	}
L220:
	;
	goto L218
L221:
	;
	v605 = v569 - base.I32_clz(v571)
	goto L209
L222:
	;
	goto L223
L223:
	;
	if int32(0) <= v571 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v588 = v571
	v589 = v569
	goto L227
L225:
	;
	v599 = v569
	goto L226
L226:
	;
	v605 = v599
	goto L209
L227:
	;
	v591 = int32(1)
	v592 = v589 - v591
	v594 = v588 << (uint(v591) % 32)
	if int32(0) <= v594 {
		v588 = v594
		v589 = v592
		goto L227
	} else {
		goto L229
	}
L228:
	;
	v599 = v592
	goto L226
L229:
	;
	goto L228
L230:
	;
	switch l4 {
	case 0, 1:
		goto L231
	case 2, 3:
		goto L232
	default:
		goto L208
	}
L231:
	;
	v926 = F_sp_RsaPublic_3072(m, l0, l1, l5+int32(2060), l5, l2, l3)
	mBase = m.M
	v1316 = v926
	goto L69
L232:
	;
	if l6 == int32(0) {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v2531 = int32(-236)
	goto L35
L234:
	;
	goto L235
L235:
	;
	v612 = l5 + int32(6180)
	if v612 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	if v670 != int32(1536) {
		goto L208
	} else {
		goto L257
	}
L237:
	;
	v670 = int32(0)
	goto L236
L238:
	;
	goto L239
L239:
	;
	v619 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 2))))
	if v619 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v670 = int32(0)
	goto L236
L241:
	;
	goto L242
L242:
	;
	v632 = v619<<(uint(int32(2))%32) + v612 + int32(4)
	v634 = v619 << (uint(int32(5)) % 32)
	v635 = v619 + int32(1)
	goto L244
L243:
	;
	if base.Ui32(v636) <= base.Ui32(int32(65535)) {
		goto L248
	} else {
		goto L249
	}
L244:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	if v636 != 0 {
		goto L243
	} else {
		goto L246
	}
L245:
	;
	v670 = int32(0)
	goto L236
L246:
	;
	v642 = v635 - int32(1)
	if int32(2) <= v642 {
		v632 = v632 - int32(4)
		v634 = v634 - int32(32)
		v635 = v642
		goto L244
	} else {
		goto L247
	}
L247:
	;
	goto L245
L248:
	;
	v670 = v634 - base.I32_clz(v636)
	goto L236
L249:
	;
	goto L250
L250:
	;
	if int32(0) <= v636 {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v653 = v636
	v654 = v634
	goto L254
L252:
	;
	v664 = v634
	goto L253
L253:
	;
	v670 = v664
	goto L236
L254:
	;
	v656 = int32(1)
	v657 = v654 - v656
	v659 = v653 << (uint(v656) % 32)
	if int32(0) <= v659 {
		v653 = v659
		v654 = v657
		goto L254
	} else {
		goto L256
	}
L255:
	;
	v664 = v657
	goto L253
L256:
	;
	goto L255
L257:
	;
	v674 = l5 + int32(8240)
	if v674 == int32(0) {
		goto L259
	} else {
		goto L260
	}
L258:
	;
	if v732 != int32(1536) {
		goto L208
	} else {
		goto L279
	}
L259:
	;
	v732 = int32(0)
	goto L258
L260:
	;
	goto L261
L261:
	;
	v681 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 2))))
	if v681 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v732 = int32(0)
	goto L258
L263:
	;
	goto L264
L264:
	;
	v694 = v681<<(uint(int32(2))%32) + v674 + int32(4)
	v696 = v681 << (uint(int32(5)) % 32)
	v697 = v681 + int32(1)
	goto L266
L265:
	;
	if base.Ui32(v698) <= base.Ui32(int32(65535)) {
		goto L270
	} else {
		goto L271
	}
L266:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4)))
	if v698 != 0 {
		goto L265
	} else {
		goto L268
	}
L267:
	;
	v732 = int32(0)
	goto L258
L268:
	;
	v704 = v697 - int32(1)
	if int32(2) <= v704 {
		v694 = v694 - int32(4)
		v696 = v696 - int32(32)
		v697 = v704
		goto L266
	} else {
		goto L269
	}
L269:
	;
	goto L267
L270:
	;
	v732 = v696 - base.I32_clz(v698)
	goto L258
L271:
	;
	goto L272
L272:
	;
	if int32(0) <= v698 {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v715 = v698
	v716 = v696
	goto L276
L274:
	;
	v726 = v696
	goto L275
L275:
	;
	v732 = v726
	goto L258
L276:
	;
	v718 = int32(1)
	v719 = v716 - v718
	v721 = v715 << (uint(v718) % 32)
	if int32(0) <= v721 {
		v715 = v721
		v716 = v719
		goto L276
	} else {
		goto L278
	}
L277:
	;
	v726 = v719
	goto L275
L278:
	;
	goto L277
L279:
	;
	v736 = l5 + int32(10300)
	if v736 == int32(0) {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	if v794 <= int32(0) {
		goto L208
	} else {
		goto L301
	}
L281:
	;
	v794 = int32(0)
	goto L280
L282:
	;
	goto L283
L283:
	;
	v743 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 2))))
	if v743 == int32(0) {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v794 = int32(0)
	goto L280
L285:
	;
	goto L286
L286:
	;
	v756 = v743<<(uint(int32(2))%32) + v736 + int32(4)
	v758 = v743 << (uint(int32(5)) % 32)
	v759 = v743 + int32(1)
	goto L288
L287:
	;
	if base.Ui32(v760) <= base.Ui32(int32(65535)) {
		goto L292
	} else {
		goto L293
	}
L288:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 4)))
	if v760 != 0 {
		goto L287
	} else {
		goto L290
	}
L289:
	;
	v794 = int32(0)
	goto L280
L290:
	;
	v766 = v759 - int32(1)
	if int32(2) <= v766 {
		v756 = v756 - int32(4)
		v758 = v758 - int32(32)
		v759 = v766
		goto L288
	} else {
		goto L291
	}
L291:
	;
	goto L289
L292:
	;
	v794 = v758 - base.I32_clz(v760)
	goto L280
L293:
	;
	goto L294
L294:
	;
	if int32(0) <= v760 {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v777 = v760
	v778 = v758
	goto L298
L296:
	;
	v788 = v758
	goto L297
L297:
	;
	v794 = v788
	goto L280
L298:
	;
	v780 = int32(1)
	v781 = v778 - v780
	v783 = v777 << (uint(v780) % 32)
	if int32(0) <= v783 {
		v777 = v783
		v778 = v781
		goto L298
	} else {
		goto L300
	}
L299:
	;
	v788 = v781
	goto L297
L300:
	;
	goto L299
L301:
	;
	v798 = l5 + int32(12360)
	if v798 == int32(0) {
		goto L303
	} else {
		goto L304
	}
L302:
	;
	if v856 <= int32(0) {
		goto L208
	} else {
		goto L323
	}
L303:
	;
	v856 = int32(0)
	goto L302
L304:
	;
	goto L305
L305:
	;
	v805 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 2))))
	if v805 == int32(0) {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v856 = int32(0)
	goto L302
L307:
	;
	goto L308
L308:
	;
	v818 = v805<<(uint(int32(2))%32) + v798 + int32(4)
	v820 = v805 << (uint(int32(5)) % 32)
	v821 = v805 + int32(1)
	goto L310
L309:
	;
	if base.Ui32(v822) <= base.Ui32(int32(65535)) {
		goto L314
	} else {
		goto L315
	}
L310:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 4)))
	if v822 != 0 {
		goto L309
	} else {
		goto L312
	}
L311:
	;
	v856 = int32(0)
	goto L302
L312:
	;
	v828 = v821 - int32(1)
	if int32(2) <= v828 {
		v818 = v818 - int32(4)
		v820 = v820 - int32(32)
		v821 = v828
		goto L310
	} else {
		goto L313
	}
L313:
	;
	goto L311
L314:
	;
	v856 = v820 - base.I32_clz(v822)
	goto L302
L315:
	;
	goto L316
L316:
	;
	if int32(0) <= v822 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	v839 = v822
	v840 = v820
	goto L320
L318:
	;
	v850 = v820
	goto L319
L319:
	;
	v856 = v850
	goto L302
L320:
	;
	v842 = int32(1)
	v843 = v840 - v842
	v845 = v839 << (uint(v842) % 32)
	if int32(0) <= v845 {
		v839 = v845
		v840 = v843
		goto L320
	} else {
		goto L322
	}
L321:
	;
	v850 = v843
	goto L319
L322:
	;
	goto L321
L323:
	;
	v860 = l5 + int32(14420)
	if v860 == int32(0) {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	if v918 <= int32(0) {
		goto L208
	} else {
		goto L345
	}
L325:
	;
	v918 = int32(0)
	goto L324
L326:
	;
	goto L327
L327:
	;
	v867 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 0, 2))))
	if v867 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v918 = int32(0)
	goto L324
L329:
	;
	goto L330
L330:
	;
	v880 = v867<<(uint(int32(2))%32) + v860 + int32(4)
	v882 = v867 << (uint(int32(5)) % 32)
	v883 = v867 + int32(1)
	goto L332
L331:
	;
	if base.Ui32(v884) <= base.Ui32(int32(65535)) {
		goto L336
	} else {
		goto L337
	}
L332:
	;
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 4)))
	if v884 != 0 {
		goto L331
	} else {
		goto L334
	}
L333:
	;
	v918 = int32(0)
	goto L324
L334:
	;
	v890 = v883 - int32(1)
	if int32(2) <= v890 {
		v880 = v880 - int32(4)
		v882 = v882 - int32(32)
		v883 = v890
		goto L332
	} else {
		goto L335
	}
L335:
	;
	goto L333
L336:
	;
	v918 = v882 - base.I32_clz(v884)
	goto L324
L337:
	;
	goto L338
L338:
	;
	if int32(0) <= v884 {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v901 = v884
	v902 = v882
	goto L342
L340:
	;
	v912 = v882
	goto L341
L341:
	;
	v918 = v912
	goto L324
L342:
	;
	v904 = int32(1)
	v905 = v902 - v904
	v907 = v901 << (uint(v904) % 32)
	if int32(0) <= v907 {
		v901 = v907
		v902 = v905
		goto L342
	} else {
		goto L344
	}
L343:
	;
	v912 = v905
	goto L341
L344:
	;
	goto L343
L345:
	;
	v923 = F_sp_RsaPrivate_3072(m, l0, l1, l5+int32(4120), v612, v674, v736, v798, v860, l5, l2, l3)
	mBase = m.M
	v1316 = v923
	goto L69
L346:
	;
	if v989 != int32(4096) {
		goto L68
	} else {
		goto L367
	}
L347:
	;
	v989 = int32(0)
	goto L346
L348:
	;
	goto L349
L349:
	;
	v938 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v938 == int32(0) {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v989 = int32(0)
	goto L346
L351:
	;
	goto L352
L352:
	;
	v951 = v938<<(uint(int32(2))%32) + l5 + int32(4)
	v953 = v938 << (uint(int32(5)) % 32)
	v954 = v938 + int32(1)
	goto L354
L353:
	;
	if base.Ui32(v955) <= base.Ui32(int32(65535)) {
		goto L358
	} else {
		goto L359
	}
L354:
	;
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 4)))
	if v955 != 0 {
		goto L353
	} else {
		goto L356
	}
L355:
	;
	v989 = int32(0)
	goto L346
L356:
	;
	v961 = v954 - int32(1)
	if int32(2) <= v961 {
		v951 = v951 - int32(4)
		v953 = v953 - int32(32)
		v954 = v961
		goto L354
	} else {
		goto L357
	}
L357:
	;
	goto L355
L358:
	;
	v989 = v953 - base.I32_clz(v955)
	goto L346
L359:
	;
	goto L360
L360:
	;
	if int32(0) <= v955 {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	v972 = v955
	v973 = v953
	goto L364
L362:
	;
	v983 = v953
	goto L363
L363:
	;
	v989 = v983
	goto L346
L364:
	;
	v975 = int32(1)
	v976 = v973 - v975
	v978 = v972 << (uint(v975) % 32)
	if int32(0) <= v978 {
		v972 = v978
		v973 = v976
		goto L364
	} else {
		goto L366
	}
L365:
	;
	v983 = v976
	goto L363
L366:
	;
	goto L365
L367:
	;
	switch l4 {
	case 0, 1:
		goto L368
	case 2, 3:
		goto L369
	default:
		goto L68
	}
L368:
	;
	v1310 = F_sp_RsaPublic_4096(m, l0, l1, l5+int32(2060), l5, l2, l3)
	mBase = m.M
	v1316 = v1310
	goto L69
L369:
	;
	if l6 == int32(0) {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v2531 = int32(-236)
	goto L35
L371:
	;
	goto L372
L372:
	;
	v996 = l5 + int32(6180)
	if v996 == int32(0) {
		goto L374
	} else {
		goto L375
	}
L373:
	;
	if v1054 != int32(2048) {
		goto L68
	} else {
		goto L394
	}
L374:
	;
	v1054 = int32(0)
	goto L373
L375:
	;
	goto L376
L376:
	;
	v1003 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 0, 2))))
	if v1003 == int32(0) {
		goto L377
	} else {
		goto L378
	}
L377:
	;
	v1054 = int32(0)
	goto L373
L378:
	;
	goto L379
L379:
	;
	v1016 = v1003<<(uint(int32(2))%32) + v996 + int32(4)
	v1018 = v1003 << (uint(int32(5)) % 32)
	v1019 = v1003 + int32(1)
	goto L381
L380:
	;
	if base.Ui32(v1020) <= base.Ui32(int32(65535)) {
		goto L385
	} else {
		goto L386
	}
L381:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 0, 4)))
	if v1020 != 0 {
		goto L380
	} else {
		goto L383
	}
L382:
	;
	v1054 = int32(0)
	goto L373
L383:
	;
	v1026 = v1019 - int32(1)
	if int32(2) <= v1026 {
		v1016 = v1016 - int32(4)
		v1018 = v1018 - int32(32)
		v1019 = v1026
		goto L381
	} else {
		goto L384
	}
L384:
	;
	goto L382
L385:
	;
	v1054 = v1018 - base.I32_clz(v1020)
	goto L373
L386:
	;
	goto L387
L387:
	;
	if int32(0) <= v1020 {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v1037 = v1020
	v1038 = v1018
	goto L391
L389:
	;
	v1048 = v1018
	goto L390
L390:
	;
	v1054 = v1048
	goto L373
L391:
	;
	v1040 = int32(1)
	v1041 = v1038 - v1040
	v1043 = v1037 << (uint(v1040) % 32)
	if int32(0) <= v1043 {
		v1037 = v1043
		v1038 = v1041
		goto L391
	} else {
		goto L393
	}
L392:
	;
	v1048 = v1041
	goto L390
L393:
	;
	goto L392
L394:
	;
	v1058 = l5 + int32(8240)
	if v1058 == int32(0) {
		goto L396
	} else {
		goto L397
	}
L395:
	;
	if v1116 != int32(2048) {
		goto L68
	} else {
		goto L416
	}
L396:
	;
	v1116 = int32(0)
	goto L395
L397:
	;
	goto L398
L398:
	;
	v1065 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 0, 2))))
	if v1065 == int32(0) {
		goto L399
	} else {
		goto L400
	}
L399:
	;
	v1116 = int32(0)
	goto L395
L400:
	;
	goto L401
L401:
	;
	v1078 = v1065<<(uint(int32(2))%32) + v1058 + int32(4)
	v1080 = v1065 << (uint(int32(5)) % 32)
	v1081 = v1065 + int32(1)
	goto L403
L402:
	;
	if base.Ui32(v1082) <= base.Ui32(int32(65535)) {
		goto L407
	} else {
		goto L408
	}
L403:
	;
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 0, 4)))
	if v1082 != 0 {
		goto L402
	} else {
		goto L405
	}
L404:
	;
	v1116 = int32(0)
	goto L395
L405:
	;
	v1088 = v1081 - int32(1)
	if int32(2) <= v1088 {
		v1078 = v1078 - int32(4)
		v1080 = v1080 - int32(32)
		v1081 = v1088
		goto L403
	} else {
		goto L406
	}
L406:
	;
	goto L404
L407:
	;
	v1116 = v1080 - base.I32_clz(v1082)
	goto L395
L408:
	;
	goto L409
L409:
	;
	if int32(0) <= v1082 {
		goto L410
	} else {
		goto L411
	}
L410:
	;
	v1099 = v1082
	v1100 = v1080
	goto L413
L411:
	;
	v1110 = v1080
	goto L412
L412:
	;
	v1116 = v1110
	goto L395
L413:
	;
	v1102 = int32(1)
	v1103 = v1100 - v1102
	v1105 = v1099 << (uint(v1102) % 32)
	if int32(0) <= v1105 {
		v1099 = v1105
		v1100 = v1103
		goto L413
	} else {
		goto L415
	}
L414:
	;
	v1110 = v1103
	goto L412
L415:
	;
	goto L414
L416:
	;
	v1120 = l5 + int32(10300)
	if v1120 == int32(0) {
		goto L418
	} else {
		goto L419
	}
L417:
	;
	if v1178 <= int32(0) {
		goto L68
	} else {
		goto L438
	}
L418:
	;
	v1178 = int32(0)
	goto L417
L419:
	;
	goto L420
L420:
	;
	v1127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 0, 2))))
	if v1127 == int32(0) {
		goto L421
	} else {
		goto L422
	}
L421:
	;
	v1178 = int32(0)
	goto L417
L422:
	;
	goto L423
L423:
	;
	v1140 = v1127<<(uint(int32(2))%32) + v1120 + int32(4)
	v1142 = v1127 << (uint(int32(5)) % 32)
	v1143 = v1127 + int32(1)
	goto L425
L424:
	;
	if base.Ui32(v1144) <= base.Ui32(int32(65535)) {
		goto L429
	} else {
		goto L430
	}
L425:
	;
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 0, 4)))
	if v1144 != 0 {
		goto L424
	} else {
		goto L427
	}
L426:
	;
	v1178 = int32(0)
	goto L417
L427:
	;
	v1150 = v1143 - int32(1)
	if int32(2) <= v1150 {
		v1140 = v1140 - int32(4)
		v1142 = v1142 - int32(32)
		v1143 = v1150
		goto L425
	} else {
		goto L428
	}
L428:
	;
	goto L426
L429:
	;
	v1178 = v1142 - base.I32_clz(v1144)
	goto L417
L430:
	;
	goto L431
L431:
	;
	if int32(0) <= v1144 {
		goto L432
	} else {
		goto L433
	}
L432:
	;
	v1161 = v1144
	v1162 = v1142
	goto L435
L433:
	;
	v1172 = v1142
	goto L434
L434:
	;
	v1178 = v1172
	goto L417
L435:
	;
	v1164 = int32(1)
	v1165 = v1162 - v1164
	v1167 = v1161 << (uint(v1164) % 32)
	if int32(0) <= v1167 {
		v1161 = v1167
		v1162 = v1165
		goto L435
	} else {
		goto L437
	}
L436:
	;
	v1172 = v1165
	goto L434
L437:
	;
	goto L436
L438:
	;
	v1182 = l5 + int32(12360)
	if v1182 == int32(0) {
		goto L440
	} else {
		goto L441
	}
L439:
	;
	if v1240 <= int32(0) {
		goto L68
	} else {
		goto L460
	}
L440:
	;
	v1240 = int32(0)
	goto L439
L441:
	;
	goto L442
L442:
	;
	v1189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 0, 2))))
	if v1189 == int32(0) {
		goto L443
	} else {
		goto L444
	}
L443:
	;
	v1240 = int32(0)
	goto L439
L444:
	;
	goto L445
L445:
	;
	v1202 = v1189<<(uint(int32(2))%32) + v1182 + int32(4)
	v1204 = v1189 << (uint(int32(5)) % 32)
	v1205 = v1189 + int32(1)
	goto L447
L446:
	;
	if base.Ui32(v1206) <= base.Ui32(int32(65535)) {
		goto L451
	} else {
		goto L452
	}
L447:
	;
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 4)))
	if v1206 != 0 {
		goto L446
	} else {
		goto L449
	}
L448:
	;
	v1240 = int32(0)
	goto L439
L449:
	;
	v1212 = v1205 - int32(1)
	if int32(2) <= v1212 {
		v1202 = v1202 - int32(4)
		v1204 = v1204 - int32(32)
		v1205 = v1212
		goto L447
	} else {
		goto L450
	}
L450:
	;
	goto L448
L451:
	;
	v1240 = v1204 - base.I32_clz(v1206)
	goto L439
L452:
	;
	goto L453
L453:
	;
	if int32(0) <= v1206 {
		goto L454
	} else {
		goto L455
	}
L454:
	;
	v1223 = v1206
	v1224 = v1204
	goto L457
L455:
	;
	v1234 = v1204
	goto L456
L456:
	;
	v1240 = v1234
	goto L439
L457:
	;
	v1226 = int32(1)
	v1227 = v1224 - v1226
	v1229 = v1223 << (uint(v1226) % 32)
	if int32(0) <= v1229 {
		v1223 = v1229
		v1224 = v1227
		goto L457
	} else {
		goto L459
	}
L458:
	;
	v1234 = v1227
	goto L456
L459:
	;
	goto L458
L460:
	;
	v1244 = l5 + int32(14420)
	if v1244 == int32(0) {
		goto L462
	} else {
		goto L463
	}
L461:
	;
	if v1302 <= int32(0) {
		goto L68
	} else {
		goto L482
	}
L462:
	;
	v1302 = int32(0)
	goto L461
L463:
	;
	goto L464
L464:
	;
	v1251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 0, 2))))
	if v1251 == int32(0) {
		goto L465
	} else {
		goto L466
	}
L465:
	;
	v1302 = int32(0)
	goto L461
L466:
	;
	goto L467
L467:
	;
	v1264 = v1251<<(uint(int32(2))%32) + v1244 + int32(4)
	v1266 = v1251 << (uint(int32(5)) % 32)
	v1267 = v1251 + int32(1)
	goto L469
L468:
	;
	if base.Ui32(v1268) <= base.Ui32(int32(65535)) {
		goto L473
	} else {
		goto L474
	}
L469:
	;
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 0, 4)))
	if v1268 != 0 {
		goto L468
	} else {
		goto L471
	}
L470:
	;
	v1302 = int32(0)
	goto L461
L471:
	;
	v1274 = v1267 - int32(1)
	if int32(2) <= v1274 {
		v1264 = v1264 - int32(4)
		v1266 = v1266 - int32(32)
		v1267 = v1274
		goto L469
	} else {
		goto L472
	}
L472:
	;
	goto L470
L473:
	;
	v1302 = v1266 - base.I32_clz(v1268)
	goto L461
L474:
	;
	goto L475
L475:
	;
	if int32(0) <= v1268 {
		goto L476
	} else {
		goto L477
	}
L476:
	;
	v1285 = v1268
	v1286 = v1266
	goto L479
L477:
	;
	v1296 = v1266
	goto L478
L478:
	;
	v1302 = v1296
	goto L461
L479:
	;
	v1288 = int32(1)
	v1289 = v1286 - v1288
	v1291 = v1285 << (uint(v1288) % 32)
	if int32(0) <= v1291 {
		v1285 = v1291
		v1286 = v1289
		goto L479
	} else {
		goto L481
	}
L480:
	;
	v1296 = v1289
	goto L478
L481:
	;
	goto L480
L482:
	;
	v1307 = F_sp_RsaPrivate_4096(m, l0, l1, l5+int32(4120), v996, v1058, v1120, v1182, v1244, l5, l2, l3)
	mBase = m.M
	v1316 = v1307
	goto L69
L483:
	;
	goto L68
L484:
	;
	base.MemoryFill(m, v1333, int32(0), v1336)
	goto L486
L485:
	;
	goto L486
L486:
	;
	v1339 = int32(1)
	v1342 = v1326<<(uint(v1339)%32) | v1339
	v1344 = int32(-98)
	if v1333 == int32(0) {
		v1359 = v1344
		goto L489
	} else {
		goto L490
	}
L487:
	;
	if v1333 != 0 {
		goto L825
	} else {
		goto L826
	}
L488:
	;
	if v1359 != 0 {
		goto L492
	} else {
		goto L493
	}
L489:
	;
	goto L488
L490:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1342-int32(1)) {
		v1359 = v1344
		goto L489
	} else {
		goto L491
	}
L491:
	;
	v1351 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))) = uint16(v1351)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 8, 4))) = v1351
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))) = uint8(v1351)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2, 2))) = uint16(v1342)
	v1359 = v1351
	goto L489
L492:
	;
	v2439 = int32(-110)
	goto L487
L493:
	;
	goto L494
L494:
	;
	v1367 = m.G0
	v1369 = v1367 - int32(16)
	v1370 = int32(-98)
	if v1333 == int32(0) {
		v1553 = v1370
		goto L496
	} else {
		goto L497
	}
L495:
	;
	if v1553 != 0 {
		goto L524
	} else {
		goto L525
	}
L496:
	;
	goto L495
L497:
	;
	if l1 != 0 {
		goto L498
	} else {
		goto L499
	}
L498:
	;
	v1374 = l0
	goto L500
L499:
	;
	v1374 = int32(1)
	goto L500
L500:
	;
	if v1374 == int32(0) {
		v1553 = v1370
		goto L496
	} else {
		goto L501
	}
L501:
	;
	v1377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2, 2))))
	if base.Ui32(v1377<<(uint(int32(2))%32)) < base.Ui32(l1) {
		v1553 = v1370
		goto L496
	} else {
		goto L502
	}
L502:
	;
	v1382 = l1 + int32(3)
	v1384 = int32(base.Ui32(v1382) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))) = uint16(v1384)
	v1387 = l1 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l1) {
		goto L503
	} else {
		goto L504
	}
L503:
	;
	v1395 = v1382
	v1399 = v1333 + int32(8)
	goto L506
L504:
	;
	v1429 = v1387
	goto L505
L505:
	;
	v1433 = int32(0)
	if v1433 <= v1429 {
		goto L509
	} else {
		goto L510
	}
L506:
	;
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1395-int32(7))), 0, 4)))
	v1410 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 0, 4))) = int32(base.Ui32((v1404^base.I32_rotr(v1404, int32(16)))&int32(-16711936))>>(uint(v1410)%32)) ^ base.I32_rotr(v1404, v1410)
	v1416 = int32(4)
	v1419 = v1395 - v1416
	if base.Ui32(int32(6)) < base.Ui32(v1419) {
		v1395 = v1419
		v1399 = v1399 + v1416
		goto L506
	} else {
		goto L508
	}
L507:
	;
	v1429 = v1419 - int32(4)
	goto L505
L508:
	;
	goto L507
L509:
	;
	v1437 = v1333 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1437+v1384<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v1429 - int32(1) {
	case 0:
		goto L513
	case 1:
		goto L514
	default:
		goto L512
	}
L510:
	;
	v1462 = v1384
	goto L511
L511:
	;
	v1463 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))) = uint16(v1463)
	v1466 = v1462 & v1463
	if v1466 == int32(0) {
		v1546 = v1433
		goto L515
	} else {
		goto L516
	}
L512:
	;
	v1458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1437+v1387)), 0, 1))) = uint8(v1458)
	v1460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))))
	v1462 = v1460
	goto L511
L513:
	;
	v1455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1437-int32(2))), 0, 1))) = uint8(v1455)
	goto L512
L514:
	;
	v1450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1437-int32(3))), 0, 1))) = uint8(v1450)
	goto L513
L515:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))) = uint16(v1546)
	v1553 = int32(0)
	goto L496
L516:
	;
	if v1462&int32(1) != 0 {
		goto L517
	} else {
		goto L518
	}
L517:
	;
	v1471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))))
	v1475 = v1466 - int32(1)
	v1479 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+int32(8)+v1475<<(uint(int32(2))%32))), 0, 4))))
	v1485 = v1471 & base.I32_wrap_i64(int64(base.Ui64(v1479-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))) = uint16(v1485)
	v1487 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))))
	v1489 = v1475
	v1490 = v1487 + v1462
	goto L519
L518:
	;
	v1489 = v1466
	v1490 = v1462
	goto L519
L519:
	;
	if v1462&int32(65535) == int32(1) {
		v1546 = v1490
		goto L515
	} else {
		goto L520
	}
L520:
	;
	v1495 = int32(2)
	v1503 = v1333 + v1489<<(uint(v1495)%32)
	v1505 = v1489 + v1495
	v1507 = v1490
	goto L521
L521:
	;
	v1509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))))
	v1512 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503+int32(4))), 0, 4))))
	v1513 = int64(1)
	v1515 = int64(32)
	v1518 = v1509 & base.I32_wrap_i64(int64(base.Ui64(v1512-v1513)>>(uint(v1515)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))) = uint16(v1518)
	v1520 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))))
	v1521 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))))
	v1522 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 0, 4))))
	v1528 = v1521 & base.I32_wrap_i64(int64(base.Ui64(v1522-v1513)>>(uint(v1515)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))) = uint16(v1528)
	v1532 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 14, 2))))
	v1534 = v1532 + (v1520 + v1507)
	v1535 = int32(2)
	v1536 = v1505 - v1535
	if v1535 < v1536 {
		v1503 = v1503 - int32(8)
		v1505 = v1536
		v1507 = v1534
		goto L521
	} else {
		goto L523
	}
L522:
	;
	v1546 = v1534
	goto L515
L523:
	;
	goto L522
L524:
	;
	v2439 = int32(-111)
	goto L487
L525:
	;
	goto L526
L526:
	;
	switch l4 {
	case 0, 1:
		goto L529
	case 2, 3:
		goto L528
	default:
		v2439 = int32(-130)
		goto L487
	}
L527:
	;
	v2334 = int32(0)
	v2335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v2343 = m.G0
	v2345 = v2343 - int32(16)
	v2346 = int32(-98)
	if v1333 == v2334 {
		v2428 = v2346
		goto L808
	} else {
		goto L809
	}
L528:
	;
	v1570 = m.G0
	v1572 = v1570 - int32(16)
	m.G0 = v1572
	v1574 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 12, 4))) = v1574
	v1576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v1577 = int32(3)
	v1579 = int32(27)
	v1581 = int32(1048560)
	v1583 = v1572 - (v1576<<(uint(v1577)%32)+v1579)&v1581
	m.G0 = v1583
	v1585 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v1587 = v1585 << (uint(v1577) % 32)
	v1592 = v1583 - (v1587+v1579)&v1581
	m.G0 = v1592
	v1595 = v1587 + int32(12)
	v1597 = base.B2i32(v1595 == v1574)
	if v1597 == v1574 {
		goto L533
	} else {
		goto L534
	}
L529:
	;
	v1563 = F_sp_exptmod_nct(m, v1333, l5+int32(2060), l5, v1333)
	mBase = m.M
	v1566 = m.ExcPending
	if v1566 != 0 {
		goto L530
	} else {
		goto L531
	}
L530:
	;
	return int32(0)
L531:
	;
	if v1563 == int32(0) {
		goto L527
	} else {
		goto L532
	}
L532:
	;
	v2439 = int32(-112)
	goto L487
L533:
	;
	base.MemoryFill(m, v1583, int32(0), v1595)
	goto L535
L534:
	;
	goto L535
L535:
	;
	if v1597 == int32(0) {
		goto L536
	} else {
		goto L537
	}
L536:
	;
	base.MemoryFill(m, v1592, int32(0), v1595)
	goto L538
L537:
	;
	goto L538
L538:
	;
	v1606 = int32(-110)
	v1607 = int32(1)
	v1610 = v1585<<(uint(v1607)%32) | v1607
	v1612 = int32(-98)
	if v1583 == int32(0) {
		v1627 = v1612
		goto L541
	} else {
		goto L542
	}
L539:
	;
	if v1592 != 0 {
		goto L755
	} else {
		goto L756
	}
L540:
	;
	if v1627 != 0 {
		v2153 = v1606
		goto L539
	} else {
		goto L544
	}
L541:
	;
	goto L540
L542:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1610-int32(1)) {
		v1627 = v1612
		goto L541
	} else {
		goto L543
	}
L543:
	;
	v1619 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 2))) = uint16(v1619)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 8, 4))) = v1619
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 4, 1))) = uint8(v1619)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 2, 2))) = uint16(v1610)
	v1627 = v1619
	goto L541
L544:
	;
	v1628 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v1629 = int32(1)
	v1632 = v1628<<(uint(v1629)%32) | v1629
	v1634 = int32(-98)
	if v1592 == int32(0) {
		v1649 = v1634
		goto L546
	} else {
		goto L547
	}
L545:
	;
	if v1649 != 0 {
		v2153 = v1606
		goto L539
	} else {
		goto L549
	}
L546:
	;
	goto L545
L547:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1632-int32(1)) {
		v1649 = v1634
		goto L546
	} else {
		goto L548
	}
L548:
	;
	v1641 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 2))) = uint16(v1641)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 8, 4))) = v1641
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 1))) = uint8(v1641)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 2, 2))) = uint16(v1632)
	v1649 = v1641
	goto L546
L549:
	;
	if l5 == int32(0) {
		goto L551
	} else {
		goto L552
	}
L550:
	;
	v1655 = F_mp_rand(m, v1583, v1654, l6)
	mBase = m.M
	v1656 = m.ExcPending
	if v1656 != 0 {
		goto L530
	} else {
		goto L554
	}
L551:
	;
	v1654 = int32(0)
	goto L550
L552:
	;
	goto L553
L553:
	;
	v1653 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v1654 = v1653
	goto L550
L554:
	;
	if v1655 != 0 {
		v2153 = v1655
		goto L539
	} else {
		goto L555
	}
L555:
	;
	v1657 = F_sp_invmod(m, v1583, l5, v1592)
	mBase = m.M
	if v1657 != 0 {
		goto L556
	} else {
		goto L557
	}
L556:
	;
	v2153 = int32(-119)
	goto L539
L557:
	;
	goto L558
L558:
	;
	v1659 = int32(-112)
	v1662 = F_sp_exptmod_nct(m, v1583, l5+int32(2060), l5, v1583)
	mBase = m.M
	v1663 = m.ExcPending
	if v1663 != 0 {
		goto L530
	} else {
		goto L559
	}
L559:
	;
	if v1662 != 0 {
		v2153 = v1659
		goto L539
	} else {
		goto L560
	}
L560:
	;
	v1665 = int32(-98)
	if v1333 == int32(0) {
		v1681 = v1665
		goto L562
	} else {
		goto L563
	}
L561:
	;
	if v1681 != 0 {
		goto L571
	} else {
		goto L572
	}
L562:
	;
	goto L561
L563:
	;
	if v1583 == int32(0) {
		v1681 = v1665
		goto L562
	} else {
		goto L564
	}
L564:
	;
	if l5 == int32(0) {
		v1681 = v1665
		goto L562
	} else {
		goto L565
	}
L565:
	;
	if v1333 == int32(0) {
		v1681 = v1665
		goto L562
	} else {
		goto L566
	}
L566:
	;
	if l5 != v1333 {
		goto L567
	} else {
		goto L568
	}
L567:
	;
	v1675 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2, 2))))
	v1676 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 2))))
	v1677 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))))
	if base.Ui32(v1675) < base.Ui32(v1676+v1677) {
		v1681 = v1665
		goto L562
	} else {
		goto L570
	}
L568:
	;
	goto L569
L569:
	;
	v1680 = F__sp_mulmod(m, v1333, v1583, l5, v1333)
	mBase = m.M
	v1681 = v1680
	goto L562
L570:
	;
	goto L569
L571:
	;
	v2153 = int32(-117)
	goto L539
L572:
	;
	goto L573
L573:
	;
	v1683 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6180, 2))))
	if v1683 == int32(0) {
		goto L576
	} else {
		goto L577
	}
L574:
	;
	v1817 = v1572 + int32(12)
	v1819 = int32(-98)
	if l5 == int32(0) {
		v1855 = v1819
		goto L640
	} else {
		goto L641
	}
L575:
	;
	v1712 = l5 + int32(12360)
	v1714 = l5 + int32(8240)
	v1716 = int32(-98)
	if v1333 == int32(0) {
		v1727 = v1716
		goto L590
	} else {
		goto L591
	}
L576:
	;
	v1697 = l5 + int32(4120)
	v1699 = int32(-98)
	if v1333 == int32(0) {
		v1710 = v1699
		goto L583
	} else {
		goto L584
	}
L577:
	;
	v1686 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8240, 2))))
	if v1686 == int32(0) {
		goto L576
	} else {
		goto L578
	}
L578:
	;
	v1689 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 10300, 2))))
	if v1689 == int32(0) {
		goto L576
	} else {
		goto L579
	}
L579:
	;
	v1692 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12360, 2))))
	if v1692 == int32(0) {
		goto L576
	} else {
		goto L580
	}
L580:
	;
	v1695 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 14420, 2))))
	if v1695 != 0 {
		goto L575
	} else {
		goto L581
	}
L581:
	;
	goto L576
L582:
	;
	if v1710 != 0 {
		v2153 = v1659
		goto L539
	} else {
		goto L588
	}
L583:
	;
	goto L582
L584:
	;
	if v1697 == int32(0) {
		v1710 = v1699
		goto L583
	} else {
		goto L585
	}
L585:
	;
	if l5 == int32(0) {
		v1710 = v1699
		goto L583
	} else {
		goto L586
	}
L586:
	;
	if v1333 == int32(0) {
		v1710 = v1699
		goto L583
	} else {
		goto L587
	}
L587:
	;
	v1708 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 0, 2))))
	v1709 = F_sp_exptmod_ex(m, v1333, v1697, v1708, l5, v1333)
	mBase = m.M
	v1710 = v1709
	goto L583
L588:
	;
	goto L574
L589:
	;
	if v1727 != 0 {
		v2153 = v1659
		goto L539
	} else {
		goto L595
	}
L590:
	;
	goto L589
L591:
	;
	if v1712 == int32(0) {
		v1727 = v1716
		goto L590
	} else {
		goto L592
	}
L592:
	;
	if v1714 == int32(0) {
		v1727 = v1716
		goto L590
	} else {
		goto L593
	}
L593:
	;
	if v1583 == int32(0) {
		v1727 = v1716
		goto L590
	} else {
		goto L594
	}
L594:
	;
	v1725 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712)), 0, 2))))
	v1726 = F_sp_exptmod_ex(m, v1333, v1712, v1725, v1714, v1583)
	mBase = m.M
	v1727 = v1726
	goto L590
L595:
	;
	v1729 = l5 + int32(10300)
	v1731 = l5 + int32(6180)
	v1733 = int32(-98)
	if v1333 == int32(0) {
		v1744 = v1733
		goto L597
	} else {
		goto L598
	}
L596:
	;
	if v1744 != 0 {
		v2153 = v1659
		goto L539
	} else {
		goto L602
	}
L597:
	;
	goto L596
L598:
	;
	if v1729 == int32(0) {
		v1744 = v1733
		goto L597
	} else {
		goto L599
	}
L599:
	;
	if v1731 == int32(0) {
		v1744 = v1733
		goto L597
	} else {
		goto L600
	}
L600:
	;
	if v1333 == int32(0) {
		v1744 = v1733
		goto L597
	} else {
		goto L601
	}
L601:
	;
	v1742 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1729)), 0, 2))))
	v1743 = F_sp_exptmod_ex(m, v1333, v1729, v1742, v1731, v1333)
	mBase = m.M
	v1744 = v1743
	goto L597
L602:
	;
	v1745 = F_sp_sub(m, v1333, v1583, v1333)
	mBase = m.M
	if v1745 != 0 {
		goto L603
	} else {
		goto L604
	}
L603:
	;
	v2153 = int32(-114)
	goto L539
L604:
	;
	goto L605
L605:
	;
	v1748 = l5 + int32(14420)
	v1750 = int32(-98)
	if v1333 == int32(0) {
		v1766 = v1750
		goto L607
	} else {
		goto L608
	}
L606:
	;
	if v1766 != 0 {
		goto L616
	} else {
		goto L617
	}
L607:
	;
	goto L606
L608:
	;
	if v1748 == int32(0) {
		v1766 = v1750
		goto L607
	} else {
		goto L609
	}
L609:
	;
	if v1731 == int32(0) {
		v1766 = v1750
		goto L607
	} else {
		goto L610
	}
L610:
	;
	if v1333 == int32(0) {
		v1766 = v1750
		goto L607
	} else {
		goto L611
	}
L611:
	;
	if v1731 != v1333 {
		goto L612
	} else {
		goto L613
	}
L612:
	;
	v1760 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2, 2))))
	v1761 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 0, 2))))
	v1762 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))))
	if base.Ui32(v1760) < base.Ui32(v1761+v1762) {
		v1766 = v1750
		goto L607
	} else {
		goto L615
	}
L613:
	;
	goto L614
L614:
	;
	v1765 = F__sp_mulmod(m, v1333, v1748, v1731, v1333)
	mBase = m.M
	v1766 = v1765
	goto L607
L615:
	;
	goto L614
L616:
	;
	v2153 = int32(-117)
	goto L539
L617:
	;
	goto L618
L618:
	;
	v1771 = int32(-98)
	if v1333 == int32(0) {
		v1806 = v1771
		goto L620
	} else {
		goto L621
	}
L619:
	;
	if v1806 != 0 {
		goto L635
	} else {
		goto L636
	}
L620:
	;
	goto L619
L621:
	;
	if v1714 == int32(0) {
		v1806 = v1771
		goto L620
	} else {
		goto L622
	}
L622:
	;
	if v1333 == int32(0) {
		v1806 = v1771
		goto L620
	} else {
		goto L623
	}
L623:
	;
	v1778 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2, 2))))
	v1779 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1714)), 0, 2))))
	v1780 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))))
	if base.Ui32(v1778) < base.Ui32(v1779+v1780) {
		v1806 = v1771
		goto L620
	} else {
		goto L624
	}
L624:
	;
	if v1779 != 0 {
		goto L626
	} else {
		goto L627
	}
L625:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))) = uint8(v1803)
	v1806 = int32(0)
	goto L620
L626:
	;
	v1784 = v1780
	goto L628
L627:
	;
	v1784 = int32(0)
	goto L628
L628:
	;
	if v1784 == int32(0) {
		goto L629
	} else {
		goto L630
	}
L629:
	;
	v1787 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))) = uint16(v1787)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 8, 4))) = v1787
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))) = uint8(v1787)
	v1803 = v1787
	goto L625
L630:
	;
	goto L631
L631:
	;
	v1794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))))
	v1795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1714)), 4, 1))))
	F__sp_mul(m, v1333, v1714, v1333)
	mBase = m.M
	v1799 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))))
	if v1799 != 0 {
		goto L632
	} else {
		goto L633
	}
L632:
	;
	v1800 = v1794 ^ v1795
	goto L634
L633:
	;
	v1800 = int32(0)
	goto L634
L634:
	;
	v1803 = v1800
	goto L625
L635:
	;
	v2153 = int32(-116)
	goto L539
L636:
	;
	goto L637
L637:
	;
	v1810 = F_sp_add(m, v1333, v1583, v1333)
	mBase = m.M
	if v1810 == int32(0) {
		goto L574
	} else {
		goto L638
	}
L638:
	;
	v2153 = int32(-115)
	goto L539
L639:
	;
	if v1855 != 0 {
		goto L645
	} else {
		goto L646
	}
L640:
	;
	goto L639
L641:
	;
	if v1817 == int32(0) {
		v1855 = v1819
		goto L640
	} else {
		goto L642
	}
L642:
	;
	v1824 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v1824 == int32(0) {
		v1855 = v1819
		goto L640
	} else {
		goto L643
	}
L643:
	;
	v1829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+int32(8))), 0, 4)))
	if v1829&int32(1) == int32(0) {
		v1855 = v1819
		goto L640
	} else {
		goto L644
	}
L644:
	;
	v1834 = int32(2)
	v1838 = v1829*int32(3) ^ v1834
	v1839 = v1838 * v1829
	v1842 = int32(1)
	v1843 = v1842 - v1839
	v1844 = v1843 * v1843
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 0, 4))) = (v1834 - v1839) * v1838 * (v1844 | v1842) * (v1844*v1844 ^ int32(-1))
	v1855 = int32(0)
	goto L640
L645:
	;
	v2153 = int32(-117)
	goto L539
L646:
	;
	goto L647
L647:
	;
	v1857 = int32(0)
	v1863 = int32(-98)
	if v1583 == v1857 {
		v2003 = v1863
		goto L649
	} else {
		goto L650
	}
L648:
	;
	if v2003 != 0 {
		goto L687
	} else {
		goto L688
	}
L649:
	;
	goto L648
L650:
	;
	if l5 == int32(0) {
		v2003 = v1863
		goto L649
	} else {
		goto L651
	}
L651:
	;
	v1868 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v1868 == int32(0) {
		goto L653
	} else {
		goto L654
	}
L652:
	;
	v1926 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 2, 2))))
	if base.Ui32(v1926<<(uint(int32(5))%32)) <= base.Ui32(v1921) {
		v2003 = v1863
		goto L649
	} else {
		goto L668
	}
L653:
	;
	v1921 = v1857
	goto L652
L654:
	;
	goto L655
L655:
	;
	v1882 = v1868<<(uint(int32(2))%32) + l5 + int32(4)
	v1883 = v1868 << (uint(int32(5)) % 32)
	v1884 = v1868 + int32(1)
	goto L657
L656:
	;
	if base.Ui32(v1888) <= base.Ui32(int32(65535)) {
		goto L661
	} else {
		goto L662
	}
L657:
	;
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 0, 4)))
	if v1888 != 0 {
		goto L656
	} else {
		goto L659
	}
L658:
	;
	v1921 = int32(0)
	goto L652
L659:
	;
	v1894 = v1884 - int32(1)
	if int32(2) <= v1894 {
		v1882 = v1882 - int32(4)
		v1883 = v1883 - int32(32)
		v1884 = v1894
		goto L657
	} else {
		goto L660
	}
L660:
	;
	goto L658
L661:
	;
	v1921 = v1883 - base.I32_clz(v1888)
	goto L652
L662:
	;
	goto L663
L663:
	;
	if v1888 < int32(0) {
		v1921 = v1883
		goto L652
	} else {
		goto L664
	}
L664:
	;
	v1907 = v1883
	v1910 = v1888
	goto L665
L665:
	;
	v1912 = int32(1)
	v1913 = v1907 - v1912
	v1915 = v1910 << (uint(v1912) % 32)
	if int32(0) <= v1915 {
		v1907 = v1913
		v1910 = v1915
		goto L665
	} else {
		goto L667
	}
L666:
	;
	v1921 = v1913
	goto L652
L667:
	;
	goto L666
L668:
	;
	v1930 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 2))) = uint16(v1930)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 8, 4))) = v1930
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 4, 1))) = uint8(v1930)
	v1936 = int32(32)
	if base.Ui32(v1921) <= base.Ui32(v1936) {
		goto L669
	} else {
		goto L670
	}
L669:
	;
	v1939 = v1936
	goto L671
L670:
	;
	v1939 = v1921
	goto L671
L671:
	;
	v1941 = int32(base.Ui32(v1939) >> (uint(int32(5)) % 32))
	if base.Ui32(v1926) <= base.Ui32(v1941) {
		v2003 = v1863
		goto L649
	} else {
		goto L672
	}
L672:
	;
	v1944 = v1583 + int32(8)
	v1946 = v1941 << (uint(int32(2)) % 32)
	v1948 = v1946 + int32(4)
	if v1948 != 0 {
		goto L673
	} else {
		goto L674
	}
L673:
	;
	base.MemoryFill(m, v1944, int32(0), v1948)
	goto L675
L674:
	;
	goto L675
L675:
	;
	v1951 = int32(1)
	v1952 = v1941 + v1951
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 2))) = uint16(v1952)
	v1954 = v1944 + v1946
	v1955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954)), 0, 4))) = v1955 | v1951<<(uint(v1939)%32)
	v1960 = F_sp_sub(m, v1583, l5, v1583)
	mBase = m.M
	if base.Ui32(int32(32)) < base.Ui32(v1921) {
		goto L677
	} else {
		goto L678
	}
L676:
	;
	v1967 = int32(0)
	v1968 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 2))))
	if v1968 == v1967 {
		v2003 = v1967
		goto L649
	} else {
		goto L681
	}
L677:
	;
	if v1960 != 0 {
		v2003 = v1960
		goto L649
	} else {
		goto L680
	}
L678:
	;
	if v1960 != 0 {
		goto L677
	} else {
		goto L679
	}
L679:
	;
	v1963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 0, 4)))
	v1964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v1965 = base.I32_rem_u_s(v1963, v1964)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1944)), 0, 4))) = v1965
	goto L676
L680:
	;
	goto L676
L681:
	;
	v1978 = v1968
	v1979 = v1968<<(uint(int32(2))%32) + v1583 + int32(4)
	goto L683
L682:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 2))) = uint16(v1994)
	v2003 = v1967
	goto L649
L683:
	;
	v1984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1979)), 0, 4)))
	if v1984 != 0 {
		v1994 = v1978
		goto L682
	} else {
		goto L685
	}
L684:
	;
	v1994 = int32(0)
	goto L682
L685:
	;
	if base.B2i32(v1978 < int32(2)) == int32(0) {
		v1978 = v1978 - int32(1)
		v1979 = v1979 - int32(4)
		goto L683
	} else {
		goto L686
	}
L686:
	;
	goto L684
L687:
	;
	v2153 = int32(-117)
	goto L539
L688:
	;
	goto L689
L689:
	;
	v2010 = int32(-98)
	if v1592 == int32(0) {
		v2045 = v2010
		goto L691
	} else {
		goto L692
	}
L690:
	;
	if v2045 != 0 {
		goto L706
	} else {
		goto L707
	}
L691:
	;
	goto L690
L692:
	;
	if v1583 == int32(0) {
		v2045 = v2010
		goto L691
	} else {
		goto L693
	}
L693:
	;
	if v1592 == int32(0) {
		v2045 = v2010
		goto L691
	} else {
		goto L694
	}
L694:
	;
	v2017 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 2, 2))))
	v2018 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 2))))
	v2019 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 2))))
	if base.Ui32(v2017) < base.Ui32(v2018+v2019) {
		v2045 = v2010
		goto L691
	} else {
		goto L695
	}
L695:
	;
	if v2018 != 0 {
		goto L697
	} else {
		goto L698
	}
L696:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 1))) = uint8(v2042)
	v2045 = int32(0)
	goto L691
L697:
	;
	v2023 = v2019
	goto L699
L698:
	;
	v2023 = int32(0)
	goto L699
L699:
	;
	if v2023 == int32(0) {
		goto L700
	} else {
		goto L701
	}
L700:
	;
	v2026 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 2))) = uint16(v2026)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 8, 4))) = v2026
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 1))) = uint8(v2026)
	v2042 = v2026
	goto L696
L701:
	;
	goto L702
L702:
	;
	v2033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 1))))
	v2034 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 4, 1))))
	F__sp_mul(m, v1592, v1583, v1592)
	mBase = m.M
	v2038 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 2))))
	if v2038 != 0 {
		goto L703
	} else {
		goto L704
	}
L703:
	;
	v2039 = v2033 ^ v2034
	goto L705
L704:
	;
	v2039 = int32(0)
	goto L705
L705:
	;
	v2042 = v2039
	goto L696
L706:
	;
	v2153 = int32(-117)
	goto L539
L707:
	;
	goto L708
L708:
	;
	v2051 = int32(-98)
	if v1592 == int32(0) {
		v2076 = v2051
		goto L710
	} else {
		goto L711
	}
L709:
	;
	if v2080 != 0 {
		goto L723
	} else {
		goto L724
	}
L710:
	;
	v2080 = v2076
	goto L709
L711:
	;
	if l5 == int32(0) {
		v2076 = v2051
		goto L710
	} else {
		goto L712
	}
L712:
	;
	if v1592 == int32(0) {
		v2076 = v2051
		goto L710
	} else {
		goto L713
	}
L713:
	;
	v2058 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 2))))
	if l5 == v1592 {
		goto L714
	} else {
		goto L715
	}
L714:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2058) {
		v2076 = v2051
		goto L710
	} else {
		goto L722
	}
L715:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2058) {
		goto L714
	} else {
		goto L716
	}
L716:
	;
	v2063 = F_sp_div_2(m, v1592, l5, int32(0), v1592)
	mBase = m.M
	if v2063 != 0 {
		v2076 = v2063
		goto L710
	} else {
		goto L717
	}
L717:
	;
	v2064 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 2))))
	if v2064 == int32(0) {
		goto L718
	} else {
		goto L719
	}
L718:
	;
	v2080 = int32(0)
	goto L709
L719:
	;
	goto L720
L720:
	;
	v2069 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 1))))
	v2070 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))))
	if v2069 == v2070 {
		v2076 = int32(0)
		goto L710
	} else {
		goto L721
	}
L721:
	;
	v2072 = F_sp_add(m, v1592, l5, v1592)
	mBase = m.M
	v2080 = v2072
	goto L709
L722:
	;
	v2075 = F__sp_mod(m, v1592, l5, v1592)
	mBase = m.M
	v2076 = v2075
	goto L710
L723:
	;
	v2153 = int32(-117)
	goto L539
L724:
	;
	goto L725
L725:
	;
	v2086 = int32(-98)
	if v1333 == int32(0) {
		v2121 = v2086
		goto L727
	} else {
		goto L728
	}
L726:
	;
	if v2121 != 0 {
		v2153 = int32(-117)
		goto L539
	} else {
		goto L742
	}
L727:
	;
	goto L726
L728:
	;
	if v1592 == int32(0) {
		v2121 = v2086
		goto L727
	} else {
		goto L729
	}
L729:
	;
	if v1333 == int32(0) {
		v2121 = v2086
		goto L727
	} else {
		goto L730
	}
L730:
	;
	v2093 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2, 2))))
	v2094 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 2))))
	v2095 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))))
	if base.Ui32(v2093) < base.Ui32(v2094+v2095) {
		v2121 = v2086
		goto L727
	} else {
		goto L731
	}
L731:
	;
	if v2094 != 0 {
		goto L733
	} else {
		goto L734
	}
L732:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))) = uint8(v2118)
	v2121 = int32(0)
	goto L727
L733:
	;
	v2099 = v2095
	goto L735
L734:
	;
	v2099 = int32(0)
	goto L735
L735:
	;
	if v2099 == int32(0) {
		goto L736
	} else {
		goto L737
	}
L736:
	;
	v2102 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))) = uint16(v2102)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 8, 4))) = v2102
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))) = uint8(v2102)
	v2118 = v2102
	goto L732
L737:
	;
	goto L738
L738:
	;
	v2109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))))
	v2110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 1))))
	F__sp_mul(m, v1333, v1592, v1333)
	mBase = m.M
	v2114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))))
	if v2114 != 0 {
		goto L739
	} else {
		goto L740
	}
L739:
	;
	v2115 = v2109 ^ v2110
	goto L741
L740:
	;
	v2115 = int32(0)
	goto L741
L741:
	;
	v2118 = v2115
	goto L732
L742:
	;
	v2125 = int32(0)
	v2126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 12, 4)))
	v2130 = int32(-98)
	if v1333 == v2125 {
		v2150 = v2130
		goto L744
	} else {
		goto L745
	}
L743:
	;
	if v2150 != 0 {
		goto L751
	} else {
		goto L752
	}
L744:
	;
	goto L743
L745:
	;
	if l5 == int32(0) {
		v2150 = v2130
		goto L744
	} else {
		goto L746
	}
L746:
	;
	v2135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v2135 == int32(0) {
		v2150 = v2130
		goto L744
	} else {
		goto L747
	}
L747:
	;
	v2138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))))
	if v2138 == int32(1) {
		v2150 = v2130
		goto L744
	} else {
		goto L748
	}
L748:
	;
	v2141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))))
	if v2141 == int32(1) {
		v2150 = v2130
		goto L744
	} else {
		goto L749
	}
L749:
	;
	v2144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2, 2))))
	if base.Ui32(v2144) <= base.Ui32(v2135<<(uint(int32(1))%32)) {
		v2150 = v2130
		goto L744
	} else {
		goto L750
	}
L750:
	;
	F__sp_mont_red(m, v1333, l5, v2126, int32(1))
	mBase = m.M
	v2150 = int32(0)
	goto L744
L751:
	;
	v2152 = int32(-117)
	goto L753
L752:
	;
	v2152 = v2125
	goto L753
L753:
	;
	v2153 = v2152
	goto L539
L754:
	;
	if v1583 != 0 {
		goto L781
	} else {
		goto L782
	}
L755:
	;
	v2159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 2, 2))))
	v2161 = v2159 << (uint(int32(2)) % 32)
	v2162 = base.AtomicFence(m)
	v2164 = v1592 + int32(8)
	if v2164&int32(3) == int32(0) {
		v2207 = v2161
		v2208 = v2164
		goto L759
	} else {
		goto L760
	}
L756:
	;
	goto L757
L757:
	;
	goto L754
L758:
	;
	v2231 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 2))) = uint16(v2231)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 8, 4))) = v2231
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 1))) = uint8(v2231)
	goto L757
L759:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2207) {
		goto L771
	} else {
		goto L772
	}
L760:
	;
	if v2159 == int32(0) {
		goto L758
	} else {
		goto L761
	}
L761:
	;
	v2171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 8, 1))) = uint8(v2171)
	v2174 = v1592 + int32(9)
	if v2174&int32(3) == v2171 {
		goto L762
	} else {
		goto L763
	}
L762:
	;
	v2207 = v2161 - int32(1)
	v2208 = v2174
	goto L759
L763:
	;
	goto L764
L764:
	;
	v2181 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 9, 1))) = uint8(v2181)
	v2184 = v1592 + int32(10)
	if v2184&int32(3) == v2181 {
		goto L765
	} else {
		goto L766
	}
L765:
	;
	v2207 = v2161 - int32(2)
	v2208 = v2184
	goto L759
L766:
	;
	goto L767
L767:
	;
	v2191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 10, 1))) = uint8(v2191)
	v2194 = v1592 + int32(11)
	if v2194&int32(3) == v2191 {
		goto L768
	} else {
		goto L769
	}
L768:
	;
	v2207 = v2161 - int32(3)
	v2208 = v2194
	goto L759
L769:
	;
	goto L770
L770:
	;
	v2201 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 11, 1))) = uint8(v2201)
	v2207 = v2161 - int32(4)
	v2208 = v1592 + int32(12)
	goto L759
L771:
	;
	v2212 = v2207 & int32(-4)
	if v2212 != 0 {
		goto L774
	} else {
		goto L775
	}
L772:
	;
	v2218 = v2207
	v2219 = v2208
	goto L773
L773:
	;
	if v2218 == int32(0) {
		goto L777
	} else {
		goto L778
	}
L774:
	;
	base.MemoryFill(m, v2208, int32(0), v2212)
	goto L776
L775:
	;
	goto L776
L776:
	;
	v2218 = v2207 & int32(3)
	v2219 = v2208 + v2212
	goto L773
L777:
	;
	v2227 = base.AtomicFence(m)
	goto L758
L778:
	;
	if v2218 == int32(0) {
		goto L777
	} else {
		goto L779
	}
L779:
	;
	base.MemoryFill(m, v2219, int32(0), v2218)
	goto L777
L780:
	;
	m.G0 = v1572 + int32(16)
	if v2153 != 0 {
		v2439 = v2153
		goto L487
	} else {
		goto L806
	}
L781:
	;
	v2243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 2, 2))))
	v2245 = v2243 << (uint(int32(2)) % 32)
	v2246 = base.AtomicFence(m)
	v2248 = v1583 + int32(8)
	if v2248&int32(3) == int32(0) {
		v2291 = v2245
		v2292 = v2248
		goto L785
	} else {
		goto L786
	}
L782:
	;
	goto L783
L783:
	;
	goto L780
L784:
	;
	v2315 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 2))) = uint16(v2315)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 8, 4))) = v2315
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 4, 1))) = uint8(v2315)
	goto L783
L785:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2291) {
		goto L797
	} else {
		goto L798
	}
L786:
	;
	if v2243 == int32(0) {
		goto L784
	} else {
		goto L787
	}
L787:
	;
	v2255 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 8, 1))) = uint8(v2255)
	v2258 = v1583 + int32(9)
	if v2258&int32(3) == v2255 {
		goto L788
	} else {
		goto L789
	}
L788:
	;
	v2291 = v2245 - int32(1)
	v2292 = v2258
	goto L785
L789:
	;
	goto L790
L790:
	;
	v2265 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 9, 1))) = uint8(v2265)
	v2268 = v1583 + int32(10)
	if v2268&int32(3) == v2265 {
		goto L791
	} else {
		goto L792
	}
L791:
	;
	v2291 = v2245 - int32(2)
	v2292 = v2268
	goto L785
L792:
	;
	goto L793
L793:
	;
	v2275 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 10, 1))) = uint8(v2275)
	v2278 = v1583 + int32(11)
	if v2278&int32(3) == v2275 {
		goto L794
	} else {
		goto L795
	}
L794:
	;
	v2291 = v2245 - int32(3)
	v2292 = v2278
	goto L785
L795:
	;
	goto L796
L796:
	;
	v2285 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 11, 1))) = uint8(v2285)
	v2291 = v2245 - int32(4)
	v2292 = v1583 + int32(12)
	goto L785
L797:
	;
	v2296 = v2291 & int32(-4)
	if v2296 != 0 {
		goto L800
	} else {
		goto L801
	}
L798:
	;
	v2302 = v2291
	v2303 = v2292
	goto L799
L799:
	;
	if v2302 == int32(0) {
		goto L803
	} else {
		goto L804
	}
L800:
	;
	base.MemoryFill(m, v2292, int32(0), v2296)
	goto L802
L801:
	;
	goto L802
L802:
	;
	v2302 = v2291 & int32(3)
	v2303 = v2292 + v2296
	goto L799
L803:
	;
	v2311 = base.AtomicFence(m)
	goto L784
L804:
	;
	if v2302 == int32(0) {
		goto L803
	} else {
		goto L805
	}
L805:
	;
	base.MemoryFill(m, v2303, int32(0), v2302)
	goto L803
L806:
	;
	goto L527
L807:
	;
	if v2428 != 0 {
		goto L821
	} else {
		goto L822
	}
L808:
	;
	goto L807
L809:
	;
	if l2 == int32(0) {
		v2428 = v2346
		goto L808
	} else {
		goto L810
	}
L810:
	;
	if v2335 < int32(0) {
		v2428 = v2346
		goto L808
	} else {
		goto L811
	}
L811:
	;
	v2353 = int32(0)
	if v2335 == v2353 {
		v2428 = v2353
		goto L808
	} else {
		goto L812
	}
L812:
	;
	v2363 = int32(255)
	v2364 = v2335 - int32(4)
	v2365 = v2334
	goto L814
L813:
	;
	v2428 = int32(0)
	goto L808
L814:
	;
	v2371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))))
	v2372 = l2 + v2364
	v2375 = int32(2)
	v2378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333+int32(8)+v2365<<(uint(v2375)%32))), 0, 4)))
	v2379 = v2378 & v2363
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2372+int32(3))), 0, 1))) = uint8(v2379)
	v2387 = int32(base.Ui32(v2371-v2365-v2375)>>(uint(int32(31))%32)) - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2345)), 15, 1))) = uint8(v2387)
	if v2364 == int32(-3) {
		goto L816
	} else {
		goto L817
	}
L815:
	;
	v2420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2345)), 15, 1))))
	goto L813
L816:
	;
	goto L815
L817:
	;
	v2395 = int32(base.Ui32(v2378)>>(uint(int32(8))%32)) & v2363
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2372+int32(2))), 0, 1))) = uint8(v2395)
	if v2364 == int32(-2) {
		goto L816
	} else {
		goto L818
	}
L818:
	;
	v2403 = int32(base.Ui32(v2378)>>(uint(int32(16))%32)) & v2363
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2372+int32(1))), 0, 1))) = uint8(v2403)
	if v2364 == int32(-1) {
		goto L816
	} else {
		goto L819
	}
L819:
	;
	v2409 = int32(base.Ui32(v2378)>>(uint(int32(24))%32)) & v2363
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2372)), 0, 1))) = uint8(v2409)
	v2411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2345)), 15, 1))))
	v2412 = v2363 & v2411
	v2417 = v2364 - int32(4)
	if v2417 != int32(-4) {
		v2363 = v2412
		v2364 = v2417
		v2365 = v2412&int32(1) + v2365
		goto L814
	} else {
		goto L820
	}
L820:
	;
	goto L813
L821:
	;
	v2435 = int32(-113)
	goto L823
L822:
	;
	v2435 = v2334
	goto L823
L823:
	;
	v2439 = v2435
	goto L487
L824:
	;
	m.G0 = v1325
	v2531 = v2439
	goto L35
L825:
	;
	v2445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 2, 2))))
	v2447 = v2445 << (uint(int32(2)) % 32)
	v2448 = base.AtomicFence(m)
	v2450 = v1333 + int32(8)
	if v2450&int32(3) == int32(0) {
		v2493 = v2447
		v2494 = v2450
		goto L829
	} else {
		goto L830
	}
L826:
	;
	goto L827
L827:
	;
	goto L824
L828:
	;
	v2517 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 2))) = uint16(v2517)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 8, 4))) = v2517
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 1))) = uint8(v2517)
	goto L827
L829:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2493) {
		goto L841
	} else {
		goto L842
	}
L830:
	;
	if v2445 == int32(0) {
		goto L828
	} else {
		goto L831
	}
L831:
	;
	v2457 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 8, 1))) = uint8(v2457)
	v2460 = v1333 + int32(9)
	if v2460&int32(3) == v2457 {
		goto L832
	} else {
		goto L833
	}
L832:
	;
	v2493 = v2447 - int32(1)
	v2494 = v2460
	goto L829
L833:
	;
	goto L834
L834:
	;
	v2467 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 9, 1))) = uint8(v2467)
	v2470 = v1333 + int32(10)
	if v2470&int32(3) == v2467 {
		goto L835
	} else {
		goto L836
	}
L835:
	;
	v2493 = v2447 - int32(2)
	v2494 = v2470
	goto L829
L836:
	;
	goto L837
L837:
	;
	v2477 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 10, 1))) = uint8(v2477)
	v2480 = v1333 + int32(11)
	if v2480&int32(3) == v2477 {
		goto L838
	} else {
		goto L839
	}
L838:
	;
	v2493 = v2447 - int32(3)
	v2494 = v2480
	goto L829
L839:
	;
	goto L840
L840:
	;
	v2487 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 11, 1))) = uint8(v2487)
	v2493 = v2447 - int32(4)
	v2494 = v1333 + int32(12)
	goto L829
L841:
	;
	v2498 = v2493 & int32(-4)
	if v2498 != 0 {
		goto L844
	} else {
		goto L845
	}
L842:
	;
	v2504 = v2493
	v2505 = v2494
	goto L843
L843:
	;
	if v2504 == int32(0) {
		goto L847
	} else {
		goto L848
	}
L844:
	;
	base.MemoryFill(m, v2494, int32(0), v2498)
	goto L846
L845:
	;
	goto L846
L846:
	;
	v2504 = v2493 & int32(3)
	v2505 = v2494 + v2498
	goto L843
L847:
	;
	v2513 = base.AtomicFence(m)
	goto L828
L848:
	;
	if v2504 == int32(0) {
		goto L847
	} else {
		goto L849
	}
L849:
	;
	base.MemoryFill(m, v2505, int32(0), v2504)
	goto L847
L850:
	;
	if v2531 == int32(-108) {
		v2644 = v2531
		goto L1
	} else {
		goto L851
	}
L851:
	;
	v2540 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16492, 4))) = v2540
	v2542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	if v2542 == v2540 {
		goto L852
	} else {
		goto L853
	}
L852:
	;
	v2627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16504, 1))))
	if v2627 != 0 {
		goto L879
	} else {
		goto L880
	}
L853:
	;
	v2545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4)))
	if v2545 == int32(0) {
		goto L852
	} else {
		goto L854
	}
L854:
	;
	v2548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16488, 4)))
	if v2548&int32(-2) != int32(2) {
		goto L852
	} else {
		goto L855
	}
L855:
	;
	v2553 = base.AtomicFence(m)
	if v2542&int32(3) == int32(0) {
		v2600 = v2545
		v2602 = v2542
		goto L856
	} else {
		goto L857
	}
L856:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2600) {
		goto L870
	} else {
		goto L871
	}
L857:
	;
	v2558 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2542)), 0, 1))) = uint8(v2558)
	v2560 = int32(1)
	v2561 = v2545 - v2560
	v2563 = v2542 + v2560
	if v2563&int32(3) == v2558 {
		goto L858
	} else {
		goto L859
	}
L858:
	;
	v2600 = v2561
	v2602 = v2563
	goto L856
L859:
	;
	goto L860
L860:
	;
	if v2561 == int32(0) {
		goto L852
	} else {
		goto L861
	}
L861:
	;
	v2570 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2542)), 1, 1))) = uint8(v2570)
	v2572 = int32(2)
	v2573 = v2545 - v2572
	v2575 = v2542 + v2572
	if v2575&int32(3) == v2570 {
		goto L862
	} else {
		goto L863
	}
L862:
	;
	v2600 = v2573
	v2602 = v2575
	goto L856
L863:
	;
	goto L864
L864:
	;
	if v2573 == int32(0) {
		goto L852
	} else {
		goto L865
	}
L865:
	;
	v2582 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2542)), 2, 1))) = uint8(v2582)
	v2584 = int32(3)
	v2585 = v2545 - v2584
	v2587 = v2542 + v2584
	if v2587&v2584 == v2582 {
		goto L866
	} else {
		goto L867
	}
L866:
	;
	v2600 = v2585
	v2602 = v2587
	goto L856
L867:
	;
	goto L868
L868:
	;
	if v2585 == int32(0) {
		goto L852
	} else {
		goto L869
	}
L869:
	;
	v2594 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2542)), 3, 1))) = uint8(v2594)
	v2596 = int32(4)
	v2600 = v2545 - v2596
	v2602 = v2542 + v2596
	goto L856
L870:
	;
	v2607 = v2600 & int32(-4)
	if v2607 != 0 {
		goto L873
	} else {
		goto L874
	}
L871:
	;
	v2613 = v2600
	v2614 = v2602
	goto L872
L872:
	;
	if v2613 == int32(0) {
		goto L876
	} else {
		goto L877
	}
L873:
	;
	base.MemoryFill(m, v2602, int32(0), v2607)
	goto L875
L874:
	;
	goto L875
L875:
	;
	v2613 = v2600 & int32(3)
	v2614 = v2602 + v2607
	goto L872
L876:
	;
	v2622 = base.AtomicFence(m)
	goto L852
L877:
	;
	if v2613 == int32(0) {
		goto L876
	} else {
		goto L878
	}
L878:
	;
	base.MemoryFill(m, v2614, int32(0), v2613)
	goto L876
L879:
	;
	v2628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	if v2628 != 0 {
		goto L882
	} else {
		goto L883
	}
L880:
	;
	goto L881
L881:
	;
	v2634 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4))) = v2634
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4))) = v2634
	v2644 = v2531
	goto L1
L882:
	;
	F_wolfSSL_Free(m, v2628)
	mBase = m.M
	v2630 = m.ExcPending
	if v2630 != 0 {
		goto L530
	} else {
		goto L885
	}
L883:
	;
	goto L884
L884:
	;
	v2631 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16504, 1))) = uint8(v2631)
	goto L881
L885:
	;
	goto L884
}
func F_wc_RsaPrivateDecryptInline_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	if l3 == int32(0) {
		return int32(-173)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16500, 4)))
		v18 = F_RsaPrivateDecryptEx(m, l0, l1, l0, l1, l2, l3, int32(3), int32(2), l4, l5, l6, l7, l8, int32(0), v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			return v18
		}
	}
}
func F_wc_RsaPrivateKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	if l2 == int32(0) {
		return int32(-173)
	} else {
		v11 = m.G0
		v13 = v11 - int32(304)
		m.G0 = v13
		v15 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v15)
		if l0 == int32(0) {
			v98 = int32(0)
			base.MemoryFill(m, v13+int32(16), v98, int32(280))
			v105 = int32(-173)
			v106 = base.B2i32(l2 != v98)
			v107 = int32(1)
		} else {
			if l1 == int32(0) {
				v98 = int32(0)
				base.MemoryFill(m, v13+int32(16), v98, int32(280))
				v105 = int32(-173)
				v106 = base.B2i32(l2 != v98)
				v107 = int32(1)
			} else {
				if l2 == int32(0) {
					v98 = int32(0)
					base.MemoryFill(m, v13+int32(16), v98, int32(280))
					v105 = int32(-173)
					v106 = base.B2i32(l2 != v98)
					v107 = int32(1)
				} else {
					v25 = int32(0)
					v26 = F_ToTraditionalInline_ex2(m, l0, l1, l3, v13+int32(8), v25)
					mBase = m.M
					base.MemoryFill(m, v13+int32(16), v25, int32(280))
					v32 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 1))) = uint8(v32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v13 + int32(15)
					if l2 != 0 {
						v37 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 1))) = uint8(v37)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 1))) = uint8(v37)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 1))) = uint8(v37)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 180, 1))) = uint8(v37)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 208, 1))) = uint8(v37)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 1))) = uint8(v37)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 264, 1))) = uint8(v37)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = l2 + v52
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536612, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4))) = l2 + v56
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536616, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 4))) = l2 + v60
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536620, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = l2 + v64
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536624, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 192, 4))) = l2 + v68
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536628, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 220, 4))) = l2 + v72
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 292, 1))) = uint8(v37)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536632, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 248, 4))) = l2 + v78
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536636, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 276, 4))) = l2 + v82
					} else {
					}
					v91 = int32(1)
					v92 = F_GetASN_Items(m, int32(15942032), v13+int32(16), int32(10), v91, l0, l1, l3)
					mBase = m.M
					v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
					v105 = v92
					v106 = base.B2i32(l2 != int32(0))
					v107 = base.B2i32(base.Ui32(v91) < base.Ui32(v93))
				}
			}
		}
		if v107&int32(1) != 0 {
			v111 = int32(-140)
		} else {
			v111 = v105
		}
		if v105 != 0 {
			v112 = v105
		} else {
			v112 = v111
		}
		if v106 == int32(0) {
			if v112 != 0 {
			} else {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v118
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4)))
				v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v120-v118))), 0, 1))))
				if v123 != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v118 - int32(1)
				}
			}
		} else {
			if v112 != 0 {
				if v112 != 0 {
				} else {
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v118
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4)))
					v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v120-v118))), 0, 1))))
					if v123 != 0 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v118 - int32(1)
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16488, 4))) = int32(1)
			}
		}
		m.G0 = v13 + int32(304)
		return v112
	}
}
func F_wc_RsaPrivateKeyValidate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	v6 = m.G0
	v8 = v6 - int32(304)
	m.G0 = v8
	v10 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v10)
	if l0 == int32(0) {
		base.MemoryFill(m, v8+int32(16), int32(0), int32(280))
		v166 = int32(-173)
		v167 = int32(1)
	} else {
		if l1 == int32(0) {
			base.MemoryFill(m, v8+int32(16), int32(0), int32(280))
			v166 = int32(-173)
			v167 = int32(1)
		} else {
			if l2 == int32(0) {
				base.MemoryFill(m, v8+int32(16), int32(0), int32(280))
				v166 = int32(-173)
				v167 = int32(1)
			} else {
				v20 = int32(0)
				v23 = m.G0
				v25 = v23 - int32(288)
				m.G0 = v25
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 31, 1))) = uint8(v20)
				if l0 == v20 {
				} else {
					if l1 == int32(0) {
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4))) = v34
						v37 = v25 + int32(32)
						v38 = int32(0)
						base.MemoryFill(m, v37, v38, int32(252))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 160, 4))) = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 4))) = int32(2)
						v45 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 1))) = uint8(v45)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 4))) = v25 + int32(31)
						v57 = F_GetASN_Items(m, int32(15940496), v37, int32(9), v45, l0, v25+int32(24), l3)
						mBase = m.M
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 31, 1))))
						if base.Ui32(v45) < base.Ui32(v60) {
							v63 = int32(-140)
						} else {
							v63 = v38
						}
						if v57 != 0 {
							v64 = v57
						} else {
							v64 = v63
						}
						if v64 != 0 {
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 136, 4)))
							if v57 != 0 {
								v67 = int32(9)
							} else {
								v67 = v66
							}
							if v67 <= int32(2058777634) {
								switch v67 - int32(2025223203) {
								case 0:
									v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 197, 1))))
									if v82 == int32(0) {
									} else {
										v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 169, 1))))
										if v85 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
										} else {
										}
									}
								case 1, 2, 3, 4:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
								case 5:
									v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 225, 1))))
									if v89 == int32(0) {
										v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 197, 1))))
										if v94 != 0 {
											v95 = int32(-140)
										} else {
											v95 = int32(0)
										}
										if v95 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
										} else {
										}
									} else {
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 200, 4)))
										v99 = l0 + v98
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 208, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 204, 4)))
										v110 = F_DecodeRsaPssParams(m, v99, v100+(v101-v99), v25+int32(20), v25+int32(16), v25+int32(12))
										mBase = m.M
										if v110 != 0 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
										}
									}
								default:
									if v67 != int32(826901527) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
									} else {
										v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 197, 1))))
										if v115 != 0 {
											v116 = int32(-140)
										} else {
											v116 = int32(0)
										}
										if v116 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
										} else {
										}
									}
								}
							} else {
								if v67 == int32(2058777635) {
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 197, 1))))
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 169, 1))))
									if v121|v122 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
									} else {
									}
								} else {
									if v67 != int32(2140104148) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
									} else {
										v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 197, 1))))
										v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 169, 1))))
										if v76|v77 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v67
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 - l0
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
										} else {
										}
									}
								}
							}
						}
					}
				}
				m.G0 = v25 + int32(288)
				v141 = v8 + int32(16)
				base.MemoryFill(m, v141, int32(0), int32(280))
				v145 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 1))) = uint8(v145)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v8 + int32(15)
				v155 = F_GetASN_Items(m, int32(15942032), v141, int32(10), v145, l0, l1, l3)
				mBase = m.M
				v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
				v166 = v155
				v167 = base.B2i32(base.Ui32(v145) < base.Ui32(v156))
			}
		}
	}
	if v167&int32(1) != 0 {
		v171 = int32(-140)
	} else {
		v171 = v166
	}
	if v166 != 0 {
		v172 = v166
	} else {
		v172 = v171
	}
	if v172 != 0 {
	} else {
		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v173
		v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 4)))
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v175-v173))), 0, 1))))
		if v178 != 0 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v173 - int32(1)
		}
	}
	m.G0 = v8 + int32(304)
	return v172
}
func F_wc_RsaPublicEncrypt_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v12 = int32(0)
	v15 = F_RsaPublicEncryptEx(m, l0, l1, l2, l3, l4, v12, int32(2), l6, l7, l8, l9, l10, v12, l5)
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
func F_wc_SetIssuerBuffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	v4 = int32(0)
	if l0 == v4 {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2204, 4))) = int32(0)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4)))
		if l1 != v11 {
			v13 = F_wc_SetCert_LoadDer(m, l0, l1, l2)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 < int32(0) {
					v37 = v13
					return v37
				} else {
					v19 = v13
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
					F_SetNameFromDcert(m, l0+int32(32), v22)
					mBase = m.M
					v24 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4))) = v24
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
					if v26 == v24 {
						v37 = v19
						return v37
					} else {
						F_FreeDecodedCert(m, v26)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
							if v31 != 0 {
								F_wolfSSL_Free(m, v31)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
									v37 = v19
									return v37
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
								v37 = v19
								return v37
							}
						}
					}
				}
			}
		} else {
			v19 = v4
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
			F_SetNameFromDcert(m, l0+int32(32), v22)
			mBase = m.M
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4))) = v24
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
			if v26 == v24 {
				v37 = v19
				return v37
			} else {
				F_FreeDecodedCert(m, v26)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
					if v31 != 0 {
						F_wolfSSL_Free(m, v31)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
							v37 = v19
							return v37
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
						v37 = v19
						return v37
					}
				}
			}
		}
	}
}
func F_wc_SetMutexCb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998140, 0, 4))) = l0
	return int32(0)
}
func F_wc_Sha224Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v99 int32
	_ = v99
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v124 int64
	_ = v124
	var v126 int32
	_ = v126
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	if v9 == int32(0) {
		v26 = int32(-173)
	} else {
		v14 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4))) = v14
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = int64(0)
		v18, v18__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, v9, int32(16), v18, v18__h)
		v21, v21__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		base.Simd_p_v128_store(m, v9, v14, v21, v21__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4))) = l3
		v26 = v14
	}
	if v26 == int32(0) {
		v29 = F_wc_Sha256Update(m, v9, l0, l1)
		mBase = m.M
		if v29 == int32(0) {
			v33 = int32(-173)
			if v9 == int32(0) {
				v141 = v33
			} else {
				if l2 == int32(0) {
					v141 = v33
				} else {
					v38 = F_Sha256Final(m, v9)
					mBase = m.M
					if v38 != 0 {
						v141 = v38
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
						v40 = int32(16)
						v43 = int32(-16711936)
						v45 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(base.Ui32((v39^base.I32_rotr(v39, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v39, v45)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(base.Ui32((v51^base.I32_rotr(v51, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v51, v45)
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(base.Ui32((v63^base.I32_rotr(v63, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v63, v45)
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(base.Ui32((v75^base.I32_rotr(v75, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v75, v45)
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(base.Ui32((v87^base.I32_rotr(v87, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v87, v45)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(base.Ui32((v99^base.I32_rotr(v99, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v99, v45)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
						v121 = int32(base.Ui32((v111^base.I32_rotr(v111, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v111, v45)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v121
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v121
						v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v124
						v126 = int32(0)
						base.Simd_p_fx0(m, v9, l2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4))) = v126
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = int64(0)
						v135, v135__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
						base.Simd_p_v128_store(m, v9, v126, v135, v135__h)
						v138, v138__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
						base.Simd_p_v128_store(m, v9, v40, v138, v138__h)
						v141 = v126
					}
				}
			}
			v142 = v141
		} else {
			v142 = v29
		}
		if v9 != 0 {
			v145 = base.AtomicFence(m)
			v147 = v9 & int32(3)
			if v147 == int32(0) {
				base.MemoryFill(m, v9, int32(0), int32(112))
			} else {
				v154 = int32(4) - v147
				if v154 != 0 {
					base.MemoryFill(m, v9, int32(0), v154)
				} else {
				}
				v157 = v9 + v154
				v158 = int32(0)
				base.MemoryFill(m, v157, v158, int32(108))
				if v147 == v158 {
				} else {
					if v147 == int32(0) {
					} else {
						base.MemoryFill(m, v157+int32(108), int32(0), v147)
					}
				}
			}
			v171 = base.AtomicFence(m)
		} else {
		}
		v175 = v142
	} else {
		v175 = v26
	}
	m.G0 = v9 + int32(112)
	return v175
}
func F_wc_ShaUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v120 int32
	_ = v120
	var v132 int32
	_ = v132
	var v144 int32
	_ = v144
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v192 int32
	_ = v192
	var v204 int32
	_ = v204
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v695 int32
	_ = v695
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v732 int32
	_ = v732
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v755 int32
	_ = v755
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v792 int32
	_ = v792
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v815 int32
	_ = v815
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v842 int32
	_ = v842
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v862 int32
	_ = v862
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v899 int32
	_ = v899
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v918 int32
	_ = v918
	var v929 int32
	_ = v929
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v954 int32
	_ = v954
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v973 int32
	_ = v973
	var v984 int32
	_ = v984
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v1009 int32
	_ = v1009
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1028 int32
	_ = v1028
	var v1039 int32
	_ = v1039
	var v1044 int32
	_ = v1044
	var v1046 int32
	_ = v1046
	var v1049 int32
	_ = v1049
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1073 int32
	_ = v1073
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1096 int32
	_ = v1096
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1136 int32
	_ = v1136
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1161 int32
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1171 int32
	_ = v1171
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1201 int32
	_ = v1201
	var v1206 int32
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1211 int32
	_ = v1211
	var v1226 int32
	_ = v1226
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1266 int32
	_ = v1266
	var v1271 int32
	_ = v1271
	var v1273 int32
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1291 int32
	_ = v1291
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1327 int32
	_ = v1327
	var v1329 int32
	_ = v1329
	var v1341 int32
	_ = v1341
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1361 int32
	_ = v1361
	var v1365 int32
	_ = v1365
	var v1367 int32
	_ = v1367
	var v1379 int32
	_ = v1379
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1388 int32
	_ = v1388
	var v1398 int32
	_ = v1398
	var v1409 int32
	_ = v1409
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1434 int32
	_ = v1434
	var v1439 int32
	_ = v1439
	var v1441 int32
	_ = v1441
	var v1443 int32
	_ = v1443
	var v1449 int32
	_ = v1449
	var v1458 int32
	_ = v1458
	var v1469 int32
	_ = v1469
	var v1474 int32
	_ = v1474
	var v1476 int32
	_ = v1476
	var v1480 int32
	_ = v1480
	var v1482 int32
	_ = v1482
	var v1490 int32
	_ = v1490
	var v1499 int32
	_ = v1499
	var v1504 int32
	_ = v1504
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1514 int32
	_ = v1514
	var v1523 int32
	_ = v1523
	var v1530 int32
	_ = v1530
	var v1539 int32
	_ = v1539
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1553 int32
	_ = v1553
	var v1556 int32
	_ = v1556
	var v1564 int32
	_ = v1564
	var v1566 int32
	_ = v1566
	var v1576 int32
	_ = v1576
	var v1584 int32
	_ = v1584
	var v1602 int32
	_ = v1602
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1630 int32
	_ = v1630
	var v1631 int32
	_ = v1631
	var v1636 int32
	_ = v1636
	var v1637, v1637__h uint64
	_, _ = v1637, v1637__h
	var v1640 int32
	_ = v1640
	var v1641, v1641__h uint64
	_, _ = v1641, v1641__h
	var v1644 int32
	_ = v1644
	var v1645, v1645__h uint64
	_, _ = v1645, v1645__h
	var v1648 int32
	_ = v1648
	var v1649, v1649__h uint64
	_, _ = v1649, v1649__h
	var v1652 int32
	_ = v1652
	var v1656 int32
	_ = v1656
	var v1658 int32
	_ = v1658
	var v1664 int32
	_ = v1664
	var v1676 int32
	_ = v1676
	var v1688 int32
	_ = v1688
	var v1700 int32
	_ = v1700
	var v1712 int32
	_ = v1712
	var v1724 int32
	_ = v1724
	var v1736 int32
	_ = v1736
	var v1748 int32
	_ = v1748
	var v1760 int32
	_ = v1760
	var v1772 int32
	_ = v1772
	var v1784 int32
	_ = v1784
	var v1796 int32
	_ = v1796
	var v1808 int32
	_ = v1808
	var v1820 int32
	_ = v1820
	var v1832 int32
	_ = v1832
	var v1922 int32
	_ = v1922
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1929 int32
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1931 int32
	_ = v1931
	var v1932 int32
	_ = v1932
	var v1933 int32
	_ = v1933
	var v1938 int32
	_ = v1938
	var v1939 int32
	_ = v1939
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1946 int32
	_ = v1946
	var v1948 int32
	_ = v1948
	var v1953 int32
	_ = v1953
	var v1958 int32
	_ = v1958
	var v1960 int32
	_ = v1960
	var v1963 int32
	_ = v1963
	var v1964 int32
	_ = v1964
	var v1969 int32
	_ = v1969
	var v1970 int32
	_ = v1970
	var v1975 int32
	_ = v1975
	var v1978 int32
	_ = v1978
	var v1983 int32
	_ = v1983
	var v1988 int32
	_ = v1988
	var v1991 int32
	_ = v1991
	var v1992 int32
	_ = v1992
	var v1997 int32
	_ = v1997
	var v2002 int32
	_ = v2002
	var v2009 int32
	_ = v2009
	var v2012 int32
	_ = v2012
	var v2018 int32
	_ = v2018
	var v2023 int32
	_ = v2023
	var v2029 int32
	_ = v2029
	var v2034 int32
	_ = v2034
	var v2039 int32
	_ = v2039
	var v2044 int32
	_ = v2044
	var v2049 int32
	_ = v2049
	var v2054 int32
	_ = v2054
	var v2059 int32
	_ = v2059
	var v2062 int32
	_ = v2062
	var v2067 int32
	_ = v2067
	var v2072 int32
	_ = v2072
	var v2079 int32
	_ = v2079
	var v2082 int32
	_ = v2082
	var v2088 int32
	_ = v2088
	var v2093 int32
	_ = v2093
	var v2099 int32
	_ = v2099
	var v2104 int32
	_ = v2104
	var v2109 int32
	_ = v2109
	var v2114 int32
	_ = v2114
	var v2119 int32
	_ = v2119
	var v2124 int32
	_ = v2124
	var v2129 int32
	_ = v2129
	var v2132 int32
	_ = v2132
	var v2137 int32
	_ = v2137
	var v2142 int32
	_ = v2142
	var v2149 int32
	_ = v2149
	var v2152 int32
	_ = v2152
	var v2158 int32
	_ = v2158
	var v2163 int32
	_ = v2163
	var v2169 int32
	_ = v2169
	var v2174 int32
	_ = v2174
	var v2179 int32
	_ = v2179
	var v2184 int32
	_ = v2184
	var v2189 int32
	_ = v2189
	var v2194 int32
	_ = v2194
	var v2199 int32
	_ = v2199
	var v2202 int32
	_ = v2202
	var v2207 int32
	_ = v2207
	var v2212 int32
	_ = v2212
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2220 int32
	_ = v2220
	var v2224 int32
	_ = v2224
	var v2225 int32
	_ = v2225
	var v2226 int32
	_ = v2226
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2233 int32
	_ = v2233
	var v2234 int32
	_ = v2234
	var v2237 int32
	_ = v2237
	var v2248 int32
	_ = v2248
	var v2250 int32
	_ = v2250
	var v2264 int32
	_ = v2264
	var v2269 int32
	_ = v2269
	var v2271 int32
	_ = v2271
	var v2273 int32
	_ = v2273
	var v2287 int32
	_ = v2287
	var v2292 int32
	_ = v2292
	var v2294 int32
	_ = v2294
	var v2297 int32
	_ = v2297
	var v2308 int32
	_ = v2308
	var v2310 int32
	_ = v2310
	var v2324 int32
	_ = v2324
	var v2329 int32
	_ = v2329
	var v2331 int32
	_ = v2331
	var v2333 int32
	_ = v2333
	var v2347 int32
	_ = v2347
	var v2352 int32
	_ = v2352
	var v2354 int32
	_ = v2354
	var v2357 int32
	_ = v2357
	var v2368 int32
	_ = v2368
	var v2370 int32
	_ = v2370
	var v2384 int32
	_ = v2384
	var v2389 int32
	_ = v2389
	var v2391 int32
	_ = v2391
	var v2393 int32
	_ = v2393
	var v2407 int32
	_ = v2407
	var v2412 int32
	_ = v2412
	var v2414 int32
	_ = v2414
	var v2418 int32
	_ = v2418
	var v2420 int32
	_ = v2420
	var v2434 int32
	_ = v2434
	var v2439 int32
	_ = v2439
	var v2441 int32
	_ = v2441
	var v2443 int32
	_ = v2443
	var v2454 int32
	_ = v2454
	var v2466 int32
	_ = v2466
	var v2470 int32
	_ = v2470
	var v2471 int32
	_ = v2471
	var v2473 int32
	_ = v2473
	var v2477 int32
	_ = v2477
	var v2479 int32
	_ = v2479
	var v2491 int32
	_ = v2491
	var v2496 int32
	_ = v2496
	var v2498 int32
	_ = v2498
	var v2500 int32
	_ = v2500
	var v2510 int32
	_ = v2510
	var v2521 int32
	_ = v2521
	var v2526 int32
	_ = v2526
	var v2528 int32
	_ = v2528
	var v2532 int32
	_ = v2532
	var v2534 int32
	_ = v2534
	var v2546 int32
	_ = v2546
	var v2551 int32
	_ = v2551
	var v2553 int32
	_ = v2553
	var v2555 int32
	_ = v2555
	var v2565 int32
	_ = v2565
	var v2576 int32
	_ = v2576
	var v2581 int32
	_ = v2581
	var v2583 int32
	_ = v2583
	var v2587 int32
	_ = v2587
	var v2589 int32
	_ = v2589
	var v2601 int32
	_ = v2601
	var v2606 int32
	_ = v2606
	var v2608 int32
	_ = v2608
	var v2610 int32
	_ = v2610
	var v2620 int32
	_ = v2620
	var v2631 int32
	_ = v2631
	var v2636 int32
	_ = v2636
	var v2638 int32
	_ = v2638
	var v2641 int32
	_ = v2641
	var v2651 int32
	_ = v2651
	var v2653 int32
	_ = v2653
	var v2665 int32
	_ = v2665
	var v2670 int32
	_ = v2670
	var v2672 int32
	_ = v2672
	var v2675 int32
	_ = v2675
	var v2688 int32
	_ = v2688
	var v2692 int32
	_ = v2692
	var v2693 int32
	_ = v2693
	var v2695 int32
	_ = v2695
	var v2698 int32
	_ = v2698
	var v2710 int32
	_ = v2710
	var v2713 int32
	_ = v2713
	var v2728 int32
	_ = v2728
	var v2733 int32
	_ = v2733
	var v2735 int32
	_ = v2735
	var v2738 int32
	_ = v2738
	var v2753 int32
	_ = v2753
	var v2758 int32
	_ = v2758
	var v2760 int32
	_ = v2760
	var v2763 int32
	_ = v2763
	var v2775 int32
	_ = v2775
	var v2778 int32
	_ = v2778
	var v2793 int32
	_ = v2793
	var v2798 int32
	_ = v2798
	var v2800 int32
	_ = v2800
	var v2803 int32
	_ = v2803
	var v2818 int32
	_ = v2818
	var v2823 int32
	_ = v2823
	var v2825 int32
	_ = v2825
	var v2828 int32
	_ = v2828
	var v2840 int32
	_ = v2840
	var v2843 int32
	_ = v2843
	var v2858 int32
	_ = v2858
	var v2863 int32
	_ = v2863
	var v2865 int32
	_ = v2865
	var v2868 int32
	_ = v2868
	var v2883 int32
	_ = v2883
	var v2888 int32
	_ = v2888
	var v2890 int32
	_ = v2890
	var v2894 int32
	_ = v2894
	var v2896 int32
	_ = v2896
	var v2912 int32
	_ = v2912
	var v2917 int32
	_ = v2917
	var v2919 int32
	_ = v2919
	var v2921 int32
	_ = v2921
	var v2933 int32
	_ = v2933
	var v2946 int32
	_ = v2946
	var v2950 int32
	_ = v2950
	var v2951 int32
	_ = v2951
	var v2953 int32
	_ = v2953
	var v2957 int32
	_ = v2957
	var v2959 int32
	_ = v2959
	var v2971 int32
	_ = v2971
	var v2976 int32
	_ = v2976
	var v2978 int32
	_ = v2978
	var v2980 int32
	_ = v2980
	var v2990 int32
	_ = v2990
	var v3001 int32
	_ = v3001
	var v3006 int32
	_ = v3006
	var v3008 int32
	_ = v3008
	var v3012 int32
	_ = v3012
	var v3014 int32
	_ = v3014
	var v3026 int32
	_ = v3026
	var v3031 int32
	_ = v3031
	var v3033 int32
	_ = v3033
	var v3035 int32
	_ = v3035
	var v3041 int32
	_ = v3041
	var v3050 int32
	_ = v3050
	var v3061 int32
	_ = v3061
	var v3066 int32
	_ = v3066
	var v3068 int32
	_ = v3068
	var v3072 int32
	_ = v3072
	var v3074 int32
	_ = v3074
	var v3082 int32
	_ = v3082
	var v3091 int32
	_ = v3091
	var v3096 int32
	_ = v3096
	var v3098 int32
	_ = v3098
	var v3100 int32
	_ = v3100
	var v3106 int32
	_ = v3106
	var v3115 int32
	_ = v3115
	var v3122 int32
	_ = v3122
	var v3131 int32
	_ = v3131
	var v3136 int32
	_ = v3136
	var v3138 int32
	_ = v3138
	var v3145 int32
	_ = v3145
	var v3148 int32
	_ = v3148
	var v3156 int32
	_ = v3156
	var v3158 int32
	_ = v3158
	var v3168 int32
	_ = v3168
	var v3176 int32
	_ = v3176
	var v3194 int32
	_ = v3194
	var v3213 int32
	_ = v3213
	var v3214 int32
	_ = v3214
	var v3216 int32
	_ = v3216
	var v3220 int32
	_ = v3220
	var v3221 int32
	_ = v3221
	var v3242 int32
	_ = v3242
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v3242 = v12
	} else {
		if l2 != 0 {
			v16 = l1
		} else {
			v16 = int32(1)
		}
		if v16 == int32(0) {
			v3242 = v12
		} else {
			if l1|l2 == int32(0) {
				v3242 = int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if base.Ui32(int32(63)) < base.Ui32(v23) {
					v3242 = int32(-132)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v27 = v26 + l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v27
					if base.Ui32(v27) < base.Ui32(v26) {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v30 + int32(1)
					} else {
					}
					v35 = l0 + int32(12)
					if v23 == int32(0) {
						v1623 = l1
						v1624 = l2
					} else {
						v41 = int32(64) - v23
						if base.Ui32(v41) <= base.Ui32(l2) {
							v43 = int32(-1)
						} else {
							v43 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v43
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v51 = v45&v41 | l2&(v47^int32(-1))
						if v51 != 0 {
							base.MemoryCopy(m, v23+v35, l1, v51)
						} else {
						}
						v54 = v23 + v51
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v54
						v56 = l2 - v51
						v57 = l1 + v51
						if v54 != int32(64) {
							v1623 = v57
							v1624 = v56
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v61 = int32(16)
							v64 = int32(-16711936)
							v66 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v60^base.I32_rotr(v60, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v60, v66)
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v72^base.I32_rotr(v72, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v72, v66)
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v84^base.I32_rotr(v84, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v84, v66)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v96^base.I32_rotr(v96, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v96, v66)
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v108^base.I32_rotr(v108, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v108, v66)
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(base.Ui32((v120^base.I32_rotr(v120, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v120, v66)
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v132^base.I32_rotr(v132, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v132, v66)
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(base.Ui32((v144^base.I32_rotr(v144, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v144, v66)
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(base.Ui32((v156^base.I32_rotr(v156, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v156, v66)
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32((v168^base.I32_rotr(v168, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v168, v66)
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(base.Ui32((v180^base.I32_rotr(v180, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v180, v66)
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(base.Ui32((v192^base.I32_rotr(v192, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v192, v66)
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(base.Ui32((v204^base.I32_rotr(v204, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v204, v66)
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(base.Ui32((v216^base.I32_rotr(v216, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v216, v66)
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(base.Ui32((v228^base.I32_rotr(v228, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v228, v66)
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(base.Ui32((v240^base.I32_rotr(v240, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v240, v66)
							v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
							v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
							v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
							v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v337 = int32(1)
							v338 = base.I32_rotl(v330^(v331^(v332^v333)), v337)
							v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4)))
							v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
							v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
							v346 = base.I32_rotl(v338^(v339^(v340^v341)), v337)
							v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 4)))
							v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
							v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
							v354 = base.I32_rotl(v347^(v348^(v341^v349)), v337)
							v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
							v361 = base.I32_rotl(v331^v356^v347^v346, v337)
							v366 = base.I32_rotl(v361^(v339^v348^v354), v337)
							v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4)))
							v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
							v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
							v377 = base.I32_rotl(v371^(v372^v332^v368), v337)
							v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
							v383 = base.I32_rotl(v377^(v378^v340^v330), v337)
							v386 = base.I32_rotl(v368^v331^v338^v383, v337)
							v391 = base.I32_rotl(v386^(v330^v339^v346), v337)
							v396 = base.I32_rotl(v391^(v338^v347^v361), v337)
							v399 = base.I32_rotl(v346^v354^v366^v396, v337)
							v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4)))
							v405 = base.I32_rotl(v400^(v356^v372)^v354, v337)
							v410 = base.I32_rotl(v405^(v348^v378^v371), v337)
							v417 = base.I32_rotl(v347^v400^v405^v366, v337)
							v420 = base.I32_rotl(v410^(v354^v371)^v417, v337)
							v426 = base.I32_rotl(v405^v361^v417^v399, v337)
							v431 = base.I32_rotl(v426^(v366^v410^v420), v337)
							v437 = base.I32_rotl(v368^v400^v377^v410, v337)
							v442 = base.I32_rotl(v437^(v330^v371^v383), v337)
							v447 = base.I32_rotl(v442^(v338^v377^v386), v337)
							v452 = base.I32_rotl(v447^(v346^v383^v391), v337)
							v457 = base.I32_rotl(v452^(v361^v386^v396), v337)
							v462 = base.I32_rotl(v457^(v366^v391^v399), v337)
							v467 = base.I32_rotl(v462^(v396^v417^v426), v337)
							v470 = base.I32_rotl(v399^v420^v431^v467, v337)
							v475 = base.I32_rotl(v405^v377^v437^v420, v337)
							v480 = base.I32_rotl(v475^(v383^v410^v442), v337)
							v487 = base.I32_rotl(v417^v437^v475^v431, v337)
							v490 = base.I32_rotl(v480^(v420^v442)^v487, v337)
							v496 = base.I32_rotl(v426^v475^v487^v470, v337)
							v501 = base.I32_rotl(v496^(v431^v480^v490), v337)
							v507 = base.I32_rotl(v386^v437^v447^v480, v337)
							v512 = base.I32_rotl(v507^(v391^v442^v452), v337)
							v517 = base.I32_rotl(v512^(v396^v447^v457), v337)
							v522 = base.I32_rotl(v517^(v399^v452^v462), v337)
							v527 = base.I32_rotl(v522^(v426^v457^v467), v337)
							v532 = base.I32_rotl(v527^(v431^v462^v470), v337)
							v537 = base.I32_rotl(v532^(v467^v487^v496), v337)
							v540 = base.I32_rotl(v470^v490^v501^v537, v337)
							v545 = base.I32_rotl(v447^v475^v507^v490, v337)
							v550 = base.I32_rotl(v545^(v452^v480^v512), v337)
							v557 = base.I32_rotl(v487^v507^v545^v501, v337)
							v560 = base.I32_rotl(v550^(v490^v512)^v557, v337)
							v566 = base.I32_rotl(v496^v545^v557^v540, v337)
							v571 = base.I32_rotl(v566^(v501^v550^v560), v337)
							v577 = base.I32_rotl(v457^v507^v517^v550, v337)
							v582 = base.I32_rotl(v577^(v462^v512^v522), v337)
							v587 = base.I32_rotl(v582^(v467^v517^v527), v337)
							v592 = base.I32_rotl(v587^(v470^v522^v532), v337)
							v597 = base.I32_rotl(v592^(v496^v527^v537), v337)
							v602 = base.I32_rotl(v597^(v501^v532^v540), v337)
							v607 = base.I32_rotl(v602^(v537^v557^v566), v337)
							v610 = base.I32_rotl(v540^v560^v571^v607, v337)
							v615 = base.I32_rotl(v517^v545^v577^v560, v337)
							v620 = base.I32_rotl(v615^(v557^v577)^v571, v337)
							v625 = base.I32_rotl(v522^v550^v582^v615, v337)
							v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							v628 = int32(5)
							v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
							v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v639 = int32(1518500249)
							v640 = v626 + base.I32_rotl(v627, v628) + v333 + (v632&(v633^v634) ^ v633) + v639
							v641 = int32(30)
							v642 = base.I32_rotl(v640, v641)
							v645 = base.I32_rotl(v632, v641)
							v656 = v633 + ((v645^v634)&v627 ^ v634) + v349 + base.I32_rotl(v640, v628) + v639
							v658 = base.I32_rotl(v627, v641)
							v672 = v332 + v634 + (v640&(v645^v658) ^ v645) + base.I32_rotl(v656, v628) + v639
							v677 = v645 + v341 + (v656&(v642^v658) ^ v658) + base.I32_rotl(v672, v628) + v639
							v679 = base.I32_rotl(v672, v641)
							v681 = base.I32_rotl(v656, v641)
							v695 = v658 + v372 + (v672&(v642^v681) ^ v642) + base.I32_rotl(v677, v628) + v639
							v700 = v340 + v642 + (v677&(v679^v681) ^ v681) + base.I32_rotl(v695, v628) + v639
							v702 = base.I32_rotl(v700, v641)
							v705 = base.I32_rotl(v677, v641)
							v716 = v681 + v356 + (v695&(v679^v705) ^ v679) + base.I32_rotl(v700, v628) + v639
							v718 = base.I32_rotl(v695, v641)
							v732 = v679 + v378 + (v700&(v718^v705) ^ v705) + base.I32_rotl(v716, v628) + v639
							v737 = v331 + v705 + (v716&(v702^v718) ^ v718) + base.I32_rotl(v732, v628) + v639
							v739 = base.I32_rotl(v732, v641)
							v741 = base.I32_rotl(v716, v641)
							v755 = v718 + v348 + (v732&(v741^v702) ^ v702) + base.I32_rotl(v737, v628) + v639
							v760 = v368 + v702 + (v737&(v739^v741) ^ v741) + base.I32_rotl(v755, v628) + v639
							v762 = base.I32_rotl(v760, v641)
							v765 = base.I32_rotl(v737, v641)
							v776 = v741 + v339 + (v755&(v765^v739) ^ v739) + base.I32_rotl(v760, v628) + v639
							v778 = base.I32_rotl(v755, v641)
							v792 = v739 + v400 + (v760&(v778^v765) ^ v765) + base.I32_rotl(v776, v628) + v639
							v797 = v330 + v765 + (v776&(v762^v778) ^ v778) + base.I32_rotl(v792, v628) + v639
							v799 = base.I32_rotl(v792, v641)
							v801 = base.I32_rotl(v776, v641)
							v815 = v778 + v347 + (v792&(v762^v801) ^ v762) + base.I32_rotl(v797, v628) + v639
							v820 = v371 + v762 + (v797&(v799^v801) ^ v801) + base.I32_rotl(v815, v628) + v639
							v822 = base.I32_rotl(v820, v641)
							v826 = base.I32_rotl(v815, v641)
							v828 = base.I32_rotl(v797, v641)
							v842 = v338 + v801 + (v815&(v828^v799) ^ v799) + base.I32_rotl(v820, v628) + v639
							v847 = v354 + v799 + (v820&(v826^v828) ^ v828) + base.I32_rotl(v842, v628) + v639
							v849 = base.I32_rotl(v847, v641)
							v851 = base.I32_rotl(v842, v641)
							v862 = v828 + v377 + (v842&(v826^v822) ^ v826) + base.I32_rotl(v847, v628) + v639
							v874 = v826 + v346 + (v847&(v822^v851) ^ v822) + base.I32_rotl(v862, v628) + v639
							v878 = int32(1859775393)
							v879 = v405 + v822 + (v849 ^ v851 ^ v862) + base.I32_rotl(v874, v628) + v878
							v881 = base.I32_rotl(v879, v641)
							v885 = base.I32_rotl(v874, v641)
							v887 = base.I32_rotl(v862, v641)
							v899 = v851 + v383 + (v887 ^ v849 ^ v874) + base.I32_rotl(v879, v628) + v878
							v904 = v361 + v849 + (v885 ^ v887 ^ v879) + base.I32_rotl(v899, v628) + v878
							v906 = base.I32_rotl(v904, v641)
							v908 = base.I32_rotl(v899, v641)
							v918 = v887 + v410 + (v885 ^ v881 ^ v899) + base.I32_rotl(v904, v628) + v878
							v929 = v885 + v386 + (v881 ^ v908 ^ v904) + base.I32_rotl(v918, v628) + v878
							v934 = v366 + v881 + (v906 ^ v908 ^ v918) + base.I32_rotl(v929, v628) + v878
							v936 = base.I32_rotl(v934, v641)
							v940 = base.I32_rotl(v929, v641)
							v942 = base.I32_rotl(v918, v641)
							v954 = v908 + v437 + (v942 ^ v906 ^ v929) + base.I32_rotl(v934, v628) + v878
							v959 = v906 + v391 + (v940 ^ v942 ^ v934) + base.I32_rotl(v954, v628) + v878
							v961 = base.I32_rotl(v959, v641)
							v963 = base.I32_rotl(v954, v641)
							v973 = v942 + v417 + (v940 ^ v936 ^ v954) + base.I32_rotl(v959, v628) + v878
							v984 = v940 + v442 + (v936 ^ v963 ^ v959) + base.I32_rotl(v973, v628) + v878
							v989 = v396 + v936 + (v961 ^ v963 ^ v973) + base.I32_rotl(v984, v628) + v878
							v991 = base.I32_rotl(v989, v641)
							v995 = base.I32_rotl(v984, v641)
							v997 = base.I32_rotl(v973, v641)
							v1009 = v963 + v420 + (v997 ^ v961 ^ v984) + base.I32_rotl(v989, v628) + v878
							v1014 = v961 + v447 + (v995 ^ v997 ^ v989) + base.I32_rotl(v1009, v628) + v878
							v1016 = base.I32_rotl(v1014, v641)
							v1018 = base.I32_rotl(v1009, v641)
							v1028 = v997 + v399 + (v995 ^ v991 ^ v1009) + base.I32_rotl(v1014, v628) + v878
							v1039 = v995 + v475 + (v991 ^ v1018 ^ v1014) + base.I32_rotl(v1028, v628) + v878
							v1044 = v452 + v991 + (v1016 ^ v1018 ^ v1028) + base.I32_rotl(v1039, v628) + v878
							v1046 = base.I32_rotl(v1044, v641)
							v1049 = base.I32_rotl(v1028, v641)
							v1059 = v1018 + v426 + (v1049 ^ v1016 ^ v1039) + base.I32_rotl(v1044, v628) + v878
							v1061 = base.I32_rotl(v1039, v641)
							v1073 = v1016 + v480 + (v1049 ^ v1061 ^ v1044) + base.I32_rotl(v1059, v628) + v878
							v1078 = v457 + v1049 + (v1059 ^ (v1046 ^ v1061)) + base.I32_rotl(v1073, v628) + v878
							v1080 = base.I32_rotl(v1073, v641)
							v1083 = base.I32_rotl(v1059, v641)
							v1096 = v1061 + v431 + (v1083 ^ v1046 ^ v1073) + base.I32_rotl(v1078, v628) + v878
							v1100 = int32(1894007588)
							v1101 = v507 + v1046 + ((v1078|v1080)&v1083 | v1078&v1080) + base.I32_rotl(v1096, v628) - v1100
							v1103 = base.I32_rotl(v1101, v641)
							v1106 = base.I32_rotl(v1078, v641)
							v1118 = v1083 + v462 + ((v1106|v1096)&v1080 | v1106&v1096) + base.I32_rotl(v1101, v628) - v1100
							v1121 = base.I32_rotl(v1096, v641)
							v1136 = v1080 + v487 + ((v1121|v1101)&v1106 | v1121&v1101) + base.I32_rotl(v1118, v628) - v1100
							v1141 = v512 + v1106 + ((v1118|v1103)&v1121 | v1118&v1103) + base.I32_rotl(v1136, v628) - v1100
							v1143 = base.I32_rotl(v1136, v641)
							v1146 = base.I32_rotl(v1118, v641)
							v1161 = v1121 + v467 + ((v1136|v1146)&v1103 | v1136&v1146) + base.I32_rotl(v1141, v628) - v1100
							v1166 = v490 + v1103 + ((v1141|v1143)&v1146 | v1141&v1143) + base.I32_rotl(v1161, v628) - v1100
							v1168 = base.I32_rotl(v1166, v641)
							v1171 = base.I32_rotl(v1141, v641)
							v1183 = v1146 + v517 + ((v1161|v1171)&v1143 | v1161&v1171) + base.I32_rotl(v1166, v628) - v1100
							v1186 = base.I32_rotl(v1161, v641)
							v1201 = v1143 + v470 + ((v1186|v1166)&v1171 | v1186&v1166) + base.I32_rotl(v1183, v628) - v1100
							v1206 = v545 + v1171 + ((v1183|v1168)&v1186 | v1183&v1168) + base.I32_rotl(v1201, v628) - v1100
							v1208 = base.I32_rotl(v1201, v641)
							v1211 = base.I32_rotl(v1183, v641)
							v1226 = v1186 + v522 + ((v1201|v1211)&v1168 | v1201&v1211) + base.I32_rotl(v1206, v628) - v1100
							v1231 = v496 + v1168 + ((v1206|v1208)&v1211 | v1206&v1208) + base.I32_rotl(v1226, v628) - v1100
							v1233 = base.I32_rotl(v1231, v641)
							v1236 = base.I32_rotl(v1206, v641)
							v1248 = v1211 + v550 + ((v1226|v1236)&v1208 | v1226&v1236) + base.I32_rotl(v1231, v628) - v1100
							v1251 = base.I32_rotl(v1226, v641)
							v1266 = v1208 + v527 + ((v1251|v1231)&v1236 | v1251&v1231) + base.I32_rotl(v1248, v628) - v1100
							v1271 = v501 + v1236 + ((v1248|v1233)&v1251 | v1248&v1233) + base.I32_rotl(v1266, v628) - v1100
							v1273 = base.I32_rotl(v1266, v641)
							v1276 = base.I32_rotl(v1248, v641)
							v1291 = v1251 + v577 + ((v1266|v1276)&v1233 | v1266&v1276) + base.I32_rotl(v1271, v628) - v1100
							v1296 = v532 + v1233 + ((v1271|v1273)&v1276 | v1271&v1273) + base.I32_rotl(v1291, v628) - v1100
							v1298 = base.I32_rotl(v1296, v641)
							v1302 = base.I32_rotl(v1271, v641)
							v1304 = base.I32_rotl(v1291, v641)
							v1320 = v1276 + v557 + ((v1291|v1302)&v1273 | v1291&v1302) + base.I32_rotl(v1296, v628) - v1100
							v1325 = v1273 + v582 + (v1302&(v1296|v1304) | v1296&v1304) + base.I32_rotl(v1320, v628) - v1100
							v1327 = base.I32_rotl(v1325, v641)
							v1329 = base.I32_rotl(v1320, v641)
							v1341 = v1302 + v537 + ((v1320|v1298)&v1304 | v1320&v1298) + base.I32_rotl(v1325, v628) - v1100
							v1354 = v1304 + v560 + ((v1325|v1329)&v1298 | v1325&v1329) + base.I32_rotl(v1341, v628) - v1100
							v1358 = int32(899497514)
							v1359 = v587 + v1298 + (v1327 ^ v1329 ^ v1341) + base.I32_rotl(v1354, v628) - v1358
							v1361 = base.I32_rotl(v1359, v641)
							v1365 = base.I32_rotl(v1354, v641)
							v1367 = base.I32_rotl(v1341, v641)
							v1379 = v1329 + v540 + (v1367 ^ v1327 ^ v1354) + base.I32_rotl(v1359, v628) - v1358
							v1384 = v1327 + v615 + (v1365 ^ v1367 ^ v1359) + base.I32_rotl(v1379, v628) - v1358
							v1386 = base.I32_rotl(v1384, v641)
							v1388 = base.I32_rotl(v1379, v641)
							v1398 = v1367 + v592 + (v1361 ^ v1365 ^ v1379) + base.I32_rotl(v1384, v628) - v1358
							v1409 = v1365 + v566 + (v1388 ^ v1361 ^ v1384) + base.I32_rotl(v1398, v628) - v1358
							v1414 = v625 + v1361 + (v1386 ^ v1388 ^ v1398) + base.I32_rotl(v1409, v628) - v1358
							v1416 = base.I32_rotl(v1414, v641)
							v1420 = base.I32_rotl(v1409, v641)
							v1422 = base.I32_rotl(v1398, v641)
							v1434 = v1388 + v597 + (v1422 ^ v1386 ^ v1409) + base.I32_rotl(v1414, v628) - v1358
							v1439 = v1386 + v571 + (v1420 ^ v1422 ^ v1414) + base.I32_rotl(v1434, v628) - v1358
							v1441 = base.I32_rotl(v1439, v641)
							v1443 = base.I32_rotl(v1434, v641)
							v1449 = base.I32_rotl(v527^v577^v587^v625, v337)
							v1458 = v1449 + v1422 + (v1416 ^ v1420 ^ v1434) + base.I32_rotl(v1439, v628) - v1358
							v1469 = v1420 + v602 + (v1443 ^ v1416 ^ v1439) + base.I32_rotl(v1458, v628) - v1358
							v1474 = v620 + v1416 + (v1441 ^ v1443 ^ v1458) + base.I32_rotl(v1469, v628) - v1358
							v1476 = base.I32_rotl(v1474, v641)
							v1480 = base.I32_rotl(v1469, v641)
							v1482 = base.I32_rotl(v1458, v641)
							v1490 = base.I32_rotl(v532^v582^v592^v1449, v337)
							v1499 = v1490 + v1443 + (v1482 ^ v1441 ^ v1469) + base.I32_rotl(v1474, v628) - v1358
							v1504 = v1441 + v607 + (v1480 ^ v1482 ^ v1474) + base.I32_rotl(v1499, v628) - v1358
							v1506 = base.I32_rotl(v1504, v641)
							v1508 = base.I32_rotl(v1499, v641)
							v1514 = base.I32_rotl(v560^v582^v625^v620, v337)
							v1523 = v1514 + v1482 + (v1476 ^ v1480 ^ v1499) + base.I32_rotl(v1504, v628) - v1358
							v1530 = base.I32_rotl(v537^v587^v597^v1490, v337)
							v1539 = v1530 + v1480 + (v1508 ^ v1476 ^ v1504) + base.I32_rotl(v1523, v628) - v1358
							v1544 = v610 + v1476 + (v1506 ^ v1508 ^ v1523) + base.I32_rotl(v1539, v628) - v1358
							v1546 = base.I32_rotl(v1544, v641)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v1546 + v626
							v1553 = base.I32_rotl(v587^v615^v1449^v1514, v337)
							v1556 = base.I32_rotl(v1523, v641)
							v1564 = v1553 + v1508 + (v1556 ^ v1506 ^ v1539) + base.I32_rotl(v1544, v628) - v1358
							v1566 = base.I32_rotl(v1564, v641)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v633 + v1566
							v1576 = base.I32_rotl(v1539, v641)
							v1584 = base.I32_rotl(v540^v592^v602^v1530, v337) + v1506 + (v1576 ^ v1556 ^ v1544) + base.I32_rotl(v1564, v628) - v1358
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v634 + base.I32_rotl(v1584, v641)
							v1602 = base.I32_rotl(v615^v566^v620^v610, v337) + v1556 + (v1576 ^ v1546 ^ v1564) + base.I32_rotl(v1584, v628) - v1358
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v632 + v1602
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v627 + base.I32_rotl(v592^v625^v1490^v1553, v337) + v1576 + (v1546 ^ v1566 ^ v1584) + base.I32_rotl(v1602, v628) - v1358
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							v1623 = v57
							v1624 = v56
						}
					}
					if base.Ui32(int32(64)) <= base.Ui32(v1624) {
						v1630 = v1623
						v1631 = v1624
						for {
							v1636 = int32(48)
							v1640 = int32(32)
							v1644 = int32(16)
							v1648 = int32(0)
							base.Simd_p_fx23(m, v1630, v35)
							v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v1656 = int32(-16711936)
							v1658 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v1652^base.I32_rotr(v1652, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1652, v1658)
							v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v1664^base.I32_rotr(v1664, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1664, v1658)
							v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v1676^base.I32_rotr(v1676, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1676, v1658)
							v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v1688^base.I32_rotr(v1688, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1688, v1658)
							v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v1700^base.I32_rotr(v1700, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1700, v1658)
							v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(base.Ui32((v1712^base.I32_rotr(v1712, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1712, v1658)
							v1724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v1724^base.I32_rotr(v1724, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1724, v1658)
							v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(base.Ui32((v1736^base.I32_rotr(v1736, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1736, v1658)
							v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(base.Ui32((v1748^base.I32_rotr(v1748, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1748, v1658)
							v1760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32((v1760^base.I32_rotr(v1760, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1760, v1658)
							v1772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(base.Ui32((v1772^base.I32_rotr(v1772, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1772, v1658)
							v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(base.Ui32((v1784^base.I32_rotr(v1784, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1784, v1658)
							v1796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(base.Ui32((v1796^base.I32_rotr(v1796, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1796, v1658)
							v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(base.Ui32((v1808^base.I32_rotr(v1808, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1808, v1658)
							v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(base.Ui32((v1820^base.I32_rotr(v1820, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1820, v1658)
							v1832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(base.Ui32((v1832^base.I32_rotr(v1832, v1644))&v1656)>>(uint(v1658)%32)) ^ base.I32_rotr(v1832, v1658)
							v1922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
							v1923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
							v1924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
							v1925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v1929 = int32(1)
							v1930 = base.I32_rotl(v1922^(v1923^(v1924^v1925)), v1929)
							v1931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4)))
							v1932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
							v1933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
							v1938 = base.I32_rotl(v1930^(v1931^(v1932^v1933)), v1929)
							v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 4)))
							v1940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
							v1941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
							v1946 = base.I32_rotl(v1939^(v1940^(v1933^v1941)), v1929)
							v1948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
							v1953 = base.I32_rotl(v1923^v1948^v1939^v1938, v1929)
							v1958 = base.I32_rotl(v1953^(v1931^v1940^v1946), v1929)
							v1960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4)))
							v1963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
							v1964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
							v1969 = base.I32_rotl(v1963^(v1964^v1924^v1960), v1929)
							v1970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
							v1975 = base.I32_rotl(v1969^(v1970^v1932^v1922), v1929)
							v1978 = base.I32_rotl(v1960^v1923^v1930^v1975, v1929)
							v1983 = base.I32_rotl(v1978^(v1922^v1931^v1938), v1929)
							v1988 = base.I32_rotl(v1983^(v1930^v1939^v1953), v1929)
							v1991 = base.I32_rotl(v1938^v1946^v1958^v1988, v1929)
							v1992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4)))
							v1997 = base.I32_rotl(v1992^(v1948^v1964)^v1946, v1929)
							v2002 = base.I32_rotl(v1997^(v1940^v1970^v1963), v1929)
							v2009 = base.I32_rotl(v1939^v1992^v1997^v1958, v1929)
							v2012 = base.I32_rotl(v2002^(v1946^v1963)^v2009, v1929)
							v2018 = base.I32_rotl(v1997^v1953^v2009^v1991, v1929)
							v2023 = base.I32_rotl(v2018^(v1958^v2002^v2012), v1929)
							v2029 = base.I32_rotl(v1960^v1992^v1969^v2002, v1929)
							v2034 = base.I32_rotl(v2029^(v1922^v1963^v1975), v1929)
							v2039 = base.I32_rotl(v2034^(v1930^v1969^v1978), v1929)
							v2044 = base.I32_rotl(v2039^(v1938^v1975^v1983), v1929)
							v2049 = base.I32_rotl(v2044^(v1953^v1978^v1988), v1929)
							v2054 = base.I32_rotl(v2049^(v1958^v1983^v1991), v1929)
							v2059 = base.I32_rotl(v2054^(v1988^v2009^v2018), v1929)
							v2062 = base.I32_rotl(v1991^v2012^v2023^v2059, v1929)
							v2067 = base.I32_rotl(v1997^v1969^v2029^v2012, v1929)
							v2072 = base.I32_rotl(v2067^(v1975^v2002^v2034), v1929)
							v2079 = base.I32_rotl(v2009^v2029^v2067^v2023, v1929)
							v2082 = base.I32_rotl(v2072^(v2012^v2034)^v2079, v1929)
							v2088 = base.I32_rotl(v2018^v2067^v2079^v2062, v1929)
							v2093 = base.I32_rotl(v2088^(v2023^v2072^v2082), v1929)
							v2099 = base.I32_rotl(v1978^v2029^v2039^v2072, v1929)
							v2104 = base.I32_rotl(v2099^(v1983^v2034^v2044), v1929)
							v2109 = base.I32_rotl(v2104^(v1988^v2039^v2049), v1929)
							v2114 = base.I32_rotl(v2109^(v1991^v2044^v2054), v1929)
							v2119 = base.I32_rotl(v2114^(v2018^v2049^v2059), v1929)
							v2124 = base.I32_rotl(v2119^(v2023^v2054^v2062), v1929)
							v2129 = base.I32_rotl(v2124^(v2059^v2079^v2088), v1929)
							v2132 = base.I32_rotl(v2062^v2082^v2093^v2129, v1929)
							v2137 = base.I32_rotl(v2039^v2067^v2099^v2082, v1929)
							v2142 = base.I32_rotl(v2137^(v2044^v2072^v2104), v1929)
							v2149 = base.I32_rotl(v2079^v2099^v2137^v2093, v1929)
							v2152 = base.I32_rotl(v2142^(v2082^v2104)^v2149, v1929)
							v2158 = base.I32_rotl(v2088^v2137^v2149^v2132, v1929)
							v2163 = base.I32_rotl(v2158^(v2093^v2142^v2152), v1929)
							v2169 = base.I32_rotl(v2049^v2099^v2109^v2142, v1929)
							v2174 = base.I32_rotl(v2169^(v2054^v2104^v2114), v1929)
							v2179 = base.I32_rotl(v2174^(v2059^v2109^v2119), v1929)
							v2184 = base.I32_rotl(v2179^(v2062^v2114^v2124), v1929)
							v2189 = base.I32_rotl(v2184^(v2088^v2119^v2129), v1929)
							v2194 = base.I32_rotl(v2189^(v2093^v2124^v2132), v1929)
							v2199 = base.I32_rotl(v2194^(v2129^v2149^v2158), v1929)
							v2202 = base.I32_rotl(v2132^v2152^v2163^v2199, v1929)
							v2207 = base.I32_rotl(v2109^v2137^v2169^v2152, v1929)
							v2212 = base.I32_rotl(v2207^(v2149^v2169)^v2163, v1929)
							v2217 = base.I32_rotl(v2114^v2142^v2174^v2207, v1929)
							v2218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v2219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							v2220 = int32(5)
							v2224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v2225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
							v2226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v2231 = int32(1518500249)
							v2232 = v2218 + base.I32_rotl(v2219, v2220) + v1925 + (v2224&(v2225^v2226) ^ v2225) + v2231
							v2233 = int32(30)
							v2234 = base.I32_rotl(v2232, v2233)
							v2237 = base.I32_rotl(v2224, v2233)
							v2248 = v2225 + ((v2237^v2226)&v2219 ^ v2226) + v1941 + base.I32_rotl(v2232, v2220) + v2231
							v2250 = base.I32_rotl(v2219, v2233)
							v2264 = v1924 + v2226 + (v2232&(v2237^v2250) ^ v2237) + base.I32_rotl(v2248, v2220) + v2231
							v2269 = v2237 + v1933 + (v2248&(v2234^v2250) ^ v2250) + base.I32_rotl(v2264, v2220) + v2231
							v2271 = base.I32_rotl(v2264, v2233)
							v2273 = base.I32_rotl(v2248, v2233)
							v2287 = v2250 + v1964 + (v2264&(v2234^v2273) ^ v2234) + base.I32_rotl(v2269, v2220) + v2231
							v2292 = v1932 + v2234 + (v2269&(v2271^v2273) ^ v2273) + base.I32_rotl(v2287, v2220) + v2231
							v2294 = base.I32_rotl(v2292, v2233)
							v2297 = base.I32_rotl(v2269, v2233)
							v2308 = v2273 + v1948 + (v2287&(v2271^v2297) ^ v2271) + base.I32_rotl(v2292, v2220) + v2231
							v2310 = base.I32_rotl(v2287, v2233)
							v2324 = v2271 + v1970 + (v2292&(v2310^v2297) ^ v2297) + base.I32_rotl(v2308, v2220) + v2231
							v2329 = v1923 + v2297 + (v2308&(v2294^v2310) ^ v2310) + base.I32_rotl(v2324, v2220) + v2231
							v2331 = base.I32_rotl(v2324, v2233)
							v2333 = base.I32_rotl(v2308, v2233)
							v2347 = v2310 + v1940 + (v2324&(v2333^v2294) ^ v2294) + base.I32_rotl(v2329, v2220) + v2231
							v2352 = v1960 + v2294 + (v2329&(v2331^v2333) ^ v2333) + base.I32_rotl(v2347, v2220) + v2231
							v2354 = base.I32_rotl(v2352, v2233)
							v2357 = base.I32_rotl(v2329, v2233)
							v2368 = v2333 + v1931 + (v2347&(v2357^v2331) ^ v2331) + base.I32_rotl(v2352, v2220) + v2231
							v2370 = base.I32_rotl(v2347, v2233)
							v2384 = v2331 + v1992 + (v2352&(v2370^v2357) ^ v2357) + base.I32_rotl(v2368, v2220) + v2231
							v2389 = v1922 + v2357 + (v2368&(v2354^v2370) ^ v2370) + base.I32_rotl(v2384, v2220) + v2231
							v2391 = base.I32_rotl(v2384, v2233)
							v2393 = base.I32_rotl(v2368, v2233)
							v2407 = v2370 + v1939 + (v2384&(v2354^v2393) ^ v2354) + base.I32_rotl(v2389, v2220) + v2231
							v2412 = v1963 + v2354 + (v2389&(v2391^v2393) ^ v2393) + base.I32_rotl(v2407, v2220) + v2231
							v2414 = base.I32_rotl(v2412, v2233)
							v2418 = base.I32_rotl(v2407, v2233)
							v2420 = base.I32_rotl(v2389, v2233)
							v2434 = v1930 + v2393 + (v2407&(v2420^v2391) ^ v2391) + base.I32_rotl(v2412, v2220) + v2231
							v2439 = v1946 + v2391 + (v2412&(v2418^v2420) ^ v2420) + base.I32_rotl(v2434, v2220) + v2231
							v2441 = base.I32_rotl(v2439, v2233)
							v2443 = base.I32_rotl(v2434, v2233)
							v2454 = v2420 + v1969 + (v2434&(v2418^v2414) ^ v2418) + base.I32_rotl(v2439, v2220) + v2231
							v2466 = v2418 + v1938 + (v2439&(v2414^v2443) ^ v2414) + base.I32_rotl(v2454, v2220) + v2231
							v2470 = int32(1859775393)
							v2471 = v1997 + v2414 + (v2441 ^ v2443 ^ v2454) + base.I32_rotl(v2466, v2220) + v2470
							v2473 = base.I32_rotl(v2471, v2233)
							v2477 = base.I32_rotl(v2466, v2233)
							v2479 = base.I32_rotl(v2454, v2233)
							v2491 = v2443 + v1975 + (v2479 ^ v2441 ^ v2466) + base.I32_rotl(v2471, v2220) + v2470
							v2496 = v1953 + v2441 + (v2477 ^ v2479 ^ v2471) + base.I32_rotl(v2491, v2220) + v2470
							v2498 = base.I32_rotl(v2496, v2233)
							v2500 = base.I32_rotl(v2491, v2233)
							v2510 = v2479 + v2002 + (v2477 ^ v2473 ^ v2491) + base.I32_rotl(v2496, v2220) + v2470
							v2521 = v2477 + v1978 + (v2473 ^ v2500 ^ v2496) + base.I32_rotl(v2510, v2220) + v2470
							v2526 = v1958 + v2473 + (v2498 ^ v2500 ^ v2510) + base.I32_rotl(v2521, v2220) + v2470
							v2528 = base.I32_rotl(v2526, v2233)
							v2532 = base.I32_rotl(v2521, v2233)
							v2534 = base.I32_rotl(v2510, v2233)
							v2546 = v2500 + v2029 + (v2534 ^ v2498 ^ v2521) + base.I32_rotl(v2526, v2220) + v2470
							v2551 = v2498 + v1983 + (v2532 ^ v2534 ^ v2526) + base.I32_rotl(v2546, v2220) + v2470
							v2553 = base.I32_rotl(v2551, v2233)
							v2555 = base.I32_rotl(v2546, v2233)
							v2565 = v2534 + v2009 + (v2532 ^ v2528 ^ v2546) + base.I32_rotl(v2551, v2220) + v2470
							v2576 = v2532 + v2034 + (v2528 ^ v2555 ^ v2551) + base.I32_rotl(v2565, v2220) + v2470
							v2581 = v1988 + v2528 + (v2553 ^ v2555 ^ v2565) + base.I32_rotl(v2576, v2220) + v2470
							v2583 = base.I32_rotl(v2581, v2233)
							v2587 = base.I32_rotl(v2576, v2233)
							v2589 = base.I32_rotl(v2565, v2233)
							v2601 = v2555 + v2012 + (v2589 ^ v2553 ^ v2576) + base.I32_rotl(v2581, v2220) + v2470
							v2606 = v2553 + v2039 + (v2587 ^ v2589 ^ v2581) + base.I32_rotl(v2601, v2220) + v2470
							v2608 = base.I32_rotl(v2606, v2233)
							v2610 = base.I32_rotl(v2601, v2233)
							v2620 = v2589 + v1991 + (v2587 ^ v2583 ^ v2601) + base.I32_rotl(v2606, v2220) + v2470
							v2631 = v2587 + v2067 + (v2583 ^ v2610 ^ v2606) + base.I32_rotl(v2620, v2220) + v2470
							v2636 = v2044 + v2583 + (v2608 ^ v2610 ^ v2620) + base.I32_rotl(v2631, v2220) + v2470
							v2638 = base.I32_rotl(v2636, v2233)
							v2641 = base.I32_rotl(v2620, v2233)
							v2651 = v2610 + v2018 + (v2641 ^ v2608 ^ v2631) + base.I32_rotl(v2636, v2220) + v2470
							v2653 = base.I32_rotl(v2631, v2233)
							v2665 = v2608 + v2072 + (v2641 ^ v2653 ^ v2636) + base.I32_rotl(v2651, v2220) + v2470
							v2670 = v2049 + v2641 + (v2651 ^ (v2638 ^ v2653)) + base.I32_rotl(v2665, v2220) + v2470
							v2672 = base.I32_rotl(v2665, v2233)
							v2675 = base.I32_rotl(v2651, v2233)
							v2688 = v2653 + v2023 + (v2675 ^ v2638 ^ v2665) + base.I32_rotl(v2670, v2220) + v2470
							v2692 = int32(1894007588)
							v2693 = v2099 + v2638 + ((v2670|v2672)&v2675 | v2670&v2672) + base.I32_rotl(v2688, v2220) - v2692
							v2695 = base.I32_rotl(v2693, v2233)
							v2698 = base.I32_rotl(v2670, v2233)
							v2710 = v2675 + v2054 + ((v2698|v2688)&v2672 | v2698&v2688) + base.I32_rotl(v2693, v2220) - v2692
							v2713 = base.I32_rotl(v2688, v2233)
							v2728 = v2672 + v2079 + ((v2713|v2693)&v2698 | v2713&v2693) + base.I32_rotl(v2710, v2220) - v2692
							v2733 = v2104 + v2698 + ((v2710|v2695)&v2713 | v2710&v2695) + base.I32_rotl(v2728, v2220) - v2692
							v2735 = base.I32_rotl(v2728, v2233)
							v2738 = base.I32_rotl(v2710, v2233)
							v2753 = v2713 + v2059 + ((v2728|v2738)&v2695 | v2728&v2738) + base.I32_rotl(v2733, v2220) - v2692
							v2758 = v2082 + v2695 + ((v2733|v2735)&v2738 | v2733&v2735) + base.I32_rotl(v2753, v2220) - v2692
							v2760 = base.I32_rotl(v2758, v2233)
							v2763 = base.I32_rotl(v2733, v2233)
							v2775 = v2738 + v2109 + ((v2753|v2763)&v2735 | v2753&v2763) + base.I32_rotl(v2758, v2220) - v2692
							v2778 = base.I32_rotl(v2753, v2233)
							v2793 = v2735 + v2062 + ((v2778|v2758)&v2763 | v2778&v2758) + base.I32_rotl(v2775, v2220) - v2692
							v2798 = v2137 + v2763 + ((v2775|v2760)&v2778 | v2775&v2760) + base.I32_rotl(v2793, v2220) - v2692
							v2800 = base.I32_rotl(v2793, v2233)
							v2803 = base.I32_rotl(v2775, v2233)
							v2818 = v2778 + v2114 + ((v2793|v2803)&v2760 | v2793&v2803) + base.I32_rotl(v2798, v2220) - v2692
							v2823 = v2088 + v2760 + ((v2798|v2800)&v2803 | v2798&v2800) + base.I32_rotl(v2818, v2220) - v2692
							v2825 = base.I32_rotl(v2823, v2233)
							v2828 = base.I32_rotl(v2798, v2233)
							v2840 = v2803 + v2142 + ((v2818|v2828)&v2800 | v2818&v2828) + base.I32_rotl(v2823, v2220) - v2692
							v2843 = base.I32_rotl(v2818, v2233)
							v2858 = v2800 + v2119 + ((v2843|v2823)&v2828 | v2843&v2823) + base.I32_rotl(v2840, v2220) - v2692
							v2863 = v2093 + v2828 + ((v2840|v2825)&v2843 | v2840&v2825) + base.I32_rotl(v2858, v2220) - v2692
							v2865 = base.I32_rotl(v2858, v2233)
							v2868 = base.I32_rotl(v2840, v2233)
							v2883 = v2843 + v2169 + ((v2858|v2868)&v2825 | v2858&v2868) + base.I32_rotl(v2863, v2220) - v2692
							v2888 = v2124 + v2825 + ((v2863|v2865)&v2868 | v2863&v2865) + base.I32_rotl(v2883, v2220) - v2692
							v2890 = base.I32_rotl(v2888, v2233)
							v2894 = base.I32_rotl(v2863, v2233)
							v2896 = base.I32_rotl(v2883, v2233)
							v2912 = v2868 + v2149 + ((v2883|v2894)&v2865 | v2883&v2894) + base.I32_rotl(v2888, v2220) - v2692
							v2917 = v2865 + v2174 + (v2894&(v2888|v2896) | v2888&v2896) + base.I32_rotl(v2912, v2220) - v2692
							v2919 = base.I32_rotl(v2917, v2233)
							v2921 = base.I32_rotl(v2912, v2233)
							v2933 = v2894 + v2129 + ((v2912|v2890)&v2896 | v2912&v2890) + base.I32_rotl(v2917, v2220) - v2692
							v2946 = v2896 + v2152 + ((v2917|v2921)&v2890 | v2917&v2921) + base.I32_rotl(v2933, v2220) - v2692
							v2950 = int32(899497514)
							v2951 = v2179 + v2890 + (v2919 ^ v2921 ^ v2933) + base.I32_rotl(v2946, v2220) - v2950
							v2953 = base.I32_rotl(v2951, v2233)
							v2957 = base.I32_rotl(v2946, v2233)
							v2959 = base.I32_rotl(v2933, v2233)
							v2971 = v2921 + v2132 + (v2959 ^ v2919 ^ v2946) + base.I32_rotl(v2951, v2220) - v2950
							v2976 = v2919 + v2207 + (v2957 ^ v2959 ^ v2951) + base.I32_rotl(v2971, v2220) - v2950
							v2978 = base.I32_rotl(v2976, v2233)
							v2980 = base.I32_rotl(v2971, v2233)
							v2990 = v2959 + v2184 + (v2953 ^ v2957 ^ v2971) + base.I32_rotl(v2976, v2220) - v2950
							v3001 = v2957 + v2158 + (v2980 ^ v2953 ^ v2976) + base.I32_rotl(v2990, v2220) - v2950
							v3006 = v2217 + v2953 + (v2978 ^ v2980 ^ v2990) + base.I32_rotl(v3001, v2220) - v2950
							v3008 = base.I32_rotl(v3006, v2233)
							v3012 = base.I32_rotl(v3001, v2233)
							v3014 = base.I32_rotl(v2990, v2233)
							v3026 = v2980 + v2189 + (v3014 ^ v2978 ^ v3001) + base.I32_rotl(v3006, v2220) - v2950
							v3031 = v2978 + v2163 + (v3012 ^ v3014 ^ v3006) + base.I32_rotl(v3026, v2220) - v2950
							v3033 = base.I32_rotl(v3031, v2233)
							v3035 = base.I32_rotl(v3026, v2233)
							v3041 = base.I32_rotl(v2119^v2169^v2179^v2217, v1929)
							v3050 = v3041 + v3014 + (v3008 ^ v3012 ^ v3026) + base.I32_rotl(v3031, v2220) - v2950
							v3061 = v3012 + v2194 + (v3035 ^ v3008 ^ v3031) + base.I32_rotl(v3050, v2220) - v2950
							v3066 = v2212 + v3008 + (v3033 ^ v3035 ^ v3050) + base.I32_rotl(v3061, v2220) - v2950
							v3068 = base.I32_rotl(v3066, v2233)
							v3072 = base.I32_rotl(v3061, v2233)
							v3074 = base.I32_rotl(v3050, v2233)
							v3082 = base.I32_rotl(v2124^v2174^v2184^v3041, v1929)
							v3091 = v3082 + v3035 + (v3074 ^ v3033 ^ v3061) + base.I32_rotl(v3066, v2220) - v2950
							v3096 = v3033 + v2199 + (v3072 ^ v3074 ^ v3066) + base.I32_rotl(v3091, v2220) - v2950
							v3098 = base.I32_rotl(v3096, v2233)
							v3100 = base.I32_rotl(v3091, v2233)
							v3106 = base.I32_rotl(v2152^v2174^v2217^v2212, v1929)
							v3115 = v3106 + v3074 + (v3068 ^ v3072 ^ v3091) + base.I32_rotl(v3096, v2220) - v2950
							v3122 = base.I32_rotl(v2129^v2179^v2189^v3082, v1929)
							v3131 = v3122 + v3072 + (v3100 ^ v3068 ^ v3096) + base.I32_rotl(v3115, v2220) - v2950
							v3136 = v2202 + v3068 + (v3098 ^ v3100 ^ v3115) + base.I32_rotl(v3131, v2220) - v2950
							v3138 = base.I32_rotl(v3136, v2233)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v3138 + v2218
							v3145 = base.I32_rotl(v2179^v2207^v3041^v3106, v1929)
							v3148 = base.I32_rotl(v3115, v2233)
							v3156 = v3145 + v3100 + (v3148 ^ v3098 ^ v3131) + base.I32_rotl(v3136, v2220) - v2950
							v3158 = base.I32_rotl(v3156, v2233)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v2225 + v3158
							v3168 = base.I32_rotl(v3131, v2233)
							v3176 = base.I32_rotl(v2132^v2184^v2194^v3122, v1929) + v3098 + (v3168 ^ v3148 ^ v3136) + base.I32_rotl(v3156, v2220) - v2950
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v2226 + base.I32_rotl(v3176, v2233)
							v3194 = base.I32_rotl(v2207^v2158^v2212^v2202, v1929) + v3148 + (v3168 ^ v3138 ^ v3156) + base.I32_rotl(v3176, v2220) - v2950
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v2224 + v3194
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v2219 + base.I32_rotl(v2184^v2217^v3082^v3145, v1929) + v3168 + (v3138 ^ v3158 ^ v3176) + base.I32_rotl(v3194, v2220) - v2950
							v3213 = int32(-64)
							v3214 = v1630 - v3213
							v3216 = v1631 + v3213
							if base.Ui32(int32(63)) < base.Ui32(v3216) {
								v1630 = v3214
								v1631 = v3216
								continue
							} else {
								break
							}
							break
						}
						v3220 = v3214
						v3221 = v3216
					} else {
						v3220 = v1623
						v3221 = v1624
					}
					if v3221 == int32(0) {
					} else {
						if v3221 != 0 {
							base.MemoryCopy(m, v35, v3220, v3221)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3221
					}
					v3242 = int32(0)
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v3242
}
func F_wc_ed25519ph_sign_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v103 int32
	_ = v103
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v107 int32
	_ = v107
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v111 int32
	_ = v111
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v118, v118__h uint64
	_, _ = v118, v118__h
	var v121, v121__h uint64
	_, _ = v121, v121__h
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	v10 = m.G0
	v12 = v10 - int32(288)
	m.G0 = v12
	v14 = int32(-173)
	if l4 == int32(0) {
		v171 = v14
	} else {
		if l1 != 0 {
			v18 = l0
		} else {
			v18 = int32(1)
		}
		if v18 == int32(0) {
			v171 = v14
		} else {
			v22 = v12 - int32(-64)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
			if v22 == int32(0) {
				v52 = int32(-173)
			} else {
				v32 = int32(0)
				base.MemoryFill(m, v22-int32(-64), v32, int32(160))
				v35, v35__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
				base.Simd_p_v128_store(m, v22, int32(48), v35, v35__h)
				v38, v38__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
				base.Simd_p_v128_store(m, v22, int32(32), v38, v38__h)
				v41, v41__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
				base.Simd_p_v128_store(m, v22, int32(16), v41, v41__h)
				v44, v44__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
				base.Simd_p_v128_store(m, v22, v32, v44, v44__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 216, 4))) = v25
				v48, v48__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v22, int32(200), v48, v48__h)
				v52 = v32
			}
			if v52 != 0 {
				v171 = v52
			} else {
				v55 = F_wc_Sha512Update(m, v12-int32(-64), l0, l1)
				mBase = m.M
				if v55 != 0 {
					v57 = v12 - int32(-64)
					if v57 != 0 {
						v60 = base.AtomicFence(m)
						v62 = v57 & int32(3)
						if v62 == int32(0) {
							base.MemoryFill(m, v57, int32(0), int32(224))
						} else {
							v69 = int32(4) - v62
							if v69 != 0 {
								base.MemoryFill(m, v57, int32(0), v69)
							} else {
							}
							v72 = v57 + v69
							v73 = int32(0)
							base.MemoryFill(m, v72, v73, int32(220))
							if v62 == v73 {
							} else {
								if v62 == int32(0) {
								} else {
									base.MemoryFill(m, v72+int32(220), int32(0), v62)
								}
							}
						}
						v86 = base.AtomicFence(m)
					} else {
					}
					v171 = v55
				} else {
					v91 = v12 - int32(-64)
					v93 = int32(-173)
					if v91 == int32(0) {
						v133 = v93
					} else {
						if v12 == int32(0) {
							v133 = v93
						} else {
							v98 = F_Sha512Final(m, v91)
							mBase = m.M
							if v98 != 0 {
								v133 = v98
							} else {
								v99 = int32(48)
								v103 = int32(32)
								v107 = int32(16)
								v111 = int32(0)
								v115, v115__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
								v118, v118__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
								v121, v121__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
								v124, v124__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
								base.Simd_p_fx122(m, v91, v12, v115, v115__h, v118, v118__h, v121, v121__h, v124, v124__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 192, 4))) = v111
								v130, v130__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v91, int32(200), v130, v130__h)
								v133 = v111
							}
						}
					}
					v135 = v12 - int32(-64)
					if v135 != 0 {
						v138 = base.AtomicFence(m)
						v140 = v135 & int32(3)
						if v140 == int32(0) {
							base.MemoryFill(m, v135, int32(0), int32(224))
						} else {
							v147 = int32(4) - v140
							if v147 != 0 {
								base.MemoryFill(m, v135, int32(0), v147)
							} else {
							}
							v150 = v135 + v147
							v151 = int32(0)
							base.MemoryFill(m, v150, v151, int32(220))
							if v140 == v151 {
							} else {
								if v140 == int32(0) {
								} else {
									base.MemoryFill(m, v150+int32(220), int32(0), v140)
								}
							}
						}
						v164 = base.AtomicFence(m)
					} else {
					}
					if v133 != 0 {
						v171 = v133
					} else {
						v170 = F_wc_ed25519_sign_msg_ex(m, v12, int32(64), l2, l3, l4, int32(1), l5, l6)
						mBase = m.M
						v171 = v170
					}
				}
			}
		}
	}
	m.G0 = v12 + int32(288)
	return v171
}
func F_wc_ed25519ph_verify_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v104 int32
	_ = v104
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v108 int32
	_ = v108
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112 int32
	_ = v112
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v119, v119__h uint64
	_, _ = v119, v119__h
	var v122, v122__h uint64
	_, _ = v122, v122__h
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	v11 = m.G0
	v13 = v11 - int32(288)
	m.G0 = v13
	v15 = int32(-173)
	if l5 == int32(0) {
		v172 = v15
	} else {
		if l3 != 0 {
			v19 = l2
		} else {
			v19 = int32(1)
		}
		if v19 == int32(0) {
			v172 = v15
		} else {
			v23 = v13 - int32(-64)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+int32(100))), 0, 4)))
			if v23 == int32(0) {
				v53 = int32(-173)
			} else {
				v33 = int32(0)
				base.MemoryFill(m, v23-int32(-64), v33, int32(160))
				v36, v36__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
				base.Simd_p_v128_store(m, v23, int32(48), v36, v36__h)
				v39, v39__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
				base.Simd_p_v128_store(m, v23, int32(32), v39, v39__h)
				v42, v42__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
				base.Simd_p_v128_store(m, v23, int32(16), v42, v42__h)
				v45, v45__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
				base.Simd_p_v128_store(m, v23, v33, v45, v45__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 216, 4))) = v26
				v49, v49__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v23, int32(200), v49, v49__h)
				v53 = v33
			}
			if v53 != 0 {
				v172 = v53
			} else {
				v56 = F_wc_Sha512Update(m, v13-int32(-64), l2, l3)
				mBase = m.M
				if v56 != 0 {
					v58 = v13 - int32(-64)
					if v58 != 0 {
						v61 = base.AtomicFence(m)
						v63 = v58 & int32(3)
						if v63 == int32(0) {
							base.MemoryFill(m, v58, int32(0), int32(224))
						} else {
							v70 = int32(4) - v63
							if v70 != 0 {
								base.MemoryFill(m, v58, int32(0), v70)
							} else {
							}
							v73 = v58 + v70
							v74 = int32(0)
							base.MemoryFill(m, v73, v74, int32(220))
							if v63 == v74 {
							} else {
								if v63 == int32(0) {
								} else {
									base.MemoryFill(m, v73+int32(220), int32(0), v63)
								}
							}
						}
						v87 = base.AtomicFence(m)
					} else {
					}
					v172 = v56
				} else {
					v92 = v13 - int32(-64)
					v94 = int32(-173)
					if v92 == int32(0) {
						v134 = v94
					} else {
						if v13 == int32(0) {
							v134 = v94
						} else {
							v99 = F_Sha512Final(m, v92)
							mBase = m.M
							if v99 != 0 {
								v134 = v99
							} else {
								v100 = int32(48)
								v104 = int32(32)
								v108 = int32(16)
								v112 = int32(0)
								v116, v116__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
								v119, v119__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
								v122, v122__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
								v125, v125__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
								base.Simd_p_fx122(m, v92, v13, v116, v116__h, v119, v119__h, v122, v122__h, v125, v125__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 192, 4))) = v112
								v131, v131__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v92, int32(200), v131, v131__h)
								v134 = v112
							}
						}
					}
					v136 = v13 - int32(-64)
					if v136 != 0 {
						v139 = base.AtomicFence(m)
						v141 = v136 & int32(3)
						if v141 == int32(0) {
							base.MemoryFill(m, v136, int32(0), int32(224))
						} else {
							v148 = int32(4) - v141
							if v148 != 0 {
								base.MemoryFill(m, v136, int32(0), v148)
							} else {
							}
							v151 = v136 + v148
							v152 = int32(0)
							base.MemoryFill(m, v151, v152, int32(220))
							if v141 == v152 {
							} else {
								if v141 == int32(0) {
								} else {
									base.MemoryFill(m, v151+int32(220), int32(0), v141)
								}
							}
						}
						v165 = base.AtomicFence(m)
					} else {
					}
					if v134 != 0 {
						v172 = v134
					} else {
						v171 = F_wc_ed25519_verify_msg_ex(m, l0, l1, v13, int32(64), l4, l5, int32(1), l6, l7)
						mBase = m.M
						v172 = v171
					}
				}
			}
		}
	}
	m.G0 = v13 + int32(288)
	return v172
}

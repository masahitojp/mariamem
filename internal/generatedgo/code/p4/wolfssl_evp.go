package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EVP_CIPHER_CTX_set_flags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v3 | l1
	} else {
	}
	return
}
func F_wolfSSL_EVP_Cipher_key_length(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	v2 = int32(0)
	if l0 == v2 {
		v107 = v2
	} else {
		if l0 == int32(0) {
			v98 = int32(0)
		} else {
			v9 = F_strcmp(m, l0, int32(15929477))
			mBase = m.M
			if v9 == int32(0) {
				v98 = int32(10)
			} else {
				v14 = F_strcmp(m, l0, int32(15929485))
				mBase = m.M
				if v14 == int32(0) {
					v98 = int32(12)
				} else {
					v19 = F_strcmp(m, l0, int32(15921872))
					mBase = m.M
					if v19 == int32(0) {
						v98 = int32(11)
					} else {
						v24 = F_strcmp(m, l0, int32(15921880))
						mBase = m.M
						if v24 == int32(0) {
							v98 = int32(13)
						} else {
							v29 = F_strcmp(m, l0, int32(15929441))
							mBase = m.M
							if v29 == int32(0) {
								v98 = int32(1)
							} else {
								v34 = F_strcmp(m, l0, int32(15929453))
								mBase = m.M
								if v34 == int32(0) {
									v98 = int32(2)
								} else {
									v39 = F_strcmp(m, l0, int32(15929465))
									mBase = m.M
									if v39 == int32(0) {
										v98 = int32(3)
									} else {
										v44 = F_strcmp(m, l0, int32(15921893))
										mBase = m.M
										if v44 == int32(0) {
											v98 = int32(21)
										} else {
											v49 = F_strcmp(m, l0, int32(15921905))
											mBase = m.M
											if v49 == int32(0) {
												v98 = int32(22)
											} else {
												v54 = F_strcmp(m, l0, int32(15921917))
												mBase = m.M
												if v54 == int32(0) {
													v98 = int32(23)
												} else {
													v59 = F_strcmp(m, l0, int32(15921929))
													mBase = m.M
													if v59 == int32(0) {
														v98 = int32(4)
													} else {
														v64 = F_strcmp(m, l0, int32(15921941))
														mBase = m.M
														if v64 == int32(0) {
															v98 = int32(5)
														} else {
															v69 = F_strcmp(m, l0, int32(15921953))
															mBase = m.M
															if v69 == int32(0) {
																v98 = int32(6)
															} else {
																v74 = F_strcmp(m, l0, int32(15921965))
																mBase = m.M
																if v74 == int32(0) {
																	v98 = int32(7)
																} else {
																	v79 = F_strcmp(m, l0, int32(15921977))
																	mBase = m.M
																	if v79 == int32(0) {
																		v98 = int32(8)
																	} else {
																		v84 = F_strcmp(m, l0, int32(15921989))
																		mBase = m.M
																		if v84 == int32(0) {
																			v98 = int32(9)
																		} else {
																			v89 = F_strcmp(m, l0, int32(15922016))
																			mBase = m.M
																			if v89 == int32(0) {
																				v98 = int32(38)
																			} else {
																				v96 = F_strcmp(m, l0, int32(15922034))
																				mBase = m.M
																				if v96 != 0 {
																					v97 = int32(0)
																				} else {
																					v97 = int32(39)
																				}
																				v98 = v97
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
		v100 = v98 - int32(1)
		if base.Ui32(int32(38)) < base.Ui32(v100) {
			v107 = v2
		} else {
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(15930192))), 0, 1))))
			v107 = v105
		}
	}
	return v107
}
func F_wolfSSL_EVP_DecodeUpdate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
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
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v430 int32
	_ = v430
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v581 int32
	_ = v581
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v730 int32
	_ = v730
	var v739 int32
	_ = v739
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v779 int32
	_ = v779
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
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v837 int32
	_ = v837
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v879 int32
	_ = v879
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v928 int32
	_ = v928
	var v934 int32
	_ = v934
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v951 int32
	_ = v951
	var v955 int32
	_ = v955
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v972, v972__h uint64
	_, _ = v972, v972__h
	var v977 int32
	_ = v977
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1051 int32
	_ = v1051
	var v1057 int32
	_ = v1057
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1074 int32
	_ = v1074
	var v1078 int32
	_ = v1078
	var v1089 int32
	_ = v1089
	v6 = int32(0)
	v11, v11__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v6
	v23 = int32(-1)
	if l2 == v6 {
		v1089 = v23
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v1089
L2:
	;
	if l0 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if l4 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = v23
	goto L1
L5:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if l3 != 0 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = int32(1)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v37
	v40 = l0 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = l4
	if l4 <= v37 {
		v276 = l1
		v279 = l4
		v282 = v6
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v1057 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = int32(-1)
	goto L1
L13:
	;
	if base.Ui32(v279) < base.Ui32(int32(4)) {
		v960 = v279
		v963 = v282
		goto L67
	} else {
		goto L68
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v44 <= int32(0) {
		v276 = l1
		v279 = l4
		v282 = v6
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v50 = int32(4) - v44
	if base.Ui32(l4) <= base.Ui32(v50) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v52 = int32(-1)
	goto L18
L17:
	;
	v52 = int32(0)
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v60 = v54&l4 | v50&(v56^int32(-1))
	if v60 <= int32(0) {
		v245 = v6
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(48)
	v254 = int32(8)
	v259 = F_Base64_Decode(m, l0+v254, int32(4), l1, v17+v254)
	mBase = m.M
	if v259 != 0 {
		goto L12
	} else {
		goto L66
	}
L20:
	;
	v69 = l0 + int32(8)
	v71 = v60
	v72 = v6
	goto L21
L21:
	;
	v80 = v17 + int32(4)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v86 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v245 = v231
	goto L19
L23:
	;
	if v211 == int32(-154) {
		goto L58
	} else {
		goto L59
	}
L24:
	;
	v211 = int32(-132)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v90)), 0, 1))))
	if v86 == int32(1) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	switch v122 - int32(10) {
	case 0, 3:
		goto L40
	default:
		v152 = v120
		v153 = v121
		v154 = v122
		goto L39
	}
L28:
	;
	v120 = v86
	v121 = v90
	v122 = v92
	goto L27
L29:
	;
	goto L30
L30:
	;
	if v92 != int32(32) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v120 = v86
	v121 = v90
	v122 = v92
	goto L27
L32:
	;
	goto L33
L33:
	;
	v102 = v86
	v105 = v90
	goto L34
L34:
	;
	v107 = int32(1)
	v108 = v105 + v107
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+(l3+int32(1)))), 0, 1))))
	v112 = v102 - v107
	if base.Ui32(v112) < base.Ui32(int32(2)) {
		v120 = v112
		v121 = v108
		v122 = v110
		goto L27
	} else {
		goto L36
	}
L35:
	;
	v120 = v112
	v121 = v108
	v122 = v110
	goto L27
L36:
	;
	if v110 == int32(32) {
		v102 = v112
		v105 = v108
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v211 = v202
	goto L23
L39:
	;
	if v154 != int32(32) {
		v186 = v152
		v187 = v153
		goto L49
	} else {
		goto L50
	}
L40:
	;
	v127 = int32(1)
	v128 = v121 + v127
	v130 = v120 - v127
	if v130 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v142 != int32(10) {
		v202 = int32(-154)
		goto L38
	} else {
		goto L45
	}
L42:
	;
	v141 = v130
	v142 = v122
	v143 = v128
	goto L41
L43:
	;
	if v122 != int32(13) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v135 = int32(2)
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v128)), 0, 1))))
	v141 = v120 - v135
	v142 = v138
	v143 = v121 + v135
	goto L41
L45:
	;
	if v141 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v211 = int32(-132)
	goto L23
L47:
	;
	goto L48
L48:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v143)), 0, 1))))
	v152 = v141
	v153 = v143
	v154 = v151
	goto L39
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v187
	v202 = int32(0)
	goto L38
L50:
	;
	v160 = v152 - int32(1)
	if v160 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v211 = int32(-132)
	goto L23
L52:
	;
	goto L53
L53:
	;
	v169 = v160
	v170 = v153 + int32(1)
	goto L54
L54:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v170)), 0, 1))))
	if v175 != int32(32) {
		v186 = v169
		v187 = v170
		goto L49
	} else {
		goto L56
	}
L55:
	;
	v211 = int32(-132)
	goto L23
L56:
	;
	v178 = int32(1)
	v181 = v169 - v178
	if v181 != 0 {
		v169 = v181
		v170 = v170 + v178
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v1089 = int32(-1)
	goto L1
L59:
	;
	goto L60
L60:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v217)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v215)), 0, 1))) = uint8(v219)
	v221 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v217 + v221
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v226 = v224 - v221
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v226
	if v219 == int32(61) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v231 = v221
	goto L63
L62:
	;
	v231 = v72
	goto L63
L63:
	;
	if v71 < int32(2) {
		v245 = v231
		goto L19
	} else {
		goto L64
	}
L64:
	;
	v234 = int32(1)
	if v226 != 0 {
		v69 = v69 + v234
		v71 = v71 - v234
		v72 = v231
		goto L21
	} else {
		goto L65
	}
L65:
	;
	goto L22
L66:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v260 + v261
	v264, v264__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v40, int32(32), v264, v264__h)
	base.Simd_p_v128_store(m, v40, int32(16), v11, v11__h)
	v269 = int32(0)
	base.Simd_p_v128_store(m, v40, v269, v11, v11__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4))) = v269
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v276 = l1 + v260
	v279 = v274
	v282 = v245
	goto L13
L67:
	;
	if v960 == int32(0) {
		goto L11
	} else {
		goto L254
	}
L68:
	;
	v291 = int32(0)
	v294 = v276
	v299 = v291
	v300 = v282
	v301 = v291
	goto L69
L69:
	;
	v308 = v17 + int32(4)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v314 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v960 = v955
	v963 = v300
	goto L67
L71:
	;
	goto L70
L72:
	;
	if v439 != 0 {
		goto L107
	} else {
		goto L108
	}
L73:
	;
	v439 = int32(-132)
	goto L72
L74:
	;
	goto L75
L75:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v318)), 0, 1))))
	if v314 == int32(1) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	switch v350 - int32(10) {
	case 0, 3:
		goto L89
	default:
		v380 = v348
		v381 = v349
		v382 = v350
		goto L88
	}
L77:
	;
	v348 = v314
	v349 = v318
	v350 = v320
	goto L76
L78:
	;
	goto L79
L79:
	;
	if v320 != int32(32) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v348 = v314
	v349 = v318
	v350 = v320
	goto L76
L81:
	;
	goto L82
L82:
	;
	v330 = v314
	v333 = v318
	goto L83
L83:
	;
	v335 = int32(1)
	v336 = v333 + v335
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+(l3+int32(1)))), 0, 1))))
	v340 = v330 - v335
	if base.Ui32(v340) < base.Ui32(int32(2)) {
		v348 = v340
		v349 = v336
		v350 = v338
		goto L76
	} else {
		goto L85
	}
L84:
	;
	v348 = v340
	v349 = v336
	v350 = v338
	goto L76
L85:
	;
	if v338 == int32(32) {
		v330 = v340
		v333 = v336
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	v439 = v430
	goto L72
L88:
	;
	if v382 != int32(32) {
		v414 = v380
		v415 = v381
		goto L98
	} else {
		goto L99
	}
L89:
	;
	v355 = int32(1)
	v356 = v349 + v355
	v358 = v348 - v355
	if v358 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	if v370 != int32(10) {
		v430 = int32(-154)
		goto L87
	} else {
		goto L94
	}
L91:
	;
	v369 = v358
	v370 = v350
	v371 = v356
	goto L90
L92:
	;
	if v350 != int32(13) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v363 = int32(2)
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v356)), 0, 1))))
	v369 = v348 - v363
	v370 = v366
	v371 = v349 + v363
	goto L90
L94:
	;
	if v369 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v439 = int32(-132)
	goto L72
L96:
	;
	goto L97
L97:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v371)), 0, 1))))
	v380 = v369
	v381 = v371
	v382 = v379
	goto L88
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v414
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4))) = v415
	v430 = int32(0)
	goto L87
L99:
	;
	v388 = v380 - int32(1)
	if v388 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v439 = int32(-132)
	goto L72
L101:
	;
	goto L102
L102:
	;
	v397 = v388
	v398 = v381 + int32(1)
	goto L103
L103:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v398)), 0, 1))))
	if v403 != int32(32) {
		v414 = v397
		v415 = v398
		goto L98
	} else {
		goto L105
	}
L104:
	;
	v439 = int32(-132)
	goto L72
L105:
	;
	v406 = int32(1)
	v409 = v397 - v406
	if v409 != 0 {
		v397 = v409
		v398 = v398 + v406
		goto L103
	} else {
		goto L106
	}
L106:
	;
	goto L104
L107:
	;
	if v439 == int32(-132) {
		goto L71
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v445 + int32(1)
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v445)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v450)
	if v450 == int32(0) {
		goto L71
	} else {
		goto L111
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = int32(-1)
	goto L1
L111:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v454 - int32(1)
	v459 = v17 + int32(4)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v465 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	if v590 != 0 {
		goto L147
	} else {
		goto L148
	}
L113:
	;
	v590 = int32(-132)
	goto L112
L114:
	;
	goto L115
L115:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v469)), 0, 1))))
	if v465 == int32(1) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	switch v501 - int32(10) {
	case 0, 3:
		goto L129
	default:
		v531 = v499
		v532 = v500
		v533 = v501
		goto L128
	}
L117:
	;
	v499 = v465
	v500 = v469
	v501 = v471
	goto L116
L118:
	;
	goto L119
L119:
	;
	if v471 != int32(32) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v499 = v465
	v500 = v469
	v501 = v471
	goto L116
L121:
	;
	goto L122
L122:
	;
	v481 = v465
	v484 = v469
	goto L123
L123:
	;
	v486 = int32(1)
	v487 = v484 + v486
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+(l3+int32(1)))), 0, 1))))
	v491 = v481 - v486
	if base.Ui32(v491) < base.Ui32(int32(2)) {
		v499 = v491
		v500 = v487
		v501 = v489
		goto L116
	} else {
		goto L125
	}
L124:
	;
	v499 = v491
	v500 = v487
	v501 = v489
	goto L116
L125:
	;
	if v489 == int32(32) {
		v481 = v491
		v484 = v487
		goto L123
	} else {
		goto L126
	}
L126:
	;
	goto L124
L127:
	;
	v590 = v581
	goto L112
L128:
	;
	if v533 != int32(32) {
		v565 = v531
		v566 = v532
		goto L138
	} else {
		goto L139
	}
L129:
	;
	v506 = int32(1)
	v507 = v500 + v506
	v509 = v499 - v506
	if v509 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v521 != int32(10) {
		v581 = int32(-154)
		goto L127
	} else {
		goto L134
	}
L131:
	;
	v520 = v509
	v521 = v501
	v522 = v507
	goto L130
L132:
	;
	if v501 != int32(13) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v514 = int32(2)
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v507)), 0, 1))))
	v520 = v499 - v514
	v521 = v517
	v522 = v500 + v514
	goto L130
L134:
	;
	if v520 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v590 = int32(-132)
	goto L112
L136:
	;
	goto L137
L137:
	;
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v522)), 0, 1))))
	v531 = v520
	v532 = v522
	v533 = v530
	goto L128
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v565
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4))) = v566
	v581 = int32(0)
	goto L127
L139:
	;
	v539 = v531 - int32(1)
	if v539 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v590 = int32(-132)
	goto L112
L141:
	;
	goto L142
L142:
	;
	v548 = v539
	v549 = v532 + int32(1)
	goto L143
L143:
	;
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v549)), 0, 1))))
	if v554 != int32(32) {
		v565 = v548
		v566 = v549
		goto L138
	} else {
		goto L145
	}
L144:
	;
	v590 = int32(-132)
	goto L112
L145:
	;
	v557 = int32(1)
	v560 = v548 - v557
	if v560 != 0 {
		v548 = v560
		v549 = v549 + v557
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	if v590 == int32(-132) {
		goto L71
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v597 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v596 + v597
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v600 - v597
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v596)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 1))) = uint8(v605)
	v608 = v17 + int32(4)
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v614 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = int32(-1)
	goto L1
L151:
	;
	if v739 != 0 {
		goto L186
	} else {
		goto L187
	}
L152:
	;
	v739 = int32(-132)
	goto L151
L153:
	;
	goto L154
L154:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4)))
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v618)), 0, 1))))
	if v614 == int32(1) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	switch v650 - int32(10) {
	case 0, 3:
		goto L168
	default:
		v680 = v648
		v681 = v649
		v682 = v650
		goto L167
	}
L156:
	;
	v648 = v614
	v649 = v618
	v650 = v620
	goto L155
L157:
	;
	goto L158
L158:
	;
	if v620 != int32(32) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v648 = v614
	v649 = v618
	v650 = v620
	goto L155
L160:
	;
	goto L161
L161:
	;
	v630 = v614
	v633 = v618
	goto L162
L162:
	;
	v635 = int32(1)
	v636 = v633 + v635
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633+(l3+int32(1)))), 0, 1))))
	v640 = v630 - v635
	if base.Ui32(v640) < base.Ui32(int32(2)) {
		v648 = v640
		v649 = v636
		v650 = v638
		goto L155
	} else {
		goto L164
	}
L163:
	;
	v648 = v640
	v649 = v636
	v650 = v638
	goto L155
L164:
	;
	if v638 == int32(32) {
		v630 = v640
		v633 = v636
		goto L162
	} else {
		goto L165
	}
L165:
	;
	goto L163
L166:
	;
	v739 = v730
	goto L151
L167:
	;
	if v682 != int32(32) {
		v714 = v680
		v715 = v681
		goto L177
	} else {
		goto L178
	}
L168:
	;
	v655 = int32(1)
	v656 = v649 + v655
	v658 = v648 - v655
	if v658 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	if v670 != int32(10) {
		v730 = int32(-154)
		goto L166
	} else {
		goto L173
	}
L170:
	;
	v669 = v658
	v670 = v650
	v671 = v656
	goto L169
L171:
	;
	if v650 != int32(13) {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v663 = int32(2)
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v656)), 0, 1))))
	v669 = v648 - v663
	v670 = v666
	v671 = v649 + v663
	goto L169
L173:
	;
	if v669 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v739 = int32(-132)
	goto L151
L175:
	;
	goto L176
L176:
	;
	v679 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v671)), 0, 1))))
	v680 = v669
	v681 = v671
	v682 = v679
	goto L167
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v714
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4))) = v715
	v730 = int32(0)
	goto L166
L178:
	;
	v688 = v680 - int32(1)
	if v688 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v739 = int32(-132)
	goto L151
L180:
	;
	goto L181
L181:
	;
	v697 = v688
	v698 = v681 + int32(1)
	goto L182
L182:
	;
	v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v698)), 0, 1))))
	if v703 != int32(32) {
		v714 = v697
		v715 = v698
		goto L177
	} else {
		goto L184
	}
L183:
	;
	v739 = int32(-132)
	goto L151
L184:
	;
	v706 = int32(1)
	v709 = v697 - v706
	if v709 != 0 {
		v697 = v709
		v698 = v698 + v706
		goto L182
	} else {
		goto L185
	}
L185:
	;
	goto L183
L186:
	;
	if v739 == int32(-132) {
		goto L71
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v746 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v745 + v746
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v749 - v746
	v754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v745)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 1))) = uint8(v754)
	v757 = v17 + int32(4)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v763 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = int32(-1)
	goto L1
L190:
	;
	if v888 != 0 {
		goto L225
	} else {
		goto L226
	}
L191:
	;
	v888 = int32(-132)
	goto L190
L192:
	;
	goto L193
L193:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 4)))
	v769 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v767)), 0, 1))))
	if v763 == int32(1) {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	switch v799 - int32(10) {
	case 0, 3:
		goto L207
	default:
		v829 = v797
		v830 = v798
		v831 = v799
		goto L206
	}
L195:
	;
	v797 = v763
	v798 = v767
	v799 = v769
	goto L194
L196:
	;
	goto L197
L197:
	;
	if v769 != int32(32) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v797 = v763
	v798 = v767
	v799 = v769
	goto L194
L199:
	;
	goto L200
L200:
	;
	v779 = v763
	v782 = v767
	goto L201
L201:
	;
	v784 = int32(1)
	v785 = v782 + v784
	v787 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782+(l3+int32(1)))), 0, 1))))
	v789 = v779 - v784
	if base.Ui32(v789) < base.Ui32(int32(2)) {
		v797 = v789
		v798 = v785
		v799 = v787
		goto L194
	} else {
		goto L203
	}
L202:
	;
	v797 = v789
	v798 = v785
	v799 = v787
	goto L194
L203:
	;
	if v787 == int32(32) {
		v779 = v789
		v782 = v785
		goto L201
	} else {
		goto L204
	}
L204:
	;
	goto L202
L205:
	;
	v888 = v879
	goto L190
L206:
	;
	if v831 != int32(32) {
		v863 = v829
		v864 = v830
		goto L216
	} else {
		goto L217
	}
L207:
	;
	v804 = int32(1)
	v805 = v798 + v804
	v807 = v797 - v804
	if v807 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	if v819 != int32(10) {
		v879 = int32(-154)
		goto L205
	} else {
		goto L212
	}
L209:
	;
	v818 = v807
	v819 = v799
	v820 = v805
	goto L208
L210:
	;
	if v799 != int32(13) {
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v812 = int32(2)
	v815 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v805)), 0, 1))))
	v818 = v797 - v812
	v819 = v815
	v820 = v798 + v812
	goto L208
L212:
	;
	if v818 == int32(0) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v888 = int32(-132)
	goto L190
L214:
	;
	goto L215
L215:
	;
	v828 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v820)), 0, 1))))
	v829 = v818
	v830 = v820
	v831 = v828
	goto L206
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v863
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 4))) = v864
	v879 = int32(0)
	goto L205
L217:
	;
	v837 = v829 - int32(1)
	if v837 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v888 = int32(-132)
	goto L190
L219:
	;
	goto L220
L220:
	;
	v846 = v837
	v847 = v830 + int32(1)
	goto L221
L221:
	;
	v852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v847)), 0, 1))))
	if v852 != int32(32) {
		v863 = v846
		v864 = v847
		goto L216
	} else {
		goto L223
	}
L222:
	;
	v888 = int32(-132)
	goto L190
L223:
	;
	v855 = int32(1)
	v858 = v846 - v855
	if v858 != 0 {
		v846 = v858
		v847 = v847 + v855
		goto L221
	} else {
		goto L224
	}
L224:
	;
	goto L222
L225:
	;
	if v888 == int32(-132) {
		goto L71
	} else {
		goto L228
	}
L226:
	;
	goto L227
L227:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v895 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v894 + v895
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v898 - v895
	v903 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v894)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v903)
	v905 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	v906 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 1))))
	v909 = base.B2i32(v903 == int32(61))
	if v903 == int32(61) {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = int32(-1)
	goto L1
L229:
	;
	v910 = v895
	goto L231
L230:
	;
	v910 = v299
	goto L231
L231:
	;
	v912 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 1))))
	v914 = base.B2i32(v912 == int32(61))
	if v912 == int32(61) {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(48)
	v928 = F_Base64_Decode(m, v17+int32(12), int32(4), v294, v17+int32(8))
	mBase = m.M
	if v928 < int32(0) {
		goto L238
	} else {
		goto L239
	}
L233:
	;
	v915 = int32(1)
	goto L235
L234:
	;
	v915 = v301
	goto L235
L235:
	;
	if v915 == int32(0) {
		goto L232
	} else {
		goto L236
	}
L236:
	;
	if v910 != 0 {
		goto L232
	} else {
		goto L237
	}
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = int32(-1)
	goto L1
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1089 = int32(-1)
	goto L1
L239:
	;
	goto L240
L240:
	;
	v934 = int32(1)
	if v905 == int32(61) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v940 = v934
	goto L243
L242:
	;
	v940 = v300
	goto L243
L243:
	;
	if v906 == int32(61) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v943 = v934
	goto L246
L245:
	;
	v943 = v940
	goto L246
L246:
	;
	if v912 == int32(61) {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v944 = v934
	goto L249
L248:
	;
	v944 = v943
	goto L249
L249:
	;
	if v903 == int32(61) {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v945 = v934
	goto L252
L251:
	;
	v945 = v944
	goto L252
L252:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v946 + v947
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v951) {
		v294 = v294 + v946
		v299 = v910
		v300 = v945
		v301 = v915
		goto L69
	} else {
		goto L253
	}
L253:
	;
	v960 = v951
	v963 = v945
	goto L67
L254:
	;
	v972, v972__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v972, v972__h)
	base.Simd_p_v128_store(m, l0, int32(24), v11, v11__h)
	v977 = int32(8)
	base.Simd_p_v128_store(m, l0, v977, v11, v11__h)
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v984 = int32(0)
	v985 = v981
	v987 = v960
	v990 = v963
	goto L255
L255:
	;
	v1001 = v985
	v1005 = int32(1) - v987
	goto L258
L256:
	;
	v1089 = base.B2i32(v1051 == int32(0))
	goto L1
L257:
	;
	goto L256
L258:
	;
	v1014 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001+l3)), 0, 1))))
	v1016 = v1014 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v1016) {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	if v1014 == int32(61) {
		goto L264
	} else {
		goto L265
	}
L260:
	;
	goto L259
L261:
	;
	if int32(1)<<(uint(v1016)%32)&int32(4194313) == int32(0) {
		goto L260
	} else {
		goto L262
	}
L262:
	;
	v1025 = int32(1)
	v1028 = v1005 + v1025
	if v1028 != v1025 {
		v1001 = v1001 + v1025
		v1005 = v1028
		goto L258
	} else {
		goto L263
	}
L263:
	;
	v1051 = v990
	goto L257
L264:
	;
	v1034 = int32(1)
	goto L266
L265:
	;
	v1034 = v990
	goto L266
L266:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984+(l0+v977))), 0, 1))) = uint8(v1014)
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v1038 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v1037 + v1038
	if v1005 != 0 {
		v984 = v984 + v1038
		v985 = v1001 + v1038
		v987 = int32(0) - v1005
		v990 = v1034
		goto L255
	} else {
		goto L267
	}
L267:
	;
	v1051 = v1034
	goto L257
L268:
	;
	v1089 = int32(1)
	goto L1
L269:
	;
	goto L270
L270:
	;
	v1061 = int32(1)
	v1062 = v1057 + l3
	v1065 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062-v1061)), 0, 1))))
	if v1057 == v1061 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1078 = v1065 & int32(255)
	if v1078 == int32(10) {
		v1089 = v1061
		goto L1
	} else {
		goto L274
	}
L272:
	;
	if v1065&int32(255) != int32(10) {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	v1074 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062-int32(2))), 0, 1))))
	v1089 = base.B2i32(v1074 != int32(61))
	goto L1
L274:
	;
	v1089 = base.B2i32(v1078 != int32(61))
	goto L1
}
func F_wolfSSL_EVP_DecryptInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F_wolfSSL_EVP_CipherInit(m, l0, l1, l3, l4, int32(0))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_wolfSSL_EVP_EncodeBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	if l0 == int32(0) {
		v25 = v10
	} else {
		if l1 == int32(0) {
			v25 = v10
		} else {
			v20 = F_DoBase64_Encode(m, l1, l2, l0, v8+int32(12), int32(2))
			mBase = m.M
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			if v20 != 0 {
				v23 = int32(-1)
			} else {
				v23 = v22
			}
			v25 = v23
		}
	}
	m.G0 = v8 + int32(16)
	return v25
}
func F_wolfSSL_EVP_EncodeInit(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v5, v5__h uint64
	_, _ = v5, v5__h
	v2, v2__h = 0x0, 0x0
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(0)
		v5, v5__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(36), v5, v5__h)
		base.Simd_p_v128_store(m, l0, int32(20), v2, v2__h)
		base.Simd_p_v128_store(m, l0, int32(4), v2, v2__h)
	} else {
	}
	return
}
func F_wolfSSL_EVP_EncryptInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F_wolfSSL_EVP_CipherInit(m, l0, l1, l3, l4, int32(1))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_wolfSSL_EVP_PKEY_CTX_hkdf_mode(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	if l0 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v5 != 0 {
			v7 = int32(1)
		} else {
			v7 = int32(0)
		}
	} else {
		v7 = int32(0)
	}
	if base.Ui32(l1) <= base.Ui32(int32(2)) {
		v11 = v7
	} else {
		v11 = int32(0)
	}
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = l1
	} else {
	}
	return v11
}
func F_wolfSSL_EVP_PKEY_CTX_new_id(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	v6 = F_wolfSSL_Malloc(m, int32(92))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			return int32(0)
		} else {
			v16 = int32(0)
			base.MemoryFill(m, v6+int32(8), v16, int32(84))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = int64(68719476736)
			v25 = F_wc_InitRng_ex(m, v6+int32(36), v16, int32(-2))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					F_wolfSSL_Free(m, v6)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					v32 = v6 + int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = l0
					v36 = int32(0)
					if l1 != 0 {
						v61 = v36
						F_wolfSSL_EVP_PKEY_free(m, v6)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							return v61
						}
					} else {
						v38 = F_wolfSSL_Malloc(m, int32(36))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							if v38 == int32(0) {
								v61 = v36
							} else {
								v42, v42__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v38, int32(4), v42, v42__h)
								base.Simd_p_v128_store(m, v38, int32(20), v42, v42__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v6
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
								if v49 == int32(0) {
								} else {
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									if v52 == int32(0) {
									} else {
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v55
									}
								}
								v60 = base.AtomicRmwAdd32(m, v32, int32(0), int32(1))
								v61 = v38
							}
							F_wolfSSL_EVP_PKEY_free(m, v6)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								return v61
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set_hkdf_md(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	v3 = int32(0)
	if l0 == v3 {
		v14 = v3
	} else {
		if l1 == int32(0) {
			v14 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v8 == int32(0) {
				v14 = v3
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = l1
				v14 = int32(1)
			}
		}
	}
	return v14
}
func F_wolfSSL_EVP_PKEY_CTX_set_rsa_keygen_bits(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
	} else {
	}
	return int32(1)
}
func F_wolfSSL_EVP_PKEY_assign_EC_KEY(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	v3 = int32(0)
	if l0 == v3 {
		v66 = v3
		return v66
	} else {
		if l1 == int32(0) {
			v66 = v3
			return v66
		} else {
			v10 = F_ECC_populate_EVP_PKEY(m, l0, l1)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v10 == int32(0) {
					v66 = v3
					return v66
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					if v16 == int32(0) {
						v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
						v30 = v28 & int32(247)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v30)
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						if v32 == int32(0) {
							v44 = v30
							v46 = v44 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							if v48 == int32(0) {
								v58 = v46
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
								v63 = v58 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
								v66 = int32(1)
								return v66
							} else {
								if v44&int32(2) == int32(0) {
									v58 = v46
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
									v63 = v58 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
									v66 = int32(1)
									return v66
								} else {
									F_wolfSSL_EC_KEY_free(m, v48)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
										v58 = v57
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
										v63 = v58 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
										v66 = int32(1)
										return v66
									}
								}
							}
						} else {
							if v28&int32(1) == int32(0) {
								v44 = v30
								v46 = v44 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v48 == int32(0) {
									v58 = v46
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
									v63 = v58 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
									v66 = int32(1)
									return v66
								} else {
									if v44&int32(2) == int32(0) {
										v58 = v46
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
										v63 = v58 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
										v66 = int32(1)
										return v66
									} else {
										F_wolfSSL_EC_KEY_free(m, v48)
										mBase = m.M
										v56 = m.ExcPending
										if v56 != 0 {
											return int32(0)
										} else {
											v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
											v58 = v57
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
											v63 = v58 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
											v66 = int32(1)
											return v66
										}
									}
								}
							} else {
								F_wolfSSL_DH_free(m, v32)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
									v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
									v44 = v43
									v46 = v44 & int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									if v48 == int32(0) {
										v58 = v46
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
										v63 = v58 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
										v66 = int32(1)
										return v66
									} else {
										if v44&int32(2) == int32(0) {
											v58 = v46
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
											v63 = v58 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
											v66 = int32(1)
											return v66
										} else {
											F_wolfSSL_EC_KEY_free(m, v48)
											mBase = m.M
											v56 = m.ExcPending
											if v56 != 0 {
												return int32(0)
											} else {
												v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
												v58 = v57
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
												v63 = v58 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
												v66 = int32(1)
												return v66
											}
										}
									}
								}
							}
						}
					} else {
						v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
						if v19&int32(8) == int32(0) {
							v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
							v30 = v28 & int32(247)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v30)
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v32 == int32(0) {
								v44 = v30
								v46 = v44 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v48 == int32(0) {
									v58 = v46
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
									v63 = v58 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
									v66 = int32(1)
									return v66
								} else {
									if v44&int32(2) == int32(0) {
										v58 = v46
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
										v63 = v58 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
										v66 = int32(1)
										return v66
									} else {
										F_wolfSSL_EC_KEY_free(m, v48)
										mBase = m.M
										v56 = m.ExcPending
										if v56 != 0 {
											return int32(0)
										} else {
											v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
											v58 = v57
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
											v63 = v58 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
											v66 = int32(1)
											return v66
										}
									}
								}
							} else {
								if v28&int32(1) == int32(0) {
									v44 = v30
									v46 = v44 & int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									if v48 == int32(0) {
										v58 = v46
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
										v63 = v58 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
										v66 = int32(1)
										return v66
									} else {
										if v44&int32(2) == int32(0) {
											v58 = v46
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
											v63 = v58 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
											v66 = int32(1)
											return v66
										} else {
											F_wolfSSL_EC_KEY_free(m, v48)
											mBase = m.M
											v56 = m.ExcPending
											if v56 != 0 {
												return int32(0)
											} else {
												v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
												v58 = v57
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
												v63 = v58 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
												v66 = int32(1)
												return v66
											}
										}
									}
								} else {
									F_wolfSSL_DH_free(m, v32)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
										v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
										v44 = v43
										v46 = v44 & int32(254)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										if v48 == int32(0) {
											v58 = v46
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
											v63 = v58 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
											v66 = int32(1)
											return v66
										} else {
											if v44&int32(2) == int32(0) {
												v58 = v46
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
												v63 = v58 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
												v66 = int32(1)
												return v66
											} else {
												F_wolfSSL_EC_KEY_free(m, v48)
												mBase = m.M
												v56 = m.ExcPending
												if v56 != 0 {
													return int32(0)
												} else {
													v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
													v58 = v57
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
													v63 = v58 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
													v66 = int32(1)
													return v66
												}
											}
										}
									}
								}
							}
						} else {
							F_wolfSSL_RSA_free(m, v16)
							mBase = m.M
							v25 = m.ExcPending
							if v25 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
								v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
								v30 = v28 & int32(247)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v30)
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								if v32 == int32(0) {
									v44 = v30
									v46 = v44 & int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									if v48 == int32(0) {
										v58 = v46
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
										v63 = v58 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
										v66 = int32(1)
										return v66
									} else {
										if v44&int32(2) == int32(0) {
											v58 = v46
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
											v63 = v58 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
											v66 = int32(1)
											return v66
										} else {
											F_wolfSSL_EC_KEY_free(m, v48)
											mBase = m.M
											v56 = m.ExcPending
											if v56 != 0 {
												return int32(0)
											} else {
												v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
												v58 = v57
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
												v63 = v58 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
												v66 = int32(1)
												return v66
											}
										}
									}
								} else {
									if v28&int32(1) == int32(0) {
										v44 = v30
										v46 = v44 & int32(254)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										if v48 == int32(0) {
											v58 = v46
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
											v63 = v58 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
											v66 = int32(1)
											return v66
										} else {
											if v44&int32(2) == int32(0) {
												v58 = v46
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
												v63 = v58 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
												v66 = int32(1)
												return v66
											} else {
												F_wolfSSL_EC_KEY_free(m, v48)
												mBase = m.M
												v56 = m.ExcPending
												if v56 != 0 {
													return int32(0)
												} else {
													v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
													v58 = v57
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
													v63 = v58 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
													v66 = int32(1)
													return v66
												}
											}
										}
									} else {
										F_wolfSSL_DH_free(m, v32)
										mBase = m.M
										v40 = m.ExcPending
										if v40 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
											v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
											v44 = v43
											v46 = v44 & int32(254)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v46)
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
											if v48 == int32(0) {
												v58 = v46
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
												v63 = v58 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
												v66 = int32(1)
												return v66
											} else {
												if v44&int32(2) == int32(0) {
													v58 = v46
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
													v63 = v58 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
													v66 = int32(1)
													return v66
												} else {
													F_wolfSSL_EC_KEY_free(m, v48)
													mBase = m.M
													v56 = m.ExcPending
													if v56 != 0 {
														return int32(0)
													} else {
														v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
														v58 = v57
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
														v63 = v58 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v63)
														v66 = int32(1)
														return v66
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
func F_wolfSSL_EVP_PKEY_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v334 int32
	_ = v334
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	v6 = int32(-1)
	if l0 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v536
L2:
	;
	if l1 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v11 != v12 {
		v536 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	switch v11 - int32(16) {
	case 0:
		goto L7
	default:
		v536 = v6
		goto L1
	case 2:
		goto L6
	}
L5:
	;
	v536 = int32(0)
	goto L1
L6:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v456 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L188
	}
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v16 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))))
	if v19&int32(1) == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	if v16 != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L11
L11:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	if v133 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L12:
	;
	if v130 != int32(1) {
		v536 = v6
		goto L1
	} else {
		goto L65
	}
L13:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v29 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	if v26 != 0 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v130 = int32(-1)
	goto L12
L17:
	;
	goto L16
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16488, 4))) = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v57 != 0 {
		goto L27
	} else {
		goto L28
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16488, 4))) = int32(0)
	v130 = int32(-1)
	goto L12
L20:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v39 == int32(0) {
		goto L18
	} else {
		goto L24
	}
L21:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v32 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v35 = F_sp_copy(m, v32, v26)
	mBase = m.M
	if v35 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v42 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	v47 = F_sp_copy(m, v42, v26+int32(2060))
	mBase = m.M
	if v47 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	goto L19
L27:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	if v58 != 0 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	goto L29
L29:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v68 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16488, 4))) = int32(1)
	goto L29
L31:
	;
	v61 = F_sp_copy(m, v58, v26+int32(4120))
	mBase = m.M
	if v61 == int32(0) {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v130 = int32(-1)
	goto L12
L34:
	;
	goto L33
L35:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v79 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L36:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v71 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v74 = F_sp_copy(m, v71, v26+int32(6180))
	mBase = m.M
	if v74 == int32(0) {
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v130 = int32(-1)
	goto L12
L40:
	;
	goto L39
L41:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v90 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L42:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v82 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v85 = F_sp_copy(m, v82, v26+int32(8240))
	mBase = m.M
	if v85 == int32(0) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v130 = int32(-1)
	goto L12
L46:
	;
	goto L45
L47:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	if v101 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L48:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	if v93 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v96 = F_sp_copy(m, v93, v26+int32(10300))
	mBase = m.M
	if v96 == int32(0) {
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v130 = int32(-1)
	goto L12
L52:
	;
	goto L51
L53:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v112 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L54:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	if v104 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v107 = F_sp_copy(m, v104, v26+int32(12360))
	mBase = m.M
	if v107 == int32(0) {
		goto L53
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v130 = int32(-1)
	goto L12
L58:
	;
	goto L57
L59:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))))
	v124 = int32(1)
	v125 = v123 | v124
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))) = uint8(v125)
	v130 = v124
	goto L12
L60:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
	if v115 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v118 = F_sp_copy(m, v115, v26+int32(14420))
	mBase = m.M
	if v118 == int32(0) {
		goto L59
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v130 = int32(-1)
	goto L12
L64:
	;
	goto L63
L65:
	;
	goto L11
L66:
	;
	if v138 <= int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L70
	}
L67:
	;
	v138 = int32(-173)
	goto L66
L68:
	;
	goto L69
L69:
	;
	v137 = F_sp_unsigned_bin_size(m, v133)
	mBase = m.M
	v138 = v137
	goto L66
L70:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v141 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L71
	}
L71:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 56, 1))))
	if v144&int32(1) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	if v141 != 0 {
		goto L77
	} else {
		goto L78
	}
L73:
	;
	goto L74
L74:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 36, 4)))
	if v258 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L75:
	;
	if v255 != int32(1) {
		v536 = v6
		goto L1
	} else {
		goto L128
	}
L76:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v154 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L77:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 36, 4)))
	if v151 != 0 {
		goto L76
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v255 = int32(-1)
	goto L75
L80:
	;
	goto L79
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16488, 4))) = int32(0)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	if v182 != 0 {
		goto L90
	} else {
		goto L91
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16488, 4))) = int32(0)
	v255 = int32(-1)
	goto L75
L83:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	if v164 == int32(0) {
		goto L81
	} else {
		goto L87
	}
L84:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	if v157 == int32(0) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v160 = F_sp_copy(m, v157, v151)
	mBase = m.M
	if v160 == int32(0) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L82
L87:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	if v167 == int32(0) {
		goto L82
	} else {
		goto L88
	}
L88:
	;
	v172 = F_sp_copy(m, v167, v151+int32(2060))
	mBase = m.M
	if v172 == int32(0) {
		goto L81
	} else {
		goto L89
	}
L89:
	;
	goto L82
L90:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	if v183 != 0 {
		goto L94
	} else {
		goto L95
	}
L91:
	;
	goto L92
L92:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4)))
	if v193 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16488, 4))) = int32(1)
	goto L92
L94:
	;
	v186 = F_sp_copy(m, v183, v151+int32(4120))
	mBase = m.M
	if v186 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v255 = int32(-1)
	goto L75
L97:
	;
	goto L96
L98:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 4)))
	if v204 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L99:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	if v196 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v199 = F_sp_copy(m, v196, v151+int32(6180))
	mBase = m.M
	if v199 == int32(0) {
		goto L98
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v255 = int32(-1)
	goto L75
L103:
	;
	goto L102
L104:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 20, 4)))
	if v215 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L105:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	if v207 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v210 = F_sp_copy(m, v207, v151+int32(8240))
	mBase = m.M
	if v210 == int32(0) {
		goto L104
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v255 = int32(-1)
	goto L75
L109:
	;
	goto L108
L110:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 24, 4)))
	if v226 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L111:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	if v218 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v221 = F_sp_copy(m, v218, v151+int32(10300))
	mBase = m.M
	if v221 == int32(0) {
		goto L110
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v255 = int32(-1)
	goto L75
L115:
	;
	goto L114
L116:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 28, 4)))
	if v237 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L117:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
	if v229 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v232 = F_sp_copy(m, v229, v151+int32(12360))
	mBase = m.M
	if v232 == int32(0) {
		goto L116
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v255 = int32(-1)
	goto L75
L121:
	;
	goto L120
L122:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 56, 1))))
	v249 = int32(1)
	v250 = v248 | v249
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 56, 1))) = uint8(v250)
	v255 = v249
	goto L75
L123:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	if v240 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v243 = F_sp_copy(m, v240, v151+int32(14420))
	mBase = m.M
	if v243 == int32(0) {
		goto L122
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v255 = int32(-1)
	goto L75
L127:
	;
	goto L126
L128:
	;
	goto L74
L129:
	;
	if v263 <= int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L133
	}
L130:
	;
	v263 = int32(-173)
	goto L129
L131:
	;
	goto L132
L132:
	;
	v262 = F_sp_unsigned_bin_size(m, v258)
	mBase = m.M
	v263 = v262
	goto L129
L133:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 36, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 36, 4)))
	if v267 == v269 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	if v357 != 0 {
		v536 = v6
		goto L1
	} else {
		goto L160
	}
L135:
	;
	v357 = int32(0)
	goto L134
L136:
	;
	goto L137
L137:
	;
	v277 = int32(-1)
	if v267 == int32(0) {
		v346 = v277
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v357 = v346
	goto L134
L139:
	;
	if v269 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v357 = int32(1)
	goto L134
L141:
	;
	goto L142
L142:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 1))))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 4, 1))))
	if base.Ui32(v284) < base.Ui32(v283) {
		v346 = v277
		goto L138
	} else {
		goto L143
	}
L143:
	;
	v286 = int32(1)
	if base.Ui32(v283) < base.Ui32(v284) {
		v346 = v286
		goto L138
	} else {
		goto L144
	}
L144:
	;
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 2))))
	v289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 2))))
	if base.Ui32(v289) < base.Ui32(v288) {
		v334 = v286
		goto L145
	} else {
		goto L146
	}
L145:
	;
	if v283 == int32(1) {
		goto L157
	} else {
		goto L158
	}
L146:
	;
	if base.Ui32(v288) < base.Ui32(v289) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v334 = int32(-1)
	goto L145
L148:
	;
	v292 = int32(0)
	if v288 == v292 {
		v334 = v292
		goto L145
	} else {
		goto L149
	}
L149:
	;
	v300 = v288<<(uint(int32(2))%32) + int32(4)
	v303 = v267 + v300
	v304 = v269 + v300
	v309 = v288 + int32(1)
	goto L150
L150:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	if base.Ui32(v311) < base.Ui32(v310) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v334 = v292
	goto L145
L152:
	;
	v334 = int32(1)
	goto L145
L153:
	;
	goto L154
L154:
	;
	if base.Ui32(v310) < base.Ui32(v311) {
		goto L147
	} else {
		goto L155
	}
L155:
	;
	v315 = int32(4)
	v320 = v309 - int32(1)
	if int32(2) <= v320 {
		v303 = v303 - v315
		v304 = v304 - v315
		v309 = v320
		goto L150
	} else {
		goto L156
	}
L156:
	;
	goto L151
L157:
	;
	v342 = int32(0) - v334
	goto L159
L158:
	;
	v342 = v334
	goto L159
L159:
	;
	v346 = v342
	goto L138
L160:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 36, 4)))
	v360 = int32(2060)
	v361 = v359 + v360
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 36, 4)))
	v365 = v363 + v360
	if v361 == v365 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	if v453 == int32(0) {
		goto L5
	} else {
		goto L187
	}
L162:
	;
	v453 = int32(0)
	goto L161
L163:
	;
	goto L164
L164:
	;
	v373 = int32(-1)
	if v361 == int32(0) {
		v442 = v373
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v453 = v442
	goto L161
L166:
	;
	if v365 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v453 = int32(1)
	goto L161
L168:
	;
	goto L169
L169:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 4, 1))))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 1))))
	if base.Ui32(v380) < base.Ui32(v379) {
		v442 = v373
		goto L165
	} else {
		goto L170
	}
L170:
	;
	v382 = int32(1)
	if base.Ui32(v379) < base.Ui32(v380) {
		v442 = v382
		goto L165
	} else {
		goto L171
	}
L171:
	;
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 2))))
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	if base.Ui32(v385) < base.Ui32(v384) {
		v430 = v382
		goto L172
	} else {
		goto L173
	}
L172:
	;
	if v379 == int32(1) {
		goto L184
	} else {
		goto L185
	}
L173:
	;
	if base.Ui32(v384) < base.Ui32(v385) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v430 = int32(-1)
	goto L172
L175:
	;
	v388 = int32(0)
	if v384 == v388 {
		v430 = v388
		goto L172
	} else {
		goto L176
	}
L176:
	;
	v396 = v384<<(uint(int32(2))%32) + int32(4)
	v399 = v361 + v396
	v400 = v365 + v396
	v405 = v384 + int32(1)
	goto L177
L177:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	if base.Ui32(v407) < base.Ui32(v406) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	v430 = v388
	goto L172
L179:
	;
	v430 = int32(1)
	goto L172
L180:
	;
	goto L181
L181:
	;
	if base.Ui32(v406) < base.Ui32(v407) {
		goto L174
	} else {
		goto L182
	}
L182:
	;
	v411 = int32(4)
	v416 = v405 - int32(1)
	if int32(2) <= v416 {
		v399 = v399 - v411
		v400 = v400 - v411
		v405 = v416
		goto L177
	} else {
		goto L183
	}
L183:
	;
	goto L178
L184:
	;
	v438 = int32(0) - v430
	goto L186
L185:
	;
	v438 = v430
	goto L186
L186:
	;
	v442 = v438
	goto L165
L187:
	;
	v536 = v6
	goto L1
L188:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 12, 4)))
	if v459 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L189
	}
L189:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v462 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L190
	}
L190:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 12, 4)))
	if v465 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L191
	}
L191:
	;
	v468 = int32(0)
	if v459 == v468 {
		v476 = v468
		goto L193
	} else {
		goto L194
	}
L192:
	;
	if v476 <= int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L196
	}
L193:
	;
	goto L192
L194:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 16, 4)))
	if v471 == int32(0) {
		v476 = v468
		goto L193
	} else {
		goto L195
	}
L195:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v476 = v474
	goto L193
L196:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 12, 4)))
	v481 = int32(0)
	if v480 == v481 {
		v489 = v481
		goto L198
	} else {
		goto L199
	}
L197:
	;
	if v489 <= int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L201
	}
L198:
	;
	goto L197
L199:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 16, 4)))
	if v484 == int32(0) {
		v489 = v481
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4)))
	v489 = v487
	goto L198
L201:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 4)))
	if v493 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L202
	}
L202:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4)))
	if v497 == int32(0) {
		v536 = v6
		goto L1
	} else {
		goto L203
	}
L203:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
	if v500 != v501 {
		v536 = v6
		goto L1
	} else {
		goto L204
	}
L204:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 12, 4)))
	v504 = int32(24)
	v505 = v503 + v504
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 12, 4)))
	v508 = v506 + v504
	v510 = int32(-173)
	if v505 == int32(0) {
		v526 = v510
		goto L206
	} else {
		goto L207
	}
L205:
	;
	if v526 != 0 {
		v536 = v6
		goto L1
	} else {
		goto L211
	}
L206:
	;
	goto L205
L207:
	;
	if v508 == int32(0) {
		v526 = v510
		goto L206
	} else {
		goto L208
	}
L208:
	;
	v515 = F_sp_cmp(m, v505, v508)
	mBase = m.M
	if v515 != 0 {
		v526 = v515
		goto L206
	} else {
		goto L209
	}
L209:
	;
	v538 = int32(2084)
	v520 = F_sp_cmp(m, v503+v538, v506+v538)
	mBase = m.M
	if v520 != 0 {
		v526 = v520
		goto L206
	} else {
		goto L210
	}
L210:
	;
	v540 = int32(4144)
	v525 = F_sp_cmp(m, v503+v540, v506+v540)
	mBase = m.M
	v526 = v525
	goto L206
L211:
	;
	goto L5
}
func F_wolfSSL_EVP_PKEY_copy_parameters(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v364 int32
	_ = v364
	v3 = int32(0)
	if l0 == v3 {
		v364 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v364
L2:
	;
	if l1 == int32(0) {
		v364 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	switch v17 - int32(18) {
	case 0:
		goto L11
	default:
		v364 = v3
		goto L1
	case 10:
		goto L10
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v11
	v17 = v11
	goto L4
L6:
	;
	goto L7
L7:
	;
	if v12 != v11 {
		v364 = v3
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v17 = v12
	goto L4
L9:
	;
	v364 = int32(1)
	goto L1
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v58 == int32(0) {
		v364 = v3
		goto L1
	} else {
		goto L19
	}
L11:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v20 == int32(0) {
		v364 = v3
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v23 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v28 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v40 = v20
	v41 = v23
	goto L15
L15:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v56
	goto L9
L16:
	;
	return int32(0)
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v28
	if v28 == int32(0) {
		v364 = v3
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
	v37 = v35 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v37)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v40 = v39
	v41 = v28
	goto L15
L19:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v61 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v64 = F_wolfSSL_DH_new(m)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L16
	} else {
		goto L23
	}
L21:
	;
	v73 = v61
	goto L22
L22:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v74 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v64
	if v64 == int32(0) {
		v364 = v3
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
	v71 = v69 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v71)
	v73 = v64
	goto L22
L25:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L16
	} else {
		goto L28
	}
L26:
	;
	v79 = v73
	goto L27
L27:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v80 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v79 = v78
	goto L27
L29:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	F_wolfSSL_Free(m, v80)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L16
	} else {
		goto L32
	}
L30:
	;
	v85 = v79
	goto L31
L31:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	if v86 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v85 = v84
	goto L31
L33:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	F_wolfSSL_Free(m, v86)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L16
	} else {
		goto L36
	}
L34:
	;
	v91 = v85
	goto L35
L35:
	;
	v92 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v92
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v92
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4))) = v92
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v102 == v92 {
		v364 = v92
		goto L1
	} else {
		goto L37
	}
L36:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v91 = v90
	goto L35
L37:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	if v105 == int32(0) {
		v364 = v92
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v109 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L16
	} else {
		goto L39
	}
L39:
	;
	if v109 == int32(0) {
		v364 = v92
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v113 = int32(0)
	base.MemoryFill(m, v109, v113, int32(2068))
	v117 = v109 + int32(8)
	if v117 == v113 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v117
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	if v132 != 0 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	goto L41
L43:
	;
	goto L44
L44:
	;
	v121 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 2))) = uint16(v121)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))) = uint8(v121)
	v127 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 2, 2))) = uint16(v127)
	goto L41
L45:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v181
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = v109
	v185 = int32(0)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	if v187 == v185 {
		v364 = v185
		goto L1
	} else {
		goto L69
	}
L46:
	;
	v133 = int32(0)
	v142 = base.B2i32(v132 == v133) | base.B2i32(v117 == v133)
	if v142 != 0 {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	goto L48
L48:
	;
	F_wolfSSL_Free(m, v109)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L16
	} else {
		goto L68
	}
L49:
	;
	goto L48
L50:
	;
	if v170 == int32(0) {
		goto L45
	} else {
		goto L66
	}
L51:
	;
	v143 = int32(-98)
	goto L53
L52:
	;
	v143 = v133
	goto L53
L53:
	;
	v145 = base.B2i32(v132 == v117)
	if v132 == v117 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v146 = v143
	goto L56
L55:
	;
	v146 = int32(-98)
	goto L56
L56:
	;
	if v132 == v117 {
		v170 = v146
		goto L57
	} else {
		goto L58
	}
L57:
	;
	goto L50
L58:
	;
	if v142 != 0 {
		v170 = v146
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 2, 2))))
	if base.Ui32(v149) < base.Ui32(v148) {
		v170 = int32(-98)
		goto L57
	} else {
		goto L60
	}
L60:
	;
	if v148 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 2))) = uint16(v165)
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))) = uint8(v167)
	v170 = int32(0)
	goto L57
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = int32(0)
	goto L61
L63:
	;
	goto L64
L64:
	;
	v156 = v148 << (uint(int32(2)) % 32)
	if v156 == int32(0) {
		goto L61
	} else {
		goto L65
	}
L65:
	;
	base.MemoryCopy(m, v109+int32(16), v132+int32(8), v156)
	goto L61
L66:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	goto L49
L68:
	;
	return int32(0)
L69:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	if v190 == int32(0) {
		v364 = v185
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v194 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L16
	} else {
		goto L71
	}
L71:
	;
	if v194 == int32(0) {
		v364 = v185
		goto L1
	} else {
		goto L72
	}
L72:
	;
	v198 = int32(0)
	base.MemoryFill(m, v194, v198, int32(2068))
	v202 = v194 + int32(8)
	if v202 == v198 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4))) = v202
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	if v217 != 0 {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	goto L73
L75:
	;
	goto L76
L76:
	;
	v206 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 2))) = uint16(v206)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4))) = v206
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 1))) = uint8(v206)
	v212 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 2, 2))) = uint16(v212)
	goto L73
L77:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v266
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4))) = v194
	v270 = int32(0)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4)))
	if v272 == v270 {
		v364 = v270
		goto L1
	} else {
		goto L101
	}
L78:
	;
	v218 = int32(0)
	v227 = base.B2i32(v217 == v218) | base.B2i32(v202 == v218)
	if v227 != 0 {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	goto L80
L80:
	;
	F_wolfSSL_Free(m, v194)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L16
	} else {
		goto L100
	}
L81:
	;
	goto L80
L82:
	;
	if v255 == int32(0) {
		goto L77
	} else {
		goto L98
	}
L83:
	;
	v228 = int32(-98)
	goto L85
L84:
	;
	v228 = v218
	goto L85
L85:
	;
	v230 = base.B2i32(v217 == v202)
	if v217 == v202 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v231 = v228
	goto L88
L87:
	;
	v231 = int32(-98)
	goto L88
L88:
	;
	if v217 == v202 {
		v255 = v231
		goto L89
	} else {
		goto L90
	}
L89:
	;
	goto L82
L90:
	;
	if v227 != 0 {
		v255 = v231
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 2, 2))))
	if base.Ui32(v234) < base.Ui32(v233) {
		v255 = int32(-98)
		goto L89
	} else {
		goto L92
	}
L92:
	;
	if v233 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 2))) = uint16(v250)
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 1))) = uint8(v252)
	v255 = int32(0)
	goto L89
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4))) = int32(0)
	goto L93
L95:
	;
	goto L96
L96:
	;
	v241 = v233 << (uint(int32(2)) % 32)
	if v241 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	base.MemoryCopy(m, v194+int32(16), v217+int32(8), v241)
	goto L93
L98:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
	goto L81
L100:
	;
	return int32(0)
L101:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
	if v275 == int32(0) {
		v364 = v270
		goto L1
	} else {
		goto L102
	}
L102:
	;
	v279 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L16
	} else {
		goto L103
	}
L103:
	;
	if v279 == int32(0) {
		v364 = v270
		goto L1
	} else {
		goto L104
	}
L104:
	;
	v283 = int32(0)
	base.MemoryFill(m, v279, v283, int32(2068))
	v287 = v279 + int32(8)
	if v287 == v283 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4))) = v287
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
	if v302 != 0 {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	goto L105
L107:
	;
	goto L108
L108:
	;
	v291 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 2))) = uint16(v291)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 4))) = v291
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 1))) = uint8(v291)
	v297 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 2, 2))) = uint16(v297)
	goto L105
L109:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v351
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 8, 4))) = v279
	goto L9
L110:
	;
	v303 = int32(0)
	v312 = base.B2i32(v302 == v303) | base.B2i32(v287 == v303)
	if v312 != 0 {
		goto L115
	} else {
		goto L116
	}
L111:
	;
	goto L112
L112:
	;
	F_wolfSSL_Free(m, v279)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L16
	} else {
		goto L132
	}
L113:
	;
	goto L112
L114:
	;
	if v340 == int32(0) {
		goto L109
	} else {
		goto L130
	}
L115:
	;
	v313 = int32(-98)
	goto L117
L116:
	;
	v313 = v303
	goto L117
L117:
	;
	v315 = base.B2i32(v302 == v287)
	if v302 == v287 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v316 = v313
	goto L120
L119:
	;
	v316 = int32(-98)
	goto L120
L120:
	;
	if v302 == v287 {
		v340 = v316
		goto L121
	} else {
		goto L122
	}
L121:
	;
	goto L114
L122:
	;
	if v312 != 0 {
		v340 = v316
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 2))))
	v319 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 2, 2))))
	if base.Ui32(v319) < base.Ui32(v318) {
		v340 = int32(-98)
		goto L121
	} else {
		goto L124
	}
L124:
	;
	if v318 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 2))) = uint16(v335)
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 1))) = uint8(v337)
	v340 = int32(0)
	goto L121
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 4))) = int32(0)
	goto L125
L127:
	;
	goto L128
L128:
	;
	v326 = v318 << (uint(int32(2)) % 32)
	if v326 == int32(0) {
		goto L125
	} else {
		goto L129
	}
L129:
	;
	base.MemoryCopy(m, v279+int32(16), v302+int32(8), v326)
	goto L125
L130:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4)))
	goto L113
L132:
	;
	return int32(0)
}
func F_wolfSSL_EVP_PKEY_derive_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		F_wolfSSL_EVP_PKEY_free(m, v6)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(256)
			return int32(1)
		}
	}
}
func F_wolfSSL_EVP_PKEY_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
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
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	v6 = int32(0)
	if l0 == v6 {
		v160 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v160
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 == int32(0) {
		v160 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v13 != int32(64) {
		v160 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v16 != int32(16) {
		v160 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if l1 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v155
	v160 = int32(1)
	goto L1
L7:
	;
	if v19 == int32(0) {
		v160 = v6
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v149 = F_wolfSSL_RSA_public_encrypt(m, l4, l3, l1, v19, v148)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L74
	} else {
		goto L75
	}
L10:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 1))))
	if v24&int32(1) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v19 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	goto L13
L13:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	if v138 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L14:
	;
	if v135 != int32(1) {
		v160 = v6
		goto L1
	} else {
		goto L67
	}
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v34 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	if v31 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v135 = int32(-1)
	goto L14
L19:
	;
	goto L18
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16488, 4))) = int32(0)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v62 != 0 {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16488, 4))) = int32(0)
	v135 = int32(-1)
	goto L14
L22:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v44 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L23:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v37 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v40 = F_sp_copy(m, v37, v31)
	mBase = m.M
	if v40 == int32(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v47 == int32(0) {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	v52 = F_sp_copy(m, v47, v31+int32(2060))
	mBase = m.M
	if v52 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v63 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v73 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16488, 4))) = int32(1)
	goto L31
L33:
	;
	v66 = F_sp_copy(m, v63, v31+int32(4120))
	mBase = m.M
	if v66 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v135 = int32(-1)
	goto L14
L36:
	;
	goto L35
L37:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	if v84 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	if v76 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v79 = F_sp_copy(m, v76, v31+int32(6180))
	mBase = m.M
	if v79 == int32(0) {
		goto L37
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v135 = int32(-1)
	goto L14
L42:
	;
	goto L41
L43:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	if v95 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	if v87 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v90 = F_sp_copy(m, v87, v31+int32(8240))
	mBase = m.M
	if v90 == int32(0) {
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v135 = int32(-1)
	goto L14
L48:
	;
	goto L47
L49:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	if v106 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L50:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v98 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v101 = F_sp_copy(m, v98, v31+int32(10300))
	mBase = m.M
	if v101 == int32(0) {
		goto L49
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v135 = int32(-1)
	goto L14
L54:
	;
	goto L53
L55:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	if v117 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v109 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v112 = F_sp_copy(m, v109, v31+int32(12360))
	mBase = m.M
	if v112 == int32(0) {
		goto L55
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v135 = int32(-1)
	goto L14
L60:
	;
	goto L59
L61:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 1))))
	v129 = int32(1)
	v130 = v128 | v129
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 1))) = uint8(v130)
	v135 = v129
	goto L14
L62:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	if v120 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v123 = F_sp_copy(m, v120, v31+int32(14420))
	mBase = m.M
	if v123 == int32(0) {
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v135 = int32(-1)
	goto L14
L66:
	;
	goto L65
L67:
	;
	goto L13
L68:
	;
	if l2 == int32(0) {
		v160 = v6
		goto L1
	} else {
		goto L72
	}
L69:
	;
	v143 = int32(-173)
	goto L68
L70:
	;
	goto L71
L71:
	;
	v142 = F_sp_unsigned_bin_size(m, v138)
	mBase = m.M
	v143 = v142
	goto L68
L72:
	;
	if int32(0) < v143 {
		v155 = v143
		goto L6
	} else {
		goto L73
	}
L73:
	;
	v160 = v6
	goto L1
L74:
	;
	return int32(0)
L75:
	;
	if v149 < int32(0) {
		v160 = v6
		goto L1
	} else {
		goto L76
	}
L76:
	;
	v155 = v149
	goto L6
}
func F_wolfSSL_EVP_PKEY_get1_EC_KEY(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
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
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l0 == v2 {
		v175 = v2
		m.G0 = v9 + int32(16)
		return v175
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v13 != int32(18) {
			v175 = v2
			m.G0 = v9 + int32(16)
			return v175
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			if v16 != 0 {
				v21 = base.AtomicRmwAdd32(m, v16+int32(28), int32(0), int32(1))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				v175 = v22
				m.G0 = v9 + int32(16)
				return v175
			} else {
				v23 = int32(0)
				v26 = F_wolfSSL_EC_KEY_new_ex(m, v23, int32(-2))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v26
					if v26 == int32(0) {
						v175 = v23
						m.G0 = v9 + int32(16)
						return v175
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v35 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v35
						if v34 <= v35 {
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v168 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v26, v165, v166, int32(2))
							mBase = m.M
							v169 = m.ExcPending
							if v169 != 0 {
								return int32(0)
							} else {
								if v168 == int32(1) {
									v175 = v26
									m.G0 = v9 + int32(16)
									return v175
								} else {
									F_wolfSSL_EC_KEY_free(m, v26)
									mBase = m.M
									v173 = m.ExcPending
									if v173 != 0 {
										return int32(0)
									} else {
										v175 = int32(0)
										m.G0 = v9 + int32(16)
										return v175
									}
								}
							}
						} else {
							if v33 == int32(0) {
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v168 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v26, v165, v166, int32(2))
								mBase = m.M
								v169 = m.ExcPending
								if v169 != 0 {
									return int32(0)
								} else {
									if v168 == int32(1) {
										v175 = v26
										m.G0 = v9 + int32(16)
										return v175
									} else {
										F_wolfSSL_EC_KEY_free(m, v26)
										mBase = m.M
										v173 = m.ExcPending
										if v173 != 0 {
											return int32(0)
										} else {
											v175 = int32(0)
											m.G0 = v9 + int32(16)
											return v175
										}
									}
								}
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
								if v41 == int32(0) {
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									v168 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v26, v165, v166, int32(2))
									mBase = m.M
									v169 = m.ExcPending
									if v169 != 0 {
										return int32(0)
									} else {
										if v168 == int32(1) {
											v175 = v26
											m.G0 = v9 + int32(16)
											return v175
										} else {
											F_wolfSSL_EC_KEY_free(m, v26)
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
												return int32(0)
											} else {
												v175 = int32(0)
												m.G0 = v9 + int32(16)
												return v175
											}
										}
									}
								} else {
									v44 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 22, 2))) = uint16(v44)
									v51 = F_ToTraditionalInline_ex2(m, v33, v9+int32(12), v34, v9+int32(8), v44)
									mBase = m.M
									if int32(0) <= v51 {
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 22, 2))) = uint16(v54)
										v59 = v9 + int32(12)
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
										v61 = int32(0)
										v64 = m.G0
										v66 = v64 - int32(256)
										m.G0 = v66
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 15, 1))) = uint8(v61)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v61
										v87 = F_ToTraditionalInline_ex2(m, v33, v59, v34, v66+int32(8), v66+int32(4))
										mBase = m.M
										if v61 <= v87 {
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
											v91 = int32(0)
											v93 = F_wc_ecc_get_oid(m, v90, v91, v91)
											mBase = m.M
											v94 = v93
										} else {
											v94 = v61
										}
										if base.B2i32(v33 != v61)&base.B2i32(v59 != v61)&base.B2i32(v60 != v61)&base.B2i32(v34 != v61) == int32(0) {
											v145 = int32(-173)
										} else {
											v99 = v66 + int32(16)
											base.MemoryFill(m, v99, int32(0), int32(224))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 144, 4))) = int32(3)
											v105 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 68, 1))) = uint8(v105)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 52, 4))) = v66 + int32(15)
											v115 = F_GetASN_Items(m, int32(15942176), v99, int32(8), v105, v33, v59, v34)
											mBase = m.M
											v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 15, 1))))
											if v117 != v105 {
												v120 = int32(-140)
											} else {
												v120 = v115
											}
											if v115 != 0 {
												v121 = v115
											} else {
												v121 = v120
											}
											if v121 != 0 {
												if v121 != 0 {
													v145 = v121
												} else {
													v139 = v94
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
													v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4)))
													v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 220, 4)))
													v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 224, 4)))
													v144 = F_wc_ecc_import_private_key_ex(m, v140, v141, v142, v143, v60, v139)
													mBase = m.M
													v145 = v144
												}
											} else {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 125, 1))))
												if v122 == int32(0) {
													if v121 != 0 {
														v145 = v121
													} else {
														v139 = v94
														v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
														v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4)))
														v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 220, 4)))
														v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 224, 4)))
														v144 = F_wc_ecc_import_private_key_ex(m, v140, v141, v142, v143, v60, v139)
														mBase = m.M
														v145 = v144
													}
												} else {
													v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 153, 1))))
													if v125 == int32(0) {
														v145 = int32(-140)
													} else {
														v129 = int32(-172)
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 148, 4)))
														v131 = int32(0)
														v134 = F_wc_ecc_get_oid(m, v130, v131, v66+int32(252))
														mBase = m.M
														if v134 < v131 {
															v145 = v129
														} else {
															v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 252, 4)))
															if v137 != 0 {
																v139 = v134
																v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
																v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4)))
																v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 220, 4)))
																v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 224, 4)))
																v144 = F_wc_ecc_import_private_key_ex(m, v140, v141, v142, v143, v60, v139)
																mBase = m.M
																v145 = v144
															} else {
																v145 = v129
															}
														}
													}
												}
											}
										}
										m.G0 = v66 + int32(256)
										v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 1))))
										v153 = int32(0)
										v155 = v150&int32(254) | base.B2i32(v153 <= v145)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 1))) = uint8(v155)
										if v145 < v153 {
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v168 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v26, v165, v166, int32(2))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return int32(0)
											} else {
												if v168 == int32(1) {
													v175 = v26
													m.G0 = v9 + int32(16)
													return v175
												} else {
													F_wolfSSL_EC_KEY_free(m, v26)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
														return int32(0)
													} else {
														v175 = int32(0)
														m.G0 = v9 + int32(16)
														return v175
													}
												}
											}
										} else {
											v159 = F_SetECKeyExternal(m, v26)
											mBase = m.M
											v160 = m.ExcPending
											if v160 != 0 {
												return int32(0)
											} else {
												if v159 != int32(1) {
													v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													v168 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v26, v165, v166, int32(2))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return int32(0)
													} else {
														if v168 == int32(1) {
															v175 = v26
															m.G0 = v9 + int32(16)
															return v175
														} else {
															F_wolfSSL_EC_KEY_free(m, v26)
															mBase = m.M
															v173 = m.ExcPending
															if v173 != 0 {
																return int32(0)
															} else {
																v175 = int32(0)
																m.G0 = v9 + int32(16)
																return v175
															}
														}
													}
												} else {
													v175 = v26
													m.G0 = v9 + int32(16)
													return v175
												}
											}
										}
									} else {
										if v51 != int32(-140) {
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v168 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v26, v165, v166, int32(2))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return int32(0)
											} else {
												if v168 == int32(1) {
													v175 = v26
													m.G0 = v9 + int32(16)
													return v175
												} else {
													F_wolfSSL_EC_KEY_free(m, v26)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
														return int32(0)
													} else {
														v175 = int32(0)
														m.G0 = v9 + int32(16)
														return v175
													}
												}
											}
										} else {
											v59 = v9 + int32(12)
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
											v61 = int32(0)
											v64 = m.G0
											v66 = v64 - int32(256)
											m.G0 = v66
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 15, 1))) = uint8(v61)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v61
											v87 = F_ToTraditionalInline_ex2(m, v33, v59, v34, v66+int32(8), v66+int32(4))
											mBase = m.M
											if v61 <= v87 {
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
												v91 = int32(0)
												v93 = F_wc_ecc_get_oid(m, v90, v91, v91)
												mBase = m.M
												v94 = v93
											} else {
												v94 = v61
											}
											if base.B2i32(v33 != v61)&base.B2i32(v59 != v61)&base.B2i32(v60 != v61)&base.B2i32(v34 != v61) == int32(0) {
												v145 = int32(-173)
											} else {
												v99 = v66 + int32(16)
												base.MemoryFill(m, v99, int32(0), int32(224))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 144, 4))) = int32(3)
												v105 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 68, 1))) = uint8(v105)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 52, 4))) = v66 + int32(15)
												v115 = F_GetASN_Items(m, int32(15942176), v99, int32(8), v105, v33, v59, v34)
												mBase = m.M
												v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 15, 1))))
												if v117 != v105 {
													v120 = int32(-140)
												} else {
													v120 = v115
												}
												if v115 != 0 {
													v121 = v115
												} else {
													v121 = v120
												}
												if v121 != 0 {
													if v121 != 0 {
														v145 = v121
													} else {
														v139 = v94
														v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
														v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4)))
														v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 220, 4)))
														v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 224, 4)))
														v144 = F_wc_ecc_import_private_key_ex(m, v140, v141, v142, v143, v60, v139)
														mBase = m.M
														v145 = v144
													}
												} else {
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 125, 1))))
													if v122 == int32(0) {
														if v121 != 0 {
															v145 = v121
														} else {
															v139 = v94
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
															v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4)))
															v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 220, 4)))
															v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 224, 4)))
															v144 = F_wc_ecc_import_private_key_ex(m, v140, v141, v142, v143, v60, v139)
															mBase = m.M
															v145 = v144
														}
													} else {
														v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 153, 1))))
														if v125 == int32(0) {
															v145 = int32(-140)
														} else {
															v129 = int32(-172)
															v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 148, 4)))
															v131 = int32(0)
															v134 = F_wc_ecc_get_oid(m, v130, v131, v66+int32(252))
															mBase = m.M
															if v134 < v131 {
																v145 = v129
															} else {
																v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 252, 4)))
																if v137 != 0 {
																	v139 = v134
																	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
																	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4)))
																	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 220, 4)))
																	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 224, 4)))
																	v144 = F_wc_ecc_import_private_key_ex(m, v140, v141, v142, v143, v60, v139)
																	mBase = m.M
																	v145 = v144
																} else {
																	v145 = v129
																}
															}
														}
													}
												}
											}
											m.G0 = v66 + int32(256)
											v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 1))))
											v153 = int32(0)
											v155 = v150&int32(254) | base.B2i32(v153 <= v145)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 1))) = uint8(v155)
											if v145 < v153 {
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												v168 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v26, v165, v166, int32(2))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return int32(0)
												} else {
													if v168 == int32(1) {
														v175 = v26
														m.G0 = v9 + int32(16)
														return v175
													} else {
														F_wolfSSL_EC_KEY_free(m, v26)
														mBase = m.M
														v173 = m.ExcPending
														if v173 != 0 {
															return int32(0)
														} else {
															v175 = int32(0)
															m.G0 = v9 + int32(16)
															return v175
														}
													}
												}
											} else {
												v159 = F_SetECKeyExternal(m, v26)
												mBase = m.M
												v160 = m.ExcPending
												if v160 != 0 {
													return int32(0)
												} else {
													if v159 != int32(1) {
														v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														v168 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v26, v165, v166, int32(2))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return int32(0)
														} else {
															if v168 == int32(1) {
																v175 = v26
																m.G0 = v9 + int32(16)
																return v175
															} else {
																F_wolfSSL_EC_KEY_free(m, v26)
																mBase = m.M
																v173 = m.ExcPending
																if v173 != 0 {
																	return int32(0)
																} else {
																	v175 = int32(0)
																	m.G0 = v9 + int32(16)
																	return v175
																}
															}
														}
													} else {
														v175 = v26
														m.G0 = v9 + int32(16)
														return v175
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
func F_wolfSSL_EVP_PKEY_paramgen(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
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
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v10 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L1
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v13 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	v50 = v10
	goto L7
L7:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v51 != int32(18) {
		v144 = v50
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v16 != int32(18) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v20 = F_wolfSSL_Malloc(m, int32(92))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v20 == int32(0) {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v28 = int32(0)
	base.MemoryFill(m, v20+int32(8), v28, int32(84))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(68719476736)
	v37 = F_wc_InitRng_ex(m, v20+int32(36), v28, int32(-2))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if v37 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	F_wolfSSL_Free(m, v20)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L10
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(16))), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v50 = v49
	goto L7
L17:
	;
	goto L4
L18:
	;
	if v10 != 0 {
		goto L1
	} else {
		goto L42
	}
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v55 = int32(0)
	v58 = F_wolfSSL_EC_KEY_new_ex(m, v55, int32(-2))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L10
	} else {
		goto L21
	}
L20:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 28, 4))) = v130
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 28, 4)))
	if v134 == int32(0) {
		v144 = v133
		goto L18
	} else {
		goto L41
	}
L21:
	;
	if v58 == int32(0) {
		v130 = v55
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v67 = v54 - int32(1)
	if base.Ui32(v67) <= base.Ui32(int32(26)) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v125 != int32(-1) {
		goto L37
	} else {
		goto L38
	}
L24:
	;
	goto L23
L25:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537440, 0, 4)))
	if v86 == int32(0) {
		goto L24
	} else {
		goto L30
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(-1)
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(1))%32)+int32(15930360))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v76
	v84 = v54
	goto L25
L27:
	;
	goto L28
L28:
	;
	v78 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v54
	v81 = F_NIDToEccEnum(m, v54)
	mBase = m.M
	if v81 == v78 {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v84 = v81
	goto L25
L30:
	;
	v92 = int32(44)
	v93 = int32(0)
	goto L31
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(18537400))), 0, 4)))
	if v84 == v98 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L24
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v93
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(18537440))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4))) = v103
	goto L23
L34:
	;
	goto L35
L35:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(18537448))), 0, 4)))
	if v113 != 0 {
		v92 = v92 + int32(52)
		v93 = v93 + int32(1)
		goto L31
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	v130 = v58
	goto L20
L38:
	;
	goto L39
L39:
	;
	F_wolfSSL_EC_KEY_free(m, v58)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L10
	} else {
		goto L40
	}
L40:
	;
	v130 = v55
	goto L20
L41:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 90, 1))))
	v139 = v137 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 90, 1))) = uint8(v139)
	return int32(1)
L42:
	;
	F_wolfSSL_EVP_PKEY_free(m, v144)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L10
	} else {
		goto L43
	}
L43:
	;
	goto L4
}
func F_wolfSSL_EVP_SignUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = int32(0)
		if l0 == v8 {
			v28 = v8
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
			if v15 != 0 {
				v28 = int32(8796631)
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
				v19 = v17 - int32(3)
				if base.Ui32(int32(14)) < base.Ui32(v19) {
					v28 = int32(0)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
					v28 = v26
				}
			}
		}
		v29 = F_EvpMd2MacType(m, v28)
		mBase = m.M
		switch v29 - int32(3) {
		case 0:
			v32 = F_wc_Md5Update(m, l0, l1, l2)
			mBase = m.M
			v59 = base.B2i32(v32 == int32(0))
		case 1:
			v35 = F_wc_ShaUpdate(m, l0, l1, l2)
			mBase = m.M
			v59 = base.B2i32(v35 == int32(0))
		case 2:
			v38 = F_wc_Sha256Update(m, l0, l1, l2)
			mBase = m.M
			v59 = base.B2i32(v38 == int32(0))
		case 3:
			v41 = F_wc_Sha256Update(m, l0, l1, l2)
			mBase = m.M
			v59 = base.B2i32(v41 == int32(0))
		case 4:
			v44 = F_wc_Sha512Update(m, l0, l1, l2)
			mBase = m.M
			v59 = base.B2i32(v44 == int32(0))
		case 5:
			v47 = F_wc_Sha512Update(m, l0, l1, l2)
			mBase = m.M
			v59 = base.B2i32(v47 == int32(0))
		default:
			v57 = v8
			v59 = v57
		case 13:
			v50 = F_wc_Sha512Update(m, l0, l1, l2)
			mBase = m.M
			v59 = base.B2i32(v50 == int32(0))
		case 14:
			v53 = F_wc_Sha512Update(m, l0, l1, l2)
			mBase = m.M
			v59 = base.B2i32(v53 == int32(0))
		case 15, 16, 17:
			v57 = int32(-174)
			v59 = v57
		}
		return v59
	}
}
func F_wolfSSL_EVP_X_STATE_LEN(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		if v8 == int32(14) {
			v11 = int32(264)
		} else {
			v11 = int32(0)
		}
		return v11
	}
}
func F_wolfSSL_EVP_get_digestbyname(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813905, 0, 1))))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v9 == int32(0) {
		v32 = v8
		v33 = v9
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v1030
L2:
	;
	v614 = int32(8813334)
	v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813334, 0, 1))))
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v618 == int32(0) {
		v641 = v617
		v642 = v618
		goto L168
	} else {
		goto L169
	}
L3:
	;
	if v33-v32 == int32(0) {
		v613 = int32(8813985)
		goto L2
	} else {
		goto L11
	}
L4:
	;
	goto L3
L5:
	;
	if v8 != v9 {
		v32 = v8
		v33 = v9
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v17 = l0 + int32(1)
	v18 = int32(8813906)
	goto L7
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v22 == int32(0) {
		v32 = v21
		v33 = v22
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v32 = v21
	v33 = v22
	goto L4
L9:
	;
	v25 = int32(1)
	if v21 == v22 {
		v17 = v17 + v25
		v18 = v18 + v25
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813217, 0, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v43 == int32(0) {
		v66 = v42
		v67 = v43
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v67-v66 == int32(0) {
		v613 = int32(8813334)
		goto L2
	} else {
		goto L20
	}
L13:
	;
	goto L12
L14:
	;
	if v42 != v43 {
		v66 = v42
		v67 = v43
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v51 = l0 + int32(1)
	v52 = int32(8813218)
	goto L16
L16:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v56 == int32(0) {
		v66 = v55
		v67 = v56
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v66 = v55
	v67 = v56
	goto L13
L18:
	;
	v59 = int32(1)
	if v55 == v56 {
		v51 = v51 + v59
		v52 = v52 + v59
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8818806, 0, 1))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v77 == int32(0) {
		v100 = v76
		v101 = v77
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v101-v100 == int32(0) {
		v613 = int32(8819077)
		goto L2
	} else {
		goto L29
	}
L22:
	;
	goto L21
L23:
	;
	if v76 != v77 {
		v100 = v76
		v101 = v77
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v85 = l0 + int32(1)
	v86 = int32(8818807)
	goto L25
L25:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v90 == int32(0) {
		v100 = v89
		v101 = v90
		goto L22
	} else {
		goto L27
	}
L26:
	;
	v100 = v89
	v101 = v90
	goto L22
L27:
	;
	v93 = int32(1)
	if v89 == v90 {
		v85 = v85 + v93
		v86 = v86 + v93
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8800273, 0, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v111 == int32(0) {
		v134 = v110
		v135 = v111
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v135-v134 == int32(0) {
		v613 = int32(8819077)
		goto L2
	} else {
		goto L38
	}
L31:
	;
	goto L30
L32:
	;
	if v110 != v111 {
		v134 = v110
		v135 = v111
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v119 = l0 + int32(1)
	v120 = int32(8800274)
	goto L34
L34:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v124 == int32(0) {
		v134 = v123
		v135 = v124
		goto L31
	} else {
		goto L36
	}
L35:
	;
	v134 = v123
	v135 = v124
	goto L31
L36:
	;
	v127 = int32(1)
	if v123 == v124 {
		v119 = v119 + v127
		v120 = v120 + v127
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814902, 0, 1))))
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v145 == int32(0) {
		v168 = v144
		v169 = v145
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v169-v168 == int32(0) {
		v613 = int32(8814951)
		goto L2
	} else {
		goto L47
	}
L40:
	;
	goto L39
L41:
	;
	if v144 != v145 {
		v168 = v144
		v169 = v145
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v153 = l0 + int32(1)
	v154 = int32(8814903)
	goto L43
L43:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v158 == int32(0) {
		v168 = v157
		v169 = v158
		goto L40
	} else {
		goto L45
	}
L44:
	;
	v168 = v157
	v169 = v158
	goto L40
L45:
	;
	v161 = int32(1)
	if v157 == v158 {
		v153 = v153 + v161
		v154 = v154 + v161
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8811419, 0, 1))))
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v179 == int32(0) {
		v202 = v178
		v203 = v179
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v203-v202 == int32(0) {
		v613 = int32(8812339)
		goto L2
	} else {
		goto L56
	}
L49:
	;
	goto L48
L50:
	;
	if v178 != v179 {
		v202 = v178
		v203 = v179
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v187 = l0 + int32(1)
	v188 = int32(8811420)
	goto L52
L52:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v192 == int32(0) {
		v202 = v191
		v203 = v192
		goto L49
	} else {
		goto L54
	}
L53:
	;
	v202 = v191
	v203 = v192
	goto L49
L54:
	;
	v195 = int32(1)
	if v191 == v192 {
		v187 = v187 + v195
		v188 = v188 + v195
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814123, 0, 1))))
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v213 == int32(0) {
		v236 = v212
		v237 = v213
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v237-v236 == int32(0) {
		v613 = int32(8814540)
		goto L2
	} else {
		goto L65
	}
L58:
	;
	goto L57
L59:
	;
	if v212 != v213 {
		v236 = v212
		v237 = v213
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v221 = l0 + int32(1)
	v222 = int32(8814124)
	goto L61
L61:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
	if v226 == int32(0) {
		v236 = v225
		v237 = v226
		goto L58
	} else {
		goto L63
	}
L62:
	;
	v236 = v225
	v237 = v226
	goto L58
L63:
	;
	v229 = int32(1)
	if v225 == v226 {
		v221 = v221 + v229
		v222 = v222 + v229
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817816, 0, 1))))
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v247 == int32(0) {
		v270 = v246
		v271 = v247
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v271-v270 == int32(0) {
		v613 = int32(8817854)
		goto L2
	} else {
		goto L74
	}
L67:
	;
	goto L66
L68:
	;
	if v246 != v247 {
		v270 = v246
		v271 = v247
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v255 = l0 + int32(1)
	v256 = int32(8817817)
	goto L70
L70:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	if v260 == int32(0) {
		v270 = v259
		v271 = v260
		goto L67
	} else {
		goto L72
	}
L71:
	;
	v270 = v259
	v271 = v260
	goto L67
L72:
	;
	v263 = int32(1)
	if v259 == v260 {
		v255 = v255 + v263
		v256 = v256 + v263
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814918, 0, 1))))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v281 == int32(0) {
		v304 = v280
		v305 = v281
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v305-v304 == int32(0) {
		v613 = int32(8814979)
		goto L2
	} else {
		goto L83
	}
L76:
	;
	goto L75
L77:
	;
	if v280 != v281 {
		v304 = v280
		v305 = v281
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v289 = l0 + int32(1)
	v290 = int32(8814919)
	goto L79
L79:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	if v294 == int32(0) {
		v304 = v293
		v305 = v294
		goto L76
	} else {
		goto L81
	}
L80:
	;
	v304 = v293
	v305 = v294
	goto L76
L81:
	;
	v297 = int32(1)
	if v293 == v294 {
		v289 = v289 + v297
		v290 = v290 + v297
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814909, 0, 1))))
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v315 == int32(0) {
		v338 = v314
		v339 = v315
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v339-v338 == int32(0) {
		v613 = int32(8814970)
		goto L2
	} else {
		goto L92
	}
L85:
	;
	goto L84
L86:
	;
	if v314 != v315 {
		v338 = v314
		v339 = v315
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v323 = l0 + int32(1)
	v324 = int32(8814910)
	goto L88
L88:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))))
	if v328 == int32(0) {
		v338 = v327
		v339 = v328
		goto L85
	} else {
		goto L90
	}
L89:
	;
	v338 = v327
	v339 = v328
	goto L85
L90:
	;
	v331 = int32(1)
	if v327 == v328 {
		v323 = v323 + v331
		v324 = v324 + v331
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8811426, 0, 1))))
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v349 == int32(0) {
		v372 = v348
		v373 = v349
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v373-v372 == int32(0) {
		v613 = int32(8812429)
		goto L2
	} else {
		goto L101
	}
L94:
	;
	goto L93
L95:
	;
	if v348 != v349 {
		v372 = v348
		v373 = v349
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v357 = l0 + int32(1)
	v358 = int32(8811427)
	goto L97
L97:
	;
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))))
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
	if v362 == int32(0) {
		v372 = v361
		v373 = v362
		goto L94
	} else {
		goto L99
	}
L98:
	;
	v372 = v361
	v373 = v362
	goto L94
L99:
	;
	v365 = int32(1)
	if v361 == v362 {
		v357 = v357 + v365
		v358 = v358 + v365
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814130, 0, 1))))
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v383 == int32(0) {
		v406 = v382
		v407 = v383
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if v407-v406 == int32(0) {
		v613 = int32(8814559)
		goto L2
	} else {
		goto L110
	}
L103:
	;
	goto L102
L104:
	;
	if v382 != v383 {
		v406 = v382
		v407 = v383
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v391 = l0 + int32(1)
	v392 = int32(8814131)
	goto L106
L106:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 1))))
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	if v396 == int32(0) {
		v406 = v395
		v407 = v396
		goto L103
	} else {
		goto L108
	}
L107:
	;
	v406 = v395
	v407 = v396
	goto L103
L108:
	;
	v399 = int32(1)
	if v395 == v396 {
		v391 = v391 + v399
		v392 = v392 + v399
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817823, 0, 1))))
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v417 == int32(0) {
		v440 = v416
		v441 = v417
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v441-v440 == int32(0) {
		v613 = int32(8817875)
		goto L2
	} else {
		goto L119
	}
L112:
	;
	goto L111
L113:
	;
	if v416 != v417 {
		v440 = v416
		v441 = v417
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v425 = l0 + int32(1)
	v426 = int32(8817824)
	goto L115
L115:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 1))))
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))))
	if v430 == int32(0) {
		v440 = v429
		v441 = v430
		goto L112
	} else {
		goto L117
	}
L116:
	;
	v440 = v429
	v441 = v430
	goto L112
L117:
	;
	v433 = int32(1)
	if v429 == v430 {
		v425 = v425 + v433
		v426 = v426 + v433
		goto L115
	} else {
		goto L118
	}
L118:
	;
	goto L116
L119:
	;
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8815247, 0, 1))))
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v451 == int32(0) {
		v474 = v450
		v475 = v451
		goto L121
	} else {
		goto L122
	}
L120:
	;
	if v475-v474 == int32(0) {
		v613 = int32(8815358)
		goto L2
	} else {
		goto L128
	}
L121:
	;
	goto L120
L122:
	;
	if v450 != v451 {
		v474 = v450
		v475 = v451
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v459 = l0 + int32(1)
	v460 = int32(8815248)
	goto L124
L124:
	;
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))))
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 1))))
	if v464 == int32(0) {
		v474 = v463
		v475 = v464
		goto L121
	} else {
		goto L126
	}
L125:
	;
	v474 = v463
	v475 = v464
	goto L121
L126:
	;
	v467 = int32(1)
	if v463 == v464 {
		v459 = v459 + v467
		v460 = v460 + v467
		goto L124
	} else {
		goto L127
	}
L127:
	;
	goto L125
L128:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817794, 0, 1))))
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v485 == int32(0) {
		v508 = v484
		v509 = v485
		goto L130
	} else {
		goto L131
	}
L129:
	;
	if v509-v508 == int32(0) {
		v613 = int32(8817805)
		goto L2
	} else {
		goto L137
	}
L130:
	;
	goto L129
L131:
	;
	if v484 != v485 {
		v508 = v484
		v509 = v485
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v493 = l0 + int32(1)
	v494 = int32(8817795)
	goto L133
L133:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 1))))
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
	if v498 == int32(0) {
		v508 = v497
		v509 = v498
		goto L130
	} else {
		goto L135
	}
L134:
	;
	v508 = v497
	v509 = v498
	goto L130
L135:
	;
	v501 = int32(1)
	if v497 == v498 {
		v493 = v493 + v501
		v494 = v494 + v501
		goto L133
	} else {
		goto L136
	}
L136:
	;
	goto L134
L137:
	;
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8811388, 0, 1))))
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v519 == int32(0) {
		v542 = v518
		v543 = v519
		goto L139
	} else {
		goto L140
	}
L138:
	;
	if v543-v542 == int32(0) {
		v613 = int32(8811399)
		goto L2
	} else {
		goto L146
	}
L139:
	;
	goto L138
L140:
	;
	if v518 != v519 {
		v542 = v518
		v543 = v519
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v527 = l0 + int32(1)
	v528 = int32(8811389)
	goto L142
L142:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))))
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 1))))
	if v532 == int32(0) {
		v542 = v531
		v543 = v532
		goto L139
	} else {
		goto L144
	}
L143:
	;
	v542 = v531
	v543 = v532
	goto L139
L144:
	;
	v535 = int32(1)
	if v531 == v532 {
		v527 = v527 + v535
		v528 = v528 + v535
		goto L142
	} else {
		goto L145
	}
L145:
	;
	goto L143
L146:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810249, 0, 1))))
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v553 == int32(0) {
		v576 = v552
		v577 = v553
		goto L148
	} else {
		goto L149
	}
L147:
	;
	if v577-v576 == int32(0) {
		v613 = int32(8810258)
		goto L2
	} else {
		goto L155
	}
L148:
	;
	goto L147
L149:
	;
	if v552 != v553 {
		v576 = v552
		v577 = v553
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v561 = l0 + int32(1)
	v562 = int32(8810250)
	goto L151
L151:
	;
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 1))))
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))))
	if v566 == int32(0) {
		v576 = v565
		v577 = v566
		goto L148
	} else {
		goto L153
	}
L152:
	;
	v576 = v565
	v577 = v566
	goto L148
L153:
	;
	v569 = int32(1)
	if v565 == v566 {
		v561 = v561 + v569
		v562 = v562 + v569
		goto L151
	} else {
		goto L154
	}
L154:
	;
	goto L152
L155:
	;
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8811410, 0, 1))))
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v586 == int32(0) {
		v609 = v585
		v610 = v586
		goto L157
	} else {
		goto L158
	}
L156:
	;
	if v610-v609 != 0 {
		goto L164
	} else {
		goto L165
	}
L157:
	;
	goto L156
L158:
	;
	if v585 != v586 {
		v609 = v585
		v610 = v586
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v594 = l0 + int32(1)
	v595 = int32(8811411)
	goto L160
L160:
	;
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))))
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 1))))
	if v599 == int32(0) {
		v609 = v598
		v610 = v599
		goto L157
	} else {
		goto L162
	}
L161:
	;
	v609 = v598
	v610 = v599
	goto L157
L162:
	;
	v602 = int32(1)
	if v598 == v599 {
		v594 = v594 + v602
		v595 = v595 + v602
		goto L160
	} else {
		goto L163
	}
L163:
	;
	goto L161
L164:
	;
	v612 = l0
	goto L166
L165:
	;
	v612 = int32(8811435)
	goto L166
L166:
	;
	v613 = v612
	goto L2
L167:
	;
	if v642-v641 == int32(0) {
		v1030 = v614
		goto L1
	} else {
		goto L175
	}
L168:
	;
	goto L167
L169:
	;
	if v617 != v618 {
		v641 = v617
		v642 = v618
		goto L168
	} else {
		goto L170
	}
L170:
	;
	v626 = v613 + int32(1)
	v627 = int32(8813335)
	goto L171
L171:
	;
	v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 1))))
	v631 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 1))))
	if v631 == int32(0) {
		v641 = v630
		v642 = v631
		goto L168
	} else {
		goto L173
	}
L172:
	;
	v641 = v630
	v642 = v631
	goto L168
L173:
	;
	v634 = int32(1)
	if v630 == v631 {
		v626 = v626 + v634
		v627 = v627 + v634
		goto L171
	} else {
		goto L174
	}
L174:
	;
	goto L172
L175:
	;
	v646 = int32(8819077)
	v649 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819077, 0, 1))))
	v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v650 == int32(0) {
		v673 = v649
		v674 = v650
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v674-v673 == int32(0) {
		v1030 = v646
		goto L1
	} else {
		goto L184
	}
L177:
	;
	goto L176
L178:
	;
	if v649 != v650 {
		v673 = v649
		v674 = v650
		goto L177
	} else {
		goto L179
	}
L179:
	;
	v658 = v613 + int32(1)
	v659 = int32(8819078)
	goto L180
L180:
	;
	v662 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))))
	v663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 1))))
	if v663 == int32(0) {
		v673 = v662
		v674 = v663
		goto L177
	} else {
		goto L182
	}
L181:
	;
	v673 = v662
	v674 = v663
	goto L177
L182:
	;
	v666 = int32(1)
	if v662 == v663 {
		v658 = v658 + v666
		v659 = v659 + v666
		goto L180
	} else {
		goto L183
	}
L183:
	;
	goto L181
L184:
	;
	v678 = int32(8800273)
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8800273, 0, 1))))
	v682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v682 == int32(0) {
		v705 = v681
		v706 = v682
		goto L186
	} else {
		goto L187
	}
L185:
	;
	if v706-v705 == int32(0) {
		v1030 = v678
		goto L1
	} else {
		goto L193
	}
L186:
	;
	goto L185
L187:
	;
	if v681 != v682 {
		v705 = v681
		v706 = v682
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v690 = v613 + int32(1)
	v691 = int32(8800274)
	goto L189
L189:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 1))))
	v695 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 1))))
	if v695 == int32(0) {
		v705 = v694
		v706 = v695
		goto L186
	} else {
		goto L191
	}
L190:
	;
	v705 = v694
	v706 = v695
	goto L186
L191:
	;
	v698 = int32(1)
	if v694 == v695 {
		v690 = v690 + v698
		v691 = v691 + v698
		goto L189
	} else {
		goto L192
	}
L192:
	;
	goto L190
L193:
	;
	v710 = int32(8814951)
	v713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814951, 0, 1))))
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v714 == int32(0) {
		v737 = v713
		v738 = v714
		goto L195
	} else {
		goto L196
	}
L194:
	;
	if v738-v737 == int32(0) {
		v1030 = v710
		goto L1
	} else {
		goto L202
	}
L195:
	;
	goto L194
L196:
	;
	if v713 != v714 {
		v737 = v713
		v738 = v714
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v722 = v613 + int32(1)
	v723 = int32(8814952)
	goto L198
L198:
	;
	v726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 1))))
	v727 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 1))))
	if v727 == int32(0) {
		v737 = v726
		v738 = v727
		goto L195
	} else {
		goto L200
	}
L199:
	;
	v737 = v726
	v738 = v727
	goto L195
L200:
	;
	v730 = int32(1)
	if v726 == v727 {
		v722 = v722 + v730
		v723 = v723 + v730
		goto L198
	} else {
		goto L201
	}
L201:
	;
	goto L199
L202:
	;
	v742 = int32(8812339)
	v745 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812339, 0, 1))))
	v746 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v746 == int32(0) {
		v769 = v745
		v770 = v746
		goto L204
	} else {
		goto L205
	}
L203:
	;
	if v770-v769 == int32(0) {
		v1030 = v742
		goto L1
	} else {
		goto L211
	}
L204:
	;
	goto L203
L205:
	;
	if v745 != v746 {
		v769 = v745
		v770 = v746
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v754 = v613 + int32(1)
	v755 = int32(8812340)
	goto L207
L207:
	;
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 1))))
	v759 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))))
	if v759 == int32(0) {
		v769 = v758
		v770 = v759
		goto L204
	} else {
		goto L209
	}
L208:
	;
	v769 = v758
	v770 = v759
	goto L204
L209:
	;
	v762 = int32(1)
	if v758 == v759 {
		v754 = v754 + v762
		v755 = v755 + v762
		goto L207
	} else {
		goto L210
	}
L210:
	;
	goto L208
L211:
	;
	v774 = int32(8814540)
	v777 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814540, 0, 1))))
	v778 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v778 == int32(0) {
		v801 = v777
		v802 = v778
		goto L213
	} else {
		goto L214
	}
L212:
	;
	if v802-v801 == int32(0) {
		v1030 = v774
		goto L1
	} else {
		goto L220
	}
L213:
	;
	goto L212
L214:
	;
	if v777 != v778 {
		v801 = v777
		v802 = v778
		goto L213
	} else {
		goto L215
	}
L215:
	;
	v786 = v613 + int32(1)
	v787 = int32(8814541)
	goto L216
L216:
	;
	v790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 0, 1))))
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 0, 1))))
	if v791 == int32(0) {
		v801 = v790
		v802 = v791
		goto L213
	} else {
		goto L218
	}
L217:
	;
	v801 = v790
	v802 = v791
	goto L213
L218:
	;
	v794 = int32(1)
	if v790 == v791 {
		v786 = v786 + v794
		v787 = v787 + v794
		goto L216
	} else {
		goto L219
	}
L219:
	;
	goto L217
L220:
	;
	v806 = int32(8817854)
	v809 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817854, 0, 1))))
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v810 == int32(0) {
		v833 = v809
		v834 = v810
		goto L222
	} else {
		goto L223
	}
L221:
	;
	if v834-v833 == int32(0) {
		v1030 = v806
		goto L1
	} else {
		goto L229
	}
L222:
	;
	goto L221
L223:
	;
	if v809 != v810 {
		v833 = v809
		v834 = v810
		goto L222
	} else {
		goto L224
	}
L224:
	;
	v818 = v613 + int32(1)
	v819 = int32(8817855)
	goto L225
L225:
	;
	v822 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 1))))
	v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 1))))
	if v823 == int32(0) {
		v833 = v822
		v834 = v823
		goto L222
	} else {
		goto L227
	}
L226:
	;
	v833 = v822
	v834 = v823
	goto L222
L227:
	;
	v826 = int32(1)
	if v822 == v823 {
		v818 = v818 + v826
		v819 = v819 + v826
		goto L225
	} else {
		goto L228
	}
L228:
	;
	goto L226
L229:
	;
	v838 = int32(8814979)
	v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814979, 0, 1))))
	v842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v842 == int32(0) {
		v865 = v841
		v866 = v842
		goto L231
	} else {
		goto L232
	}
L230:
	;
	if v866-v865 == int32(0) {
		v1030 = v838
		goto L1
	} else {
		goto L238
	}
L231:
	;
	goto L230
L232:
	;
	if v841 != v842 {
		v865 = v841
		v866 = v842
		goto L231
	} else {
		goto L233
	}
L233:
	;
	v850 = v613 + int32(1)
	v851 = int32(8814980)
	goto L234
L234:
	;
	v854 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 1))))
	v855 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 0, 1))))
	if v855 == int32(0) {
		v865 = v854
		v866 = v855
		goto L231
	} else {
		goto L236
	}
L235:
	;
	v865 = v854
	v866 = v855
	goto L231
L236:
	;
	v858 = int32(1)
	if v854 == v855 {
		v850 = v850 + v858
		v851 = v851 + v858
		goto L234
	} else {
		goto L237
	}
L237:
	;
	goto L235
L238:
	;
	v870 = int32(8812438)
	v873 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812438, 0, 1))))
	v874 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v874 == int32(0) {
		v897 = v873
		v898 = v874
		goto L240
	} else {
		goto L241
	}
L239:
	;
	if v898-v897 == int32(0) {
		v1030 = v870
		goto L1
	} else {
		goto L247
	}
L240:
	;
	goto L239
L241:
	;
	if v873 != v874 {
		v897 = v873
		v898 = v874
		goto L240
	} else {
		goto L242
	}
L242:
	;
	v882 = v613 + int32(1)
	v883 = int32(8812439)
	goto L243
L243:
	;
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 0, 1))))
	v887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 0, 1))))
	if v887 == int32(0) {
		v897 = v886
		v898 = v887
		goto L240
	} else {
		goto L245
	}
L244:
	;
	v897 = v886
	v898 = v887
	goto L240
L245:
	;
	v890 = int32(1)
	if v886 == v887 {
		v882 = v882 + v890
		v883 = v883 + v890
		goto L243
	} else {
		goto L246
	}
L246:
	;
	goto L244
L247:
	;
	v902 = int32(8814970)
	v905 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814970, 0, 1))))
	v906 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v906 == int32(0) {
		v929 = v905
		v930 = v906
		goto L249
	} else {
		goto L250
	}
L248:
	;
	if v930-v929 == int32(0) {
		v1030 = v902
		goto L1
	} else {
		goto L256
	}
L249:
	;
	goto L248
L250:
	;
	if v905 != v906 {
		v929 = v905
		v930 = v906
		goto L249
	} else {
		goto L251
	}
L251:
	;
	v914 = v613 + int32(1)
	v915 = int32(8814971)
	goto L252
L252:
	;
	v918 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 1))))
	v919 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 0, 1))))
	if v919 == int32(0) {
		v929 = v918
		v930 = v919
		goto L249
	} else {
		goto L254
	}
L253:
	;
	v929 = v918
	v930 = v919
	goto L249
L254:
	;
	v922 = int32(1)
	if v918 == v919 {
		v914 = v914 + v922
		v915 = v915 + v922
		goto L252
	} else {
		goto L255
	}
L255:
	;
	goto L253
L256:
	;
	v934 = int32(8812429)
	v937 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812429, 0, 1))))
	v938 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v938 == int32(0) {
		v961 = v937
		v962 = v938
		goto L258
	} else {
		goto L259
	}
L257:
	;
	if v962-v961 == int32(0) {
		v1030 = v934
		goto L1
	} else {
		goto L265
	}
L258:
	;
	goto L257
L259:
	;
	if v937 != v938 {
		v961 = v937
		v962 = v938
		goto L258
	} else {
		goto L260
	}
L260:
	;
	v946 = v613 + int32(1)
	v947 = int32(8812430)
	goto L261
L261:
	;
	v950 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 0, 1))))
	v951 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 0, 1))))
	if v951 == int32(0) {
		v961 = v950
		v962 = v951
		goto L258
	} else {
		goto L263
	}
L262:
	;
	v961 = v950
	v962 = v951
	goto L258
L263:
	;
	v954 = int32(1)
	if v950 == v951 {
		v946 = v946 + v954
		v947 = v947 + v954
		goto L261
	} else {
		goto L264
	}
L264:
	;
	goto L262
L265:
	;
	v966 = int32(8814559)
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814559, 0, 1))))
	v970 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v970 == int32(0) {
		v993 = v969
		v994 = v970
		goto L267
	} else {
		goto L268
	}
L266:
	;
	if v994-v993 == int32(0) {
		v1030 = v966
		goto L1
	} else {
		goto L274
	}
L267:
	;
	goto L266
L268:
	;
	if v969 != v970 {
		v993 = v969
		v994 = v970
		goto L267
	} else {
		goto L269
	}
L269:
	;
	v978 = v613 + int32(1)
	v979 = int32(8814560)
	goto L270
L270:
	;
	v982 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 0, 1))))
	v983 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 1))))
	if v983 == int32(0) {
		v993 = v982
		v994 = v983
		goto L267
	} else {
		goto L272
	}
L271:
	;
	v993 = v982
	v994 = v983
	goto L267
L272:
	;
	v986 = int32(1)
	if v982 == v983 {
		v978 = v978 + v986
		v979 = v979 + v986
		goto L270
	} else {
		goto L273
	}
L273:
	;
	goto L271
L274:
	;
	v998 = int32(0)
	v999 = int32(8817875)
	v1002 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817875, 0, 1))))
	v1003 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v1003 == v998 {
		v1026 = v1002
		v1027 = v1003
		goto L276
	} else {
		goto L277
	}
L275:
	;
	if v1027-v1026 != 0 {
		goto L283
	} else {
		goto L284
	}
L276:
	;
	goto L275
L277:
	;
	if v1002 != v1003 {
		v1026 = v1002
		v1027 = v1003
		goto L276
	} else {
		goto L278
	}
L278:
	;
	v1011 = v613 + int32(1)
	v1012 = int32(8817876)
	goto L279
L279:
	;
	v1015 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 0, 1))))
	v1016 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 1))))
	if v1016 == int32(0) {
		v1026 = v1015
		v1027 = v1016
		goto L276
	} else {
		goto L281
	}
L280:
	;
	v1026 = v1015
	v1027 = v1016
	goto L276
L281:
	;
	v1019 = int32(1)
	if v1015 == v1016 {
		v1011 = v1011 + v1019
		v1012 = v1012 + v1019
		goto L279
	} else {
		goto L282
	}
L282:
	;
	goto L280
L283:
	;
	v1029 = v998
	goto L285
L284:
	;
	v1029 = v999
	goto L285
L285:
	;
	v1030 = v1029
	goto L1
}

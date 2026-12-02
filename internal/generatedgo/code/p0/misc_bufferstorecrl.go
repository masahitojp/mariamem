package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_BufferStoreCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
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
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v641 int32
	_ = v641
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v729 int32
	_ = v729
	var v741 int32
	_ = v741
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v892 int32
	_ = v892
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v958 int32
	_ = v958
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1023 int32
	_ = v1023
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1095 int32
	_ = v1095
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1112 int32
	_ = v1112
	var v1124 int32
	_ = v1124
	var v1132 int32
	_ = v1132
	var v1136 int32
	_ = v1136
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1162 int32
	_ = v1162
	var v1167 int32
	_ = v1167
	var v1171 int32
	_ = v1171
	v5 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = int32(-173)
	if l0 == v5 {
		v1171 = v21
		m.G0 = v19 + int32(16)
		return v1171
	} else {
		if l2 == int32(0) {
			v1171 = v21
			m.G0 = v19 + int32(16)
			return v1171
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v29 = l0 + int32(12)
			v32 = F___pthread_mutex_lock(m, v29)
			mBase = m.M
			if v32 != 0 {
				v1171 = int32(-106)
				m.G0 = v19 + int32(16)
				return v1171
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v34 == int32(0) {
					v45 = v5
					v46 = v5
					v47 = v5
					v48 = v5
					v49 = v5
					v50 = v5
					v51 = int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 280, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 272, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 268, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 264, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 276, 4)))
					v45 = v42
					v46 = v40
					v47 = v39
					v48 = v38
					v49 = v41
					v50 = v43
					v51 = v44
				}
				v52 = int32(-173)
				if v34 == int32(0) {
					v1162 = v52
					v1167 = F___pthread_mutex_unlock(m, v29)
					mBase = m.M
					v1171 = v1162
					m.G0 = v19 + int32(16)
					return v1171
				} else {
					if v50 == int32(0) {
						v1162 = v52
						v1167 = F___pthread_mutex_unlock(m, v29)
						mBase = m.M
						v1171 = v1162
						m.G0 = v19 + int32(16)
						return v1171
					} else {
						if v45 == int32(0) {
							v1162 = v52
							v1167 = F___pthread_mutex_unlock(m, v29)
							mBase = m.M
							v1171 = v1162
							m.G0 = v19 + int32(16)
							return v1171
						} else {
							if v49 == int32(0) {
								v1162 = v52
								v1167 = F___pthread_mutex_unlock(m, v29)
								mBase = m.M
								v1171 = v1162
								m.G0 = v19 + int32(16)
								return v1171
							} else {
								if v46 == int32(0) {
									v1162 = v52
									v1167 = F___pthread_mutex_unlock(m, v29)
									mBase = m.M
									v1171 = v1162
									m.G0 = v19 + int32(16)
									return v1171
								} else {
									if v48 == int32(0) {
										v208 = int32(0)
										v212 = F_SetAlgoIDImpl(m, v47, v208, int32(1), v208, v208)
										mBase = m.M
										if v212 != 0 {
											v215 = v212
											v223 = int32(1)
											v225 = v46 + v223
											if base.Ui32(v225) < base.Ui32(int32(128)) {
												v294 = v223
											} else {
												if base.Ui32(int32(16777215)) < base.Ui32(v225) {
													v252 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v225) {
														v252 = int32(3)
													} else {
														if base.Ui32(v225) < base.Ui32(int32(256)) {
															v251 = int32(1)
														} else {
															v251 = int32(2)
														}
														v252 = v251
													}
												}
												v294 = v252 + int32(1)
											}
											v301 = v294 + int32(2) + (v45 + v46 + v215)
											if base.Ui32(v301) < base.Ui32(int32(128)) {
												v360 = int32(1)
											} else {
												if base.Ui32(int32(16777215)) < base.Ui32(v301) {
													v332 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v301) {
														v332 = int32(3)
													} else {
														if base.Ui32(v301) < base.Ui32(int32(256)) {
															v331 = int32(1)
														} else {
															v331 = int32(2)
														}
														v332 = v331
													}
												}
												v360 = v332 + int32(1)
											}
											v365 = v360 + int32(1) + v301
											switch l3 - int32(1) {
											case 0:
												v750 = F_wolfSSL_Malloc(m, v365)
												mBase = m.M
												v753 = m.ExcPending
												if v753 != 0 {
													return int32(0)
												} else {
													if v750 == int32(0) {
														v1162 = int32(-125)
														v1167 = F___pthread_mutex_unlock(m, v29)
														mBase = m.M
														v1171 = v1162
														m.G0 = v19 + int32(16)
														return v1171
													} else {
														v757 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v757
														if v750 == v757 {
															v764 = int32(1)
															if base.Ui32(v301) < base.Ui32(int32(128)) {
																v816 = v764
															} else {
																v775 = v764
																v776 = v757
																if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																	v788 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v301) {
																		v788 = int32(3)
																	} else {
																		if base.Ui32(v301) < base.Ui32(int32(256)) {
																			v787 = int32(1)
																		} else {
																			v787 = int32(2)
																		}
																		v788 = v787
																	}
																}
																if v750 != 0 {
																	v790 = v788 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))) = uint8(v790)
																	v794 = v775
																	v795 = v788
																	for {
																		v798 = int32(255)
																		v804 = int32(base.Ui32(v301) >> (uint(v795&v798<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v776)), 0, 1))) = uint8(v804)
																		v806 = int32(1)
																		v807 = v794 + v806
																		v809 = v795 - v806
																		if v809&v798 != 0 {
																			v794 = v807
																			v795 = v809
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v816 = v807
																} else {
																	v816 = v788 + int32(1)
																}
															}
														} else {
															v767 = int32(48)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 1))) = uint8(v767)
															v769 = int32(1)
															v771 = v750 + v769
															if base.Ui32(int32(127)) < base.Ui32(v301) {
																v775 = v769
																v776 = v771
																if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																	v788 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v301) {
																		v788 = int32(3)
																	} else {
																		if base.Ui32(v301) < base.Ui32(int32(256)) {
																			v787 = int32(1)
																		} else {
																			v787 = int32(2)
																		}
																		v788 = v787
																	}
																}
																if v750 != 0 {
																	v790 = v788 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))) = uint8(v790)
																	v794 = v775
																	v795 = v788
																	for {
																		v798 = int32(255)
																		v804 = int32(base.Ui32(v301) >> (uint(v795&v798<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v776)), 0, 1))) = uint8(v804)
																		v806 = int32(1)
																		v807 = v794 + v806
																		v809 = v795 - v806
																		if v809&v798 != 0 {
																			v794 = v807
																			v795 = v809
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v816 = v807
																} else {
																	v816 = v788 + int32(1)
																}
															} else {
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v301)
																v816 = v769
															}
														}
														v820 = v816 + int32(1)
														if v45 != 0 {
															base.MemoryCopy(m, v750+v820, v50, v45)
														} else {
														}
														v823 = v820 + v45
														v824 = int32(0)
														if v48 == v824 {
															v1039 = int32(0)
															v1041 = F_SetAlgoIDImpl(m, v47, v750+v823, int32(1), v1039, v1039)
															mBase = m.M
															v1046 = v1041 + v823
															v1047 = v1046 + v750
															v1048 = int32(0)
															if v1047 == v1048 {
																v1053 = int32(1)
																v1055 = v46 + v1053
																if base.Ui32(v1055) < base.Ui32(int32(128)) {
																	v1124 = v1053
																} else {
																	v1068 = v1053
																	v1069 = v1055
																	v1070 = v1048
																	if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																		v1082 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																			v1082 = int32(3)
																		} else {
																			if base.Ui32(v1069) < base.Ui32(int32(256)) {
																				v1081 = int32(1)
																			} else {
																				v1081 = int32(2)
																			}
																			v1082 = v1081
																		}
																	}
																	if v1047 == int32(0) {
																		v1124 = v1082 + int32(1)
																	} else {
																		v1086 = v1082 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																		v1088 = v1082
																		v1091 = v1068
																		for {
																			v1095 = int32(255)
																			v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																			v1103 = int32(1)
																			v1104 = v1091 + v1103
																			v1106 = v1088 - v1103
																			if v1106&v1095 != 0 {
																				v1088 = v1106
																				v1091 = v1104
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v1112 = v1104
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																		v1124 = v1112
																	}
																}
															} else {
																v1058 = int32(3)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																v1060 = int32(1)
																v1062 = v1047 + v1060
																v1064 = v46 + v1060
																if base.Ui32(int32(127)) < base.Ui32(v1064) {
																	v1068 = v1060
																	v1069 = v1064
																	v1070 = v1062
																	if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																		v1082 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																			v1082 = int32(3)
																		} else {
																			if base.Ui32(v1069) < base.Ui32(int32(256)) {
																				v1081 = int32(1)
																			} else {
																				v1081 = int32(2)
																			}
																			v1082 = v1081
																		}
																	}
																	if v1047 == int32(0) {
																		v1124 = v1082 + int32(1)
																	} else {
																		v1086 = v1082 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																		v1088 = v1082
																		v1091 = v1068
																		for {
																			v1095 = int32(255)
																			v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																			v1103 = int32(1)
																			v1104 = v1091 + v1103
																			v1106 = v1088 - v1103
																			if v1106&v1095 != 0 {
																				v1088 = v1106
																				v1091 = v1104
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v1112 = v1104
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																		v1124 = v1112
																	}
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																	v1112 = v1060
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																	v1124 = v1112
																}
															}
															if v46 != 0 {
																base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
															} else {
															}
															v1132 = int32(0)
															v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
															mBase = m.M
															if v1136 < v1132 {
																v1151 = int32(-1)
															} else {
																if l1 != 0 {
																	if v26 < v1136 {
																		v1151 = int32(-132)
																	} else {
																		v1142 = int32(0)
																		v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																		mBase = m.M
																		if v1144 < v1142 {
																			v1151 = int32(-1)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																			v1151 = int32(1)
																		}
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																	v1151 = int32(1)
																}
															}
														} else {
															if v51 == int32(0) {
																v1039 = int32(0)
																v1041 = F_SetAlgoIDImpl(m, v47, v750+v823, int32(1), v1039, v1039)
																mBase = m.M
																v1046 = v1041 + v823
																v1047 = v1046 + v750
																v1048 = int32(0)
																if v1047 == v1048 {
																	v1053 = int32(1)
																	v1055 = v46 + v1053
																	if base.Ui32(v1055) < base.Ui32(int32(128)) {
																		v1124 = v1053
																	} else {
																		v1068 = v1053
																		v1069 = v1055
																		v1070 = v1048
																		if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																			v1082 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																				v1082 = int32(3)
																			} else {
																				if base.Ui32(v1069) < base.Ui32(int32(256)) {
																					v1081 = int32(1)
																				} else {
																					v1081 = int32(2)
																				}
																				v1082 = v1081
																			}
																		}
																		if v1047 == int32(0) {
																			v1124 = v1082 + int32(1)
																		} else {
																			v1086 = v1082 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																			v1088 = v1082
																			v1091 = v1068
																			for {
																				v1095 = int32(255)
																				v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																				v1103 = int32(1)
																				v1104 = v1091 + v1103
																				v1106 = v1088 - v1103
																				if v1106&v1095 != 0 {
																					v1088 = v1106
																					v1091 = v1104
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v1112 = v1104
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	}
																} else {
																	v1058 = int32(3)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																	v1060 = int32(1)
																	v1062 = v1047 + v1060
																	v1064 = v46 + v1060
																	if base.Ui32(int32(127)) < base.Ui32(v1064) {
																		v1068 = v1060
																		v1069 = v1064
																		v1070 = v1062
																		if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																			v1082 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																				v1082 = int32(3)
																			} else {
																				if base.Ui32(v1069) < base.Ui32(int32(256)) {
																					v1081 = int32(1)
																				} else {
																					v1081 = int32(2)
																				}
																				v1082 = v1081
																			}
																		}
																		if v1047 == int32(0) {
																			v1124 = v1082 + int32(1)
																		} else {
																			v1086 = v1082 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																			v1088 = v1082
																			v1091 = v1068
																			for {
																				v1095 = int32(255)
																				v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																				v1103 = int32(1)
																				v1104 = v1091 + v1103
																				v1106 = v1088 - v1103
																				if v1106&v1095 != 0 {
																					v1088 = v1106
																					v1091 = v1104
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v1112 = v1104
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	} else {
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																		v1112 = v1060
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																		v1124 = v1112
																	}
																}
																if v46 != 0 {
																	base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
																} else {
																}
																v1132 = int32(0)
																v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
																mBase = m.M
																if v1136 < v1132 {
																	v1151 = int32(-1)
																} else {
																	if l1 != 0 {
																		if v26 < v1136 {
																			v1151 = int32(-132)
																		} else {
																			v1142 = int32(0)
																			v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																			mBase = m.M
																			if v1144 < v1142 {
																				v1151 = int32(-1)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																				v1151 = int32(1)
																			}
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																		v1151 = int32(1)
																	}
																}
															} else {
																v832 = F_OidFromId(m, v47, int32(1), v19+int32(4))
																mBase = m.M
																if v832 != 0 {
																	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																	if base.Ui32(v833) < base.Ui32(int32(128)) {
																		v892 = int32(1)
																	} else {
																		if base.Ui32(int32(16777215)) < base.Ui32(v833) {
																			v864 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v833) {
																				v864 = int32(3)
																			} else {
																				if base.Ui32(v833) < base.Ui32(int32(256)) {
																					v863 = int32(1)
																				} else {
																					v863 = int32(2)
																				}
																				v864 = v863
																			}
																		}
																		v892 = v864 + int32(1)
																	}
																	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																	v899 = v892 + int32(1) + v51 + v898
																	v900 = v750 + v823
																	v901 = int32(0)
																	if v900 == v901 {
																		v906 = int32(1)
																		if base.Ui32(v899) < base.Ui32(int32(128)) {
																			v958 = v906
																		} else {
																			v917 = v906
																			v918 = v901
																			if base.Ui32(int32(16777215)) < base.Ui32(v899) {
																				v930 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v899) {
																					v930 = int32(3)
																				} else {
																					if base.Ui32(v899) < base.Ui32(int32(256)) {
																						v929 = int32(1)
																					} else {
																						v929 = int32(2)
																					}
																					v930 = v929
																				}
																			}
																			if v900 != 0 {
																				v932 = v930 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 1))) = uint8(v932)
																				v936 = v917
																				v937 = v930
																				for {
																					v940 = int32(255)
																					v946 = int32(base.Ui32(v899) >> (uint(v937&v940<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+v918)), 0, 1))) = uint8(v946)
																					v948 = int32(1)
																					v949 = v936 + v948
																					v951 = v937 - v948
																					if v951&v940 != 0 {
																						v936 = v949
																						v937 = v951
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v958 = v949
																			} else {
																				v958 = v930 + int32(1)
																			}
																		}
																	} else {
																		v909 = int32(48)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 1))) = uint8(v909)
																		v911 = int32(1)
																		v913 = v900 + v911
																		if base.Ui32(int32(127)) < base.Ui32(v899) {
																			v917 = v911
																			v918 = v913
																			if base.Ui32(int32(16777215)) < base.Ui32(v899) {
																				v930 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v899) {
																					v930 = int32(3)
																				} else {
																					if base.Ui32(v899) < base.Ui32(int32(256)) {
																						v929 = int32(1)
																					} else {
																						v929 = int32(2)
																					}
																					v930 = v929
																				}
																			}
																			if v900 != 0 {
																				v932 = v930 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 1))) = uint8(v932)
																				v936 = v917
																				v937 = v930
																				for {
																					v940 = int32(255)
																					v946 = int32(base.Ui32(v899) >> (uint(v937&v940<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+v918)), 0, 1))) = uint8(v946)
																					v948 = int32(1)
																					v949 = v936 + v948
																					v951 = v937 - v948
																					if v951&v940 != 0 {
																						v936 = v949
																						v937 = v951
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v958 = v949
																			} else {
																				v958 = v930 + int32(1)
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 0, 1))) = uint8(v899)
																			v958 = v911
																		}
																	}
																	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																	v964 = v958 + int32(1) + v823
																	v965 = v750 + v964
																	v966 = int32(0)
																	if v965 == v966 {
																		v971 = int32(1)
																		if base.Ui32(v963) < base.Ui32(int32(128)) {
																			v1023 = v971
																		} else {
																			v982 = v971
																			v983 = v966
																			if base.Ui32(int32(16777215)) < base.Ui32(v963) {
																				v995 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v963) {
																					v995 = int32(3)
																				} else {
																					if base.Ui32(v963) < base.Ui32(int32(256)) {
																						v994 = int32(1)
																					} else {
																						v994 = int32(2)
																					}
																					v995 = v994
																				}
																			}
																			if v965 != 0 {
																				v997 = v995 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 1))) = uint8(v997)
																				v1001 = v982
																				v1002 = v995
																				for {
																					v1005 = int32(255)
																					v1011 = int32(base.Ui32(v963) >> (uint(v1002&v1005<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001+v983)), 0, 1))) = uint8(v1011)
																					v1013 = int32(1)
																					v1014 = v1001 + v1013
																					v1016 = v1002 - v1013
																					if v1016&v1005 != 0 {
																						v1001 = v1014
																						v1002 = v1016
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v1023 = v1014
																			} else {
																				v1023 = v995 + int32(1)
																			}
																		}
																	} else {
																		v974 = int32(6)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 1))) = uint8(v974)
																		v976 = int32(1)
																		v978 = v965 + v976
																		if base.Ui32(int32(127)) < base.Ui32(v963) {
																			v982 = v976
																			v983 = v978
																			if base.Ui32(int32(16777215)) < base.Ui32(v963) {
																				v995 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v963) {
																					v995 = int32(3)
																				} else {
																					if base.Ui32(v963) < base.Ui32(int32(256)) {
																						v994 = int32(1)
																					} else {
																						v994 = int32(2)
																					}
																					v995 = v994
																				}
																			}
																			if v965 != 0 {
																				v997 = v995 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 1))) = uint8(v997)
																				v1001 = v982
																				v1002 = v995
																				for {
																					v1005 = int32(255)
																					v1011 = int32(base.Ui32(v963) >> (uint(v1002&v1005<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001+v983)), 0, 1))) = uint8(v1011)
																					v1013 = int32(1)
																					v1014 = v1001 + v1013
																					v1016 = v1002 - v1013
																					if v1016&v1005 != 0 {
																						v1001 = v1014
																						v1002 = v1016
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v1023 = v1014
																			} else {
																				v1023 = v995 + int32(1)
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 1))) = uint8(v963)
																			v1023 = v976
																		}
																	}
																	v1028 = v1023 + int32(1) + v964
																	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																	if v1029 != 0 {
																		base.MemoryCopy(m, v750+v1028, v832, v1029)
																	} else {
																	}
																	v1032 = v1029 + v1028
																	if v51 != 0 {
																		base.MemoryCopy(m, v750+v1032, v48, v51)
																	} else {
																	}
																	v1046 = v1032 + v51
																	v1047 = v1046 + v750
																	v1048 = int32(0)
																	if v1047 == v1048 {
																		v1053 = int32(1)
																		v1055 = v46 + v1053
																		if base.Ui32(v1055) < base.Ui32(int32(128)) {
																			v1124 = v1053
																		} else {
																			v1068 = v1053
																			v1069 = v1055
																			v1070 = v1048
																			if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																				v1082 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																					v1082 = int32(3)
																				} else {
																					if base.Ui32(v1069) < base.Ui32(int32(256)) {
																						v1081 = int32(1)
																					} else {
																						v1081 = int32(2)
																					}
																					v1082 = v1081
																				}
																			}
																			if v1047 == int32(0) {
																				v1124 = v1082 + int32(1)
																			} else {
																				v1086 = v1082 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																				v1088 = v1082
																				v1091 = v1068
																				for {
																					v1095 = int32(255)
																					v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																					v1103 = int32(1)
																					v1104 = v1091 + v1103
																					v1106 = v1088 - v1103
																					if v1106&v1095 != 0 {
																						v1088 = v1106
																						v1091 = v1104
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v1112 = v1104
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																				v1124 = v1112
																			}
																		}
																	} else {
																		v1058 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																		v1060 = int32(1)
																		v1062 = v1047 + v1060
																		v1064 = v46 + v1060
																		if base.Ui32(int32(127)) < base.Ui32(v1064) {
																			v1068 = v1060
																			v1069 = v1064
																			v1070 = v1062
																			if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																				v1082 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																					v1082 = int32(3)
																				} else {
																					if base.Ui32(v1069) < base.Ui32(int32(256)) {
																						v1081 = int32(1)
																					} else {
																						v1081 = int32(2)
																					}
																					v1082 = v1081
																				}
																			}
																			if v1047 == int32(0) {
																				v1124 = v1082 + int32(1)
																			} else {
																				v1086 = v1082 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																				v1088 = v1082
																				v1091 = v1068
																				for {
																					v1095 = int32(255)
																					v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																					v1103 = int32(1)
																					v1104 = v1091 + v1103
																					v1106 = v1088 - v1103
																					if v1106&v1095 != 0 {
																						v1088 = v1106
																						v1091 = v1104
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v1112 = v1104
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																				v1124 = v1112
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																			v1112 = v1060
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	}
																	if v46 != 0 {
																		base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
																	} else {
																	}
																	v1132 = int32(0)
																	v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
																	mBase = m.M
																	if v1136 < v1132 {
																		v1151 = int32(-1)
																	} else {
																		if l1 != 0 {
																			if v26 < v1136 {
																				v1151 = int32(-132)
																			} else {
																				v1142 = int32(0)
																				v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																				mBase = m.M
																				if v1144 < v1142 {
																					v1151 = int32(-1)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																					v1151 = int32(1)
																				}
																			}
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																			v1151 = int32(1)
																		}
																	}
																} else {
																	v1151 = int32(-1)
																}
															}
														}
														F_wolfSSL_Free(m, v750)
														mBase = m.M
														v1154 = m.ExcPending
														if v1154 != 0 {
															return int32(0)
														} else {
															v1162 = v1151
															v1167 = F___pthread_mutex_unlock(m, v29)
															mBase = m.M
															v1171 = v1162
															m.G0 = v19 + int32(16)
															return v1171
														}
													}
												}
											case 1:
												if l1 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
													v1162 = int32(1)
												} else {
													if v26 < v365 {
														v1162 = int32(-132)
													} else {
														v372 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v372
														if l1 == v372 {
															v379 = int32(1)
															if base.Ui32(v301) < base.Ui32(int32(128)) {
																v431 = v379
															} else {
																v390 = v379
																v391 = v372
																if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																	v403 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v301) {
																		v403 = int32(3)
																	} else {
																		if base.Ui32(v301) < base.Ui32(int32(256)) {
																			v402 = int32(1)
																		} else {
																			v402 = int32(2)
																		}
																		v403 = v402
																	}
																}
																if l1 != 0 {
																	v405 = v403 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v405)
																	v409 = v390
																	v410 = v403
																	for {
																		v413 = int32(255)
																		v419 = int32(base.Ui32(v301) >> (uint(v410&v413<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v391)), 0, 1))) = uint8(v419)
																		v421 = int32(1)
																		v422 = v409 + v421
																		v424 = v410 - v421
																		if v424&v413 != 0 {
																			v409 = v422
																			v410 = v424
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v431 = v422
																} else {
																	v431 = v403 + int32(1)
																}
															}
														} else {
															v382 = int32(48)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v382)
															v384 = int32(1)
															v386 = l1 + v384
															if base.Ui32(int32(127)) < base.Ui32(v301) {
																v390 = v384
																v391 = v386
																if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																	v403 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v301) {
																		v403 = int32(3)
																	} else {
																		if base.Ui32(v301) < base.Ui32(int32(256)) {
																			v402 = int32(1)
																		} else {
																			v402 = int32(2)
																		}
																		v403 = v402
																	}
																}
																if l1 != 0 {
																	v405 = v403 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v405)
																	v409 = v390
																	v410 = v403
																	for {
																		v413 = int32(255)
																		v419 = int32(base.Ui32(v301) >> (uint(v410&v413<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v391)), 0, 1))) = uint8(v419)
																		v421 = int32(1)
																		v422 = v409 + v421
																		v424 = v410 - v421
																		if v424&v413 != 0 {
																			v409 = v422
																			v410 = v424
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v431 = v422
																} else {
																	v431 = v403 + int32(1)
																}
															} else {
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v301)
																v431 = v384
															}
														}
														v435 = v431 + int32(1)
														if v45 != 0 {
															base.MemoryCopy(m, l1+v435, v50, v45)
														} else {
														}
														v438 = v435 + v45
														v439 = int32(0)
														if v48 == v439 {
															v656 = int32(0)
															v658 = F_SetAlgoIDImpl(m, v47, l1+v438, int32(1), v656, v656)
															mBase = m.M
															v663 = v658 + v438
															v664 = v663 + l1
															v665 = int32(0)
															if v664 == v665 {
																v670 = int32(1)
																v672 = v46 + v670
																if base.Ui32(v672) < base.Ui32(int32(128)) {
																	v741 = v670
																} else {
																	v685 = v670
																	v686 = v672
																	v687 = v665
																	if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																		v699 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v686) {
																			v699 = int32(3)
																		} else {
																			if base.Ui32(v686) < base.Ui32(int32(256)) {
																				v698 = int32(1)
																			} else {
																				v698 = int32(2)
																			}
																			v699 = v698
																		}
																	}
																	if v664 == int32(0) {
																		v741 = v699 + int32(1)
																	} else {
																		v703 = v699 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																		v705 = v699
																		v708 = v685
																		for {
																			v712 = int32(255)
																			v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																			v720 = int32(1)
																			v721 = v708 + v720
																			v723 = v705 - v720
																			if v723&v712 != 0 {
																				v705 = v723
																				v708 = v721
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v729 = v721
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																		v741 = v729
																	}
																}
															} else {
																v675 = int32(3)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																v677 = int32(1)
																v679 = v664 + v677
																v681 = v46 + v677
																if base.Ui32(int32(127)) < base.Ui32(v681) {
																	v685 = v677
																	v686 = v681
																	v687 = v679
																	if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																		v699 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v686) {
																			v699 = int32(3)
																		} else {
																			if base.Ui32(v686) < base.Ui32(int32(256)) {
																				v698 = int32(1)
																			} else {
																				v698 = int32(2)
																			}
																			v699 = v698
																		}
																	}
																	if v664 == int32(0) {
																		v741 = v699 + int32(1)
																	} else {
																		v703 = v699 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																		v705 = v699
																		v708 = v685
																		for {
																			v712 = int32(255)
																			v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																			v720 = int32(1)
																			v721 = v708 + v720
																			v723 = v705 - v720
																			if v723&v712 != 0 {
																				v705 = v723
																				v708 = v721
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v729 = v721
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																		v741 = v729
																	}
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																	v729 = v677
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																	v741 = v729
																}
															}
															if v46 == int32(0) {
															} else {
																base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
															v1162 = int32(1)
														} else {
															if v51 == int32(0) {
																v656 = int32(0)
																v658 = F_SetAlgoIDImpl(m, v47, l1+v438, int32(1), v656, v656)
																mBase = m.M
																v663 = v658 + v438
																v664 = v663 + l1
																v665 = int32(0)
																if v664 == v665 {
																	v670 = int32(1)
																	v672 = v46 + v670
																	if base.Ui32(v672) < base.Ui32(int32(128)) {
																		v741 = v670
																	} else {
																		v685 = v670
																		v686 = v672
																		v687 = v665
																		if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																			v699 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v686) {
																				v699 = int32(3)
																			} else {
																				if base.Ui32(v686) < base.Ui32(int32(256)) {
																					v698 = int32(1)
																				} else {
																					v698 = int32(2)
																				}
																				v699 = v698
																			}
																		}
																		if v664 == int32(0) {
																			v741 = v699 + int32(1)
																		} else {
																			v703 = v699 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																			v705 = v699
																			v708 = v685
																			for {
																				v712 = int32(255)
																				v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																				v720 = int32(1)
																				v721 = v708 + v720
																				v723 = v705 - v720
																				if v723&v712 != 0 {
																					v705 = v723
																					v708 = v721
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v729 = v721
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	}
																} else {
																	v675 = int32(3)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																	v677 = int32(1)
																	v679 = v664 + v677
																	v681 = v46 + v677
																	if base.Ui32(int32(127)) < base.Ui32(v681) {
																		v685 = v677
																		v686 = v681
																		v687 = v679
																		if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																			v699 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v686) {
																				v699 = int32(3)
																			} else {
																				if base.Ui32(v686) < base.Ui32(int32(256)) {
																					v698 = int32(1)
																				} else {
																					v698 = int32(2)
																				}
																				v699 = v698
																			}
																		}
																		if v664 == int32(0) {
																			v741 = v699 + int32(1)
																		} else {
																			v703 = v699 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																			v705 = v699
																			v708 = v685
																			for {
																				v712 = int32(255)
																				v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																				v720 = int32(1)
																				v721 = v708 + v720
																				v723 = v705 - v720
																				if v723&v712 != 0 {
																					v705 = v723
																					v708 = v721
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v729 = v721
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	} else {
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																		v729 = v677
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																		v741 = v729
																	}
																}
																if v46 == int32(0) {
																} else {
																	base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
																v1162 = int32(1)
															} else {
																v447 = F_OidFromId(m, v47, int32(1), v19+int32(8))
																mBase = m.M
																if v447 == int32(0) {
																	v1162 = int32(-1)
																} else {
																	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																	if base.Ui32(v451) < base.Ui32(int32(128)) {
																		v510 = int32(1)
																	} else {
																		if base.Ui32(int32(16777215)) < base.Ui32(v451) {
																			v482 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v451) {
																				v482 = int32(3)
																			} else {
																				if base.Ui32(v451) < base.Ui32(int32(256)) {
																					v481 = int32(1)
																				} else {
																					v481 = int32(2)
																				}
																				v482 = v481
																			}
																		}
																		v510 = v482 + int32(1)
																	}
																	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																	v517 = v510 + int32(1) + v51 + v516
																	v518 = l1 + v438
																	v519 = int32(0)
																	if v518 == v519 {
																		v524 = int32(1)
																		if base.Ui32(v517) < base.Ui32(int32(128)) {
																			v576 = v524
																		} else {
																			v535 = v524
																			v536 = v519
																			if base.Ui32(int32(16777215)) < base.Ui32(v517) {
																				v548 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v517) {
																					v548 = int32(3)
																				} else {
																					if base.Ui32(v517) < base.Ui32(int32(256)) {
																						v547 = int32(1)
																					} else {
																						v547 = int32(2)
																					}
																					v548 = v547
																				}
																			}
																			if v518 != 0 {
																				v550 = v548 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 1))) = uint8(v550)
																				v554 = v535
																				v555 = v548
																				for {
																					v558 = int32(255)
																					v564 = int32(base.Ui32(v517) >> (uint(v555&v558<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v536)), 0, 1))) = uint8(v564)
																					v566 = int32(1)
																					v567 = v554 + v566
																					v569 = v555 - v566
																					if v569&v558 != 0 {
																						v554 = v567
																						v555 = v569
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v576 = v567
																			} else {
																				v576 = v548 + int32(1)
																			}
																		}
																	} else {
																		v527 = int32(48)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))) = uint8(v527)
																		v529 = int32(1)
																		v531 = v518 + v529
																		if base.Ui32(int32(127)) < base.Ui32(v517) {
																			v535 = v529
																			v536 = v531
																			if base.Ui32(int32(16777215)) < base.Ui32(v517) {
																				v548 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v517) {
																					v548 = int32(3)
																				} else {
																					if base.Ui32(v517) < base.Ui32(int32(256)) {
																						v547 = int32(1)
																					} else {
																						v547 = int32(2)
																					}
																					v548 = v547
																				}
																			}
																			if v518 != 0 {
																				v550 = v548 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 1))) = uint8(v550)
																				v554 = v535
																				v555 = v548
																				for {
																					v558 = int32(255)
																					v564 = int32(base.Ui32(v517) >> (uint(v555&v558<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v536)), 0, 1))) = uint8(v564)
																					v566 = int32(1)
																					v567 = v554 + v566
																					v569 = v555 - v566
																					if v569&v558 != 0 {
																						v554 = v567
																						v555 = v569
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v576 = v567
																			} else {
																				v576 = v548 + int32(1)
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 1))) = uint8(v517)
																			v576 = v529
																		}
																	}
																	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																	v582 = v576 + int32(1) + v438
																	v583 = l1 + v582
																	v584 = int32(0)
																	if v583 == v584 {
																		v589 = int32(1)
																		if base.Ui32(v581) < base.Ui32(int32(128)) {
																			v641 = v589
																		} else {
																			v600 = v589
																			v601 = v584
																			if base.Ui32(int32(16777215)) < base.Ui32(v581) {
																				v613 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v581) {
																					v613 = int32(3)
																				} else {
																					if base.Ui32(v581) < base.Ui32(int32(256)) {
																						v612 = int32(1)
																					} else {
																						v612 = int32(2)
																					}
																					v613 = v612
																				}
																			}
																			if v583 != 0 {
																				v615 = v613 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 1))) = uint8(v615)
																				v619 = v600
																				v620 = v613
																				for {
																					v623 = int32(255)
																					v629 = int32(base.Ui32(v581) >> (uint(v620&v623<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+v601)), 0, 1))) = uint8(v629)
																					v631 = int32(1)
																					v632 = v619 + v631
																					v634 = v620 - v631
																					if v634&v623 != 0 {
																						v619 = v632
																						v620 = v634
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v641 = v632
																			} else {
																				v641 = v613 + int32(1)
																			}
																		}
																	} else {
																		v592 = int32(6)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 1))) = uint8(v592)
																		v594 = int32(1)
																		v596 = v583 + v594
																		if base.Ui32(int32(127)) < base.Ui32(v581) {
																			v600 = v594
																			v601 = v596
																			if base.Ui32(int32(16777215)) < base.Ui32(v581) {
																				v613 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v581) {
																					v613 = int32(3)
																				} else {
																					if base.Ui32(v581) < base.Ui32(int32(256)) {
																						v612 = int32(1)
																					} else {
																						v612 = int32(2)
																					}
																					v613 = v612
																				}
																			}
																			if v583 != 0 {
																				v615 = v613 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 1))) = uint8(v615)
																				v619 = v600
																				v620 = v613
																				for {
																					v623 = int32(255)
																					v629 = int32(base.Ui32(v581) >> (uint(v620&v623<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+v601)), 0, 1))) = uint8(v629)
																					v631 = int32(1)
																					v632 = v619 + v631
																					v634 = v620 - v631
																					if v634&v623 != 0 {
																						v619 = v632
																						v620 = v634
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v641 = v632
																			} else {
																				v641 = v613 + int32(1)
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))) = uint8(v581)
																			v641 = v594
																		}
																	}
																	v646 = v641 + int32(1) + v582
																	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																	if v647 != 0 {
																		base.MemoryCopy(m, l1+v646, v447, v647)
																	} else {
																	}
																	v650 = v647 + v646
																	if v51 != 0 {
																		base.MemoryCopy(m, l1+v650, v48, v51)
																	} else {
																	}
																	v663 = v650 + v51
																	v664 = v663 + l1
																	v665 = int32(0)
																	if v664 == v665 {
																		v670 = int32(1)
																		v672 = v46 + v670
																		if base.Ui32(v672) < base.Ui32(int32(128)) {
																			v741 = v670
																		} else {
																			v685 = v670
																			v686 = v672
																			v687 = v665
																			if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																				v699 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v686) {
																					v699 = int32(3)
																				} else {
																					if base.Ui32(v686) < base.Ui32(int32(256)) {
																						v698 = int32(1)
																					} else {
																						v698 = int32(2)
																					}
																					v699 = v698
																				}
																			}
																			if v664 == int32(0) {
																				v741 = v699 + int32(1)
																			} else {
																				v703 = v699 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																				v705 = v699
																				v708 = v685
																				for {
																					v712 = int32(255)
																					v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																					v720 = int32(1)
																					v721 = v708 + v720
																					v723 = v705 - v720
																					if v723&v712 != 0 {
																						v705 = v723
																						v708 = v721
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v729 = v721
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																				v741 = v729
																			}
																		}
																	} else {
																		v675 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																		v677 = int32(1)
																		v679 = v664 + v677
																		v681 = v46 + v677
																		if base.Ui32(int32(127)) < base.Ui32(v681) {
																			v685 = v677
																			v686 = v681
																			v687 = v679
																			if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																				v699 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v686) {
																					v699 = int32(3)
																				} else {
																					if base.Ui32(v686) < base.Ui32(int32(256)) {
																						v698 = int32(1)
																					} else {
																						v698 = int32(2)
																					}
																					v699 = v698
																				}
																			}
																			if v664 == int32(0) {
																				v741 = v699 + int32(1)
																			} else {
																				v703 = v699 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																				v705 = v699
																				v708 = v685
																				for {
																					v712 = int32(255)
																					v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																					v720 = int32(1)
																					v721 = v708 + v720
																					v723 = v705 - v720
																					if v723&v712 != 0 {
																						v705 = v723
																						v708 = v721
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v729 = v721
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																				v741 = v729
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																			v729 = v677
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	}
																	if v46 == int32(0) {
																	} else {
																		base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
																	v1162 = int32(1)
																}
															}
														}
													}
												}
												v1167 = F___pthread_mutex_unlock(m, v29)
												mBase = m.M
												v1171 = v1162
												m.G0 = v19 + int32(16)
												return v1171
											default:
												v1162 = v52
												v1167 = F___pthread_mutex_unlock(m, v29)
												mBase = m.M
												v1171 = v1162
												m.G0 = v19 + int32(16)
												return v1171
											}
										} else {
											v1162 = int32(-1)
											v1167 = F___pthread_mutex_unlock(m, v29)
											mBase = m.M
											v1171 = v1162
											m.G0 = v19 + int32(16)
											return v1171
										}
									} else {
										if v51 == int32(0) {
											v208 = int32(0)
											v212 = F_SetAlgoIDImpl(m, v47, v208, int32(1), v208, v208)
											mBase = m.M
											if v212 != 0 {
												v215 = v212
												v223 = int32(1)
												v225 = v46 + v223
												if base.Ui32(v225) < base.Ui32(int32(128)) {
													v294 = v223
												} else {
													if base.Ui32(int32(16777215)) < base.Ui32(v225) {
														v252 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v225) {
															v252 = int32(3)
														} else {
															if base.Ui32(v225) < base.Ui32(int32(256)) {
																v251 = int32(1)
															} else {
																v251 = int32(2)
															}
															v252 = v251
														}
													}
													v294 = v252 + int32(1)
												}
												v301 = v294 + int32(2) + (v45 + v46 + v215)
												if base.Ui32(v301) < base.Ui32(int32(128)) {
													v360 = int32(1)
												} else {
													if base.Ui32(int32(16777215)) < base.Ui32(v301) {
														v332 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v301) {
															v332 = int32(3)
														} else {
															if base.Ui32(v301) < base.Ui32(int32(256)) {
																v331 = int32(1)
															} else {
																v331 = int32(2)
															}
															v332 = v331
														}
													}
													v360 = v332 + int32(1)
												}
												v365 = v360 + int32(1) + v301
												switch l3 - int32(1) {
												case 0:
													v750 = F_wolfSSL_Malloc(m, v365)
													mBase = m.M
													v753 = m.ExcPending
													if v753 != 0 {
														return int32(0)
													} else {
														if v750 == int32(0) {
															v1162 = int32(-125)
															v1167 = F___pthread_mutex_unlock(m, v29)
															mBase = m.M
															v1171 = v1162
															m.G0 = v19 + int32(16)
															return v1171
														} else {
															v757 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v757
															if v750 == v757 {
																v764 = int32(1)
																if base.Ui32(v301) < base.Ui32(int32(128)) {
																	v816 = v764
																} else {
																	v775 = v764
																	v776 = v757
																	if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																		v788 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v301) {
																			v788 = int32(3)
																		} else {
																			if base.Ui32(v301) < base.Ui32(int32(256)) {
																				v787 = int32(1)
																			} else {
																				v787 = int32(2)
																			}
																			v788 = v787
																		}
																	}
																	if v750 != 0 {
																		v790 = v788 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))) = uint8(v790)
																		v794 = v775
																		v795 = v788
																		for {
																			v798 = int32(255)
																			v804 = int32(base.Ui32(v301) >> (uint(v795&v798<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v776)), 0, 1))) = uint8(v804)
																			v806 = int32(1)
																			v807 = v794 + v806
																			v809 = v795 - v806
																			if v809&v798 != 0 {
																				v794 = v807
																				v795 = v809
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v816 = v807
																	} else {
																		v816 = v788 + int32(1)
																	}
																}
															} else {
																v767 = int32(48)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 1))) = uint8(v767)
																v769 = int32(1)
																v771 = v750 + v769
																if base.Ui32(int32(127)) < base.Ui32(v301) {
																	v775 = v769
																	v776 = v771
																	if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																		v788 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v301) {
																			v788 = int32(3)
																		} else {
																			if base.Ui32(v301) < base.Ui32(int32(256)) {
																				v787 = int32(1)
																			} else {
																				v787 = int32(2)
																			}
																			v788 = v787
																		}
																	}
																	if v750 != 0 {
																		v790 = v788 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))) = uint8(v790)
																		v794 = v775
																		v795 = v788
																		for {
																			v798 = int32(255)
																			v804 = int32(base.Ui32(v301) >> (uint(v795&v798<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v776)), 0, 1))) = uint8(v804)
																			v806 = int32(1)
																			v807 = v794 + v806
																			v809 = v795 - v806
																			if v809&v798 != 0 {
																				v794 = v807
																				v795 = v809
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v816 = v807
																	} else {
																		v816 = v788 + int32(1)
																	}
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v301)
																	v816 = v769
																}
															}
															v820 = v816 + int32(1)
															if v45 != 0 {
																base.MemoryCopy(m, v750+v820, v50, v45)
															} else {
															}
															v823 = v820 + v45
															v824 = int32(0)
															if v48 == v824 {
																v1039 = int32(0)
																v1041 = F_SetAlgoIDImpl(m, v47, v750+v823, int32(1), v1039, v1039)
																mBase = m.M
																v1046 = v1041 + v823
																v1047 = v1046 + v750
																v1048 = int32(0)
																if v1047 == v1048 {
																	v1053 = int32(1)
																	v1055 = v46 + v1053
																	if base.Ui32(v1055) < base.Ui32(int32(128)) {
																		v1124 = v1053
																	} else {
																		v1068 = v1053
																		v1069 = v1055
																		v1070 = v1048
																		if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																			v1082 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																				v1082 = int32(3)
																			} else {
																				if base.Ui32(v1069) < base.Ui32(int32(256)) {
																					v1081 = int32(1)
																				} else {
																					v1081 = int32(2)
																				}
																				v1082 = v1081
																			}
																		}
																		if v1047 == int32(0) {
																			v1124 = v1082 + int32(1)
																		} else {
																			v1086 = v1082 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																			v1088 = v1082
																			v1091 = v1068
																			for {
																				v1095 = int32(255)
																				v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																				v1103 = int32(1)
																				v1104 = v1091 + v1103
																				v1106 = v1088 - v1103
																				if v1106&v1095 != 0 {
																					v1088 = v1106
																					v1091 = v1104
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v1112 = v1104
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	}
																} else {
																	v1058 = int32(3)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																	v1060 = int32(1)
																	v1062 = v1047 + v1060
																	v1064 = v46 + v1060
																	if base.Ui32(int32(127)) < base.Ui32(v1064) {
																		v1068 = v1060
																		v1069 = v1064
																		v1070 = v1062
																		if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																			v1082 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																				v1082 = int32(3)
																			} else {
																				if base.Ui32(v1069) < base.Ui32(int32(256)) {
																					v1081 = int32(1)
																				} else {
																					v1081 = int32(2)
																				}
																				v1082 = v1081
																			}
																		}
																		if v1047 == int32(0) {
																			v1124 = v1082 + int32(1)
																		} else {
																			v1086 = v1082 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																			v1088 = v1082
																			v1091 = v1068
																			for {
																				v1095 = int32(255)
																				v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																				v1103 = int32(1)
																				v1104 = v1091 + v1103
																				v1106 = v1088 - v1103
																				if v1106&v1095 != 0 {
																					v1088 = v1106
																					v1091 = v1104
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v1112 = v1104
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	} else {
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																		v1112 = v1060
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																		v1124 = v1112
																	}
																}
																if v46 != 0 {
																	base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
																} else {
																}
																v1132 = int32(0)
																v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
																mBase = m.M
																if v1136 < v1132 {
																	v1151 = int32(-1)
																} else {
																	if l1 != 0 {
																		if v26 < v1136 {
																			v1151 = int32(-132)
																		} else {
																			v1142 = int32(0)
																			v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																			mBase = m.M
																			if v1144 < v1142 {
																				v1151 = int32(-1)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																				v1151 = int32(1)
																			}
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																		v1151 = int32(1)
																	}
																}
															} else {
																if v51 == int32(0) {
																	v1039 = int32(0)
																	v1041 = F_SetAlgoIDImpl(m, v47, v750+v823, int32(1), v1039, v1039)
																	mBase = m.M
																	v1046 = v1041 + v823
																	v1047 = v1046 + v750
																	v1048 = int32(0)
																	if v1047 == v1048 {
																		v1053 = int32(1)
																		v1055 = v46 + v1053
																		if base.Ui32(v1055) < base.Ui32(int32(128)) {
																			v1124 = v1053
																		} else {
																			v1068 = v1053
																			v1069 = v1055
																			v1070 = v1048
																			if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																				v1082 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																					v1082 = int32(3)
																				} else {
																					if base.Ui32(v1069) < base.Ui32(int32(256)) {
																						v1081 = int32(1)
																					} else {
																						v1081 = int32(2)
																					}
																					v1082 = v1081
																				}
																			}
																			if v1047 == int32(0) {
																				v1124 = v1082 + int32(1)
																			} else {
																				v1086 = v1082 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																				v1088 = v1082
																				v1091 = v1068
																				for {
																					v1095 = int32(255)
																					v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																					v1103 = int32(1)
																					v1104 = v1091 + v1103
																					v1106 = v1088 - v1103
																					if v1106&v1095 != 0 {
																						v1088 = v1106
																						v1091 = v1104
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v1112 = v1104
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																				v1124 = v1112
																			}
																		}
																	} else {
																		v1058 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																		v1060 = int32(1)
																		v1062 = v1047 + v1060
																		v1064 = v46 + v1060
																		if base.Ui32(int32(127)) < base.Ui32(v1064) {
																			v1068 = v1060
																			v1069 = v1064
																			v1070 = v1062
																			if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																				v1082 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																					v1082 = int32(3)
																				} else {
																					if base.Ui32(v1069) < base.Ui32(int32(256)) {
																						v1081 = int32(1)
																					} else {
																						v1081 = int32(2)
																					}
																					v1082 = v1081
																				}
																			}
																			if v1047 == int32(0) {
																				v1124 = v1082 + int32(1)
																			} else {
																				v1086 = v1082 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																				v1088 = v1082
																				v1091 = v1068
																				for {
																					v1095 = int32(255)
																					v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																					v1103 = int32(1)
																					v1104 = v1091 + v1103
																					v1106 = v1088 - v1103
																					if v1106&v1095 != 0 {
																						v1088 = v1106
																						v1091 = v1104
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v1112 = v1104
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																				v1124 = v1112
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																			v1112 = v1060
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	}
																	if v46 != 0 {
																		base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
																	} else {
																	}
																	v1132 = int32(0)
																	v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
																	mBase = m.M
																	if v1136 < v1132 {
																		v1151 = int32(-1)
																	} else {
																		if l1 != 0 {
																			if v26 < v1136 {
																				v1151 = int32(-132)
																			} else {
																				v1142 = int32(0)
																				v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																				mBase = m.M
																				if v1144 < v1142 {
																					v1151 = int32(-1)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																					v1151 = int32(1)
																				}
																			}
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																			v1151 = int32(1)
																		}
																	}
																} else {
																	v832 = F_OidFromId(m, v47, int32(1), v19+int32(4))
																	mBase = m.M
																	if v832 != 0 {
																		v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																		if base.Ui32(v833) < base.Ui32(int32(128)) {
																			v892 = int32(1)
																		} else {
																			if base.Ui32(int32(16777215)) < base.Ui32(v833) {
																				v864 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v833) {
																					v864 = int32(3)
																				} else {
																					if base.Ui32(v833) < base.Ui32(int32(256)) {
																						v863 = int32(1)
																					} else {
																						v863 = int32(2)
																					}
																					v864 = v863
																				}
																			}
																			v892 = v864 + int32(1)
																		}
																		v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																		v899 = v892 + int32(1) + v51 + v898
																		v900 = v750 + v823
																		v901 = int32(0)
																		if v900 == v901 {
																			v906 = int32(1)
																			if base.Ui32(v899) < base.Ui32(int32(128)) {
																				v958 = v906
																			} else {
																				v917 = v906
																				v918 = v901
																				if base.Ui32(int32(16777215)) < base.Ui32(v899) {
																					v930 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v899) {
																						v930 = int32(3)
																					} else {
																						if base.Ui32(v899) < base.Ui32(int32(256)) {
																							v929 = int32(1)
																						} else {
																							v929 = int32(2)
																						}
																						v930 = v929
																					}
																				}
																				if v900 != 0 {
																					v932 = v930 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 1))) = uint8(v932)
																					v936 = v917
																					v937 = v930
																					for {
																						v940 = int32(255)
																						v946 = int32(base.Ui32(v899) >> (uint(v937&v940<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+v918)), 0, 1))) = uint8(v946)
																						v948 = int32(1)
																						v949 = v936 + v948
																						v951 = v937 - v948
																						if v951&v940 != 0 {
																							v936 = v949
																							v937 = v951
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v958 = v949
																				} else {
																					v958 = v930 + int32(1)
																				}
																			}
																		} else {
																			v909 = int32(48)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 1))) = uint8(v909)
																			v911 = int32(1)
																			v913 = v900 + v911
																			if base.Ui32(int32(127)) < base.Ui32(v899) {
																				v917 = v911
																				v918 = v913
																				if base.Ui32(int32(16777215)) < base.Ui32(v899) {
																					v930 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v899) {
																						v930 = int32(3)
																					} else {
																						if base.Ui32(v899) < base.Ui32(int32(256)) {
																							v929 = int32(1)
																						} else {
																							v929 = int32(2)
																						}
																						v930 = v929
																					}
																				}
																				if v900 != 0 {
																					v932 = v930 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 1))) = uint8(v932)
																					v936 = v917
																					v937 = v930
																					for {
																						v940 = int32(255)
																						v946 = int32(base.Ui32(v899) >> (uint(v937&v940<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+v918)), 0, 1))) = uint8(v946)
																						v948 = int32(1)
																						v949 = v936 + v948
																						v951 = v937 - v948
																						if v951&v940 != 0 {
																							v936 = v949
																							v937 = v951
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v958 = v949
																				} else {
																					v958 = v930 + int32(1)
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 0, 1))) = uint8(v899)
																				v958 = v911
																			}
																		}
																		v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																		v964 = v958 + int32(1) + v823
																		v965 = v750 + v964
																		v966 = int32(0)
																		if v965 == v966 {
																			v971 = int32(1)
																			if base.Ui32(v963) < base.Ui32(int32(128)) {
																				v1023 = v971
																			} else {
																				v982 = v971
																				v983 = v966
																				if base.Ui32(int32(16777215)) < base.Ui32(v963) {
																					v995 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v963) {
																						v995 = int32(3)
																					} else {
																						if base.Ui32(v963) < base.Ui32(int32(256)) {
																							v994 = int32(1)
																						} else {
																							v994 = int32(2)
																						}
																						v995 = v994
																					}
																				}
																				if v965 != 0 {
																					v997 = v995 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 1))) = uint8(v997)
																					v1001 = v982
																					v1002 = v995
																					for {
																						v1005 = int32(255)
																						v1011 = int32(base.Ui32(v963) >> (uint(v1002&v1005<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001+v983)), 0, 1))) = uint8(v1011)
																						v1013 = int32(1)
																						v1014 = v1001 + v1013
																						v1016 = v1002 - v1013
																						if v1016&v1005 != 0 {
																							v1001 = v1014
																							v1002 = v1016
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v1023 = v1014
																				} else {
																					v1023 = v995 + int32(1)
																				}
																			}
																		} else {
																			v974 = int32(6)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 1))) = uint8(v974)
																			v976 = int32(1)
																			v978 = v965 + v976
																			if base.Ui32(int32(127)) < base.Ui32(v963) {
																				v982 = v976
																				v983 = v978
																				if base.Ui32(int32(16777215)) < base.Ui32(v963) {
																					v995 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v963) {
																						v995 = int32(3)
																					} else {
																						if base.Ui32(v963) < base.Ui32(int32(256)) {
																							v994 = int32(1)
																						} else {
																							v994 = int32(2)
																						}
																						v995 = v994
																					}
																				}
																				if v965 != 0 {
																					v997 = v995 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 1))) = uint8(v997)
																					v1001 = v982
																					v1002 = v995
																					for {
																						v1005 = int32(255)
																						v1011 = int32(base.Ui32(v963) >> (uint(v1002&v1005<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001+v983)), 0, 1))) = uint8(v1011)
																						v1013 = int32(1)
																						v1014 = v1001 + v1013
																						v1016 = v1002 - v1013
																						if v1016&v1005 != 0 {
																							v1001 = v1014
																							v1002 = v1016
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v1023 = v1014
																				} else {
																					v1023 = v995 + int32(1)
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 1))) = uint8(v963)
																				v1023 = v976
																			}
																		}
																		v1028 = v1023 + int32(1) + v964
																		v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																		if v1029 != 0 {
																			base.MemoryCopy(m, v750+v1028, v832, v1029)
																		} else {
																		}
																		v1032 = v1029 + v1028
																		if v51 != 0 {
																			base.MemoryCopy(m, v750+v1032, v48, v51)
																		} else {
																		}
																		v1046 = v1032 + v51
																		v1047 = v1046 + v750
																		v1048 = int32(0)
																		if v1047 == v1048 {
																			v1053 = int32(1)
																			v1055 = v46 + v1053
																			if base.Ui32(v1055) < base.Ui32(int32(128)) {
																				v1124 = v1053
																			} else {
																				v1068 = v1053
																				v1069 = v1055
																				v1070 = v1048
																				if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																					v1082 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																						v1082 = int32(3)
																					} else {
																						if base.Ui32(v1069) < base.Ui32(int32(256)) {
																							v1081 = int32(1)
																						} else {
																							v1081 = int32(2)
																						}
																						v1082 = v1081
																					}
																				}
																				if v1047 == int32(0) {
																					v1124 = v1082 + int32(1)
																				} else {
																					v1086 = v1082 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																					v1088 = v1082
																					v1091 = v1068
																					for {
																						v1095 = int32(255)
																						v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																						v1103 = int32(1)
																						v1104 = v1091 + v1103
																						v1106 = v1088 - v1103
																						if v1106&v1095 != 0 {
																							v1088 = v1106
																							v1091 = v1104
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v1112 = v1104
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																					v1124 = v1112
																				}
																			}
																		} else {
																			v1058 = int32(3)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																			v1060 = int32(1)
																			v1062 = v1047 + v1060
																			v1064 = v46 + v1060
																			if base.Ui32(int32(127)) < base.Ui32(v1064) {
																				v1068 = v1060
																				v1069 = v1064
																				v1070 = v1062
																				if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																					v1082 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																						v1082 = int32(3)
																					} else {
																						if base.Ui32(v1069) < base.Ui32(int32(256)) {
																							v1081 = int32(1)
																						} else {
																							v1081 = int32(2)
																						}
																						v1082 = v1081
																					}
																				}
																				if v1047 == int32(0) {
																					v1124 = v1082 + int32(1)
																				} else {
																					v1086 = v1082 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																					v1088 = v1082
																					v1091 = v1068
																					for {
																						v1095 = int32(255)
																						v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																						v1103 = int32(1)
																						v1104 = v1091 + v1103
																						v1106 = v1088 - v1103
																						if v1106&v1095 != 0 {
																							v1088 = v1106
																							v1091 = v1104
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v1112 = v1104
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																					v1124 = v1112
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																				v1112 = v1060
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																				v1124 = v1112
																			}
																		}
																		if v46 != 0 {
																			base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
																		} else {
																		}
																		v1132 = int32(0)
																		v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
																		mBase = m.M
																		if v1136 < v1132 {
																			v1151 = int32(-1)
																		} else {
																			if l1 != 0 {
																				if v26 < v1136 {
																					v1151 = int32(-132)
																				} else {
																					v1142 = int32(0)
																					v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																					mBase = m.M
																					if v1144 < v1142 {
																						v1151 = int32(-1)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																						v1151 = int32(1)
																					}
																				}
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																				v1151 = int32(1)
																			}
																		}
																	} else {
																		v1151 = int32(-1)
																	}
																}
															}
															F_wolfSSL_Free(m, v750)
															mBase = m.M
															v1154 = m.ExcPending
															if v1154 != 0 {
																return int32(0)
															} else {
																v1162 = v1151
																v1167 = F___pthread_mutex_unlock(m, v29)
																mBase = m.M
																v1171 = v1162
																m.G0 = v19 + int32(16)
																return v1171
															}
														}
													}
												case 1:
													if l1 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
														v1162 = int32(1)
													} else {
														if v26 < v365 {
															v1162 = int32(-132)
														} else {
															v372 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v372
															if l1 == v372 {
																v379 = int32(1)
																if base.Ui32(v301) < base.Ui32(int32(128)) {
																	v431 = v379
																} else {
																	v390 = v379
																	v391 = v372
																	if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																		v403 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v301) {
																			v403 = int32(3)
																		} else {
																			if base.Ui32(v301) < base.Ui32(int32(256)) {
																				v402 = int32(1)
																			} else {
																				v402 = int32(2)
																			}
																			v403 = v402
																		}
																	}
																	if l1 != 0 {
																		v405 = v403 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v405)
																		v409 = v390
																		v410 = v403
																		for {
																			v413 = int32(255)
																			v419 = int32(base.Ui32(v301) >> (uint(v410&v413<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v391)), 0, 1))) = uint8(v419)
																			v421 = int32(1)
																			v422 = v409 + v421
																			v424 = v410 - v421
																			if v424&v413 != 0 {
																				v409 = v422
																				v410 = v424
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v431 = v422
																	} else {
																		v431 = v403 + int32(1)
																	}
																}
															} else {
																v382 = int32(48)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v382)
																v384 = int32(1)
																v386 = l1 + v384
																if base.Ui32(int32(127)) < base.Ui32(v301) {
																	v390 = v384
																	v391 = v386
																	if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																		v403 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v301) {
																			v403 = int32(3)
																		} else {
																			if base.Ui32(v301) < base.Ui32(int32(256)) {
																				v402 = int32(1)
																			} else {
																				v402 = int32(2)
																			}
																			v403 = v402
																		}
																	}
																	if l1 != 0 {
																		v405 = v403 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v405)
																		v409 = v390
																		v410 = v403
																		for {
																			v413 = int32(255)
																			v419 = int32(base.Ui32(v301) >> (uint(v410&v413<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v391)), 0, 1))) = uint8(v419)
																			v421 = int32(1)
																			v422 = v409 + v421
																			v424 = v410 - v421
																			if v424&v413 != 0 {
																				v409 = v422
																				v410 = v424
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v431 = v422
																	} else {
																		v431 = v403 + int32(1)
																	}
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v301)
																	v431 = v384
																}
															}
															v435 = v431 + int32(1)
															if v45 != 0 {
																base.MemoryCopy(m, l1+v435, v50, v45)
															} else {
															}
															v438 = v435 + v45
															v439 = int32(0)
															if v48 == v439 {
																v656 = int32(0)
																v658 = F_SetAlgoIDImpl(m, v47, l1+v438, int32(1), v656, v656)
																mBase = m.M
																v663 = v658 + v438
																v664 = v663 + l1
																v665 = int32(0)
																if v664 == v665 {
																	v670 = int32(1)
																	v672 = v46 + v670
																	if base.Ui32(v672) < base.Ui32(int32(128)) {
																		v741 = v670
																	} else {
																		v685 = v670
																		v686 = v672
																		v687 = v665
																		if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																			v699 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v686) {
																				v699 = int32(3)
																			} else {
																				if base.Ui32(v686) < base.Ui32(int32(256)) {
																					v698 = int32(1)
																				} else {
																					v698 = int32(2)
																				}
																				v699 = v698
																			}
																		}
																		if v664 == int32(0) {
																			v741 = v699 + int32(1)
																		} else {
																			v703 = v699 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																			v705 = v699
																			v708 = v685
																			for {
																				v712 = int32(255)
																				v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																				v720 = int32(1)
																				v721 = v708 + v720
																				v723 = v705 - v720
																				if v723&v712 != 0 {
																					v705 = v723
																					v708 = v721
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v729 = v721
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	}
																} else {
																	v675 = int32(3)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																	v677 = int32(1)
																	v679 = v664 + v677
																	v681 = v46 + v677
																	if base.Ui32(int32(127)) < base.Ui32(v681) {
																		v685 = v677
																		v686 = v681
																		v687 = v679
																		if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																			v699 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v686) {
																				v699 = int32(3)
																			} else {
																				if base.Ui32(v686) < base.Ui32(int32(256)) {
																					v698 = int32(1)
																				} else {
																					v698 = int32(2)
																				}
																				v699 = v698
																			}
																		}
																		if v664 == int32(0) {
																			v741 = v699 + int32(1)
																		} else {
																			v703 = v699 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																			v705 = v699
																			v708 = v685
																			for {
																				v712 = int32(255)
																				v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																				v720 = int32(1)
																				v721 = v708 + v720
																				v723 = v705 - v720
																				if v723&v712 != 0 {
																					v705 = v723
																					v708 = v721
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v729 = v721
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	} else {
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																		v729 = v677
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																		v741 = v729
																	}
																}
																if v46 == int32(0) {
																} else {
																	base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
																v1162 = int32(1)
															} else {
																if v51 == int32(0) {
																	v656 = int32(0)
																	v658 = F_SetAlgoIDImpl(m, v47, l1+v438, int32(1), v656, v656)
																	mBase = m.M
																	v663 = v658 + v438
																	v664 = v663 + l1
																	v665 = int32(0)
																	if v664 == v665 {
																		v670 = int32(1)
																		v672 = v46 + v670
																		if base.Ui32(v672) < base.Ui32(int32(128)) {
																			v741 = v670
																		} else {
																			v685 = v670
																			v686 = v672
																			v687 = v665
																			if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																				v699 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v686) {
																					v699 = int32(3)
																				} else {
																					if base.Ui32(v686) < base.Ui32(int32(256)) {
																						v698 = int32(1)
																					} else {
																						v698 = int32(2)
																					}
																					v699 = v698
																				}
																			}
																			if v664 == int32(0) {
																				v741 = v699 + int32(1)
																			} else {
																				v703 = v699 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																				v705 = v699
																				v708 = v685
																				for {
																					v712 = int32(255)
																					v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																					v720 = int32(1)
																					v721 = v708 + v720
																					v723 = v705 - v720
																					if v723&v712 != 0 {
																						v705 = v723
																						v708 = v721
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v729 = v721
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																				v741 = v729
																			}
																		}
																	} else {
																		v675 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																		v677 = int32(1)
																		v679 = v664 + v677
																		v681 = v46 + v677
																		if base.Ui32(int32(127)) < base.Ui32(v681) {
																			v685 = v677
																			v686 = v681
																			v687 = v679
																			if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																				v699 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v686) {
																					v699 = int32(3)
																				} else {
																					if base.Ui32(v686) < base.Ui32(int32(256)) {
																						v698 = int32(1)
																					} else {
																						v698 = int32(2)
																					}
																					v699 = v698
																				}
																			}
																			if v664 == int32(0) {
																				v741 = v699 + int32(1)
																			} else {
																				v703 = v699 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																				v705 = v699
																				v708 = v685
																				for {
																					v712 = int32(255)
																					v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																					v720 = int32(1)
																					v721 = v708 + v720
																					v723 = v705 - v720
																					if v723&v712 != 0 {
																						v705 = v723
																						v708 = v721
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v729 = v721
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																				v741 = v729
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																			v729 = v677
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	}
																	if v46 == int32(0) {
																	} else {
																		base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
																	v1162 = int32(1)
																} else {
																	v447 = F_OidFromId(m, v47, int32(1), v19+int32(8))
																	mBase = m.M
																	if v447 == int32(0) {
																		v1162 = int32(-1)
																	} else {
																		v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																		if base.Ui32(v451) < base.Ui32(int32(128)) {
																			v510 = int32(1)
																		} else {
																			if base.Ui32(int32(16777215)) < base.Ui32(v451) {
																				v482 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v451) {
																					v482 = int32(3)
																				} else {
																					if base.Ui32(v451) < base.Ui32(int32(256)) {
																						v481 = int32(1)
																					} else {
																						v481 = int32(2)
																					}
																					v482 = v481
																				}
																			}
																			v510 = v482 + int32(1)
																		}
																		v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																		v517 = v510 + int32(1) + v51 + v516
																		v518 = l1 + v438
																		v519 = int32(0)
																		if v518 == v519 {
																			v524 = int32(1)
																			if base.Ui32(v517) < base.Ui32(int32(128)) {
																				v576 = v524
																			} else {
																				v535 = v524
																				v536 = v519
																				if base.Ui32(int32(16777215)) < base.Ui32(v517) {
																					v548 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v517) {
																						v548 = int32(3)
																					} else {
																						if base.Ui32(v517) < base.Ui32(int32(256)) {
																							v547 = int32(1)
																						} else {
																							v547 = int32(2)
																						}
																						v548 = v547
																					}
																				}
																				if v518 != 0 {
																					v550 = v548 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 1))) = uint8(v550)
																					v554 = v535
																					v555 = v548
																					for {
																						v558 = int32(255)
																						v564 = int32(base.Ui32(v517) >> (uint(v555&v558<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v536)), 0, 1))) = uint8(v564)
																						v566 = int32(1)
																						v567 = v554 + v566
																						v569 = v555 - v566
																						if v569&v558 != 0 {
																							v554 = v567
																							v555 = v569
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v576 = v567
																				} else {
																					v576 = v548 + int32(1)
																				}
																			}
																		} else {
																			v527 = int32(48)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))) = uint8(v527)
																			v529 = int32(1)
																			v531 = v518 + v529
																			if base.Ui32(int32(127)) < base.Ui32(v517) {
																				v535 = v529
																				v536 = v531
																				if base.Ui32(int32(16777215)) < base.Ui32(v517) {
																					v548 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v517) {
																						v548 = int32(3)
																					} else {
																						if base.Ui32(v517) < base.Ui32(int32(256)) {
																							v547 = int32(1)
																						} else {
																							v547 = int32(2)
																						}
																						v548 = v547
																					}
																				}
																				if v518 != 0 {
																					v550 = v548 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 1))) = uint8(v550)
																					v554 = v535
																					v555 = v548
																					for {
																						v558 = int32(255)
																						v564 = int32(base.Ui32(v517) >> (uint(v555&v558<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v536)), 0, 1))) = uint8(v564)
																						v566 = int32(1)
																						v567 = v554 + v566
																						v569 = v555 - v566
																						if v569&v558 != 0 {
																							v554 = v567
																							v555 = v569
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v576 = v567
																				} else {
																					v576 = v548 + int32(1)
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 1))) = uint8(v517)
																				v576 = v529
																			}
																		}
																		v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																		v582 = v576 + int32(1) + v438
																		v583 = l1 + v582
																		v584 = int32(0)
																		if v583 == v584 {
																			v589 = int32(1)
																			if base.Ui32(v581) < base.Ui32(int32(128)) {
																				v641 = v589
																			} else {
																				v600 = v589
																				v601 = v584
																				if base.Ui32(int32(16777215)) < base.Ui32(v581) {
																					v613 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v581) {
																						v613 = int32(3)
																					} else {
																						if base.Ui32(v581) < base.Ui32(int32(256)) {
																							v612 = int32(1)
																						} else {
																							v612 = int32(2)
																						}
																						v613 = v612
																					}
																				}
																				if v583 != 0 {
																					v615 = v613 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 1))) = uint8(v615)
																					v619 = v600
																					v620 = v613
																					for {
																						v623 = int32(255)
																						v629 = int32(base.Ui32(v581) >> (uint(v620&v623<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+v601)), 0, 1))) = uint8(v629)
																						v631 = int32(1)
																						v632 = v619 + v631
																						v634 = v620 - v631
																						if v634&v623 != 0 {
																							v619 = v632
																							v620 = v634
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v641 = v632
																				} else {
																					v641 = v613 + int32(1)
																				}
																			}
																		} else {
																			v592 = int32(6)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 1))) = uint8(v592)
																			v594 = int32(1)
																			v596 = v583 + v594
																			if base.Ui32(int32(127)) < base.Ui32(v581) {
																				v600 = v594
																				v601 = v596
																				if base.Ui32(int32(16777215)) < base.Ui32(v581) {
																					v613 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v581) {
																						v613 = int32(3)
																					} else {
																						if base.Ui32(v581) < base.Ui32(int32(256)) {
																							v612 = int32(1)
																						} else {
																							v612 = int32(2)
																						}
																						v613 = v612
																					}
																				}
																				if v583 != 0 {
																					v615 = v613 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 1))) = uint8(v615)
																					v619 = v600
																					v620 = v613
																					for {
																						v623 = int32(255)
																						v629 = int32(base.Ui32(v581) >> (uint(v620&v623<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+v601)), 0, 1))) = uint8(v629)
																						v631 = int32(1)
																						v632 = v619 + v631
																						v634 = v620 - v631
																						if v634&v623 != 0 {
																							v619 = v632
																							v620 = v634
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v641 = v632
																				} else {
																					v641 = v613 + int32(1)
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))) = uint8(v581)
																				v641 = v594
																			}
																		}
																		v646 = v641 + int32(1) + v582
																		v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																		if v647 != 0 {
																			base.MemoryCopy(m, l1+v646, v447, v647)
																		} else {
																		}
																		v650 = v647 + v646
																		if v51 != 0 {
																			base.MemoryCopy(m, l1+v650, v48, v51)
																		} else {
																		}
																		v663 = v650 + v51
																		v664 = v663 + l1
																		v665 = int32(0)
																		if v664 == v665 {
																			v670 = int32(1)
																			v672 = v46 + v670
																			if base.Ui32(v672) < base.Ui32(int32(128)) {
																				v741 = v670
																			} else {
																				v685 = v670
																				v686 = v672
																				v687 = v665
																				if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																					v699 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v686) {
																						v699 = int32(3)
																					} else {
																						if base.Ui32(v686) < base.Ui32(int32(256)) {
																							v698 = int32(1)
																						} else {
																							v698 = int32(2)
																						}
																						v699 = v698
																					}
																				}
																				if v664 == int32(0) {
																					v741 = v699 + int32(1)
																				} else {
																					v703 = v699 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																					v705 = v699
																					v708 = v685
																					for {
																						v712 = int32(255)
																						v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																						v720 = int32(1)
																						v721 = v708 + v720
																						v723 = v705 - v720
																						if v723&v712 != 0 {
																							v705 = v723
																							v708 = v721
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v729 = v721
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																					v741 = v729
																				}
																			}
																		} else {
																			v675 = int32(3)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																			v677 = int32(1)
																			v679 = v664 + v677
																			v681 = v46 + v677
																			if base.Ui32(int32(127)) < base.Ui32(v681) {
																				v685 = v677
																				v686 = v681
																				v687 = v679
																				if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																					v699 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v686) {
																						v699 = int32(3)
																					} else {
																						if base.Ui32(v686) < base.Ui32(int32(256)) {
																							v698 = int32(1)
																						} else {
																							v698 = int32(2)
																						}
																						v699 = v698
																					}
																				}
																				if v664 == int32(0) {
																					v741 = v699 + int32(1)
																				} else {
																					v703 = v699 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																					v705 = v699
																					v708 = v685
																					for {
																						v712 = int32(255)
																						v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																						v720 = int32(1)
																						v721 = v708 + v720
																						v723 = v705 - v720
																						if v723&v712 != 0 {
																							v705 = v723
																							v708 = v721
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v729 = v721
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																					v741 = v729
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																				v729 = v677
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																				v741 = v729
																			}
																		}
																		if v46 == int32(0) {
																		} else {
																			base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
																		v1162 = int32(1)
																	}
																}
															}
														}
													}
													v1167 = F___pthread_mutex_unlock(m, v29)
													mBase = m.M
													v1171 = v1162
													m.G0 = v19 + int32(16)
													return v1171
												default:
													v1162 = v52
													v1167 = F___pthread_mutex_unlock(m, v29)
													mBase = m.M
													v1171 = v1162
													m.G0 = v19 + int32(16)
													return v1171
												}
											} else {
												v1162 = int32(-1)
												v1167 = F___pthread_mutex_unlock(m, v29)
												mBase = m.M
												v1171 = v1162
												m.G0 = v19 + int32(16)
												return v1171
											}
										} else {
											v67 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v67
											v72 = F_OidFromId(m, v47, int32(1), v19+int32(12))
											mBase = m.M
											if v72 == v67 {
												v1162 = int32(-1)
												v1167 = F___pthread_mutex_unlock(m, v29)
												mBase = m.M
												v1171 = v1162
												m.G0 = v19 + int32(16)
												return v1171
											} else {
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
												if base.Ui32(v75) < base.Ui32(int32(128)) {
													v134 = int32(1)
												} else {
													if base.Ui32(int32(16777215)) < base.Ui32(v75) {
														v106 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v75) {
															v106 = int32(3)
														} else {
															if base.Ui32(v75) < base.Ui32(int32(256)) {
																v105 = int32(1)
															} else {
																v105 = int32(2)
															}
															v106 = v105
														}
													}
													v134 = v106 + int32(1)
												}
												v139 = v134 + int32(1) + v51
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
												v141 = v139 + v140
												if base.Ui32(v141) < base.Ui32(int32(128)) {
													v200 = int32(1)
												} else {
													if base.Ui32(int32(16777215)) < base.Ui32(v141) {
														v172 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v141) {
															v172 = int32(3)
														} else {
															if base.Ui32(v141) < base.Ui32(int32(256)) {
																v171 = int32(1)
															} else {
																v171 = int32(2)
															}
															v172 = v171
														}
													}
													v200 = v172 + int32(1)
												}
												v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
												v215 = v200 + int32(1) + v139 + v206
												v223 = int32(1)
												v225 = v46 + v223
												if base.Ui32(v225) < base.Ui32(int32(128)) {
													v294 = v223
												} else {
													if base.Ui32(int32(16777215)) < base.Ui32(v225) {
														v252 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v225) {
															v252 = int32(3)
														} else {
															if base.Ui32(v225) < base.Ui32(int32(256)) {
																v251 = int32(1)
															} else {
																v251 = int32(2)
															}
															v252 = v251
														}
													}
													v294 = v252 + int32(1)
												}
												v301 = v294 + int32(2) + (v45 + v46 + v215)
												if base.Ui32(v301) < base.Ui32(int32(128)) {
													v360 = int32(1)
												} else {
													if base.Ui32(int32(16777215)) < base.Ui32(v301) {
														v332 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v301) {
															v332 = int32(3)
														} else {
															if base.Ui32(v301) < base.Ui32(int32(256)) {
																v331 = int32(1)
															} else {
																v331 = int32(2)
															}
															v332 = v331
														}
													}
													v360 = v332 + int32(1)
												}
												v365 = v360 + int32(1) + v301
												switch l3 - int32(1) {
												case 0:
													v750 = F_wolfSSL_Malloc(m, v365)
													mBase = m.M
													v753 = m.ExcPending
													if v753 != 0 {
														return int32(0)
													} else {
														if v750 == int32(0) {
															v1162 = int32(-125)
															v1167 = F___pthread_mutex_unlock(m, v29)
															mBase = m.M
															v1171 = v1162
															m.G0 = v19 + int32(16)
															return v1171
														} else {
															v757 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v757
															if v750 == v757 {
																v764 = int32(1)
																if base.Ui32(v301) < base.Ui32(int32(128)) {
																	v816 = v764
																} else {
																	v775 = v764
																	v776 = v757
																	if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																		v788 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v301) {
																			v788 = int32(3)
																		} else {
																			if base.Ui32(v301) < base.Ui32(int32(256)) {
																				v787 = int32(1)
																			} else {
																				v787 = int32(2)
																			}
																			v788 = v787
																		}
																	}
																	if v750 != 0 {
																		v790 = v788 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))) = uint8(v790)
																		v794 = v775
																		v795 = v788
																		for {
																			v798 = int32(255)
																			v804 = int32(base.Ui32(v301) >> (uint(v795&v798<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v776)), 0, 1))) = uint8(v804)
																			v806 = int32(1)
																			v807 = v794 + v806
																			v809 = v795 - v806
																			if v809&v798 != 0 {
																				v794 = v807
																				v795 = v809
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v816 = v807
																	} else {
																		v816 = v788 + int32(1)
																	}
																}
															} else {
																v767 = int32(48)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 1))) = uint8(v767)
																v769 = int32(1)
																v771 = v750 + v769
																if base.Ui32(int32(127)) < base.Ui32(v301) {
																	v775 = v769
																	v776 = v771
																	if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																		v788 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v301) {
																			v788 = int32(3)
																		} else {
																			if base.Ui32(v301) < base.Ui32(int32(256)) {
																				v787 = int32(1)
																			} else {
																				v787 = int32(2)
																			}
																			v788 = v787
																		}
																	}
																	if v750 != 0 {
																		v790 = v788 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))) = uint8(v790)
																		v794 = v775
																		v795 = v788
																		for {
																			v798 = int32(255)
																			v804 = int32(base.Ui32(v301) >> (uint(v795&v798<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v776)), 0, 1))) = uint8(v804)
																			v806 = int32(1)
																			v807 = v794 + v806
																			v809 = v795 - v806
																			if v809&v798 != 0 {
																				v794 = v807
																				v795 = v809
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v816 = v807
																	} else {
																		v816 = v788 + int32(1)
																	}
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v301)
																	v816 = v769
																}
															}
															v820 = v816 + int32(1)
															if v45 != 0 {
																base.MemoryCopy(m, v750+v820, v50, v45)
															} else {
															}
															v823 = v820 + v45
															v824 = int32(0)
															if v48 == v824 {
																v1039 = int32(0)
																v1041 = F_SetAlgoIDImpl(m, v47, v750+v823, int32(1), v1039, v1039)
																mBase = m.M
																v1046 = v1041 + v823
																v1047 = v1046 + v750
																v1048 = int32(0)
																if v1047 == v1048 {
																	v1053 = int32(1)
																	v1055 = v46 + v1053
																	if base.Ui32(v1055) < base.Ui32(int32(128)) {
																		v1124 = v1053
																	} else {
																		v1068 = v1053
																		v1069 = v1055
																		v1070 = v1048
																		if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																			v1082 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																				v1082 = int32(3)
																			} else {
																				if base.Ui32(v1069) < base.Ui32(int32(256)) {
																					v1081 = int32(1)
																				} else {
																					v1081 = int32(2)
																				}
																				v1082 = v1081
																			}
																		}
																		if v1047 == int32(0) {
																			v1124 = v1082 + int32(1)
																		} else {
																			v1086 = v1082 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																			v1088 = v1082
																			v1091 = v1068
																			for {
																				v1095 = int32(255)
																				v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																				v1103 = int32(1)
																				v1104 = v1091 + v1103
																				v1106 = v1088 - v1103
																				if v1106&v1095 != 0 {
																					v1088 = v1106
																					v1091 = v1104
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v1112 = v1104
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	}
																} else {
																	v1058 = int32(3)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																	v1060 = int32(1)
																	v1062 = v1047 + v1060
																	v1064 = v46 + v1060
																	if base.Ui32(int32(127)) < base.Ui32(v1064) {
																		v1068 = v1060
																		v1069 = v1064
																		v1070 = v1062
																		if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																			v1082 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																				v1082 = int32(3)
																			} else {
																				if base.Ui32(v1069) < base.Ui32(int32(256)) {
																					v1081 = int32(1)
																				} else {
																					v1081 = int32(2)
																				}
																				v1082 = v1081
																			}
																		}
																		if v1047 == int32(0) {
																			v1124 = v1082 + int32(1)
																		} else {
																			v1086 = v1082 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																			v1088 = v1082
																			v1091 = v1068
																			for {
																				v1095 = int32(255)
																				v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																				v1103 = int32(1)
																				v1104 = v1091 + v1103
																				v1106 = v1088 - v1103
																				if v1106&v1095 != 0 {
																					v1088 = v1106
																					v1091 = v1104
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v1112 = v1104
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	} else {
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																		v1112 = v1060
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																		v1124 = v1112
																	}
																}
																if v46 != 0 {
																	base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
																} else {
																}
																v1132 = int32(0)
																v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
																mBase = m.M
																if v1136 < v1132 {
																	v1151 = int32(-1)
																} else {
																	if l1 != 0 {
																		if v26 < v1136 {
																			v1151 = int32(-132)
																		} else {
																			v1142 = int32(0)
																			v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																			mBase = m.M
																			if v1144 < v1142 {
																				v1151 = int32(-1)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																				v1151 = int32(1)
																			}
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																		v1151 = int32(1)
																	}
																}
															} else {
																if v51 == int32(0) {
																	v1039 = int32(0)
																	v1041 = F_SetAlgoIDImpl(m, v47, v750+v823, int32(1), v1039, v1039)
																	mBase = m.M
																	v1046 = v1041 + v823
																	v1047 = v1046 + v750
																	v1048 = int32(0)
																	if v1047 == v1048 {
																		v1053 = int32(1)
																		v1055 = v46 + v1053
																		if base.Ui32(v1055) < base.Ui32(int32(128)) {
																			v1124 = v1053
																		} else {
																			v1068 = v1053
																			v1069 = v1055
																			v1070 = v1048
																			if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																				v1082 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																					v1082 = int32(3)
																				} else {
																					if base.Ui32(v1069) < base.Ui32(int32(256)) {
																						v1081 = int32(1)
																					} else {
																						v1081 = int32(2)
																					}
																					v1082 = v1081
																				}
																			}
																			if v1047 == int32(0) {
																				v1124 = v1082 + int32(1)
																			} else {
																				v1086 = v1082 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																				v1088 = v1082
																				v1091 = v1068
																				for {
																					v1095 = int32(255)
																					v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																					v1103 = int32(1)
																					v1104 = v1091 + v1103
																					v1106 = v1088 - v1103
																					if v1106&v1095 != 0 {
																						v1088 = v1106
																						v1091 = v1104
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v1112 = v1104
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																				v1124 = v1112
																			}
																		}
																	} else {
																		v1058 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																		v1060 = int32(1)
																		v1062 = v1047 + v1060
																		v1064 = v46 + v1060
																		if base.Ui32(int32(127)) < base.Ui32(v1064) {
																			v1068 = v1060
																			v1069 = v1064
																			v1070 = v1062
																			if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																				v1082 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																					v1082 = int32(3)
																				} else {
																					if base.Ui32(v1069) < base.Ui32(int32(256)) {
																						v1081 = int32(1)
																					} else {
																						v1081 = int32(2)
																					}
																					v1082 = v1081
																				}
																			}
																			if v1047 == int32(0) {
																				v1124 = v1082 + int32(1)
																			} else {
																				v1086 = v1082 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																				v1088 = v1082
																				v1091 = v1068
																				for {
																					v1095 = int32(255)
																					v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																					v1103 = int32(1)
																					v1104 = v1091 + v1103
																					v1106 = v1088 - v1103
																					if v1106&v1095 != 0 {
																						v1088 = v1106
																						v1091 = v1104
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v1112 = v1104
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																				v1124 = v1112
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																			v1112 = v1060
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																			v1124 = v1112
																		}
																	}
																	if v46 != 0 {
																		base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
																	} else {
																	}
																	v1132 = int32(0)
																	v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
																	mBase = m.M
																	if v1136 < v1132 {
																		v1151 = int32(-1)
																	} else {
																		if l1 != 0 {
																			if v26 < v1136 {
																				v1151 = int32(-132)
																			} else {
																				v1142 = int32(0)
																				v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																				mBase = m.M
																				if v1144 < v1142 {
																					v1151 = int32(-1)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																					v1151 = int32(1)
																				}
																			}
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																			v1151 = int32(1)
																		}
																	}
																} else {
																	v832 = F_OidFromId(m, v47, int32(1), v19+int32(4))
																	mBase = m.M
																	if v832 != 0 {
																		v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																		if base.Ui32(v833) < base.Ui32(int32(128)) {
																			v892 = int32(1)
																		} else {
																			if base.Ui32(int32(16777215)) < base.Ui32(v833) {
																				v864 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v833) {
																					v864 = int32(3)
																				} else {
																					if base.Ui32(v833) < base.Ui32(int32(256)) {
																						v863 = int32(1)
																					} else {
																						v863 = int32(2)
																					}
																					v864 = v863
																				}
																			}
																			v892 = v864 + int32(1)
																		}
																		v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																		v899 = v892 + int32(1) + v51 + v898
																		v900 = v750 + v823
																		v901 = int32(0)
																		if v900 == v901 {
																			v906 = int32(1)
																			if base.Ui32(v899) < base.Ui32(int32(128)) {
																				v958 = v906
																			} else {
																				v917 = v906
																				v918 = v901
																				if base.Ui32(int32(16777215)) < base.Ui32(v899) {
																					v930 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v899) {
																						v930 = int32(3)
																					} else {
																						if base.Ui32(v899) < base.Ui32(int32(256)) {
																							v929 = int32(1)
																						} else {
																							v929 = int32(2)
																						}
																						v930 = v929
																					}
																				}
																				if v900 != 0 {
																					v932 = v930 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 1))) = uint8(v932)
																					v936 = v917
																					v937 = v930
																					for {
																						v940 = int32(255)
																						v946 = int32(base.Ui32(v899) >> (uint(v937&v940<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+v918)), 0, 1))) = uint8(v946)
																						v948 = int32(1)
																						v949 = v936 + v948
																						v951 = v937 - v948
																						if v951&v940 != 0 {
																							v936 = v949
																							v937 = v951
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v958 = v949
																				} else {
																					v958 = v930 + int32(1)
																				}
																			}
																		} else {
																			v909 = int32(48)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 1))) = uint8(v909)
																			v911 = int32(1)
																			v913 = v900 + v911
																			if base.Ui32(int32(127)) < base.Ui32(v899) {
																				v917 = v911
																				v918 = v913
																				if base.Ui32(int32(16777215)) < base.Ui32(v899) {
																					v930 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v899) {
																						v930 = int32(3)
																					} else {
																						if base.Ui32(v899) < base.Ui32(int32(256)) {
																							v929 = int32(1)
																						} else {
																							v929 = int32(2)
																						}
																						v930 = v929
																					}
																				}
																				if v900 != 0 {
																					v932 = v930 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 1))) = uint8(v932)
																					v936 = v917
																					v937 = v930
																					for {
																						v940 = int32(255)
																						v946 = int32(base.Ui32(v899) >> (uint(v937&v940<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+v918)), 0, 1))) = uint8(v946)
																						v948 = int32(1)
																						v949 = v936 + v948
																						v951 = v937 - v948
																						if v951&v940 != 0 {
																							v936 = v949
																							v937 = v951
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v958 = v949
																				} else {
																					v958 = v930 + int32(1)
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 0, 1))) = uint8(v899)
																				v958 = v911
																			}
																		}
																		v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																		v964 = v958 + int32(1) + v823
																		v965 = v750 + v964
																		v966 = int32(0)
																		if v965 == v966 {
																			v971 = int32(1)
																			if base.Ui32(v963) < base.Ui32(int32(128)) {
																				v1023 = v971
																			} else {
																				v982 = v971
																				v983 = v966
																				if base.Ui32(int32(16777215)) < base.Ui32(v963) {
																					v995 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v963) {
																						v995 = int32(3)
																					} else {
																						if base.Ui32(v963) < base.Ui32(int32(256)) {
																							v994 = int32(1)
																						} else {
																							v994 = int32(2)
																						}
																						v995 = v994
																					}
																				}
																				if v965 != 0 {
																					v997 = v995 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 1))) = uint8(v997)
																					v1001 = v982
																					v1002 = v995
																					for {
																						v1005 = int32(255)
																						v1011 = int32(base.Ui32(v963) >> (uint(v1002&v1005<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001+v983)), 0, 1))) = uint8(v1011)
																						v1013 = int32(1)
																						v1014 = v1001 + v1013
																						v1016 = v1002 - v1013
																						if v1016&v1005 != 0 {
																							v1001 = v1014
																							v1002 = v1016
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v1023 = v1014
																				} else {
																					v1023 = v995 + int32(1)
																				}
																			}
																		} else {
																			v974 = int32(6)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 1))) = uint8(v974)
																			v976 = int32(1)
																			v978 = v965 + v976
																			if base.Ui32(int32(127)) < base.Ui32(v963) {
																				v982 = v976
																				v983 = v978
																				if base.Ui32(int32(16777215)) < base.Ui32(v963) {
																					v995 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v963) {
																						v995 = int32(3)
																					} else {
																						if base.Ui32(v963) < base.Ui32(int32(256)) {
																							v994 = int32(1)
																						} else {
																							v994 = int32(2)
																						}
																						v995 = v994
																					}
																				}
																				if v965 != 0 {
																					v997 = v995 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 1))) = uint8(v997)
																					v1001 = v982
																					v1002 = v995
																					for {
																						v1005 = int32(255)
																						v1011 = int32(base.Ui32(v963) >> (uint(v1002&v1005<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001+v983)), 0, 1))) = uint8(v1011)
																						v1013 = int32(1)
																						v1014 = v1001 + v1013
																						v1016 = v1002 - v1013
																						if v1016&v1005 != 0 {
																							v1001 = v1014
																							v1002 = v1016
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v1023 = v1014
																				} else {
																					v1023 = v995 + int32(1)
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 1))) = uint8(v963)
																				v1023 = v976
																			}
																		}
																		v1028 = v1023 + int32(1) + v964
																		v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
																		if v1029 != 0 {
																			base.MemoryCopy(m, v750+v1028, v832, v1029)
																		} else {
																		}
																		v1032 = v1029 + v1028
																		if v51 != 0 {
																			base.MemoryCopy(m, v750+v1032, v48, v51)
																		} else {
																		}
																		v1046 = v1032 + v51
																		v1047 = v1046 + v750
																		v1048 = int32(0)
																		if v1047 == v1048 {
																			v1053 = int32(1)
																			v1055 = v46 + v1053
																			if base.Ui32(v1055) < base.Ui32(int32(128)) {
																				v1124 = v1053
																			} else {
																				v1068 = v1053
																				v1069 = v1055
																				v1070 = v1048
																				if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																					v1082 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																						v1082 = int32(3)
																					} else {
																						if base.Ui32(v1069) < base.Ui32(int32(256)) {
																							v1081 = int32(1)
																						} else {
																							v1081 = int32(2)
																						}
																						v1082 = v1081
																					}
																				}
																				if v1047 == int32(0) {
																					v1124 = v1082 + int32(1)
																				} else {
																					v1086 = v1082 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																					v1088 = v1082
																					v1091 = v1068
																					for {
																						v1095 = int32(255)
																						v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																						v1103 = int32(1)
																						v1104 = v1091 + v1103
																						v1106 = v1088 - v1103
																						if v1106&v1095 != 0 {
																							v1088 = v1106
																							v1091 = v1104
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v1112 = v1104
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																					v1124 = v1112
																				}
																			}
																		} else {
																			v1058 = int32(3)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))) = uint8(v1058)
																			v1060 = int32(1)
																			v1062 = v1047 + v1060
																			v1064 = v46 + v1060
																			if base.Ui32(int32(127)) < base.Ui32(v1064) {
																				v1068 = v1060
																				v1069 = v1064
																				v1070 = v1062
																				if base.Ui32(int32(16777215)) < base.Ui32(v1069) {
																					v1082 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v1069) {
																						v1082 = int32(3)
																					} else {
																						if base.Ui32(v1069) < base.Ui32(int32(256)) {
																							v1081 = int32(1)
																						} else {
																							v1081 = int32(2)
																						}
																						v1082 = v1081
																					}
																				}
																				if v1047 == int32(0) {
																					v1124 = v1082 + int32(1)
																				} else {
																					v1086 = v1082 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 1))) = uint8(v1086)
																					v1088 = v1082
																					v1091 = v1068
																					for {
																						v1095 = int32(255)
																						v1101 = int32(base.Ui32(v1069) >> (uint(v1088&v1095<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091+v1070)), 0, 1))) = uint8(v1101)
																						v1103 = int32(1)
																						v1104 = v1091 + v1103
																						v1106 = v1088 - v1103
																						if v1106&v1095 != 0 {
																							v1088 = v1106
																							v1091 = v1104
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v1112 = v1104
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																					v1124 = v1112
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1064)
																				v1112 = v1060
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047+v1112+int32(1))), 0, 1))) = uint8(v824)
																				v1124 = v1112
																			}
																		}
																		if v46 != 0 {
																			base.MemoryCopy(m, v1124+int32(2)+v1047, v49, v46)
																		} else {
																		}
																		v1132 = int32(0)
																		v1136 = F_wc_DerToPemEx(m, v750, v365, v1132, v1132, v1132, int32(5))
																		mBase = m.M
																		if v1136 < v1132 {
																			v1151 = int32(-1)
																		} else {
																			if l1 != 0 {
																				if v26 < v1136 {
																					v1151 = int32(-132)
																				} else {
																					v1142 = int32(0)
																					v1144 = F_wc_DerToPemEx(m, v750, v365, l1, v1136, v1142, int32(5))
																					mBase = m.M
																					if v1144 < v1142 {
																						v1151 = int32(-1)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																						v1151 = int32(1)
																					}
																				}
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1136
																				v1151 = int32(1)
																			}
																		}
																	} else {
																		v1151 = int32(-1)
																	}
																}
															}
															F_wolfSSL_Free(m, v750)
															mBase = m.M
															v1154 = m.ExcPending
															if v1154 != 0 {
																return int32(0)
															} else {
																v1162 = v1151
																v1167 = F___pthread_mutex_unlock(m, v29)
																mBase = m.M
																v1171 = v1162
																m.G0 = v19 + int32(16)
																return v1171
															}
														}
													}
												case 1:
													if l1 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
														v1162 = int32(1)
													} else {
														if v26 < v365 {
															v1162 = int32(-132)
														} else {
															v372 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v372
															if l1 == v372 {
																v379 = int32(1)
																if base.Ui32(v301) < base.Ui32(int32(128)) {
																	v431 = v379
																} else {
																	v390 = v379
																	v391 = v372
																	if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																		v403 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v301) {
																			v403 = int32(3)
																		} else {
																			if base.Ui32(v301) < base.Ui32(int32(256)) {
																				v402 = int32(1)
																			} else {
																				v402 = int32(2)
																			}
																			v403 = v402
																		}
																	}
																	if l1 != 0 {
																		v405 = v403 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v405)
																		v409 = v390
																		v410 = v403
																		for {
																			v413 = int32(255)
																			v419 = int32(base.Ui32(v301) >> (uint(v410&v413<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v391)), 0, 1))) = uint8(v419)
																			v421 = int32(1)
																			v422 = v409 + v421
																			v424 = v410 - v421
																			if v424&v413 != 0 {
																				v409 = v422
																				v410 = v424
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v431 = v422
																	} else {
																		v431 = v403 + int32(1)
																	}
																}
															} else {
																v382 = int32(48)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v382)
																v384 = int32(1)
																v386 = l1 + v384
																if base.Ui32(int32(127)) < base.Ui32(v301) {
																	v390 = v384
																	v391 = v386
																	if base.Ui32(int32(16777215)) < base.Ui32(v301) {
																		v403 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v301) {
																			v403 = int32(3)
																		} else {
																			if base.Ui32(v301) < base.Ui32(int32(256)) {
																				v402 = int32(1)
																			} else {
																				v402 = int32(2)
																			}
																			v403 = v402
																		}
																	}
																	if l1 != 0 {
																		v405 = v403 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v405)
																		v409 = v390
																		v410 = v403
																		for {
																			v413 = int32(255)
																			v419 = int32(base.Ui32(v301) >> (uint(v410&v413<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v391)), 0, 1))) = uint8(v419)
																			v421 = int32(1)
																			v422 = v409 + v421
																			v424 = v410 - v421
																			if v424&v413 != 0 {
																				v409 = v422
																				v410 = v424
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v431 = v422
																	} else {
																		v431 = v403 + int32(1)
																	}
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v301)
																	v431 = v384
																}
															}
															v435 = v431 + int32(1)
															if v45 != 0 {
																base.MemoryCopy(m, l1+v435, v50, v45)
															} else {
															}
															v438 = v435 + v45
															v439 = int32(0)
															if v48 == v439 {
																v656 = int32(0)
																v658 = F_SetAlgoIDImpl(m, v47, l1+v438, int32(1), v656, v656)
																mBase = m.M
																v663 = v658 + v438
																v664 = v663 + l1
																v665 = int32(0)
																if v664 == v665 {
																	v670 = int32(1)
																	v672 = v46 + v670
																	if base.Ui32(v672) < base.Ui32(int32(128)) {
																		v741 = v670
																	} else {
																		v685 = v670
																		v686 = v672
																		v687 = v665
																		if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																			v699 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v686) {
																				v699 = int32(3)
																			} else {
																				if base.Ui32(v686) < base.Ui32(int32(256)) {
																					v698 = int32(1)
																				} else {
																					v698 = int32(2)
																				}
																				v699 = v698
																			}
																		}
																		if v664 == int32(0) {
																			v741 = v699 + int32(1)
																		} else {
																			v703 = v699 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																			v705 = v699
																			v708 = v685
																			for {
																				v712 = int32(255)
																				v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																				v720 = int32(1)
																				v721 = v708 + v720
																				v723 = v705 - v720
																				if v723&v712 != 0 {
																					v705 = v723
																					v708 = v721
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v729 = v721
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	}
																} else {
																	v675 = int32(3)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																	v677 = int32(1)
																	v679 = v664 + v677
																	v681 = v46 + v677
																	if base.Ui32(int32(127)) < base.Ui32(v681) {
																		v685 = v677
																		v686 = v681
																		v687 = v679
																		if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																			v699 = int32(4)
																		} else {
																			if base.Ui32(int32(65535)) < base.Ui32(v686) {
																				v699 = int32(3)
																			} else {
																				if base.Ui32(v686) < base.Ui32(int32(256)) {
																					v698 = int32(1)
																				} else {
																					v698 = int32(2)
																				}
																				v699 = v698
																			}
																		}
																		if v664 == int32(0) {
																			v741 = v699 + int32(1)
																		} else {
																			v703 = v699 | int32(128)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																			v705 = v699
																			v708 = v685
																			for {
																				v712 = int32(255)
																				v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																				v720 = int32(1)
																				v721 = v708 + v720
																				v723 = v705 - v720
																				if v723&v712 != 0 {
																					v705 = v723
																					v708 = v721
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v729 = v721
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	} else {
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																		v729 = v677
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																		v741 = v729
																	}
																}
																if v46 == int32(0) {
																} else {
																	base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
																v1162 = int32(1)
															} else {
																if v51 == int32(0) {
																	v656 = int32(0)
																	v658 = F_SetAlgoIDImpl(m, v47, l1+v438, int32(1), v656, v656)
																	mBase = m.M
																	v663 = v658 + v438
																	v664 = v663 + l1
																	v665 = int32(0)
																	if v664 == v665 {
																		v670 = int32(1)
																		v672 = v46 + v670
																		if base.Ui32(v672) < base.Ui32(int32(128)) {
																			v741 = v670
																		} else {
																			v685 = v670
																			v686 = v672
																			v687 = v665
																			if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																				v699 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v686) {
																					v699 = int32(3)
																				} else {
																					if base.Ui32(v686) < base.Ui32(int32(256)) {
																						v698 = int32(1)
																					} else {
																						v698 = int32(2)
																					}
																					v699 = v698
																				}
																			}
																			if v664 == int32(0) {
																				v741 = v699 + int32(1)
																			} else {
																				v703 = v699 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																				v705 = v699
																				v708 = v685
																				for {
																					v712 = int32(255)
																					v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																					v720 = int32(1)
																					v721 = v708 + v720
																					v723 = v705 - v720
																					if v723&v712 != 0 {
																						v705 = v723
																						v708 = v721
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v729 = v721
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																				v741 = v729
																			}
																		}
																	} else {
																		v675 = int32(3)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																		v677 = int32(1)
																		v679 = v664 + v677
																		v681 = v46 + v677
																		if base.Ui32(int32(127)) < base.Ui32(v681) {
																			v685 = v677
																			v686 = v681
																			v687 = v679
																			if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																				v699 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v686) {
																					v699 = int32(3)
																				} else {
																					if base.Ui32(v686) < base.Ui32(int32(256)) {
																						v698 = int32(1)
																					} else {
																						v698 = int32(2)
																					}
																					v699 = v698
																				}
																			}
																			if v664 == int32(0) {
																				v741 = v699 + int32(1)
																			} else {
																				v703 = v699 | int32(128)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																				v705 = v699
																				v708 = v685
																				for {
																					v712 = int32(255)
																					v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																					v720 = int32(1)
																					v721 = v708 + v720
																					v723 = v705 - v720
																					if v723&v712 != 0 {
																						v705 = v723
																						v708 = v721
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v729 = v721
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																				v741 = v729
																			}
																		} else {
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																			v729 = v677
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																			v741 = v729
																		}
																	}
																	if v46 == int32(0) {
																	} else {
																		base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
																	v1162 = int32(1)
																} else {
																	v447 = F_OidFromId(m, v47, int32(1), v19+int32(8))
																	mBase = m.M
																	if v447 == int32(0) {
																		v1162 = int32(-1)
																	} else {
																		v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																		if base.Ui32(v451) < base.Ui32(int32(128)) {
																			v510 = int32(1)
																		} else {
																			if base.Ui32(int32(16777215)) < base.Ui32(v451) {
																				v482 = int32(4)
																			} else {
																				if base.Ui32(int32(65535)) < base.Ui32(v451) {
																					v482 = int32(3)
																				} else {
																					if base.Ui32(v451) < base.Ui32(int32(256)) {
																						v481 = int32(1)
																					} else {
																						v481 = int32(2)
																					}
																					v482 = v481
																				}
																			}
																			v510 = v482 + int32(1)
																		}
																		v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																		v517 = v510 + int32(1) + v51 + v516
																		v518 = l1 + v438
																		v519 = int32(0)
																		if v518 == v519 {
																			v524 = int32(1)
																			if base.Ui32(v517) < base.Ui32(int32(128)) {
																				v576 = v524
																			} else {
																				v535 = v524
																				v536 = v519
																				if base.Ui32(int32(16777215)) < base.Ui32(v517) {
																					v548 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v517) {
																						v548 = int32(3)
																					} else {
																						if base.Ui32(v517) < base.Ui32(int32(256)) {
																							v547 = int32(1)
																						} else {
																							v547 = int32(2)
																						}
																						v548 = v547
																					}
																				}
																				if v518 != 0 {
																					v550 = v548 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 1))) = uint8(v550)
																					v554 = v535
																					v555 = v548
																					for {
																						v558 = int32(255)
																						v564 = int32(base.Ui32(v517) >> (uint(v555&v558<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v536)), 0, 1))) = uint8(v564)
																						v566 = int32(1)
																						v567 = v554 + v566
																						v569 = v555 - v566
																						if v569&v558 != 0 {
																							v554 = v567
																							v555 = v569
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v576 = v567
																				} else {
																					v576 = v548 + int32(1)
																				}
																			}
																		} else {
																			v527 = int32(48)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))) = uint8(v527)
																			v529 = int32(1)
																			v531 = v518 + v529
																			if base.Ui32(int32(127)) < base.Ui32(v517) {
																				v535 = v529
																				v536 = v531
																				if base.Ui32(int32(16777215)) < base.Ui32(v517) {
																					v548 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v517) {
																						v548 = int32(3)
																					} else {
																						if base.Ui32(v517) < base.Ui32(int32(256)) {
																							v547 = int32(1)
																						} else {
																							v547 = int32(2)
																						}
																						v548 = v547
																					}
																				}
																				if v518 != 0 {
																					v550 = v548 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 1))) = uint8(v550)
																					v554 = v535
																					v555 = v548
																					for {
																						v558 = int32(255)
																						v564 = int32(base.Ui32(v517) >> (uint(v555&v558<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v536)), 0, 1))) = uint8(v564)
																						v566 = int32(1)
																						v567 = v554 + v566
																						v569 = v555 - v566
																						if v569&v558 != 0 {
																							v554 = v567
																							v555 = v569
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v576 = v567
																				} else {
																					v576 = v548 + int32(1)
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 1))) = uint8(v517)
																				v576 = v529
																			}
																		}
																		v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																		v582 = v576 + int32(1) + v438
																		v583 = l1 + v582
																		v584 = int32(0)
																		if v583 == v584 {
																			v589 = int32(1)
																			if base.Ui32(v581) < base.Ui32(int32(128)) {
																				v641 = v589
																			} else {
																				v600 = v589
																				v601 = v584
																				if base.Ui32(int32(16777215)) < base.Ui32(v581) {
																					v613 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v581) {
																						v613 = int32(3)
																					} else {
																						if base.Ui32(v581) < base.Ui32(int32(256)) {
																							v612 = int32(1)
																						} else {
																							v612 = int32(2)
																						}
																						v613 = v612
																					}
																				}
																				if v583 != 0 {
																					v615 = v613 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 1))) = uint8(v615)
																					v619 = v600
																					v620 = v613
																					for {
																						v623 = int32(255)
																						v629 = int32(base.Ui32(v581) >> (uint(v620&v623<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+v601)), 0, 1))) = uint8(v629)
																						v631 = int32(1)
																						v632 = v619 + v631
																						v634 = v620 - v631
																						if v634&v623 != 0 {
																							v619 = v632
																							v620 = v634
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v641 = v632
																				} else {
																					v641 = v613 + int32(1)
																				}
																			}
																		} else {
																			v592 = int32(6)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 1))) = uint8(v592)
																			v594 = int32(1)
																			v596 = v583 + v594
																			if base.Ui32(int32(127)) < base.Ui32(v581) {
																				v600 = v594
																				v601 = v596
																				if base.Ui32(int32(16777215)) < base.Ui32(v581) {
																					v613 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v581) {
																						v613 = int32(3)
																					} else {
																						if base.Ui32(v581) < base.Ui32(int32(256)) {
																							v612 = int32(1)
																						} else {
																							v612 = int32(2)
																						}
																						v613 = v612
																					}
																				}
																				if v583 != 0 {
																					v615 = v613 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 1))) = uint8(v615)
																					v619 = v600
																					v620 = v613
																					for {
																						v623 = int32(255)
																						v629 = int32(base.Ui32(v581) >> (uint(v620&v623<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+v601)), 0, 1))) = uint8(v629)
																						v631 = int32(1)
																						v632 = v619 + v631
																						v634 = v620 - v631
																						if v634&v623 != 0 {
																							v619 = v632
																							v620 = v634
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v641 = v632
																				} else {
																					v641 = v613 + int32(1)
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))) = uint8(v581)
																				v641 = v594
																			}
																		}
																		v646 = v641 + int32(1) + v582
																		v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
																		if v647 != 0 {
																			base.MemoryCopy(m, l1+v646, v447, v647)
																		} else {
																		}
																		v650 = v647 + v646
																		if v51 != 0 {
																			base.MemoryCopy(m, l1+v650, v48, v51)
																		} else {
																		}
																		v663 = v650 + v51
																		v664 = v663 + l1
																		v665 = int32(0)
																		if v664 == v665 {
																			v670 = int32(1)
																			v672 = v46 + v670
																			if base.Ui32(v672) < base.Ui32(int32(128)) {
																				v741 = v670
																			} else {
																				v685 = v670
																				v686 = v672
																				v687 = v665
																				if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																					v699 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v686) {
																						v699 = int32(3)
																					} else {
																						if base.Ui32(v686) < base.Ui32(int32(256)) {
																							v698 = int32(1)
																						} else {
																							v698 = int32(2)
																						}
																						v699 = v698
																					}
																				}
																				if v664 == int32(0) {
																					v741 = v699 + int32(1)
																				} else {
																					v703 = v699 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																					v705 = v699
																					v708 = v685
																					for {
																						v712 = int32(255)
																						v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																						v720 = int32(1)
																						v721 = v708 + v720
																						v723 = v705 - v720
																						if v723&v712 != 0 {
																							v705 = v723
																							v708 = v721
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v729 = v721
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																					v741 = v729
																				}
																			}
																		} else {
																			v675 = int32(3)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v675)
																			v677 = int32(1)
																			v679 = v664 + v677
																			v681 = v46 + v677
																			if base.Ui32(int32(127)) < base.Ui32(v681) {
																				v685 = v677
																				v686 = v681
																				v687 = v679
																				if base.Ui32(int32(16777215)) < base.Ui32(v686) {
																					v699 = int32(4)
																				} else {
																					if base.Ui32(int32(65535)) < base.Ui32(v686) {
																						v699 = int32(3)
																					} else {
																						if base.Ui32(v686) < base.Ui32(int32(256)) {
																							v698 = int32(1)
																						} else {
																							v698 = int32(2)
																						}
																						v699 = v698
																					}
																				}
																				if v664 == int32(0) {
																					v741 = v699 + int32(1)
																				} else {
																					v703 = v699 | int32(128)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))) = uint8(v703)
																					v705 = v699
																					v708 = v685
																					for {
																						v712 = int32(255)
																						v718 = int32(base.Ui32(v686) >> (uint(v705&v712<<(uint(int32(3))%32)-int32(8)) % 32))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v687)), 0, 1))) = uint8(v718)
																						v720 = int32(1)
																						v721 = v708 + v720
																						v723 = v705 - v720
																						if v723&v712 != 0 {
																							v705 = v723
																							v708 = v721
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v729 = v721
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																					v741 = v729
																				}
																			} else {
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))) = uint8(v681)
																				v729 = v677
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v729+int32(1))), 0, 1))) = uint8(v439)
																				v741 = v729
																			}
																		}
																		if v46 == int32(0) {
																		} else {
																			base.MemoryCopy(m, v741+int32(2)+v664, v49, v46)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v365
																		v1162 = int32(1)
																	}
																}
															}
														}
													}
													v1167 = F___pthread_mutex_unlock(m, v29)
													mBase = m.M
													v1171 = v1162
													m.G0 = v19 + int32(16)
													return v1171
												default:
													v1162 = v52
													v1167 = F___pthread_mutex_unlock(m, v29)
													mBase = m.M
													v1171 = v1162
													m.G0 = v19 + int32(16)
													return v1171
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

package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8ha_maria10drop_tableEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1488, 1))))
	if v11 != 0 {
		v12 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1546, 1))) = uint8(v12)
		base.Simd_p_fx801(m, v10, v7)
		v22 = F__ZN7handler8ha_closeEv(m, l0)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			v26 = F_maria_delete_table_files(m, l1, int32(1), int32(16))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v31 = F__ma_update_tmp_file_size(m, v7+int32(16), int64(0))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					v34 = F__ma_update_tmp_file_size(m, v7, int64(0))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						m.G0 = v7 + int32(32)
						return
					}
				}
			}
		}
	} else {
		v36 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1546, 1))) = uint8(v36)
		v38 = F__ZN7handler8ha_closeEv(m, l0)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return
		} else {
			v42 = F_maria_delete_table_files(m, l1, int32(1), int32(16))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return
			} else {
				m.G0 = v7 + int32(32)
				return
			}
		}
	}
}
func F__ZN8ha_maria10index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = l1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4)))
	if l1 == v5 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1192, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1188, 4))) = int32(929)
		v11 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1121, 1))) = uint8(v11)
	} else {
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	if v13 == int32(0) {
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))))
		if v16 == int32(0) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v20 = int32(930)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1200, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1196, 4))) = v20
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1188, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1121, 1))) = uint8(base.B2i32(v20|v23 != int32(0)))
		}
	}
	return int32(0)
}
func F__ZN8ha_maria12rnd_pos_timeEy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 float64
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v6 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8)))
	v7 = base.F64_convert_i64_u(l2)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_mul(v6, v7)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.F64_mul(v7, base.F64_convert_i32_u(int32(base.Ui32(v10+int32(4095))>>(uint(int32(12))%32))))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1240, 4)))
	if v18 == int32(0) {
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1480, 4)))
		if v22 == int32(3) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		}
	}
	return
}
func F__ZN8ha_maria22has_active_transactionEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v6<<(uint(int32(5))%32))), 7552, 4)))
		v13 = base.B2i32(v10 != int32(0))
	} else {
		v13 = int32(0)
	}
	return v13
}
func F__ZN8ha_maria5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1180, 4)))
	v7 = F__ZN7handler5cloneEPKcP11st_mem_root(m, l0, v6, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1240, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v13
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1240, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v17
		} else {
		}
		return v7
	}
}
func F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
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
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v169 int32
	_ = v169
	var v172 int64
	_ = v172
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v248 int64
	_ = v248
	var v254 int32
	_ = v254
	var v292 int32
	_ = v292
	var v340 int32
	_ = v340
	var v347 int64
	_ = v347
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v394 int64
	_ = v394
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v441 int64
	_ = v441
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v459 int64
	_ = v459
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int64
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v499 int64
	_ = v499
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v516 int64
	_ = v516
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int64
	_ = v529
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v598 int64
	_ = v598
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v678 int32
	_ = v678
	var v685 int32
	_ = v685
	var v714 int32
	_ = v714
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int64
	_ = v754
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int64
	_ = v758
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v780 int64
	_ = v780
	var v790 int32
	_ = v790
	var v794 int64
	_ = v794
	var v799 int32
	_ = v799
	var v801 int64
	_ = v801
	var v806 int32
	_ = v806
	var v815 int64
	_ = v815
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v829 int64
	_ = v829
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v878 int64
	_ = v878
	var v881 int32
	_ = v881
	var v882 int64
	_ = v882
	var v884 int64
	_ = v884
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v968 int64
	_ = v968
	var v972 int32
	_ = v972
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v1002 int32
	_ = v1002
	var v1007 int64
	_ = v1007
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1045 int32
	_ = v1045
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1122 int32
	_ = v1122
	var v1149 int32
	_ = v1149
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1180 int32
	_ = v1180
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1205 int64
	_ = v1205
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1223 int32
	_ = v1223
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1233 int64
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1236 int64
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1240 int64
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1284 int64
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1287, v1287__h uint64
	_, _ = v1287, v1287__h
	var v1290 int32
	_ = v1290
	var v1291, v1291__h uint64
	_, _ = v1291, v1291__h
	var v1294 int32
	_ = v1294
	var v1295, v1295__h uint64
	_, _ = v1295, v1295__h
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1306 int64
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1314 int32
	_ = v1314
	var v1317 int32
	_ = v1317
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1327 int32
	_ = v1327
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1343 int32
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1393 int64
	_ = v1393
	var v1394 int64
	_ = v1394
	var v1395 int64
	_ = v1395
	var v1396 int64
	_ = v1396
	var v1397 int64
	_ = v1397
	var v1400 int32
	_ = v1400
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1410 int64
	_ = v1410
	var v1413 int64
	_ = v1413
	var v1417 float32
	_ = v1417
	var v1418 float32
	_ = v1418
	var v1421 float32
	_ = v1421
	var v1423 float64
	_ = v1423
	var v1424 float64
	_ = v1424
	var v1427 float64
	_ = v1427
	var v1429 int64
	_ = v1429
	var v1430 int64
	_ = v1430
	var v1431 int64
	_ = v1431
	var v1432 int64
	_ = v1432
	var v1433 int64
	_ = v1433
	var v1436 int64
	_ = v1436
	var v1437 int64
	_ = v1437
	var v1441 int64
	_ = v1441
	var v1442 int64
	_ = v1442
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1456 int32
	_ = v1456
	var v1457 int32
	_ = v1457
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1467 int32
	_ = v1467
	var v1468 int32
	_ = v1468
	var v1478 int32
	_ = v1478
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1488 int32
	_ = v1488
	var v1504 int32
	_ = v1504
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1522 int64
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1528 int32
	_ = v1528
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1533 int64
	_ = v1533
	var v1535 int32
	_ = v1535
	var v1537 int32
	_ = v1537
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1554 int32
	_ = v1554
	var v1559 int32
	_ = v1559
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1589 int32
	_ = v1589
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1597 int32
	_ = v1597
	var v1598 int32
	_ = v1598
	var v1602 int32
	_ = v1602
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1616 int32
	_ = v1616
	var v1634 int32
	_ = v1634
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1655 int32
	_ = v1655
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1662 int32
	_ = v1662
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1671 int32
	_ = v1671
	var v1673 int32
	_ = v1673
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1692 int32
	_ = v1692
	var v1695 int32
	_ = v1695
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1701 int32
	_ = v1701
	var v1704 int32
	_ = v1704
	var v1705 int64
	_ = v1705
	var v1706 int64
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1710 int32
	_ = v1710
	var v1715 int32
	_ = v1715
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1730 int64
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1732 int32
	_ = v1732
	var v1733 int32
	_ = v1733
	var v1738 int64
	_ = v1738
	var v1739 int64
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1750 int32
	_ = v1750
	var v1758 int32
	_ = v1758
	var v1787 int32
	_ = v1787
	v5 = int32(0)
	v29 = m.G0
	v31 = v29 - int32(656)
	m.G0 = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 776, 4)))
	if v34 == int32(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v31 + int32(656)
	return v1787
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 360, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v39
	F__Z21sql_print_informationPKcz(m, int32(8580288), v31)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 4)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 992, 1))))
	if v53 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v1787 = int32(-2)
	goto L1
L7:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 168, 4)))
	if v70 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1543, 1))))
	if v56 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 8))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 72, 4))) = v63
	goto L10
L10:
	;
	goto L7
L11:
	;
	v99 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100861, 1))) = uint8(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100844, 4))) = int32(335577088)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100808, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(27405984)
	v110 = int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 376, 1))) = uint8(v110)
	v113 = v31 + int32(144)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1180, 4)))
	v115 = F___stpcpy(m, v113, v114)
	mBase = m.M
	goto L25
L12:
	;
	v96 = int32(8953159)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 172, 4)))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 184, 1))))
	if v75 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v74)), 0, 1))))
	if v79 == int32(0) {
		v96 = v70
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v83 = v69 + int32(168)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 176, 4)))
	if base.Ui32(v84) <= base.Ui32(v74) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L17
L19:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v96 = v95
	goto L11
L20:
	;
	v88 = F__ZN13Binary_string11realloc_rawEm(m, v83, v74+int32(1))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L5
	} else {
		goto L23
	}
L21:
	;
	v91 = v70
	goto L22
L22:
	;
	v93 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v74)), 0, 1))) = uint8(v93)
	goto L19
L23:
	;
	if v88 != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v91 = v90
	goto L22
L25:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1188, 4)))
	if v118 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F__ma_unmap_file(m, v116)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L5
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v121 != 0 {
		v135 = v99
		goto L36
	} else {
		goto L37
	}
L29:
	;
	goto L28
L30:
	;
	v1634 = F___pthread_mutex_unlock(m, v1616)
	mBase = m.M
	if l1 == int32(0) {
		goto L317
	} else {
		goto L318
	}
L31:
	;
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1577)), 0, 4)))
	v1579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 336, 4))) = v1579 | int32(6)
	v1583 = int32(1)
	v1584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584)), 1032, 4))) = v1585 | v1583
	v1589 = m.G1
	v1592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1589+int32(368))), 0, 4)))
	goto L314
L32:
	;
	if v598&int64(8388608) == int64(0) {
		v1149 = v584
		v1172 = int32(0)
		goto L121
	} else {
		goto L122
	}
L33:
	;
	v576 = int32(0)
	v582 = v576
	v584 = v576
	v598 = v48
	v607 = int32(1)
	goto L32
L34:
	;
	if l1 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L35:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 60, 4)))
	v542 = m.G1
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+int32(368))), 0, 4)))
	goto L113
L36:
	;
	if l3 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L37:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2812, 1))))
	if v122&int32(8) != 0 {
		v135 = v99
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 552, 4)))
	if v130 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v131 = int32(-1)
	goto L41
L40:
	;
	v131 = int32(1)
	goto L41
L41:
	;
	v132 = F_maria_lock_database(m, v125, v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L5
	} else {
		goto L42
	}
L42:
	;
	if v132 != 0 {
		goto L35
	} else {
		goto L43
	}
L43:
	;
	v135 = int32(0)
	goto L36
L44:
	;
	if v48&int64(64) != int64(0) {
		goto L56
	} else {
		goto L57
	}
L45:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1480, 4)))
	if v138 == int32(3) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2809, 1))))
	if v153&int32(128) == int32(0) {
		goto L44
	} else {
		goto L53
	}
L47:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 336, 1))))
	if v141&int32(64) != 0 {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 8)))
	if v146 != int64(0) {
		goto L46
	} else {
		goto L51
	}
L50:
	;
	goto L33
L51:
	;
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 192, 8)))
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8)))
	if v149 == v150 {
		goto L33
	} else {
		goto L52
	}
L52:
	;
	goto L46
L53:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 336, 1))))
	if v158&int32(80) == int32(0) {
		goto L33
	} else {
		goto L54
	}
L54:
	;
	goto L44
L55:
	;
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	v181 = int32(0)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4)))
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
	if v179 == int64(0) {
		v340 = v181
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 892, 4)))
	if base.Ui32(int32(63)) < base.Ui32(v169) {
		v179 = int64(-1)
		goto L55
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 8)))
	v179 = v177
	goto L55
L59:
	;
	v172 = int64(-1)
	v179 = v172<<(uint(base.I64_extend_i32_u(v169))%64) ^ v172
	goto L55
L60:
	;
	if l1 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L61:
	;
	if v340 == int32(0) {
		goto L60
	} else {
		goto L76
	}
L62:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 892, 4)))
	if v189 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v340 = v292
	goto L61
L64:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18545264, 0, 8)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1120, 4)))
	v199 = v189
	v200 = v192 + int32(72)
	goto L67
L65:
	;
	goto L66
L66:
	;
	v292 = int32(1)
	goto L63
L67:
	;
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200-int32(18))), 0, 2))))
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200-int32(28))), 0, 1))))
	switch v228 - int32(2) {
	case 0:
		v292 = v5
		goto L63
	default:
		goto L71
	case 2:
		goto L72
	}
L68:
	;
	goto L66
L69:
	;
	v254 = v199 - int32(1)
	if v254 != 0 {
		v199 = v254
		v200 = v200 + int32(116)
		goto L67
	} else {
		goto L75
	}
L70:
	;
	if base.Ui64(v191) < base.Ui64(v248*v184) {
		v292 = v5
		goto L63
	} else {
		goto L74
	}
L71:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200-int32(30))), 0, 1))))
	if v242&int32(40) == int32(0) {
		goto L69
	} else {
		goto L73
	}
L72:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 88, 4)))
	v248 = base.I64_extend_i32_u(v225 + v233*int32(31) - int32(254))
	goto L70
L73:
	;
	v248 = base.I64_extend_i32_u(v225)
	goto L70
L74:
	;
	goto L69
L75:
	;
	goto L68
L76:
	;
	if v48&int64(262144) == int64(0) {
		goto L60
	} else {
		goto L77
	}
L77:
	;
	v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8))) = v347 | int64(33554432)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545812, 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545832, 0, 4)))
	v355 = m.T0[v354].(func(*base.Module, int32, int32) int32)(m, l1, v352)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L5
	} else {
		goto L80
	}
L78:
	;
	if v453 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L79:
	;
	if l1 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L80:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	if base.Ui32(v357) < base.Ui32(int32(2)) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1480, 4)))
	if v360 == int32(3) {
		goto L79
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(int64(32))%64)))) + base.I32_popcnt(base.I32_wrap_i64(v179))
	v377 = F_my_snprintf(m, v31+int32(96), int32(40), int32(8501371), v31+int32(32))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L5
	} else {
		goto L83
	}
L83:
	;
	if l1 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 101588, 4))) = int32(1435)
	v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8))) = v394 | int64(524288)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 101592, 4))) = v399
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 32, 4)))
	v403 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 7189, 1))) = uint8(v403)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 4)))
	v411 = F_maria_repair_parallel(m, l2, v405, v113, int32(base.Ui32(v406)>>(uint(int32(15))%32))&v403)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L5
	} else {
		goto L88
	}
L85:
	;
	v386 = F__current_thd(m)
	mBase = m.M
	v387 = v386
	goto L87
L86:
	;
	v387 = l1
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 7168, 4))) = int32(0)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 7164, 4))) = v31 + int32(96)
	goto L84
L88:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 32, 4)))
	v415 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 7189, 1))) = uint8(v415)
	if l1 == v415 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v453 = v411
	goto L78
L90:
	;
	v423 = F__current_thd(m)
	mBase = m.M
	v424 = v423
	goto L92
L91:
	;
	v424 = l1
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 7168, 4))) = int32(0)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 7164, 4))) = int32(8632339)
	goto L89
L93:
	;
	v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8))) = v441 | int64(262144)
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v451 = F_maria_repair_by_sort(m, l2, v445, v113, int32(base.Ui32(base.I32_wrap_i64(v441))>>(uint(int32(15))%32))&int32(1))
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L5
	} else {
		goto L97
	}
L94:
	;
	v435 = F__current_thd(m)
	mBase = m.M
	v436 = v435
	goto L96
L95:
	;
	v436 = l1
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 7168, 4))) = int32(0)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 7164, 4))) = int32(8600947)
	goto L93
L97:
	;
	v453 = v451
	goto L78
L98:
	;
	v459 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8))) = v459&int64(1048576) | v180
	v464 = int32(1)
	v582 = v464
	v584 = v464
	v598 = v48 | int64(33554432)
	v607 = base.I32_wrap_i64(int64(base.Ui64(v180&int64(32768)) >> (uint(int64(15)) % 64)))
	goto L32
L99:
	;
	goto L100
L100:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 1184, 1))))
	if v472 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v499 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8))) = v499&int64(1048576) | v180
	goto L34
L102:
	;
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 376, 1))))
	if v475 == int32(64) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v478 = m.G1
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+int32(368))), 0, 4)))
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4))) = int32(121)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 36, 4)))
	v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 112, 8)))
	v488 = F_maria_rrnd(m, v484, v486, v487)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L5
	} else {
		goto L105
	}
L105:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 112, 4)))
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 376, 1))))
	F__Z18print_keydup_errorP5TABLEP6st_keym(m, v490, v491+v492*int32(120))
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L5
	} else {
		goto L106
	}
L106:
	;
	goto L101
L107:
	;
	v516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8))) = v516 & int64(4294180863)
	v520 = int32(1)
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v527 = F_maria_repair(m, l2, v521, v113, int32(base.Ui32(base.I32_wrap_i64(v516))>>(uint(int32(15))%32))&v520)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L5
	} else {
		goto L111
	}
L108:
	;
	v510 = F__current_thd(m)
	mBase = m.M
	v511 = v510
	goto L110
L109:
	;
	v511 = l1
	goto L110
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 7168, 4))) = int32(0)
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 7164, 4))) = int32(8649493)
	goto L107
L111:
	;
	v529 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8))) = v529&int64(1048576) | v180
	if v527 != 0 {
		goto L34
	} else {
		goto L112
	}
L112:
	;
	v582 = v181
	v584 = v520
	v598 = v48
	v607 = base.I32_wrap_i64(int64(base.Ui64(v180&int64(32768)) >> (uint(int64(15)) % 64)))
	goto L32
L113:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4))) = v546
	F__ma_check_print_error(m, l2, v541, v31+int32(48))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L5
	} else {
		goto L114
	}
L114:
	;
	v1787 = int32(-2)
	goto L1
L115:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 144, 8))) = int64(0)
	v572 = v52 + int32(1672)
	v573 = F___pthread_mutex_lock(m, v572)
	mBase = m.M
	v1554 = int32(1)
	v1559 = v572
	goto L31
L116:
	;
	v562 = F__current_thd(m)
	mBase = m.M
	v563 = v562
	goto L118
L117:
	;
	v563 = l1
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 7168, 4))) = int32(0)
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 7164, 4))) = int32(8621402)
	goto L115
L119:
	;
	if l1 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L120:
	;
	v1203 = v1201
	v1204 = v1202
	v1205 = v598
	goto L119
L121:
	;
	if v582|v1172 != 0 {
		v1201 = v1172
		v1202 = v1149
		goto L120
	} else {
		goto L199
	}
L122:
	;
	v613 = int32(0)
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 336, 1))))
	if v614&int32(32) == v613 {
		v1149 = v584
		v1172 = v613
		goto L121
	} else {
		goto L123
	}
L123:
	;
	if l1 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v634 = m.G0
	v636 = v634 - int32(3488)
	m.G0 = v636
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	v639 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1543, 1))))
	if v639 != 0 {
		goto L128
	} else {
		goto L129
	}
L125:
	;
	v625 = F__current_thd(m)
	mBase = m.M
	v626 = v625
	goto L127
L126:
	;
	v626 = l1
	goto L127
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 7168, 4))) = int32(0)
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 7164, 4))) = int32(8420297)
	goto L124
L128:
	;
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1529, 1))))
	if v642 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	v645 = int32(48)
	goto L130
L130:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 892, 4)))
	if v646 != 0 {
		goto L135
	} else {
		goto L136
	}
L131:
	;
	v643 = int32(48)
	goto L133
L132:
	;
	v643 = int32(32816)
	goto L133
L133:
	;
	v645 = v643
	goto L130
L134:
	;
	m.G0 = v636 + int32(3488)
	v1149 = int32(1)
	v1172 = v1122
	goto L121
L135:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1120, 4)))
	v658 = v646
	v659 = v647 + int32(44)
	goto L138
L136:
	;
	goto L137
L137:
	;
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2810, 1))))
	if v714&int32(64) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L138:
	;
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))))
	if v678 == int32(2) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	goto L137
L140:
	;
	v1122 = int32(0)
	goto L134
L141:
	;
	goto L142
L142:
	;
	v685 = v658 - int32(1)
	if v685 != 0 {
		v658 = v685
		v659 = v659 + int32(116)
		goto L138
	} else {
		goto L143
	}
L143:
	;
	goto L139
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 16, 4))) = v113
	F_printf(m, int32(8951842), v636+int32(16))
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L5
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v726 = F_protect_against_repair_crash(m, v632, l2, int32(0))
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L5
	} else {
		goto L148
	}
L147:
	;
	goto L146
L148:
	;
	if v726 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v1122 = int32(1)
	goto L134
L150:
	;
	goto L151
L151:
	;
	v730 = l2 + int32(100868)
	v734 = F_fn_format(m, v730, v113, int32(8953159), int32(8764775), int32(38))
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L5
	} else {
		goto L152
	}
L152:
	;
	v740 = F_fn_format(m, v730, v730, int32(8953159), int32(8757805), int32(6))
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L5
	} else {
		goto L153
	}
L153:
	;
	v742 = int32(0)
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100844, 4)))
	v745 = F_my_create(m, v740, v742, v743, v742)
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		goto L5
	} else {
		goto L154
	}
L154:
	;
	if v745 < int32(0) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4))) = v730
	F__ma_check_print_error(m, l2, int32(8909813), v636)
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L5
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1396, 4)))
	v754 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 784, 4))))
	v756 = F_maria_filecopy(m, l2, v745, v753, v754, int32(8580803))
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L5
	} else {
		goto L161
	}
L158:
	;
	v1122 = int32(-1)
	goto L134
L159:
	;
	v1110 = F_my_delete(m, v730, int32(16))
	mBase = m.M
	v1111 = m.ExcPending
	if v1111 != 0 {
		goto L5
	} else {
		goto L198
	}
L160:
	;
	v1079 = F_my_close(m, v745, int32(16))
	mBase = m.M
	v1080 = m.ExcPending
	if v1080 != 0 {
		goto L5
	} else {
		goto L197
	}
L161:
	;
	if v756 != 0 {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v758 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 600, 8))) = v758
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 892, 4)))
	if v760 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1120, 4)))
	v762 = int32(0)
	v772 = v762
	v773 = v762
	v774 = v761
	v780 = int64(0)
	v790 = v760
	goto L166
L164:
	;
	goto L165
L165:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1196, 4)))
	v864 = int32(0)
	v866 = F_flush_pagecache_blocks_with_filter(m, v860, v638+int32(1388), int32(2), v864, v864)
	mBase = m.M
	v867 = m.ExcPending
	if v867 != 0 {
		goto L5
	} else {
		goto L177
	}
L166:
	;
	v794 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 288, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v794)>>(uint(v780)%64))&int64(1)) != 0 {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	goto L165
L168:
	;
	v829 = v780 + int64(1)
	if base.Ui64(v829) < base.Ui64(base.I64_extend_i32_u(v821)) {
		v772 = v772 + int32(1)
		v773 = v773 + int32(8)
		v774 = v774 + int32(116)
		v780 = v829
		v790 = v821
		goto L166
	} else {
		goto L176
	}
L169:
	;
	v815 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 600, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+int32(416)+v773)), 0, 8))) = v815
	v817 = F_sort_one_index_2(m, l2, v632, v774, v801, v745)
	mBase = m.M
	v818 = m.ExcPending
	if v818 != 0 {
		goto L5
	} else {
		goto L174
	}
L170:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 260, 4)))
	v801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799+v773)), 0, 8)))
	if v801 != int64(-1) {
		goto L169
	} else {
		goto L173
	}
L171:
	;
	v806 = v772
	goto L172
L172:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+int32(416)+v806<<(uint(int32(3))%32))), 0, 8))) = int64(-1)
	v821 = v790
	goto L168
L173:
	;
	v806 = base.I32_wrap_i64(v780)
	goto L172
L174:
	;
	if v817 != 0 {
		goto L160
	} else {
		goto L175
	}
L175:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 892, 4)))
	v821 = v819
	goto L168
L176:
	;
	goto L167
L177:
	;
	v871 = m.G0
	v873 = v871 - int32(16)
	m.G0 = v873
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 8, 8))) = int64(0)
	v878 = int64(1000000000)
	v881 = F___wasi_clock_time_get(m, int32(0), v878, v873+int32(8))
	mBase = m.M
	v882 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 8, 8)))
	v884 = base.I64_div_u_s(v882, v878)
	goto L180
L178:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 296, 4))) = uint32(v884)
	base.MemoryCopy(m, v636+int32(24), v638, int32(392))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 1084, 4)))
	v895 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1460, 4))) = v895
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1456, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1456, 4))) = v895
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1452, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1452, 4))) = v895
	v904 = F__ma_writeinfo(m, v632, int32(1))
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L5
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	m.G0 = v873 + int32(16)
	goto L178
L182:
	;
	v907 = v638 + int32(1672)
	v908 = F___pthread_mutex_lock(m, v907)
	mBase = m.M
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1396, 4)))
	v911 = F_my_close(m, v909, int32(16))
	mBase = m.M
	v912 = m.ExcPending
	if v912 != 0 {
		goto L5
	} else {
		goto L183
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1396, 4))) = int32(-1)
	v915 = F___pthread_mutex_unlock(m, v907)
	mBase = m.M
	v917 = F_my_close(m, v745, int32(16))
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L5
	} else {
		goto L184
	}
L184:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1172, 4)))
	v925 = F_fn_format(m, v636+int32(2976), v921, int32(8953159), int32(8764775), int32(38))
	mBase = m.M
	v926 = m.ExcPending
	if v926 != 0 {
		goto L5
	} else {
		goto L185
	}
L185:
	;
	v928 = v636 + int32(2976)
	v936 = F_fn_format(m, v636+int32(2464), v928, int32(8953159), int32(8757805), int32(6))
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L5
	} else {
		goto L186
	}
L186:
	;
	v939 = F_my_redel(m, v928, v936, int64(0), v645)
	mBase = m.M
	v940 = m.ExcPending
	if v940 != 0 {
		goto L5
	} else {
		goto L187
	}
L187:
	;
	if v939 != 0 {
		goto L159
	} else {
		goto L188
	}
L188:
	;
	v942 = v638 + int32(1672)
	v943 = F___pthread_mutex_lock(m, v942)
	mBase = m.M
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1156, 4)))
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1436, 4)))
	v949 = F_my_open(m, v944, v945|int32(1090519040), int32(528))
	mBase = m.M
	v950 = m.ExcPending
	if v950 != 0 {
		goto L5
	} else {
		goto L189
	}
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1396, 4))) = v949
	v952 = F___pthread_mutex_unlock(m, v942)
	mBase = m.M
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1396, 4)))
	if int32(base.Ui32(v953)>>(uint(int32(31))%32)) != 0 {
		goto L159
	} else {
		goto L190
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 1084, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 1084, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1460, 4))) = v897 + v900
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1452, 4))) = v900
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 1456, 4))) = v897
	base.MemoryCopy(m, v638, v636+int32(24), int32(392))
	v968 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 600, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 56, 8))) = v968
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 1032, 4))) = int32(1025)
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 892, 4)))
	if v972 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v982 = int32(0)
	v983 = int32(0)
	goto L194
L192:
	;
	goto L193
L193:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 264, 8))) = int64(-1)
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 336, 4))) = v1045 & int32(-33)
	v1122 = int32(0)
	goto L134
L194:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 260, 4)))
	v1007 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+int32(416)+v983)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002+v983)), 0, 8))) = v1007
	v1012 = v982 + int32(1)
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 892, 4)))
	if base.Ui32(v1012) < base.Ui32(v1013) {
		v982 = v1012
		v983 = v983 + int32(8)
		goto L194
	} else {
		goto L196
	}
L195:
	;
	goto L193
L196:
	;
	goto L195
L197:
	;
	goto L159
L198:
	;
	v1122 = int32(-1)
	goto L134
L199:
	;
	v1174 = int32(0)
	if v598&int64(33554432) == int64(0) {
		v1201 = v1174
		v1202 = v1149
		goto L120
	} else {
		goto L200
	}
L200:
	;
	v1180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 336, 1))))
	if v1180&int32(8) == int32(0) {
		v1203 = v1174
		v1204 = v1149
		v1205 = int64(0)
		goto L119
	} else {
		goto L201
	}
L201:
	;
	if l1 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1199 = F_maria_chk_key(m, l2, v1198)
	mBase = m.M
	v1200 = m.ExcPending
	if v1200 != 0 {
		goto L5
	} else {
		goto L206
	}
L203:
	;
	v1191 = F__current_thd(m)
	mBase = m.M
	v1192 = v1191
	goto L205
L204:
	;
	v1192 = l1
	goto L205
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 7168, 4))) = int32(0)
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 7164, 4))) = int32(8599551)
	goto L202
L206:
	;
	v1201 = v1199
	v1202 = int32(1)
	goto L120
L207:
	;
	v1218 = int32(0)
	if v607|base.B2i32(v1203 != v1218) == v1218 {
		goto L212
	} else {
		goto L213
	}
L208:
	;
	v1212 = F__current_thd(m)
	mBase = m.M
	v1213 = v1212
	goto L210
L209:
	;
	v1213 = l1
	goto L210
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 7168, 4))) = int32(0)
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 7164, 4))) = int32(8621402)
	goto L207
L211:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 336, 4)))
	if v1255&int32(1) == int32(0) {
		goto L224
	} else {
		goto L225
	}
L212:
	;
	v1223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2812, 1))))
	if v1223&int32(4) == int32(0) {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	goto L214
L214:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1248)), 144, 8))) = int64(0)
	v1252 = v52 + int32(1672)
	v1253 = F___pthread_mutex_lock(m, v1252)
	mBase = m.M
	if v1203 != 0 {
		v1554 = v1204
		v1559 = v1252
		goto L31
	} else {
		goto L222
	}
L215:
	;
	v1230 = int32(19001208)
	v1231 = F___pthread_mutex_lock(m, v1230)
	mBase = m.M
	v1233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001080, 0, 8)))
	v1235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19000660, 0, 4)))
	v1236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 64, 8)))
	v1238 = F___pthread_mutex_unlock(m, v1230)
	mBase = m.M
	if base.Ui64(v1236) < base.Ui64(v1233) {
		goto L219
	} else {
		goto L220
	}
L216:
	;
	goto L217
L217:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 144, 8))) = int64(0)
	v1246 = v52 + int32(1672)
	v1247 = F___pthread_mutex_lock(m, v1246)
	mBase = m.M
	v1254 = v1246
	goto L211
L218:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 224, 8))) = v1240
	goto L217
L219:
	;
	v1240 = v1236
	goto L221
L220:
	;
	v1240 = v1233
	goto L221
L221:
	;
	goto L218
L222:
	;
	v1254 = v1252
	goto L211
L223:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279)), 16, 4)))
	v1282 = v52 + int32(24)
	if v1280 != v1282 {
		goto L228
	} else {
		goto L229
	}
L224:
	;
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 0, 4)))
	v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 336, 1))))
	if v1262&int32(2) == int32(0) {
		v1279 = v1260
		goto L223
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1204, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 336, 4))) = v1255 & int32(-3592)
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 1032, 4))) = v1274 | int32(1025)
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1279 = v1278
	goto L223
L227:
	;
	goto L226
L228:
	;
	v1284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 48, 8))) = v1284
	v1286 = int32(32)
	v1290 = int32(16)
	v1294 = int32(0)
	base.Simd_p_fx38(m, v1282, v1280)
	goto L230
L229:
	;
	goto L230
L230:
	;
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 896, 4)))
	if v1298 != 0 {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1300 = m.G0
	v1302 = v1300 + int32(-64)
	m.G0 = v1302
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 0, 4)))
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 896, 4)))
	if v1305 != 0 {
		goto L236
	} else {
		goto L237
	}
L232:
	;
	goto L233
L233:
	;
	if v1204 != 0 {
		goto L303
	} else {
		goto L304
	}
L234:
	;
	m.G0 = v1302 - int32(-64)
	goto L233
L235:
	;
	v1322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2810, 1))))
	if v1322&int32(66) == int32(0) {
		goto L242
	} else {
		goto L243
	}
L236:
	;
	v1306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 288, 8)))
	v1307 = int32(1)
	if base.I32_wrap_i64(int64(base.Ui64(v1306)>>(uint(base.I64_extend_i32_u(v1305-v1307))%64)))&v1307 != 0 {
		goto L235
	} else {
		goto L239
	}
L237:
	;
	goto L238
L238:
	;
	v1314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2811, 1))))
	if v1314&int32(32) != 0 {
		goto L234
	} else {
		goto L240
	}
L239:
	;
	goto L238
L240:
	;
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 0, 4))) = v1317
	F__ma_check_print_info(m, l2, int32(8416324), v1302)
	mBase = m.M
	v1321 = m.ExcPending
	if v1321 != 0 {
		goto L5
	} else {
		goto L241
	}
L241:
	;
	goto L234
L242:
	;
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 48, 4))) = v1327
	F_printf(m, int32(8936128), v1300+int32(-16))
	mBase = m.M
	v1333 = m.ExcPending
	if v1333 != 0 {
		goto L5
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 948, 4)))
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 101628, 4)))
	v1336 = F_my_malloc(m, v1334, v1335)
	mBase = m.M
	v1337 = m.ExcPending
	if v1337 != 0 {
		goto L5
	} else {
		goto L246
	}
L245:
	;
	goto L244
L246:
	;
	if v1336 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	F__ma_check_print_error(m, l2, int32(8661325), int32(0))
	mBase = m.M
	v1343 = m.ExcPending
	if v1343 != 0 {
		goto L5
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	v1346 = F_maria_extra(m, v1299, int32(7), int32(0))
	mBase = m.M
	v1347 = m.ExcPending
	if v1347 != 0 {
		goto L5
	} else {
		goto L251
	}
L250:
	;
	goto L234
L251:
	;
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 896, 4)))
	v1351 = F_maria_rlast(m, v1299, v1336, v1348-int32(1))
	mBase = m.M
	v1352 = m.ExcPending
	if v1352 != 0 {
		goto L5
	} else {
		goto L253
	}
L252:
	;
	v1449 = F_maria_extra(m, v1299, int32(8), int32(0))
	mBase = m.M
	v1450 = m.ExcPending
	if v1450 != 0 {
		goto L5
	} else {
		goto L292
	}
L253:
	;
	if v1351 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v1353 = m.G1
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353+int32(368))), 0, 4)))
	goto L257
L255:
	;
	goto L256
L256:
	;
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 1120, 4)))
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 896, 4)))
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377+v1378*int32(116)-int32(44))), 0, 4)))
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1384)), 4, 4)))
	v1386 = v1336 + v1385
	v1387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1384)), 20, 1))))
	switch v1387 - int32(2) {
	case 0:
		goto L279
	case 1:
		goto L278
	case 2:
		goto L276
	case 3:
		goto L272
	case 4:
		goto L271
	default:
		v1437 = int64(0)
		goto L266
	case 6:
		goto L277
	case 7:
		goto L275
	case 8:
		goto L270
	case 9:
		goto L269
	case 10:
		goto L274
	case 11:
		goto L273
	case 12:
		goto L268
	}
L257:
	;
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 0, 4)))
	if v1357 != int32(137) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v1362 = F_maria_extra(m, v1299, int32(8), int32(0))
	mBase = m.M
	v1363 = m.ExcPending
	if v1363 != 0 {
		goto L5
	} else {
		goto L261
	}
L259:
	;
	goto L260
L260:
	;
	goto L252
L261:
	;
	F_my_free(m, v1336)
	mBase = m.M
	v1365 = m.ExcPending
	if v1365 != 0 {
		goto L5
	} else {
		goto L262
	}
L262:
	;
	v1366 = m.G1
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366+int32(368))), 0, 4)))
	goto L263
L263:
	;
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 32, 4))) = v1370
	F__ma_check_print_error(m, l2, int32(8660872), v1300+int32(-32))
	mBase = m.M
	v1376 = m.ExcPending
	if v1376 != 0 {
		goto L5
	} else {
		goto L264
	}
L264:
	;
	goto L234
L265:
	;
	v1442 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 216, 8)))
	if base.Ui64(v1442) < base.Ui64(v1441) {
		goto L289
	} else {
		goto L290
	}
L266:
	;
	v1441 = v1437
	goto L265
L267:
	;
	v1433 = int64(0)
	if v1433 < v1432 {
		goto L286
	} else {
		goto L287
	}
L268:
	;
	v1431 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 1))))
	v1432 = v1431
	goto L267
L269:
	;
	v1430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 8)))
	v1441 = v1430
	goto L265
L270:
	;
	v1429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 8)))
	v1432 = v1429
	goto L267
L271:
	;
	v1423 = float64(0)
	v1424 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 8)))
	if base.F64_le(v1424, v1423) != 0 {
		goto L283
	} else {
		goto L284
	}
L272:
	;
	v1417 = float32(0)
	v1418 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 4)))
	if base.F32_le(v1418, v1417) != 0 {
		goto L280
	} else {
		goto L281
	}
L273:
	;
	v1410 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 2))))
	v1413 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386+int32(2))), 0, 1))))
	v1441 = v1410 | v1413<<(uint(int64(16))%64)
	goto L265
L274:
	;
	v1400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386+int32(2))), 0, 1))))
	v1403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 2))))
	v1404 = int32(8)
	v1432 = base.I64_extend_i32_s((v1400<<(uint(int32(24))%32) | v1403<<(uint(v1404)%32)) >> (uint(v1404) % 32))
	goto L267
L275:
	;
	v1397 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 4))))
	v1441 = v1397
	goto L265
L276:
	;
	v1396 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 4))))
	v1432 = v1396
	goto L267
L277:
	;
	v1395 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 2))))
	v1441 = v1395
	goto L265
L278:
	;
	v1394 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 2))))
	v1432 = v1394
	goto L267
L279:
	;
	v1393 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 1))))
	v1441 = v1393
	goto L265
L280:
	;
	v1421 = v1417
	goto L282
L281:
	;
	v1421 = v1418
	goto L282
L282:
	;
	v1441 = base.I64_trunc_sat_f32_u(v1421)
	goto L265
L283:
	;
	v1427 = v1423
	goto L285
L284:
	;
	v1427 = v1424
	goto L285
L285:
	;
	v1441 = base.I64_trunc_sat_f64_u(v1427)
	goto L265
L286:
	;
	v1436 = v1432
	goto L288
L287:
	;
	v1436 = v1433
	goto L288
L288:
	;
	v1437 = v1436
	goto L266
L289:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 216, 8))) = v1441
	goto L291
L290:
	;
	goto L291
L291:
	;
	goto L252
L292:
	;
	F_my_free(m, v1336)
	mBase = m.M
	v1452 = m.ExcPending
	if v1452 != 0 {
		goto L5
	} else {
		goto L293
	}
L293:
	;
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 0, 4)))
	v1454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1537, 1))))
	if v1454 != 0 {
		goto L234
	} else {
		goto L294
	}
L294:
	;
	v1456 = F__ma_state_info_write(m, v1453, int32(3))
	mBase = m.M
	v1457 = m.ExcPending
	if v1457 != 0 {
		goto L5
	} else {
		goto L295
	}
L295:
	;
	if v1456 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1460, 4))) = int32(0)
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1456, 4)))
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1452, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1452, 8))) = int64(0)
	v1467 = F__ma_writeinfo(m, v1299, int32(2))
	mBase = m.M
	v1468 = m.ExcPending
	if v1468 != 0 {
		goto L5
	} else {
		goto L299
	}
L297:
	;
	goto L298
L298:
	;
	v1478 = m.G1
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1478+int32(368))), 0, 4)))
	goto L301
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1460, 4))) = v1462 + v1463
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1452, 4))) = v1463
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 1456, 4))) = v1462
	if v1467 == int32(0) {
		goto L234
	} else {
		goto L300
	}
L300:
	;
	goto L298
L301:
	;
	v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1481)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 16, 4))) = v1482
	F__ma_check_print_error(m, l2, int32(8638623), v1300+int32(-48))
	mBase = m.M
	v1488 = m.ExcPending
	if v1488 != 0 {
		goto L5
	} else {
		goto L302
	}
L302:
	;
	goto L234
L303:
	;
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1512 = F_maria_update_state_info(m, l2, v1504, int32(base.Ui32(base.I32_wrap_i64(v1205))>>(uint(int32(24))%32))&int32(2)|int32(17))
	mBase = m.M
	v1513 = m.ExcPending
	if v1513 != 0 {
		goto L5
	} else {
		goto L306
	}
L304:
	;
	v1514 = int32(0)
	goto L305
L305:
	;
	v1515 = F__ma_set_uuid(m, v52)
	mBase = m.M
	v1516 = m.ExcPending
	if v1516 != 0 {
		goto L5
	} else {
		goto L307
	}
L306:
	;
	v1514 = v1512
	goto L305
L307:
	;
	v1518 = F__ZN8ha_maria4infoEj(m, l0, int32(30))
	mBase = m.M
	v1519 = m.ExcPending
	if v1519 != 0 {
		goto L5
	} else {
		goto L308
	}
L308:
	;
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 16, 4)))
	v1522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 0, 8)))
	if v51 == v1522 {
		v1610 = v1514
		v1611 = v1204
		v1616 = v1254
		goto L30
	} else {
		goto L309
	}
L309:
	;
	v1524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2811, 1))))
	if v1524&int32(32) != 0 {
		v1610 = v1514
		v1611 = v1204
		v1616 = v1254
		goto L30
	} else {
		goto L310
	}
L310:
	;
	v1528 = v31 + int32(96)
	v1530 = F_longlong10_to_str(m, v51, v1528, int32(-10))
	mBase = m.M
	goto L311
L311:
	;
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 16, 4)))
	v1533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 0, 8)))
	v1535 = v31 - int32(-64)
	v1537 = F_longlong10_to_str(m, v1533, v1535, int32(-10))
	mBase = m.M
	goto L312
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v1535
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = v1528
	F__ma_check_print_warning(m, l2, int32(8508752), v31+int32(16))
	mBase = m.M
	v1544 = m.ExcPending
	if v1544 != 0 {
		goto L5
	} else {
		goto L313
	}
L313:
	;
	v1545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v1546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545)), 556, 4)))
	v1610 = base.B2i32(v1546 == int32(5))
	v1611 = v1204
	v1616 = v1254
	goto L30
L314:
	;
	v1593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593)), 0, 4)))
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 1204, 4))) = v1595
	v1597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1597)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1597)), 1032, 4))) = v1598 | int32(1025)
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1604 = F_maria_update_state_info(m, l2, v1602, int32(0))
	mBase = m.M
	v1605 = m.ExcPending
	if v1605 != 0 {
		goto L5
	} else {
		goto L315
	}
L315:
	;
	v1610 = v1583
	v1611 = v1554
	v1616 = v1559
	goto L30
L316:
	;
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
	if v1646 == v1647 {
		goto L321
	} else {
		goto L322
	}
L317:
	;
	v1640 = F__current_thd(m)
	mBase = m.M
	v1641 = v1640
	goto L319
L318:
	;
	v1641 = l1
	goto L319
L319:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1641)), 7168, 4))) = int32(0)
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1641)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1641)), 7164, 4))) = v47
	goto L316
L320:
	;
	if v135 == int32(0) {
		goto L324
	} else {
		goto L325
	}
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
	goto L323
L322:
	;
	goto L323
L323:
	;
	goto L320
L324:
	;
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1657 = F_maria_lock_database(m, v1655, int32(2))
	mBase = m.M
	v1658 = m.ExcPending
	if v1658 != 0 {
		goto L5
	} else {
		goto L327
	}
L325:
	;
	goto L326
L326:
	;
	if v49 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L327:
	;
	goto L326
L328:
	;
	if v1610 != 0 {
		goto L334
	} else {
		goto L335
	}
L329:
	;
	v1661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1661)), 4, 4)))
	if v49 == v1662 {
		goto L328
	} else {
		goto L330
	}
L330:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1661)), 4, 4))) = v49
	v1666 = v49 + int32(40)
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 4)))
	if v1667 != 0 {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 12, 4))) = v1661 + int32(8)
	v1671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 0, 4)))
	v1673 = v1671
	goto L333
L332:
	;
	v1673 = int32(0)
	goto L333
L333:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1661)), 12, 4))) = v1666
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1661)), 8, 4))) = v1673
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1666)), 0, 4))) = v1661
	goto L328
L334:
	;
	v1682 = int32(-2)
	goto L336
L335:
	;
	v1682 = int32(1)
	goto L336
L336:
	;
	v1683 = int32(0)
	if v1611&base.B2i32(v1610 == v1683) == v1683 {
		v1787 = v1682
		goto L1
	} else {
		goto L337
	}
L337:
	;
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1689 = int32(0)
	v1690 = m.G0
	v1692 = v1690 - int32(80)
	m.G0 = v1692
	v1695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v1695 != int32(1) {
		v1750 = v1689
		goto L338
	} else {
		goto L339
	}
L338:
	;
	m.G0 = v1692 + int32(80)
	if v1750 != 0 {
		goto L353
	} else {
		goto L354
	}
L339:
	;
	v1699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001370, 0, 1))))
	if v1699 != 0 {
		v1750 = v1689
		goto L338
	} else {
		goto L340
	}
L340:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 0, 4)))
	v1701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 992, 1))))
	if v1701 == int32(0) {
		v1750 = v1689
		goto L338
	} else {
		goto L341
	}
L341:
	;
	v1704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 1543, 1))))
	v1705 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2800, 8)))
	v1706 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2808, 8)))
	v1707 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 1543, 1))) = uint8(v1707)
	v1710 = int32(18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 68, 4))) = v1710
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 18, 8))) = v1706
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 26, 8))) = v1705
	v1715 = v1692 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 64, 4))) = v1715
	v1728 = F_translog_write_record(m, v1692+int32(8), int32(34), int32(27396200), v1688, v1710, int32(3), v1692+int32(48), v1715, int32(0))
	mBase = m.M
	v1729 = m.ExcPending
	if v1729 != 0 {
		goto L5
	} else {
		goto L342
	}
L342:
	;
	if v1728 != 0 {
		v1750 = v1707
		goto L338
	} else {
		goto L343
	}
L343:
	;
	v1730 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 8, 8)))
	v1731 = F_translog_flush(m, v1730)
	mBase = m.M
	v1732 = m.ExcPending
	if v1732 != 0 {
		goto L5
	} else {
		goto L344
	}
L344:
	;
	if v1731 != 0 {
		v1750 = v1707
		goto L338
	} else {
		goto L345
	}
L345:
	;
	v1733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2812, 1))))
	if v1733&int32(4) == int32(0) {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	v1738 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 8, 8)))
	v1739 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 224, 8)))
	v1740 = int32(0)
	v1742 = F__ma_update_state_lsns(m, v1700, v1738, v1739, v1740, v1740)
	mBase = m.M
	v1743 = m.ExcPending
	if v1743 != 0 {
		goto L5
	} else {
		goto L349
	}
L347:
	;
	goto L348
L348:
	;
	v1744 = F__ma_sync_table_files(m, v1688)
	mBase = m.M
	v1745 = m.ExcPending
	if v1745 != 0 {
		goto L5
	} else {
		goto L351
	}
L349:
	;
	if v1742 != 0 {
		v1750 = v1707
		goto L338
	} else {
		goto L350
	}
L350:
	;
	goto L348
L351:
	;
	if v1744 != 0 {
		v1750 = v1707
		goto L338
	} else {
		goto L352
	}
L352:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1700)), 1543, 1))) = uint8(v1704)
	v1750 = int32(0)
	goto L338
L353:
	;
	v1758 = int32(-2)
	goto L355
L354:
	;
	v1758 = int32(0)
	goto L355
L355:
	;
	v1787 = v1758
	goto L1
}
func F__ZN8ha_maria8positionEPKh(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v30 int32
	_ = v30
	var v45 int32
	_ = v45
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v145 int32
	_ = v145
	var v149 int64
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(112))), 0, 8)))
	switch v4 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v8)
	case 1:
		v160 = base.I32_wrap_i64(v8)
		v161 = int32(8)
		v167 = v160<<(uint(v161)%32) | int32(base.Ui32(v160&int32(65280))>>(uint(v161)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v167)
	case 2:
		v149 = int64(base.Ui64(v8) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v149)
		v151 = base.I32_wrap_i64(v8)
		v152 = int32(8)
		v158 = v151<<(uint(v152)%32) | int32(base.Ui32(v151&int32(65280))>>(uint(v152)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1, 2))) = uint16(v158)
	case 3:
		v131 = base.I32_wrap_i64(v8)
		v145 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v131) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v131)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v131)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v131)
		base.Simd_p_v128_store32_lane(m, v3, v145, v145, __sv1, __sv1__h)
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v8)
		v115 = base.I32_wrap_i64(v8)
		v128 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v8) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v115)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v115)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v115)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v128, v128, __sv5, __sv5__h)
	case 5:
		v81 = base.I32_wrap_i64(v8)
		v82 = int32(8)
		v88 = v81<<(uint(v82)%32) | int32(base.Ui32(v81&int32(65280))>>(uint(v82)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 2))) = uint16(v88)
		v107 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v8) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v81)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v81)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v107, v107, __sv9, __sv9__h)
	case 6:
		v49 = int64(base.Ui64(v8) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v49)
		v51 = base.I32_wrap_i64(v8)
		v52 = int32(8)
		v58 = v51<<(uint(v52)%32) | int32(base.Ui32(v51&int32(65280))>>(uint(v52)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 5, 2))) = uint16(v58)
		v78 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v8) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v51)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v78, v78, __sv13, __sv13__h)
	case 7:
		v30 = base.I32_wrap_i64(v8)
		v45 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v8) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v30)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v30)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v30)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v30)
		base.Simd_p_v128_store64_lane(m, v3, v45, v45, __sv17, __sv17__h)
	default:
	}
	return
}

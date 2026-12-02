package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v46 int32
	_ = v46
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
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
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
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
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v380 int32
	_ = v380
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v550 int32
	_ = v550
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v612 int32
	_ = v612
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v762 int32
	_ = v762
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v810 int32
	_ = v810
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v864 int64
	_ = v864
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v887 int64
	_ = v887
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v921 int64
	_ = v921
	var v925 int32
	_ = v925
	var v932 int32
	_ = v932
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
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
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v962 int32
	_ = v962
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v982 int64
	_ = v982
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1005 int32
	_ = v1005
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1069 int32
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1089 int32
	_ = v1089
	v26 = m.G0
	v28 = v26 - int32(16)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v41 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v32, v33, v34, int32(base.Ui32(v35)>>(uint(int32(20))%32))&int32(1023), int32(-1), l3)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v41
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if v46&int32(223) == int32(20) {
		v57 = v41
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v28 + int32(16)
	return v1089
L4:
	;
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 2))))
	if v58&int32(16384) != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v51 = F__Z38row_upd_changes_field_size_or_externalP12dict_index_tPKtPK5upd_t(m, v33, v41, l4)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v51 != 0 {
		v57 = v53
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v54 = F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t(m, l0, l1, v53, l4, l5, l6, l8)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v1089 = v54
	goto L3
L9:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(16))), 0, 4)))
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072+int32(28))), 0, 4)))
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 12, 4)))
	F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t(m, v1069, v1075, v1076)
	mBase = m.M
	v1078 = m.ExcPending
	if v1078 != 0 {
		goto L1
	} else {
		goto L222
	}
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v62&int32(1)-int32(6))), 0, 1))))
	if v68&int32(16) != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 64, 4)))
	if v71 != 0 {
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(12))), 0, 4)))
	if v74 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L13
L15:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v87 = v75 + int32(12)
	v88 = v74
	goto L18
L16:
	;
	goto L17
L17:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v135 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if v103&int32(1) != 0 {
		goto L9
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	v109 = v88 - int32(1)
	if v109 != 0 {
		v87 = v87 + int32(32)
		v88 = v109
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v167 = v135
	v168 = v57
	goto L24
L23:
	;
	v136 = int32(0)
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2, 2))))
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4)+v137<<(uint(int32(1))%32))), 0, 2))))
	v155 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v136, v137*int32(20)+(v145&int32(16383)+v58&int32(8191))+int32(16), v136)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	v169 = F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t(m, v32, v33, v168, v167)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L1
	} else {
		goto L29
	}
L25:
	;
	if v155 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4))) = v155
	goto L28
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v155
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v167 = v155
	v168 = v166
	goto L24
L29:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	F__Z44row_upd_index_replace_new_col_vals_index_posP8dtuple_tPK12dict_index_tPK5upd_tP16mem_block_info_t(m, v169, v33, l4, v171)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	if (int32(base.Ui32(v174)>>(uint(int32(20))%32))^v174)&int32(1023) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 2, 2))))
	v294 = int32(1)
	v297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(4)+v293<<(uint(v294)%32))), 0, 2))))
	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 2))))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 36, 4)))
	if v300&v294 != 0 {
		goto L65
	} else {
		goto L66
	}
L32:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 1))))
	if v182&int32(64) == int32(0) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if v191&int32(223) == int32(20) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 64, 4)))
	if v188 == int32(0) {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 40, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 40, 4)))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 1552, 1))))
	if v198 != int32(1) {
		goto L31
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v226 = int32(base.Ui32(v222)>>(uint(int32(20))%32)) & int32(1023)
	v227 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2, 2))))
	if base.Ui32(v227) <= base.Ui32(v226) {
		v280 = v227
		goto L46
	} else {
		goto L47
	}
L40:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(16))), 0, 4)))
	if v191 == int32(52) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(8))), 0, 4)))
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(32))), 0, 2))))
	F__ZL27btr_cur_trim_alter_metadataP8dtuple_tPK12dict_index_tPK5upd_tP5trx_t(m, v169, v33, v208, v211, v197)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L1
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2, 2))) = uint16(v214)
	goto L31
L44:
	;
	goto L31
L45:
	;
	goto L31
L46:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2, 2))) = uint16(v280)
	goto L45
L47:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	v230 = int32(20)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 40, 4)))
	v236 = int32(12)
	v242 = v235 + v227*v236 - v236
	v243 = v227
	v244 = v229 + v227*v230 - v230
	goto L48
L48:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 4)))
	v251 = int32(1023)
	if v250&v251 == v251 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v280 = v226
	goto L46
L50:
	;
	v276 = v243 - int32(1)
	if base.Ui32(v226) < base.Ui32(v276) {
		v242 = v242 - int32(12)
		v243 = v276
		v244 = v244 - int32(20)
		goto L48
	} else {
		goto L56
	}
L51:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+int32(8))), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 4)))
	if v257 != v258 {
		v280 = v243
		goto L46
	} else {
		goto L52
	}
L52:
	;
	if base.Ui32(int32(-3)) < base.Ui32(v257-int32(1)) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 12, 4)))
	if v264 == v265 {
		goto L50
	} else {
		goto L54
	}
L54:
	;
	v267 = F_memcmp(m, v264, v265, v257)
	mBase = m.M
	if v267 != 0 {
		v280 = v243
		goto L46
	} else {
		goto L55
	}
L55:
	;
	goto L50
L56:
	;
	goto L49
L57:
	;
	v986 = int32(0)
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v998 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995-int32(2))), 0, 2))))
	v999 = int32(8)
	v1005 = (v998<<(uint(v999)%32) | int32(base.Ui32(v998)>>(uint(v999)%32))) & int32(65535)
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1011 = (v986 - v1009) & v995
	v1012 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 42, 1))))
	if v1012 < v986 {
		goto L211
	} else {
		goto L212
	}
L58:
	;
	v982 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	F__Z34lock_rec_restore_from_page_infimumRK11buf_block_tPKh9page_id_t(m, v30, v948, v982)
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L1
	} else {
		goto L208
	}
L59:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975+int32(28))), 0, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 12, 4)))
	F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t(m, v974, v978, v979)
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		goto L1
	} else {
		goto L207
	}
L60:
	;
	v499 = int32(1001)
	if v425 == int32(16383) {
		goto L107
	} else {
		goto L108
	}
L61:
	;
	v491 = F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t(m, v30+int32(172), l1, v425, int32(1), l8)
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L1
	} else {
		goto L105
	}
L62:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if int32(0) <= v428 {
		goto L101
	} else {
		goto L102
	}
L63:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L1
	} else {
		goto L100
	}
L64:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
	if v426 != 0 {
		goto L83
	} else {
		goto L84
	}
L65:
	;
	v304 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, v33, v169, int32(0))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L1
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v306 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2, 2))))
	if v306 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v425 = v304
	goto L64
L69:
	;
	v425 = v380 + v306<<(uint(base.B2i32(base.Ui32(int32(127)) < base.Ui32(v380)))%32) + int32(6)
	goto L64
L70:
	;
	v380 = int32(0)
	goto L69
L71:
	;
	goto L72
L72:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	v323 = v310 + int32(16)
	v325 = int32(0)
	v329 = v306
	goto L73
L73:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323-int32(8))), 0, 4)))
	if v341 != int32(-1) {
		v362 = v341
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v380 = v366
	goto L69
L75:
	;
	v366 = v362 + v325
	v368 = v329 - int32(1)
	if v368 != 0 {
		v323 = v323 + int32(20)
		v325 = v366
		v329 = v368
		goto L73
	} else {
		goto L82
	}
L76:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	v346 = v344 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v346) {
		goto L63
	} else {
		goto L77
	}
L77:
	;
	v350 = int32(1) << (uint(v346) % 32)
	if v350&int32(10060) != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v362 = int32(base.Ui32(v344)>>(uint(int32(8))%32)) & int32(65535)
	goto L75
L79:
	;
	goto L80
L80:
	;
	if v350&int32(22578) == int32(0) {
		goto L63
	} else {
		goto L81
	}
L81:
	;
	v362 = int32(0)
	goto L75
L82:
	;
	goto L74
L83:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v428 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 42, 1))))
	v430 = base.AtomicLoad32_16u(m, v30, int32(178))
	if v428 < int32(0) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L85
L85:
	;
	if base.Ui32(int32(16383)) < base.Ui32(v425) {
		v962 = int32(1001)
		goto L59
	} else {
		goto L99
	}
L86:
	;
	v438 = v430 & int32(7)
	if v438 == int32(0) {
		goto L62
	} else {
		goto L92
	}
L87:
	;
	if base.Ui32(int32(16383)) < base.Ui32(v425) {
		goto L9
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	if base.Ui32(int32(16382)) < base.Ui32(v425) {
		goto L9
	} else {
		goto L91
	}
L90:
	;
	goto L86
L91:
	;
	goto L86
L92:
	;
	v449 = F_compressBound(m, v427&int32(1023)<<(uint(int32(1))%32)+int32(2))
	mBase = m.M
	v452 = int32(512)<<(uint(v438)%32) - v449 - int32(106)
	v453 = int32(0)
	if v453 < v452 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if base.Ui32(v456) <= base.Ui32(v425-int32(2)) {
		goto L9
	} else {
		goto L97
	}
L94:
	;
	v456 = v452
	goto L96
L95:
	;
	v456 = v453
	goto L96
L96:
	;
	goto L93
L97:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(int32(base.Ui32(v461-int32(132))>>(uint(int32(1))%32))) <= base.Ui32(v425) {
		goto L9
	} else {
		goto L98
	}
L98:
	;
	goto L61
L99:
	;
	v498 = v32
	goto L60
L100:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L101:
	;
	v482 = int32(-137)
	goto L103
L102:
	;
	v482 = int32(-132)
	goto L103
L103:
	;
	if base.Ui32(int32(base.Ui32(v477+v482)>>(uint(int32(1))%32))) <= base.Ui32(v425) {
		goto L9
	} else {
		goto L104
	}
L104:
	;
	goto L61
L105:
	;
	if v491 == int32(0) {
		v1089 = int32(1004)
		goto L3
	} else {
		goto L106
	}
L106:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v498 = v495
	goto L60
L107:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 36, 4)))
	if v503&int32(1) == int32(0) {
		v962 = v499
		goto L59
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v512 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 42, 1))))
	v514 = base.B2i32(int32(0) <= v512)
	if int32(0) <= v512 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L109
L111:
	;
	v515 = int32(-137)
	goto L113
L112:
	;
	v515 = int32(-132)
	goto L113
L113:
	;
	v516 = v509 + v515
	if base.Ui32(int32(base.Ui32(v516)>>(uint(int32(1))%32))) <= base.Ui32(v425) {
		v962 = v499
		goto L59
	} else {
		goto L114
	}
L114:
	;
	v524 = v298&int32(8191) + v297&int32(16383)
	v528 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(40))), 0, 2))))
	v529 = int32(8)
	v533 = v528<<(uint(v529)%32) | int32(base.Ui32(v528)>>(uint(v529)%32))
	if int32(0) <= v512 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v536 = int32(-125)
	goto L117
L116:
	;
	v536 = int32(-120)
	goto L117
L117:
	;
	v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(46))), 0, 2))))
	v541 = int32(8)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4)))
	v555 = base.I32_div_u_s(v550&int32(63)*v509, int32(100))
	if base.Ui32(v425-v524+(v533+v536-(v540<<(uint(v541)%32)|int32(base.Ui32(v540)>>(uint(v541)%32))))&int32(65535)) < base.Ui32(v555) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v557 = int32(1002)
	if base.Ui32(v425) < base.Ui32(v524) {
		v962 = v557
		goto L59
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	if v426 != 0 {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27584644, 0, 1))))
	if v560 != 0 {
		v962 = v557
		goto L59
	} else {
		goto L122
	}
L122:
	;
	goto L120
L123:
	;
	if base.B2i32(base.Ui32(int32(base.Ui32(v509)>>(uint(int32(5))%32))) <= base.Ui32(v642))&base.B2i32(base.Ui32(v425) <= base.Ui32(v642)) == int32(0) {
		goto L142
	} else {
		goto L143
	}
L124:
	;
	if int32(0) <= v512 {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	goto L126
L126:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v589 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 42, 1))))
	v591 = base.B2i32(int32(0) <= v589)
	if int32(0) <= v589 {
		goto L133
	} else {
		goto L134
	}
L127:
	;
	v568 = int32(-125)
	goto L129
L128:
	;
	v568 = int32(-120)
	goto L129
L129:
	;
	v570 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 42, 2))))
	v571 = int32(8)
	v581 = v516 - (v533&int32(65535) + v568 + int32(base.Ui32((v570<<(uint(v571)%32)|int32(base.Ui32(v570)>>(uint(v571)%32)))&int32(32766))>>(uint(int32(1))%32)))
	if base.Ui32(v581) <= base.Ui32(v516) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v584 = v581
	goto L132
L131:
	;
	v584 = int32(0)
	goto L132
L132:
	;
	v642 = v584
	goto L123
L133:
	;
	v592 = int32(-137)
	goto L135
L134:
	;
	v592 = int32(-132)
	goto L135
L135:
	;
	v593 = v586 + v592
	v596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(54))), 0, 2))))
	v597 = int32(8)
	v612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(40))), 0, 2))))
	if int32(0) <= v589 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v620 = int32(-125)
	goto L138
L137:
	;
	v620 = int32(-120)
	goto L138
L138:
	;
	v624 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(46))), 0, 2))))
	v625 = int32(8)
	v634 = v593 - (int32(base.Ui32((v596<<(uint(v597)%32)|int32(base.Ui32(v596)>>(uint(v597)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(4))>>(uint(int32(2))%32)) + (v612<<(uint(v597)%32)|int32(base.Ui32(v612)>>(uint(v597)%32))+v620-(v624<<(uint(v625)%32)|int32(base.Ui32(v624)>>(uint(v625)%32))))&int32(65535))
	if base.Ui32(v634) <= base.Ui32(v593) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v637 = v634
	goto L141
L140:
	;
	v637 = int32(0)
	goto L141
L141:
	;
	v642 = v524 + v637
	goto L123
L142:
	;
	v653 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(54))), 0, 2))))
	v654 = int32(8)
	if base.Ui32(int32(1)) < base.Ui32((v653<<(uint(v654)%32)|int32(base.Ui32(v653)>>(uint(v654)%32)))&int32(65535)) {
		v962 = int32(1001)
		goto L59
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 24, 1))))
	if v670&int32(64) == int32(0) {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	goto L144
L146:
	;
	if v694 != 0 {
		v962 = v694
		goto L59
	} else {
		goto L159
	}
L147:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v676 = F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t(m, l0, v675, v668, v669, l6, l8)
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L1
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	if l0&int32(2) == int32(0) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	v694 = v676
	goto L146
L151:
	;
	v694 = v692
	goto L146
L152:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v683 = F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t(m, v682, v668, v669, v665, l6)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L1
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	if l0&int32(1) != 0 {
		v692 = int32(0)
		goto L151
	} else {
		goto L157
	}
L155:
	;
	if v683 != 0 {
		v692 = v683
		goto L151
	} else {
		goto L156
	}
L156:
	;
	goto L154
L157:
	;
	v690 = F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m, l6, v669, int32(0), l4, l5, v668, v665, v28+int32(8))
	mBase = m.M
	v691 = m.ExcPending
	if v691 != 0 {
		goto L1
	} else {
		goto L158
	}
L158:
	;
	v692 = v690
	goto L151
L159:
	;
	F__Z30lock_rec_store_on_page_infimumPK11buf_block_tPKh(m, v30, v498)
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L1
	} else {
		goto L160
	}
L160:
	;
	v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if v697&int32(223) != int32(20) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m, l1)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L1
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m, l1, v704, l8)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L1
	} else {
		goto L165
	}
L164:
	;
	goto L163
L165:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v708 = int32(0)
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v717 = F__Z24page_dir_find_owner_slotPKh(m, v707)
	mBase = m.M
	if v717 <= v708 {
		v854 = v708
		goto L167
	} else {
		goto L168
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v854
	v857 = int32(37)
	if v854 == int32(0) {
		v1089 = v857
		goto L3
	} else {
		goto L192
	}
L167:
	;
	goto L166
L168:
	;
	v721 = int32(0) - v716
	v722 = v721 & v707
	v727 = int32(8)
	v728 = v722 + v716 - v717<<(uint(int32(1))%32) - v727
	v729 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 2))))
	v734 = v729<<(uint(v727)%32) | int32(base.Ui32(v729)>>(uint(v727)%32))
	v736 = v734 & int32(65535)
	if base.Ui32(v736) < base.Ui32(int32(99)) {
		v854 = v708
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v739 = v721 & v728
	v742 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739+int32(40))), 0, 2))))
	v743 = int32(8)
	if base.Ui32((v742<<(uint(v743)%32)|int32(base.Ui32(v742)>>(uint(v743)%32)))&int32(65535)) < base.Ui32(v736) {
		v854 = v708
		goto L167
	} else {
		goto L170
	}
L170:
	;
	v753 = v739 + v734&int32(65535)
	v754 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 42, 1))))
	if v754 < int32(0) {
		goto L175
	} else {
		goto L176
	}
L171:
	;
	v854 = v842
	goto L167
L172:
	;
	v810 = v753
	goto L187
L173:
	;
	v806 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 64, 2))))
	if v806 != 0 {
		v842 = v762
		goto L171
	} else {
		goto L186
	}
L174:
	;
	v803 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 64, 2))))
	if v803 == int32(0) {
		v842 = v762
		goto L171
	} else {
		goto L185
	}
L175:
	;
	v762 = v753
	goto L178
L176:
	;
	goto L177
L177:
	;
	if v707 != v753 {
		goto L172
	} else {
		goto L184
	}
L178:
	;
	v771 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762-int32(2))), 0, 2))))
	if v771 == int32(0) {
		v854 = v708
		goto L167
	} else {
		goto L180
	}
L179:
	;
	v798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762-int32(3))), 0, 1))))
	switch v798 & int32(7) {
	case 0, 4:
		goto L174
	case 1:
		goto L173
	case 2:
		v842 = v762
		goto L171
	default:
		v854 = v708
		goto L167
	}
L180:
	;
	v774 = int32(8)
	v782 = (v716 - int32(1)) & (v762 + (v771<<(uint(v774)%32)|int32(base.Ui32(v771)>>(uint(v774)%32)))&int32(65535))
	if base.Ui32(v782) < base.Ui32(int32(99)) {
		v854 = v708
		goto L167
	} else {
		goto L181
	}
L181:
	;
	v785 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722+int32(40))), 0, 2))))
	v786 = int32(8)
	if base.Ui32((v785<<(uint(v786)%32)|int32(base.Ui32(v785)>>(uint(v786)%32)))&int32(65535)) < base.Ui32(v782) {
		v854 = v708
		goto L167
	} else {
		goto L182
	}
L182:
	;
	v794 = v782 + v722
	if v707 != v794 {
		v762 = v794
		goto L178
	} else {
		goto L183
	}
L183:
	;
	goto L179
L184:
	;
	v842 = int32(0)
	goto L171
L185:
	;
	v854 = v708
	goto L167
L186:
	;
	v854 = v708
	goto L167
L187:
	;
	v819 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810-int32(2))), 0, 2))))
	v820 = int32(8)
	v826 = (v819<<(uint(v820)%32) | int32(base.Ui32(v819)>>(uint(v820)%32))) & int32(65535)
	if base.Ui32(v826) < base.Ui32(int32(101)) {
		v854 = v708
		goto L167
	} else {
		goto L189
	}
L188:
	;
	v842 = v810
	goto L171
L189:
	;
	v829 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722+int32(40))), 0, 2))))
	v830 = int32(8)
	if base.Ui32((v829<<(uint(v830)%32)|int32(base.Ui32(v829)>>(uint(v830)%32)))&int32(65535)) < base.Ui32(v826) {
		v854 = v708
		goto L167
	} else {
		goto L190
	}
L190:
	;
	v838 = v826 + v722
	if v707 != v838 {
		v810 = v838
		goto L187
	} else {
		goto L191
	}
L191:
	;
	goto L188
L192:
	;
	if l0&int32(4) == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v864 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 8)))
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
	v867 = int32(10)
	v869 = int32(1023)
	v871 = int32(20)
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865+int32(base.Ui32(v866)>>(uint(v867)%32))&v869*v871)), 0, 4)))
	v875 = base.I32_wrap_i64(l7)
	v876 = int32(16)
	v879 = int32(-16711936)
	v881 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 2, 4))) = int32(base.Ui32((v875^base.I32_rotr(v875, v876))&v879)>>(uint(v881)%32)) ^ base.I32_rotr(v875, v881)
	v887 = int64(32)
	v889 = base.I32_wrap_i64(int64(base.Ui64(l7) >> (uint(v887) % 64)))
	v892 = int32(65280)
	v896 = v889<<(uint(v881)%32) | int32(base.Ui32(v889&v892)>>(uint(v881)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 0, 2))) = uint16(v896)
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898+int32(base.Ui32(v899)>>(uint(v867)%32))&v869*v871)), 20, 4)))
	v908 = base.I32_wrap_i64(v864)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 3, 4))) = int32(base.Ui32((v908^base.I32_rotr(v908, v876))&v879)>>(uint(v881)%32)) ^ base.I32_rotr(v908, v881)
	v921 = int64(base.Ui64(v864) >> (uint(v887) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 2, 1))) = uint8(v921)
	v925 = base.I32_wrap_i64(int64(base.Ui64(v864) >> (uint(int64(40)) % 64)))
	v932 = v925<<(uint(v881)%32) | int32(base.Ui32(v925&v892)>>(uint(v881)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 0, 2))) = uint16(v932)
	goto L195
L194:
	;
	goto L195
L195:
	;
	v938 = F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1(m, l1, v169, l2, l3, int32(0), l8)
	mBase = m.M
	v939 = m.ExcPending
	if v939 != 0 {
		goto L1
	} else {
		goto L197
	}
L196:
	;
	if v948 == int32(0) {
		v1089 = v857
		goto L3
	} else {
		goto L203
	}
L197:
	;
	if v938 != 0 {
		v948 = v938
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v940 = int32(0)
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 172, 4)))
	if v942 != 0 {
		v948 = v940
		goto L196
	} else {
		goto L199
	}
L199:
	;
	v943 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l8)
	mBase = m.M
	v944 = m.ExcPending
	if v944 != 0 {
		goto L1
	} else {
		goto L200
	}
L200:
	;
	if v943 != 0 {
		v948 = v940
		goto L196
	} else {
		goto L201
	}
L201:
	;
	v946 = F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1(m, l1, v169, l2, l3, int32(0), l8)
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L1
	} else {
		goto L202
	}
L202:
	;
	v948 = v946
	goto L196
L203:
	;
	v951 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
	if v951&int32(223) != int32(20) {
		goto L58
	} else {
		goto L204
	}
L204:
	;
	v956 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l8)
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L1
	} else {
		goto L205
	}
L205:
	;
	if v956 == int32(0) {
		goto L57
	} else {
		goto L206
	}
L206:
	;
	v962 = v956
	goto L59
L207:
	;
	v1089 = v962
	goto L3
L208:
	;
	goto L57
L209:
	;
	if v1040 != 0 {
		goto L219
	} else {
		goto L220
	}
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v1040
	goto L209
L211:
	;
	if v998 == int32(0) {
		v1040 = v986
		goto L210
	} else {
		goto L214
	}
L212:
	;
	v1022 = v1005
	v1023 = int32(116)
	goto L213
L213:
	;
	if base.Ui32(v1022) < base.Ui32(v1023) {
		v1040 = v986
		goto L210
	} else {
		goto L215
	}
L214:
	;
	v1022 = (v1009 - int32(1)) & (v1005 + v995)
	v1023 = int32(112)
	goto L213
L215:
	;
	v1029 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011+int32(40))), 0, 2))))
	v1030 = int32(8)
	if base.Ui32(v1022) <= base.Ui32((v1029<<(uint(v1030)%32)|int32(base.Ui32(v1029)>>(uint(v1030)%32)))&int32(65535)) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v1038 = v1022 + v1011
	goto L218
L217:
	;
	v1038 = int32(0)
	goto L218
L218:
	;
	v1040 = v1038
	goto L210
L219:
	;
	v1043 = v986
	goto L221
L220:
	;
	v1043 = int32(37)
	goto L221
L221:
	;
	v1089 = v1043
	goto L3
L222:
	;
	v1089 = int32(1001)
	goto L3
}
func F__Z25ha_default_tmp_handlertonP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2472, 4)))
	if v3 != 0 {
		v15 = v3
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(36))), 0, 4)))
		return v18
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401352, 0, 4)))
		if v5 != 0 {
			v10 = v5
			v11 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, v10)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v15 = v11
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(36))), 0, 4)))
				return v18
			}
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2468, 4)))
			if v6 != 0 {
				v15 = v6
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(36))), 0, 4)))
				return v18
			} else {
				v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401348, 0, 4)))
				v10 = v8
				v11 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, v10)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					v15 = v11
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(36))), 0, 4)))
					return v18
				}
			}
		}
	}
}
func F__Z25is_index_hint_conflictingP15Opt_hints_tableP13Opt_hints_key14opt_hints_enum(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v31 int32
	_ = v31
	if l1 != 0 {
		v5 = l1
	} else {
		v5 = l0
	}
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 8)))
	switch l2 - int32(16) {
	case 0:
		if v6&int64(655360) == int64(0) {
			v31 = base.I32_wrap_i64(int64(base.Ui64(v6&int64(262144)) >> (uint(int64(18)) % 64)))
		} else {
			v31 = int32(1)
		}
		return v31
	default:
		return base.I32_wrap_i64(int64(base.Ui64(v6&int64(65536)) >> (uint(int64(16)) % 64)))
	case 4:
		return base.I32_wrap_i64(int64(base.Ui64(v6&int64(1048576)) >> (uint(int64(20)) % 64)))
	}
}
func F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	v4 = F_strlen(m, l2)
	F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m, l0, l1, l2, v4, int32(1), int32(4))
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__Z25partition_ft_close_searchP10st_ft_info(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	v2 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1404, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = v2
	v13 = v9
	v14 = v2
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v11)), 0, 4)))
	if v19 == int32(0) {
		v32 = v13
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v36 = v14 + int32(1)
	if base.Ui32(v36) < base.Ui32(v32) {
		v11 = v11 + int32(4)
		v13 = v32
		v14 = v36
		goto L4
	} else {
		goto L12
	}
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v22 == int32(0) {
		v32 = v13
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v25 == int32(0) {
		v32 = v13
		goto L6
	} else {
		goto L9
	}
L9:
	;
	m.T0[v25].(func(*base.Module, int32))(m, v19)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1404, 4)))
	v32 = v30
	goto L6
L12:
	;
	goto L5
}
func F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 float64
	_ = v141
	var v143 float64
	_ = v143
	var v145 float64
	_ = v145
	var v147 float64
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int64
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int64
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v494 int32
	_ = v494
	var v525 int32
	_ = v525
	var v532 int32
	_ = v532
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v561 int64
	_ = v561
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v607 int32
	_ = v607
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v616 int64
	_ = v616
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v687 int32
	_ = v687
	var v693 int32
	_ = v693
	var v702 int32
	_ = v702
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v716 int32
	_ = v716
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v770 int32
	_ = v770
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v843 int32
	_ = v843
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v950 int32
	_ = v950
	var v966 int32
	_ = v966
	var v973 int32
	_ = v973
	var v978 int32
	_ = v978
	var v985 int32
	_ = v985
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1010 int32
	_ = v1010
	var v1016 int32
	_ = v1016
	var v1023 int32
	_ = v1023
	v6 = int32(0)
	v29 = m.G0
	v31 = v29 - int32(48)
	m.G0 = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 168, 4)))
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 42, 1))))
	if v35 < v6 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v31 + int32(48)
	return v1023
L2:
	;
	v97 = v34 + v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4))) = l0
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 168, 4)))
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 64, 2))))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v104 = int32(1)
	v110 = (v94-v104)&v97&int32(65535) - int32(99)
	if v104<<(uint(v110)%32)&int32(139269) != 0 {
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 97, 2))))
	if v38 == int32(0) {
		v1023 = v6
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 99, 2))))
	v70 = int32(8)
	v74 = v69<<(uint(v70)%32) | int32(base.Ui32(v69)>>(uint(v70)%32))
	v76 = v74 & int32(65535)
	if base.Ui32(v76) < base.Ui32(int32(116)) {
		v1023 = v6
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v45 = int32(8)
	v55 = (v42 - int32(1)) & (v34 + (v38<<(uint(v45)%32)|int32(base.Ui32(v38)>>(uint(v45)%32)))&int32(65535) + int32(99))
	if base.Ui32(v55) < base.Ui32(int32(112)) {
		v1023 = v6
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(40))), 0, 2))))
	v61 = int32(8)
	if base.Ui32(v55) <= base.Ui32((v60<<(uint(v61)%32)|int32(base.Ui32(v60)>>(uint(v61)%32)))&int32(65535)) {
		v94 = v42
		v95 = v55
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v1023 = v6
	goto L1
L9:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(40))), 0, 2))))
	v82 = int32(8)
	if base.Ui32((v81<<(uint(v82)%32)|int32(base.Ui32(v81)>>(uint(v82)%32)))&int32(65535)) < base.Ui32(v76) {
		v1023 = v6
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v94 = v93
	v95 = v74 & int32(65535)
	goto L2
L11:
	;
	if v945 != 0 {
		goto L140
	} else {
		goto L141
	}
L12:
	;
	if v899 != 0 {
		goto L123
	} else {
		goto L124
	}
L13:
	;
	v118 = base.B2i32(base.Ui32(v110) <= base.Ui32(int32(17)))
	goto L15
L14:
	;
	v118 = int32(0)
	goto L15
L15:
	;
	if v118 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v121 = int32(8)
	v127 = (v101<<(uint(v121)%32) | int32(base.Ui32(v101)>>(uint(v121)%32))) & int32(65535)
	if v101 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8882970), int32(8706235), int32(1241))
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L22
	} else {
		goto L122
	}
L19:
	;
	v133 = int32(0)
	goto L21
L20:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
	v133 = v130 & int32(1023)
	goto L21
L21:
	;
	v137 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v97, v102, int32(0), v133, int32(-1), v31+int32(36))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	v141 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v141
	v143 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 8))) = v143
	v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 8))) = v145
	v147 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 8))) = v147
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	v150 = F__Z24rtr_index_build_node_ptrPK12dict_index_tPK7rtr_mbrPKhmP16mem_block_info_t(m, v102, v31, v97, v103, v149)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	if l1 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v162 = l2 + int32(40)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v165 = v127 + int32(1)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if base.Ui32(v166) <= base.Ui32(v165) {
		v899 = v163
		v900 = l1
		v902 = v165
		v903 = v6
		v904 = v162
		goto L12
	} else {
		goto L30
	}
L26:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v152 != 0 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v156 = int32(1)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v899 = v159
	v900 = int32(0)
	v902 = v127 + v156
	v903 = v156
	v904 = l2 + int32(40)
	goto L12
L29:
	;
	goto L28
L30:
	;
	v170 = F___pthread_mutex_lock(m, v152+int32(12))
	mBase = m.M
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	if v173 == v174 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4)))
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 64, 8)))
	v261 = F__Z23buf_page_optimistic_fixP11buf_block_t9page_id_t(m, v259, v260)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L22
	} else {
		goto L42
	}
L32:
	;
	v257 = F___pthread_mutex_unlock(m, v171+int32(12))
	mBase = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v186 = v173 - int32(24)
	v187 = (v173 - v174) >> (uint(int32(5)) % 32)
	goto L34
L34:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	if v165 != v209 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v217 = F___pthread_mutex_unlock(m, v171+int32(12))
	mBase = m.M
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(8))), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 56, 4)))
	if v221&int32(-2) != int32(4) {
		goto L31
	} else {
		goto L40
	}
L36:
	;
	v214 = v187 - int32(1)
	if v214 != 0 {
		v186 = v186 - int32(32)
		v187 = v214
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	goto L32
L40:
	;
	v945 = v163
	v950 = int32(0)
	v966 = v162
	goto L11
L41:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v804 = F___pthread_mutex_lock(m, v801+int32(12))
	mBase = m.M
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 4, 4)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 4, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	if v807 == v808 {
		goto L114
	} else {
		goto L115
	}
L42:
	;
	if v261 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4)))
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 8)))
	v266 = F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t(m, v263, int32(2), v265, l4)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L22
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v271 = F___pthread_mutex_lock(m, v268+int32(12))
	mBase = m.M
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	if v275 == v276 {
		v326 = int32(0)
		goto L48
	} else {
		goto L49
	}
L46:
	;
	if v266 != 0 {
		goto L41
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v350 = F___pthread_mutex_unlock(m, v273+int32(12))
	mBase = m.M
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 16, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 28, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v356 = int32(0)
	v359 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v356, int32(256), v356)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L22
	} else {
		goto L54
	}
L49:
	;
	v289 = v275 - int32(32)
	v290 = (v275 - v276) >> (uint(int32(5)) % 32)
	goto L50
L50:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+int32(8))), 0, 4)))
	if v313 == v165 {
		v326 = v289
		goto L48
	} else {
		goto L52
	}
L51:
	;
	v326 = int32(0)
	goto L48
L52:
	;
	v318 = v290 - int32(1)
	if v318 != 0 {
		v289 = v289 - int32(32)
		v290 = v318
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	if v359 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 8, 4))) = v359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4))) = v359
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = v359
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 48, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 8, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(24))), 0, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(36))), 0, 4)))
	v378 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 54, 2))))
	v379 = int32(20)
	v380 = v378 * v379
	v384 = (v380 + v379) & int32(4194296)
	v385 = v377 + v384
	if base.Ui32(v374) < base.Ui32(v385) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v389 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v359, v380+int32(16))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L22
	} else {
		goto L61
	}
L59:
	;
	v395 = v371
	v396 = v377
	v397 = v385
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395+int32(36))), 0, 4))) = v397
	v401 = int32(0)
	v402 = v395 + v396
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 6, 2))) = uint16(v401)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 2, 2))) = uint16(v378)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4))) = v401
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4))) = v402 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 2))) = uint16(v378)
	if v378 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+int32(36))), 0, 4)))
	v395 = v389
	v396 = v393
	v397 = v393 + v384
	goto L60
L62:
	;
	v427 = v378
	v431 = v401
	v434 = int32(16)
	goto L65
L63:
	;
	goto L64
L64:
	;
	F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t(m, v402, v370, v258, int32(0), v378, v359)
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L22
	} else {
		goto L71
	}
L65:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4)))
	v444 = v443 + v434
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 40, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v431)), 0, 4)))
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 4, 1))))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v452 = v448 | v449&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v452
	v455 = v444 - int32(4)
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4))) = v456
	v460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 5, 2))))
	v463 = v452&int32(-16776961) | v460<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v463
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 4, 4)))
	v470 = v463&int32(-117440513) | v467&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v470
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v470&int32(-939524097) | v474&int32(939524096)
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 25, 1))))
	if v479&int32(16) == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L64
L67:
	;
	v494 = v427 - int32(1)
	if v494 != 0 {
		v427 = v494
		v431 = v431 + int32(12)
		v434 = v434 + int32(20)
		goto L65
	} else {
		goto L70
	}
L68:
	;
	if v448 != int32(14) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4))) = v456 | int32(2048)
	goto L67
L70:
	;
	goto L66
L71:
	;
	v532 = v355
	goto L73
L72:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 8, 4)))
	if v710 != 0 {
		goto L106
	} else {
		goto L107
	}
L73:
	;
	v554 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 42, 2))) = uint16(v554)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 2))) = uint16(v554)
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 16, 4)))
	v561 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 32, 4))))
	v569 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v532)|v561<<(uint(int64(32))%64), int32(2), v554, int32(10), l4, v554)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L22
	} else {
		goto L75
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 80, 4))) = int32(3)
	v702 = int32(1)
	goto L72
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4))) = v569
	if v569 == int32(0) {
		v702 = v554
		goto L72
	} else {
		goto L76
	}
L76:
	;
	v578 = base.AtomicLoad32_16u(m, v569, int32(30))
	if v578 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 168, 4)))
	v616 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613+int32(26))), 0, 8)))
	v622 = F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m, v402, int32(4), v31+int32(42), v31+int32(40), v220)
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L22
	} else {
		goto L88
	}
L78:
	;
	v583 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, v569, int32(30), v583)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v587 = base.AtomicLoad32_16u(m, v569, int32(178))
	if v587&int32(16) != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	goto L77
L82:
	;
	v592 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
	if v592 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v594 = base.AtomicLoad32_16u(m, v569, int32(30))
	if v594 == int32(0) {
		goto L81
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v607 = base.AtomicRmwOr32_16u(m, v569, int32(178), int32(16))
	goto L81
L86:
	;
	v599 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	if base.Ui32((v599-v594)&int32(65535)) <= base.Ui32(v592) {
		goto L81
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	if v622 != 0 {
		v702 = v554
		goto L72
	} else {
		goto L89
	}
L89:
	;
	v624 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 2))))
	v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 54, 2))))
	if v624 == v625 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L74
L91:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 48, 4)))
	v629 = int32(0)
	v633 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v628, v258, v629, v629, v624, v31+int32(44))
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L22
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	if base.Ui32(base.I32_wrap_i64(int64(base.Ui64(v616)>>(uint(int64(8))%64))&int64(4278190080)|int64(base.Ui64(v616)>>(uint(int64(24))%64))&int64(16711680)|(int64(base.Ui64(v616)>>(uint(int64(40))%64))&int64(65280)|int64(base.Ui64(v616)>>(uint(int64(56))%64))))) <= base.Ui32(v354) {
		v702 = v554
		goto L72
	} else {
		goto L105
	}
L94:
	;
	v635 = int32(0)
	v637 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 54, 2))))
	v640 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v627, v258, v635, v635, v637, v31+int32(44))
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L22
	} else {
		goto L95
	}
L95:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 48, 4)))
	v645 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 4, 2))))
	if int32(0) <= v645 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v648 = int32(-6)
	goto L98
L97:
	;
	v648 = int32(-5)
	goto L98
L98:
	;
	v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+v648)), 0, 1))))
	if v650&int32(16) != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627+v648)), 0, 1))))
	if v654&int32(16) != 0 {
		goto L90
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v657 = int32(0)
	v659 = F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m, v642, v627, v633, v640, v258, v657, v657)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L22
	} else {
		goto L103
	}
L102:
	;
	goto L101
L103:
	;
	if v659 == int32(0) {
		goto L90
	} else {
		goto L104
	}
L104:
	;
	goto L93
L105:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4)))
	v693 = int32(8)
	v532 = int32(base.Ui32((v687^base.I32_rotr(v687, int32(16)))&int32(-16711936))>>(uint(v693)%32)) ^ base.I32_rotr(v687, v693)
	goto L73
L106:
	;
	v716 = v710
	goto L109
L107:
	;
	goto L108
L108:
	;
	v770 = int32(0)
	if v702 == v770 {
		v945 = v163
		v950 = v770
		v966 = v162
		goto L11
	} else {
		goto L113
	}
L109:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v709, v716)
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L22
	} else {
		goto L111
	}
L110:
	;
	goto L108
L111:
	;
	if v739 != 0 {
		v716 = v739
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	goto L41
L114:
	;
	v893 = F___pthread_mutex_unlock(m, v805+int32(12))
	mBase = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L115:
	;
	v820 = v807 - int32(24)
	v821 = (v807 - v808) >> (uint(int32(5)) % 32)
	goto L116
L116:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 4)))
	if v165 != v843 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v851 = F___pthread_mutex_unlock(m, v805+int32(12))
	mBase = m.M
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820+int32(8))), 0, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 4, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v856
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v855
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v859
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v861
	v945 = v859
	v950 = v855
	v966 = v162
	goto L11
L118:
	;
	v848 = v821 - int32(1)
	if v848 != 0 {
		v820 = v820 - int32(32)
		v821 = v848
		goto L116
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	goto L114
L122:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L123:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v899, int32(1))
	mBase = m.M
	v907 = m.ExcPending
	if v907 != 0 {
		goto L22
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v908 = int32(0)
	v911 = F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t(m, v908, v908, l3, l2)
	mBase = m.M
	v912 = m.ExcPending
	if v912 != 0 {
		goto L22
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v911
	v916 = F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m, l2, l3, v150, int32(14), l4, int32(13), v902)
	mBase = m.M
	v917 = m.ExcPending
	if v917 != 0 {
		goto L22
	} else {
		goto L128
	}
L128:
	;
	if v916 != 0 {
		v945 = v899
		v950 = v908
		v966 = v904
		goto L11
	} else {
		goto L129
	}
L129:
	;
	if v903 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v945 = v899
	v950 = v944
	v966 = v904
	goto L11
L131:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 20, 4)))
	if v920 == v902 {
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	switch v922&(v924-int32(1))&int32(65535) - int32(99) {
	case 0, 2:
		goto L135
	default:
		goto L136
	}
L134:
	;
	goto L133
L135:
	;
	v940 = F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t(m, v150, int32(13), l2, v902, int32(14), int32(1), l4)
	mBase = m.M
	v941 = m.ExcPending
	if v941 != 0 {
		goto L22
	} else {
		goto L138
	}
L136:
	;
	v932 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 2))))
	v935 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(4))), 0, 2))))
	if v932 == v935 {
		v945 = v899
		v950 = v922
		v966 = v904
		goto L11
	} else {
		goto L137
	}
L137:
	;
	goto L135
L138:
	;
	if v940 != 0 {
		goto L130
	} else {
		goto L139
	}
L139:
	;
	v945 = v899
	v950 = int32(0)
	v966 = v904
	goto L11
L140:
	;
	if v950 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4)))
	if v973 == int32(0) {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v973, int32(1))
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L22
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4))) = int32(0)
	goto L140
L144:
	;
	v1023 = int32(0)
	goto L1
L145:
	;
	goto L146
L146:
	;
	v985 = int32(0)
	v990 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v950, v102, v137, v985, int32(-1), v31+int32(36))
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L22
	} else {
		goto L147
	}
L147:
	;
	v992 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 2, 2))))
	v994 = v992 - int32(1)
	if v994 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v998 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990+v994<<(uint(int32(1))%32))), 4, 2))))
	v1001 = v998 & int32(16383)
	goto L150
L149:
	;
	v1001 = v985
	goto L150
L150:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950+v1001)), 0, 4)))
	v1010 = int32(8)
	if int32(base.Ui32((v1004^base.I32_rotr(v1004, int32(16)))&int32(-16711936))>>(uint(v1010)%32))^base.I32_rotr(v1004, v1010) == v103 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v1016 = v990
	goto L153
L152:
	;
	v1016 = int32(0)
	goto L153
L153:
	;
	v1023 = v1016
	goto L1
}
func F__Z25sel_col_prefetch_buf_freeP9sel_buf_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int64
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int64
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int64
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int64
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int64
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v224 int64
	_ = v224
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int64
	_ = v236
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v2 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v3 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, v3)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, v3)
		mBase = m.M
	} else {
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v16 != 0 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v17 == int32(0) {
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v21 == int32(0) {
			} else {
				v25 = F_malloc_usable_size(m, v17)
				mBase = m.M
				v28 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v25))
			}
		}
		F_dlfree(m, v17)
		mBase = m.M
	} else {
	}
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v30 != 0 {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v31 == int32(0) {
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v35 == int32(0) {
			} else {
				v39 = F_malloc_usable_size(m, v31)
				mBase = m.M
				v42 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v39))
			}
		}
		F_dlfree(m, v31)
		mBase = m.M
	} else {
	}
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v44 != 0 {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if v45 == int32(0) {
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v49 == int32(0) {
			} else {
				v53 = F_malloc_usable_size(m, v45)
				mBase = m.M
				v56 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v53))
			}
		}
		F_dlfree(m, v45)
		mBase = m.M
	} else {
	}
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v58 != 0 {
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v59 == int32(0) {
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v63 == int32(0) {
			} else {
				v67 = F_malloc_usable_size(m, v59)
				mBase = m.M
				v70 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v67))
			}
		}
		F_dlfree(m, v59)
		mBase = m.M
	} else {
	}
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v72 != 0 {
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		if v73 == int32(0) {
		} else {
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v77 == int32(0) {
			} else {
				v81 = F_malloc_usable_size(m, v73)
				mBase = m.M
				v84 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v81))
			}
		}
		F_dlfree(m, v73)
		mBase = m.M
	} else {
	}
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v86 != 0 {
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v87 == int32(0) {
		} else {
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v91 == int32(0) {
			} else {
				v95 = F_malloc_usable_size(m, v87)
				mBase = m.M
				v98 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v95))
			}
		}
		F_dlfree(m, v87)
		mBase = m.M
	} else {
	}
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v100 != 0 {
		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		if v101 == int32(0) {
		} else {
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v105 == int32(0) {
			} else {
				v109 = F_malloc_usable_size(m, v101)
				mBase = m.M
				v112 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v109))
			}
		}
		F_dlfree(m, v101)
		mBase = m.M
	} else {
	}
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v114 != 0 {
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		if v115 == int32(0) {
		} else {
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v119 == int32(0) {
			} else {
				v123 = F_malloc_usable_size(m, v115)
				mBase = m.M
				v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
			}
		}
		F_dlfree(m, v115)
		mBase = m.M
	} else {
	}
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v128 != 0 {
		v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
		if v129 == int32(0) {
		} else {
			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v133 == int32(0) {
			} else {
				v137 = F_malloc_usable_size(m, v129)
				mBase = m.M
				v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
			}
		}
		F_dlfree(m, v129)
		mBase = m.M
	} else {
	}
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v142 != 0 {
		v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		if v143 == int32(0) {
		} else {
			v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v147 == int32(0) {
			} else {
				v151 = F_malloc_usable_size(m, v143)
				mBase = m.M
				v154 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v151))
			}
		}
		F_dlfree(m, v143)
		mBase = m.M
	} else {
	}
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v156 != 0 {
		v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		if v157 == int32(0) {
		} else {
			v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v161 == int32(0) {
			} else {
				v165 = F_malloc_usable_size(m, v157)
				mBase = m.M
				v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
			}
		}
		F_dlfree(m, v157)
		mBase = m.M
	} else {
	}
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v170 != 0 {
		v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		if v171 == int32(0) {
		} else {
			v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v175 == int32(0) {
			} else {
				v179 = F_malloc_usable_size(m, v171)
				mBase = m.M
				v182 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v179))
			}
		}
		F_dlfree(m, v171)
		mBase = m.M
	} else {
	}
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	if v184 != 0 {
		v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		if v185 == int32(0) {
		} else {
			v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v189 == int32(0) {
			} else {
				v193 = F_malloc_usable_size(m, v185)
				mBase = m.M
				v196 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v193))
			}
		}
		F_dlfree(m, v185)
		mBase = m.M
	} else {
	}
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v198 != 0 {
		v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		if v199 == int32(0) {
		} else {
			v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v203 == int32(0) {
			} else {
				v207 = F_malloc_usable_size(m, v199)
				mBase = m.M
				v210 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v207))
			}
		}
		F_dlfree(m, v199)
		mBase = m.M
	} else {
	}
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if v212 != 0 {
		v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
		if v213 == int32(0) {
		} else {
			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v217 == int32(0) {
			} else {
				v221 = F_malloc_usable_size(m, v213)
				mBase = m.M
				v224 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v221))
			}
		}
		F_dlfree(m, v213)
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v229 == int32(0) {
		} else {
			v233 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v236 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v233))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}

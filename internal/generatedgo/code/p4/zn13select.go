package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13select_create7prepareER4ListI4ItemEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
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
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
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
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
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
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v237 int64
	_ = v237
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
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
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int64
	_ = v316
	var v321 int64
	_ = v321
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int64
	_ = v397
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int64
	_ = v540
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v612 int32
	_ = v612
	var v613 int64
	_ = v613
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v710 int32
	_ = v710
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v750 int64
	_ = v750
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v855 int64
	_ = v855
	var v859, v859__h uint64
	_, _ = v859, v859__h
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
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
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int64
	_ = v921
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	v21 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v15+int32(20), l1, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(0)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 3328, 4)))
	if v30&int32(1) != 0 {
		v43 = v28
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v45 = v15 + int32(16)
	v46 = m.G0
	v48 = v46 - int32(1616)
	m.G0 = v48
	v50, v50__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v48, int32(840), v50, v50__h)
	base.Simd_p_v128_store(m, v48, int32(864), v50, v50__h)
	base.Simd_p_v128_store(m, v48, int32(400), v50, v50__h)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v61 = v15 + int32(20)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 76, 4))) = v62
	v64 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4))) = v64
	base.MemoryFill(m, v48+int32(904), v64, int32(712))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 904, 4))) = v48 + int32(56)
	goto L9
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 9620, 4)))
	if v33 != int32(2) {
		v43 = v28
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v37 == int32(1) {
		v43 = v28
		goto L3
	} else {
		goto L6
	}
L6:
	;
	F__ZN3THD27binlog_start_trans_and_stmtEv(m, v28)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v43 = v42
	goto L3
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v515
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v515 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L9:
	;
	v76 = int32(8953159)
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, v43, v48+int32(56), v76, int32(0), v76, v76, int32(1))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v612 = int32(m.ExcTag)
	v613 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v48
	v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1088, 1))))
	if v616 == int32(1) {
		goto L161
	} else {
		goto L162
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 936, 4))) = v43
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1907, 1))))
	if v84&int32(1) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE(m, v89-int32(-64))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v103 = v61
	goto L17
L16:
	;
	goto L15
L17:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v107 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	if v128 != 0 {
		goto L141
	} else {
		goto L142
	}
L20:
	;
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1088, 1))))
	if v521 == int32(1) {
		goto L133
	} else {
		goto L134
	}
L21:
	;
	v515 = int32(0)
	goto L20
L22:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 200, 4)))
	v113 = m.T0[v112].(func(*base.Module, int32, int32, int32) int32)(m, v107, v108, v48+int32(904))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L11
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v139 = F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST(m, v136, v43, v137, v138)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L11
	} else {
		goto L38
	}
L25:
	;
	if v113 == int32(0) {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 112, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32) int32)(m, v107)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L11
	} else {
		goto L28
	}
L27:
	;
	goto L33
L28:
	;
	if v119 != int32(21) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v119 != 0 {
		v125 = int32(0)
		goto L27
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 152, 4)))
	v125 = v124
	goto L27
L32:
	;
	goto L31
L33:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	v128 = F_alloc_root(m, v126, int32(152))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	m.ExcPending = 0
	m.G0 = v48
	F__ZSt9terminatev(m)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L11
	} else {
		goto L37
	}
L36:
	;
	goto L19
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v141 = int32(0)
	if v139 != 0 {
		v515 = v141
		goto L20
	} else {
		goto L39
	}
L39:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 64, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	if v144 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v147 = v144
	v150 = v143
	goto L43
L41:
	;
	v173 = v142
	goto L42
L42:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v187 = F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db(m, v181, v173, v182+int32(28), v182+int32(20))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L11
	} else {
		goto L48
	}
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 112, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32) int32)(m, v157)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L11
	} else {
		goto L45
	}
L44:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v173 = v168
	goto L42
L45:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 312, 4)))
	m.T0[v163].(func(*base.Module, int32, int32))(m, v160, v147)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L11
	} else {
		goto L46
	}
L46:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	if v167 != 0 {
		v147 = v167
		v150 = v166
		goto L43
	} else {
		goto L47
	}
L47:
	;
	goto L44
L48:
	;
	if v187 != 0 {
		v515 = v141
		goto L20
	} else {
		goto L49
	}
L49:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 232, 4)))
	if v190 == int32(0) {
		v208 = v189
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v212 = l0 + int32(180)
	v214 = l0 + int32(196)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v217 = int32(0)
	v219 = F__Z26mysql_create_table_no_lockP3THDP16st_ddl_log_stateS2_P22Table_specification_stP10Alter_infoPbiP10TABLE_LIST(m, v43, v212, v214, v215, v216, v217, v217, v208)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L11
	} else {
		goto L54
	}
L51:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 148, 4)))
	if v193 == int32(0) {
		v208 = v189
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 128, 4)))
	if v197&int32(1) != 0 {
		v208 = v189
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 192, 4))) = v200
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 148, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 200, 4))) = v205
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v208 = v207
	goto L50
L54:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 148, 4))) = int32(0)
	if v219 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4))) = v308
	if v308 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L56:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 128, 4)))
	if v225&int32(1) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v231 = v48 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = v43
	v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 8))) = v237
	goto L62
L58:
	;
	goto L59
L59:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 148, 4))) = v298
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 144, 4))) = v300
	goto L55
L60:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 656, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 656, 4))) = int32(0)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v270 = F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m, v43, v269, v231)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L11
	} else {
		goto L67
	}
L62:
	;
	goto L63
L63:
	;
	v246 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 24, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 20, 4))) = int32(2155)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 16, 4))) = int32(31536000)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 380, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 384, 4)))
	if v251|v252 == v246 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 388, 4)))
	v259 = base.B2i32(v256 != int32(0))
	goto L66
L65:
	;
	v259 = int32(1)
	goto L66
L66:
	;
	v260 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 32, 4))) = v260
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 30, 2))) = uint16(v260)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 28, 1))) = uint8(v259)
	goto L60
L67:
	;
	if v270 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 140, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v278 != int32(2) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	goto L70
L70:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 656, 4))) = v266
	goto L55
L71:
	;
	F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc(m, v43, v273, v274+int32(20), v288, int32(20), int32(0))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L11
	} else {
		goto L75
	}
L72:
	;
	v288 = v274 + int32(28)
	goto L71
L73:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 28, 4)))
	if v281 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v288 = v272 + int32(28)
	goto L71
L75:
	;
	goto L70
L76:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16248, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 556, 4)))
	if v313 != int32(5) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 552, 4))) = int32(13)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 636, 4)))
	v340 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 636, 4))) = v340
	v346 = F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m, v43, v48+int32(52), v340, int32(0))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L11
	} else {
		goto L93
	}
L79:
	;
	v316 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 10064, 8))) = v316
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 10256, 8)))
	goto L84
L80:
	;
	goto L81
L81:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v214)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L11
	} else {
		goto L91
	}
L82:
	;
	goto L81
L84:
	;
	goto L85
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 10256, 8))) = v321 + v316
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16248, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 7536, 4)))
	if v329 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L82
L87:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 564, 1))))
	if v330 != 0 {
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v328, v316, v316, int32(0))
	mBase = m.M
	goto L86
L90:
	;
	goto L89
L91:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v212)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L11
	} else {
		goto L92
	}
L92:
	;
	goto L21
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v346
	if v346 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16248, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 556, 4)))
	if v462 != int32(5) {
		goto L121
	} else {
		goto L122
	}
L95:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 4, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 4, 4))) = v353
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v356 = F__ZN3THD21decide_logging_formatEP10TABLE_LIST(m, v43, v355)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L11
	} else {
		goto L96
	}
L96:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4))) = v352
	if v356 != 0 {
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 9620, 4)))
	if v361 != int32(2) {
		v370 = v360
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 636, 4))) = base.B2i32(v339 != int32(0))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 552, 4)))
	if v376 != 0 {
		v515 = v370
		goto L20
	} else {
		goto L103
	}
L99:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 552, 4)))
	if v365 != 0 {
		v370 = v360
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v367 = F__ZL24binlog_show_create_tableP3THDP5TABLEP22Table_specification_st(m, v43, v360, v366)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L11
	} else {
		goto L101
	}
L101:
	;
	if v367 != 0 {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
	v370 = v369
	goto L98
L103:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 4, 4)))
	v378 = int32(0)
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 370, 1))))
	if v382 == int32(1) {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
	v515 = v458
	goto L20
L105:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 1208, 1))))
	goto L104
L106:
	;
	v423 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 1208, 2))) = uint16(v423)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 32, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 48, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 4, 4)))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429<<(uint(int32(2))%32)+int32(27475920))), 2, 1))))
	if v434&int32(72) != 0 {
		v451 = int32(1)
		goto L118
	} else {
		goto L119
	}
L107:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 371, 1))))
	if v385 != 0 {
		goto L106
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v386 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 370, 1))) = uint8(v386)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 732, 1))))
	if v390 != v386 {
		v414 = v378
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L105
L111:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 371, 1))) = uint8(v414)
	if v414 == int32(0) {
		goto L105
	} else {
		goto L117
	}
L112:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 776, 4)))
	if v393 == int32(2) {
		v414 = v378
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 32, 4)))
	v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1904, 8)))
	if v397&int64(4398046511104) != int64(0) {
		v414 = v378
		goto L111
	} else {
		goto L114
	}
L114:
	;
	if v397&int64(262144) == int64(0) {
		v414 = v378
		goto L111
	} else {
		goto L115
	}
L115:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 9620, 4)))
	if v406 != int32(2) {
		v414 = v378
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	v414 = base.B2i32(v410 != int32(1))
	goto L111
L117:
	;
	goto L106
L118:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 1210, 1))) = uint8(v451)
	goto L105
L119:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 4, 4)))
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 16, 8)))
	if v439&int64(281474976710657) != int64(0) {
		v451 = int32(0)
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 112, 4)))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 10, 1))))
	v451 = base.B2i32(v445&int32(1) == int32(0))
	goto L118
L121:
	;
	v465 = m.G1
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465+int32(368))), 0, 4)))
	goto L124
L122:
	;
	goto L123
L123:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v475 != 0 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v469
	F_my_error(m, int32(1015), int32(0), v48)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L11
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	v476 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m, v43, v475)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L11
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 636, 4))) = base.B2i32(v339 != int32(0))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F__Z15drop_open_tableP3THDP5TABLEPK25st_mysql_const_lex_stringS5_(m, v43, v480, v485+int32(20), v485+int32(28))
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L11
	} else {
		goto L130
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(0)
	goto L128
L130:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v214)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L11
	} else {
		goto L131
	}
L131:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v212)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L11
	} else {
		goto L132
	}
L132:
	;
	goto L21
L133:
	;
	v524 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1088, 1))) = uint8(v524)
	goto L136
L134:
	;
	goto L135
L135:
	;
	m.G0 = v48 + int32(1616)
	goto L8
L136:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1072, 4)))
	F_my_free(m, v526)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	goto L135
L138:
	;
	m.ExcPending = 0
	m.G0 = v48
	F__ZSt9terminatev(m)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L11
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L141:
	;
	v538 = F__ZN17Column_definitionC2EP3THDP5FieldS3_(m, v128, v43, v113, v125)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L11
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	if v125 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 132, 4))) = v113
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 124, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 116, 8))) = v540
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 44, 4)))
	v546 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 149, 1))) = uint8(v546)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 140, 4))) = v545
	goto L143
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 104, 4))) = int32(0)
	v567 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 68, 2))))
	if v567&int32(1) != 0 {
		goto L150
	} else {
		goto L151
	}
L146:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 132, 4)))
	if v554 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 12, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 284, 4)))
	v560 = m.T0[v559].(func(*base.Module, int32) int32)(m, v557)
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L11
	} else {
		goto L148
	}
L148:
	;
	if v560 != 0 {
		goto L145
	} else {
		goto L149
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 100, 4))) = int32(0)
	goto L145
L150:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 68, 4))) = v570 & int32(-2)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	goto L153
L153:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	v577 = F_alloc_root(m, v575, int32(8))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if v577 != 0 {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	m.ExcPending = 0
	m.G0 = v48
	F__ZSt9terminatev(m)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L11
	} else {
		goto L157
	}
L156:
	;
	goto L154
L157:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 4, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4))) = int32(18586424)
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4))) = v577
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 68, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 68, 4))) = v591
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 72, 4))) = v593 + int32(1)
	v103 = v106
	goto L17
L159:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4))) = int32(0)
	v103 = v106
	goto L17
L161:
	;
	v619 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1088, 1))) = uint8(v619)
	goto L164
L162:
	;
	goto L163
L163:
	;
	{
		m.ExcTag = uint32(v612)
		m.ExcVals[0] = uint64(v613)
		m.ExcPending = 1
	}
	goto L1
L164:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1072, 4)))
	F_my_free(m, v621)
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	goto L163
L166:
	;
	m.ExcPending = 0
	m.G0 = v48
	F__ZSt9terminatev(m)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L1
	} else {
		goto L168
	}
L167:
	;
	goto L165
L168:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L169:
	;
	m.G0 = v15 + int32(32)
	return v941
L170:
	;
	v635 = int32(-1)
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 328, 1))))
	if v636&int32(16) == int32(0) {
		v941 = v635
		goto L169
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 128, 4)))
	if v661&int32(1) != 0 {
		goto L175
	} else {
		goto L176
	}
L173:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 140, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397900, 0, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 48, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 3328, 4)))
	F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb(m, v641, v642+int32(20), v642+int32(28), v632+int32(36), base.B2i32(v649 == v651), v632+int32(12), v656&int32(1))
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L1
	} else {
		goto L174
	}
L174:
	;
	v941 = v635
	goto L169
L175:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 148, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4)))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 852, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 848, 4)))
	if v669 != 0 {
		goto L178
	} else {
		goto L179
	}
L176:
	;
	goto L177
L177:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	if v676 != 0 {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 852, 4))) = v668
	goto L180
L179:
	;
	goto L180
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 4))) = v669
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v667
	goto L177
L181:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 128, 4)))
	if v678&int32(1) != 0 {
		goto L184
	} else {
		goto L185
	}
L182:
	;
	goto L183
L183:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4)))
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 588, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if base.Ui32(v692) < base.Ui32(v693) {
		goto L187
	} else {
		goto L188
	}
L184:
	;
	v686 = l0 + int32(164)
	goto L186
L185:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v686 = v683 + int32(228)
	goto L186
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v686
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4))) = v676
	goto L183
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(1)
	F_my_error(m, int32(1136), int32(0), v15)
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L1
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v702 + v692<<(uint(int32(2))%32)
	if v693 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v941 = int32(-1)
	goto L169
L191:
	;
	v710 = v693
	goto L194
L192:
	;
	v760 = v690
	goto L193
L193:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 128, 4))) = v771
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4)))
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 424, 4)))
	if v775 != 0 {
		goto L200
	} else {
		goto L201
	}
L194:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v723 = v719 - int32(4)
	goto L196
L195:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v760 = v758
	goto L193
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v723
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4)))
	v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 89, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v738) {
		v723 = v723 - int32(4)
		goto L196
	} else {
		goto L198
	}
L197:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 340, 4)))
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4)))
	v744 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 100, 2))))
	v749 = v743 + int32(base.Ui32(v744)>>(uint(int32(3))%32))&int32(8184)
	v750 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 8))) = v750 | int64(1)<<(uint(base.I64_extend_i32_u(v744))%64)
	v757 = v710 - int32(1)
	if v757 != 0 {
		v710 = v757
		goto L194
	} else {
		goto L199
	}
L198:
	;
	goto L197
L199:
	;
	goto L195
L200:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 36, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 288, 4)))
	base.MemoryCopy(m, v776, v777, v775)
	goto L202
L201:
	;
	goto L202
L202:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 10072, 8))) = int64(0)
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v785 = int32(0)
	v789 = (v783 | base.B2i32(v784 != v785)) & int32(1)
	if v789 == v785 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v810 = int32(1)
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	v813 = F__ZN7handler18prepare_for_modifyEbb(m, v811, v810, v789)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L1
	} else {
		goto L209
	}
L204:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 0, 4)))
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 340, 4)))
	v796 = m.T0[v795].(func(*base.Module, int32, int32) int32)(m, v792, int32(25))
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L1
	} else {
		goto L205
	}
L205:
	;
	v798 = int32(1)
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	v800 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 17, 1))))
	if v800&v798 == int32(0) {
		goto L203
	} else {
		goto L206
	}
L206:
	;
	v806 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v799, int32(0))
	mBase = m.M
	v807 = m.ExcPending
	if v807 != 0 {
		goto L1
	} else {
		goto L207
	}
L207:
	;
	if v806 != 0 {
		v941 = v798
		goto L169
	} else {
		goto L208
	}
L208:
	;
	goto L203
L209:
	;
	if v813 != 0 {
		v941 = v810
		goto L169
	} else {
		goto L210
	}
L210:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v815 == int32(1) {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 232, 4)))
	if int32(1) < v845 {
		v898 = v844
		goto L222
	} else {
		goto L223
	}
L212:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 140, 4)))
	if v819 != 0 {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	v832 = v815
	goto L214
L214:
	;
	if v832 != int32(2) {
		goto L211
	} else {
		goto L220
	}
L215:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 16, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 20, 4)))
	if v820|v821 != 0 {
		goto L211
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 4, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 340, 4)))
	v827 = m.T0[v826].(func(*base.Module, int32, int32) int32)(m, v823, int32(37))
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L1
	} else {
		goto L219
	}
L218:
	;
	goto L217
L219:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v832 = v829
	goto L214
L220:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 4, 4)))
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 0, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 340, 4)))
	v840 = m.T0[v839].(func(*base.Module, int32, int32) int32)(m, v836, int32(41))
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L1
	} else {
		goto L221
	}
L221:
	;
	goto L211
L222:
	;
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v901 != 0 {
		goto L232
	} else {
		goto L233
	}
L223:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4)))
	v850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 733, 1))))
	if v850 != 0 {
		v898 = v844
		goto L222
	} else {
		goto L224
	}
L224:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 648, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 644, 4)))
	if v851 != v852 {
		v898 = v844
		goto L222
	} else {
		goto L225
	}
L225:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 4, 4)))
	v855 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 1024, 8))) = v855
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 24, 8))) = v855
	v859, v859__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v854, int32(1032), v859, v859__h)
	base.Simd_p_v128_store(m, v854, int32(1048), v859, v859__h)
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 4)))
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 724, 4)))
	m.T0[v868].(func(*base.Module, int32, int64, int32))(m, v854, v855, int32(0))
	mBase = m.M
	v870 = m.ExcPending
	if v870 != 0 {
		goto L1
	} else {
		goto L226
	}
L226:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 48, 4)))
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4080, 4)))
	if v873 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 4, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4058, 4)))
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 0, 4)))
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 340, 4)))
	v887 = m.T0[v886].(func(*base.Module, int32, int32) int32)(m, v877, int32(base.Ui32(v878)>>(uint(int32(12))%32))&int32(1)+int32(51))
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L1
	} else {
		goto L230
	}
L228:
	;
	goto L229
L229:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 4, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 340, 4)))
	v895 = m.T0[v894].(func(*base.Module, int32, int32) int32)(m, v891, int32(14))
	mBase = m.M
	v896 = m.ExcPending
	if v896 != 0 {
		goto L1
	} else {
		goto L231
	}
L230:
	;
	goto L229
L231:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v898 = v897
	goto L222
L232:
	;
	v908 = int32(0)
	goto L234
L233:
	;
	v903 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 1882, 1))))
	v908 = base.B2i32(v903&int32(96) != int32(0))
	goto L234
L234:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 10460, 1))) = uint8(v908)
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v914 = F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST(m, v911, v912, v913)
	mBase = m.M
	v915 = m.ExcPending
	if v915 != 0 {
		goto L1
	} else {
		goto L235
	}
L235:
	;
	if v914 != 0 {
		v941 = int32(1)
		goto L169
	} else {
		goto L236
	}
L236:
	;
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	F__ZN5TABLE30mark_columns_needed_for_insertEv(m, v916)
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L1
	} else {
		goto L237
	}
L237:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v921 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 376, 8))) = v921
	v923 = int32(0)
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 0, 4)))
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 776, 4)))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 140, 4)))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v937 = F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_(m, v924, v925, v926, l0+int32(56), base.B2i32(v930 == int32(1)), base.B2i32(v933 != v923), v936)
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L1
	} else {
		goto L238
	}
L238:
	;
	v941 = v923
	goto L169
}
func F__ZN13select_create8send_eofEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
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
	var v52 int32
	_ = v52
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
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int64
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int64
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int64
	_ = v255
	var v257 int64
	_ = v257
	var v259 int64
	_ = v259
	var v264 int32
	_ = v264
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 552, 4)))
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 9936, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v19 | int32(2)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10446, 1))))
	if v25 == int32(1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v28 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2454, 1))) = uint8(v28)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = v30
	goto L6
L5:
	;
	v31 = v24
	goto L6
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 9620, 4)))
	if v32 != int32(2) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v35 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v47 = int32(1)
	v49 = F__ZN13select_insert11prepare_eofEb(m, l0, v47)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L13
	} else {
		goto L17
	}
L10:
	;
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, l0+int32(180), int32(1))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, l0+int32(196))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L13
	} else {
		goto L15
	}
L13:
	;
	return int32(0)
L14:
	;
	goto L12
L15:
	;
	goto L9
L16:
	;
	m.G0 = v12 + int32(80)
	return v353
L17:
	;
	if v49 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 44, 4)))
	m.T0[v52].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L13
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 552, 4)))
	if v57 != 0 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v353 = v47
	goto L16
L22:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 44, 4)))
	m.T0[v348].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L13
	} else {
		goto L107
	}
L23:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, l0+int32(196))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L13
	} else {
		goto L88
	}
L24:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 336, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 340, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 212, 4)))
	if v61 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 9608, 8))) = v192
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 9608, 8)))
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, l0+int32(180), v197)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L13
	} else {
		goto L71
	}
L27:
	;
	if v121 != 0 {
		goto L47
	} else {
		goto L48
	}
L28:
	;
	v121 = int32(0)
	goto L27
L29:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v64 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v69 = v64
	goto L31
L31:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 848, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 340, 4)))
	if v59 == v77 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L28
L33:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 336, 4)))
	v80 = int32(0)
	if v59 == v80 {
		v104 = v80
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	if v76 != 0 {
		v69 = v76
		goto L31
	} else {
		goto L46
	}
L36:
	;
	if v104 == int32(0) {
		v121 = v69
		goto L27
	} else {
		goto L45
	}
L37:
	;
	goto L36
L38:
	;
	v85 = v79
	v86 = v58
	v87 = v59
	goto L39
L39:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v91 == v92 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v104 = v91 - v92
	goto L37
L41:
	;
	v94 = int32(1)
	v99 = v87 - v94
	if v99 != 0 {
		v85 = v85 + v94
		v86 = v86 + v94
		v87 = v99
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	v104 = v80
	goto L37
L45:
	;
	goto L35
L46:
	;
	goto L32
L47:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 168, 4)))
	if v129 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 212, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 848, 4))) = v172
	if v172 != 0 {
		goto L67
	} else {
		goto L68
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v155
	F_my_error(m, int32(1050), int32(0), v12)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L13
	} else {
		goto L64
	}
L51:
	;
	v155 = int32(8953159)
	goto L50
L52:
	;
	goto L53
L53:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 172, 4)))
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 184, 1))))
	if v134 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v133)), 0, 1))))
	if v138 == int32(0) {
		v155 = v129
		goto L50
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v142 = v128 + int32(168)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 176, 4)))
	if base.Ui32(v143) <= base.Ui32(v133) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L56
L58:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v155 = v154
	goto L50
L59:
	;
	v147 = F__ZN13Binary_string11realloc_rawEm(m, v142, v133+int32(1))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L13
	} else {
		goto L62
	}
L60:
	;
	v150 = v129
	goto L61
L61:
	;
	v152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v133)), 0, 1))) = uint8(v152)
	goto L58
L62:
	;
	if v147 != 0 {
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v150 = v149
	goto L61
L64:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 44, 4)))
	m.T0[v164].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L13
	} else {
		goto L65
	}
L65:
	;
	v353 = int32(1)
	goto L16
L66:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 552, 4)))
	if v181 != 0 {
		goto L23
	} else {
		goto L70
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 852, 4))) = v169 + int32(848)
	goto L69
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 852, 4))) = v171
	goto L66
L70:
	;
	goto L26
L71:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 9608, 8)))
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, l0+int32(196), v203)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L13
	} else {
		goto L72
	}
L72:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v207 = F__Z17trans_commit_stmtP3THD(m, v206)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L13
	} else {
		goto L73
	}
L73:
	;
	if v207 != 0 {
		goto L22
	} else {
		goto L74
	}
L74:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 1907, 1))))
	if v210&int32(2) != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v216 = v209
	goto L77
L76:
	;
	v213 = F__Z21trans_commit_implicitP3THD(m, v209)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L13
	} else {
		goto L78
	}
L77:
	;
	v217 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 9608, 8))) = v217
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 8))) = v217
	v221, v221__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(52), v221, v221__h)
	base.Simd_p_v128_store(m, v12, int32(36), v221, v221__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(8774301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4))) = int32(0)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 140, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397900, 0, 4)))
	v237 = base.B2i32(v234 == v236)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))) = uint8(v237)
	if v234 == v236 {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	if v213 != 0 {
		goto L22
	} else {
		goto L79
	}
L79:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v216 = v215
	goto L77
L80:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v255
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = v257
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = v259
	F__Z14backup_log_ddlPK15backup_log_info(m, v12+int32(4))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L13
	} else {
		goto L87
	}
L81:
	;
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 8))) = v240
	goto L80
L82:
	;
	goto L83
L83:
	;
	switch v234 {
	case 0:
		v249 = int32(8749734)
		goto L84
	case 1:
		goto L85
	default:
		goto L86
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v249
	v251 = F_strlen(m, v249)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v251
	goto L80
L85:
	;
	v249 = int32(8722237)
	goto L84
L86:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243<<(uint(int32(2))%32))), 27460256, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v249 = v247
	goto L84
L87:
	;
	goto L23
L88:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, l0+int32(180))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L13
	} else {
		goto L89
	}
L89:
	;
	v282 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v282)
	F__ZN13select_insert14send_ok_packetEv(m, l0)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L13
	} else {
		goto L90
	}
L90:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v286 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v353 = int32(0)
	goto L16
L92:
	;
	goto L93
L93:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	v291 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v291
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 192, 4)))
	if v297 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 664, 4))) = v299
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v303 = v301 + int32(10564)
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 192, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 224, 4)))
	v309 = F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m, v307, v290, int32(0))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L13
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v344 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m, v343, v290)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L13
	} else {
		goto L106
	}
L97:
	;
	if v309 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 224, 4))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 148, 4))) = v306
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 556, 4))) = v313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 148, 4))) = v305
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 8, 4))) = v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v305
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 40, 4))) = v305 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4))) = int32(0)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 48, 4))) = v324 + int32(1)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 664, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 552, 4)))
	if int32(6) < v331 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L100
L100:
	;
	if v309 != 0 {
		v353 = v291
		goto L16
	} else {
		goto L105
	}
L101:
	;
	v334 = int32(8)
	goto L103
L102:
	;
	v334 = int32(3)
	goto L103
L103:
	;
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v328, v334)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L13
	} else {
		goto L104
	}
L104:
	;
	goto L100
L105:
	;
	goto L96
L106:
	;
	v353 = v291
	goto L16
L107:
	;
	v353 = int32(1)
	goto L16
}
func F__ZN13select_insert11prepare_eofEb(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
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
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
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
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v177 int64
	_ = v177
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int64
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int64
	_ = v307
	var v308 int64
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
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
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int64
	_ = v362
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	v11 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 9620, 4)))
	if v15 != int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10404, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 232, 4)))
	if v36 <= int32(1) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8)))
	if v23&int64(281474976710657) != int64(0) {
		v34 = int32(0)
		goto L1
	} else {
		goto L5
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1208, 1))))
	if v18 != int32(1) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1210, 1))))
	v34 = v21
	goto L1
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10, 1))))
	v34 = base.B2i32(v29&int32(1) == int32(0))
	goto L1
L6:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 404, 4)))
	if v56 != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v39 = F__ZN7handler18ha_end_bulk_insertEv(m, v13)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v44 = v14
	goto L9
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16248, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4)))
	if v48 != int32(5) {
		v53 = int32(0)
		goto L6
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v39 != 0 {
		v53 = v39
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v44 = v43
	goto L9
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v53 = v51
	goto L6
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v343
	return int32(1)
L15:
	;
	return int32(1)
L16:
	;
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 352, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 404, 4))) = v57
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 644, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if v53 <= int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	if v63 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10460, 1))))
	v69 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10460, 1))) = uint8(v69)
	goto L25
L22:
	;
	v111 = v53
	goto L23
L23:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 340, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32) int32)(m, v115, int32(26))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L10
	} else {
		goto L34
	}
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10460, 1))) = uint8(v68)
	v111 = v76
	goto L23
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 340, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32) int32)(m, v72, int32(53))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v100 = int32(m.ExcTag)
	v101 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10460, 1))) = uint8(v68)
	{
		m.ExcTag = uint32(v100)
		m.ExcVals[0] = uint64(v101)
		m.ExcPending = 1
	}
	goto L10
L28:
	;
	if v76 != int32(121) {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v83 = F__ZN7handler11get_dup_keyEi(m, v81, int32(121))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	if v83 < int32(0) {
		goto L24
	} else {
		goto L31
	}
L31:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 644, 4)))
	if base.Ui32(v89) <= base.Ui32(v83) {
		goto L24
	} else {
		goto L32
	}
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 112, 4)))
	F__Z18print_keydup_errorP5TABLEP6st_keym(m, v87, v91+v83*int32(120))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L27
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 340, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32, int32) int32)(m, v122, int32(38))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L10
	} else {
		goto L35
	}
L35:
	;
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if v128 != int64(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 9936, 4)))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 28, 1))))
	if v147 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v138 = int32(1)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	F__ZN11Query_cache10invalidateEP3THDP5TABLEc(m, v139, v140, v138)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L10
	} else {
		goto L41
	}
L38:
	;
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	if v131 != int64(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	if v134 != int64(0) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v144 = int32(0)
	goto L36
L41:
	;
	v144 = v138
	goto L36
L42:
	;
	v150 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 12, 1))) = uint8(v150)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 9936, 4)))
	v154 = v153
	goto L44
L43:
	;
	v154 = v146
	goto L44
L44:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4))) = v155 | v156&int32(8)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v162 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4, 4)))
	F__ZN7handler25ha_release_auto_incrementEv(m, v397)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L10
	} else {
		goto L133
	}
L46:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	if v352 != 0 {
		goto L129
	} else {
		goto L130
	}
L47:
	;
	if v144 == int32(0) {
		goto L45
	} else {
		goto L124
	}
L48:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 636, 4)))
	if v167 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v111 != 0 {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	if l1 == int32(0) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 552, 4)))
	if v172 == int32(0) {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2008, 8)))
	v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2320, 4))))
	if int64(base.Ui64(v176)>>(uint(v177)%64))&int64(1) == int64(0) {
		goto L47
	} else {
		goto L53
	}
L53:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397908, 0, 4)))
	if v184 == int32(0) {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 10446, 1))))
	if v187 != int32(1) {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	goto L49
L56:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 76, 4)))
	v278 = m.T0[v277].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L10
	} else {
		goto L96
	}
L57:
	;
	if l1 != 0 {
		goto L47
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16248, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 556, 4)))
	if v232 == int32(5) {
		goto L77
	} else {
		goto L78
	}
L60:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 9936, 4)))
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 1))))
	if v193 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1908, 1))))
	if v196&int32(16) == int32(0) {
		goto L47
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v201 = int32(0)
	if base.B2i32(v35 == v201) == v201 {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	goto L63
L65:
	;
	v274 = v229
	goto L56
L66:
	;
	v229 = v226
	goto L65
L67:
	;
	v224 = F__ZN3THD12killed_errnoEv(m, v191)
	mBase = m.M
	v226 = v224
	goto L66
L68:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 10404, 4)))
	if v205&int32(-2) != int32(2) {
		goto L67
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v210 = int32(0)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 16248, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 556, 4)))
	if v212 != int32(5) {
		v226 = v210
		goto L66
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 4)))
	if v215 == int32(0) {
		v226 = v210
		goto L66
	} else {
		goto L73
	}
L73:
	;
	__sv1, __sv1__h = base.Simd_p_fx133(m, v215, 0x5250000041d, 0x787000004a0)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v223 = int32(0)
	goto L76
L75:
	;
	v223 = v215
	goto L76
L76:
	;
	v229 = v223
	goto L65
L77:
	;
	v235 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 544, 8))) = v235
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 8))) = v235
	v239 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 17, 2))) = uint16(v239)
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 564, 1))))
	if v241 == v239 {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	goto L79
L79:
	;
	v258 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 10464, 1))) = uint8(v258)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 10404, 4)))
	if v261 == int32(2) {
		goto L87
	} else {
		goto L88
	}
L80:
	;
	goto L79
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 536, 8))) = int64(0)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 688, 4)))
	v249 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 80, 4))) = v249
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 16, 1))) = uint8(v249)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 560, 4)))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 564, 1))))
	if v255 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v256 = v253
	goto L86
L85:
	;
	v256 = v249
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 556, 4))) = v256
	goto L80
L87:
	;
	F__ZN3THD12reset_killedEv(m, v230)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L10
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v266 = m.G1
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(368))), 0, 4)))
	goto L91
L90:
	;
	goto L89
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = int32(0)
	v274 = v258
	goto L56
L92:
	;
	goto L118
L93:
	;
	v334 = v275 + int32(9620)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 9620, 4)))
	if v332 == int32(0) {
		v342 = v334
		v343 = v335
		goto L92
	} else {
		goto L116
	}
L94:
	;
	v293 = int32(1)
	if v34&v293 != 0 {
		v321 = v293
		goto L102
	} else {
		goto L103
	}
L95:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 9620, 4)))
	v342 = v275 + int32(9620)
	v343 = v292
	goto L92
L96:
	;
	if v278 != 0 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 1908, 1))))
	if v281&int32(16) == int32(0) {
		goto L95
	} else {
		goto L98
	}
L98:
	;
	v287 = F_thd_get_ha_data(m, v280, int32(27471048))
	mBase = m.M
	goto L99
L99:
	;
	if v287 != 0 {
		goto L94
	} else {
		goto L100
	}
L100:
	;
	v332 = int32(1)
	goto L93
L101:
	;
	if v324 != 0 {
		goto L113
	} else {
		goto L114
	}
L102:
	;
	v324 = v321
	goto L101
L103:
	;
	v298 = F_thd_get_ha_data(m, v280, int32(27471048))
	mBase = m.M
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 9620, 4)))
	if v299 == int32(2) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v324 = int32(0)
	goto L101
L105:
	;
	goto L106
L106:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 2455, 1))))
	if v303 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v324 = int32(0)
	goto L101
L108:
	;
	goto L109
L109:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 496, 4)))
	if v305 != 0 {
		v321 = v293
		goto L102
	} else {
		goto L110
	}
L110:
	;
	v307 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 528, 4))))
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 272, 8)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 312, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 304, 4)))
	if v307 == v308+base.I64_extend_i32_s(v309-v310) {
		v321 = int32(0)
		goto L102
	} else {
		goto L111
	}
L111:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 500, 1))))
	v321 = base.B2i32(v315&int32(10) != int32(0))
	goto L102
L112:
	;
	v332 = base.B2i32(v329 == int32(0))
	goto L93
L113:
	;
	v327 = int32(496)
	goto L115
L114:
	;
	v327 = int32(232)
	goto L115
L115:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v327)), 0, 4)))
	goto L112
L116:
	;
	if v335 == int32(1) {
		v342 = v334
		v343 = v335
		goto L92
	} else {
		goto L117
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = int32(1)
	v342 = v334
	v343 = v335
	goto L92
L118:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v346 = int32(0)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 64, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 68, 4)))
	v352 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, v345, v346, v347, v348, v34&int32(1), v346, v274)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v361 = int32(m.ExcTag)
	v362 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v343
	{
		m.ExcTag = uint32(v361)
		m.ExcVals[0] = uint64(v362)
		m.ExcPending = 1
	}
	goto L10
L121:
	;
	if v352 <= int32(0) {
		goto L46
	} else {
		goto L122
	}
L122:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 4, 4)))
	F__ZN7handler25ha_release_auto_incrementEv(m, v357)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L120
	} else {
		goto L123
	}
L123:
	;
	goto L14
L124:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 552, 4)))
	if v372 == int32(0) {
		goto L45
	} else {
		goto L125
	}
L125:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 636, 4)))
	if v375 != int32(1) {
		goto L45
	} else {
		goto L126
	}
L126:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 4, 4)))
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 369, 1))))
	if v379 != int32(1) {
		goto L45
	} else {
		goto L127
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 636, 4))) = int32(2)
	goto L45
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v343
	goto L45
L129:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 552, 4)))
	if v386 != 0 {
		goto L128
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 636, 4))) = int32(1)
	goto L128
L132:
	;
	goto L131
L133:
	;
	if v111 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	return int32(0)
L135:
	;
	goto L136
L136:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 40, 4)))
	m.T0[v408].(func(*base.Module, int32, int32, int32))(m, v405, v111, int32(0))
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L10
	} else {
		goto L137
	}
L137:
	;
	goto L15
}

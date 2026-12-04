package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_json_norm_value_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v17 = int32(3200)
	v20 = F_init_dynamic_array2(m, v2, v10+int32(20), int32(12), v2, v17, v17, int32(65552))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if v20 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l0
	v31 = F_insert_dynamic(m, v10+int32(20), v10+int32(8))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	m.G0 = v10 + int32(48)
	return
L6:
	;
	goto L7
L7:
	;
	v41 = v10 + int32(20)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v43 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	F_delete_dynamic(m, v10+int32(20))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L1
	} else {
		goto L46
	}
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v56
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v58
	v60 = base.I32_wrap_i64(v58)
	if v60 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v55 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v48 = v43 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	v55 = v50 + v51*v48
	goto L9
L13:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if v190 != 0 {
		goto L7
	} else {
		goto L45
	}
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v63 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	switch v64 - int32(1) {
	case 0:
		goto L22
	case 1:
		goto L21
	case 2:
		goto L20
	case 3:
		goto L19
	default:
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(1)
	v100 = F_insert_dynamic(m, v10+int32(20), v10+int32(8))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L1
	} else {
		goto L27
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
	goto L13
L19:
	;
	F_dynstr_free(m, v60+int32(4))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L1
	} else {
		goto L26
	}
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	F_my_free(m, v79)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L25
	}
L21:
	;
	F_delete_dynamic(m, v60+int32(4))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	F_delete_dynamic(m, v60+int32(4))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
	goto L13
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
	goto L13
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
	goto L13
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = int32(0)
	goto L18
L27:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	switch v102 - int32(1) {
	case 0:
		goto L31
	case 1:
		goto L30
	case 2:
		goto L29
	case 3:
		goto L28
	default:
		goto L13
	}
L28:
	;
	F_dynstr_free(m, v60+int32(4))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L44
	}
L29:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	F_my_free(m, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L1
	} else {
		goto L43
	}
L30:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v143 == int32(0) {
		goto L13
	} else {
		goto L38
	}
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v105 == int32(0) {
		goto L13
	} else {
		goto L32
	}
L32:
	;
	v112 = int32(4)
	v113 = int32(0)
	goto L33
L33:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v118 = v117 + v112
	v120 = v118 - int32(4)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	F_my_free(m, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L1
	} else {
		goto L35
	}
L34:
	;
	goto L13
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v118 + int32(4)
	v137 = F_insert_dynamic(m, v10+int32(20), v10+int32(8))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v140 = v113 + int32(1)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if base.Ui32(v140) < base.Ui32(v141) {
		v112 = v112 + int32(40)
		v113 = v140
		goto L33
	} else {
		goto L37
	}
L37:
	;
	goto L34
L38:
	;
	v146 = int32(0)
	v150 = v146
	v151 = v146
	goto L39
L39:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v150 + v155
	v166 = F_insert_dynamic(m, v10+int32(20), v10+int32(8))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L1
	} else {
		goto L41
	}
L40:
	;
	goto L13
L41:
	;
	v169 = v151 + int32(1)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if base.Ui32(v169) < base.Ui32(v170) {
		v150 = v150 + int32(32)
		v151 = v169
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 8))) = int64(0)
	goto L13
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = int32(0)
	goto L13
L45:
	;
	goto L8
L46:
	;
	goto L5
}
func F_json_normalize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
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
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v409 int32
	_ = v409
	var v412, v412__h uint64
	_, _ = v412, v412__h
	var v416, v416__h uint64
	_, _ = v416, v416__h
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v533 int32
	_ = v533
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v618 int32
	_ = v618
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v690 int64
	_ = v690
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v740 int32
	_ = v740
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v779 int32
	_ = v779
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v833 int32
	_ = v833
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v889 int64
	_ = v889
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v1009 int32
	_ = v1009
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1066 int32
	_ = v1066
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1104 int32
	_ = v1104
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1130 int32
	_ = v1130
	var v1157 int32
	_ = v1157
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1180 int32
	_ = v1180
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1206 int32
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1217 int32
	_ = v1217
	var v1225 int32
	_ = v1225
	v7 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(368)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v7
	v24, v24__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(24), v24, v24__h)
	base.Simd_p_v128_store(m, v20, int32(8), v24, v24__h)
	if l3 == int32(18486768) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v20 + int32(368)
	return v1225
L2:
	;
	F_my_free(m, v1208)
	mBase = m.M
	v1217 = m.ExcPending
	if v1217 != 0 {
		goto L6
	} else {
		goto L270
	}
L3:
	;
	v54 = l2
	v57 = v7
	v58 = l1
	goto L5
L4:
	;
	v32 = int32(1)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18486856, 0, 4)))
	v37 = v34*l2 + v32
	v39 = F_my_malloc(m, v37, int32(65552))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v59, v59__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(8), v59, v59__h)
	base.Simd_p_v128_store(m, v20, int32(24), v59, v59__h)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 100, 4)))
	v66 = int32(18486768)
	v68 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = v66
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18486768, 104, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v54 + v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v72
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 100, 4))) = int32(15991112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 4))) = v68
	goto L14
L6:
	;
	return int32(0)
L7:
	;
	if v39 == int32(0) {
		v1225 = v32
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v37 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	base.MemoryFill(m, v39, int32(0), v37)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v50 = F_my_convert(m, v39, v37, int32(18486768), l1, l2, l3, v20+int32(44))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
	if v52 != 0 {
		v1206 = v32
		v1208 = v39
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v53 = F_strlen(m, v39)
	mBase = m.M
	v54 = v53
	v57 = v39
	v58 = v39
	goto L5
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 100, 4))) = v65
	v87 = F_json_read_value(m, l4)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L6
	} else {
		goto L16
	}
L15:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v628 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L16:
	;
	if v87 != 0 {
		v618 = v68
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v91 = F_json_norm_value_init(m, v20+int32(8), l4)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if base.Ui32(v93-int32(1)) < base.Ui32(int32(2)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+int32(4))), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+int32(20))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 316, 4))) = v20 + int32(8)
	if v103 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	goto L147
L22:
	;
	base.MemoryCopy(m, v100, v20+int32(316), v103)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v112 = int32(0)
	v115 = F_init_dynamic_string(m, v20+int32(320), v112, v112, v112)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	if v115 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v120 = v20 + int32(56)
	v122 = l5 + int32(20)
	v126 = int32(0)
	goto L31
L27:
	;
	goto L28
L28:
	;
	F_dynstr_free(m, v20+int32(320))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L6
	} else {
		goto L146
	}
L29:
	;
	F_dynstr_free(m, v20+int32(320))
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L6
	} else {
		goto L145
	}
L30:
	;
	F_json_norm_value_free(m, v20+int32(48))
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L6
	} else {
		goto L144
	}
L31:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4)))
	switch v141 {
	case 0:
		goto L35
	case 1:
		goto L36
	default:
		v533 = v126
		goto L33
	case 3, 5:
		goto L34
	}
L32:
	;
	F_dynstr_free(m, v20+int32(320))
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L6
	} else {
		goto L143
	}
L33:
	;
	v548 = F_json_scan_next(m, l4)
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L6
	} else {
		goto L141
	}
L34:
	;
	v533 = v126 - int32(1)
	goto L33
L35:
	;
	v473 = l5 + int32(4)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+v126<<(uint(int32(2))%32))), 0, 4)))
	v479 = F_json_read_value(m, l4)
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L6
	} else {
		goto L127
	}
L36:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 312, 4))) = int32(0)
	v146 = l5 + int32(4)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v126<<(uint(int32(2))%32))), 0, 4)))
	goto L37
L37:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v170 = F_json_read_keyname_chr(m, l4)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L6
	} else {
		goto L39
	}
L38:
	;
	v175 = v20 + int32(320)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 4)))
	v178 = v176 - v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v178
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v178)), 0, 1))) = uint8(v182)
	v186 = v169 - v142
	v188 = base.B2i32(base.Ui32(v186) < base.Ui32(int32(257)))
	if base.Ui32(v186) < base.Ui32(int32(257)) {
		v196 = v20 + int32(48)
		goto L42
	} else {
		goto L43
	}
L39:
	;
	if v170 == int32(0) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v218 = F_json_read_value(m, l4)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L6
	} else {
		goto L57
	}
L42:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v200 = F_json_unescape(m, v197, v142, v142+v186, v197, v196, v186+v196)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L6
	} else {
		goto L48
	}
L43:
	;
	v190 = F_my_malloc(m, v186, int32(0))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L6
	} else {
		goto L44
	}
L44:
	;
	if v190 != 0 {
		v196 = v190
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v194 = F_dynstr_append_mem(m, v20+int32(320), v142, v186)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	goto L41
L47:
	;
	F_my_free(m, v196)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L6
	} else {
		goto L56
	}
L48:
	;
	if int32(0) <= v200 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v206 = F_dynstr_append_mem(m, v20+int32(320), v196, v200)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L6
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v212 = F_dynstr_append_mem(m, v20+int32(320), v142, v186)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L6
	} else {
		goto L54
	}
L52:
	;
	if base.Ui32(int32(256)) < base.Ui32(v186) {
		goto L47
	} else {
		goto L53
	}
L53:
	;
	goto L41
L54:
	;
	if base.Ui32(v186) < base.Ui32(int32(257)) {
		goto L41
	} else {
		goto L55
	}
L55:
	;
	goto L47
L56:
	;
	goto L41
L57:
	;
	if v218 != 0 {
		goto L29
	} else {
		goto L58
	}
L58:
	;
	v222 = F_json_norm_value_init(m, v20+int32(336), l4)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L6
	} else {
		goto L59
	}
L59:
	;
	if v222 != 0 {
		goto L29
	} else {
		goto L60
	}
L60:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 320, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 4)))
	v227 = v225 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v227
	v230 = F_my_malloc(m, v227, int32(65552))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L6
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v230
	if v230 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4)))
	v435 = int32(1)
	if base.Ui32(v435) < base.Ui32(v434-v435) {
		v533 = v126
		goto L33
	} else {
		goto L119
	}
L63:
	;
	if (v230^v224)&int32(3) != 0 {
		goto L71
	} else {
		goto L72
	}
L64:
	;
	goto L65
L65:
	;
	F_json_norm_value_free(m, v20+int32(336))
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L6
	} else {
		goto L118
	}
L66:
	;
	v409 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+v225)), 0, 1))) = uint8(v409)
	base.Simd_p_fx951(m, v20, v120)
	v423 = F_insert_dynamic(m, v151+int32(4), v20+int32(48))
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L6
	} else {
		goto L115
	}
L67:
	;
	if v399 != 0 {
		goto L112
	} else {
		goto L113
	}
L68:
	;
	v399 = int32(0)
	v401 = v392
	goto L67
L69:
	;
	v373 = v365
	v374 = v366
	v375 = v367
	goto L106
L70:
	;
	if v355 == int32(0) {
		v392 = v356
		goto L68
	} else {
		goto L105
	}
L71:
	;
	v355 = v225
	v356 = v230
	v357 = v224
	goto L70
L72:
	;
	goto L73
L73:
	;
	v241 = int32(0)
	v242 = base.B2i32(v225 != v241)
	if v224&int32(3) == v241 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v319 == int32(0) {
		v392 = v317
		goto L68
	} else {
		goto L96
	}
L75:
	;
	v316 = v225
	v317 = v230
	v318 = v224
	v319 = v242
	goto L74
L76:
	;
	goto L77
L77:
	;
	if v225 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v316 = v225
	v317 = v230
	v318 = v224
	v319 = v242
	goto L74
L79:
	;
	goto L80
L80:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v249)
	if v249 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v399 = v225
	v401 = v230
	goto L67
L82:
	;
	goto L83
L83:
	;
	v253 = int32(1)
	v254 = v230 + v253
	v256 = v225 - v253
	v257 = int32(0)
	v260 = v224 + v253
	if v260&int32(3) == v257 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v316 = v256
	v317 = v254
	v318 = v260
	v319 = base.B2i32(v256 != v257)
	goto L74
L85:
	;
	if v256 == int32(0) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v267)
	if v267 == int32(0) {
		v399 = v256
		v401 = v254
		goto L67
	} else {
		goto L87
	}
L87:
	;
	v271 = int32(2)
	v272 = v230 + v271
	v274 = v225 - v271
	v275 = int32(0)
	v278 = v224 + v271
	if v278&int32(3) == v275 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v316 = v274
	v317 = v272
	v318 = v278
	v319 = base.B2i32(v274 != v275)
	goto L74
L89:
	;
	if v274 == int32(0) {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v285)
	if v285 == int32(0) {
		v399 = v274
		v401 = v272
		goto L67
	} else {
		goto L91
	}
L91:
	;
	v289 = int32(3)
	v290 = v230 + v289
	v292 = v225 - v289
	v293 = int32(0)
	v296 = v224 + v289
	if v296&v289 == v293 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v316 = v292
	v317 = v290
	v318 = v296
	v319 = base.B2i32(v292 != v293)
	goto L74
L93:
	;
	if v292 == int32(0) {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))) = uint8(v303)
	if v303 == int32(0) {
		v399 = v292
		v401 = v290
		goto L67
	} else {
		goto L95
	}
L95:
	;
	v307 = int32(4)
	v312 = v225 - v307
	v316 = v312
	v317 = v230 + v307
	v318 = v224 + v307
	v319 = base.B2i32(v312 != int32(0))
	goto L74
L96:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))))
	if v323 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v399 = v316
	v401 = v317
	goto L67
L98:
	;
	goto L99
L99:
	;
	if base.Ui32(v316) < base.Ui32(int32(4)) {
		v355 = v316
		v356 = v317
		v357 = v318
		goto L70
	} else {
		goto L100
	}
L100:
	;
	v330 = v316
	v331 = v317
	v332 = v318
	goto L101
L101:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v340 = int32(-2139062144)
	if (int32(16843008)-v337|v337)&v340 != v340 {
		v365 = v330
		v366 = v331
		v367 = v332
		goto L69
	} else {
		goto L103
	}
L102:
	;
	v355 = v350
	v356 = v346
	v357 = v348
	goto L70
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v337
	v345 = int32(4)
	v346 = v331 + v345
	v348 = v332 + v345
	v350 = v330 - v345
	if base.Ui32(int32(3)) < base.Ui32(v350) {
		v330 = v350
		v331 = v346
		v332 = v348
		goto L101
	} else {
		goto L104
	}
L104:
	;
	goto L102
L105:
	;
	v365 = v355
	v366 = v356
	v367 = v357
	goto L69
L106:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))) = uint8(v379)
	if v379 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v392 = v384
	goto L68
L108:
	;
	v399 = v373
	v401 = v374
	goto L67
L109:
	;
	goto L110
L110:
	;
	v383 = int32(1)
	v384 = v374 + v383
	v388 = v373 - v383
	if v388 != 0 {
		v373 = v388
		v374 = v384
		v375 = v375 + v383
		goto L106
	} else {
		goto L111
	}
L111:
	;
	goto L107
L112:
	;
	base.MemoryFill(m, v401, int32(0), v399)
	goto L114
L113:
	;
	goto L114
L114:
	;
	goto L66
L115:
	;
	if v423 == int32(0) {
		goto L62
	} else {
		goto L116
	}
L116:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	F_my_free(m, v427)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L6
	} else {
		goto L117
	}
L117:
	;
	goto L65
L118:
	;
	goto L29
L119:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 312, 4))) = v439 + v442*int32(40) - int32(32)
	v450 = v126 + int32(1)
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 29, 1))))
	if v451&int32(2) != 0 {
		v533 = v450
		goto L33
	} else {
		goto L120
	}
L120:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	if base.Ui32(v454) <= base.Ui32(v450) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v457 = F_mem_root_allocate_dynamic(m, v456, l5, v450)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L6
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v463 == int32(0) {
		v533 = v450
		goto L33
	} else {
		goto L126
	}
L124:
	;
	if v457 != 0 {
		v533 = v450
		goto L33
	} else {
		goto L125
	}
L125:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v459 + int32(1)
	goto L123
L126:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	base.MemoryCopy(m, v466+v450*v463, v20+int32(312), v463)
	v533 = v450
	goto L33
L127:
	;
	if v479 != 0 {
		goto L29
	} else {
		goto L128
	}
L128:
	;
	v483 = F_json_norm_value_init(m, v20+int32(48), l4)
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L6
	} else {
		goto L129
	}
L129:
	;
	if v483 != 0 {
		goto L29
	} else {
		goto L130
	}
L130:
	;
	v489 = F_insert_dynamic(m, v478+int32(4), v20+int32(48))
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L6
	} else {
		goto L131
	}
L131:
	;
	if v489 != 0 {
		goto L30
	} else {
		goto L132
	}
L132:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v491-int32(1)) {
		v533 = v126
		goto L33
	} else {
		goto L133
	}
L133:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 4, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v496 + v499<<(uint(int32(5))%32) - int32(32)
	v507 = v126 + int32(1)
	v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 29, 1))))
	if v508&int32(2) != 0 {
		v533 = v507
		goto L33
	} else {
		goto L134
	}
L134:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	if base.Ui32(v511) <= base.Ui32(v507) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v514 = F_mem_root_allocate_dynamic(m, v513, l5, v507)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L6
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v520 == int32(0) {
		v533 = v507
		goto L33
	} else {
		goto L140
	}
L138:
	;
	if v514 != 0 {
		v533 = v507
		goto L33
	} else {
		goto L139
	}
L139:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v516 + int32(1)
	goto L137
L140:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	base.MemoryCopy(m, v523+v507*v520, v20+int32(48), v520)
	v533 = v507
	goto L33
L141:
	;
	if v548 == int32(0) {
		v126 = v533
		goto L31
	} else {
		goto L142
	}
L142:
	;
	goto L32
L143:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v618 = base.B2i32(v556 != int32(0))
	goto L15
L144:
	;
	goto L29
L145:
	;
	v618 = int32(1)
	goto L15
L146:
	;
	v618 = int32(1)
	goto L15
L147:
	;
	v607 = F_json_scan_next(m, l4)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L6
	} else {
		goto L149
	}
L148:
	;
	v618 = v91
	goto L15
L149:
	;
	if v607 == int32(0) {
		goto L147
	} else {
		goto L150
	}
L150:
	;
	goto L148
L151:
	;
	if v57 == int32(0) {
		v1225 = v1180
		goto L1
	} else {
		goto L268
	}
L152:
	;
	F_json_norm_value_free(m, v20+int32(8))
	mBase = m.M
	v1170 = m.ExcPending
	if v1170 != 0 {
		goto L6
	} else {
		goto L266
	}
L153:
	;
	v1157 = int32(1)
	goto L152
L154:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	if v631 != 0 {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	if v618 != 0 {
		v1157 = v618
		goto L152
	} else {
		goto L156
	}
L156:
	;
	v632 = int32(0)
	v637 = int32(3200)
	v640 = F_init_dynamic_array2(m, v632, v20+int32(48), int32(12), v632, v637, v637, int32(65552))
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L6
	} else {
		goto L157
	}
L157:
	;
	if v640 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 340, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 4))) = v20 + int32(8)
	v653 = F_insert_dynamic(m, v20+int32(48), v20+int32(336))
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L6
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v833 = int32(0)
	v838 = int32(3200)
	v841 = F_init_dynamic_array2(m, v833, v20+int32(48), int32(12), v833, v838, v838, int32(65552))
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		goto L6
	} else {
		goto L190
	}
L161:
	;
	goto L162
L162:
	;
	v673 = v20 + int32(48)
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 4, 4)))
	if v675 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	F_delete_dynamic(m, v20+int32(48))
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L6
	} else {
		goto L189
	}
L164:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 344, 4))) = v688
	v690 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 8))) = v690
	v692 = base.I32_wrap_i64(v690)
	if v692 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	v687 = int32(0)
	goto L164
L166:
	;
	goto L167
L167:
	;
	v680 = v675 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 4, 4))) = v680
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4)))
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 16, 4)))
	v687 = v682 + v683*v680
	goto L164
L168:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
	if v811 != 0 {
		goto L162
	} else {
		goto L188
	}
L169:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 344, 4)))
	if v695 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	if v696 != int32(1) {
		goto L168
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 344, 4))) = int32(1)
	v711 = F_insert_dynamic(m, v20+int32(48), v20+int32(336))
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L6
	} else {
		goto L175
	}
L173:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 4, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 8, 4)))
	F_my_qsort(m, v699, v700, int32(40), int32(8919))
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L6
	} else {
		goto L174
	}
L174:
	;
	goto L168
L175:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	switch v713 - int32(1) {
	case 0:
		goto L177
	case 1:
		goto L176
	default:
		goto L168
	}
L176:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 8, 4)))
	if v755 == int32(0) {
		goto L168
	} else {
		goto L183
	}
L177:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 8, 4)))
	if v716 == int32(0) {
		goto L168
	} else {
		goto L178
	}
L178:
	;
	v725 = v716*int32(40) - int32(32)
	v726 = v716
	goto L179
L179:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 320, 4))) = v725 + v740
	v751 = F_insert_dynamic(m, v20+int32(48), v20+int32(320))
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L6
	} else {
		goto L181
	}
L180:
	;
	goto L168
L181:
	;
	v754 = v726 - int32(1)
	if v754 != 0 {
		v725 = v725 - int32(40)
		v726 = v754
		goto L179
	} else {
		goto L182
	}
L182:
	;
	goto L180
L183:
	;
	v764 = v755<<(uint(int32(5))%32) - int32(32)
	v765 = v755
	goto L184
L184:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 320, 4))) = v764 + v779
	v790 = F_insert_dynamic(m, v20+int32(48), v20+int32(320))
	mBase = m.M
	v791 = m.ExcPending
	if v791 != 0 {
		goto L6
	} else {
		goto L186
	}
L185:
	;
	goto L168
L186:
	;
	v793 = v765 - int32(1)
	if v793 != 0 {
		v764 = v764 - int32(32)
		v765 = v793
		goto L184
	} else {
		goto L187
	}
L187:
	;
	goto L185
L188:
	;
	goto L163
L189:
	;
	goto L160
L190:
	;
	if v841 != 0 {
		goto L153
	} else {
		goto L191
	}
L191:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 340, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 4))) = v20 + int32(8)
	v852 = F_insert_dynamic(m, v20+int32(48), v20+int32(336))
	mBase = m.M
	v853 = m.ExcPending
	if v853 != 0 {
		goto L6
	} else {
		goto L192
	}
L192:
	;
	goto L193
L193:
	;
	v872 = v20 + int32(48)
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4, 4)))
	if v874 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L194:
	;
	F_delete_dynamic(m, v20+int32(48))
	mBase = m.M
	v1126 = m.ExcPending
	if v1126 != 0 {
		goto L6
	} else {
		goto L264
	}
L195:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 344, 4))) = v887
	v889 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 8))) = v889
	v891 = base.I32_wrap_i64(v889)
	if v891 == int32(0) {
		goto L199
	} else {
		goto L200
	}
L196:
	;
	v886 = int32(0)
	goto L195
L197:
	;
	goto L198
L198:
	;
	v879 = v874 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4, 4))) = v879
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 16, 4)))
	v886 = v881 + v882*v879
	goto L195
L199:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
	if v1122 != 0 {
		goto L193
	} else {
		goto L263
	}
L200:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 344, 4)))
	switch v894 - int32(1) {
	case 0:
		goto L206
	case 1:
		goto L205
	case 2:
		goto L204
	default:
		goto L203
	}
L201:
	;
	F_delete_dynamic(m, v20+int32(48))
	mBase = m.M
	v1104 = m.ExcPending
	if v1104 != 0 {
		goto L6
	} else {
		goto L262
	}
L202:
	;
	v1095 = F_dynstr_append_mem(m, l0, int32(8407428), int32(1))
	mBase = m.M
	v1096 = m.ExcPending
	if v1096 != 0 {
		goto L6
	} else {
		goto L260
	}
L203:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4)))
	switch v937 - int32(1) {
	case 0, 1:
		goto L224
	case 2:
		goto L229
	case 3:
		goto L228
	case 4:
		goto L226
	case 5:
		goto L225
	case 6:
		goto L227
	default:
		goto L199
	}
L204:
	;
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 340, 4)))
	if v928 == int32(0) {
		goto L199
	} else {
		goto L221
	}
L205:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 4, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 340, 4)))
	if v907 != 0 {
		goto L210
	} else {
		goto L211
	}
L206:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4)))
	switch v897 - int32(1) {
	case 0:
		goto L202
	case 1:
		goto L207
	default:
		goto L199
	}
L207:
	;
	v902 = F_dynstr_append_mem(m, l0, int32(8717027), int32(1))
	mBase = m.M
	v903 = m.ExcPending
	if v903 != 0 {
		goto L6
	} else {
		goto L208
	}
L208:
	;
	if v902 == int32(0) {
		goto L199
	} else {
		goto L209
	}
L209:
	;
	goto L201
L210:
	;
	v910 = F_dynstr_append_mem(m, l0, int32(8864757), int32(1))
	mBase = m.M
	v911 = m.ExcPending
	if v911 != 0 {
		goto L6
	} else {
		goto L213
	}
L211:
	;
	goto L212
L212:
	;
	v914 = F_dynstr_append_mem(m, l0, int32(8913920), int32(1))
	mBase = m.M
	v915 = m.ExcPending
	if v915 != 0 {
		goto L6
	} else {
		goto L215
	}
L213:
	;
	if v910 != 0 {
		goto L201
	} else {
		goto L214
	}
L214:
	;
	goto L212
L215:
	;
	if v914 != 0 {
		goto L201
	} else {
		goto L216
	}
L216:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906+v907*int32(40))), 0, 4)))
	v920 = F_dynstr_append(m, l0, v919)
	mBase = m.M
	v921 = m.ExcPending
	if v921 != 0 {
		goto L6
	} else {
		goto L217
	}
L217:
	;
	if v920 != 0 {
		goto L201
	} else {
		goto L218
	}
L218:
	;
	v924 = F_dynstr_append_mem(m, l0, int32(8809480), int32(2))
	mBase = m.M
	v925 = m.ExcPending
	if v925 != 0 {
		goto L6
	} else {
		goto L219
	}
L219:
	;
	if v924 == int32(0) {
		goto L199
	} else {
		goto L220
	}
L220:
	;
	goto L201
L221:
	;
	v933 = F_dynstr_append_mem(m, l0, int32(8864757), int32(1))
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L6
	} else {
		goto L222
	}
L222:
	;
	if v933 == int32(0) {
		goto L199
	} else {
		goto L223
	}
L223:
	;
	goto L201
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 344, 4))) = int32(1)
	v974 = F_insert_dynamic(m, v20+int32(48), v20+int32(336))
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L6
	} else {
		goto L240
	}
L225:
	;
	v964 = F_dynstr_append_mem(m, l0, int32(8625645), int32(5))
	mBase = m.M
	v965 = m.ExcPending
	if v965 != 0 {
		goto L6
	} else {
		goto L238
	}
L226:
	;
	v958 = F_dynstr_append_mem(m, l0, int32(8616459), int32(4))
	mBase = m.M
	v959 = m.ExcPending
	if v959 != 0 {
		goto L6
	} else {
		goto L236
	}
L227:
	;
	v952 = F_dynstr_append_mem(m, l0, int32(8575189), int32(4))
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L6
	} else {
		goto L234
	}
L228:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 4, 4)))
	v946 = F_dynstr_append(m, l0, v945)
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L6
	} else {
		goto L232
	}
L229:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 4, 4)))
	v941 = F_dynstr_append(m, l0, v940)
	mBase = m.M
	v942 = m.ExcPending
	if v942 != 0 {
		goto L6
	} else {
		goto L230
	}
L230:
	;
	if v941 == int32(0) {
		goto L199
	} else {
		goto L231
	}
L231:
	;
	goto L201
L232:
	;
	if v946 == int32(0) {
		goto L199
	} else {
		goto L233
	}
L233:
	;
	goto L201
L234:
	;
	if v952 == int32(0) {
		goto L199
	} else {
		goto L235
	}
L235:
	;
	goto L201
L236:
	;
	if v958 == int32(0) {
		goto L199
	} else {
		goto L237
	}
L237:
	;
	goto L201
L238:
	;
	if v964 == int32(0) {
		goto L199
	} else {
		goto L239
	}
L239:
	;
	goto L201
L240:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4)))
	if v976 == int32(1) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v981 = F_dynstr_append_mem(m, l0, int32(8407458), int32(1))
	mBase = m.M
	v982 = m.ExcPending
	if v982 != 0 {
		goto L6
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	v1038 = F_dynstr_append_mem(m, l0, int32(8717149), int32(1))
	mBase = m.M
	v1039 = m.ExcPending
	if v1039 != 0 {
		goto L6
	} else {
		goto L252
	}
L244:
	;
	if v981 != 0 {
		goto L201
	} else {
		goto L245
	}
L245:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 8, 4)))
	if v983 == int32(0) {
		goto L199
	} else {
		goto L246
	}
L246:
	;
	v994 = v983 - int32(1)
	v995 = v983*int32(40) - int32(32)
	goto L247
L247:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 320, 4))) = v995 + v1009
	v1018 = F_insert_dynamic(m, v20+int32(48), v20+int32(320))
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L6
	} else {
		goto L249
	}
L248:
	;
	goto L199
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 328, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 320, 4))) = v891
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 4))) = v994
	v1030 = F_insert_dynamic(m, v20+int32(48), v20+int32(320))
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L6
	} else {
		goto L250
	}
L250:
	;
	v1033 = v994 - int32(1)
	if v1033 != int32(-1) {
		v994 = v1033
		v995 = v995 - int32(40)
		goto L247
	} else {
		goto L251
	}
L251:
	;
	goto L248
L252:
	;
	if v1038 != 0 {
		goto L201
	} else {
		goto L253
	}
L253:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 8, 4)))
	if v1040 == int32(0) {
		goto L199
	} else {
		goto L254
	}
L254:
	;
	v1051 = v1040 - int32(1)
	v1052 = v1040<<(uint(int32(5))%32) - int32(32)
	goto L255
L255:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 320, 4))) = v1052 + v1066
	v1075 = F_insert_dynamic(m, v20+int32(48), v20+int32(320))
	mBase = m.M
	v1076 = m.ExcPending
	if v1076 != 0 {
		goto L6
	} else {
		goto L257
	}
L256:
	;
	goto L199
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 328, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 320, 4))) = v891
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 324, 4))) = v1051
	v1087 = F_insert_dynamic(m, v20+int32(48), v20+int32(320))
	mBase = m.M
	v1088 = m.ExcPending
	if v1088 != 0 {
		goto L6
	} else {
		goto L258
	}
L258:
	;
	v1090 = v1051 - int32(1)
	if v1090 != int32(-1) {
		v1051 = v1090
		v1052 = v1052 - int32(32)
		goto L255
	} else {
		goto L259
	}
L259:
	;
	goto L256
L260:
	;
	if v1095 == int32(0) {
		goto L199
	} else {
		goto L261
	}
L261:
	;
	goto L201
L262:
	;
	goto L153
L263:
	;
	goto L194
L264:
	;
	F_json_norm_value_free(m, v20+int32(8))
	mBase = m.M
	v1130 = m.ExcPending
	if v1130 != 0 {
		goto L6
	} else {
		goto L265
	}
L265:
	;
	v1180 = int32(0)
	goto L151
L266:
	;
	F_dynstr_free(m, l0)
	mBase = m.M
	v1172 = m.ExcPending
	if v1172 != 0 {
		goto L6
	} else {
		goto L267
	}
L267:
	;
	v1180 = v1157
	goto L151
L268:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	if v1192 == int32(0) {
		v1206 = v1180
		v1208 = v57
		goto L2
	} else {
		goto L269
	}
L269:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1 + (v1195 - v57)
	v1206 = v1180
	v1208 = v57
	goto L2
L270:
	;
	v1225 = v1206
	goto L1
}
func F_json_path_setup(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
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
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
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
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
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
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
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
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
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
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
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
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v18
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(8953159)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(0)
	v32 = l0 + int32(8)
	v34 = l0 + int32(28)
	v38 = v5
	v40 = v5
	v43 = v5
	v45 = v5
	v46 = v5
	v48 = v5
	goto L2
L1:
	;
	v499 = int32(-7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v499
	return v499
L2:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, v52, v32, v53, v54)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v484 != 0 {
		goto L123
	} else {
		goto L124
	}
L4:
	;
	return int32(0)
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v56
	if v56 <= int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38*int32(72)+v79<<(uint(int32(2))%32)+int32(15993264))), 0, 4)))
	if v85 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v67) < base.Ui32(v68) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v72) {
		v79 = int32(15)
		goto L6
	} else {
		goto L13
	}
L10:
	;
	v70 = int32(17)
	goto L12
L11:
	;
	v70 = int32(0)
	goto L12
L12:
	;
	v79 = v70
	goto L6
L13:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(int32(2))%32))), 15992752, 4)))
	v79 = v77
	goto L6
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v85
	return v85
L15:
	;
	goto L16
L16:
	;
	v92 = v50 + v51*int32(20)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v94 = v93 + v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v94
	switch v85 - int32(1) {
	case 0:
		goto L38
	default:
		v463 = v85
		v467 = v43
		v468 = v45
		v469 = v46
		v470 = v48
		v471 = v40
		goto L19
	case 2:
		goto L29
	case 4, 11:
		goto L36
	case 5:
		goto L25
	case 7:
		goto L35
	case 9:
		goto L32
	case 13:
		v472 = v85
		v473 = int32(8)
		v476 = v43
		v477 = v45
		v478 = v46
		v479 = v48
		goto L18
	case 14:
		v280 = v85
		v282 = v92
		v283 = v94
		v284 = v43
		v285 = v45
		v286 = v46
		v287 = v48
		v288 = v40
		goto L31
	case 16:
		goto L24
	case 17:
		goto L23
	case 19:
		goto L37
	case 20:
		goto L33
	case 21:
		goto L34
	case 22:
		goto L30
	case 23:
		goto L28
	case 24:
		goto L27
	case 26:
		goto L26
	}
L17:
	;
	goto L3
L18:
	;
	if v472 != int32(26) {
		v38 = v472
		v40 = v473
		v43 = v476
		v45 = v477
		v46 = v478
		v48 = v479
		goto L2
	} else {
		goto L122
	}
L19:
	;
	v472 = v463
	v473 = v471
	v476 = v467
	v477 = v468
	v478 = v469
	v479 = v470
	goto L18
L20:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v436 != int32(111) {
		goto L119
	} else {
		goto L120
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v431
	return v430
L22:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v425) < base.Ui32(v426) {
		goto L116
	} else {
		goto L117
	}
L23:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v414 = m.T0[v413].(func(*base.Module, int32, int32, int32, int32) int32)(m, v411, v32, v94, v412)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L4
	} else {
		goto L114
	}
L24:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v354 = m.T0[v353].(func(*base.Module, int32, int32, int32, int32) int32)(m, v351, v32, v94, v352)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L4
	} else {
		goto L102
	}
L25:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v345 | int32(16)
	v463 = int32(6)
	v467 = v43
	v468 = int32(1)
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v93
	v484 = v40
	goto L17
L27:
	;
	v339 = F_json_handle_esc(m, l0)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L4
	} else {
		goto L98
	}
L28:
	;
	v334 = F_json_handle_esc(m, l0)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L4
	} else {
		goto L94
	}
L29:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v291 + int32(1)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	goto L80
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v93
	goto L29
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4))) = v283
	v463 = v280
	v467 = v284
	v468 = v285
	v469 = v286
	v470 = v287
	v471 = v288
	goto L19
L32:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v240 + int32(1)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	goto L66
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v93
	goto L32
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v93
	v463 = int32(2)
	v467 = v43
	v468 = v45
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L35:
	;
	if v46 != 0 {
		goto L57
	} else {
		goto L58
	}
L36:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v196 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v195 | v196
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v199 | v196
	v463 = v85
	v467 = v43
	v468 = v45
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L37:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32, int32, int32, int32) int32)(m, v133, v32, v94, v134)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L4
	} else {
		goto L45
	}
L38:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32, int32, int32, int32) int32)(m, v99, v32, v94, v100)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v102
	if v102 <= int32(0) {
		goto L22
	} else {
		goto L40
	}
L40:
	;
	v107 = int32(1)
	v108 = int32(-4)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v109 != int32(97) {
		v430 = v107
		v431 = v108
		goto L21
	} else {
		goto L41
	}
L41:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v113 = v112 + v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int32) int32)(m, v115, v32, v113, v116)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L4
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v118
	if v118 <= int32(0) {
		goto L22
	} else {
		goto L43
	}
L43:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v123 != int32(120) {
		v430 = v107
		v431 = v108
		goto L21
	} else {
		goto L44
	}
L44:
	;
	v126 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v126
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v130 + v118
	v463 = v107
	v467 = v43
	v468 = v45
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v136
	if v136 <= int32(0) {
		goto L22
	} else {
		goto L46
	}
L46:
	;
	v141 = int32(1)
	v142 = int32(-4)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v143 != int32(114) {
		v430 = v141
		v431 = v142
		goto L21
	} else {
		goto L47
	}
L47:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v147 = v146 + v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v147
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32, int32, int32, int32) int32)(m, v149, v32, v147, v150)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L4
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v152
	if v152 <= int32(0) {
		goto L22
	} else {
		goto L49
	}
L49:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v157 != int32(105) {
		v430 = v141
		v431 = v142
		goto L21
	} else {
		goto L50
	}
L50:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v161 = v160 + v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v161
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32, int32, int32, int32) int32)(m, v163, v32, v161, v164)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L4
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v166
	if v166 <= int32(0) {
		goto L22
	} else {
		goto L52
	}
L52:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v171 != int32(99) {
		v430 = v141
		v431 = v142
		goto L21
	} else {
		goto L53
	}
L53:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v175 = v174 + v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v175
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v180 = m.T0[v179].(func(*base.Module, int32, int32, int32, int32) int32)(m, v177, v32, v175, v178)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v180
	if v180 <= int32(0) {
		goto L22
	} else {
		goto L55
	}
L55:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v185 != int32(116) {
		v430 = v141
		v431 = v142
		goto L21
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v192 + v180
	v463 = v141
	v467 = v43
	v468 = v45
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L57:
	;
	v205 = int32(16)
	goto L59
L58:
	;
	v205 = int32(12)
	goto L59
L59:
	;
	v206 = v92 + v205
	if v43 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v210 = v48*int32(10) - v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v210 + int32(47)
	v463 = int32(8)
	v467 = int32(1)
	v468 = v45
	v469 = v46
	v470 = v210 + int32(48)
	v471 = v40
	goto L19
L61:
	;
	goto L62
L62:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v220 = v218 * int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v220
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v45 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v220 - v222 + int32(48)
	v463 = int32(8)
	v467 = int32(0)
	v468 = int32(1)
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v220 + v222 - int32(48)
	v235 = int32(0)
	v463 = int32(8)
	v467 = v235
	v468 = v235
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L66:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if int32(31) < v248 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v251 = v244 & int32(512)
	goto L69
L68:
	;
	v251 = int32(0)
	goto L69
L69:
	;
	if v251 != 0 {
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v248 < v252 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v268 = v40 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = v268
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v270 | v268
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v275 = int32(0)
	v280 = int32(10)
	v282 = v266
	v283 = v273
	v284 = v275
	v285 = v275
	v286 = v275
	v287 = v275
	v288 = v275
	goto L31
L72:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v266 = v254 + v248*int32(20)
	goto L71
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(v252) <= base.Ui32(v248) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v260 = F_mem_root_allocate_dynamic(m, v259, v34, v248)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L4
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	goto L79
L78:
	;
	goto L77
L79:
	;
	v266 = v262 + v263*v248
	goto L71
L80:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if int32(31) < v299 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v302 = v295 & int32(512)
	goto L83
L82:
	;
	v302 = int32(0)
	goto L83
L83:
	;
	if v302 != 0 {
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v299 < v303 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4))) = int32(8953159)
	v321 = v40 | int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v321
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v323 | v321
	v326 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 12, 4))) = v326
	v472 = int32(3)
	v473 = v326
	v476 = v326
	v477 = v326
	v478 = v326
	v479 = v326
	goto L18
L86:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v317 = v305 + v299*int32(20)
	goto L85
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v303) <= base.Ui32(v299) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v311 = F_mem_root_allocate_dynamic(m, v310, v34, v299)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L4
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	goto L93
L92:
	;
	goto L91
L93:
	;
	v317 = v313 + v314*v299
	goto L85
L94:
	;
	if v334 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	return int32(1)
L96:
	;
	goto L97
L97:
	;
	v463 = int32(11)
	v467 = v43
	v468 = v45
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L98:
	;
	if v339 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	return int32(1)
L100:
	;
	goto L101
L101:
	;
	v463 = int32(16)
	v467 = v43
	v468 = v45
	v469 = v46
	v470 = v48
	v471 = v40
	goto L19
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v354
	if v354 <= int32(0) {
		goto L22
	} else {
		goto L103
	}
L103:
	;
	v359 = int32(1)
	v360 = int32(-4)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v361 != int32(97) {
		v430 = v359
		v431 = v360
		goto L21
	} else {
		goto L104
	}
L104:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v365 = v364 + v354
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v365
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v370 = m.T0[v369].(func(*base.Module, int32, int32, int32, int32) int32)(m, v367, v32, v365, v368)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L4
	} else {
		goto L105
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v370
	if v370 <= int32(0) {
		goto L22
	} else {
		goto L106
	}
L106:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v375 != int32(115) {
		v430 = v359
		v431 = v360
		goto L21
	} else {
		goto L107
	}
L107:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v379 = v378 + v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v379
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v384 = m.T0[v383].(func(*base.Module, int32, int32, int32, int32) int32)(m, v381, v32, v379, v382)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L4
	} else {
		goto L108
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
	if v384 <= int32(0) {
		goto L22
	} else {
		goto L109
	}
L109:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v389 != int32(116) {
		v430 = v359
		v431 = v360
		goto L21
	} else {
		goto L110
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v394 + v384
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v397 | int32(16)
	if v46 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4))) = int32(-1)
	v404 = int32(1)
	v463 = int32(17)
	v467 = v404
	v468 = v45
	v469 = v404
	v470 = v48
	v471 = v40
	goto L19
L112:
	;
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = int32(-1)
	v463 = int32(17)
	v467 = int32(1)
	v468 = v45
	v469 = int32(0)
	v470 = v48
	v471 = v40
	goto L19
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v414
	if int32(0) < v414 {
		goto L20
	} else {
		goto L115
	}
L115:
	;
	goto L22
L116:
	;
	v428 = int32(-1)
	goto L118
L117:
	;
	v428 = int32(-3)
	goto L118
L118:
	;
	v430 = int32(1)
	v431 = v428
	goto L21
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-4)
	return int32(1)
L120:
	;
	goto L121
L121:
	;
	v443 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v443
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v446 + v414
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4))) = v443
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v452 = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v451 | v452
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v455 | v452
	v463 = int32(18)
	v467 = v443
	v468 = v443
	v469 = int32(1)
	v470 = v443
	v471 = v40
	goto L19
L122:
	;
	v484 = v473
	goto L17
L123:
	;
	v492 = int32(-4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v492
	return v492
L124:
	;
	goto L125
L125:
	;
	return int32(0)
}
func F_json_unescape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = l0
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v19
	v23 = l4
	goto L5
L1:
	;
	m.G0 = v11 + int32(32)
	return v79
L2:
	;
	if v71 != int32(-3) {
		goto L23
	} else {
		goto L24
	}
L3:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if base.Ui32(v40) < base.Ui32(v67) {
		goto L20
	} else {
		goto L21
	}
L4:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v71 = v64
	goto L2
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32) int32)(m, v31, v11+int32(12), v32, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v56 != 0 {
		goto L17
	} else {
		goto L18
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v35
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v35 <= int32(0) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v40 + v35
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v45 == int32(92) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v50 = F_json_handle_esc(m, v11+int32(4))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L7
	} else {
		goto L13
	}
L11:
	;
	v53 = v45
	goto L12
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v53, v23, l5)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L15
	}
L13:
	;
	if v50 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v53 = v52
	goto L12
L15:
	;
	if int32(0) < v56 {
		v23 = v23 + v56
		goto L5
	} else {
		goto L16
	}
L16:
	;
	goto L6
L17:
	;
	v63 = int32(-1)
	goto L19
L18:
	;
	v63 = int32(-2)
	goto L19
L19:
	;
	v79 = v63
	goto L1
L20:
	;
	v69 = int32(-1)
	goto L22
L21:
	;
	v69 = int32(-3)
	goto L22
L22:
	;
	v71 = v69
	goto L2
L23:
	;
	v76 = int32(-1)
	goto L25
L24:
	;
	v76 = v23 - l4
	goto L25
L25:
	;
	v79 = v76
	goto L1
}

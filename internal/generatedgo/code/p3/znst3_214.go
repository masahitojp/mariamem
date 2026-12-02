package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEED2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 != v5 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v5 + (v4-v5+int32(3))&int32(-4)
	} else {
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v14 != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v14 == int32(0) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v19 == int32(0) {
			} else {
				v23 = F_malloc_usable_size(m, v14)
				mBase = m.M
				v26 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v23))
			}
		}
		F_dlfree(m, v14)
		mBase = m.M
	} else {
	}
	return
}
func F__ZNSt3__214__thread_proxyB8ne200100INS_5tupleIJNS_10unique_ptrINS_15__thread_structENS_14default_deleteIS3_EEEEZN7Manager4openERK5FrameEUlvE_EEEEEPvSD_(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v120 int64
	_ = v120
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v160 int32
	_ = v160
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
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
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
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
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v449 int32
	_ = v449
	var v466 int32
	_ = v466
	var v467 int64
	_ = v467
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int64
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v549 int32
	_ = v549
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v599 int32
	_ = v599
	var v608 int32
	_ = v608
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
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
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v683 int32
	_ = v683
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v830 int32
	_ = v830
	var v832 int64
	_ = v832
	var v834 int32
	_ = v834
	var v835 int64
	_ = v835
	var v838 int64
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v885 int32
	_ = v885
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v920 int64
	_ = v920
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v944 int32
	_ = v944
	var v949 int32
	_ = v949
	var v950 int64
	_ = v950
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v989 int64
	_ = v989
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v1001 int64
	_ = v1001
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = l0
	goto L1
L1:
	;
	v22 = F__ZNSt3__219__thread_local_dataEv(m)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v960 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 12, 4))) = v960
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 12, 4)))
	if v962 == v960 {
		goto L236
	} else {
		goto L237
	}
L3:
	;
	v949 = int32(m.ExcTag)
	v950 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v944
	F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev(m, v944+int32(12))
	mBase = m.M
	v958 = m.ExcPending
	if v958 != 0 {
		goto L234
	} else {
		goto L235
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v29 = m.G1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 4)))
	v36 = v33 + v27<<(uint(int32(2))%32)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v24 != v37 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v45 = m.G0
	v47 = v45 - int32(32)
	m.G0 = v47
	v50 = l0 + int32(4)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = F_my_thread_init(m)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v24
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 38, 1))))
	v42 = v40 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 38, 1))) = uint8(v42)
	goto L8
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	if v52 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(8449711)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v59 = F_fprintf(m, v57, int32(8933561), v47)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = int32(119)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = int32(120)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = int32(121)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(122)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = int32(123)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = int32(124)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v76
	v78 = m.G0
	v80 = v78 - int32(288)
	m.G0 = v80
	v84 = int32(0)
	base.MemoryFill(m, v80+int32(16), v84, int32(272))
	v87 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 276, 1))) = uint8(v87)
	v90 = v47 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 268, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 152, 4))) = int32(8618736)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 144, 8))) = int64(4294967301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 188, 4))) = int32(1586)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 184, 4))) = int32(1587)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 1))) = uint8(v87)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 224, 4))) = int32(1588)
	v106 = int32(1589)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 220, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 180, 4))) = int32(1590)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 208, 4))) = int32(1591)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 200, 4))) = int32(1592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 196, 4))) = int32(1593)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 192, 4))) = int32(1594)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 256, 4))) = v118
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 260, 8))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 236, 4))) = int32(1595)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 228, 4))) = int32(1596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 216, 4))) = int32(1597)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 212, 4))) = int32(1598)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 204, 4))) = int32(1599)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 232, 4))) = int32(1600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 240, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 244, 4))) = int32(1601)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 176, 4))) = int32(1602)
	v140 = m.G1
	v142 = v140 + int32(372)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v146 = F__ZL16create_spike_thdmb(m, v84, v87)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L16
	}
L13:
	;
	F_exit(m, int32(2))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L14
	}
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	v875 = int32(0)
	v877 = m.G1
	v879 = v877 + int32(368)
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 0, 4))) = v875
	if v880 == v875 {
		goto L225
	} else {
		goto L226
	}
L16:
	;
	v148 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 528, 8))) = v148
	v150, v150__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v146, int32(536), v150, v150__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 5428, 4))) = v80 + int32(12)
	F__Z15set_current_thdP3THD(m, v146)
	mBase = m.M
	v160 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 7396, 4))) = v160
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 120, 8))) = v162
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 7396, 4)))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 10320, 8)))
	if v165 == v148 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 7160, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544864, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v193
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1688, 4))) = v193
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v202 = F_my_net_init(m, v196+int32(576), v80+int32(16), v196, int32(65536))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L25
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 10328, 4))) = int32(0)
	v175 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 10308, 4))) = v175
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	F_my_get_stack_bounds(m, v146+int32(5428), v172+int32(108), v182)
	mBase = m.M
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 576, 4)))
	if v184 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 10320, 8))) = v168
	v172 = v164
	goto L18
L20:
	;
	goto L21
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 128, 8))) = v165
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 7396, 4)))
	v172 = v171
	goto L18
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 660, 4))) = v146
	goto L24
L23:
	;
	goto L24
L24:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 7396, 4)))
	F_thr_lock_info_init(m, v146+int32(5192), v188)
	mBase = m.M
	goto L17
L25:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	if v202 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	F_abort(m)
	mBase = m.M
	v874 = m.ExcPending
	if v874 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L223
	}
L27:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 664, 4)))
	if v691 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L28:
	;
	v217 = int32(11)
	goto L30
L29:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 2164, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 2136, 4)))
	v210 = v208 + int32(2)
	if base.Ui32(v210) < base.Ui32(v207) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32, int32, int32, int32) int32)(m, v218, int32(1), v204, int32(0))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L34
	}
L31:
	;
	v212 = v207
	goto L33
L32:
	;
	v212 = v210
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 620, 4))) = v212
	v217 = int32(0)
	goto L30
L34:
	;
	if v222 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v224 = int32(17)
	goto L37
L36:
	;
	v224 = v217
	goto L37
L37:
	;
	if v224 != 0 {
		v672 = l0
		v678 = v224
		v683 = v19
		goto L27
	} else {
		goto L38
	}
L38:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v227 = F__Z16acl_authenticateP3THDj(m, v225, int32(0))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L39
	}
L39:
	;
	if v227 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1212, 4)))
	F__ZN8Protocol13end_statementEv(m, v230)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	F_my_free(m, v246)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L47
	}
L43:
	;
	v233 = int32(12)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v237 = F_net_flush(m, v234+int32(576))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L44
	}
L44:
	;
	if v237 != 0 {
		v672 = l0
		v678 = v233
		v683 = v19
		goto L27
	} else {
		goto L45
	}
L45:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 10340, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v244 = m.T0[v243].(func(*base.Module, int32, int32, int32, int32) int32)(m, v239, int32(6), v241, v242)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L46
	}
L46:
	;
	v672 = l0
	v678 = v233
	v683 = v19
	goto L27
L47:
	;
	v251 = F_my_strdup(m, int32(8443929), int32(0))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v251
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544864, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v255
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1688, 4))) = v255
	goto L51
L49:
	;
	goto L60
L50:
	;
	goto L49
L51:
	;
	v263 = v191 + int32(12)
	v264 = int32(8443929)
	v265 = int32(383)
	goto L54
L53:
	;
	v281 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v281)
	goto L50
L54:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))) = uint8(v267)
	if v267 == int32(0) {
		goto L50
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	v271 = int32(1)
	v272 = v263 + v271
	v276 = v265 - v271
	if v276 != 0 {
		v263 = v272
		v264 = v264 + v271
		v265 = v276
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 1212, 4)))
	F__ZN8Protocol13end_statementEv(m, v317)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L67
	}
L59:
	;
	goto L58
L60:
	;
	v292 = v191 + int32(1041)
	v293 = int32(8435109)
	v294 = int32(255)
	goto L63
L62:
	;
	v310 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v310)
	goto L59
L63:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v296)
	if v296 == int32(0) {
		goto L59
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	v300 = int32(1)
	v301 = v292 + v300
	v305 = v294 - v300
	if v305 != 0 {
		v292 = v301
		v293 = v293 + v300
		v294 = v305
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v323 = F_net_flush(m, v320+int32(576))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L68
	}
L68:
	;
	if v323 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v672 = l0
	v678 = int32(13)
	v683 = v19
	goto L27
L70:
	;
	goto L71
L71:
	;
	v326 = int32(17)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 10340, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v332 = m.T0[v331].(func(*base.Module, int32, int32, int32, int32) int32)(m, v327, int32(2), v329, v330)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L72
	}
L72:
	;
	if v332 != 0 {
		v672 = l0
		v678 = v326
		v683 = v19
		goto L27
	} else {
		goto L73
	}
L73:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 7192, 1))))
	if v335&int32(32) != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v338 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 656, 1))) = uint8(v338)
	goto L76
L75:
	;
	goto L76
L76:
	;
	goto L77
L77:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 540, 4)))
	if v357 != 0 {
		goto L26
	} else {
		goto L79
	}
L78:
	;
	v672 = l0
	v678 = v326
	v683 = v19
	goto L27
L79:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 10340, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v362 = m.T0[v361].(func(*base.Module, int32, int32, int32, int32) int32)(m, v358, int32(3), v356, v360)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L80
	}
L80:
	;
	if v362 != 0 {
		v672 = l0
		v678 = v326
		v683 = v19
		goto L27
	} else {
		goto L81
	}
L81:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16388, 4)))
	if v365 == int32(2) {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	if v636 != 0 {
		goto L143
	} else {
		goto L144
	}
L83:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 48, 4)))
	v618 = F__ZN3LEX25restore_set_statement_varEv(m, v617)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L142
	}
L84:
	;
	v569 = int32(1)
	v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 572, 1))))
	if v570 == v569 {
		goto L132
	} else {
		goto L133
	}
L85:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16400, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16396, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16392, 4)))
	v557 = v368
	v562 = v369
	v568 = v370
	goto L84
L86:
	;
	goto L87
L87:
	;
	v372 = v364 + int32(576)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 48, 4)))
	v374 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 2320, 4))) = v374
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 7542, 1))))
	if v376 == v374 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 10340, 4)))
	if v379&int32(1) != 0 {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	goto L90
L90:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16248, 4)))
	v467 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 544, 8))) = v467
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 8, 8))) = v467
	v471 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 17, 2))) = uint16(v471)
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 564, 1))))
	if v473 == v471 {
		goto L106
	} else {
		goto L107
	}
L91:
	;
	F_my_net_set_read_timeout(m, v372, v437)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L104
	}
L92:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 9936, 4)))
	v390 = v382 + int32(8)
	goto L97
L93:
	;
	goto L94
L94:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 2180, 4)))
	v437 = v431
	goto L91
L95:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 2412, 4)))
	if v414 != 0 {
		v437 = v414
		goto L91
	} else {
		goto L103
	}
L96:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 2416, 4)))
	if v412 != 0 {
		v437 = v412
		goto L91
	} else {
		goto L102
	}
L97:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	if v401 == int32(0) {
		goto L96
	} else {
		goto L99
	}
L98:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 2420, 4)))
	if v409 == int32(0) {
		goto L95
	} else {
		goto L101
	}
L99:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 1))))
	if v404&int32(1) == int32(0) {
		v390 = v401
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v437 = v409
	goto L91
L102:
	;
	goto L95
L103:
	;
	goto L94
L104:
	;
	goto L90
L105:
	;
	v490 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 10464, 1))) = uint8(v490)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 10404, 4)))
	if v492 == int32(2) {
		goto L112
	} else {
		goto L113
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 536, 8))) = int64(0)
	goto L108
L107:
	;
	goto L108
L108:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 688, 4)))
	v481 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 80, 4))) = v481
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 16, 1))) = uint8(v481)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 560, 4)))
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 564, 1))))
	if v487 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v488 = v485
	goto L111
L110:
	;
	v488 = v481
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 556, 4))) = v488
	goto L105
L112:
	;
	F__ZN3THD12reset_killedEv(m, v364)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v497 = m.G1
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497+int32(368))), 0, 4)))
	goto L116
L115:
	;
	goto L114
L116:
	;
	v501 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4))) = v501
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 624, 4))) = v501
	v505 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 3784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 10528, 8))) = v505
	v507 = int32(1)
	v509 = F_my_net_read_packet(m, v372, v507)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L117
	}
L117:
	;
	if v509 == int32(-1) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 10180, 4))) = int32(0)
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 1212, 4)))
	F__ZN8Protocol13end_statementEv(m, v515)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 592, 4)))
	if v509 != 0 {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	v518 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 10132, 4))) = v518
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 10180, 4))) = v518
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 668, 1))))
	if v522 != int32(3) {
		v608 = v507
		goto L83
	} else {
		goto L122
	}
L122:
	;
	v525 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 668, 1))) = uint8(v525)
	v608 = v525
	goto L83
L123:
	;
	v537 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534+v528)), 0, 1))) = uint8(v537)
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 2172, 4)))
	F_my_net_set_read_timeout(m, v372, v539)
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L127
	}
L124:
	;
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))))
	v534 = v509
	v535 = v529
	goto L123
L125:
	;
	goto L126
L126:
	;
	v530 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))) = uint8(v530)
	v534 = int32(1)
	v535 = v530
	goto L123
L127:
	;
	if base.Ui32((v535-int32(32))&int32(255)) < base.Ui32(int32(218)) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v549 = int32(-1)
	goto L130
L129:
	;
	v549 = v535
	goto L130
L130:
	;
	v557 = v534
	v562 = v528
	v568 = v549 & int32(255)
	goto L84
L131:
	;
	v636 = v599
	goto L82
L132:
	;
	v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 572, 1))))
	if v573 == int32(1) {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	goto L134
L134:
	;
	v587 = int32(1)
	v591 = F__Z16dispatch_command19enum_server_commandP3THDPcjb(m, v568, v364, v562+v587, v557-v587)
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L140
	}
L135:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 576, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 240, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 252, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 24, 4)))
	v581 = m.T0[v580].(func(*base.Module, int32, int32, int32, int32) int32)(m, v577, int32(4), v364, v568)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L138
	}
L136:
	;
	v585 = int32(0)
	goto L137
L137:
	;
	if v585 != 0 {
		v599 = v569
		goto L131
	} else {
		goto L139
	}
L138:
	;
	v585 = v581
	goto L137
L139:
	;
	goto L134
L140:
	;
	if v591 != int32(2) {
		v608 = v591
		goto L83
	} else {
		goto L141
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16400, 4))) = v557
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16396, 4))) = v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16392, 4))) = v568
	v599 = int32(2)
	goto L131
L142:
	;
	v636 = v608
	goto L82
L143:
	;
	if v636 != int32(1) {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	goto L145
L145:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v660 = F_net_flush(m, v657+int32(576))
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L154
	}
L146:
	;
	v672 = l0
	v678 = int32(14)
	v683 = v19
	goto L27
L147:
	;
	goto L148
L148:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v643 = F_net_flush(m, v640+int32(576))
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L149
	}
L149:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 10340, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v650 = m.T0[v649].(func(*base.Module, int32, int32, int32, int32) int32)(m, v645, int32(6), v647, v648)
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L150
	}
L150:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 668, 1))))
	if v655 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v656 = int32(16)
	goto L153
L152:
	;
	v656 = int32(0)
	goto L153
L153:
	;
	v672 = l0
	v678 = v656
	v683 = v19
	goto L27
L154:
	;
	if v660 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v672 = l0
	v678 = int32(15)
	v683 = v19
	goto L27
L156:
	;
	goto L157
L157:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 10340, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v668 = m.T0[v667].(func(*base.Module, int32, int32, int32, int32) int32)(m, v663, int32(5), v665, v666)
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		v944 = v19
		goto L3
	} else {
		goto L158
	}
L158:
	;
	if v668 == int32(0) {
		goto L77
	} else {
		goto L159
	}
L159:
	;
	goto L78
L160:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 16248, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 8, 4)))
	v696 = v695
	goto L162
L161:
	;
	v696 = v691
	goto L162
L162:
	;
	v698 = m.T0[v689].(func(*base.Module, int32, int32, int32, int32) int32)(m, v688, int32(7), v690, v696)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		v944 = v683
		goto L3
	} else {
		goto L163
	}
L163:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	F__ZN3THD7cleanupEv(m, v700)
	mBase = m.M
	v702 = m.ExcPending
	if v702 != 0 {
		v944 = v683
		goto L3
	} else {
		goto L164
	}
L164:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v704 = int32(27400632)
	v707 = F___pthread_rwlock_trywrlock(m, v704)
	mBase = m.M
	if v707 != int32(10) {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 8, 4)))
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 4)))
	if v774 != 0 {
		goto L190
	} else {
		goto L191
	}
L166:
	;
	goto L165
L167:
	;
	v712 = int32(-100)
	goto L168
L168:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v714 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	v727 = F___pthread_rwlock_trywrlock(m, v704)
	mBase = m.M
	if v727 != int32(10) {
		goto L166
	} else {
		goto L176
	}
L170:
	;
	goto L169
L171:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v717 != 0 {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v718 = base.AtomicFence(m)
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v719 == int32(0) {
		goto L170
	} else {
		goto L173
	}
L173:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v722 != 0 {
		goto L170
	} else {
		goto L174
	}
L174:
	;
	v723 = base.AtomicFence(m)
	v725 = v712 + int32(2)
	if v725 != 0 {
		v712 = v725
		goto L168
	} else {
		goto L175
	}
L175:
	;
	goto L170
L176:
	;
	goto L177
L177:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v733 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	goto L166
L179:
	;
	v767 = F___pthread_rwlock_trywrlock(m, v704)
	mBase = m.M
	if v767 == int32(10) {
		goto L177
	} else {
		goto L189
	}
L180:
	;
	goto L181
L181:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v743 = base.AtomicRmwCmpxchg32(m, v704, int32(4), v739, v739+int32(1))
	if v739 != v743 {
		goto L181
	} else {
		goto L183
	}
L182:
	;
	v746 = v733 | int32(-2147483648)
	v748 = base.AtomicRmwCmpxchg32(m, v704, int32(0), v733, v746)
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 8, 4)))
	v750 = F___timedwait(m, v704, v746)
	mBase = m.M
	goto L184
L183:
	;
	goto L182
L184:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v758 = base.AtomicRmwCmpxchg32(m, v704, int32(4), v754, v754-int32(1))
	if v754 != v758 {
		goto L184
	} else {
		goto L186
	}
L185:
	;
	if v750 == int32(0) {
		goto L179
	} else {
		goto L187
	}
L186:
	;
	goto L185
L187:
	;
	if v750 != int32(27) {
		goto L166
	} else {
		goto L188
	}
L188:
	;
	goto L179
L189:
	;
	goto L178
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4))) = v773
	goto L192
L191:
	;
	goto L192
L192:
	;
	if v773 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 4, 4))) = v776
	goto L195
L194:
	;
	goto L195
L195:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 8))) = int64(0)
	v780 = int32(27400632)
	goto L197
L196:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	F_net_end(m, v813+int32(576))
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		v944 = v683
		goto L3
	} else {
		goto L209
	}
L197:
	;
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	v792 = int32(1)
	v796 = v791 & int32(2147483647)
	if v796 != v792 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	if v803 != 0 {
		goto L206
	} else {
		goto L207
	}
L199:
	;
	v799 = v791 - v792
	goto L201
L200:
	;
	v799 = int32(0)
	goto L201
L201:
	;
	if v796 != int32(2147483647) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v803 = v799
	goto L204
L203:
	;
	v803 = int32(0)
	goto L204
L204:
	;
	v805 = base.AtomicRmwCmpxchg32(m, v780, int32(0), v791, v803)
	if v805 != v791 {
		goto L197
	} else {
		goto L205
	}
L205:
	;
	goto L198
L206:
	;
	goto L196
L207:
	;
	v807 = int32(0)
	if base.B2i32(v790 == v807)&base.B2i32(v807 <= v791) != 0 {
		goto L206
	} else {
		goto L208
	}
L208:
	;
	F___wasilibc_futex_wake_wasix(m, v780, v796)
	mBase = m.M
	goto L206
L209:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 576, 4))) = int32(0)
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 4)))
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 4, 4)))
	m.T0[v822].(func(*base.Module, int32))(m, v818)
	mBase = m.M
	v824 = m.ExcPending
	if v824 != 0 {
		v944 = v683
		goto L3
	} else {
		goto L210
	}
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(0)
	if v143 != 0 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	F__Z15set_current_thdP3THD(m, v143)
	mBase = m.M
	v830 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 7396, 4))) = v830
	v832 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 120, 8))) = v832
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 7396, 4)))
	v835 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 10320, 8)))
	if v835 == int64(0) {
		goto L216
	} else {
		goto L217
	}
L212:
	;
	goto L213
L213:
	;
	v862 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27477052), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))) = v862
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v678
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v868 = F_fprintf(m, v866, int32(8930735), v80)
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		v944 = v683
		goto L3
	} else {
		goto L222
	}
L214:
	;
	goto L213
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 10328, 4))) = int32(0)
	v845 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 10308, 4))) = v845
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	F_my_get_stack_bounds(m, v143+int32(5428), v842+int32(108), v852)
	mBase = m.M
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 576, 4)))
	if v854 != 0 {
		goto L219
	} else {
		goto L220
	}
L216:
	;
	v838 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 10320, 8))) = v838
	v842 = v834
	goto L215
L217:
	;
	goto L218
L218:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 128, 8))) = v835
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 7396, 4)))
	v842 = v841
	goto L215
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 660, 4))) = v143
	goto L221
L220:
	;
	goto L221
L221:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 7396, 4)))
	F_thr_lock_info_init(m, v143+int32(5192), v858)
	mBase = m.M
	goto L214
L222:
	;
	m.G0 = v80 + int32(288)
	goto L15
L223:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L224:
	;
	F__ZNSt3__25mutex4lockEv(m, v51)
	mBase = m.M
	v911 = m.ExcPending
	if v911 != 0 {
		v944 = v683
		goto L3
	} else {
		goto L231
	}
L225:
	;
	goto L224
L226:
	;
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 144, 1))))
	if v885 == int32(0) {
		goto L225
	} else {
		goto L227
	}
L227:
	;
	v890 = F_pthread_mutex_destroy(m, v880+int32(56))
	mBase = m.M
	v893 = F_pthread_cond_destroy(m, v880+int32(4))
	mBase = m.M
	v895 = F___pthread_mutex_lock(m, int32(18966624))
	mBase = m.M
	v896 = int32(18966424)
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
	v900 = v898 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v900
	if v900 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v905 = F_pthread_cond_signal(m, int32(18966680))
	mBase = m.M
	goto L230
L229:
	;
	goto L230
L230:
	;
	v907 = F___pthread_mutex_unlock(m, int32(18966624))
	mBase = m.M
	F___wrap_free(m, v880)
	mBase = m.M
	goto L225
L231:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 304, 4))) = v678
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v915 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 280, 1))) = uint8(v915)
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v918 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 289, 1))) = uint8(v918)
	v920 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 632, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 632, 8))) = v920 + int64(1)
	F__ZNSt3__218condition_variable10notify_allEv(m, v51+int32(72))
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		v944 = v683
		goto L3
	} else {
		goto L232
	}
L232:
	;
	F__ZNSt3__25mutex6unlockEv(m, v51)
	mBase = m.M
	v929 = m.ExcPending
	if v929 != 0 {
		v944 = v683
		goto L3
	} else {
		goto L233
	}
L233:
	;
	m.G0 = v47 + int32(32)
	goto L2
L234:
	;
	return int32(0)
L235:
	;
	{
		m.ExcTag = uint32(v949)
		m.ExcVals[0] = uint64(v950)
		m.ExcPending = 1
	}
	goto L234
L236:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4))) = int32(0)
	if v974 != 0 {
		goto L241
	} else {
		goto L242
	}
L237:
	;
	v967 = base.AtomicRmwAdd32(m, v962, int32(4), int32(-1))
	if v967 != 0 {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 0, 4)))
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 8, 4)))
	m.T0[v969].(func(*base.Module, int32))(m, v962)
	mBase = m.M
	v971 = m.ExcPending
	if v971 != 0 {
		goto L234
	} else {
		goto L239
	}
L239:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v962)
	mBase = m.M
	v973 = m.ExcPending
	if v973 != 0 {
		goto L234
	} else {
		goto L240
	}
L240:
	;
	goto L236
L241:
	;
	v977 = F__ZNSt3__215__thread_structD2Ev(m, v974)
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L234
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	if v672 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L244:
	;
	if v977 == int32(0) {
		goto L246
	} else {
		goto L247
	}
L245:
	;
	goto L243
L246:
	;
	F_dlfree(m, v977)
	mBase = m.M
	goto L245
L247:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v982 == int32(0) {
		goto L246
	} else {
		goto L248
	}
L248:
	;
	v986 = F_malloc_usable_size(m, v977)
	mBase = m.M
	v989 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v986))
	goto L246
L249:
	;
	m.G0 = v683 + int32(16)
	return int32(0)
L250:
	;
	F_dlfree(m, v672)
	mBase = m.M
	goto L249
L251:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v994 == int32(0) {
		goto L250
	} else {
		goto L252
	}
L252:
	;
	v998 = F_malloc_usable_size(m, v672)
	mBase = m.M
	v1001 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v998))
	goto L250
}

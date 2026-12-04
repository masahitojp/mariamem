package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Create_func_addtime12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(136))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(0)
			v23 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v23)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v38 = v36 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v38)
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 8))) = int64(4294967296)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16677428)
			v46 = v41 | v40
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v46)
		} else {
		}
		return v8
	}
}
func F__ZN19create_table_info_t16create_table_defEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v24 int32
	_ = v24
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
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
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v180 int32
	_ = v180
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v222 int64
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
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
	var v270 int64
	_ = v270
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v685 int32
	_ = v685
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v721 int32
	_ = v721
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v829 int32
	_ = v829
	var v852, v852__h uint64
	_, _ = v852, v852__h
	var v855 int32
	_ = v855
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v941 int32
	_ = v941
	var v947 int32
	_ = v947
	var v951 int64
	_ = v951
	var v956 int32
	_ = v956
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1008 int32
	_ = v1008
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1029 int32
	_ = v1029
	var v1035 int32
	_ = v1035
	var v1051 int32
	_ = v1051
	var v1075 int32
	_ = v1075
	var v1076 int64
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1092 int32
	_ = v1092
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1120 int32
	_ = v1120
	var v1150 int32
	_ = v1150
	var v1168 int32
	_ = v1168
	var v1172 int32
	_ = v1172
	var v1194 int32
	_ = v1194
	var v1196 int32
	_ = v1196
	var v1202 int32
	_ = v1202
	var v1208 int32
	_ = v1208
	v2 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(1280)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 176, 4)))
	v31 = l0 + int32(20)
	v32 = F_strlen(m, v31)
	mBase = m.M
	if base.Ui32(int32(655)) <= base.Ui32(v32) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v26 + int32(1280)
	return v1208
L2:
	;
	v35 = int32(1632)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v36, int32(1), v35, int32(8599124), int32(0))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v31-int32(1))), 0, 1))))
	if v48 == int32(47) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v1208 = v35
	goto L1
L7:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v51, int32(1), int32(1632), int32(8407849), int32(0))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L12
L10:
	;
	v1208 = int32(1103)
	goto L1
L11:
	;
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 8, 4)))
	if v1168 == int32(0) {
		v1208 = v1150
		goto L1
	} else {
		goto L253
	}
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 712, 1))))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 596, 4)))
	v65 = int32(0)
	v67 = base.B2i32(base.Ui32(v61) < base.Ui32(int32(11))) & base.B2i32(v64 != v65)
	if v67 == v65 {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	v1150 = int32(168)
	goto L11
L14:
	;
	v1075 = int32(m.ExcTag)
	v1076 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v1079 = m.G0
	v1081 = v26 + int32(596)
	v1082 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 4, 1))))
	if v1082 != int32(1) {
		goto L242
	} else {
		goto L243
	}
L15:
	;
	F__Z19dict_mem_table_freeP12dict_table_t(m, v371)
	mBase = m.M
	v1051 = m.ExcPending
	if v1051 != 0 {
		goto L14
	} else {
		goto L241
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = v371
	v1150 = int32(0)
	goto L11
L17:
	;
	goto L237
L18:
	;
	goto L232
L19:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 4))) = v31
	goto L77
L20:
	;
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16880320, 0, 8)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v228 = int32(0)
	v232 = v228
	v235 = v60
	v236 = v228
	goto L45
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 588, 4)))
	if v70 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v192 = l0 + int32(4)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 592, 4)))
	v194 = int32(0)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 588, 4)))
	if v195 == v194 {
		v339 = v2
		v345 = v193
		v347 = v2
		v352 = v192
		v356 = v194
		goto L19
	} else {
		goto L44
	}
L24:
	;
	v75 = int32(0)
	v339 = v2
	v345 = v75
	v347 = v2
	v352 = l0 + int32(4)
	v356 = v75
	goto L19
L25:
	;
	goto L26
L26:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 116, 4)))
	if v70 != int32(1) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v210 = v70
	v212 = v180
	v217 = l0 + int32(4)
	goto L20
L28:
	;
	v85 = v77
	v90 = v2
	v98 = v2
	goto L31
L29:
	;
	v138 = v2
	v146 = v2
	goto L30
L30:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v138<<(uint(int32(2))%32))), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 124, 4)))
	if v159 != 0 {
		goto L41
	} else {
		goto L42
	}
L31:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 124, 4)))
	if v108 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v70&int32(1) == int32(0) {
		v180 = v126
		goto L27
	} else {
		goto L40
	}
L33:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v113 = base.B2i32(v109 != int32(1))
	goto L35
L34:
	;
	v113 = int32(0)
	goto L35
L35:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(4))), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 124, 4)))
	if v118 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	v123 = base.B2i32(v119 != int32(1))
	goto L38
L37:
	;
	v123 = int32(0)
	goto L38
L38:
	;
	v126 = v113 + v98 + v123
	v128 = v90 + int32(2)
	if v70&int32(-2) != v128 {
		v85 = v85 + int32(8)
		v90 = v128
		v98 = v126
		goto L31
	} else {
		goto L39
	}
L39:
	;
	goto L32
L40:
	;
	v138 = v128
	v146 = v126
	goto L30
L41:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v164 = base.B2i32(v160 != int32(1))
	goto L43
L42:
	;
	v164 = int32(0)
	goto L43
L43:
	;
	v180 = v164 + v146
	goto L27
L44:
	;
	v210 = v193
	v212 = v2
	v217 = v192
	goto L20
L45:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 116, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v232)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 124, 4)))
	if v256 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v331 = int32(0)
	v339 = v331
	v345 = v210
	v347 = v212
	v352 = v217
	v356 = v331
	goto L19
L47:
	;
	v328 = v236 + int32(1)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 588, 4)))
	if base.Ui32(v328) < base.Ui32(v329) {
		v232 = v232 + int32(4)
		v235 = v321
		v236 = v328
		goto L45
	} else {
		goto L76
	}
L48:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 4, 4)))
	if v257 != int32(1) {
		v321 = v235
		goto L47
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	goto L52
L51:
	;
	goto L50
L52:
	;
	v262 = F__Z33get_innobase_type_from_mysql_typePjPK5Field(m, v26+int32(80), v255)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L57
L54:
	;
	goto L14
L55:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 152, 4)))
	v266 = m.T0[v265].(func(*base.Module, int32) int32)(m, v255)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	goto L53
L57:
	;
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 24, 8)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 4, 4)))
	v279 = m.T0[v278].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v270), base.I32_wrap_i64(int64(base.Ui64(v270)>>(uint(int64(32))%64))), base.I32_wrap_i64(v222), base.I32_wrap_i64(int64(base.Ui64(v222)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v279 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L14
L60:
	;
	goto L58
L61:
	;
	if v262 != int32(6) {
		goto L18
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v321 = v320
	goto L47
L64:
	;
	if v266 != int32(8) {
		goto L18
	} else {
		goto L65
	}
L65:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 4)))
	if v287 != 0 {
		goto L18
	} else {
		goto L66
	}
L66:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 24, 4)))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8787882, 0, 1))))
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
	if v293 == int32(0) {
		v316 = v292
		v317 = v293
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v317-v316 != 0 {
		goto L18
	} else {
		goto L75
	}
L68:
	;
	goto L67
L69:
	;
	if v292 != v293 {
		v316 = v292
		v317 = v293
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v301 = v288 + int32(1)
	v302 = int32(8787883)
	goto L71
L71:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	if v306 == int32(0) {
		v316 = v305
		v317 = v306
		goto L68
	} else {
		goto L73
	}
L72:
	;
	v316 = v305
	v317 = v306
	goto L68
L73:
	;
	v309 = int32(1)
	if v305 == v306 {
		v301 = v301 + v309
		v302 = v302 + v309
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v339 = v236
	v345 = v210
	v347 = v212
	v352 = v217
	v356 = int32(1)
	goto L19
L76:
	;
	goto L46
L77:
	;
	v363 = int32(0)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	v371 = F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm(m, v26+int32(80), v363, v345+base.B2i32(v356 == v363)&int32(base.Ui32(v357)>>(uint(int32(2))%32)), v347, v370, v357)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 1))))
	if v373&int32(4) != 0 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L14
L80:
	;
	goto L78
L81:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 340, 4)))
	if v356 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 36, 4)))
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1060, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 36, 4))) = v380&int32(-8388609) | v383<<(uint(int32(23))%32)
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 1))))
	if v388&int32(64) == int32(0) {
		v439 = int32(0)
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v378 = v339
	goto L86
L85:
	;
	v378 = v345 - v347
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 12, 4))) = v378
	goto L83
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 24, 4))) = v439
	goto L100
L88:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 1))))
	if v393 == int32(0) {
		goto L17
	} else {
		goto L89
	}
L89:
	;
	v397 = l0 + int32(536)
	v398 = F_strlen(m, v397)
	mBase = m.M
	v400 = v398 + int32(1)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 20, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+int32(24))), 0, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+int32(36))), 0, 4)))
	v412 = v398&int32(-8) + int32(8)
	v413 = v408 + v412
	if base.Ui32(v405) < base.Ui32(v413) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	if v400 == int32(0) {
		v439 = v434
		goto L87
	} else {
		goto L99
	}
L91:
	;
	goto L94
L92:
	;
	v424 = v402
	v425 = v408
	v426 = v413
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(36))), 0, 4))) = v426
	v434 = v424 + v425
	goto L90
L94:
	;
	v415 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v401, v400)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v417 = int32(0)
	if v415 == v417 {
		v434 = v417
		goto L90
	} else {
		goto L98
	}
L96:
	;
	goto L14
L97:
	;
	goto L95
L98:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(36))), 0, 4)))
	v424 = v415
	v425 = v422
	v426 = v422 + v412
	goto L93
L99:
	;
	base.MemoryCopy(m, v434, v397, v400)
	v439 = v434
	goto L87
L100:
	;
	v446 = int32(0)
	v449 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v446, int32(1000), v446)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v449 != 0 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L14
L103:
	;
	goto L101
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 8, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 4, 4))) = v449
	goto L106
L105:
	;
	goto L106
L106:
	;
	v459 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 600, 1))) = uint8(v459)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 596, 4))) = v449
	v462 = int32(0)
	v469 = v462
	v472 = v462
	goto L107
L107:
	;
	if base.Ui32(v472) < base.Ui32(v345) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	if v347 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L109:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 116, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v469<<(uint(int32(2))%32))), 0, 4)))
	v494 = int32(0)
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 776, 4)))
	if v496 == v494 {
		v511 = v494
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L111
L111:
	;
	goto L108
L112:
	;
	v514 = F__Z33get_innobase_type_from_mysql_typePjPK5Field(m, v26+int32(604), v493)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L14
	} else {
		goto L119
	}
L113:
	;
	v500 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 780, 2))))
	if v500 == v469 {
		v511 = int32(16384)
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v503 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 782, 2))))
	if v503 == v469 {
		v511 = int32(32768)
		goto L112
	} else {
		goto L115
	}
L115:
	;
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 99, 1))))
	if v507&int32(32) != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v510 = int32(0)
	goto L118
L117:
	;
	v510 = int32(49152)
	goto L118
L118:
	;
	v511 = v510
	goto L112
L119:
	;
	if v514 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 12, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v520
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v519
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v518, int32(1), int32(1005), int32(8848436), v26)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L14
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 8, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 208, 4)))
	v531 = m.T0[v530].(func(*base.Module, int32) int32)(m, v493)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L14
	} else {
		goto L124
	}
L123:
	;
	goto L15
L124:
	;
	v533 = int32(0)
	if base.Ui32(int32(13)) < base.Ui32(v514) {
		v561 = v533
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 152, 4)))
	v564 = m.T0[v563].(func(*base.Module, int32) int32)(m, v493)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L14
	} else {
		goto L132
	}
L126:
	;
	if int32(1)<<(uint(v514)%32)&int32(12350) == int32(0) {
		v561 = v533
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 444, 4)))
	v544 = m.T0[v543].(func(*base.Module, int32) int32)(m, v493)
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L14
	} else {
		goto L128
	}
L128:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4)))
	if base.Ui32(v546) < base.Ui32(int32(32768)) {
		v561 = v546
		goto L125
	} else {
		goto L129
	}
L129:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v546
	v551 = int32(1005)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v549, int32(1), v551, int32(8830106), v26+int32(32))
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L14
	} else {
		goto L130
	}
L130:
	;
	F__Z19dict_mem_table_freeP12dict_table_t(m, v371)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L14
	} else {
		goto L131
	}
L131:
	;
	v1150 = v551
	goto L11
L132:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 240, 4)))
	v568 = m.T0[v567].(func(*base.Module, int32) int32)(m, v493)
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L14
	} else {
		goto L133
	}
L133:
	;
	if v568 == int32(15) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 148, 4)))
	if v575 == int32(2) {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	v580 = v564
	v582 = int32(0)
	goto L136
L136:
	;
	v584 = v493 + int32(24)
	v585 = F__Z25dict_col_name_is_reservedRK25st_mysql_const_lex_string(m, v584)
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L14
	} else {
		goto L140
	}
L137:
	;
	v578 = int32(4096)
	goto L139
L138:
	;
	v578 = int32(0)
	goto L139
L139:
	;
	v580 = v564 - v575
	v582 = v578
	goto L136
L140:
	;
	if v585 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v587
	F_my_error(m, int32(1166), int32(0), v26+int32(16))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L14
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	if v528 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L15
L145:
	;
	v597 = int32(0)
	goto L147
L146:
	;
	v597 = int32(256)
	goto L147
L147:
	;
	if v531 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v600 = int32(1024)
	goto L150
L149:
	;
	v600 = int32(0)
	goto L150
L150:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 124, 4)))
	if v601 != 0 {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 124, 4)))
	if v643 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L152:
	;
	v642 = int32(1)
	goto L151
L153:
	;
	if v67 != 0 {
		v642 = int32(0)
		goto L151
	} else {
		goto L160
	}
L154:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 4, 4)))
	if v602 != int32(1) {
		goto L153
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 24, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 240, 4)))
	v608 = m.T0[v607].(func(*base.Module, int32) int32)(m, v493)
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L14
	} else {
		goto L158
	}
L157:
	;
	goto L156
L158:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 604, 4)))
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v371, v449, v605, v514, v608|v610|(v511|v561<<(uint(int32(16))%32)|v597|v600|v582), v580)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L14
	} else {
		goto L159
	}
L159:
	;
	goto L152
L160:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 24, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 240, 4)))
	v631 = m.T0[v630].(func(*base.Module, int32) int32)(m, v493)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L14
	} else {
		goto L161
	}
L161:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 604, 4)))
	F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm(m, v371, v449, v622, v514, v597|v561<<(uint(int32(16))%32)|v511|v600|v582|(v631|v633)|int32(8192), v580, v469, int32(0))
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L14
	} else {
		goto L162
	}
L162:
	;
	goto L152
L163:
	;
	v469 = v469 + int32(1)
	v472 = v642 + v472
	goto L107
L164:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 4, 4)))
	if v646 != int32(1) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v649 = m.G0
	v651 = v649 - int32(16)
	m.G0 = v651
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 52, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 40, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 60, 4)))
	if v655 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v660 = F__ZnwmRKSt9nothrow_t(m, int32(4), int32(16489012))
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L14
	} else {
		goto L169
	}
L167:
	;
	v665 = v655
	goto L168
L168:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 44, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 8, 4))) = int32(1)
	v670 = F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb(m)
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L14
	} else {
		goto L173
	}
L169:
	;
	if v660 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4))) = int32(0)
	goto L172
L171:
	;
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 60, 4))) = v660
	v665 = v660
	goto L168
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 12, 4))) = v670
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4))) = v667
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 12, 4)))
	v675 = int32(1023)
	v678 = v654&v675 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 16, 4))) = v678 + int32(base.Ui32(v666)>>(uint(int32(10))%32))&v675
	v685 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 12, 4))) = v685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 8, 4))) = v685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 4, 4))) = v653 + v678*int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4))) = v674
	m.G0 = v651 + int32(16)
	goto L163
L174:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 60, 4)))
	if v781 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L175:
	;
	v709 = int32(0)
	v712 = v709
	v721 = v709
	goto L176
L176:
	;
	if base.Ui32(v345) <= base.Ui32(v712) {
		goto L174
	} else {
		goto L178
	}
L178:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 116, 4)))
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v712<<(uint(int32(2))%32))), 0, 4)))
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 124, 4)))
	if v741 == int32(0) {
		v755 = v721
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v712 = v712 + int32(1)
	v721 = v755
	goto L176
L180:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 4, 4)))
	if v744 == int32(1) {
		v755 = v721
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 56, 4)))
	F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t(m, v371, v740, v747+v721<<(uint(int32(5))%32))
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L14
	} else {
		goto L182
	}
L182:
	;
	v755 = v721 + int32(1)
	goto L179
L183:
	;
	v910 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 1))))
	v913 = int32(0)
	if v356|base.B2i32(v910&int32(4) == v913) == v913 {
		goto L200
	} else {
		goto L201
	}
L184:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 4)))
	if v784 == int32(0) {
		goto L183
	} else {
		goto L185
	}
L185:
	;
	v790 = int32(0)
	goto L186
L186:
	;
	if base.Ui32(v345) <= base.Ui32(v790) {
		goto L183
	} else {
		goto L188
	}
L188:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 116, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813+v790<<(uint(int32(2))%32))), 0, 4)))
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 124, 4)))
	if v818 == int32(0) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v790 = v790 + int32(1)
	goto L186
L190:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 4, 4)))
	if v821 != int32(1) {
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 60, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 0, 4)))
	if v825 == int32(0) {
		goto L189
	} else {
		goto L192
	}
L192:
	;
	v829 = v825
	goto L193
L193:
	;
	v852, v852__h = base.Simd_p_v128_load(m, v829, int32(4))
	base.Simd_p_v128_store(m, v26, int32(80), v852, v852__h)
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	if v790 == v855 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	goto L189
L195:
	;
	F__Z32innodb_base_col_setup_for_storedPK12dict_table_tPK5FieldP12dict_s_col_t(m, v371, v817, v26+int32(80))
	mBase = m.M
	v860 = m.ExcPending
	if v860 != 0 {
		goto L14
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 0, 4)))
	if v861 != 0 {
		v829 = v861
		goto L193
	} else {
		goto L199
	}
L198:
	;
	goto L189
L199:
	;
	goto L194
L200:
	;
	F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t(m, v371, v449)
	mBase = m.M
	v919 = m.ExcPending
	if v919 != 0 {
		goto L14
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t(m, v371, v449)
	mBase = m.M
	v921 = m.ExcPending
	if v921 != 0 {
		goto L14
	} else {
		goto L204
	}
L203:
	;
	goto L202
L204:
	;
	v922 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 37, 1))))
	if v922&int32(64) != 0 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v926 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744976, 0, 1))))
	v927 = int32(0)
	v928 = base.B2i32(v926 != v927)
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
	if (v928|base.B2i32(v929 != int32(1)))&base.B2i32(base.B2i32(v929 == int32(2))&v928 == v927) == v927 {
		goto L208
	} else {
		goto L209
	}
L206:
	;
	goto L207
L207:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v961 = F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t(m, v371, v960)
	mBase = m.M
	v962 = m.ExcPending
	if v962 != 0 {
		goto L14
	} else {
		goto L215
	}
L208:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v941, int32(1), int32(1478), int32(8842174), int32(0))
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L14
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	v951 = base.AtomicRmwAdd64(m, int32(176), int32(18741760), int64(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 32, 4))) = int32(-2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 8))) = v951
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 28, 4))) = v956
	F__ZN12dict_table_t12add_to_cacheEv(m, v371)
	mBase = m.M
	v959 = m.ExcPending
	if v959 != 0 {
		goto L14
	} else {
		goto L212
	}
L211:
	;
	goto L210
L212:
	;
	goto L16
L213:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1013 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v961, v1011, v1012)
	mBase = m.M
	v1014 = m.ExcPending
	if v1014 != 0 {
		goto L14
	} else {
		goto L231
	}
L214:
	;
	v963 = F_strlen(m, v31)
	mBase = m.M
	if base.Ui32(int32(321)) <= base.Ui32(v963) {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	switch v961 {
	case 0:
		goto L16
	default:
		goto L213
	case 17:
		goto L214
	}
L216:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756707), int32(8706166), int32(3365))
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L14
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v963 != 0 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L220:
	;
	base.MemoryCopy(m, v26+int32(944), v31, v963)
	goto L222
L221:
	;
	goto L222
L222:
	;
	v976 = v26 + int32(944)
	v978 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976+v963)), 0, 1))) = uint8(v978)
	v985 = F__Z16explain_filenameP3THDPKcPcj26enum_explain_filename_mode(m, v971, v976, v26+int32(608))
	mBase = m.M
	v986 = m.ExcPending
	if v986 != 0 {
		goto L14
	} else {
		goto L223
	}
L223:
	;
	if base.Ui32(int32(511)) <= base.Ui32(v985) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v989 = int32(511)
	goto L226
L225:
	;
	v989 = v985
	goto L226
L226:
	;
	if v989 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	base.MemoryCopy(m, v26+int32(80), v26+int32(608), v989)
	goto L229
L228:
	;
	goto L229
L229:
	;
	v996 = v26 + int32(80)
	v998 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996+v989)), 0, 1))) = uint8(v998)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = v996
	F_my_error(m, int32(1050), v998, v26+int32(48))
	mBase = m.M
	v1008 = m.ExcPending
	if v1008 != 0 {
		goto L14
	} else {
		goto L230
	}
L230:
	;
	goto L213
L231:
	;
	v1150 = v1013
	goto L11
L232:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1464, 4)))
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v1015, int32(1), int32(1478), int32(8467179), int32(0))
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	v1208 = int32(168)
	goto L1
L234:
	;
	goto L14
L235:
	;
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = v1022
	F_my_error(m, int32(1166), int32(0), v26-int32(-64))
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L234
	} else {
		goto L236
	}
L236:
	;
	goto L233
L237:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8877778), int32(8706166), int32(10951))
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L239:
	;
	goto L14
L240:
	;
	goto L238
L241:
	;
	goto L13
L242:
	;
	{
		m.ExcTag = uint32(v1075)
		m.ExcVals[0] = uint64(v1076)
		m.ExcPending = 1
	}
	goto L5
L243:
	;
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 0, 4)))
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 8, 4)))
	if v1086 == int32(0) {
		goto L242
	} else {
		goto L244
	}
L244:
	;
	v1092 = v1086
	goto L245
L245:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 16, 4)))
	goto L247
L246:
	;
	goto L242
L247:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1085, v1092)
	mBase = m.M
	v1114 = m.ExcPending
	if v1114 != 0 {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	if v1112 != 0 {
		v1092 = v1112
		goto L245
	} else {
		goto L252
	}
L249:
	;
	m.ExcPending = 0
	m.G0 = v1079
	F__ZSt9terminatev(m)
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		goto L5
	} else {
		goto L251
	}
L250:
	;
	goto L248
L251:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L252:
	;
	goto L246
L253:
	;
	v1172 = v1168
	goto L254
L254:
	;
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 16, 4)))
	goto L256
L255:
	;
	v1208 = v1150
	goto L1
L256:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v449, v1172)
	mBase = m.M
	v1196 = m.ExcPending
	if v1196 != 0 {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	if v1194 != 0 {
		v1172 = v1194
		goto L254
	} else {
		goto L261
	}
L258:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v1202 = m.ExcPending
	if v1202 != 0 {
		goto L5
	} else {
		goto L260
	}
L259:
	;
	goto L257
L260:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L261:
	;
	goto L255
}

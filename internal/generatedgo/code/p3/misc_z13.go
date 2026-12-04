package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z13cleanup_itemsP4Item(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v2 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 36, 4)))
	m.T0[v4].(func(*base.Module, int32))(m, v2)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 24, 4)))
	if v7 != 0 {
		v2 = v7
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F__Z13row_log_applyP5trx_tP12dict_index_tP5TABLEP16ut_stage_alter_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int64
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int64
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int64
	_ = v352
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int64
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v560 int32
	_ = v560
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v687 int32
	_ = v687
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v730 int32
	_ = v730
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v771 int64
	_ = v771
	var v773 int64
	_ = v773
	var v774 int64
	_ = v774
	var v800 int32
	_ = v800
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int64
	_ = v819
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v843 int32
	_ = v843
	var v869 int32
	_ = v869
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v995 int32
	_ = v995
	var v999 int32
	_ = v999
	var v1002 int64
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1020 int32
	_ = v1020
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1085 int32
	_ = v1085
	v5 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(176)
	m.G0 = v23
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = l1
	v31 = l1 + int32(160)
	F__Z14log_free_checkv(m)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v36 = m.G1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(4))), 0, 4)))
	goto L4
L3:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	if v63 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L4:
	;
	v41 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4)))))
	if v39 == v41 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v43 + int32(1)
	goto L3
L6:
	;
	goto L7
L7:
	;
	v47 = int32(0)
	v50 = base.AtomicRmwCmpxchg32(m, v31, v47, v47, int32(3))
	if v50 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v31)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v55 = base.AtomicRmwOr32(m, l1, int32(284), int32(-2147483648))
	if v55 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L10
L12:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v31, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v39))
	goto L3
L15:
	;
	goto L14
L16:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	v1071 = v1069 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v1071
	if v1071 != 0 {
		goto L231
	} else {
		goto L232
	}
L17:
	;
	v1042 = int32(0)
	if l3 == v1042 {
		v1051 = v1042
		goto L16
	} else {
		goto L230
	}
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 49, 1))))
	if v67&int32(8) != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v71 = l1 + int32(32)
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
	v76 = v72&int32(1023) + int32(3)
	v79 = F___wrap_malloc(m, v76<<(uint(int32(1))%32))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 2))) = uint16(v76)
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
	v84 = v82 & int32(1023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 2, 2))) = uint16(v84)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v88 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v90 = v88
	goto L23
L22:
	;
	v90 = int32(64)
	goto L23
L23:
	;
	v92 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v90, int32(0))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if v92 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = v92
	goto L27
L26:
	;
	goto L27
L27:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v104 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v106 = v104
	goto L30
L29:
	;
	v106 = int32(64)
	goto L30
L30:
	;
	v108 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v106, int32(0))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	if v108 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4))) = v108
	goto L34
L33:
	;
	goto L34
L34:
	;
	v118 = int32(12)
	v119 = F__Z18trx_is_interruptedPK5trx_t(m, l0)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L38
	}
L35:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
	if v893 != 0 {
		goto L207
	} else {
		goto L208
	}
L36:
	;
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v869 | int32(1024)
	goto L35
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v843
	goto L36
L38:
	;
	if v119 != 0 {
		v843 = v118
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v135 = v5
	v139 = v5
	goto L47
L40:
	;
	v800 = v23 + int32(28)
	base.MemoryFill(m, v800, int32(0), int32(140))
	v806 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v800)
	mBase = m.M
	v807 = m.ExcPending
	if v807 != 0 {
		goto L1
	} else {
		goto L199
	}
L41:
	;
	v771 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27621240, 0, 8)))
	v773 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
	v774 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 65624, 4))))
	if base.Ui64(v773*(v774+int64(1))) < base.Ui64(v771) {
		goto L36
	} else {
		goto L198
	}
L42:
	;
	if v730 == int32(0) {
		goto L35
	} else {
		goto L196
	}
L43:
	;
	v702 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4)))))
	if v39 == v702 {
		goto L185
	} else {
		goto L186
	}
L44:
	;
	v678 = int32(37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v678
	if v161 == v162 {
		goto L36
	} else {
		goto L184
	}
L45:
	;
	F__ZN2ib5errorD2Ev(m, v196)
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L1
	} else {
		goto L183
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v673
	v687 = v673
	goto L43
L47:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v142
	if v142 != 0 {
		v730 = v142
		goto L42
	} else {
		goto L49
	}
L48:
	;
	F__ZN2ib5errorD2Ev(m, v339)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L1
	} else {
		goto L182
	}
L49:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 1))))
	if v144&int32(8) != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 131200, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 65624, 4)))
	if base.Ui32(v162) < base.Ui32(v161) {
		goto L40
	} else {
		goto L56
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = int32(52)
	v753 = v141
	goto L41
L52:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v147&int32(4) != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v150 == int32(0) {
		goto L50
	} else {
		goto L54
	}
L54:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 49, 1))))
	if v153&int32(8) == int32(0) {
		goto L50
	} else {
		goto L55
	}
L55:
	;
	goto L51
L56:
	;
	v164 = base.B2i32(v161 != v162)
	if v164 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	goto L48
L58:
	;
	v631 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4)))))
	if v39 == v631 {
		goto L169
	} else {
		goto L170
	}
L59:
	;
	v603 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 65628, 4))) = v603
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 131204, 4))) = v603
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v603
	goto L35
L60:
	;
	if v135 != 0 {
		goto L125
	} else {
		goto L126
	}
L61:
	;
	if v161 != 0 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	v270 = v268 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v270
	v273 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
	if v270 != 0 {
		goto L91
	} else {
		goto L92
	}
L64:
	;
	v190 = v23 + int32(28)
	base.MemoryFill(m, v190, int32(0), int32(140))
	v196 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v190)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L1
	} else {
		goto L73
	}
L65:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if int32(0) < v167 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v183 = v141
	goto L67
L67:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 65628, 4)))
	if v184 == int32(0) {
		v587 = v183
		goto L59
	} else {
		goto L72
	}
L68:
	;
	v171 = F___wrap_ftruncate(m, v167, int64(0))
	mBase = m.M
	if v171 == int32(-1) {
		goto L64
	} else {
		goto L71
	}
L69:
	;
	v175 = v141
	goto L70
L70:
	;
	v176 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 65624, 4))) = v176
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 131200, 4))) = v176
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v183 = v181
	goto L67
L71:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v175 = v174
	goto L70
L72:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 72, 4)))
	v397 = v187
	v398 = v183
	v402 = v187 + v184
	goto L60
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8912782)
	goto L74
L74:
	;
	v202 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v196, v23+int32(172))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v261 = int32(m.ExcTag)
	v262 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	F__ZN2ib5errorD2Ev(m, v196)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L1
	} else {
		goto L90
	}
L77:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v204 + int32(1)
	v210 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v202, v23+int32(24))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8919593)
	v216 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v210, v23+int32(172))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	v218 = m.G1
	v219 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v216, v218)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L76
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8809481)
	v225 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v219, v23+int32(172))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L76
	} else {
		goto L81
	}
L81:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v231 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = v253
	v257 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v225, v23+int32(172))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L76
	} else {
		goto L89
	}
L83:
	;
	v235 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v235
	v238 = v235
	goto L85
L84:
	;
	v238 = v231
	goto L85
L85:
	;
	v240 = v227 >> (uint(int32(31)) % 32)
	v242 = v227 ^ v240 - v240
	if base.Ui32(v242) <= base.Ui32(int32(79)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v246 = v242
	goto L88
L87:
	;
	v246 = int32(0)
	goto L88
L88:
	;
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246<<(uint(int32(1))%32))), 8390192, 2))))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 20, 4)))
	v253 = F___lctrans_impl(m, v249+int32(8388608), v252)
	mBase = m.M
	goto L82
L89:
	;
	goto L45
L90:
	;
	{
		m.ExcTag = uint32(v261)
		m.ExcVals[0] = uint64(v262)
		m.ExcPending = 1
	}
	goto L1
L91:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L1
	} else {
		goto L95
	}
L92:
	;
	v274 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v274))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(284), 4))), uint32(v274))
	v280 = int32(3)
	v282 = base.AtomicRmwSub32(m, l1, int32(160), v280)
	if v282 == v280 {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v31)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L1
	} else {
		goto L94
	}
L94:
	;
	goto L91
L95:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 65648, 4)))
	if v292 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v295 = int32(13)
	if v290 == int32(0) {
		v673 = v295
		goto L46
	} else {
		goto L99
	}
L97:
	;
	v321 = v291
	v322 = v292
	v324 = v290
	goto L98
L98:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v328 = v273 * base.I64_extend_i32_u(v161)
	v330 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16876920), v326, v322, v328, v324, int32(0))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L1
	} else {
		goto L104
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v290
	v302 = F_my_large_malloc(m, v23+int32(28), int32(0))
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L1
	} else {
		goto L100
	}
L100:
	;
	if v302 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 65648, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = int32(13)
	v687 = v295
	goto L43
L102:
	;
	goto L103
L103:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 65656, 4))) = v310
	v314 = base.AtomicRmwAdd32(m, int32(0), int32(27549892), v310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 65648, 4))) = v302
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 65652, 4))) = v317
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 65648, 4)))
	v321 = v319
	v322 = v320
	v324 = v317
	goto L98
L104:
	;
	if v330 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v333 = v23 + int32(28)
	base.MemoryFill(m, v333, int32(0), int32(140))
	v339 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v333)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L1
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v359 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8917337)
	goto L109
L109:
	;
	v345 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v339, v23+int32(172))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v351 = int32(m.ExcTag)
	v352 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	F__ZN2ib5errorD2Ev(m, v339)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L1
	} else {
		goto L114
	}
L112:
	;
	v349 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v345, l1+int32(12))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	goto L57
L114:
	;
	{
		m.ExcTag = uint32(v351)
		m.ExcVals[0] = uint64(v352)
		m.ExcPending = 1
	}
	goto L1
L115:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	v388 = int32(27621236)
	v389 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
	F_posix_fadvise(m, v387, v328, v389, int32(4))
	mBase = m.M
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 65648, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v397 = v393
	v398 = v392
	v402 = v393 + v395
	goto L60
L116:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 131220, 4)))
	v367 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v322, v363, v365, v328, int32(0))
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L1
	} else {
		goto L117
	}
L117:
	;
	if v367 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v371 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v371
	v687 = v371
	goto L43
L119:
	;
	goto L120
L120:
	;
	v376 = int32(0)
	v377 = base.AtomicRmwAdd32(m, int32(27703360), v376, int32(1))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	if v379 == v376 {
		goto L115
	} else {
		goto L121
	}
L121:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 131220, 4)))
	base.MemoryCopy(m, v322, v383, v379)
	goto L115
L122:
	;
	if v161 != v162 {
		v617 = v402
		v624 = int32(0)
		goto L58
	} else {
		goto L167
	}
L123:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8663687), int32(8704633), int32(3568))
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L1
	} else {
		goto L166
	}
L124:
	;
	if v161 == v162 {
		v730 = v419
		goto L42
	} else {
		goto L165
	}
L125:
	;
	v405 = v398 - v139 + int32(131200)
	if v405 != 0 {
		goto L128
	} else {
		goto L129
	}
L126:
	;
	v429 = v397
	goto L127
L127:
	;
	v433 = F__Z18trx_is_interruptedPK5trx_t(m, l0)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L1
	} else {
		goto L135
	}
L128:
	;
	base.MemoryCopy(m, v139, v397, v405)
	goto L130
L129:
	;
	goto L130
L130:
	;
	v411 = base.B2i32(v161 == v162)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v417 = F__ZL16row_log_apply_opP12dict_index_tP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_bPKhS8_Pt(m, l1, v23+int32(4), v23+int32(168), v92, v108, v411, v412+int32(65664), v412+int32(131200), v79)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L1
	} else {
		goto L131
	}
L131:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
	if v419 != 0 {
		goto L124
	} else {
		goto L132
	}
L132:
	;
	if v417 == int32(0) {
		goto L44
	} else {
		goto L133
	}
L133:
	;
	if base.Ui32(v417) <= base.Ui32(v139) {
		goto L123
	} else {
		goto L134
	}
L134:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 131204, 4))) = v417 - v139
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 131204, 4)))
	v429 = v397 + v427
	goto L127
L135:
	;
	if v433 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v437 = base.B2i32(v161 == v162)
	if v161 == v162 {
		goto L140
	} else {
		goto L141
	}
L137:
	;
	goto L138
L138:
	;
	v552 = int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v552
	if v161 != v162 {
		v687 = v552
		goto L43
	} else {
		goto L164
	}
L139:
	;
	if v161 == v162 {
		goto L40
	} else {
		goto L160
	}
L140:
	;
	v440 = v429
	goto L143
L141:
	;
	goto L142
L142:
	;
	v480 = v429
	goto L151
L143:
	;
	v463 = F__ZL16row_log_apply_opP12dict_index_tP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_bPKhS8_Pt(m, l1, v23+int32(4), v23+int32(168), v92, v108, int32(1), v440, v402, v79)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L1
	} else {
		goto L145
	}
L145:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
	if v465 != 0 {
		v730 = v465
		goto L42
	} else {
		goto L146
	}
L146:
	;
	if v463 == v402 {
		goto L122
	} else {
		goto L147
	}
L147:
	;
	if v463 == int32(0) {
		v525 = v440
		goto L139
	} else {
		goto L148
	}
L148:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 131204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 131204, 4))) = v470 + (v463 - v440)
	v474 = F__Z18trx_is_interruptedPK5trx_t(m, l0)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L1
	} else {
		goto L149
	}
L149:
	;
	if v474 == int32(0) {
		v440 = v463
		goto L143
	} else {
		goto L150
	}
L150:
	;
	v843 = v118
	goto L37
L151:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L1
	} else {
		goto L153
	}
L152:
	;
	v520 = int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v520
	v687 = v520
	goto L43
L153:
	;
	v505 = F__ZL16row_log_apply_opP12dict_index_tP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_bPKhS8_Pt(m, l1, v23+int32(4), v23+int32(168), v92, v108, int32(0), v480, v402, v79)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L1
	} else {
		goto L154
	}
L154:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
	if v507 != 0 {
		v687 = v507
		goto L43
	} else {
		goto L155
	}
L155:
	;
	if v505 == v402 {
		goto L122
	} else {
		goto L156
	}
L156:
	;
	if v505 == int32(0) {
		v525 = v480
		goto L139
	} else {
		goto L157
	}
L157:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 131204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 131204, 4))) = v512 + (v505 - v480)
	v516 = F__Z18trx_is_interruptedPK5trx_t(m, l0)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L1
	} else {
		goto L158
	}
L158:
	;
	if v516 == int32(0) {
		v480 = v505
		goto L151
	} else {
		goto L159
	}
L159:
	;
	goto L152
L160:
	;
	v543 = v402 - v525
	if v543 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	base.MemoryCopy(m, v544+int32(65664), v525, v543)
	goto L163
L162:
	;
	goto L163
L163:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v550 = v548 + int32(65664)
	v617 = v550 + v543
	v624 = v550
	goto L58
L164:
	;
	goto L36
L165:
	;
	v687 = v419
	goto L43
L166:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L167:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v587 = v582
	goto L59
L168:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 131204, 4))) = int32(0)
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 131200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 131200, 4))) = v657 + int32(1)
	v661 = F__Z18trx_is_interruptedPK5trx_t(m, l0)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L1
	} else {
		goto L180
	}
L169:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v633 + int32(1)
	goto L168
L170:
	;
	goto L171
L171:
	;
	v637 = int32(0)
	v640 = base.AtomicRmwCmpxchg32(m, v31, v637, v637, int32(3))
	if v640 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v31)
	mBase = m.M
	v642 = m.ExcPending
	if v642 != 0 {
		goto L1
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v645 = base.AtomicRmwOr32(m, l1, int32(284), int32(-2147483648))
	if v645 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	goto L174
L176:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v31, v645)
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L1
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v39))
	goto L168
L179:
	;
	goto L178
L180:
	;
	if v661 == int32(0) {
		v135 = v624
		v139 = v617
		goto L47
	} else {
		goto L181
	}
L181:
	;
	v843 = v118
	goto L37
L182:
	;
	v673 = int32(37)
	goto L46
L183:
	;
	v843 = int32(37)
	goto L37
L184:
	;
	v687 = v678
	goto L43
L185:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v704 + int32(1)
	v730 = v687
	goto L42
L186:
	;
	goto L187
L187:
	;
	v708 = int32(0)
	v711 = base.AtomicRmwCmpxchg32(m, v31, v708, v708, int32(3))
	if v711 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v31)
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L1
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	v716 = base.AtomicRmwOr32(m, l1, int32(284), int32(-2147483648))
	if v716 != 0 {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	goto L190
L192:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v31, v716)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L1
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v39))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
	v730 = v723
	goto L42
L195:
	;
	goto L194
L196:
	;
	if v730 != int32(52) {
		goto L36
	} else {
		goto L197
	}
L197:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v753 = v748
	goto L41
L198:
	;
	v843 = int32(56)
	goto L37
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8917293)
	goto L200
L200:
	;
	v812 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v806, v23+int32(172))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	F__ZN2ib5errorD2Ev(m, v806)
	mBase = m.M
	v826 = m.ExcPending
	if v826 != 0 {
		goto L1
	} else {
		goto L206
	}
L202:
	;
	v818 = int32(m.ExcTag)
	v819 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	F__ZN2ib5errorD2Ev(m, v806)
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L1
	} else {
		goto L205
	}
L203:
	;
	v816 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v812, l1+int32(12))
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	goto L201
L205:
	;
	{
		m.ExcTag = uint32(v818)
		m.ExcVals[0] = uint64(v819)
		m.ExcPending = 1
	}
	goto L1
L206:
	;
	v843 = int32(37)
	goto L37
L207:
	;
	v896 = v893
	goto L210
L208:
	;
	goto L209
L209:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if v937 != 0 {
		goto L214
	} else {
		goto L215
	}
L210:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v108, v896)
	mBase = m.M
	v916 = m.ExcPending
	if v916 != 0 {
		goto L1
	} else {
		goto L212
	}
L211:
	;
	goto L209
L212:
	;
	if v914 != 0 {
		v896 = v914
		goto L210
	} else {
		goto L213
	}
L213:
	;
	goto L211
L214:
	;
	v940 = v937
	goto L217
L215:
	;
	goto L216
L216:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 65648, 4)))
	if v982 != 0 {
		goto L221
	} else {
		goto L222
	}
L217:
	;
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v92, v940)
	mBase = m.M
	v960 = m.ExcPending
	if v960 != 0 {
		goto L1
	} else {
		goto L219
	}
L218:
	;
	goto L216
L219:
	;
	if v958 != 0 {
		v940 = v958
		goto L217
	} else {
		goto L220
	}
L220:
	;
	goto L218
L221:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 65656, 4)))
	v986 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v984)
	F_my_large_free(m, v982, v984)
	mBase = m.M
	v988 = m.ExcPending
	if v988 != 0 {
		goto L1
	} else {
		goto L224
	}
L222:
	;
	goto L223
L223:
	;
	if v79 == int32(0) {
		goto L226
	} else {
		goto L227
	}
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 65648, 4))) = int32(0)
	goto L223
L225:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
	if v1004 == int32(0) {
		goto L17
	} else {
		goto L229
	}
L226:
	;
	F_dlfree(m, v79)
	mBase = m.M
	goto L225
L227:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v995 == int32(0) {
		goto L226
	} else {
		goto L228
	}
L228:
	;
	v999 = F_malloc_usable_size(m, v79)
	mBase = m.M
	v1002 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v999))
	goto L226
L229:
	;
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v1007 | int32(1024)
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1012 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 48, 2))))
	v1014 = v1012 | int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 48, 2))) = uint16(v1014)
	v1016 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
	v1020 = v1016&int32(62463) | int32(2048)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))) = uint16(v1020)
	v1051 = v1004
	goto L16
L230:
	;
	v1045 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
	v1047 = v1045 & int32(62463)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))) = uint16(v1047)
	v1051 = v1042
	goto L16
L231:
	;
	m.G0 = v23 + int32(176)
	return v1051
L232:
	;
	v1073 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v1073))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(284), 4))), uint32(v1073))
	v1079 = int32(3)
	v1081 = base.AtomicRmwSub32(m, l1, int32(160), v1079)
	if v1081 == v1079 {
		goto L231
	} else {
		goto L233
	}
L233:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v31)
	mBase = m.M
	v1085 = m.ExcPending
	if v1085 != 0 {
		goto L1
	} else {
		goto L234
	}
L234:
	;
	goto L231
}
func F__Z13tdc_open_viewP3THDP10TABLE_LISTj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int64
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	v4 = int32(0)
	v7, v7__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(720)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(18521900)
	base.Simd_p_v128_store(m, v11, int32(176), v7, v7__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 624, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4))) = int32(18586424)
	base.Simd_p_v128_store(m, v11, int32(632), v7, v7__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 4))) = v11 + int32(544)
	v33 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l0, l1, int32(2), int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		v90 = int32(m.ExcTag)
		v91 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))))
		if v94 == int32(1) {
			v97 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))) = uint8(v97)
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4)))
			F_my_free(m, v99)
			mBase = m.M
			v101 = m.ExcPending
			if v101 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v109 = m.ExcPending
				if v109 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v90)
					m.ExcVals[0] = uint64(v91)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v90)
				m.ExcVals[0] = uint64(v91)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v33 == int32(0) {
			v113 = int32(1)
			v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))))
			if v115 == int32(1) {
				v118 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))) = uint8(v118)
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4)))
				F_my_free(m, v120)
				mBase = m.M
				v122 = m.ExcPending
				if v122 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v11 + int32(720)
					return v113
				}
			} else {
				m.G0 = v11 + int32(720)
				return v113
			}
		} else {
			v42 = F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb(m, l0, v33, l1, int32(base.Ui32(l2&int32(16384))>>(uint(int32(14))%32)))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				v90 = int32(m.ExcTag)
				v91 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))))
				if v94 == int32(1) {
					v97 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))) = uint8(v97)
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4)))
					F_my_free(m, v99)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v109 = m.ExcPending
						if v109 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v90)
							m.ExcVals[0] = uint64(v91)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v90)
						m.ExcVals[0] = uint64(v91)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v42|base.B2i32(l2&int32(1048576) == int32(0)) != 0 {
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v49 == int32(0) {
					} else {
						v52 = F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE(m, l1, l0, v33)
						mBase = m.M
						if v52 != 0 {
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
							if v53 != 0 {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
								F__ZN16Diagnostics_area16set_error_statusEj(m, v54, int32(1615))
								mBase = m.M
								v57 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v57)
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v59 + v57
							} else {
								v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 727, 1))))
								v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 736, 8)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 552, 4)))
								v69 = base.B2i32(v67 == int32(4))
								if v67 == int32(4) {
									v70 = int64(0)
								} else {
									v70 = v66
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1296, 8))) = v70
								if v67 == int32(4) {
									v75 = int32(3)
								} else {
									v75 = int32(4)
								}
								if v67 != 0 {
									v77 = v75
								} else {
									v77 = int32(2)
								}
								if v64 != 0 {
									v78 = int32(1)
								} else {
									v78 = v77
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1292, 4))) = v78
							}
						}
					}
				}
				F__Z17tdc_release_shareP11TABLE_SHARE(m, v33)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					v90 = int32(m.ExcTag)
					v91 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))))
					if v94 == int32(1) {
						v97 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))) = uint8(v97)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4)))
						F_my_free(m, v99)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v90)
								m.ExcVals[0] = uint64(v91)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v90)
							m.ExcVals[0] = uint64(v91)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v113 = v42
					v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))))
					if v115 == int32(1) {
						v118 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 1))) = uint8(v118)
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4)))
						F_my_free(m, v120)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 + int32(720)
							return v113
						}
					} else {
						m.G0 = v11 + int32(720)
						return v113
					}
				}
			}
		}
	}
}

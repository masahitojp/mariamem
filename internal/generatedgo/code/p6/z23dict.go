package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int64
	_ = v133
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v150 int32
	_ = v150
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v155 int64
	_ = v155
	var v160 int64
	_ = v160
	var v167 int64
	_ = v167
	var v168 int64
	_ = v168
	var v173 int64
	_ = v173
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v186 int64
	_ = v186
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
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
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v406 int64
	_ = v406
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v418 int64
	_ = v418
	var v419 int32
	_ = v419
	var v421 int64
	_ = v421
	var v428 int64
	_ = v428
	var v431 int64
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int64
	_ = v439
	var v445 int32
	_ = v445
	var v448 int64
	_ = v448
	var v451 int64
	_ = v451
	var v452 int64
	_ = v452
	var v456 int32
	_ = v456
	var v458 int64
	_ = v458
	var v459 int64
	_ = v459
	var v461 int64
	_ = v461
	var v466 int64
	_ = v466
	var v473 int64
	_ = v473
	var v474 int64
	_ = v474
	var v479 int64
	_ = v479
	var v486 int64
	_ = v486
	var v487 int64
	_ = v487
	var v492 int64
	_ = v492
	var v499 int64
	_ = v499
	var v500 int64
	_ = v500
	var v502 int32
	_ = v502
	var v507 int64
	_ = v507
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v574 int32
	_ = v574
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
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
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v650 int32
	_ = v650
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
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v711 int32
	_ = v711
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v728 int32
	_ = v728
	var v734 int32
	_ = v734
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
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
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v823 int32
	_ = v823
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v842 int32
	_ = v842
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v861 int32
	_ = v861
	var v865 int32
	_ = v865
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = F_strlen(m, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = l0
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v969
L2:
	;
	v833 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v8+int32(-8), l2)
	mBase = m.M
	v834 = m.ExcPending
	if v834 != 0 {
		goto L142
	} else {
		goto L196
	}
L3:
	;
	goto L4
L4:
	;
	v15 = int32(18739648)
	v18 = F___pthread_rwlock_tryrdlock(m, v15)
	mBase = m.M
	if v18 != int32(10) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L32
L7:
	;
	goto L5
L8:
	;
	goto L7
L9:
	;
	v23 = int32(-100)
	goto L10
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v25 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v38 = F___pthread_rwlock_tryrdlock(m, v15)
	mBase = m.M
	if v38 != int32(10) {
		goto L8
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v28 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v29 = base.AtomicFence(m)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v30 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v33 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v34 = base.AtomicFence(m)
	v36 = v23 + int32(2)
	if v36 != 0 {
		v23 = v36
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L12
L18:
	;
	goto L19
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v45 = int32(2147483647)
	if v44&v45 != v45 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L8
L21:
	;
	v80 = F___pthread_rwlock_tryrdlock(m, v15)
	mBase = m.M
	if v80 == int32(10) {
		goto L19
	} else {
		goto L31
	}
L22:
	;
	goto L23
L23:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v56 = base.AtomicRmwCmpxchg32(m, v15, int32(4), v52, v52+int32(1))
	if v52 != v56 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v58 = int32(-1)
	v60 = base.AtomicRmwCmpxchg32(m, v15, int32(0), v44, v58)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v63 = F___timedwait(m, v15, v58)
	mBase = m.M
	goto L26
L25:
	;
	goto L24
L26:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v71 = base.AtomicRmwCmpxchg32(m, v15, int32(4), v67, v67-int32(1))
	if v67 != v71 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	if v63 == int32(0) {
		goto L21
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	if v63 != int32(27) {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	goto L21
L31:
	;
	goto L20
L32:
	;
	v95 = base.I64_extend_i32_u(int32(-1))
	v96 = l0 + v12
	v100 = (l0 + int32(15)) & int32(-16)
	if base.Ui32(v96) < base.Ui32(v100) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739684, 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739680, 0, 4)))
	v520 = base.I32_rem_u_s(base.I32_wrap_i64(v507)^int32(-1), v519)
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517+v520<<(uint(int32(2))%32))), 0, 4)))
	if v524 != 0 {
		goto L81
	} else {
		goto L82
	}
L35:
	;
	goto L33
L36:
	;
	v204 = v96 - v200
	if int32(16) <= v204 {
		goto L54
	} else {
		goto L55
	}
L37:
	;
	v200 = l0
	v201 = v95
	goto L36
L38:
	;
	goto L39
L39:
	;
	if l0 == v100 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v200 = l0
	v201 = v95
	goto L36
L41:
	;
	goto L42
L42:
	;
	v103 = int32(0)
	v106 = (v103 - l0) & int32(3)
	if v106 == v103 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if base.Ui32(int32(-4)) < base.Ui32(l0-v100) {
		v200 = v100
		v201 = v133
		goto L36
	} else {
		goto L50
	}
L44:
	;
	v130 = l0
	v133 = v95
	goto L43
L45:
	;
	goto L46
L46:
	;
	v109 = l0
	v112 = v95
	v113 = v106
	goto L47
L47:
	;
	v115 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v115^v112&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v125 = v122 ^ int64(base.Ui64(v112)>>(uint(int64(8))%64))
	v126 = int32(1)
	v127 = v109 + v126
	v129 = v113 - v126
	if v129 != 0 {
		v109 = v127
		v112 = v125
		v113 = v129
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v130 = v127
	v133 = v125
	goto L43
L49:
	;
	goto L48
L50:
	;
	v139 = v130
	v142 = v133
	goto L51
L51:
	;
	v145 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v146 = int64(255)
	v150 = int32(2)
	v152 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v145^v142&v146)<<(uint(v150)%32))), 16320896, 4))))
	v153 = int64(8)
	v155 = v152 ^ int64(base.Ui64(v142)>>(uint(v153)%64))
	v160 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(1))), 0, 1))))
	v167 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v160^v155&v146)<<(uint(v150)%32))), 16320896, 4))))
	v168 = int64(base.Ui64(v155)>>(uint(v153)%64)) ^ v167
	v173 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v150)), 0, 1))))
	v180 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v173^v168&v146)<<(uint(v150)%32))), 16320896, 4))))
	v181 = int64(base.Ui64(v168)>>(uint(v153)%64)) ^ v180
	v186 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(3))), 0, 1))))
	v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v186^v181&v146)<<(uint(v150)%32))), 16320896, 4))))
	v194 = int64(base.Ui64(v181)>>(uint(v153)%64)) ^ v193
	v196 = v139 + int32(4)
	if v196 != v100 {
		v139 = v196
		v142 = v194
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v200 = v100
	v201 = v194
	goto L36
L53:
	;
	goto L52
L54:
	;
	v209 = base.I32_wrap_i64(v201)
	v211 = v200
	v213 = v96 - v200
	goto L57
L55:
	;
	v330 = v200
	v331 = v201
	v332 = v204
	goto L56
L56:
	;
	if int32(8) <= v332 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(12))), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(8))), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(4))), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v225 = v224 ^ v209
	v226 = int32(6)
	v228 = int32(1020)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v225)>>(uint(v226)%32))&v228)), 16322944, 4)))
	v231 = int32(255)
	v233 = int32(2)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225&v231<<(uint(v233)%32))), 16321920, 4)))
	v237 = int32(14)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v225)>>(uint(v237)%32))&v228)), 16323968, 4)))
	v243 = int32(22)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v225)>>(uint(v243)%32))&v228)), 16320896, 4)))
	v249 = v223 ^ (v230 ^ v235 ^ v241 ^ v247)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v249)>>(uint(v226)%32))&v228)), 16322944, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249&v231<<(uint(v233)%32))), 16321920, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v249)>>(uint(v237)%32))&v228)), 16323968, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v249)>>(uint(v243)%32))&v228)), 16320896, 4)))
	v273 = v220 ^ (v254 ^ v259 ^ v265 ^ v271)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v273)>>(uint(v226)%32))&v228)), 16322944, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273&v231<<(uint(v233)%32))), 16321920, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v273)>>(uint(v237)%32))&v228)), 16323968, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v273)>>(uint(v243)%32))&v228)), 16320896, 4)))
	v297 = v217 ^ (v278 ^ v283 ^ v289 ^ v295)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v297)>>(uint(v226)%32))&v228)), 16322944, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297&v231<<(uint(v233)%32))), 16321920, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v297)>>(uint(v237)%32))&v228)), 16323968, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v297)>>(uint(v243)%32))&v228)), 16320896, 4)))
	v320 = v302 ^ v307 ^ v313 ^ v319
	v321 = int32(16)
	v322 = v211 + v321
	v324 = v213 - v321
	if int32(15) < v324 {
		v209 = v320
		v211 = v322
		v213 = v324
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v330 = v322
	v331 = base.I64_extend_i32_u(v320)
	v332 = v324
	goto L56
L59:
	;
	goto L58
L60:
	;
	v338 = base.I32_wrap_i64(v331)
	v340 = v330
	v342 = v96 - v330
	goto L63
L61:
	;
	v405 = v330
	v406 = v331
	goto L62
L62:
	;
	if v405 == v96 {
		v507 = v406
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+int32(4))), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	v348 = v347 ^ v338
	v349 = int32(6)
	v351 = int32(1020)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v348)>>(uint(v349)%32))&v351)), 16322944, 4)))
	v354 = int32(255)
	v356 = int32(2)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348&v354<<(uint(v356)%32))), 16321920, 4)))
	v360 = int32(14)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v348)>>(uint(v360)%32))&v351)), 16323968, 4)))
	v366 = int32(22)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v348)>>(uint(v366)%32))&v351)), 16320896, 4)))
	v372 = v346 ^ (v353 ^ v358 ^ v364 ^ v370)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v372)>>(uint(v349)%32))&v351)), 16322944, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372&v354<<(uint(v356)%32))), 16321920, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v372)>>(uint(v360)%32))&v351)), 16323968, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v372)>>(uint(v366)%32))&v351)), 16320896, 4)))
	v395 = v377 ^ v382 ^ v388 ^ v394
	v396 = int32(8)
	v397 = v340 + v396
	v399 = v342 - v396
	if int32(7) < v399 {
		v338 = v395
		v340 = v397
		v342 = v399
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v405 = v397
	v406 = base.I64_extend_i32_u(v395)
	goto L62
L65:
	;
	goto L64
L66:
	;
	goto L35
L67:
	;
	v412 = (v96 - v405) & int32(3)
	if v412 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v405-v96) {
		v507 = v439
		goto L66
	} else {
		goto L75
	}
L69:
	;
	v436 = v405
	v439 = v406
	goto L68
L70:
	;
	goto L71
L71:
	;
	v415 = v405
	v418 = v406
	v419 = v412
	goto L72
L72:
	;
	v421 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	v428 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v421^v418&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v431 = v428 ^ int64(base.Ui64(v418)>>(uint(int64(8))%64))
	v432 = int32(1)
	v433 = v415 + v432
	v435 = v419 - v432
	if v435 != 0 {
		v415 = v433
		v418 = v431
		v419 = v435
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v436 = v433
	v439 = v431
	goto L68
L74:
	;
	goto L73
L75:
	;
	v445 = v436
	v448 = v439
	goto L76
L76:
	;
	v451 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	v452 = int64(255)
	v456 = int32(2)
	v458 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v451^v448&v452)<<(uint(v456)%32))), 16320896, 4))))
	v459 = int64(8)
	v461 = v458 ^ int64(base.Ui64(v448)>>(uint(v459)%64))
	v466 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+int32(1))), 0, 1))))
	v473 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v466^v461&v452)<<(uint(v456)%32))), 16320896, 4))))
	v474 = int64(base.Ui64(v461)>>(uint(v459)%64)) ^ v473
	v479 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v456)), 0, 1))))
	v486 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v479^v474&v452)<<(uint(v456)%32))), 16320896, 4))))
	v487 = int64(base.Ui64(v474)>>(uint(v459)%64)) ^ v486
	v492 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+int32(3))), 0, 1))))
	v499 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v492^v487&v452)<<(uint(v456)%32))), 16320896, 4))))
	v500 = int64(base.Ui64(v487)>>(uint(v459)%64)) ^ v499
	v502 = v445 + int32(4)
	if v502 != v96 {
		v445 = v502
		v448 = v500
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v507 = v500
	goto L66
L78:
	;
	goto L77
L79:
	;
	goto L187
L80:
	;
	if base.Ui32(int32(1)) < base.Ui32(l2) {
		goto L116
	} else {
		goto L117
	}
L81:
	;
	v528 = v524
	goto L84
L82:
	;
	goto L83
L83:
	;
	goto L100
L84:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(12))), 0, 4)))
	v535 = F_strlen(m, v534)
	mBase = m.M
	if v535 == v12 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L83
L86:
	;
	v537 = int32(0)
	if v12 == v537 {
		v561 = v537
		goto L90
	} else {
		goto L91
	}
L87:
	;
	goto L88
L88:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 16, 4)))
	if v566 != 0 {
		v528 = v566
		goto L84
	} else {
		goto L99
	}
L89:
	;
	if v561 == int32(0) {
		goto L80
	} else {
		goto L98
	}
L90:
	;
	goto L89
L91:
	;
	v542 = v534
	v543 = l0
	v544 = v12
	goto L92
L92:
	;
	v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))))
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 1))))
	if v548 == v549 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v561 = v548 - v549
	goto L90
L94:
	;
	v551 = int32(1)
	v556 = v544 - v551
	if v556 != 0 {
		v542 = v542 + v551
		v543 = v543 + v551
		v544 = v556
		goto L92
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	goto L93
L97:
	;
	v561 = v537
	goto L90
L98:
	;
	goto L88
L99:
	;
	goto L85
L100:
	;
	v574 = int32(18739648)
	goto L104
L103:
	;
	goto L79
L104:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v586 = int32(1)
	v590 = v585 & int32(2147483647)
	if v590 != v586 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	if v597 != 0 {
		goto L113
	} else {
		goto L114
	}
L106:
	;
	v593 = v585 - v586
	goto L108
L107:
	;
	v593 = int32(0)
	goto L108
L108:
	;
	if v590 != int32(2147483647) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v597 = v593
	goto L111
L110:
	;
	v597 = int32(0)
	goto L111
L111:
	;
	v599 = base.AtomicRmwCmpxchg32(m, v574, int32(0), v585, v597)
	if v599 != v585 {
		goto L104
	} else {
		goto L112
	}
L112:
	;
	goto L105
L113:
	;
	goto L103
L114:
	;
	v601 = int32(0)
	if base.B2i32(v584 == v601)&base.B2i32(v601 <= v585) != 0 {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	F___wasilibc_futex_wake_wasix(m, v574, v590)
	mBase = m.M
	goto L113
L116:
	;
	v772 = base.AtomicRmwAdd32(m, v528, int32(352), int32(1))
	goto L171
L117:
	;
	v612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 38, 1))))
	if v612&int32(128) == int32(0) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 49, 1))))
	if v617&int32(8) == int32(0) {
		goto L116
	} else {
		goto L119
	}
L119:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 28, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 192, 4)))
	v631 = int32(7)
	v632 = int32(base.Ui32(v623)>>(uint(int32(5))%32)) & (v623 << (uint(int32(27)) % 32) >> (uint(int32(31)) % 32)) & v631
	if v632 == v631 {
		v703 = v534
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L155
L121:
	;
	v704 = int32(47)
	v705 = F___strchrnul(m, v703, v704)
	mBase = m.M
	v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 1))))
	if v707 == v704 {
		goto L145
	} else {
		goto L146
	}
L122:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(12))), 0, 4)))
	switch v632 {
	case 0, 1:
		v665 = int32(1)
		goto L124
	case 2:
		goto L130
	case 3:
		goto L129
	case 4:
		goto L128
	case 5:
		goto L127
	case 6:
		goto L126
	default:
		goto L125
	}
L123:
	;
	if v667 != 0 {
		v703 = v637
		goto L121
	} else {
		goto L131
	}
L124:
	;
	v667 = v665
	goto L123
L125:
	;
	v665 = int32(0)
	goto L124
L126:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620256, 0, 4)))
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 16, 1))))
	v667 = v661 & int32(1)
	goto L123
L127:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620232, 0, 4)))
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 32, 1))))
	v667 = v656 & int32(1)
	goto L123
L128:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620176, 0, 4)))
	v651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 8, 1))))
	v667 = v651 & int32(1)
	goto L123
L129:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620192, 0, 4)))
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 8, 1))))
	v667 = v646 & int32(1)
	goto L123
L130:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620276, 0, 4)))
	v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 12, 1))))
	v667 = v641 & int32(1)
	goto L123
L131:
	;
	v668 = int32(47)
	v669 = F___strchrnul(m, v637, v668)
	mBase = m.M
	v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 1))))
	if v671 == v668 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632<<(uint(int32(2))%32))), 18753744, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(-16))), 0, 4))) = v680
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v637
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v680
	if v675 != 0 {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	v675 = v669
	goto L135
L134:
	;
	v675 = int32(0)
	goto L135
L135:
	;
	goto L132
L136:
	;
	v686 = v675 - v637
	goto L138
L137:
	;
	v686 = int32(0)
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v686
	if v675 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v691 = v675 + int32(1)
	goto L141
L140:
	;
	v691 = int32(0)
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v691
	F_my_printf_error(m, int32(4185), int32(8645634), int32(64), v8+int32(-32))
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	return int32(0)
L143:
	;
	goto L120
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v703
	if v711 != 0 {
		goto L148
	} else {
		goto L149
	}
L145:
	;
	v711 = v705
	goto L147
L146:
	;
	v711 = int32(0)
	goto L147
L147:
	;
	goto L144
L148:
	;
	v716 = v711 + int32(1)
	goto L150
L149:
	;
	v716 = int32(0)
	goto L150
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v716
	if v711 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v720 = v711 - v703
	goto L153
L152:
	;
	v720 = int32(0)
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v720
	F_my_printf_error(m, int32(1877), int32(8845868), int32(64), v8+int32(-48))
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L142
	} else {
		goto L154
	}
L154:
	;
	goto L120
L155:
	;
	v734 = int32(18739648)
	goto L159
L158:
	;
	v969 = int32(0)
	goto L1
L159:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v746 = int32(1)
	v750 = v745 & int32(2147483647)
	if v750 != v746 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	if v757 != 0 {
		goto L168
	} else {
		goto L169
	}
L161:
	;
	v753 = v745 - v746
	goto L163
L162:
	;
	v753 = int32(0)
	goto L163
L163:
	;
	if v750 != int32(2147483647) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v757 = v753
	goto L166
L165:
	;
	v757 = int32(0)
	goto L166
L166:
	;
	v759 = base.AtomicRmwCmpxchg32(m, v734, int32(0), v745, v757)
	if v759 != v745 {
		goto L159
	} else {
		goto L167
	}
L167:
	;
	goto L160
L168:
	;
	goto L158
L169:
	;
	v761 = int32(0)
	if base.B2i32(v744 == v761)&base.B2i32(v761 <= v745) != 0 {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	F___wasilibc_futex_wake_wasix(m, v734, v750)
	mBase = m.M
	goto L168
L171:
	;
	v773 = int32(18739648)
	goto L175
L174:
	;
	v969 = v528
	goto L1
L175:
	;
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v785 = int32(1)
	v789 = v784 & int32(2147483647)
	if v789 != v785 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v796 != 0 {
		goto L184
	} else {
		goto L185
	}
L177:
	;
	v792 = v784 - v785
	goto L179
L178:
	;
	v792 = int32(0)
	goto L179
L179:
	;
	if v789 != int32(2147483647) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v796 = v792
	goto L182
L181:
	;
	v796 = int32(0)
	goto L182
L182:
	;
	v798 = base.AtomicRmwCmpxchg32(m, v773, int32(0), v784, v796)
	if v798 != v784 {
		goto L175
	} else {
		goto L183
	}
L183:
	;
	goto L176
L184:
	;
	goto L174
L185:
	;
	v800 = int32(0)
	if base.B2i32(v783 == v800)&base.B2i32(v800 <= v784) != 0 {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	F___wasilibc_futex_wake_wasix(m, v773, v789)
	mBase = m.M
	goto L184
L187:
	;
	v811 = int32(0)
	v815 = base.AtomicRmwCmpxchg32(m, int32(18739648), v811, v811, int32(2147483647))
	if v815 != 0 {
		goto L191
	} else {
		goto L192
	}
L188:
	;
	if v816 == int32(0) {
		goto L2
	} else {
		goto L194
	}
L190:
	;
	goto L188
L191:
	;
	v816 = int32(10)
	goto L193
L192:
	;
	v816 = v811
	goto L193
L193:
	;
	goto L190
L194:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L142
	} else {
		goto L195
	}
L195:
	;
	goto L2
L196:
	;
	if v833 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	if base.Ui32(int32(1)) < base.Ui32(l2) {
		goto L200
	} else {
		goto L201
	}
L198:
	;
	goto L199
L199:
	;
	if l1 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L200:
	;
	v910 = base.AtomicRmwAdd32(m, v833, int32(352), int32(1))
	goto L199
L201:
	;
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 38, 1))))
	if v837&int32(128) == int32(0) {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 49, 1))))
	if v842&int32(8) == int32(0) {
		goto L200
	} else {
		goto L203
	}
L203:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 12, 4)))
	v848 = int32(47)
	v849 = F___strchrnul(m, v847, v848)
	mBase = m.M
	v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 1))))
	if v851 == v848 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v847
	v857 = int32(0)
	if v855 != 0 {
		goto L208
	} else {
		goto L209
	}
L205:
	;
	v855 = v849
	goto L207
L206:
	;
	v855 = int32(0)
	goto L207
L207:
	;
	goto L204
L208:
	;
	v861 = v855 + int32(1)
	goto L210
L209:
	;
	v861 = v857
	goto L210
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v861
	if v855 != 0 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v865 = v855 - v847
	goto L213
L212:
	;
	v865 = int32(0)
	goto L213
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v865
	F_my_printf_error(m, int32(1877), int32(8845868), int32(64), v10)
	mBase = m.M
	v871 = m.ExcPending
	if v871 != 0 {
		goto L142
	} else {
		goto L214
	}
L214:
	;
	if l1 != 0 {
		v969 = v857
		goto L1
	} else {
		goto L215
	}
L215:
	;
	goto L216
L216:
	;
	v872 = int32(18739648)
	goto L220
L219:
	;
	v969 = v857
	goto L1
L220:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v884 = int32(1)
	v888 = v883 & int32(2147483647)
	if v888 != v884 {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	if v895 != 0 {
		goto L229
	} else {
		goto L230
	}
L222:
	;
	v891 = v883 - v884
	goto L224
L223:
	;
	v891 = int32(0)
	goto L224
L224:
	;
	if v888 != int32(2147483647) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v895 = v891
	goto L227
L226:
	;
	v895 = int32(0)
	goto L227
L227:
	;
	v897 = base.AtomicRmwCmpxchg32(m, v872, int32(0), v883, v895)
	if v897 != v883 {
		goto L220
	} else {
		goto L228
	}
L228:
	;
	goto L221
L229:
	;
	goto L219
L230:
	;
	v899 = int32(0)
	if base.B2i32(v882 == v899)&base.B2i32(v899 <= v883) != 0 {
		goto L229
	} else {
		goto L231
	}
L231:
	;
	F___wasilibc_futex_wake_wasix(m, v872, v888)
	mBase = m.M
	goto L229
L232:
	;
	goto L235
L233:
	;
	goto L234
L234:
	;
	v952 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v952 != 0 {
		goto L252
	} else {
		goto L253
	}
L235:
	;
	v913 = int32(18739648)
	goto L239
L236:
	;
	goto L234
L238:
	;
	goto L236
L239:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v925 = int32(1)
	v929 = v924 & int32(2147483647)
	if v929 != v925 {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	if v936 != 0 {
		goto L248
	} else {
		goto L249
	}
L241:
	;
	v932 = v924 - v925
	goto L243
L242:
	;
	v932 = int32(0)
	goto L243
L243:
	;
	if v929 != int32(2147483647) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v936 = v932
	goto L246
L245:
	;
	v936 = int32(0)
	goto L246
L246:
	;
	v938 = base.AtomicRmwCmpxchg32(m, v913, int32(0), v924, v936)
	if v938 != v924 {
		goto L239
	} else {
		goto L247
	}
L247:
	;
	goto L240
L248:
	;
	goto L238
L249:
	;
	v940 = int32(0)
	if base.B2i32(v923 == v940)&base.B2i32(v940 <= v924) != 0 {
		goto L248
	} else {
		goto L250
	}
L250:
	;
	F___wasilibc_futex_wake_wasix(m, v913, v929)
	mBase = m.M
	goto L248
L251:
	;
	v969 = v833
	goto L1
L252:
	;
	v954 = F___pthread_mutex_lock(m, int32(27586872))
	mBase = m.M
	v956 = int32(0)
	v957 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v957 == v956 {
		goto L255
	} else {
		goto L256
	}
L253:
	;
	goto L254
L254:
	;
	goto L251
L255:
	;
	v965 = F___pthread_mutex_unlock(m, int32(27586872))
	mBase = m.M
	goto L254
L256:
	;
	goto L258
L258:
	;
	goto L259
L259:
	;
	v963 = F_pthread_cond_signal(m, int32(27586900))
	mBase = m.M
	goto L255
}

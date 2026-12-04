package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10buf_page_t5flushEP11fil_space_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v56 int64
	_ = v56
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int64
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v163 int64
	_ = v163
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int64
	_ = v181
	var v187 int32
	_ = v187
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v198 int32
	_ = v198
	var v200 int64
	_ = v200
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v208 int64
	_ = v208
	var v215 int64
	_ = v215
	var v216 int64
	_ = v216
	var v221 int64
	_ = v221
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v234 int64
	_ = v234
	var v241 int64
	_ = v241
	var v242 int64
	_ = v242
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int64
	_ = v249
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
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
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v379 int64
	_ = v379
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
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
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v454 int64
	_ = v454
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v466 int64
	_ = v466
	var v467 int32
	_ = v467
	var v469 int64
	_ = v469
	var v476 int64
	_ = v476
	var v479 int64
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int64
	_ = v487
	var v493 int32
	_ = v493
	var v496 int64
	_ = v496
	var v499 int64
	_ = v499
	var v500 int64
	_ = v500
	var v504 int32
	_ = v504
	var v506 int64
	_ = v506
	var v507 int64
	_ = v507
	var v509 int64
	_ = v509
	var v514 int64
	_ = v514
	var v521 int64
	_ = v521
	var v522 int64
	_ = v522
	var v527 int64
	_ = v527
	var v534 int64
	_ = v534
	var v535 int64
	_ = v535
	var v540 int64
	_ = v540
	var v547 int64
	_ = v547
	var v548 int64
	_ = v548
	var v550 int32
	_ = v550
	var v555 int64
	_ = v555
	var v560 int32
	_ = v560
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int64
	_ = v571
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v585 int32
	_ = v585
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v601 int64
	_ = v601
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v613 int64
	_ = v613
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v626 int64
	_ = v626
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v635 int64
	_ = v635
	var v636 int64
	_ = v636
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v705 int32
	_ = v705
	var v706 int64
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v741 int32
	_ = v741
	var v756 int64
	_ = v756
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int64
	_ = v786
	var v791 int64
	_ = v791
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v825 int32
	_ = v825
	var v838 int32
	_ = v838
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = v18
	goto L3
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v20 = v19
	goto L3
L3:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8)))
	v22 = int64(56)
	v24 = int64(65280)
	v26 = int64(40)
	v29 = int64(16711680)
	v31 = int64(24)
	v33 = int64(4278190080)
	v35 = int64(8)
	v56 = v21<<(uint(v22)%64) | v21&v24<<(uint(v26)%64) | (v21&v29<<(uint(v31)%64) | v21&v33<<(uint(v35)%64)) | (int64(base.Ui64(v21)>>(uint(v35)%64))&v33 | int64(base.Ui64(v21)>>(uint(v31)%64))&v29 | (int64(base.Ui64(v21)>>(uint(v26)%64))&v24 | int64(base.Ui64(v21)>>(uint(v22)%64))))
	goto L6
L4:
	;
	m.G0 = v14 + int32(32)
	return v838
L5:
	;
	v785 = m.G0
	goto L141
L6:
	;
	if base.Ui32(v17) <= base.Ui32(int32(1073741823)) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L5
L8:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L139
	} else {
		goto L140
	}
L9:
	;
	v756 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	if base.Ui64(v56) <= base.Ui64(v756) {
		goto L5
	} else {
		goto L137
	}
L10:
	;
	if base.Ui32(v17) <= base.Ui32(int32(2)) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8)))
	if base.Ui64(v56) < base.Ui64(v70) {
		goto L9
	} else {
		goto L19
	}
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8794623), int32(8701854), int32(801))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v66 == int32(-2) {
		goto L5
	} else {
		goto L17
	}
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 138, 1))))
	if v69 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	goto L9
L19:
	;
	v74 = base.AtomicRmwAdd32(m, l0, int32(180), int32(-2147483648))
	v75 = int32(27619576)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4)))
	v78 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619576, 0, 4))) = v77 + v78
	v82 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v86 = base.AtomicRmwAdd32(m, l1, int32(92), v78)
	v87 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v87
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v92 = base.AtomicLoad32_16u(m, l0, int32(178))
	v94 = v92 & int32(7)
	v95 = int32(512) << (uint(v94) % 32)
	if v89 == v87 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if int32(1610612735) < v17 {
		goto L95
	} else {
		goto L96
	}
L21:
	;
	if v94 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v94 != 0 {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v99 = v95
	goto L26
L25:
	;
	v99 = int32(0)
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v99
	F__Z29buf_flush_update_zip_checksumPhm(m, v83, v99)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v108 = F__ZL16buf_page_encryptP11fil_space_tP10buf_page_tPhPP16buf_tmp_buffer_tPm(m, l1, v103, v83, v14+int32(24), v14+int32(28))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L8
	} else {
		goto L28
	}
L28:
	;
	v591 = v108
	goto L20
L29:
	;
	v112 = v95
	goto L31
L30:
	;
	v112 = v111
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v112
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 1))))
	if v114&int32(16) != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v585 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v137)), 0, 4))) = int32(base.Ui32((v560^base.I32_rotr(v560, int32(16)))&int32(-16711936))>>(uint(v585)%32)) ^ base.I32_rotr(v560, v585)
	v591 = v122
	goto L20
L33:
	;
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v122 = F__ZL16buf_page_encryptP11fil_space_tP10buf_page_tPhPP16buf_tmp_buffer_tPm(m, l1, v117, v89, v14+int32(24), v14+int32(28))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L8
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if v83 != 0 {
		goto L85
	} else {
		goto L86
	}
L36:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v122 != v124 {
		v591 = v122
		goto L20
	} else {
		goto L37
	}
L37:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v127-int32(8))), 0, 4))) = v131
	goto L38
L38:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v137 = v135 - int32(4)
	v143 = base.I64_extend_i32_u(int32(-1))
	v144 = v122 + v137
	v148 = (v122 + int32(15)) & int32(-16)
	if base.Ui32(v144) < base.Ui32(v148) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L32
L42:
	;
	v252 = v144 - v248
	if int32(16) <= v252 {
		goto L60
	} else {
		goto L61
	}
L43:
	;
	v248 = v122
	v249 = v143
	goto L42
L44:
	;
	goto L45
L45:
	;
	if v122 == v148 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v248 = v122
	v249 = v143
	goto L42
L47:
	;
	goto L48
L48:
	;
	v151 = int32(0)
	v154 = (v151 - v122) & int32(3)
	if v154 == v151 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v122-v148) {
		v248 = v148
		v249 = v181
		goto L42
	} else {
		goto L56
	}
L50:
	;
	v178 = v122
	v181 = v143
	goto L49
L51:
	;
	goto L52
L52:
	;
	v157 = v122
	v160 = v143
	v161 = v154
	goto L53
L53:
	;
	v163 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	v170 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v163^v160&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v173 = v170 ^ int64(base.Ui64(v160)>>(uint(int64(8))%64))
	v174 = int32(1)
	v175 = v157 + v174
	v177 = v161 - v174
	if v177 != 0 {
		v157 = v175
		v160 = v173
		v161 = v177
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v178 = v175
	v181 = v173
	goto L49
L55:
	;
	goto L54
L56:
	;
	v187 = v178
	v190 = v181
	goto L57
L57:
	;
	v193 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	v194 = int64(255)
	v198 = int32(2)
	v200 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v193^v190&v194)<<(uint(v198)%32))), 16323072, 4))))
	v201 = int64(8)
	v203 = v200 ^ int64(base.Ui64(v190)>>(uint(v201)%64))
	v208 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(1))), 0, 1))))
	v215 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v208^v203&v194)<<(uint(v198)%32))), 16323072, 4))))
	v216 = int64(base.Ui64(v203)>>(uint(v201)%64)) ^ v215
	v221 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v198)), 0, 1))))
	v228 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v221^v216&v194)<<(uint(v198)%32))), 16323072, 4))))
	v229 = int64(base.Ui64(v216)>>(uint(v201)%64)) ^ v228
	v234 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(3))), 0, 1))))
	v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v234^v229&v194)<<(uint(v198)%32))), 16323072, 4))))
	v242 = int64(base.Ui64(v229)>>(uint(v201)%64)) ^ v241
	v244 = v187 + int32(4)
	if v244 != v148 {
		v187 = v244
		v190 = v242
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v248 = v148
	v249 = v242
	goto L42
L59:
	;
	goto L58
L60:
	;
	v257 = base.I32_wrap_i64(v249)
	v259 = v248
	v261 = v144 - v248
	goto L63
L61:
	;
	v378 = v248
	v379 = v249
	v380 = v252
	goto L62
L62:
	;
	if int32(8) <= v380 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(12))), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(8))), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(4))), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v273 = v272 ^ v257
	v274 = int32(6)
	v276 = int32(1020)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v273)>>(uint(v274)%32))&v276)), 16325120, 4)))
	v279 = int32(255)
	v281 = int32(2)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273&v279<<(uint(v281)%32))), 16324096, 4)))
	v285 = int32(14)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v273)>>(uint(v285)%32))&v276)), 16326144, 4)))
	v291 = int32(22)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v273)>>(uint(v291)%32))&v276)), 16323072, 4)))
	v297 = v271 ^ (v278 ^ v283 ^ v289 ^ v295)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v297)>>(uint(v274)%32))&v276)), 16325120, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297&v279<<(uint(v281)%32))), 16324096, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v297)>>(uint(v285)%32))&v276)), 16326144, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v297)>>(uint(v291)%32))&v276)), 16323072, 4)))
	v321 = v268 ^ (v302 ^ v307 ^ v313 ^ v319)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v321)>>(uint(v274)%32))&v276)), 16325120, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321&v279<<(uint(v281)%32))), 16324096, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v321)>>(uint(v285)%32))&v276)), 16326144, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v321)>>(uint(v291)%32))&v276)), 16323072, 4)))
	v345 = v265 ^ (v326 ^ v331 ^ v337 ^ v343)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v345)>>(uint(v274)%32))&v276)), 16325120, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345&v279<<(uint(v281)%32))), 16324096, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v345)>>(uint(v285)%32))&v276)), 16326144, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v345)>>(uint(v291)%32))&v276)), 16323072, 4)))
	v368 = v350 ^ v355 ^ v361 ^ v367
	v369 = int32(16)
	v370 = v259 + v369
	v372 = v261 - v369
	if int32(15) < v372 {
		v257 = v368
		v259 = v370
		v261 = v372
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v378 = v370
	v379 = base.I64_extend_i32_u(v368)
	v380 = v372
	goto L62
L65:
	;
	goto L64
L66:
	;
	v386 = base.I32_wrap_i64(v379)
	v388 = v378
	v390 = v144 - v378
	goto L69
L67:
	;
	v453 = v378
	v454 = v379
	goto L68
L68:
	;
	if v453 == v144 {
		v555 = v454
		goto L72
	} else {
		goto L73
	}
L69:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+int32(4))), 0, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	v396 = v395 ^ v386
	v397 = int32(6)
	v399 = int32(1020)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v396)>>(uint(v397)%32))&v399)), 16325120, 4)))
	v402 = int32(255)
	v404 = int32(2)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396&v402<<(uint(v404)%32))), 16324096, 4)))
	v408 = int32(14)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v396)>>(uint(v408)%32))&v399)), 16326144, 4)))
	v414 = int32(22)
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v396)>>(uint(v414)%32))&v399)), 16323072, 4)))
	v420 = v394 ^ (v401 ^ v406 ^ v412 ^ v418)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v420)>>(uint(v397)%32))&v399)), 16325120, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420&v402<<(uint(v404)%32))), 16324096, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v420)>>(uint(v408)%32))&v399)), 16326144, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v420)>>(uint(v414)%32))&v399)), 16323072, 4)))
	v443 = v425 ^ v430 ^ v436 ^ v442
	v444 = int32(8)
	v445 = v388 + v444
	v447 = v390 - v444
	if int32(7) < v447 {
		v386 = v443
		v388 = v445
		v390 = v447
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v453 = v445
	v454 = base.I64_extend_i32_u(v443)
	goto L68
L71:
	;
	goto L70
L72:
	;
	v560 = base.I32_wrap_i64(v555) ^ int32(-1)
	goto L41
L73:
	;
	v460 = (v144 - v453) & int32(3)
	if v460 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v453-v144) {
		v555 = v487
		goto L72
	} else {
		goto L81
	}
L75:
	;
	v484 = v453
	v487 = v454
	goto L74
L76:
	;
	goto L77
L77:
	;
	v463 = v453
	v466 = v454
	v467 = v460
	goto L78
L78:
	;
	v469 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v476 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v469^v466&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v479 = v476 ^ int64(base.Ui64(v466)>>(uint(int64(8))%64))
	v480 = int32(1)
	v481 = v463 + v480
	v483 = v467 - v480
	if v483 != 0 {
		v463 = v481
		v466 = v479
		v467 = v483
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v484 = v481
	v487 = v479
	goto L74
L80:
	;
	goto L79
L81:
	;
	v493 = v484
	v496 = v487
	goto L82
L82:
	;
	v499 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
	v500 = int64(255)
	v504 = int32(2)
	v506 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v499^v496&v500)<<(uint(v504)%32))), 16323072, 4))))
	v507 = int64(8)
	v509 = v506 ^ int64(base.Ui64(v496)>>(uint(v507)%64))
	v514 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+int32(1))), 0, 1))))
	v521 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v514^v509&v500)<<(uint(v504)%32))), 16323072, 4))))
	v522 = int64(base.Ui64(v509)>>(uint(v507)%64)) ^ v521
	v527 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+v504)), 0, 1))))
	v534 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v527^v522&v500)<<(uint(v504)%32))), 16323072, 4))))
	v535 = int64(base.Ui64(v522)>>(uint(v507)%64)) ^ v534
	v540 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+int32(3))), 0, 1))))
	v547 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v540^v535&v500)<<(uint(v504)%32))), 16323072, 4))))
	v548 = int64(base.Ui64(v535)>>(uint(v507)%64)) ^ v547
	v550 = v493 + int32(4)
	if v550 != v144 {
		v493 = v550
		v496 = v548
		goto L82
	} else {
		goto L84
	}
L83:
	;
	v555 = v548
	goto L72
L84:
	;
	goto L83
L85:
	;
	v567 = l0 + int32(172)
	goto L87
L86:
	;
	v567 = int32(0)
	goto L87
L87:
	;
	F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb(m, l0, v89, v567, int32(0))
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L8
	} else {
		goto L88
	}
L88:
	;
	v571 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v83 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v572 = v83
	goto L91
L90:
	;
	v572 = v89
	goto L91
L91:
	;
	v577 = F__ZL16buf_page_encryptP11fil_space_tP10buf_page_tPhPP16buf_tmp_buffer_tPm(m, l1, v571, v572, v14+int32(24), v14+int32(28))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L8
	} else {
		goto L92
	}
L92:
	;
	v591 = v577
	goto L20
L93:
	;
	v838 = int32(1)
	goto L4
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(17)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v596
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v644
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l0
	v648 = v14 + int32(8)
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v650 = m.G0
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589016, 0, 4)))
	goto L110
L95:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v607 == int32(-2) {
		goto L100
	} else {
		goto L101
	}
L96:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 12, 1))))
	if v597&int32(8) != 0 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v601 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588872, 0, 8)))
	if v601 == int64(0) {
		goto L95
	} else {
		goto L98
	}
L98:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4)))
	if v605 != 0 {
		goto L94
	} else {
		goto L99
	}
L99:
	;
	goto L95
L100:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(73014444032)
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v621
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l0
	v626 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
	v628 = base.AtomicLoad32_16u(m, l0, int32(178))
	v630 = v628 & int32(7)
	v635 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4))))
	if v630 != 0 {
		goto L105
	} else {
		goto L106
	}
L101:
	;
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 138, 1))))
	if v610 != 0 {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v613 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	if base.Ui64(v56) <= base.Ui64(v613) {
		goto L100
	} else {
		goto L103
	}
L103:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v56, int32(1), int32(0))
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L8
	} else {
		goto L104
	}
L104:
	;
	goto L100
L105:
	;
	v636 = base.I64_extend_i32_u(v630 + int32(9))
	goto L107
L106:
	;
	v636 = v635
	goto L107
L107:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v14, l1, v14+int32(8), v626<<(uint(v636)%64), v638, v591, l0)
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L8
	} else {
		goto L108
	}
L108:
	;
	goto L93
L109:
	;
	goto L93
L110:
	;
	v654 = F___pthread_mutex_lock(m, int32(27588888))
	mBase = m.M
	v656 = v652 << (uint(int32(1)) % 32)
	v658 = v652 & int32(2147483647)
	goto L113
L111:
	;
	goto L109
L112:
	;
	m.ExcPending = 0
	m.G0 = v650
	F__ZSt9terminatev(m)
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L8
	} else {
		goto L136
	}
L113:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589012, 0, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 4)))
	if v656 == v672 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 8, 4)))
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 4, 4)))
	if v684 != 0 {
		goto L121
	} else {
		goto L122
	}
L115:
	;
	v674 = F__ZN11buf_dblwr_t21flush_buffered_writesEm(m, v658)
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L112
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	goto L114
L118:
	;
	if v674 == int32(0) {
		goto L113
	} else {
		goto L119
	}
L119:
	;
	v679 = F___pthread_mutex_lock(m, int32(27588888))
	mBase = m.M
	goto L113
L120:
	;
	v691 = v683 + v681*v672
	if v649 != 0 {
		goto L125
	} else {
		goto L126
	}
L121:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 12, 4)))
	v689 = v685
	goto L120
L122:
	;
	goto L123
L123:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 4)))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 172, 4)))
	if v687 != 0 {
		v689 = v687
		goto L120
	} else {
		goto L124
	}
L124:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 168, 4)))
	v689 = v688
	goto L120
L125:
	;
	base.MemoryCopy(m, v691, v689, v649)
	goto L127
L126:
	;
	goto L127
L127:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v695 = v694 - v649
	if v695 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	base.MemoryFill(m, v691+v649, int32(0), v695)
	goto L130
L129:
	;
	goto L130
L130:
	;
	v699 = int32(27589012)
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589012, 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 4))) = v701 + int32(1)
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 12, 4)))
	v706 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 8)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 8, 4)))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 12, 4)))
	v711 = v708 + v701*int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 16, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4))) = v707
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 8))) = v706
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 12, 4))) = v705 | int32(4)
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589012, 0, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4))) = v720
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589012, 0, 4)))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4)))
	if v656 == v724 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v726 = F__ZN11buf_dblwr_t21flush_buffered_writesEm(m, v658)
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L112
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v729 = F___pthread_mutex_unlock(m, int32(27588888))
	mBase = m.M
	goto L111
L134:
	;
	if v726 != 0 {
		goto L109
	} else {
		goto L135
	}
L135:
	;
	goto L133
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	v759 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	F__Z15log_write_up_toybPK19completion_callback(m, v56, int32(1), int32(0))
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L8
	} else {
		goto L138
	}
L138:
	;
	v765 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	goto L7
L139:
	;
	return int32(0)
L140:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L141:
	;
	v786 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	if v786<<(uint(int64(32))%64) == int64(-8589934592) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	v838 = int32(0)
	goto L4
L143:
	;
	m.ExcPending = 0
	m.G0 = v785
	F__ZSt9terminatev(m)
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L139
	} else {
		goto L154
	}
L144:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v802 = v800 - int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v802
	if v802 != 0 {
		goto L149
	} else {
		goto L150
	}
L145:
	;
	v791 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v791))
	goto L144
L146:
	;
	goto L147
L147:
	;
	v795 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, l0)
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L143
	} else {
		goto L148
	}
L148:
	;
	v799 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L144
L149:
	;
	v817 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, l0, int32(1))
	mBase = m.M
	v818 = m.ExcPending
	if v818 != 0 {
		goto L143
	} else {
		goto L153
	}
L150:
	;
	v804 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4))), uint32(v804))
	v807 = int32(3)
	v809 = base.AtomicRmwSub32(m, l0, int32(32), v807)
	if v809 == v807 {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, l0+int32(32))
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L143
	} else {
		goto L152
	}
L152:
	;
	goto L149
L153:
	;
	goto L142
L154:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN10buf_pool_t14scratch_buffer7reserveEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = int32(18743040)
	goto L1
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v119 = int32(1)
	v122 = int32(0)
	base.AtomicStore32_8(m, v22+v119, v122, v119)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(4))), 0, 4)))
	if v126 == v122 {
		goto L49
	} else {
		goto L50
	}
L3:
	;
	goto L2
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v22 = v21
	v23 = v18 << (uint(int32(4)) % 32)
	goto L7
L5:
	;
	goto L6
L6:
	;
	v50 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v12, int32(8), 4)))))
	if v50 != 0 {
		v12 = v50
		goto L1
	} else {
		goto L14
	}
L7:
	;
	v28 = int32(0)
	v29 = base.AtomicLoad32_8u(m, v22, v28)
	if v29 == v28 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v32 = int32(1)
	v33 = int32(0)
	v34 = base.AtomicRmwXchg32_8u(m, v22, v33, v32)
	if v34&v32 == v33 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v39 = int32(16)
	v42 = v23 - v39
	if v42 != 0 {
		v22 = v22 + v39
		v23 = v42
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	goto L8
L14:
	;
	v51 = m.G0
	goto L16
L15:
	;
	v12 = v111
	goto L1
L16:
	;
	v53 = F___pthread_mutex_lock(m, int32(18743056))
	mBase = m.M
	goto L17
L17:
	;
	v58 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v12, int32(8), 4)))))
	if v58 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v62 = F___wrap_malloc(m, int32(16))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v111 = v58
	goto L22
L22:
	;
	goto L45
L23:
	;
	return int32(0)
L24:
	;
	if v62 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	goto L28
L26:
	;
	goto L27
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 8))) = int64(0)
	v81 = m.G0
	v82 = int32(16384)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v85 = v83 << (uint(int32(1)) % 32)
	if base.Ui32(v82) <= base.Ui32(v85) {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8572532), int32(8704841), int32(1751))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	m.ExcPending = 0
	m.G0 = v51
	F__ZSt9terminatev(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L23
	} else {
		goto L32
	}
L31:
	;
	goto L19
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v88 = v82
	goto L35
L34:
	;
	v88 = v85
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v88
	v93 = F___wrap_calloc(m, int32(1), v88<<(uint(int32(4))%32))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L23
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v93
	if v93 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	goto L40
L38:
	;
	goto L39
L39:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v12, int32(8), 4))), uint32(v62))
	v111 = v62
	goto L22
L40:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8461861), int32(8704841), int32(1675))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	m.ExcPending = 0
	m.G0 = v81
	F__ZSt9terminatev(m)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L23
	} else {
		goto L44
	}
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v115 = F___pthread_mutex_unlock(m, int32(18743056))
	mBase = m.M
	goto L46
L46:
	;
	goto L15
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	goto L53
L50:
	;
	goto L51
L51:
	;
	m.G0 = v9 + int32(16)
	return v22
L52:
	;
	v155 = base.AtomicRmwAdd32(m, v12, int32(12), int32(1))
	goto L51
L53:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v133 = F___wrap_posix_memalign(m, v9+int32(12), v132, v132)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L23
	} else {
		goto L62
	}
L56:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v133 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v139 = int32(0)
	goto L59
L58:
	;
	v139 = v138
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(4))), 0, 4))) = v139
	if v139 != 0 {
		goto L52
	} else {
		goto L60
	}
L60:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8609017), int32(8595155), int32(441))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L55
	} else {
		goto L61
	}
L61:
	;
	goto L48
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

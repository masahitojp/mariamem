package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL16buf_do_LRU_batchmP16flush_counters_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int64
	_ = v116
	var v118 int32
	_ = v118
	var v120 int64
	_ = v120
	var v125 int64
	_ = v125
	var v129 int32
	_ = v129
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v135 int64
	_ = v135
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v249 int64
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v289 int64
	_ = v289
	var v296 int32
	_ = v296
	var v298 int64
	_ = v298
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int64
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v529 int32
	_ = v529
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v578 int64
	_ = v578
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v652 int32
	_ = v652
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v695 int32
	_ = v695
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v786 int64
	_ = v786
	var v788 int32
	_ = v788
	var v790 int64
	_ = v790
	var v795 int64
	_ = v795
	var v799 int32
	_ = v799
	var v801 int64
	_ = v801
	var v802 int64
	_ = v802
	var v805 int64
	_ = v805
	var v810 int32
	_ = v810
	var v819 int32
	_ = v819
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	v3 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739856, 0, 4)))
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(v159) < base.Ui32(v23) {
		goto L28
	} else {
		goto L29
	}
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4)))
	if v25 == int32(0) {
		v50 = v3
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740708, 0, 4)))
	v53 = int32(0)
	if v50&base.B2i32(v52 != v53) == v53 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v31 = base.I32_div_u_s(v29, int32(10))
	if base.Ui32(v25) <= base.Ui32(v31) {
		v50 = v3
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617404, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617412, 0, 4)))
	v37 = int32(2)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617400, 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617408, 0, 4)))
	v50 = base.B2i32(base.Ui32(v34+int32(base.Ui32(v36)>>(uint(v37)%32))) <= base.Ui32((v41+int32(base.Ui32(v43)>>(uint(v37)%32)))*int32(50)))
	goto L3
L6:
	;
	v60 = v52
	v64 = v3
	goto L7
L7:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(v78) <= base.Ui32(v76) {
		v105 = v64
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v105 == int32(0) {
		goto L1
	} else {
		goto L22
	}
L9:
	;
	goto L8
L10:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v85 = base.I32_div_u_s(v83, int32(10))
	if base.Ui32(v81) <= base.Ui32(v85) {
		v105 = v64
		goto L9
	} else {
		goto L11
	}
L11:
	;
	goto L12
L12:
	;
	v88 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v60, int32(0))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v97 = v64 + int32(1)
	if v88 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	return
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v101 = int32(18740708)
	goto L20
L19:
	;
	v101 = v60 + int32(200)
	goto L20
L20:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v102 != 0 {
		v60 = v102
		v64 = v97
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v105 = v97
	goto L9
L22:
	;
	v109 = int32(0)
	v110 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567288), int32(0), 4)))))
	if v110&int32(16) == v109 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v116 = base.I64_extend_i32_u(v105)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555208, 0, 8))) = v116
	v118 = int32(27555112)
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555112, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555112, 0, 8))) = v120 + int64(1)
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555216, 0, 8)))
	if v125 < v116 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555216, 0, 8))) = v116
	goto L26
L25:
	;
	goto L26
L26:
	;
	v129 = int32(27555016)
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555016, 0, 8)))
	v132 = v131 + v116
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555016, 0, 8))) = v132
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555024, 0, 8)))
	if v132 <= v135 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555024, 0, 8))) = v132
	goto L1
L28:
	;
	v161 = v159
	goto L30
L29:
	;
	v161 = v23
	goto L30
L30:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739852, 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739856, 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740580, 0, 4)))
	v171 = base.I32_div_u_s(v163-(v165+v167), int32(20))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740684, 0, 4)))
	if v173 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v826 = int32(27616736)
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616736, 0, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616736, 0, 4))) = v828 + v829
	v832 = int32(27616732)
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616732, 0, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616732, 0, 4))) = v834 + v835
	v838 = int32(18739884)
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739884, 0, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739884, 0, 4))) = v840 + v841
	m.G0 = v819 + int32(16)
	return
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740664, 0, 4))) = int32(0)
	v810 = l1
	v819 = v20
	goto L31
L33:
	;
	goto L34
L34:
	;
	v179 = int32(256)
	v181 = v171 - int32(1)
	if base.Ui32(v179) <= base.Ui32(v181) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v184 = v179
	goto L37
L36:
	;
	v184 = v181
	goto L37
L37:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740128, 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(int32(512)) <= base.Ui32(v189) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v192 = v186
	goto L40
L39:
	;
	v192 = int32(0)
	goto L40
L40:
	;
	v197 = v173
	v201 = int32(0)
	v202 = v3
	v203 = v161
	v206 = int32(-1)
	goto L43
L41:
	;
	if v765 == int32(0) {
		v810 = v760
		v819 = v769
		goto L31
	} else {
		goto L168
	}
L42:
	;
	v758 = base.AtomicRmwSub32(m, v746, int32(92), int32(1))
	v760 = v740
	v765 = v745
	v769 = v749
	goto L41
L43:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(v184) < base.Ui32(v213) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v735 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740664, 0, 4))) = v735
	if v724 == v735 {
		v760 = l1
		v765 = v723
		v769 = v20
		goto L41
	} else {
		goto L167
	}
L45:
	;
	goto L44
L46:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740664, 0, 4))) = v224
	v227 = base.AtomicLoad32_16u(m, v197, int32(178))
	v229 = v227 & int32(32)
	goto L54
L47:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	if base.Ui32(v216) < base.Ui32(v159) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v203 != 0 {
		goto L46
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	v220 = base.AtomicLoad32_8u(m, int32(18737182), int32(0))
	if v220 != int32(1) {
		v723 = v201
		v724 = v202
		goto L45
	} else {
		goto L52
	}
L52:
	;
	goto L46
L53:
	;
	v714 = v201 + int32(1)
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740664, 0, 4)))
	if v716 != 0 {
		v197 = v716
		v201 = v714
		v202 = v703
		v203 = v704
		v206 = v707
		goto L43
	} else {
		goto L166
	}
L54:
	;
	if v227&int32(16) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v703 = v660
	v704 = v670
	v707 = v664
	goto L53
L56:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L16
	} else {
		goto L165
	}
L57:
	;
	v672 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	goto L55
L58:
	;
	if v247&int32(-1610612737) != 0 {
		goto L154
	} else {
		goto L155
	}
L59:
	;
	if v247 < int32(0) {
		v703 = v202
		v704 = v203
		v707 = v206
		goto L53
	} else {
		goto L73
	}
L60:
	;
	if v229 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	if v229 != 0 {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	v247 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(180), 4)))))
	v249 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(16), 8)))))
	if v249 != int64(0) {
		goto L59
	} else {
		goto L66
	}
L64:
	;
	v237 = base.AtomicLoad32_16u(m, v197, int32(30))
	if v237 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v240 = int32(18739908)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739908, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739908, 0, 4))) = v242 + int32(1)
	goto L63
L66:
	;
	goto L58
L67:
	;
	v252 = int32(18739904)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739904, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739904, 0, 4))) = v254 + int32(1)
	goto L69
L68:
	;
	goto L69
L69:
	;
	F__ZN10buf_page_t10make_youngEv(m, v197)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L56
	} else {
		goto L70
	}
L70:
	;
	if v201 == int32(0) {
		v703 = v202
		v704 = v203
		v707 = v206
		goto L53
	} else {
		goto L71
	}
L71:
	;
	if v201&int32(511) != 0 {
		v703 = v202
		v704 = v203
		v707 = v206
		goto L53
	} else {
		goto L72
	}
L72:
	;
	v264 = int32(18740096)
	v265 = F___pthread_mutex_unlock(m, v264)
	mBase = m.M
	v267 = F___pthread_mutex_lock(m, v264)
	mBase = m.M
	v703 = v202
	v704 = v203
	v707 = v206
	goto L53
L73:
	;
	v270 = m.G1
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+int32(4))), 0, 4)))
	goto L74
L74:
	;
	v275 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(164), 4)))))
	if v273 == v275 {
		v703 = v202
		v704 = v203
		v707 = v206
		goto L53
	} else {
		goto L75
	}
L75:
	;
	v278 = v197 + int32(32)
	v279 = int32(0)
	v282 = base.AtomicRmwCmpxchg32(m, v278, v279, v279, int32(3))
	if v282 != 0 {
		v703 = v202
		v704 = v203
		v707 = v206
		goto L53
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 160, 4))) = int32(65536)
	v285 = int32(-1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(164), 4))), uint32(v285))
	v289 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(16), 8)))))
	if base.Ui64(v289) <= base.Ui64(int64(2)) {
		goto L81
	} else {
		goto L82
	}
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 160, 4)))
	v591 = v589 - int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 160, 4))) = v591
	if v591 != 0 {
		goto L58
	} else {
		goto L151
	}
L79:
	;
	v585 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L78
L80:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740404, 0, 4)))
	v542 = v197 + v541
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 4, 4)))
	if v543 != 0 {
		goto L142
	} else {
		goto L143
	}
L81:
	;
	switch base.I32_wrap_i64(v289) - int32(1) {
	case 0:
		goto L85
	case 1:
		goto L84
	default:
		goto L78
	}
L82:
	;
	goto L83
L83:
	;
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 8)))
	v327 = base.I32_wrap_i64(int64(base.Ui64(v324) >> (uint(int64(32)) % 64)))
	if v202 != 0 {
		goto L100
	} else {
		goto L101
	}
L84:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v320 + int32(1)
	goto L83
L85:
	;
	v296 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v298 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(16), 8)))))
	if v298 == int64(0) {
		goto L79
	} else {
		goto L86
	}
L86:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740384, 0, 4)))
	if v302 == v197 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740384, 0, 4))) = v305
	goto L89
L88:
	;
	goto L89
L89:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4)))
	if v308 != 0 {
		goto L80
	} else {
		goto L90
	}
L90:
	;
	goto L91
L91:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L56
	} else {
		goto L95
	}
L94:
	;
	goto L77
L95:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L96:
	;
	if base.Ui32(v247) < base.Ui32(int32(1073741824)) {
		goto L117
	} else {
		goto L118
	}
L97:
	;
	v370 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	F__ZL22buf_flush_discard_pageP10buf_page_t(m, v197)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L56
	} else {
		goto L113
	}
L98:
	;
	v367 = v206
	v368 = v366
	goto L97
L99:
	;
	v357 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v202, int32(92), 4)))))
	if v357&int32(1073741824) == int32(0) {
		v377 = v202
		v378 = v206
		goto L96
	} else {
		goto L112
	}
L100:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 32, 4)))
	if v328 == v327 {
		goto L99
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	if v327 == v206 {
		v366 = v202
		goto L98
	} else {
		goto L104
	}
L103:
	;
	goto L102
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740664, 0, 4))) = v197
	v334 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	if v202 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v337 = base.AtomicRmwSub32(m, v202, int32(92), int32(1))
	goto L107
L106:
	;
	goto L107
L107:
	;
	F__ZL15buf_flush_spacej(m, v20+int32(8), v327)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L56
	} else {
		goto L108
	}
L108:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v342 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v346 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v367 = v327
	v368 = int32(0)
	goto L97
L110:
	;
	goto L111
L111:
	;
	v349 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v350 = int32(18739884)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739884, 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739884, 0, 4))) = v352 + v353
	v377 = v342
	v378 = v327
	goto L96
L112:
	;
	v364 = base.AtomicRmwSub32(m, v202, int32(92), int32(1))
	v366 = int32(0)
	goto L98
L113:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v373 + int32(1)
	v703 = v368
	v704 = v203
	v707 = v367
	goto L53
L114:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v537 + v529
	v660 = v377
	v664 = v378
	v670 = v523
	goto L57
L115:
	;
	v518 = F__ZN10buf_page_t5flushEP11fil_space_t(m, v197, v377)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L56
	} else {
		goto L139
	}
L116:
	;
	v476 = int32(0)
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740580, 0, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739856, 0, 4)))
	if v478 == v476-v481 {
		v516 = v476
		goto L115
	} else {
		goto L138
	}
L117:
	;
	if v203 != 0 {
		goto L116
	} else {
		goto L137
	}
L118:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v381) < base.Ui32(l0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	if v192 == int32(0) {
		goto L117
	} else {
		goto L126
	}
L120:
	;
	v385 = base.AtomicLoad32_8u(m, int32(18737182), int32(0))
	if v385 != 0 {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 160, 4)))
	v388 = v386 - int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 160, 4))) = v388
	if v388 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740664, 0, 4))) = int32(0)
	v740 = l1
	v745 = v201
	v746 = v377
	v749 = v20
	goto L42
L123:
	;
	v390 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(164), 4))), uint32(v390))
	v393 = int32(3)
	v395 = base.AtomicRmwSub32(m, v197, int32(32), v393)
	if v395 == v393 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v278)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L56
	} else {
		goto L125
	}
L125:
	;
	goto L122
L126:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 52, 4)))
	if v405 == int32(0) {
		goto L117
	} else {
		goto L127
	}
L127:
	;
	v411 = v405
	goto L128
L128:
	;
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 12, 1))))
	if v425&int32(1) != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	if v203 != 0 {
		goto L116
	} else {
		goto L134
	}
L130:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 32, 4)))
	if v428 != 0 {
		v411 = v428
		goto L128
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	goto L129
L133:
	;
	goto L117
L134:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	if base.Ui32(v431<<(uint(int32(1))%32)) < base.Ui32(v159) {
		v516 = int32(0)
		goto L115
	} else {
		goto L135
	}
L135:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v439 = F__ZL23buf_flush_try_neighborsP11fil_space_t9page_id_tP10buf_page_tbmm(m, v377, v324, v197, base.B2i32(v192 == int32(1)), v438, l0)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L56
	} else {
		goto L136
	}
L136:
	;
	v523 = int32(0)
	v529 = v439
	goto L114
L137:
	;
	v516 = int32(0)
	goto L115
L138:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739840, 0, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739868, 0, 4)))
	v488 = v485 + v487
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(168))), 0, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(172))), 0, 4)))
	v516 = v203 - (base.B2i32(base.Ui32(v488) <= base.Ui32(v491)) | base.B2i32(base.Ui32(v488) <= base.Ui32(v495)))
	goto L115
L139:
	;
	if v518 != 0 {
		v523 = v516
		v529 = int32(1)
		goto L114
	} else {
		goto L140
	}
L140:
	;
	v703 = v377
	v704 = v516
	v707 = v378
	goto L53
L141:
	;
	if v550 != 0 {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+v541)), 0, 4))) = v545
	v550 = v545
	goto L141
L143:
	;
	goto L144
L144:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740400, 0, 4))) = v548
	v550 = v548
	goto L141
L145:
	;
	v553 = v550 + v541
	goto L147
L146:
	;
	v553 = int32(18740392)
	goto L147
L147:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 4, 4))) = v554
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 8))) = int64(0)
	v558 = int32(18740392)
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4))) = v560 - int32(1)
	v565 = base.AtomicLoad32_16u(m, v197, int32(178))
	v566 = int32(18740388)
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740388, 0, 4)))
	v571 = v565 & int32(7)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v571 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v575 = int32(512) << (uint(v571) % 32)
	goto L150
L149:
	;
	v575 = v574
	goto L150
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740388, 0, 4))) = v568 - v575
	v578 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(16), 8))), uint64(v578))
	goto L79
L151:
	;
	v593 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v197, int32(164), 4))), uint32(v593))
	v596 = int32(3)
	v598 = base.AtomicRmwSub32(m, v197, int32(32), v596)
	if v598 == v596 {
		goto L58
	} else {
		goto L152
	}
L152:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v278)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L56
	} else {
		goto L153
	}
L153:
	;
	goto L58
L154:
	;
	v613 = base.B2i32(v247 != int32(3))
	goto L156
L155:
	;
	v613 = int32(0)
	goto L156
L156:
	;
	if v613 != 0 {
		v703 = v202
		v704 = v203
		v707 = v206
		goto L53
	} else {
		goto L157
	}
L157:
	;
	v614 = int32(0)
	if v203 == v614 {
		v641 = v614
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v643 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v197, int32(1))
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		goto L56
	} else {
		goto L161
	}
L159:
	;
	v617 = int32(0)
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740580, 0, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739856, 0, 4)))
	if v619 == v617-v622 {
		v641 = v617
		goto L158
	} else {
		goto L160
	}
L160:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739840, 0, 4)))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739868, 0, 4)))
	v629 = v626 + v628
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(168))), 0, 4)))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(172))), 0, 4)))
	v641 = v203 - (base.B2i32(base.Ui32(v629) <= base.Ui32(v632)) | base.B2i32(base.Ui32(v629) <= base.Ui32(v636)))
	goto L158
L161:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v645 + int32(1)
	if v201&int32(31) != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v703 = v202
	v704 = v641
	v707 = v206
	goto L53
L163:
	;
	goto L164
L164:
	;
	v652 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v660 = v202
	v664 = v206
	v670 = v641
	goto L57
L165:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L166:
	;
	v723 = v714
	v724 = v703
	goto L45
L167:
	;
	v740 = l1
	v745 = v723
	v746 = v724
	v749 = v20
	goto L42
L168:
	;
	v779 = int32(0)
	v780 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567288), int32(0), 4)))))
	if v780&int32(16) == v779 {
		v810 = v760
		v819 = v769
		goto L31
	} else {
		goto L169
	}
L169:
	;
	v786 = base.I64_extend_i32_u(v765)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555208, 0, 8))) = v786
	v788 = int32(27555112)
	v790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555112, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555112, 0, 8))) = v790 + int64(1)
	v795 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555216, 0, 8)))
	if v795 < v786 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555216, 0, 8))) = v786
	goto L172
L171:
	;
	goto L172
L172:
	;
	v799 = int32(27555016)
	v801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555016, 0, 8)))
	v802 = v801 + v786
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555016, 0, 8))) = v802
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555024, 0, 8)))
	if v802 <= v805 {
		v810 = v760
		v819 = v769
		goto L31
	} else {
		goto L173
	}
L173:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27555024, 0, 8))) = v802
	v810 = v760
	v819 = v769
	goto L31
}
func F__ZL16change_group_refP3THDP9Item_funcP8st_orderPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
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
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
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
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v196
L2:
	;
	v196 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2320, 4)))
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v25)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v42 = v31
	goto L5
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 112, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v49)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v180 = int32(0)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))))
	if v181 != int32(1) {
		v196 = v180
		goto L1
	} else {
		goto L43
	}
L7:
	;
	v178 = v42 + int32(4)
	if v178 != v31+v19<<(uint(int32(2))%32) {
		v42 = v178
		goto L5
	} else {
		goto L42
	}
L8:
	;
	v196 = int32(1)
	goto L1
L9:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 112, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32) int32)(m, v49)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L10
	} else {
		goto L38
	}
L10:
	;
	return int32(0)
L11:
	;
	if v52 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 112, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v49)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))))
	if l2 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	if v58 != int32(12) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v71 = l2
	v74 = v62
	goto L20
L18:
	;
	v130 = v62
	goto L19
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v130)
	goto L7
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 1))) = uint8(v81)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 2))) = uint16(v81)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 88, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32, int32) int32)(m, v49, v80, v17+int32(12))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L10
	} else {
		goto L22
	}
L21:
	;
	v130 = v119
	goto L19
L22:
	;
	if v89 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	goto L26
L24:
	;
	v119 = v74
	goto L25
L25:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v120 != 0 {
		v71 = v120
		v74 = v119
		goto L20
	} else {
		goto L37
	}
L26:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v93 = F_alloc_root(m, v91, int32(160))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v93 == int32(0) {
		goto L8
	} else {
		goto L31
	}
L28:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L10
	} else {
		goto L30
	}
L29:
	;
	goto L27
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v106 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v93, l0, v24+int32(44), v103, int32(16784344), v49+int32(52), int32(0))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L10
	} else {
		goto L32
	}
L32:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4)))
	if v109 != int32(3) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l0+int32(184), v42, v112, v113)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L10
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v106
	v119 = int32(1)
	goto L25
L36:
	;
	goto L35
L37:
	;
	goto L21
L38:
	;
	if v138 != int32(1) {
		goto L7
	} else {
		goto L39
	}
L39:
	;
	v144 = F__ZL16change_group_refP3THDP9Item_funcP8st_orderPb(m, l0, v49, l2, v17+int32(15))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L10
	} else {
		goto L40
	}
L40:
	;
	if v144 == int32(0) {
		goto L7
	} else {
		goto L41
	}
L41:
	;
	goto L8
L42:
	;
	goto L6
L43:
	;
	v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
	v186 = v184 | int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v186)
	v188 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v188)
	v196 = v180
	goto L1
}
func F__ZL16check_trx_existsP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v82 int64
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int64
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v7<<(uint(int32(5))%32))), 7552, 4)))
	if v11 != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1776, 4)))
		if v15 != int32(91118598) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8749383), int32(8706011), int32(2665))
			mBase = m.M
			v127 = m.ExcPending
			if v127 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753548, 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753568, 0, 4)))
			v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, l0, v19)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1432, 1))))
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
				if v31&int64(67108864) == int64(0) {
					v36 = int32(8)
				} else {
					v36 = int32(0)
				}
				v37 = v26&int32(-9) | v36
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1432, 1))) = uint8(v37)
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
				if v43&int64(134217728) == int64(0) {
					v48 = int32(16)
				} else {
					v48 = int32(0)
				}
				v49 = v37&int32(239) | v48
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1432, 1))) = uint8(v49)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754388, 0, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754396, 0, 4)))
				v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, l0, v52)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1432, 1))))
					v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
					v65 = v57&int32(251) | v60<<(uint(int32(2))%32)&int32(4)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1432, 1))) = uint8(v65)
					return v11
				}
			}
		}
	} else {
		v68 = F__Z10trx_createv(m)
		mBase = m.M
		v69 = m.ExcPending
		if v69 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1464, 4))) = l0
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753548, 0, 4)))
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753568, 0, 4)))
			v75 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, l0, v72)
			mBase = m.M
			v76 = m.ExcPending
			if v76 != 0 {
				return int32(0)
			} else {
				v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1432, 1))))
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
				if v82&int64(67108864) == int64(0) {
					v87 = int32(8)
				} else {
					v87 = int32(0)
				}
				v88 = v77&int32(-9) | v87
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1432, 1))) = uint8(v88)
				v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
				if v94&int64(134217728) == int64(0) {
					v99 = int32(16)
				} else {
					v99 = int32(0)
				}
				v100 = v88&int32(239) | v99
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1432, 1))) = uint8(v100)
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754388, 0, 4)))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754396, 0, 4)))
				v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, l0, v103)
				mBase = m.M
				v107 = m.ExcPending
				if v107 != 0 {
					return int32(0)
				} else {
					v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1432, 1))))
					v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
					v116 = v108&int32(251) | v111<<(uint(int32(2))%32)&int32(4)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1432, 1))) = uint8(v116)
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
					F_thd_set_ha_data(m, l0, v119, v68)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return int32(0)
					} else {
						return v68
					}
				}
			}
		}
	}
}
func F__ZL16clean_up_mutexesv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	v1 = int32(27395388)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395388, 0, 4)))
	if v4 == int32(0) {
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395388, 12, 4)))
		if v7 == int32(0) {
		} else {
			v11 = int32(27395400)
			for {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395400, 0, 4)))
				v19 = base.AtomicRmwCmpxchg32(m, v11, int32(0), v15, v15|int32(-2147483648))
				if v15 != v19 {
					continue
				} else {
					break
				}
				break
			}
			v22 = int32(27395396)
			for {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395396, 0, 4)))
				v30 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v26, v26+int32(1))
				if v26 != v30 {
					continue
				} else {
					break
				}
				break
			}
			v32 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v22, v32)
			mBase = m.M
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395400, 0, 4)))
			if v34&v32 == int32(0) {
			} else {
				v40 = v34
				for {
					F___wait(m, v11, int32(0), v40)
					mBase = m.M
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395400, 0, 4)))
					if v44&int32(2147483647) != 0 {
						v40 = v44
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v51 = int32(27395336)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395336, 0, 4)))
	if v54 == int32(0) {
	} else {
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395336, 12, 4)))
		if v57 == int32(0) {
		} else {
			v61 = int32(27395348)
			for {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395348, 0, 4)))
				v69 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v65, v65|int32(-2147483648))
				if v65 != v69 {
					continue
				} else {
					break
				}
				break
			}
			v72 = int32(27395344)
			for {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395344, 0, 4)))
				v80 = base.AtomicRmwCmpxchg32(m, v72, int32(0), v76, v76+int32(1))
				if v76 != v80 {
					continue
				} else {
					break
				}
				break
			}
			v82 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v72, v82)
			mBase = m.M
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395348, 0, 4)))
			if v84&v82 == int32(0) {
			} else {
				v90 = v84
				for {
					F___wait(m, v61, int32(0), v90)
					mBase = m.M
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395348, 0, 4)))
					if v94&int32(2147483647) != 0 {
						v90 = v94
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395440, 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404016, 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404044, 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404128, 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404156, 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404184, 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404212, 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404268, 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404492, 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404352, 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404380, 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404408, 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404436, 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405124, 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404464, 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404548, 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404576, 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403876, 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404240, 0, 4)))
	v237 = F_pthread_cond_destroy(m, int32(27404808))
	mBase = m.M
	v238 = F_pthread_mutex_destroy(m, int32(27404784))
	mBase = m.M
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404100, 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404520, 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404296, 0, 4)))
	v260 = int32(27404872)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404872, 0, 4)))
	if v263 == int32(0) {
	} else {
		v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404872, 12, 4)))
		if v266 == int32(0) {
		} else {
			v270 = int32(27404884)
			for {
				v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404884, 0, 4)))
				v278 = base.AtomicRmwCmpxchg32(m, v270, int32(0), v274, v274|int32(-2147483648))
				if v274 != v278 {
					continue
				} else {
					break
				}
				break
			}
			v281 = int32(27404880)
			for {
				v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404880, 0, 4)))
				v289 = base.AtomicRmwCmpxchg32(m, v281, int32(0), v285, v285+int32(1))
				if v285 != v289 {
					continue
				} else {
					break
				}
				break
			}
			v291 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v281, v291)
			mBase = m.M
			v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404884, 0, 4)))
			if v293&v291 == int32(0) {
			} else {
				v299 = v293
				for {
					F___wait(m, v270, int32(0), v299)
					mBase = m.M
					v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404884, 0, 4)))
					if v303&int32(2147483647) != 0 {
						v299 = v303
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404960, 0, 4)))
	v317 = int32(27404988)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404988, 0, 4)))
	if v320 == int32(0) {
	} else {
		v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404988, 12, 4)))
		if v323 == int32(0) {
		} else {
			v327 = int32(27405000)
			for {
				v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405000, 0, 4)))
				v335 = base.AtomicRmwCmpxchg32(m, v327, int32(0), v331, v331|int32(-2147483648))
				if v331 != v335 {
					continue
				} else {
					break
				}
				break
			}
			v338 = int32(27404996)
			for {
				v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404996, 0, 4)))
				v346 = base.AtomicRmwCmpxchg32(m, v338, int32(0), v342, v342+int32(1))
				if v342 != v346 {
					continue
				} else {
					break
				}
				break
			}
			v348 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v338, v348)
			mBase = m.M
			v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405000, 0, 4)))
			if v350&v348 == int32(0) {
			} else {
				v356 = v350
				for {
					F___wait(m, v327, int32(0), v356)
					mBase = m.M
					v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405000, 0, 4)))
					if v360&int32(2147483647) != 0 {
						v356 = v360
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468596, 0, 4)))
	v374 = int32(27468624)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468624, 0, 4)))
	if v377 == int32(0) {
	} else {
		v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468624, 12, 4)))
		if v380 == int32(0) {
		} else {
			v384 = int32(27468636)
			for {
				v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468636, 0, 4)))
				v392 = base.AtomicRmwCmpxchg32(m, v384, int32(0), v388, v388|int32(-2147483648))
				if v388 != v392 {
					continue
				} else {
					break
				}
				break
			}
			v395 = int32(27468632)
			for {
				v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468632, 0, 4)))
				v403 = base.AtomicRmwCmpxchg32(m, v395, int32(0), v399, v399+int32(1))
				if v399 != v403 {
					continue
				} else {
					break
				}
				break
			}
			v405 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v395, v405)
			mBase = m.M
			v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468636, 0, 4)))
			if v407&v405 == int32(0) {
			} else {
				v413 = v407
				for {
					F___wait(m, v384, int32(0), v413)
					mBase = m.M
					v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468636, 0, 4)))
					if v417&int32(2147483647) != 0 {
						v413 = v417
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468676, 0, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468704, 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404324, 0, 4)))
	v445 = int32(27395520)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 4)))
	if v448 == int32(0) {
	} else {
		v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 12, 4)))
		if v451 == int32(0) {
		} else {
			v455 = int32(27395532)
			for {
				v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395532, 0, 4)))
				v463 = base.AtomicRmwCmpxchg32(m, v455, int32(0), v459, v459|int32(-2147483648))
				if v459 != v463 {
					continue
				} else {
					break
				}
				break
			}
			v466 = int32(27395528)
			for {
				v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395528, 0, 4)))
				v474 = base.AtomicRmwCmpxchg32(m, v466, int32(0), v470, v470+int32(1))
				if v470 != v474 {
					continue
				} else {
					break
				}
				break
			}
			v476 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v466, v476)
			mBase = m.M
			v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395532, 0, 4)))
			if v478&v476 == int32(0) {
			} else {
				v484 = v478
				for {
					F___wait(m, v455, int32(0), v484)
					mBase = m.M
					v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395532, 0, 4)))
					if v488&int32(2147483647) != 0 {
						v484 = v488
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	return
}
func F__ZL16copy_value_patchP6StringP16st_json_engine_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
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
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
	goto L2
L1:
	;
	m.G0 = v14 + int32(16)
	return v190
L2:
	;
	v21 = F__Z19check_stack_overrunP3THDlPh(m, v19, int32(16000))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v190 = int32(1)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v26 = int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v27 != v26 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v27 <= int32(2) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	v80 = int32(123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 13, 1))) = uint8(v80)
	v85 = F__ZN6String6appendEPKcm(m, l0, v14+int32(13), int32(1))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L3
	} else {
		goto L27
	}
L11:
	;
	v42 = l0 + int32(4)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = v43 - v30
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v46 = v44 + v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v46) < base.Ui32(v47) {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v34 = F_json_skip_to_level(m, l1, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L3
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v40 = l1 + int32(56)
	goto L11
L15:
	;
	if v34 == int32(0) {
		v40 = l1
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v190 = v26
	goto L1
L17:
	;
	v65 = int32(0)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v46)), 0, 1))) = uint8(v65)
	if v30 == v43 {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v49) <= base.Ui32(int32(4095)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v55 = v49<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v55
	v57 = v55
	goto L21
L20:
	;
	v57 = v49
	goto L21
L21:
	;
	v59 = F__ZN13Binary_string11realloc_rawEm(m, v42, v57+v46)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L3
	} else {
		goto L22
	}
L22:
	;
	if v59 == int32(0) {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v190 = int32(1)
	goto L1
L24:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v77 + v44
	v190 = v65
	goto L1
L25:
	;
	if v44 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	base.MemoryCopy(m, v73+v74, v30, v44)
	goto L24
L27:
	;
	if v85 != 0 {
		v190 = v26
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v87 = F_json_scan_next(m, l1)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L3
	} else {
		goto L30
	}
L29:
	;
	v181 = int32(125)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 15, 1))) = uint8(v181)
	v186 = F__ZN6String6appendEPKcm(m, l0, v14+int32(15), int32(1))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L3
	} else {
		goto L63
	}
L30:
	;
	if v87 != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v90 = l0 + int32(4)
	v95 = int32(1)
	goto L32
L32:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v103 == int32(3) {
		goto L29
	} else {
		goto L34
	}
L33:
	;
	goto L29
L34:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v107 = F_json_read_value(m, l1)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L3
	} else {
		goto L35
	}
L35:
	;
	if v107 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v190 = v26
	goto L1
L37:
	;
	goto L38
L38:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v109 != int32(7) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if v95 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v162 = v95
	goto L41
L41:
	;
	v166 = F_json_scan_next(m, l1)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L3
	} else {
		goto L61
	}
L42:
	;
	v119 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v119)
	v124 = F__ZN6String6appendEPKcm(m, l0, v14+int32(14), int32(1))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L3
	} else {
		goto L46
	}
L43:
	;
	v114 = F__ZN6String6appendEPKcm(m, l0, int32(8929302), int32(2))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L3
	} else {
		goto L44
	}
L44:
	;
	if v114 == int32(0) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v190 = int32(3)
	goto L1
L46:
	;
	if v124 != 0 {
		v190 = v26
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v127 = v126 - v106
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v129 = v127 + v128
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v130) <= base.Ui32(v129) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v132) <= base.Ui32(int32(4095)) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v147 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v129)), 0, 1))) = uint8(v147)
	if v106 == v126 {
		goto L56
	} else {
		goto L57
	}
L51:
	;
	v138 = v132<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v138
	v140 = v138
	goto L53
L52:
	;
	v140 = v132
	goto L53
L53:
	;
	v142 = F__ZN13Binary_string11realloc_rawEm(m, v90, v129+v140)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L3
	} else {
		goto L54
	}
L54:
	;
	if v142 != 0 {
		v190 = v26
		goto L1
	} else {
		goto L55
	}
L55:
	;
	goto L50
L56:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156 + v127
	v160 = F__ZL16copy_value_patchP6StringP16st_json_engine_t(m, l0, l1)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L3
	} else {
		goto L59
	}
L57:
	;
	if v127 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	base.MemoryCopy(m, v152+v153, v106, v127)
	goto L56
L59:
	;
	if v160 != 0 {
		v190 = v26
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v162 = int32(0)
	goto L41
L61:
	;
	if v166 == int32(0) {
		v95 = v162
		goto L32
	} else {
		goto L62
	}
L62:
	;
	goto L33
L63:
	;
	v190 = v186
	goto L1
}
func F__ZL16create_func_boolP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v65 int64
	_ = v65
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(352))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = F__ZN4ItemC2EP3THD(m, v10, v22)
			mBase = m.M
			v24 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = v24
			v26 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4))) = v26
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 1))) = uint8(v24)
			v30 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 4))) = v21
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 120, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4))) = v23 + int32(88)
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 2))))
			v42 = v40 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 2))) = uint16(v42)
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16361128)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 70, 2))) = uint16(v44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 148, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 136, 4))) = v23 + int32(154)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 132, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 4))) = int32(16703608)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 152, 2))) = uint16(v26)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 140, 8))) = int64(824633720832)
			v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16702708)
			v70 = v65 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v70)>>(uint(int64(32))%64))) != 0 {
				v75 = int32(-1)
			} else {
				v75 = base.I32_wrap_i64(v70)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v75
		} else {
		}
		return v10
	}
}
func F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749912, 0, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, l7, l8)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v27 = v15 - (v19+int32(15))&int32(-16)
		m.G0 = v27
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v30 = int32(16)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749916, 0, 4)))
		v34 = m.T0[v33].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v27, l4, v30, l5, v30, l6, l7, l8)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 == int32(0) {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749920, 0, 4)))
				v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v27, l0, l1, l2, v15+int32(12))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v29 - v44
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749924, 0, 4)))
					v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v27, l2+v44, v15+int32(8))
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v54 + v55
						if v42 != 0 {
							v58 = v42
						} else {
							v58 = v52
						}
						v60 = v58
						m.G0 = v15 + int32(16)
						return v60
					}
				}
			} else {
				v60 = v34
				m.G0 = v15 + int32(16)
				return v60
			}
		}
	}
}
func F__ZL16fix_thd_mem_rootP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	if l2 != int32(2) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2288, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2292, 4)))
		F_reset_root_defaults(m, v6, v7, v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL16index_stats_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(14934)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18764960)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(14935)
	return int32(0)
}
func F__ZL16maria_hton_panicP10handlerton17ha_panic_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394484, 0, 4)))
	if v5 != 0 {
		v13 = int32(0)
		v14 = F_maria_panic(m, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4))) = int32(0)
			return v13 | v14
		}
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393537, 0, 1))))
		if v8 != 0 {
			v13 = int32(0)
			v14 = F_maria_panic(m, l1)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4))) = int32(0)
				return v13 | v14
			}
		} else {
			v9 = F_ma_checkpoint_execute(m)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				v13 = v9
				v14 = F_maria_panic(m, l1)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4))) = int32(0)
					return v13 | v14
				}
			}
		}
	}
}
func F__ZL16my_xpath_keywordP11my_xpath_stP25my_xpath_keyword_names_stPKcS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = l3 - l2
	v9 = l1
	v12 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(105)
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4)))
	if v7 != v15 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(20))), 0, 4)))
	if v79 != 0 {
		v9 = v9 + int32(16)
		v12 = v79
		goto L4
	} else {
		goto L26
	}
L7:
	;
	if v7 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v68 != 0 {
		goto L6
	} else {
		goto L25
	}
L9:
	;
	v68 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v22 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v59 = F_tolower(m, v57)
	mBase = m.M
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v61 = F_tolower(m, v60)
	mBase = m.M
	v68 = v59 - v61
	goto L8
L13:
	;
	v23 = int32(1)
	v27 = l2 + v23
	v28 = v12
	v29 = v7 - v23
	v30 = v22
	goto L16
L14:
	;
	v49 = v12
	goto L15
L15:
	;
	v55 = v49
	v57 = int32(0)
	goto L12
L16:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v32 == int32(0) {
		v55 = v28
		v57 = v30
		goto L12
	} else {
		goto L18
	}
L17:
	;
	v49 = v44
	goto L15
L18:
	;
	if v29 == int32(0) {
		v55 = v28
		v57 = v30
		goto L12
	} else {
		goto L19
	}
L19:
	;
	if v30 != v32 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v38 = F_tolower(m, v30)
	mBase = m.M
	v39 = F_tolower(m, v32)
	mBase = m.M
	if v38 != v39 {
		v55 = v28
		v57 = v30
		goto L12
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v41 = int32(1)
	v44 = v28 + v41
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v45 != 0 {
		v27 = v27 + v41
		v28 = v44
		v29 = v29 - v41
		v30 = v45
		goto L16
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	goto L17
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v71
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	return v73
L26:
	;
	goto L5
}
func F__ZL16open_stat_tablesP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v42 int64
	_ = v42
	var v46 int32
	_ = v46
	var v50 int64
	_ = v50
	var v60 int64
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16767660)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 8))) = int64(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v19 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v19
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v10
	base.MemoryFill(m, l1, int32(0), int32(3912))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	v28 = l1 + int32(1304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v28
	if l2 != 0 {
		v33 = int32(13)
	} else {
		v33 = int32(3)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4))) = v33
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16836928, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8))) = v36
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 8))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1860, 4))) = v33
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16836936, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1348, 8))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1332, 8))) = v42
	v46 = l1 + int32(2608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1444, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3164, 4))) = v33
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16836944, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2652, 8))) = v50
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2636, 8))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1312, 4))) = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1308, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1304, 4))) = v46
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 8))) = v26
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1324, 8))) = v60
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2628, 8))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2616, 4))) = l1 + int32(1308)
	F__Z17init_mdl_requestsP10TABLE_LIST(m, l1)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		return int32(0)
	} else {
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4))) = v70 | int32(4)
		v74 = F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m, l0, l1)
		mBase = m.M
		v75 = m.ExcPending
		if v75 != 0 {
			return int32(0)
		} else {
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4))) = v76 & int32(-5)
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v81
			if v74 != 0 {
				v106 = int32(1)
				m.G0 = v10 + int32(16)
				return v106
			} else {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
				v87 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18628972), v85, int32(16836168))
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return int32(0)
				} else {
					if v87 != 0 {
						v103 = F__Z19close_thread_tablesP3THD(m, l0)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							v106 = int32(1)
							m.G0 = v10 + int32(16)
							return v106
						}
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1452, 4)))
						v92 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18628972), v90, int32(16836184))
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							if v92 != 0 {
								v103 = F__Z19close_thread_tablesP3THD(m, l0)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									v106 = int32(1)
									m.G0 = v10 + int32(16)
									return v106
								}
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2756, 4)))
								v98 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18628972), v96, int32(16836200))
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									if v98 == int32(0) {
										v106 = int32(0)
										m.G0 = v10 + int32(16)
										return v106
									} else {
										v103 = F__Z19close_thread_tablesP3THD(m, l0)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											v106 = int32(1)
											m.G0 = v10 + int32(16)
											return v106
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
func F__ZL16show_innodb_varsP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h uint64
	_, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v73 int32
	_ = v73
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v101 int32
	_ = v101
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v118 int32
	_ = v118
	var v119, v119__h uint64
	_, _ = v119, v119__h
	var v122, v122__h uint64
	_, _ = v122, v122__h
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v128, v128__h uint64
	_, _ = v128, v128__h
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v282 int64
	_ = v282
	var v286 int64
	_ = v286
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v373 int64
	_ = v373
	var v379, v379__h uint64
	_, _ = v379, v379__h
	var v381 int32
	_ = v381
	var v392 int32
	_ = v392
	var v393, v393__h uint64
	_, _ = v393, v393__h
	var v396, v396__h uint64
	_, _ = v396, v396__h
	var v399, v399__h uint64
	_, _ = v399, v399__h
	var v402, v402__h uint64
	_, _ = v402, v402__h
	var v403, v403__h uint64
	_, _ = v403, v403__h
	var v405 int32
	_ = v405
	var v410, v410__h uint64
	_, _ = v410, v410__h
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int64
	_ = v421
	var v425 int64
	_ = v425
	var v427 int32
	_ = v427
	var v429 int64
	_ = v429
	var v431 int64
	_ = v431
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v444 int64
	_ = v444
	var v446 int64
	_ = v446
	var v450 int64
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v865 int32
	_ = v865
	var v869 int32
	_ = v869
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v939, v939__h uint64
	_, _ = v939, v939__h
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v962 int32
	_ = v962
	var v966 int32
	_ = v966
	var v970 int32
	_ = v970
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1020 int32
	_ = v1020
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1054 int32
	_ = v1054
	var v1065 int32
	_ = v1065
	var v1066 int64
	_ = v1066
	var v1069 int64
	_ = v1069
	var v1077 int64
	_ = v1077
	var v1082 int64
	_ = v1082
	var v1086 int64
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1126 int64
	_ = v1126
	var v1128 int64
	_ = v1128
	var v1133 int64
	_ = v1133
	var v1134 int64
	_ = v1134
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v11 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(16), v19, v19__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v14
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v25 == v14 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(27746240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(7)
	return int32(0)
L4:
	;
	v29 = v17 + int32(16)
	v30 = int32(27586996)
	v31 = F___pthread_mutex_lock(m, v30)
	mBase = m.M
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587152, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v33
	v36 = int32(0)
	base.Simd_p_fx193(m, v29)
	v41 = F___pthread_mutex_unlock(m, v30)
	mBase = m.M
	goto L6
L5:
	;
	goto L6
L6:
	;
	F__Z21innodb_io_slots_statsN5tpool10aio_opcodeEP23innodb_async_io_stats_t(m, int32(0), int32(27734024))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	F__Z21innodb_io_slots_statsN5tpool10aio_opcodeEP23innodb_async_io_stats_t(m, int32(1), int32(27734064))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v56 = int32(-8192)
	v60, v60__h = 0x0, 0x0
	goto L10
L10:
	;
	v73 = int32(0)
	v84, v84__h = base.Simd_p_fx191(m, v56+int32(27576448)-int32(-8192), v56, v60, v60__h)
	v86 = v56 + int32(256)
	if v86 != 0 {
		v56 = v86
		v60, v60__h = v84, v84__h
		goto L10
	} else {
		goto L12
	}
L11:
	;
	v87 = int32(0)
	v90, v90__h = base.Simd_p_fx96(m, v84, v84__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v90, v90__h)
	base.Simd_p_v128_store32_lane(m, v87, int32(27734016), v87, __sv1, __sv1__h)
	v101 = int32(-8192)
	v105, v105__h = 0x0, 0x0
	goto L13
L12:
	;
	goto L11
L13:
	;
	v118 = int32(0)
	v129, v129__h = base.Simd_p_fx192(m, v101+int32(27568192)-int32(-8192), v101, v105, v105__h)
	v131 = v101 + int32(256)
	if v131 != 0 {
		v101 = v131
		v105, v105__h = v129, v129__h
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v132 = int32(0)
	v135, v135__h = base.Simd_p_fx96(m, v129, v129__h)
	__sv2, __sv2__h = base.Simd_p_fx97(m, v135, v135__h)
	base.Simd_p_v128_store32_lane(m, v132, int32(27734020), v132, __sv2, __sv2__h)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671496, 0, 4)))
	if v144 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L14
L16:
	;
	v146 = int32(18671632)
	v148 = v132
	v149 = v14
	goto L19
L17:
	;
	v173 = v132
	goto L18
L18:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	goto L22
L19:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146-int32(16))), 0, 4)))
	v159 = int32(0)
	v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v146, int32(0), 4)))))
	v163 = v157 + v148 + base.B2i32(v160 != v159)
	v167 = v149 + int32(1)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671496, 0, 4)))
	if base.Ui32(v167) < base.Ui32(v169) {
		v146 = v146 + int32(128)
		v148 = v163
		v149 = v167
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v173 = v163
	goto L18
L21:
	;
	goto L20
L22:
	;
	v182 = int32(18671552)
	goto L28
L23:
	;
	if v203 != 0 {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	goto L23
L26:
	;
	v203 = v201
	goto L25
L27:
	;
	v201 = int32(10)
	goto L26
L28:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671552, 0, 4)))
	switch v189&int32(2147483647) - int32(2147483646) {
	case 0:
		v201 = int32(6)
		goto L26
	case 1:
		goto L27
	default:
		goto L30
	}
L29:
	;
	v203 = int32(0)
	goto L25
L30:
	;
	v197 = base.AtomicRmwCmpxchg32(m, v182, int32(0), v189, v189+int32(1))
	if v197 != v189 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(18671552))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L7
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v212 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18671584), int32(0), 4)))))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671496, 0, 4)))
	goto L36
L35:
	;
	goto L34
L36:
	;
	v215 = int32(18671552)
	goto L40
L37:
	;
	v253 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742520, 0, 4))) = v212*v214<<(uint(v253)%32) + v173<<(uint(v181)%32)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739740, 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739768, 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739688, 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739680, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742524, 0, 4))) = (v260+v262)*int32(1572) + (v267+(v269+v271))<<(uint(v253)%32)
	v279 = F___pthread_mutex_lock(m, int32(27742924))
	mBase = m.M
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27558952, 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27742448, 0, 4))) = uint32(v282)
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559048, 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27742452, 0, 4))) = uint32(v286)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27709376, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742456, 0, 4))) = v290
	v294 = int32(0)
	v295 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616688), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742468, 0, 4))) = v295
	v300 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616692), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742460, 0, 4))) = v300
	goto L52
L39:
	;
	goto L37
L40:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671552, 4, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671552, 0, 4)))
	v227 = int32(1)
	v231 = v226 & int32(2147483647)
	if v231 != v227 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v238 != 0 {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	v234 = v226 - v227
	goto L44
L43:
	;
	v234 = int32(0)
	goto L44
L44:
	;
	if v231 != int32(2147483647) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v238 = v234
	goto L47
L46:
	;
	v238 = int32(0)
	goto L47
L47:
	;
	v240 = base.AtomicRmwCmpxchg32(m, v215, int32(0), v226, v238)
	if v240 != v226 {
		goto L40
	} else {
		goto L48
	}
L48:
	;
	goto L41
L49:
	;
	goto L39
L50:
	;
	v242 = int32(0)
	if base.B2i32(v225 == v242)&base.B2i32(v242 <= v226) != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	F___wasilibc_futex_wake_wasix(m, v215, v231)
	mBase = m.M
	goto L49
L52:
	;
	v303 = F___pthread_mutex_lock(m, int32(27586712))
	mBase = m.M
	goto L53
L53:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586800, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742472, 0, 4))) = v309
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586796, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742476, 0, 4))) = v313
	goto L55
L55:
	;
	v316 = F___pthread_mutex_unlock(m, int32(27586712))
	mBase = m.M
	goto L56
L56:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619200, 0, 4)))
	v323 = int32(27619108)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742464, 0, 4))) = v322 + v309<<(uint(v324)%32)
	v329 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739852, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742428, 0, 4))) = v332
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739916, 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742432, 0, 4))) = v336 + v338<<(uint(v340)%32)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742436, 0, 4))) = v332 - (v346 + v348)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739856, 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740580, 0, 4)))
	v356 = v353 + v355
	if v356 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v368 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v369 = int32(0)
	v373 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18637568), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742512, 0, 8))) = v373
	v379, v379__h = 0x0, 0x0
	v381 = v369
	goto L64
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v356
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v353
	v362 = F_snprintf(m, int32(27742360), int32(65), int32(8859822), v17)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L7
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v365 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742360, 0, 1))) = uint8(v365)
	goto L58
L62:
	;
	goto L58
L63:
	;
	__sv3, __sv3__h = base.Simd_p_fx97(m, v410, v410__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742480, 0, 4))) = base.Simd_p_i32x4_extract_lane(__sv3, __sv3__h, int32(0))
	v417 = int32(27585536)
	v418 = F___pthread_mutex_lock(m, v417)
	mBase = m.M
	v421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585576, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742544, 0, 8))) = v421
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585584, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742560, 0, 8))) = v425
	v427 = int32(27742536)
	v429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585568, 0, 8)))
	v431 = int64(base.Ui64(v429) >> (uint(int64(19)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27742536, 0, 4))) = uint32(v431)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742540, 0, 4))) = base.I32_wrap_i64(v429) & int32(524287)
	v439 = F___pthread_mutex_unlock(m, v417)
	mBase = m.M
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742536, 0, 4)))
	if v442 != 0 {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v392 = int32(0)
	v403, v403__h = base.Simd_p_fx194(m, v381, v379, v379__h)
	v405 = v381 + int32(512)
	if v405 != int32(16384) {
		v379, v379__h = v403, v403__h
		v381 = v405
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v410, v410__h = base.Simd_p_fx96(m, v403, v403__h)
	goto L63
L66:
	;
	goto L65
L67:
	;
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742544, 0, 8)))
	v446 = base.I64_div_s(v444, base.I64_extend_i32_u(v442))
	v450 = v446 & int64(4294967295)
	goto L69
L68:
	;
	v450 = int64(0)
	goto L69
L69:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742552, 0, 8))) = v450
	v453 = int32(-8192)
	v455 = v369
	goto L70
L70:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v464 = int32(0)
	v465 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v453+int32(27627456), int32(0), 4)))))
	v469 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v453+int32(27627520), int32(0), 4)))))
	v473 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v453+int32(27627584), int32(0), 4)))))
	v477 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v453+int32(27627648), int32(0), 4)))))
	v481 = v477 + (v473 + (v469 + (v455 + v465)))
	v483 = v453 + int32(256)
	if v483 != 0 {
		v453 = v483
		v455 = v481
		goto L70
	} else {
		goto L72
	}
L71:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742592, 0, 8))) = base.I64_extend_i32_u(v481)
	v489 = int32(-8192)
	v492 = int32(0)
	goto L73
L72:
	;
	goto L71
L73:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v500 = int32(0)
	v501 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v489+int32(27635648), int32(0), 4)))))
	v505 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v489+int32(27635712), int32(0), 4)))))
	v509 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v489+int32(27635776), int32(0), 4)))))
	v513 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v489+int32(27635840), int32(0), 4)))))
	v517 = v513 + (v509 + (v505 + (v501 + v492)))
	v519 = v489 + int32(256)
	if v519 != 0 {
		v489 = v519
		v492 = v517
		goto L73
	} else {
		goto L75
	}
L74:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742600, 0, 8))) = base.I64_extend_i32_u(v517)
	v525 = int32(-8192)
	v527 = int32(0)
	goto L76
L75:
	;
	goto L74
L76:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v536 = int32(0)
	v537 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v525+int32(27643840), int32(0), 4)))))
	v541 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v525+int32(27643904), int32(0), 4)))))
	v545 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v525+int32(27643968), int32(0), 4)))))
	v549 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v525+int32(27644032), int32(0), 4)))))
	v553 = v549 + (v545 + (v541 + (v527 + v537)))
	v555 = v525 + int32(256)
	if v555 != 0 {
		v525 = v555
		v527 = v553
		goto L76
	} else {
		goto L78
	}
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742608, 0, 8))) = base.I64_extend_i32_u(v553)
	v561 = int32(-8192)
	v564 = int32(0)
	goto L79
L78:
	;
	goto L77
L79:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v572 = int32(0)
	v573 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v561+int32(27652032), int32(0), 4)))))
	v577 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v561+int32(27652096), int32(0), 4)))))
	v581 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v561+int32(27652160), int32(0), 4)))))
	v585 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v561+int32(27652224), int32(0), 4)))))
	v589 = v585 + (v581 + (v577 + (v573 + v564)))
	v591 = v561 + int32(256)
	if v591 != 0 {
		v561 = v591
		v564 = v589
		goto L79
	} else {
		goto L81
	}
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742616, 0, 8))) = base.I64_extend_i32_u(v589)
	v597 = int32(-8192)
	v599 = int32(0)
	goto L82
L81:
	;
	goto L80
L82:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v608 = int32(0)
	v609 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v597+int32(27660224), int32(0), 4)))))
	v613 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v597+int32(27660288), int32(0), 4)))))
	v617 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v597+int32(27660352), int32(0), 4)))))
	v621 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v597+int32(27660416), int32(0), 4)))))
	v625 = v621 + (v617 + (v613 + (v599 + v609)))
	v627 = v597 + int32(256)
	if v627 != 0 {
		v597 = v627
		v599 = v625
		goto L82
	} else {
		goto L84
	}
L83:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742624, 0, 8))) = base.I64_extend_i32_u(v625)
	v633 = int32(-8192)
	v636 = int32(0)
	goto L85
L84:
	;
	goto L83
L85:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v644 = int32(0)
	v645 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v633+int32(27676608), int32(0), 4)))))
	v649 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v633+int32(27676672), int32(0), 4)))))
	v653 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v633+int32(27676736), int32(0), 4)))))
	v657 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v633+int32(27676800), int32(0), 4)))))
	v661 = v657 + (v653 + (v649 + (v645 + v636)))
	v663 = v633 + int32(256)
	if v663 != 0 {
		v633 = v663
		v636 = v661
		goto L85
	} else {
		goto L87
	}
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742640, 0, 8))) = base.I64_extend_i32_u(v661)
	v669 = int32(-8192)
	v671 = int32(0)
	goto L88
L87:
	;
	goto L86
L88:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v680 = int32(0)
	v681 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v669+int32(27668416), int32(0), 4)))))
	v685 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v669+int32(27668480), int32(0), 4)))))
	v689 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v669+int32(27668544), int32(0), 4)))))
	v693 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v669+int32(27668608), int32(0), 4)))))
	v697 = v693 + (v689 + (v685 + (v671 + v681)))
	v699 = v669 + int32(256)
	if v699 != 0 {
		v669 = v699
		v671 = v697
		goto L88
	} else {
		goto L90
	}
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742632, 0, 8))) = base.I64_extend_i32_u(v697)
	v705 = int32(-8192)
	v708 = int32(0)
	goto L91
L90:
	;
	goto L89
L91:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v716 = int32(0)
	v717 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v705+int32(27684800), int32(0), 4)))))
	v721 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v705+int32(27684864), int32(0), 4)))))
	v725 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v705+int32(27684928), int32(0), 4)))))
	v729 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v705+int32(27684992), int32(0), 4)))))
	v733 = v729 + (v725 + (v721 + (v717 + v708)))
	v735 = v705 + int32(256)
	if v735 != 0 {
		v705 = v735
		v708 = v733
		goto L91
	} else {
		goto L93
	}
L92:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742648, 0, 8))) = base.I64_extend_i32_u(v733)
	v741 = int32(-8192)
	v743 = int32(0)
	goto L94
L93:
	;
	goto L92
L94:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v752 = int32(0)
	v753 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v741+int32(27692992), int32(0), 4)))))
	v757 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v741+int32(27693056), int32(0), 4)))))
	v761 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v741+int32(27693120), int32(0), 4)))))
	v765 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v741+int32(27693184), int32(0), 4)))))
	v769 = v765 + (v761 + (v757 + (v743 + v753)))
	v771 = v741 + int32(256)
	if v771 != 0 {
		v741 = v771
		v743 = v769
		goto L94
	} else {
		goto L96
	}
L95:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742656, 0, 8))) = base.I64_extend_i32_u(v769)
	v777 = int32(-8192)
	v780 = int32(0)
	goto L97
L96:
	;
	goto L95
L97:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v788 = int32(0)
	v789 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v777+int32(27701184), int32(0), 4)))))
	v793 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v777+int32(27701248), int32(0), 4)))))
	v797 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v777+int32(27701312), int32(0), 4)))))
	v801 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v777+int32(27701376), int32(0), 4)))))
	v805 = v801 + (v797 + (v793 + (v789 + v780)))
	v807 = v777 + int32(256)
	if v807 != 0 {
		v777 = v807
		v780 = v805
		goto L97
	} else {
		goto L99
	}
L98:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742664, 0, 8))) = base.I64_extend_i32_u(v805)
	v813 = int32(-8192)
	v815 = int32(0)
	goto L100
L99:
	;
	goto L98
L100:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v824 = int32(0)
	v825 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v813+int32(27709376), int32(0), 4)))))
	v829 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v813+int32(27709440), int32(0), 4)))))
	v833 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v813+int32(27709504), int32(0), 4)))))
	v837 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v813+int32(27709568), int32(0), 4)))))
	v841 = v837 + (v833 + (v829 + (v815 + v825)))
	v843 = v813 + int32(256)
	if v843 != 0 {
		v813 = v843
		v815 = v841
		goto L100
	} else {
		goto L102
	}
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742672, 0, 8))) = base.I64_extend_i32_u(v841)
	v849 = int32(-8192)
	v852 = int32(0)
	goto L103
L102:
	;
	goto L101
L103:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v860 = int32(0)
	v861 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v849+int32(27725824), int32(0), 4)))))
	v865 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v849+int32(27725888), int32(0), 4)))))
	v869 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v849+int32(27725952), int32(0), 4)))))
	v873 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v849+int32(27726016), int32(0), 4)))))
	v877 = v873 + (v869 + (v865 + (v861 + v852)))
	v879 = v849 + int32(256)
	if v879 != 0 {
		v849 = v879
		v852 = v877
		goto L103
	} else {
		goto L105
	}
L104:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742680, 0, 8))) = base.I64_extend_i32_u(v877)
	v885 = int32(-8192)
	v887 = int32(0)
	goto L106
L105:
	;
	goto L104
L106:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v896 = int32(0)
	v897 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v885+int32(27734016), int32(0), 4)))))
	v901 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v885+int32(27734080), int32(0), 4)))))
	v905 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v885+int32(27734144), int32(0), 4)))))
	v909 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v885+int32(27734208), int32(0), 4)))))
	v913 = v909 + (v905 + (v901 + (v887 + v897)))
	v915 = v885 + int32(256)
	if v915 != 0 {
		v885 = v915
		v887 = v913
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v916 = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742688, 0, 8))) = base.I64_extend_i32_u(v913)
	v923 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616856), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742580, 0, 4))) = v923
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616860, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742584, 0, 4))) = v927
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616864, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742588, 0, 4))) = v931
	v934 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v934 == v916 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L107
L109:
	;
	base.Simd_p_fx195(m, v17)
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742712, 0, 4))) = v943
	v946 = int32(-8192)
	v949 = v916
	goto L112
L110:
	;
	goto L111
L111:
	;
	v990 = F___pthread_mutex_unlock(m, int32(27742924))
	mBase = m.M
	goto L115
L112:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v957 = int32(0)
	v958 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v946+int32(27717632), int32(0), 4)))))
	v962 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v946+int32(27717696), int32(0), 4)))))
	v966 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v946+int32(27717760), int32(0), 4)))))
	v970 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v946+int32(27717824), int32(0), 4)))))
	v974 = v970 + (v966 + (v962 + (v958 + v949)))
	v976 = v946 + int32(256)
	if v976 != 0 {
		v946 = v976
		v949 = v974
		goto L112
	} else {
		goto L114
	}
L113:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742720, 0, 8))) = base.I64_extend_i32_u(v974)
	goto L111
L114:
	;
	goto L113
L115:
	;
	v991 = int32(27744040)
	v994 = F___pthread_rwlock_trywrlock(m, v991)
	mBase = m.M
	if v994 != int32(10) {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	v1065 = int32(0)
	v1066 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v1069 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742488, 0, 8))) = v1066 + v1069&int64(8589934591)
	v1077 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742496, 0, 8))) = v1077
	v1082 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742504, 0, 8))) = v1082
	v1086 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744256, 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27742444, 0, 4))) = uint32(v1086)
	goto L143
L118:
	;
	goto L116
L119:
	;
	goto L118
L120:
	;
	v999 = int32(-100)
	goto L121
L121:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1001 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v1014 = F___pthread_rwlock_trywrlock(m, v991)
	mBase = m.M
	if v1014 != int32(10) {
		goto L119
	} else {
		goto L129
	}
L123:
	;
	goto L122
L124:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1004 != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v1005 = base.AtomicFence(m)
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1006 == int32(0) {
		goto L123
	} else {
		goto L126
	}
L126:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1009 != 0 {
		goto L123
	} else {
		goto L127
	}
L127:
	;
	v1010 = base.AtomicFence(m)
	v1012 = v999 + int32(2)
	if v1012 != 0 {
		v999 = v1012
		goto L121
	} else {
		goto L128
	}
L128:
	;
	goto L123
L129:
	;
	goto L130
L130:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1020 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L119
L132:
	;
	v1054 = F___pthread_rwlock_trywrlock(m, v991)
	mBase = m.M
	if v1054 == int32(10) {
		goto L130
	} else {
		goto L142
	}
L133:
	;
	goto L134
L134:
	;
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1030 = base.AtomicRmwCmpxchg32(m, v991, int32(4), v1026, v1026+int32(1))
	if v1026 != v1030 {
		goto L134
	} else {
		goto L136
	}
L135:
	;
	v1033 = v1020 | int32(-2147483648)
	v1035 = base.AtomicRmwCmpxchg32(m, v991, int32(0), v1020, v1033)
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v1037 = F___timedwait(m, v991, v1033)
	mBase = m.M
	goto L137
L136:
	;
	goto L135
L137:
	;
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1045 = base.AtomicRmwCmpxchg32(m, v991, int32(4), v1041, v1041-int32(1))
	if v1041 != v1045 {
		goto L137
	} else {
		goto L139
	}
L138:
	;
	if v1037 == int32(0) {
		goto L132
	} else {
		goto L140
	}
L139:
	;
	goto L138
L140:
	;
	if v1037 != int32(27) {
		goto L119
	} else {
		goto L141
	}
L141:
	;
	goto L132
L142:
	;
	goto L131
L143:
	;
	v1088 = int32(27744040)
	goto L147
L144:
	;
	v1126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742488, 0, 8)))
	v1128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742528, 0, 8))) = v1126 - v1128
	v1133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742504, 0, 8)))
	v1134 = v1126 - v1133
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27742440, 0, 4))) = uint32(v1134)
	m.G0 = v17 + int32(48)
	goto L3
L146:
	;
	goto L144
L147:
	;
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v1100 = int32(1)
	v1104 = v1099 & int32(2147483647)
	if v1104 != v1100 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v1111 != 0 {
		goto L156
	} else {
		goto L157
	}
L149:
	;
	v1107 = v1099 - v1100
	goto L151
L150:
	;
	v1107 = int32(0)
	goto L151
L151:
	;
	if v1104 != int32(2147483647) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v1111 = v1107
	goto L154
L153:
	;
	v1111 = int32(0)
	goto L154
L154:
	;
	v1113 = base.AtomicRmwCmpxchg32(m, v1088, int32(0), v1099, v1111)
	if v1113 != v1099 {
		goto L147
	} else {
		goto L155
	}
L155:
	;
	goto L148
L156:
	;
	goto L146
L157:
	;
	v1115 = int32(0)
	if base.B2i32(v1098 == v1115)&base.B2i32(v1115 <= v1099) != 0 {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	F___wasilibc_futex_wake_wasix(m, v1088, v1104)
	mBase = m.M
	goto L156
}

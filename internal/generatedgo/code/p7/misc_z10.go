package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z10ha_recoverP7st_hashP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v180 int32
	_ = v180
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v318 int64
	_ = v318
	var v323 int64
	_ = v323
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v344 int64
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v548 int32
	_ = v548
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v676 int32
	_ = v676
	var v681 int32
	_ = v681
	var v684 int64
	_ = v684
	var v689 int64
	_ = v689
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v793 int32
	_ = v793
	var v799 int32
	_ = v799
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v818 int32
	_ = v818
	v3 = int32(0)
	v29 = m.G0
	v31 = v29 - int32(352)
	m.G0 = v31
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395804, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v36 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v31 + int32(352)
	return v818
L2:
	;
	if v34 == int32(0) {
		v818 = v3
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458372, 0, 4)))
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27395614, 0, 1))))
	if base.Ui32(v47) <= base.Ui32(v49) {
		v818 = v3
		goto L1
	} else {
		goto L8
	}
L5:
	;
	F__Z15sql_print_errorPKcz(m, int32(8633799), int32(0))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v818 = int32(1)
	goto L1
L8:
	;
	if l0 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__Z21sql_print_informationPKcz(m, int32(8859556), int32(0))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v60 = F_my_malloc(m, int32(18350080), int32(0))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L17
	}
L12:
	;
	goto L11
L13:
	;
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v31+int32(80), v755)
	mBase = m.M
	v778 = m.ExcPending
	if v778 != 0 {
		goto L6
	} else {
		goto L137
	}
L14:
	;
	v520 = int32(0)
	v523 = v3
	v524 = v3
	v526 = v3
	v530 = v3
	goto L100
L15:
	;
	v505 = m.G1
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+int32(372))), 0, 4)))
	goto L98
L16:
	;
	v148 = base.B2i32(l0|v34 == int32(0))
	if l0|v34 == int32(0) {
		goto L14
	} else {
		goto L39
	}
L17:
	;
	if v60 != 0 {
		v134 = v60
		v145 = int32(131072)
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v67 = F_my_malloc(m, int32(9175040), int32(0))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v67 != 0 {
		v134 = v67
		v145 = int32(65536)
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v74 = F_my_malloc(m, int32(4587520), int32(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	if v74 != 0 {
		v134 = v74
		v145 = int32(32768)
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v81 = F_my_malloc(m, int32(2293760), int32(0))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	if v81 != 0 {
		v134 = v81
		v145 = int32(16384)
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v88 = F_my_malloc(m, int32(1146880), int32(0))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	if v88 != 0 {
		v134 = v88
		v145 = int32(8192)
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v95 = F_my_malloc(m, int32(573440), int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	if v95 != 0 {
		v134 = v95
		v145 = int32(4096)
		goto L16
	} else {
		goto L28
	}
L28:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v102 = F_my_malloc(m, int32(286720), int32(0))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	if v102 != 0 {
		v134 = v102
		v145 = int32(2048)
		goto L16
	} else {
		goto L30
	}
L30:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v109 = F_my_malloc(m, int32(143360), int32(0))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	if v109 != 0 {
		v134 = v109
		v145 = int32(1024)
		goto L16
	} else {
		goto L32
	}
L32:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v116 = F_my_malloc(m, int32(71680), int32(0))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L6
	} else {
		goto L33
	}
L33:
	;
	if v116 != 0 {
		v134 = v116
		v145 = int32(512)
		goto L16
	} else {
		goto L34
	}
L34:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v123 = F_my_malloc(m, int32(35840), int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	if v123 != 0 {
		v134 = v123
		v145 = int32(256)
		goto L16
	} else {
		goto L36
	}
L36:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412600, 0, 4)))
	v129 = F_my_malloc(m, int32(17920), int32(0))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	if v129 == int32(0) {
		goto L15
	} else {
		goto L38
	}
L38:
	;
	v134 = v129
	v145 = int32(128)
	goto L16
L39:
	;
	v152 = int32(0)
	v156 = v3
	v158 = v3
	v163 = v3
	goto L40
L40:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(int32(2))%32))), 27458080, 4)))
	if v180 == int32(0) {
		v446 = v152
		v450 = v156
		v452 = v158
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v749 = v478
	v752 = int32(0)
	v753 = v482
	v755 = v484
	goto L13
L42:
	;
	goto L41
L43:
	;
	v473 = v163 + int32(1)
	if v473 != int32(64) {
		v152 = v446
		v156 = v450
		v158 = v452
		v163 = v473
		goto L40
	} else {
		goto L97
	}
L44:
	;
	v192 = m.G0
	v194 = v192 - int32(16)
	m.G0 = v194
	v197 = F___pthread_mutex_lock(m, int32(27476036))
	mBase = m.M
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 32, 4))) = v198 + int32(1)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 4)))
	if v202&int32(8) != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(80)+v158<<(uint(int32(2))%32))), 0, 4))) = v215
	if v215 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(79))), 0, 1))) = uint8(v216)
	v219 = F___pthread_mutex_unlock(m, int32(27476036))
	mBase = m.M
	m.G0 = v194 + int32(16)
	goto L45
L47:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 12, 4)))
	if v205 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v215 = int32(0)
	v216 = base.B2i32(v202 == int32(8))
	goto L46
L50:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 28, 4))) = v206 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 4))) = v180
	goto L52
L51:
	;
	goto L52
L52:
	;
	v215 = v180
	v216 = int32(0)
	goto L46
L53:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 79, 1))))
	if v226 == int32(0) {
		v446 = v152
		v450 = v156
		v452 = v158
		goto L43
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+int32(36))), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 44, 4)))
	if v232 == int32(0) {
		v416 = v152
		v420 = v156
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v478 = v152
	v482 = v156
	v484 = v158
	goto L42
L57:
	;
	v446 = v416
	v450 = v420
	v452 = v158 + int32(1)
	goto L43
L58:
	;
	v237 = v152
	v241 = v156
	goto L59
L59:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 44, 4)))
	v264 = m.T0[v263].(func(*base.Module, int32, int32) int32)(m, v134, v145)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L6
	} else {
		goto L61
	}
L60:
	;
	v416 = v405 ^ int32(1) | v409
	v420 = v407
	goto L57
L61:
	;
	if v264 <= int32(0) {
		v416 = v237
		v420 = v241
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268<<(uint(int32(2))%32))), 27458080, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 68, 4))) = v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 4))) = v264
	F__Z21sql_print_informationPKcz(m, int32(8509585), v31-int32(-64))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L6
	} else {
		goto L63
	}
L63:
	;
	v282 = v134
	v284 = v264
	v286 = v241
	goto L65
L64:
	;
	goto L60
L65:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(4))), 0, 4)))
	if v310 != int32(20) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v397 = int32(0)
	v398 = base.B2i32(v264 < v145)
	if (v398|v237)&int32(1) == v397 {
		v237 = v397
		v241 = v390
		goto L59
	} else {
		goto L96
	}
L67:
	;
	v396 = v284 - int32(1)
	if v396 != 0 {
		v282 = v282 + int32(140)
		v284 = v396
		v286 = v390
		goto L65
	} else {
		goto L95
	}
L68:
	;
	if l1 != 0 {
		goto L78
	} else {
		goto L79
	}
L69:
	;
	F__Z16xid_cache_insertP5xid_t(m, v282)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L6
	} else {
		goto L74
	}
L70:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(8))), 0, 4)))
	if v315 != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(12))), 0, 8)))
	if v318 != int64(7235411361152596301) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(24))), 0, 8)))
	if v323 != int64(0) {
		goto L68
	} else {
		goto L73
	}
L73:
	;
	goto L69
L74:
	;
	v390 = v286 + int32(1)
	goto L67
L75:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 52, 4)))
	v387 = m.T0[v386].(func(*base.Module, int32) int32)(m, v282)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L6
	} else {
		goto L94
	}
L76:
	;
	F__Z15sql_print_errorPKcz(m, int32(8545430), int32(0))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L6
	} else {
		goto L93
	}
L77:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 48, 4)))
	v378 = m.T0[v377].(func(*base.Module, int32) int32)(m, v282)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L6
	} else {
		goto L92
	}
L78:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(20))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 344, 8))) = v323
	v338 = F_my_hash_search(m, l0, v31+int32(344), int32(8))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L6
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395804, 0, 4)))
	if v371 != int32(1) {
		goto L75
	} else {
		goto L91
	}
L81:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395804, 0, 4)))
	if v367 == int32(1) {
		goto L77
	} else {
		goto L90
	}
L82:
	;
	if v338 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 8, 4))) = v340 + int32(1)
	goto L81
L84:
	;
	goto L85
L85:
	;
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 344, 8)))
	v346 = F_alloc_root(m, l1, int32(40))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L6
	} else {
		goto L86
	}
L86:
	;
	if v346 == int32(0) {
		goto L76
	} else {
		goto L87
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 36, 4))) = v333
	v351 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 32, 4))) = v351
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 24, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 16, 4))) = int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 12, 1))) = uint8(v351)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 8, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 8))) = v344
	v362 = F_my_hash_insert(m, l0, v346)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L6
	} else {
		goto L88
	}
L88:
	;
	if v362 != 0 {
		goto L76
	} else {
		goto L89
	}
L89:
	;
	goto L81
L90:
	;
	v390 = v286
	goto L67
L91:
	;
	goto L77
L92:
	;
	v390 = v286
	goto L67
L93:
	;
	v405 = base.B2i32(v264 < v145)
	v407 = v286
	v409 = int32(1)
	goto L64
L94:
	;
	v390 = v286
	goto L67
L95:
	;
	goto L66
L96:
	;
	v405 = v398
	v407 = v390
	v409 = v237
	goto L64
L97:
	;
	v478 = v446
	v482 = v450
	v484 = v452
	goto L42
L98:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 2516, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(8960)
	F__Z15sql_print_errorPKcz(m, v511, v31)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L6
	} else {
		goto L99
	}
L99:
	;
	v818 = int32(1)
	goto L1
L100:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530<<(uint(int32(2))%32))), 27458080, 4)))
	if v548 == int32(0) {
		v717 = v520
		v720 = v523
		v721 = v524
		v723 = v526
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v749 = v717
	v752 = v720
	v753 = v721
	v755 = v723
	goto L13
L102:
	;
	v744 = v530 + int32(1)
	if v744 != int32(64) {
		v520 = v717
		v523 = v720
		v524 = v721
		v526 = v723
		v530 = v744
		goto L100
	} else {
		goto L136
	}
L103:
	;
	v560 = m.G0
	v562 = v560 - int32(16)
	m.G0 = v562
	v565 = F___pthread_mutex_lock(m, int32(27476036))
	mBase = m.M
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 32, 4))) = v566 + int32(1)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 24, 4)))
	if v570&int32(8) != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(80)+v526<<(uint(int32(2))%32))), 0, 4))) = v583
	if v583 != 0 {
		goto L113
	} else {
		goto L114
	}
L105:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(79))), 0, 1))) = uint8(v584)
	v587 = F___pthread_mutex_unlock(m, int32(27476036))
	mBase = m.M
	m.G0 = v562 + int32(16)
	goto L104
L106:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 12, 4)))
	if v573 != 0 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	v583 = int32(0)
	v584 = base.B2i32(v570 == int32(8))
	goto L105
L109:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 4))) = v574 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 12, 4))) = v548
	goto L111
L110:
	;
	goto L111
L111:
	;
	v583 = v548
	v584 = int32(0)
	goto L105
L112:
	;
	v601 = v520
	v604 = v523
	v605 = v524
	goto L118
L113:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583+int32(36))), 0, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 44, 4)))
	if v595 != 0 {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 79, 1))))
	if v598 != 0 {
		v749 = v520
		v752 = v523
		v753 = v524
		v755 = v526
		goto L13
	} else {
		goto L117
	}
L116:
	;
	v717 = v520
	v720 = v523
	v721 = v524
	v723 = v526 + int32(1)
	goto L102
L117:
	;
	v717 = v520
	v720 = v523
	v721 = v524
	v723 = v526
	goto L102
L118:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 44, 4)))
	v628 = m.T0[v627].(func(*base.Module, int32, int32) int32)(m, v134, v145)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L6
	} else {
		goto L120
	}
L119:
	;
	v717 = base.B2i32(v145 <= v628) | v601
	v720 = v698
	v721 = v699
	v723 = v526 + int32(1)
	goto L102
L120:
	;
	if v628 <= int32(0) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v717 = v601
	v720 = v604
	v721 = v605
	v723 = v526 + int32(1)
	goto L102
L122:
	;
	goto L123
L123:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634<<(uint(int32(2))%32))), 27458080, 4)))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 52, 4))) = v638
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4))) = v628
	F__Z21sql_print_informationPKcz(m, int32(8509585), v31+int32(48))
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L6
	} else {
		goto L124
	}
L124:
	;
	v648 = v134
	v650 = v628
	v651 = v604
	v652 = v605
	goto L125
L125:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648+int32(4))), 0, 4)))
	if v676 != int32(20) {
		goto L128
	} else {
		goto L129
	}
L126:
	;
	v704 = int32(0)
	if (base.B2i32(v628 < v145)|v601)&int32(1) == v704 {
		v601 = v704
		v604 = v698
		v605 = v699
		goto L118
	} else {
		goto L135
	}
L127:
	;
	v703 = v650 - int32(1)
	if v703 != 0 {
		v648 = v648 + int32(140)
		v650 = v703
		v651 = v698
		v652 = v699
		goto L125
	} else {
		goto L134
	}
L128:
	;
	F__Z16xid_cache_insertP5xid_t(m, v648)
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L6
	} else {
		goto L133
	}
L129:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648+int32(8))), 0, 4)))
	if v681 != 0 {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v684 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648+int32(12))), 0, 8)))
	if v684 != int64(7235411361152596301) {
		goto L128
	} else {
		goto L131
	}
L131:
	;
	v689 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648+int32(24))), 0, 8)))
	if v689 == int64(0) {
		goto L128
	} else {
		goto L132
	}
L132:
	;
	v698 = v651 + int32(1)
	v699 = v652
	goto L127
L133:
	;
	v698 = v651
	v699 = v652 + int32(1)
	goto L127
L134:
	;
	goto L126
L135:
	;
	goto L119
L136:
	;
	goto L101
L137:
	;
	F_my_free(m, v134)
	mBase = m.M
	v780 = m.ExcPending
	if v780 != 0 {
		goto L6
	} else {
		goto L138
	}
L138:
	;
	if v753 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = v753
	F__Z17sql_print_warningPKcz(m, int32(8473203), v31+int32(32))
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L6
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	if base.B2i32(v752 != int32(0))&v148 != 0 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	goto L141
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = v752
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27399936, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v793
	F__Z15sql_print_errorPKcz(m, int32(8832269), v31+int32(16))
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L6
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	if (base.B2i32(l0 == int32(0))|v749)&int32(1) != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v818 = int32(1)
	goto L1
L147:
	;
	v818 = v749 & int32(1)
	goto L1
L148:
	;
	goto L149
L149:
	;
	v807 = int32(0)
	F__Z21sql_print_informationPKcz(m, int32(8854251), v807)
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L6
	} else {
		goto L150
	}
L150:
	;
	v818 = v807
	goto L1
}
func F__Z10read_textsPKcS0_PPPS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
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
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v383 int32
	_ = v383
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v413 int32
	_ = v413
	v3 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(1136)
	m.G0 = v19
	v22 = v19 + int32(112)
	v26 = F_strmake(m, v22, l0, l0+int32(510)-l0)
	mBase = m.M
	if v26 == v22 {
	} else {
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-int32(1))), 0, 1))))
		if v30 == int32(0) {
		} else {
			if v30 == int32(47) {
			} else {
				v35 = int32(47)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))) = uint16(v35)
			}
		}
	}
	v42 = v19 + int32(112)
	F_my_load_path(m, v42, v42, int32(27398880))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return int32(0)
	} else {
		v57 = F_fn_format(m, v19+int32(624), int32(8457370), v19+int32(112), int32(8951523), int32(4))
		mBase = m.M
		v58 = m.ExcPending
		if v58 != 0 {
			return int32(0)
		} else {
			v61 = F_my_open(m, v57, int32(67108864), int32(0))
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return int32(0)
			} else {
				if int32(0) <= v61 {
					v94 = v61
					v99 = F_my_read(m, v94, v19+int32(80), int32(32), int32(4))
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						return int32(0)
					} else {
						if v99 != 0 {
							v106 = int32(8906609)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v19 + int32(624)
							F__Z15sql_print_errorPKcz(m, v106, v19+int32(48))
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								return int32(0)
							} else {
								v140 = v94
								v144 = F_my_close(m, v140, int32(16))
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									return int32(0)
								} else {
									v413 = int32(1)
									m.G0 = v19 + int32(1136)
									return v413
								}
							}
						} else {
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
							if v102 == int32(84082430) {
								v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 2))))
								v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 90, 2))))
								if base.Ui32(int32(3257)) <= base.Ui32(v115) {
									v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 94, 2))))
									if v118 == int32(4) {
										v150 = int32(1)
										v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412632, 0, 4)))
										v154 = v114 << (uint(int32(2)) % 32)
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 86, 4)))
										v157 = v114 << (uint(v150) % 32)
										if base.Ui32(v157) < base.Ui32(v155) {
											v159 = v155
										} else {
											v159 = v157
										}
										v164 = F_my_malloc(m, v154+v159+int32(20), int32(16))
										mBase = m.M
										v165 = m.ExcPending
										if v165 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v164
											if v164 == int32(0) {
												v402 = F_my_close(m, v94, int32(0))
												mBase = m.M
												v403 = m.ExcPending
												if v403 != 0 {
													return int32(0)
												} else {
													v413 = v150
													m.G0 = v19 + int32(1136)
													return v413
												}
											} else {
												v170 = v164 + int32(16)
												v171 = v170 + v154
												v175 = F_my_read(m, v94, v171, v157+int32(8), int32(20))
												mBase = m.M
												v176 = m.ExcPending
												if v176 != 0 {
													return int32(0)
												} else {
													if v175 != 0 {
														v402 = F_my_close(m, v94, int32(0))
														mBase = m.M
														v403 = m.ExcPending
														if v403 != 0 {
															return int32(0)
														} else {
															v413 = v150
															m.G0 = v19 + int32(1136)
															return v413
														}
													} else {
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v170
														v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 2))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457584, 0, 4))) = v180
														v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														v183 = int32(2)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4))) = v170 + v180<<(uint(v183)%32)
														v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2, 2))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457588, 0, 4))) = v188
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														v194 = v170 + (v180+v188)<<(uint(v183)%32)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 4))) = v194
														v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 2))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457592, 0, 4))) = v197
														v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4))) = v194 + v197<<(uint(v183)%32)
														v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 6, 2))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457596, 0, 4))) = v205
														if v114 == int32(0) {
														} else {
															v210 = v114 & int32(3)
															if base.Ui32(v114) < base.Ui32(int32(4)) {
																v286 = int32(0)
																v295 = v3
																v301 = v171 + int32(8)
																v308 = v286
																v310 = v301
																v311 = v295<<(uint(int32(2))%32) + v164 + int32(16)
																v313 = v210
																for {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v308 + v171
																	v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 2))))
																	v332 = v313 - int32(1)
																	if v332 != 0 {
																		v308 = v308 + v327
																		v310 = v310 + int32(2)
																		v311 = v311 + int32(4)
																		v313 = v332
																		continue
																	} else {
																		break
																	}
																	break
																}
															} else {
																v220 = int32(0)
																v226 = v220
																v233 = v114<<(uint(int32(2))%32) + int32(24)
																v235 = v3
																v237 = v3
																for {
																	v241 = v164 + v235
																	v242 = int32(16)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v242)), 0, 4))) = v226 + v171
																	v248 = v164 + v233
																	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 2))))
																	v250 = v226 + v249
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(20))), 0, 4))) = v171 + v250
																	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(2))), 0, 2))))
																	v258 = v250 + v257
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(24))), 0, 4))) = v171 + v258
																	v263 = int32(4)
																	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v263)), 0, 2))))
																	v266 = v258 + v265
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(28))), 0, 4))) = v171 + v266
																	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(6))), 0, 2))))
																	v272 = v266 + v271
																	v276 = v233 + int32(8)
																	v278 = v237 - v263
																	if v220-v114&int32(65532) != v278 {
																		v226 = v272
																		v233 = v276
																		v235 = v235 + v242
																		v237 = v278
																		continue
																	} else {
																		break
																	}
																	break
																}
																if v210 == int32(0) {
																} else {
																	v286 = v272
																	v295 = int32(0) - v278
																	v301 = v164 + v276
																	v308 = v286
																	v310 = v301
																	v311 = v295<<(uint(int32(2))%32) + v164 + int32(16)
																	v313 = v210
																	for {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v308 + v171
																		v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 2))))
																		v332 = v313 - int32(1)
																		if v332 != 0 {
																			v308 = v308 + v327
																			v310 = v310 + int32(2)
																			v311 = v311 + int32(4)
																			v313 = v332
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															}
														}
														v350 = F_my_read(m, v94, v171, v155, int32(20))
														mBase = m.M
														v351 = m.ExcPending
														if v351 != 0 {
															return int32(0)
														} else {
															if v350 != 0 {
																v402 = F_my_close(m, v94, int32(0))
																mBase = m.M
																v403 = m.ExcPending
																if v403 != 0 {
																	return int32(0)
																} else {
																	v413 = v150
																	m.G0 = v19 + int32(1136)
																	return v413
																}
															} else {
																v353 = F_my_close(m, v94, int32(16))
																mBase = m.M
																v354 = m.ExcPending
																if v354 != 0 {
																	return int32(0)
																} else {
																	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(3532))), 0, 4)))
																	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																	if v358 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																		F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																		mBase = m.M
																		v383 = m.ExcPending
																		if v383 != 0 {
																			return int32(0)
																		} else {
																			v413 = int32(1)
																			m.G0 = v19 + int32(1136)
																			return v413
																		}
																	} else {
																		v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457584, 0, 4)))
																		if base.Ui32(v363) < base.Ui32(int32(983)) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																			F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																			mBase = m.M
																			v383 = m.ExcPending
																			if v383 != 0 {
																				return int32(0)
																			} else {
																				v413 = int32(1)
																				m.G0 = v19 + int32(1136)
																				return v413
																			}
																		} else {
																			v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457588, 0, 4)))
																			if v367 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																				F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																				mBase = m.M
																				v383 = m.ExcPending
																				if v383 != 0 {
																					return int32(0)
																				} else {
																					v413 = int32(1)
																					m.G0 = v19 + int32(1136)
																					return v413
																				}
																			} else {
																				v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457592, 0, 4)))
																				if base.Ui32(v369) < base.Ui32(int32(160)) {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																					F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																					mBase = m.M
																					v383 = m.ExcPending
																					if v383 != 0 {
																						return int32(0)
																					} else {
																						v413 = int32(1)
																						m.G0 = v19 + int32(1136)
																						return v413
																					}
																				} else {
																					v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457596, 0, 4)))
																					if base.Ui32(int32(256)) < base.Ui32(v373) {
																						v413 = int32(0)
																						m.G0 = v19 + int32(1136)
																						return v413
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																						F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																						mBase = m.M
																						v383 = m.ExcPending
																						if v383 != 0 {
																							return int32(0)
																						} else {
																							v413 = int32(1)
																							m.G0 = v19 + int32(1136)
																							return v413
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
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(3257)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v114
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v19 + int32(624)
										F__Z15sql_print_errorPKcz(m, int32(8913293), v19+int32(16))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v140 = v94
											v144 = F_my_close(m, v140, int32(16))
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return int32(0)
											} else {
												v413 = int32(1)
												m.G0 = v19 + int32(1136)
												return v413
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(3257)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v114
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v19 + int32(624)
									F__Z15sql_print_errorPKcz(m, int32(8913293), v19+int32(16))
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										v140 = v94
										v144 = F_my_close(m, v140, int32(16))
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											v413 = int32(1)
											m.G0 = v19 + int32(1136)
											return v413
										}
									}
								}
							} else {
								v106 = int32(8797465)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v19 + int32(624)
								F__Z15sql_print_errorPKcz(m, v106, v19+int32(48))
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									return int32(0)
								} else {
									v140 = v94
									v144 = F_my_close(m, v140, int32(16))
									mBase = m.M
									v145 = m.ExcPending
									if v145 != 0 {
										return int32(0)
									} else {
										v413 = int32(1)
										m.G0 = v19 + int32(1136)
										return v413
									}
								}
							}
						}
					}
				} else {
					v71 = F_fn_format(m, v19+int32(624), int32(8457370), int32(27398880), int32(8951523), int32(4))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						v75 = F_my_open(m, v71, int32(67108864), int32(0))
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							if v75 < int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v19 + int32(624)
								F__Z15sql_print_errorPKcz(m, int32(8906642), v19)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									if v75 == int32(-1) {
										v413 = int32(1)
										m.G0 = v19 + int32(1136)
										return v413
									} else {
										v140 = v75
										v144 = F_my_close(m, v140, int32(16))
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											v413 = int32(1)
											m.G0 = v19 + int32(1136)
											return v413
										}
									}
								}
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
								if base.Ui32(v80) < base.Ui32(int32(3)) {
									v94 = v75
									v99 = F_my_read(m, v94, v19+int32(80), int32(32), int32(4))
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										if v99 != 0 {
											v106 = int32(8906609)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v19 + int32(624)
											F__Z15sql_print_errorPKcz(m, v106, v19+int32(48))
											mBase = m.M
											v113 = m.ExcPending
											if v113 != 0 {
												return int32(0)
											} else {
												v140 = v94
												v144 = F_my_close(m, v140, int32(16))
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													return int32(0)
												} else {
													v413 = int32(1)
													m.G0 = v19 + int32(1136)
													return v413
												}
											}
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
											if v102 == int32(84082430) {
												v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 2))))
												v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 90, 2))))
												if base.Ui32(int32(3257)) <= base.Ui32(v115) {
													v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 94, 2))))
													if v118 == int32(4) {
														v150 = int32(1)
														v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412632, 0, 4)))
														v154 = v114 << (uint(int32(2)) % 32)
														v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 86, 4)))
														v157 = v114 << (uint(v150) % 32)
														if base.Ui32(v157) < base.Ui32(v155) {
															v159 = v155
														} else {
															v159 = v157
														}
														v164 = F_my_malloc(m, v154+v159+int32(20), int32(16))
														mBase = m.M
														v165 = m.ExcPending
														if v165 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v164
															if v164 == int32(0) {
																v402 = F_my_close(m, v94, int32(0))
																mBase = m.M
																v403 = m.ExcPending
																if v403 != 0 {
																	return int32(0)
																} else {
																	v413 = v150
																	m.G0 = v19 + int32(1136)
																	return v413
																}
															} else {
																v170 = v164 + int32(16)
																v171 = v170 + v154
																v175 = F_my_read(m, v94, v171, v157+int32(8), int32(20))
																mBase = m.M
																v176 = m.ExcPending
																if v176 != 0 {
																	return int32(0)
																} else {
																	if v175 != 0 {
																		v402 = F_my_close(m, v94, int32(0))
																		mBase = m.M
																		v403 = m.ExcPending
																		if v403 != 0 {
																			return int32(0)
																		} else {
																			v413 = v150
																			m.G0 = v19 + int32(1136)
																			return v413
																		}
																	} else {
																		v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v170
																		v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 2))))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457584, 0, 4))) = v180
																		v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																		v183 = int32(2)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4))) = v170 + v180<<(uint(v183)%32)
																		v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2, 2))))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457588, 0, 4))) = v188
																		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																		v194 = v170 + (v180+v188)<<(uint(v183)%32)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 4))) = v194
																		v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 2))))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457592, 0, 4))) = v197
																		v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4))) = v194 + v197<<(uint(v183)%32)
																		v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 6, 2))))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457596, 0, 4))) = v205
																		if v114 == int32(0) {
																		} else {
																			v210 = v114 & int32(3)
																			if base.Ui32(v114) < base.Ui32(int32(4)) {
																				v286 = int32(0)
																				v295 = v3
																				v301 = v171 + int32(8)
																				v308 = v286
																				v310 = v301
																				v311 = v295<<(uint(int32(2))%32) + v164 + int32(16)
																				v313 = v210
																				for {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v308 + v171
																					v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 2))))
																					v332 = v313 - int32(1)
																					if v332 != 0 {
																						v308 = v308 + v327
																						v310 = v310 + int32(2)
																						v311 = v311 + int32(4)
																						v313 = v332
																						continue
																					} else {
																						break
																					}
																					break
																				}
																			} else {
																				v220 = int32(0)
																				v226 = v220
																				v233 = v114<<(uint(int32(2))%32) + int32(24)
																				v235 = v3
																				v237 = v3
																				for {
																					v241 = v164 + v235
																					v242 = int32(16)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v242)), 0, 4))) = v226 + v171
																					v248 = v164 + v233
																					v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 2))))
																					v250 = v226 + v249
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(20))), 0, 4))) = v171 + v250
																					v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(2))), 0, 2))))
																					v258 = v250 + v257
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(24))), 0, 4))) = v171 + v258
																					v263 = int32(4)
																					v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v263)), 0, 2))))
																					v266 = v258 + v265
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(28))), 0, 4))) = v171 + v266
																					v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(6))), 0, 2))))
																					v272 = v266 + v271
																					v276 = v233 + int32(8)
																					v278 = v237 - v263
																					if v220-v114&int32(65532) != v278 {
																						v226 = v272
																						v233 = v276
																						v235 = v235 + v242
																						v237 = v278
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				if v210 == int32(0) {
																				} else {
																					v286 = v272
																					v295 = int32(0) - v278
																					v301 = v164 + v276
																					v308 = v286
																					v310 = v301
																					v311 = v295<<(uint(int32(2))%32) + v164 + int32(16)
																					v313 = v210
																					for {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v308 + v171
																						v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 2))))
																						v332 = v313 - int32(1)
																						if v332 != 0 {
																							v308 = v308 + v327
																							v310 = v310 + int32(2)
																							v311 = v311 + int32(4)
																							v313 = v332
																							continue
																						} else {
																							break
																						}
																						break
																					}
																				}
																			}
																		}
																		v350 = F_my_read(m, v94, v171, v155, int32(20))
																		mBase = m.M
																		v351 = m.ExcPending
																		if v351 != 0 {
																			return int32(0)
																		} else {
																			if v350 != 0 {
																				v402 = F_my_close(m, v94, int32(0))
																				mBase = m.M
																				v403 = m.ExcPending
																				if v403 != 0 {
																					return int32(0)
																				} else {
																					v413 = v150
																					m.G0 = v19 + int32(1136)
																					return v413
																				}
																			} else {
																				v353 = F_my_close(m, v94, int32(16))
																				mBase = m.M
																				v354 = m.ExcPending
																				if v354 != 0 {
																					return int32(0)
																				} else {
																					v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(3532))), 0, 4)))
																					v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																					if v358 == int32(0) {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																						F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																						mBase = m.M
																						v383 = m.ExcPending
																						if v383 != 0 {
																							return int32(0)
																						} else {
																							v413 = int32(1)
																							m.G0 = v19 + int32(1136)
																							return v413
																						}
																					} else {
																						v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457584, 0, 4)))
																						if base.Ui32(v363) < base.Ui32(int32(983)) {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																							F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																							mBase = m.M
																							v383 = m.ExcPending
																							if v383 != 0 {
																								return int32(0)
																							} else {
																								v413 = int32(1)
																								m.G0 = v19 + int32(1136)
																								return v413
																							}
																						} else {
																							v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457588, 0, 4)))
																							if v367 != 0 {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																								F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																								mBase = m.M
																								v383 = m.ExcPending
																								if v383 != 0 {
																									return int32(0)
																								} else {
																									v413 = int32(1)
																									m.G0 = v19 + int32(1136)
																									return v413
																								}
																							} else {
																								v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457592, 0, 4)))
																								if base.Ui32(v369) < base.Ui32(int32(160)) {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																									F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																									mBase = m.M
																									v383 = m.ExcPending
																									if v383 != 0 {
																										return int32(0)
																									} else {
																										v413 = int32(1)
																										m.G0 = v19 + int32(1136)
																										return v413
																									}
																								} else {
																									v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457596, 0, 4)))
																									if base.Ui32(int32(256)) < base.Ui32(v373) {
																										v413 = int32(0)
																										m.G0 = v19 + int32(1136)
																										return v413
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																										F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																										mBase = m.M
																										v383 = m.ExcPending
																										if v383 != 0 {
																											return int32(0)
																										} else {
																											v413 = int32(1)
																											m.G0 = v19 + int32(1136)
																											return v413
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
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(3257)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v114
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v19 + int32(624)
														F__Z15sql_print_errorPKcz(m, int32(8913293), v19+int32(16))
														mBase = m.M
														v131 = m.ExcPending
														if v131 != 0 {
															return int32(0)
														} else {
															v140 = v94
															v144 = F_my_close(m, v140, int32(16))
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																return int32(0)
															} else {
																v413 = int32(1)
																m.G0 = v19 + int32(1136)
																return v413
															}
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(3257)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v114
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v19 + int32(624)
													F__Z15sql_print_errorPKcz(m, int32(8913293), v19+int32(16))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														return int32(0)
													} else {
														v140 = v94
														v144 = F_my_close(m, v140, int32(16))
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return int32(0)
														} else {
															v413 = int32(1)
															m.G0 = v19 + int32(1136)
															return v413
														}
													}
												}
											} else {
												v106 = int32(8797465)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v19 + int32(624)
												F__Z15sql_print_errorPKcz(m, v106, v19+int32(48))
												mBase = m.M
												v113 = m.ExcPending
												if v113 != 0 {
													return int32(0)
												} else {
													v140 = v94
													v144 = F_my_close(m, v140, int32(16))
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														return int32(0)
													} else {
														v413 = int32(1)
														m.G0 = v19 + int32(1136)
														return v413
													}
												}
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = int32(27398880)
									F__Z17sql_print_warningPKcz(m, int32(8516328), v19-int32(-64))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										F__Z17sql_print_warningPKcz(m, int32(8854542), int32(0))
										mBase = m.M
										v93 = m.ExcPending
										if v93 != 0 {
											return int32(0)
										} else {
											v94 = v75
											v99 = F_my_read(m, v94, v19+int32(80), int32(32), int32(4))
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												return int32(0)
											} else {
												if v99 != 0 {
													v106 = int32(8906609)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v19 + int32(624)
													F__Z15sql_print_errorPKcz(m, v106, v19+int32(48))
													mBase = m.M
													v113 = m.ExcPending
													if v113 != 0 {
														return int32(0)
													} else {
														v140 = v94
														v144 = F_my_close(m, v140, int32(16))
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return int32(0)
														} else {
															v413 = int32(1)
															m.G0 = v19 + int32(1136)
															return v413
														}
													}
												} else {
													v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
													if v102 == int32(84082430) {
														v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 2))))
														v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 90, 2))))
														if base.Ui32(int32(3257)) <= base.Ui32(v115) {
															v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 94, 2))))
															if v118 == int32(4) {
																v150 = int32(1)
																v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412632, 0, 4)))
																v154 = v114 << (uint(int32(2)) % 32)
																v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 86, 4)))
																v157 = v114 << (uint(v150) % 32)
																if base.Ui32(v157) < base.Ui32(v155) {
																	v159 = v155
																} else {
																	v159 = v157
																}
																v164 = F_my_malloc(m, v154+v159+int32(20), int32(16))
																mBase = m.M
																v165 = m.ExcPending
																if v165 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v164
																	if v164 == int32(0) {
																		v402 = F_my_close(m, v94, int32(0))
																		mBase = m.M
																		v403 = m.ExcPending
																		if v403 != 0 {
																			return int32(0)
																		} else {
																			v413 = v150
																			m.G0 = v19 + int32(1136)
																			return v413
																		}
																	} else {
																		v170 = v164 + int32(16)
																		v171 = v170 + v154
																		v175 = F_my_read(m, v94, v171, v157+int32(8), int32(20))
																		mBase = m.M
																		v176 = m.ExcPending
																		if v176 != 0 {
																			return int32(0)
																		} else {
																			if v175 != 0 {
																				v402 = F_my_close(m, v94, int32(0))
																				mBase = m.M
																				v403 = m.ExcPending
																				if v403 != 0 {
																					return int32(0)
																				} else {
																					v413 = v150
																					m.G0 = v19 + int32(1136)
																					return v413
																				}
																			} else {
																				v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v170
																				v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 2))))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457584, 0, 4))) = v180
																				v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																				v183 = int32(2)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4))) = v170 + v180<<(uint(v183)%32)
																				v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2, 2))))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457588, 0, 4))) = v188
																				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																				v194 = v170 + (v180+v188)<<(uint(v183)%32)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 4))) = v194
																				v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 2))))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457592, 0, 4))) = v197
																				v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4))) = v194 + v197<<(uint(v183)%32)
																				v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 6, 2))))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457596, 0, 4))) = v205
																				if v114 == int32(0) {
																				} else {
																					v210 = v114 & int32(3)
																					if base.Ui32(v114) < base.Ui32(int32(4)) {
																						v286 = int32(0)
																						v295 = v3
																						v301 = v171 + int32(8)
																						v308 = v286
																						v310 = v301
																						v311 = v295<<(uint(int32(2))%32) + v164 + int32(16)
																						v313 = v210
																						for {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v308 + v171
																							v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 2))))
																							v332 = v313 - int32(1)
																							if v332 != 0 {
																								v308 = v308 + v327
																								v310 = v310 + int32(2)
																								v311 = v311 + int32(4)
																								v313 = v332
																								continue
																							} else {
																								break
																							}
																							break
																						}
																					} else {
																						v220 = int32(0)
																						v226 = v220
																						v233 = v114<<(uint(int32(2))%32) + int32(24)
																						v235 = v3
																						v237 = v3
																						for {
																							v241 = v164 + v235
																							v242 = int32(16)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v242)), 0, 4))) = v226 + v171
																							v248 = v164 + v233
																							v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 2))))
																							v250 = v226 + v249
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(20))), 0, 4))) = v171 + v250
																							v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(2))), 0, 2))))
																							v258 = v250 + v257
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(24))), 0, 4))) = v171 + v258
																							v263 = int32(4)
																							v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+v263)), 0, 2))))
																							v266 = v258 + v265
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(28))), 0, 4))) = v171 + v266
																							v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(6))), 0, 2))))
																							v272 = v266 + v271
																							v276 = v233 + int32(8)
																							v278 = v237 - v263
																							if v220-v114&int32(65532) != v278 {
																								v226 = v272
																								v233 = v276
																								v235 = v235 + v242
																								v237 = v278
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						if v210 == int32(0) {
																						} else {
																							v286 = v272
																							v295 = int32(0) - v278
																							v301 = v164 + v276
																							v308 = v286
																							v310 = v301
																							v311 = v295<<(uint(int32(2))%32) + v164 + int32(16)
																							v313 = v210
																							for {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v308 + v171
																								v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 2))))
																								v332 = v313 - int32(1)
																								if v332 != 0 {
																									v308 = v308 + v327
																									v310 = v310 + int32(2)
																									v311 = v311 + int32(4)
																									v313 = v332
																									continue
																								} else {
																									break
																								}
																								break
																							}
																						}
																					}
																				}
																				v350 = F_my_read(m, v94, v171, v155, int32(20))
																				mBase = m.M
																				v351 = m.ExcPending
																				if v351 != 0 {
																					return int32(0)
																				} else {
																					if v350 != 0 {
																						v402 = F_my_close(m, v94, int32(0))
																						mBase = m.M
																						v403 = m.ExcPending
																						if v403 != 0 {
																							return int32(0)
																						} else {
																							v413 = v150
																							m.G0 = v19 + int32(1136)
																							return v413
																						}
																					} else {
																						v353 = F_my_close(m, v94, int32(16))
																						mBase = m.M
																						v354 = m.ExcPending
																						if v354 != 0 {
																							return int32(0)
																						} else {
																							v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(3532))), 0, 4)))
																							v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																							if v358 == int32(0) {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																								F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																								mBase = m.M
																								v383 = m.ExcPending
																								if v383 != 0 {
																									return int32(0)
																								} else {
																									v413 = int32(1)
																									m.G0 = v19 + int32(1136)
																									return v413
																								}
																							} else {
																								v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457584, 0, 4)))
																								if base.Ui32(v363) < base.Ui32(int32(983)) {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																									F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																									mBase = m.M
																									v383 = m.ExcPending
																									if v383 != 0 {
																										return int32(0)
																									} else {
																										v413 = int32(1)
																										m.G0 = v19 + int32(1136)
																										return v413
																									}
																								} else {
																									v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457588, 0, 4)))
																									if v367 != 0 {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																										F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																										mBase = m.M
																										v383 = m.ExcPending
																										if v383 != 0 {
																											return int32(0)
																										} else {
																											v413 = int32(1)
																											m.G0 = v19 + int32(1136)
																											return v413
																										}
																									} else {
																										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457592, 0, 4)))
																										if base.Ui32(v369) < base.Ui32(int32(160)) {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																											F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																											mBase = m.M
																											v383 = m.ExcPending
																											if v383 != 0 {
																												return int32(0)
																											} else {
																												v413 = int32(1)
																												m.G0 = v19 + int32(1136)
																												return v413
																											}
																										} else {
																											v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457596, 0, 4)))
																											if base.Ui32(int32(256)) < base.Ui32(v373) {
																												v413 = int32(0)
																												m.G0 = v19 + int32(1136)
																												return v413
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8457370)
																												F__Z15sql_print_errorPKcz(m, int32(8496154), v19+int32(32))
																												mBase = m.M
																												v383 = m.ExcPending
																												if v383 != 0 {
																													return int32(0)
																												} else {
																													v413 = int32(1)
																													m.G0 = v19 + int32(1136)
																													return v413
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
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(3257)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v114
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v19 + int32(624)
																F__Z15sql_print_errorPKcz(m, int32(8913293), v19+int32(16))
																mBase = m.M
																v131 = m.ExcPending
																if v131 != 0 {
																	return int32(0)
																} else {
																	v140 = v94
																	v144 = F_my_close(m, v140, int32(16))
																	mBase = m.M
																	v145 = m.ExcPending
																	if v145 != 0 {
																		return int32(0)
																	} else {
																		v413 = int32(1)
																		m.G0 = v19 + int32(1136)
																		return v413
																	}
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(3257)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v114
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v19 + int32(624)
															F__Z15sql_print_errorPKcz(m, int32(8913293), v19+int32(16))
															mBase = m.M
															v131 = m.ExcPending
															if v131 != 0 {
																return int32(0)
															} else {
																v140 = v94
																v144 = F_my_close(m, v140, int32(16))
																mBase = m.M
																v145 = m.ExcPending
																if v145 != 0 {
																	return int32(0)
																} else {
																	v413 = int32(1)
																	m.G0 = v19 + int32(1136)
																	return v413
																}
															}
														}
													} else {
														v106 = int32(8797465)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v19 + int32(624)
														F__Z15sql_print_errorPKcz(m, v106, v19+int32(48))
														mBase = m.M
														v113 = m.ExcPending
														if v113 != 0 {
															return int32(0)
														} else {
															v140 = v94
															v144 = F_my_close(m, v140, int32(16))
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																return int32(0)
															} else {
																v413 = int32(1)
																m.G0 = v19 + int32(1136)
																return v413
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
				}
			}
		}
	}
}

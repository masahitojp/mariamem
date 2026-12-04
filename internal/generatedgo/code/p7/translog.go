package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_translog_get_page(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v131 int64
	_ = v131
	var v133 int64
	_ = v133
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int64
	_ = v352
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v512 int32
	_ = v512
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v535 int64
	_ = v535
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559, v559__h uint64
	_, _ = v559, v559__h
	var v562 int32
	_ = v562
	var v563, v563__h uint64
	_, _ = v563, v563__h
	var v566 int32
	_ = v566
	var v567, v567__h uint64
	_, _ = v567, v567__h
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v590 int64
	_ = v590
	var v593 int64
	_ = v593
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v717 int32
	_ = v717
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v26 = base.I32_wrap_i64(int64(base.Ui64(v21) >> (uint(int64(32)) % 64)))
	v27 = int32(27395232)
	v28 = F___pthread_mutex_lock(m, v27)
	mBase = m.M
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395224, 0, 8)))
	v32 = F___pthread_mutex_unlock(m, v27)
	mBase = m.M
	if v30 == int64(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	m.G0 = v18 + int32(48)
	return v759
L5:
	;
	v551 = v116 + base.I32_wrap_i64(v21-v131)
	v553 = int32(8192) - v548
	if v553 != 0 {
		goto L143
	} else {
		goto L144
	}
L6:
	;
	v545 = l1
	v548 = int32(0)
	goto L5
L7:
	;
	v394 = int32(19004664)
	v397 = F___pthread_rwlock_tryrdlock(m, v394)
	mBase = m.M
	if v397 != int32(10) {
		goto L90
	} else {
		goto L91
	}
L8:
	;
	if v21 < v30 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	goto L10
L10:
	;
	v51 = int32(27395174)
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v56 = v52*int32(1048800) + int32(20053408)
	v57 = F___pthread_mutex_lock(m, v56)
	mBase = m.M
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v59 != v52 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v378 = F___pthread_mutex_unlock(m, v375+int32(1048704))
	mBase = m.M
	goto L7
L12:
	;
	v64 = v56
	goto L15
L13:
	;
	goto L14
L14:
	;
	v102 = int32(27395232)
	v103 = F___pthread_mutex_lock(m, v102)
	mBase = m.M
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395224, 0, 8)))
	v107 = F___pthread_mutex_unlock(m, v102)
	mBase = m.M
	if v105 <= v21 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v76 = F___pthread_mutex_unlock(m, v64)
	mBase = m.M
	v77 = int32(27395174)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v82 = v78*int32(1048800) + int32(20053408)
	v83 = F___pthread_mutex_lock(m, v82)
	mBase = m.M
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v78 != v85 {
		v64 = v82
		goto L15
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	goto L16
L18:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v116 = v110
	v117 = v112
	goto L21
L19:
	;
	goto L20
L20:
	;
	goto L11
L21:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048632, 4)))
	if v128 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v363 = (v117 + int32(1)) & int32(7)
	v365 = v363 * int32(1048800)
	v368 = F___pthread_mutex_lock(m, v365+int32(20053408))
	mBase = m.M
	v371 = F___pthread_mutex_unlock(m, v116+int32(1048704))
	mBase = m.M
	v116 = v365 + int32(19004704)
	v117 = v363
	goto L21
L24:
	;
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048592, 8)))
	if v21 < v131 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048600, 8)))
	if v133 == int64(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v136 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048624, 4))))
	v138 = v131 + v136
	goto L28
L27:
	;
	v138 = v133
	goto L28
L28:
	;
	if v138 <= v21 {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048628, 4)))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048733, 1))))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048688, 4)))
	if v142 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v348 = F___pthread_mutex_unlock(m, v116+int32(1048704))
	mBase = m.M
	v349 = int32(27395232)
	v350 = F___pthread_mutex_lock(m, v349)
	mBase = m.M
	v352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395224, 0, 8)))
	v354 = F___pthread_mutex_unlock(m, v349)
	mBase = m.M
	if v352 == int64(0) {
		goto L7
	} else {
		goto L87
	}
L31:
	;
	goto L34
L32:
	;
	goto L33
L33:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048632, 4)))
	if v128 != v182 {
		goto L30
	} else {
		goto L39
	}
L34:
	;
	v163 = F___pthread_cond_timedwait(m, v116+int32(1048636), v116+int32(1048704), int32(0))
	mBase = m.M
	goto L36
L35:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048592, 8)))
	if v131 != v165 {
		goto L30
	} else {
		goto L38
	}
L36:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048688, 4)))
	if v164 != 0 {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	goto L33
L39:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048733, 1))))
	if v184 != v141&int32(255) {
		goto L30
	} else {
		goto L40
	}
L40:
	;
	if v140 == int32(0) {
		goto L6
	} else {
		goto L41
	}
L41:
	;
	if v131 != v21 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	v191 = int32(19004664)
	v194 = F___pthread_rwlock_tryrdlock(m, v191)
	mBase = m.M
	if v194 != int32(10) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004656, 0, 4)))
	v265 = v264 - v26
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004632, 0, 4)))
	if base.Ui32(v265) < base.Ui32(v267) {
		goto L68
	} else {
		goto L69
	}
L44:
	;
	goto L43
L45:
	;
	v199 = int32(-100)
	goto L46
L46:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v201 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v214 = F___pthread_rwlock_tryrdlock(m, v191)
	mBase = m.M
	if v214 != int32(10) {
		goto L44
	} else {
		goto L54
	}
L48:
	;
	goto L47
L49:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v204 != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v205 = base.AtomicFence(m)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v206 == int32(0) {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v209 != 0 {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	v210 = base.AtomicFence(m)
	v212 = v199 + int32(2)
	if v212 != 0 {
		v199 = v212
		goto L46
	} else {
		goto L53
	}
L53:
	;
	goto L48
L54:
	;
	goto L55
L55:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v221 = int32(2147483647)
	if v220&v221 != v221 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L44
L57:
	;
	v256 = F___pthread_rwlock_tryrdlock(m, v191)
	mBase = m.M
	if v256 == int32(10) {
		goto L55
	} else {
		goto L67
	}
L58:
	;
	goto L59
L59:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v232 = base.AtomicRmwCmpxchg32(m, v191, int32(4), v228, v228+int32(1))
	if v228 != v232 {
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v234 = int32(-1)
	v236 = base.AtomicRmwCmpxchg32(m, v191, int32(0), v220, v234)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v239 = F___timedwait(m, v191, v234)
	mBase = m.M
	goto L62
L61:
	;
	goto L60
L62:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v247 = base.AtomicRmwCmpxchg32(m, v191, int32(4), v243, v243-int32(1))
	if v243 != v247 {
		goto L62
	} else {
		goto L64
	}
L63:
	;
	if v239 == int32(0) {
		goto L57
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	if v239 != int32(27) {
		goto L44
	} else {
		goto L66
	}
L66:
	;
	goto L57
L67:
	;
	goto L56
L68:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v265<<(uint(int32(2))%32))), 0, 4)))
	v275 = v274
	goto L70
L69:
	;
	v275 = int32(0)
	goto L70
L70:
	;
	v276 = int32(19004664)
	goto L72
L71:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v319 = int32(0)
	v321 = F_pagecache_read(m, v310, v275+int32(4), int64(base.Ui64(v21)>>(uint(int64(13))%64))&int64(524287), int32(3), l1, int32(1), v319, v319)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L84
	} else {
		goto L85
	}
L72:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v288 = int32(1)
	v292 = v287 & int32(2147483647)
	if v292 != v288 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v299 != 0 {
		goto L81
	} else {
		goto L82
	}
L74:
	;
	v295 = v287 - v288
	goto L76
L75:
	;
	v295 = int32(0)
	goto L76
L76:
	;
	if v292 != int32(2147483647) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v299 = v295
	goto L79
L78:
	;
	v299 = int32(0)
	goto L79
L79:
	;
	v301 = base.AtomicRmwCmpxchg32(m, v276, int32(0), v287, v299)
	if v301 != v287 {
		goto L72
	} else {
		goto L80
	}
L80:
	;
	goto L73
L81:
	;
	goto L71
L82:
	;
	v303 = int32(0)
	if base.B2i32(v286 == v303)&base.B2i32(v303 <= v287) != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	F___wasilibc_futex_wake_wasix(m, v276, v292)
	mBase = m.M
	goto L81
L84:
	;
	return int32(0)
L85:
	;
	if v321 != 0 {
		v545 = v321
		v548 = v140
		goto L5
	} else {
		goto L86
	}
L86:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v330 = F___pthread_mutex_unlock(m, v327+int32(1048704))
	mBase = m.M
	v759 = int32(0)
	goto L4
L87:
	;
	if v352 <= v21 {
		goto L10
	} else {
		goto L88
	}
L88:
	;
	goto L7
L89:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004656, 0, 4)))
	v467 = v466 - v26
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004632, 0, 4)))
	if base.Ui32(v467) < base.Ui32(v469) {
		goto L114
	} else {
		goto L115
	}
L90:
	;
	goto L89
L91:
	;
	v402 = int32(-100)
	goto L92
L92:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v404 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v417 = F___pthread_rwlock_tryrdlock(m, v394)
	mBase = m.M
	if v417 != int32(10) {
		goto L90
	} else {
		goto L100
	}
L94:
	;
	goto L93
L95:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v407 != 0 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v408 = base.AtomicFence(m)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v409 == int32(0) {
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v412 != 0 {
		goto L94
	} else {
		goto L98
	}
L98:
	;
	v413 = base.AtomicFence(m)
	v415 = v402 + int32(2)
	if v415 != 0 {
		v402 = v415
		goto L92
	} else {
		goto L99
	}
L99:
	;
	goto L94
L100:
	;
	goto L101
L101:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v424 = int32(2147483647)
	if v423&v424 != v424 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	goto L90
L103:
	;
	v459 = F___pthread_rwlock_tryrdlock(m, v394)
	mBase = m.M
	if v459 == int32(10) {
		goto L101
	} else {
		goto L113
	}
L104:
	;
	goto L105
L105:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v435 = base.AtomicRmwCmpxchg32(m, v394, int32(4), v431, v431+int32(1))
	if v431 != v435 {
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v437 = int32(-1)
	v439 = base.AtomicRmwCmpxchg32(m, v394, int32(0), v423, v437)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v442 = F___timedwait(m, v394, v437)
	mBase = m.M
	goto L108
L107:
	;
	goto L106
L108:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v450 = base.AtomicRmwCmpxchg32(m, v394, int32(4), v446, v446-int32(1))
	if v446 != v450 {
		goto L108
	} else {
		goto L110
	}
L109:
	;
	if v442 == int32(0) {
		goto L103
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	if v442 != int32(27) {
		goto L90
	} else {
		goto L112
	}
L112:
	;
	goto L103
L113:
	;
	goto L102
L114:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v467<<(uint(int32(2))%32))), 0, 4)))
	v477 = v476
	goto L116
L115:
	;
	v477 = int32(0)
	goto L116
L116:
	;
	v478 = int32(19004664)
	goto L118
L117:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	if l2 != 0 {
		goto L130
	} else {
		goto L131
	}
L118:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v490 = int32(1)
	v494 = v489 & int32(2147483647)
	if v494 != v490 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v501 != 0 {
		goto L127
	} else {
		goto L128
	}
L120:
	;
	v497 = v489 - v490
	goto L122
L121:
	;
	v497 = int32(0)
	goto L122
L122:
	;
	if v494 != int32(2147483647) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v501 = v497
	goto L125
L124:
	;
	v501 = int32(0)
	goto L125
L125:
	;
	v503 = base.AtomicRmwCmpxchg32(m, v478, int32(0), v489, v501)
	if v503 != v489 {
		goto L118
	} else {
		goto L126
	}
L126:
	;
	goto L119
L127:
	;
	goto L117
L128:
	;
	v505 = int32(0)
	if base.B2i32(v488 == v505)&base.B2i32(v505 <= v489) != 0 {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	F___wasilibc_futex_wake_wasix(m, v478, v494)
	mBase = m.M
	goto L127
L130:
	;
	v521 = int32(0)
	goto L132
L131:
	;
	v521 = l1
	goto L132
L132:
	;
	if l2 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v525 = int32(3)
	goto L135
L134:
	;
	v525 = int32(0)
	goto L135
L135:
	;
	v526 = F_pagecache_read(m, v512, v477+int32(4), int64(base.Ui64(v21)>>(uint(int64(13))%64))&int64(524287), int32(3), v521, int32(1), v525, l2)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L84
	} else {
		goto L136
	}
L136:
	;
	if l2 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 44, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v542)
	v759 = v526
	goto L4
L138:
	;
	if v526 != 0 {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v530 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v535 = int64(0)
	F_pagecache_unlock_by_link(m, v532, v530, int32(5), int32(3), v535, v535, int32(0))
	mBase = m.M
	goto L142
L141:
	;
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L137
L143:
	;
	base.MemoryCopy(m, v545+v548, v551+v548, v553)
	goto L145
L144:
	;
	goto L145
L145:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1048632, 4)))
	v558 = int32(32)
	v562 = int32(0)
	v566 = int32(16)
	base.Simd_p_fx928(m, v557, v18)
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v18
	if v116 != v571 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v631 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 6, 1))))
	if v631&int32(2) == int32(0) {
		goto L160
	} else {
		goto L161
	}
L147:
	;
	v583 = F___pthread_mutex_unlock(m, v116+int32(1048704))
	mBase = m.M
	v584 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 1))) = uint8(v584)
	v590 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 2))))
	v593 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545+int32(2))), 0, 1))))
	if int64(base.Ui64(v21)>>(uint(int64(13))%64))&int64(524287) != v590|v593<<(uint(int64(16))%64) {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395160, 0, 4)))
	if base.Ui32(v575) < base.Ui32(v551) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	if base.Ui32(v575) < base.Ui32(v551-int32(-8192)) {
		goto L146
	} else {
		goto L150
	}
L150:
	;
	goto L147
L151:
	;
	v759 = int32(0)
	goto L4
L152:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 3, 2))))
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545+int32(5))), 0, 1))))
	if v598 != v599|v602<<(uint(int32(16))%32) {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v607 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 6, 1))))
	if v607&int32(1) != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607<<(uint(int32(2))%32))), 27395552, 4)))
	v617 = F_crc32_z(m, int32(0), v545+v613, int32(8192)-v613)
	mBase = m.M
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 7, 4)))
	if v617 != v618 {
		goto L151
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	if v607&int32(2) == int32(0) {
		v759 = v545
		goto L4
	} else {
		goto L158
	}
L157:
	;
	goto L156
L158:
	;
	v625 = F_translog_check_sector_protection(m, v545, v18)
	mBase = m.M
	if v625 == int32(0) {
		v759 = v545
		goto L4
	} else {
		goto L159
	}
L159:
	;
	goto L151
L160:
	;
	v638 = F___pthread_mutex_unlock(m, v116+int32(1048704))
	mBase = m.M
	v759 = v545
	goto L4
L161:
	;
	goto L162
L162:
	;
	v640 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19004112, 0, 2))))
	v642 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27395172, 0, 2))))
	v645 = F___pthread_mutex_unlock(m, v116+int32(1048704))
	mBase = m.M
	v647 = v642 - int32(1)
	v649 = int32(base.Ui32(v647) >> (uint(int32(9)) % 32))
	if v649 == int32(0) {
		v759 = v545
		goto L4
	} else {
		goto L163
	}
L163:
	;
	v653 = v649 & int32(3)
	if base.Ui32(int32(2048)) <= base.Ui32(v647) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v661 = int32(0)
	v665 = v661
	v673 = v640 - int32(15)
	v675 = v661
	goto L167
L165:
	;
	v717 = int32(1)
	goto L166
L166:
	;
	v738 = v545 + v717<<(uint(int32(9))%32)
	v739 = v717 + v640 + v545 - int32(16)
	v741 = v653
	goto L171
L167:
	;
	v678 = v545 + v675
	v681 = v545 + v673
	v682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(512))), 0, 1))) = uint8(v682)
	v688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681+int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(1024))), 0, 1))) = uint8(v688)
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681+int32(2))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(1536))), 0, 1))) = uint8(v694)
	v696 = int32(2048)
	v700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681+int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v696)), 0, 1))) = uint8(v700)
	v702 = int32(4)
	v707 = v665 + v702
	if v649&int32(8388604) != v707 {
		v665 = v707
		v673 = v673 + v702
		v675 = v675 + v696
		goto L167
	} else {
		goto L169
	}
L168:
	;
	if v653 == int32(0) {
		v759 = v545
		goto L4
	} else {
		goto L170
	}
L169:
	;
	goto L168
L170:
	;
	v717 = v665 + int32(5)
	goto L166
L171:
	;
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))) = uint8(v750)
	v754 = int32(1)
	v757 = v741 - v754
	if v757 != 0 {
		v738 = v738 + int32(512)
		v739 = v739 + v754
		v741 = v757
		goto L171
	} else {
		goto L173
	}
L172:
	;
	v759 = v545
	goto L4
L173:
	;
	goto L172
}
func F_translog_relative_LSN_encode(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v178 int64
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v210 int64
	_ = v210
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	v15 = m.G0
	v17 = v15 - int32(16)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = v18 + v19<<(uint(int32(3))%32)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v26 = l2 * int32(7)
	if base.Ui32(v24) < base.Ui32(v26) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v138 = l3 + int32(18)
	if int32(0) < l2 {
		goto L22
	} else {
		goto L23
	}
L2:
	;
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v24 - v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v23 + v26
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v117 = v115 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v130 = v23
	v131 = v119 + v117<<(uint(int32(3))%32)
	goto L1
L5:
	;
	base.MemoryCopy(m, v17+int32(2), v23, v24)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v32 = v22 + int32(12)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if base.Ui32(v26) <= base.Ui32(v33+v24) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v130 = v17 + int32(2)
	v131 = v105 + v63<<(uint(int32(3))%32)
	goto L1
L9:
	;
	v82 = v33
	v83 = v24
	v85 = v32
	v86 = v22
	v92 = v22 + int32(8)
	goto L11
L10:
	;
	v42 = v33
	v43 = v24
	v45 = v32
	goto L12
L11:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = v26 - v83
	if v94 != 0 {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v53 = v45 - int32(4)
	if v42 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v82 = v69
	v83 = v65
	v85 = v68
	v86 = v72 + v63<<(uint(int32(3))%32)
	v92 = v68 - int32(4)
	goto L11
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	base.MemoryCopy(m, v17+int32(2)+v43, v57, v42)
	goto L16
L15:
	;
	goto L16
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = int64(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v63 = v61 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v63
	v65 = v42 + v43
	if base.Ui32(v26) <= base.Ui32(v65) {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v68 = v45 + int32(8)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if base.Ui32(v69+v65) < base.Ui32(v26) {
		v42 = v69
		v43 = v65
		v45 = v68
		goto L12
	} else {
		goto L18
	}
L18:
	;
	goto L13
L19:
	;
	base.MemoryCopy(m, v17+int32(2)+v83, v93, v94)
	goto L21
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v82 - v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v94 + v93
	v130 = v17 + int32(2)
	v131 = v86
	goto L1
L22:
	;
	v148 = v138
	v149 = v130 + v26 - int32(7)
	goto L25
L23:
	;
	v258 = v138
	goto L24
L24:
	;
	v268 = v138 - v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v268
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v271 = v26 - v268
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v270 - v271
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v274 - v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v258
	return
L25:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(3))), 0, 4)))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(2))), 0, 1))))
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 2))))
	v178 = l1 - (base.I64_extend_i32_u(v160) | (base.I64_extend_i32_u(v164)&int64(255)<<(uint(int64(48))%64) | base.I64_extend_i32_u(v170)&int64(65535)<<(uint(int64(32))%64)))
	if base.Ui64(v178) <= base.Ui64(int64(16383)) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v258 = v249
	goto L24
L27:
	;
	v252 = v149 - int32(7)
	if base.Ui32(v130) <= base.Ui32(v252) {
		v148 = v249
		v149 = v252
		goto L25
	} else {
		goto L40
	}
L28:
	;
	v182 = v148 - int32(2)
	v183 = base.I32_wrap_i64(v178)
	v184 = int32(8)
	v190 = v183<<(uint(v184)%32) | int32(base.Ui32(v183&int32(65280))>>(uint(v184)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 2))) = uint16(v190)
	v249 = v182
	goto L27
L29:
	;
	goto L30
L30:
	;
	if base.Ui64(v178) <= base.Ui64(int64(4194303)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(2))), 0, 2))) = uint16(v178)
	v198 = v148 - int32(3)
	v203 = int32(base.Ui32(base.I32_wrap_i64(v178))>>(uint(int32(16))%32)) | int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v203)
	v249 = v198
	goto L27
L32:
	;
	goto L33
L33:
	;
	if base.Ui64(v178) <= base.Ui64(int64(1073741823)) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v210 = int64(base.Ui64(v178) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(1))), 0, 1))) = uint8(v210)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(3))), 0, 2))) = uint16(v178)
	v216 = v148 - int32(4)
	v221 = int32(base.Ui32(base.I32_wrap_i64(v178))>>(uint(int32(24))%32)) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v221)
	v249 = v216
	goto L27
L35:
	;
	goto L36
L36:
	;
	if base.Ui64(v178) <= base.Ui64(int64(274877906943)) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(4))), 0, 4))) = uint32(v178)
	v229 = v148 - int32(5)
	v234 = base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(int64(32))%64))) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v234)
	v249 = v229
	goto L27
L38:
	;
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(4))), 0, 4))) = v160
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(5))), 0, 1))) = uint8(v164)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(7))), 0, 2))) = uint16(v170)
	v246 = v148 - int32(9)
	v247 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))) = uint16(v247)
	v249 = v246
	goto L27
L40:
	;
	goto L26
}
func F_translog_soft_sync_start(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395608, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395612, 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = int32(19004664)
	v12 = F___pthread_rwlock_tryrdlock(m, v9)
	mBase = m.M
	if v12 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v119 = v6
	goto L3
L3:
	;
	if v4 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L4:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v83 = int32(19004664)
	goto L30
L5:
	;
	goto L4
L6:
	;
	v17 = int32(-100)
	goto L7
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v19 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v32 = F___pthread_rwlock_tryrdlock(m, v9)
	mBase = m.M
	if v32 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v22 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v23 = base.AtomicFence(m)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v24 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v27 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v28 = base.AtomicFence(m)
	v30 = v17 + int32(2)
	if v30 != 0 {
		v17 = v30
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v39 = int32(2147483647)
	if v38&v39 != v39 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v74 = F___pthread_rwlock_tryrdlock(m, v9)
	mBase = m.M
	if v74 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v50 = base.AtomicRmwCmpxchg32(m, v9, int32(4), v46, v46+int32(1))
	if v46 != v50 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v52 = int32(-1)
	v54 = base.AtomicRmwCmpxchg32(m, v9, int32(0), v38, v52)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v57 = F___timedwait(m, v9, v52)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v65 = base.AtomicRmwCmpxchg32(m, v9, int32(4), v61, v61-int32(1))
	if v61 != v65 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v57 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v57 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395612, 0, 4))) = v117
	v119 = v117
	goto L3
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v95 = int32(1)
	v99 = v94 & int32(2147483647)
	if v99 != v95 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v106 != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	v102 = v94 - v95
	goto L34
L33:
	;
	v102 = int32(0)
	goto L34
L34:
	;
	if v99 != int32(2147483647) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v106 = v102
	goto L37
L36:
	;
	v106 = int32(0)
	goto L37
L37:
	;
	v108 = base.AtomicRmwCmpxchg32(m, v83, int32(0), v94, v106)
	if v108 != v94 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	goto L31
L39:
	;
	goto L29
L40:
	;
	v110 = int32(0)
	if base.B2i32(v93 == v110)&base.B2i32(v110 <= v94) != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	F___wasilibc_futex_wake_wasix(m, v83, v99)
	mBase = m.M
	goto L39
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395608, 0, 4))) = v119
	goto L44
L43:
	;
	goto L44
L44:
	;
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395616, 0, 1))) = uint8(v125)
	v127 = int32(18545220)
	v130 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 4, 2))) = uint16(v130)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 24, 4))) = v125
	v137 = F_pthread_mutex_init(m, v132, v125)
	mBase = m.M
	if v137 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	return
L46:
	;
	if v145 != 0 {
		goto L45
	} else {
		goto L50
	}
L47:
	;
	v145 = int32(1)
	goto L49
L48:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 12, 4)))
	v139 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 48, 4))) = v139
	v141 = F_pthread_cond_init(m, v138)
	mBase = m.M
	v145 = base.B2i32(v141 != v139)
	goto L49
L49:
	;
	goto L46
L50:
	;
	v147 = int32(0)
	v150 = F___wrap_pthread_create(m, int32(18545220), v147, int32(1225), v147)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	return
L52:
	;
	if v150 == int32(0) {
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v155 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545224, 0, 1))) = uint8(v155)
	goto L45
}
func F_translog_sync_files(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v28 int64
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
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
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int64
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v204 int64
	_ = v204
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395600, 0, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = m.G0
	v14 = int32(16)
	v15 = v13 - v14
	m.G0 = v15
	v18 = F___clock_gettime(m, int32(1), v15)
	mBase = m.M
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	v20 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))))
	m.G0 = v15 + v14
	goto L4
L2:
	;
	goto L3
L3:
	;
	if base.Ui32(l0) <= base.Ui32(l1) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v28 = base.I64_div_u_s(v20+v19*int64(1000000000), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395584, 0, 8))) = v28
	goto L3
L5:
	;
	v33 = l0
	v37 = int32(0) - l0
	goto L8
L6:
	;
	goto L7
L7:
	;
	if l2 != 0 {
		goto L63
	} else {
		goto L64
	}
L8:
	;
	v39 = int32(19004664)
	v42 = F___pthread_rwlock_tryrdlock(m, v39)
	mBase = m.M
	if v42 != int32(10) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L7
L10:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004656, 0, 4)))
	v113 = v37 + v112
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004632, 0, 4)))
	if base.Ui32(v113) < base.Ui32(v115) {
		goto L35
	} else {
		goto L36
	}
L11:
	;
	goto L10
L12:
	;
	v47 = int32(-100)
	goto L13
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v49 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v62 = F___pthread_rwlock_tryrdlock(m, v39)
	mBase = m.M
	if v62 != int32(10) {
		goto L11
	} else {
		goto L21
	}
L15:
	;
	goto L14
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v52 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v53 = base.AtomicFence(m)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v54 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v57 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v58 = base.AtomicFence(m)
	v60 = v47 + int32(2)
	if v60 != 0 {
		v47 = v60
		goto L13
	} else {
		goto L20
	}
L20:
	;
	goto L15
L21:
	;
	goto L22
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v69 = int32(2147483647)
	if v68&v69 != v69 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L11
L24:
	;
	v104 = F___pthread_rwlock_tryrdlock(m, v39)
	mBase = m.M
	if v104 == int32(10) {
		goto L22
	} else {
		goto L34
	}
L25:
	;
	goto L26
L26:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v80 = base.AtomicRmwCmpxchg32(m, v39, int32(4), v76, v76+int32(1))
	if v76 != v80 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v82 = int32(-1)
	v84 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v68, v82)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v87 = F___timedwait(m, v39, v82)
	mBase = m.M
	goto L29
L28:
	;
	goto L27
L29:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v95 = base.AtomicRmwCmpxchg32(m, v39, int32(4), v91, v91-int32(1))
	if v91 != v95 {
		goto L29
	} else {
		goto L31
	}
L30:
	;
	if v87 == int32(0) {
		goto L24
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	if v87 != int32(27) {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	goto L24
L34:
	;
	goto L23
L35:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v113<<(uint(int32(2))%32))), 0, 4)))
	v123 = v122
	goto L37
L36:
	;
	v123 = int32(0)
	goto L37
L37:
	;
	v124 = int32(19004664)
	goto L39
L38:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 45, 1))))
	if v157 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L39:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v136 = int32(1)
	v140 = v135 & int32(2147483647)
	if v140 != v136 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v147 != 0 {
		goto L48
	} else {
		goto L49
	}
L41:
	;
	v143 = v135 - v136
	goto L43
L42:
	;
	v143 = int32(0)
	goto L43
L43:
	;
	if v140 != int32(2147483647) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v147 = v143
	goto L46
L45:
	;
	v147 = int32(0)
	goto L46
L46:
	;
	v149 = base.AtomicRmwCmpxchg32(m, v124, int32(0), v135, v147)
	if v149 != v135 {
		goto L39
	} else {
		goto L47
	}
L47:
	;
	goto L40
L48:
	;
	goto L38
L49:
	;
	v151 = int32(0)
	if base.B2i32(v134 == v151)&base.B2i32(v151 <= v135) != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	F___wasilibc_futex_wake_wasix(m, v124, v140)
	mBase = m.M
	goto L48
L51:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 12, 4)))
	v162 = F_my_sync(m, v160, int32(16))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v191 = int32(1)
	v194 = v33 + v191
	if base.Ui32(v194) <= base.Ui32(l1) {
		v33 = v194
		v37 = v37 - v191
		goto L8
	} else {
		goto L62
	}
L54:
	;
	return int32(0)
L55:
	;
	if v162 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v167 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))) = uint8(v167)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4))) = int32(67108864)
	v172 = int32(19001504)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v176 != int32(3) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	v183 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 45, 1))) = uint8(v183)
	v185 = int32(19001512)
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v187 + int64(1)
	goto L53
L59:
	;
	v179 = int32(2)
	goto L61
L60:
	;
	v179 = int32(0)
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v179
	return int32(1)
L62:
	;
	goto L9
L63:
	;
	v202 = int32(19001512)
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v204 + int64(1)
	goto L65
L64:
	;
	goto L65
L65:
	;
	return int32(0)
}
func F_translog_table_init(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v7 int32
	_ = v7
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v19 int64
	_ = v19
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v35 int64
	_ = v35
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v51 int64
	_ = v51
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v67 int64
	_ = v67
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v83 int64
	_ = v83
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v99 int64
	_ = v99
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v115 int64
	_ = v115
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v131 int64
	_ = v131
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v147 int64
	_ = v147
	var v152, v152__h uint64
	_, _ = v152, v152__h
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v163 int64
	_ = v163
	var v168, v168__h uint64
	_, _ = v168, v168__h
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v179 int64
	_ = v179
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v195 int64
	_ = v195
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v211 int64
	_ = v211
	var v216, v216__h uint64
	_, _ = v216, v216__h
	var v222, v222__h uint64
	_, _ = v222, v222__h
	var v227 int64
	_ = v227
	var v232, v232__h uint64
	_, _ = v232, v232__h
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v243 int64
	_ = v243
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v259 int64
	_ = v259
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v270, v270__h uint64
	_, _ = v270, v270__h
	var v275 int64
	_ = v275
	var v280, v280__h uint64
	_, _ = v280, v280__h
	var v286, v286__h uint64
	_, _ = v286, v286__h
	var v291 int64
	_ = v291
	var v296, v296__h uint64
	_, _ = v296, v296__h
	var v302, v302__h uint64
	_, _ = v302, v302__h
	var v307 int64
	_ = v307
	var v312, v312__h uint64
	_, _ = v312, v312__h
	var v318, v318__h uint64
	_, _ = v318, v318__h
	var v323 int64
	_ = v323
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v339 int64
	_ = v339
	var v344, v344__h uint64
	_, _ = v344, v344__h
	var v350, v350__h uint64
	_, _ = v350, v350__h
	var v355 int64
	_ = v355
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v366, v366__h uint64
	_, _ = v366, v366__h
	var v371 int64
	_ = v371
	var v376, v376__h uint64
	_, _ = v376, v376__h
	var v382, v382__h uint64
	_, _ = v382, v382__h
	var v387 int64
	_ = v387
	var v392, v392__h uint64
	_, _ = v392, v392__h
	var v398, v398__h uint64
	_, _ = v398, v398__h
	var v403 int64
	_ = v403
	var v408, v408__h uint64
	_, _ = v408, v408__h
	var v414, v414__h uint64
	_, _ = v414, v414__h
	var v419 int64
	_ = v419
	var v424, v424__h uint64
	_, _ = v424, v424__h
	var v430, v430__h uint64
	_, _ = v430, v430__h
	var v435 int64
	_ = v435
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v446, v446__h uint64
	_, _ = v446, v446__h
	var v451 int64
	_ = v451
	var v456, v456__h uint64
	_, _ = v456, v456__h
	var v462, v462__h uint64
	_, _ = v462, v462__h
	var v467 int64
	_ = v467
	var v472, v472__h uint64
	_, _ = v472, v472__h
	var v478, v478__h uint64
	_, _ = v478, v478__h
	var v483 int64
	_ = v483
	var v488, v488__h uint64
	_, _ = v488, v488__h
	var v494, v494__h uint64
	_, _ = v494, v494__h
	var v499 int64
	_ = v499
	var v504, v504__h uint64
	_, _ = v504, v504__h
	var v510, v510__h uint64
	_, _ = v510, v510__h
	var v515 int64
	_ = v515
	var v520, v520__h uint64
	_, _ = v520, v520__h
	var v526, v526__h uint64
	_, _ = v526, v526__h
	var v531 int64
	_ = v531
	var v536, v536__h uint64
	_, _ = v536, v536__h
	var v542, v542__h uint64
	_, _ = v542, v542__h
	var v547 int64
	_ = v547
	var v552, v552__h uint64
	_, _ = v552, v552__h
	var v558, v558__h uint64
	_, _ = v558, v558__h
	var v563 int64
	_ = v563
	var v568, v568__h uint64
	_, _ = v568, v568__h
	var v574, v574__h uint64
	_, _ = v574, v574__h
	var v579 int64
	_ = v579
	var v584, v584__h uint64
	_, _ = v584, v584__h
	var v590, v590__h uint64
	_, _ = v590, v590__h
	var v595 int64
	_ = v595
	var v600, v600__h uint64
	_, _ = v600, v600__h
	var v606, v606__h uint64
	_, _ = v606, v606__h
	var v611 int64
	_ = v611
	var v616, v616__h uint64
	_, _ = v616, v616__h
	var v622, v622__h uint64
	_, _ = v622, v622__h
	var v627 int64
	_ = v627
	var v632, v632__h uint64
	_, _ = v632, v632__h
	var v638, v638__h uint64
	_, _ = v638, v638__h
	var v643 int64
	_ = v643
	var v648, v648__h uint64
	_, _ = v648, v648__h
	var v654, v654__h uint64
	_, _ = v654, v654__h
	var v659 int64
	_ = v659
	var v664, v664__h uint64
	_, _ = v664, v664__h
	var v670, v670__h uint64
	_, _ = v670, v670__h
	var v675 int64
	_ = v675
	var v680, v680__h uint64
	_, _ = v680, v680__h
	var v686, v686__h uint64
	_, _ = v686, v686__h
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004052, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001552, 0, 8))) = v3
	v7 = int32(0)
	base.Simd_p_fx885(m)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004060, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001560, 0, 8))) = v19
	base.Simd_p_fx886(m)
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004132, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001632, 0, 8))) = v35
	base.Simd_p_fx887(m)
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004172, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001672, 0, 8))) = v51
	base.Simd_p_fx888(m)
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004212, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001712, 0, 8))) = v67
	base.Simd_p_fx889(m)
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004252, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001752, 0, 8))) = v83
	base.Simd_p_fx890(m)
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004292, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001792, 0, 8))) = v99
	base.Simd_p_fx891(m)
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004332, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001832, 0, 8))) = v115
	base.Simd_p_fx892(m)
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004372, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001872, 0, 8))) = v131
	base.Simd_p_fx893(m)
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004412, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001912, 0, 8))) = v147
	base.Simd_p_fx894(m)
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004452, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001952, 0, 8))) = v163
	base.Simd_p_fx895(m)
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004492, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001992, 0, 8))) = v179
	base.Simd_p_fx896(m)
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004532, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002032, 0, 8))) = v195
	base.Simd_p_fx897(m)
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004572, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002072, 0, 8))) = v211
	base.Simd_p_fx898(m)
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004612, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002112, 0, 8))) = v227
	base.Simd_p_fx899(m)
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004652, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002152, 0, 8))) = v243
	base.Simd_p_fx900(m)
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004692, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002192, 0, 8))) = v259
	base.Simd_p_fx901(m)
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004732, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002232, 0, 8))) = v275
	base.Simd_p_fx902(m)
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004772, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002272, 0, 8))) = v291
	base.Simd_p_fx903(m)
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004812, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002312, 0, 8))) = v307
	base.Simd_p_fx904(m)
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004852, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002352, 0, 8))) = v323
	base.Simd_p_fx905(m)
	v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004892, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002392, 0, 8))) = v339
	base.Simd_p_fx906(m)
	v355 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004932, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002432, 0, 8))) = v355
	base.Simd_p_fx907(m)
	v371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16004972, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002472, 0, 8))) = v371
	base.Simd_p_fx908(m)
	v387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005012, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002512, 0, 8))) = v387
	base.Simd_p_fx909(m)
	v403 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005052, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002552, 0, 8))) = v403
	base.Simd_p_fx910(m)
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005092, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002592, 0, 8))) = v419
	base.Simd_p_fx911(m)
	v435 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005132, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002632, 0, 8))) = v435
	base.Simd_p_fx912(m)
	v451 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005172, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002672, 0, 8))) = v451
	base.Simd_p_fx913(m)
	v467 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005212, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002712, 0, 8))) = v467
	base.Simd_p_fx914(m)
	v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005252, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002752, 0, 8))) = v483
	base.Simd_p_fx915(m)
	v499 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005292, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002792, 0, 8))) = v499
	base.Simd_p_fx916(m)
	v515 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005332, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002832, 0, 8))) = v515
	base.Simd_p_fx917(m)
	v531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005372, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002872, 0, 8))) = v531
	base.Simd_p_fx918(m)
	v547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005412, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002912, 0, 8))) = v547
	base.Simd_p_fx919(m)
	v563 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005452, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002952, 0, 8))) = v563
	base.Simd_p_fx920(m)
	v579 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005492, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19002992, 0, 8))) = v579
	base.Simd_p_fx921(m)
	v595 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005532, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19003032, 0, 8))) = v595
	base.Simd_p_fx922(m)
	v611 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005572, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19003072, 0, 8))) = v611
	base.Simd_p_fx923(m)
	v627 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005612, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19003112, 0, 8))) = v627
	base.Simd_p_fx924(m)
	v643 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005652, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19003152, 0, 8))) = v643
	base.Simd_p_fx925(m)
	v659 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005692, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19003192, 0, 8))) = v659
	base.Simd_p_fx926(m)
	v675 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16005732, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19003232, 0, 8))) = v675
	base.Simd_p_fx927(m)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004040, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004000, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003960, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003920, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003880, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003840, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003800, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003760, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003720, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003680, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003640, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003600, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003560, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003520, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003480, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003440, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003400, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003360, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003320, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003280, 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19003240, 0, 4))) = v7
	return
}

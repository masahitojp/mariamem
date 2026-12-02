package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RSA_GenAdd(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v298 int32
	_ = v298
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
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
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
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v607 int32
	_ = v607
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v735 int32
	_ = v735
	var v739 int32
	_ = v739
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(2064)
	m.G0 = v7
	if l0 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v663 != 0 {
		goto L160
	} else {
		goto L161
	}
L2:
	;
	v662 = int32(-1)
	v663 = v2
	goto L1
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v11 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v14 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v17 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v20 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v23 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	goto L2
L9:
	;
	goto L10
L10:
	;
	if v7 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v38 != 0 {
		goto L2
	} else {
		goto L15
	}
L12:
	;
	v38 = int32(-98)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v29 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v29
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v29)
	v35 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))) = uint16(v35)
	v38 = v29
	goto L11
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v41 = int32(1)
	v47 = int32(-98)
	if v40 == int32(0) {
		v298 = v47
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v662 = int32(-1)
	v663 = v7
	goto L1
L17:
	;
	if v310 != 0 {
		goto L16
	} else {
		goto L72
	}
L18:
	;
	v310 = v298
	goto L17
L19:
	;
	if v7 == int32(0) {
		v298 = v47
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))))
	switch v53 {
	case 0:
		goto L23
	case 1:
		goto L24
	default:
		goto L22
	}
L21:
	;
	v298 = int32(0)
	goto L18
L22:
	;
	if base.Ui32(v52&int32(65535)) <= base.Ui32(int32(1)) {
		goto L46
	} else {
		goto L47
	}
L23:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))))
	if base.Ui32(v155) < base.Ui32(v52&int32(65535)) {
		v298 = v47
		goto L18
	} else {
		goto L44
	}
L24:
	;
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))))
	if base.Ui32(v54) <= base.Ui32(v52&int32(65535)) {
		v298 = v47
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v58 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v58)
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if v60 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v41
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(int32(1))
	v310 = int32(0)
	goto L17
L27:
	;
	goto L28
L28:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v60)
	v70 = v41 + v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v70
	if base.Ui32(v68) <= base.Ui32(v70) {
		v123 = int32(0)
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v40 == v7 {
		goto L21
	} else {
		goto L39
	}
L30:
	;
	v74 = int32(1)
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(v75) < base.Ui32(int32(2)) {
		v102 = v74
		v104 = v75
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if v102 != v104 {
		v123 = v102
		goto L29
	} else {
		goto L37
	}
L32:
	;
	v80 = int32(12)
	v82 = v74
	goto L33
L33:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v80)), 0, 4)))
	v91 = v89 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v7)), 0, 4))) = v91
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if v91 != 0 {
		v102 = v82
		v104 = v93
		goto L31
	} else {
		goto L35
	}
L34:
	;
	v102 = v97
	v104 = v93
	goto L31
L35:
	;
	v97 = v82 + int32(1)
	if base.Ui32(v97) < base.Ui32(v93) {
		v80 = v80 + int32(4)
		v82 = v97
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))))
	if base.Ui32(v108) <= base.Ui32(v102) {
		v298 = v47
		goto L18
	} else {
		goto L38
	}
L38:
	;
	v110 = int32(1)
	v111 = v60 + v110
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8)+v102<<(uint(int32(2))%32))), 0, 4))) = v110
	v123 = v102
	goto L29
L39:
	;
	v130 = v123 + int32(1)
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(v131) <= base.Ui32(v130) {
		goto L21
	} else {
		goto L40
	}
L40:
	;
	v138 = v130
	v141 = v123<<(uint(int32(2))%32) + int32(12)
	goto L41
L41:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v141)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v141)), 0, 4))) = v147
	v152 = v138 + int32(1)
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(v152) < base.Ui32(v153) {
		v138 = v152
		v141 = v141 + int32(4)
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L21
L43:
	;
	goto L42
L44:
	;
	goto L22
L45:
	;
	v278 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v278)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v278)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v41 - v280
	goto L21
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	if base.Ui32(v163) < base.Ui32(v41) {
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v165 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v165)
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v167)
	if v167 == v165 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L48
L50:
	;
	v171 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v171
	v310 = v171
	goto L17
L51:
	;
	goto L52
L52:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v174 - v41
	if base.Ui32(v41) <= base.Ui32(v174) {
		v217 = int32(1)
		goto L53
	} else {
		goto L54
	}
L53:
	;
	if v40 == v7 {
		goto L61
	} else {
		goto L62
	}
L54:
	;
	v179 = int32(2)
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(v180) < base.Ui32(v179) {
		v217 = v179
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v186 = int32(12)
	v188 = int32(1)
	goto L56
L56:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v186)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v7)), 0, 4))) = v195 - int32(1)
	if v195 != 0 {
		v206 = v188
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v217 = v206 + int32(1)
	goto L53
L58:
	;
	goto L57
L59:
	;
	v202 = v188 + int32(1)
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(v202) < base.Ui32(v203) {
		v186 = v186 + int32(4)
		v188 = v202
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v206 = v202
	goto L58
L61:
	;
	v256 = v167<<(uint(int32(2))%32) + v7 + int32(4)
	v260 = v167
	goto L68
L62:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(v219) <= base.Ui32(v217) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v226 = v217<<(uint(int32(2))%32) + int32(8)
	v228 = v217
	goto L64
L64:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v226)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v7)), 0, 4))) = v235
	v240 = v228 + int32(1)
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if base.Ui32(v240) < base.Ui32(v241) {
		v226 = v226 + int32(4)
		v228 = v240
		goto L64
	} else {
		goto L66
	}
L65:
	;
	goto L61
L66:
	;
	goto L65
L67:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v276)
	goto L21
L68:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	if v264 != 0 {
		v276 = v260
		goto L67
	} else {
		goto L70
	}
L69:
	;
	v276 = int32(0)
	goto L67
L70:
	;
	if base.B2i32(v260 < int32(2)) == int32(0) {
		v256 = v256 - int32(4)
		v260 = v260 - int32(1)
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 4, 4)))
	v317 = int32(-98)
	if v312 == int32(0) {
		v342 = v317
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v346 != 0 {
		goto L16
	} else {
		goto L87
	}
L74:
	;
	v346 = v342
	goto L73
L75:
	;
	if v7 == int32(0) {
		v342 = v317
		goto L74
	} else {
		goto L76
	}
L76:
	;
	if v314 == int32(0) {
		v342 = v317
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 2))))
	if v7 == v314 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	if base.Ui32(int32(512)) < base.Ui32(v324) {
		v342 = v317
		goto L74
	} else {
		goto L86
	}
L79:
	;
	if base.Ui32(int32(512)) < base.Ui32(v324) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v329 = F_sp_div_2(m, v312, v7, int32(0), v314)
	mBase = m.M
	if v329 != 0 {
		v342 = v329
		goto L74
	} else {
		goto L81
	}
L81:
	;
	v330 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 2))))
	if v330 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v346 = int32(0)
	goto L73
L83:
	;
	goto L84
L84:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 1))))
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))))
	if v335 == v336 {
		v342 = int32(0)
		goto L74
	} else {
		goto L85
	}
L85:
	;
	v338 = F_sp_add(m, v314, v7, v314)
	mBase = m.M
	v346 = v338
	goto L73
L86:
	;
	v341 = F__sp_mod(m, v312, v7, v314)
	mBase = m.M
	v342 = v341
	goto L74
L87:
	;
	v347 = int32(1)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
	v356 = int32(-98)
	if v349 == int32(0) {
		v607 = v356
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v619 != 0 {
		goto L16
	} else {
		goto L143
	}
L89:
	;
	v619 = v607
	goto L88
L90:
	;
	if v7 == int32(0) {
		v607 = v356
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v361 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 4, 1))))
	switch v362 {
	case 0:
		goto L94
	case 1:
		goto L95
	default:
		goto L93
	}
L92:
	;
	v607 = int32(0)
	goto L89
L93:
	;
	if base.Ui32(v361&int32(65535)) <= base.Ui32(int32(1)) {
		goto L117
	} else {
		goto L118
	}
L94:
	;
	v464 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))))
	if base.Ui32(v464) < base.Ui32(v361&int32(65535)) {
		v607 = v356
		goto L89
	} else {
		goto L115
	}
L95:
	;
	v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))))
	if base.Ui32(v363) <= base.Ui32(v361&int32(65535)) {
		v607 = v356
		goto L89
	} else {
		goto L96
	}
L96:
	;
	v367 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v367)
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if v369 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v347
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(int32(1))
	v619 = int32(0)
	goto L88
L98:
	;
	goto L99
L99:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v369)
	v379 = v347 + v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v379
	if base.Ui32(v377) <= base.Ui32(v379) {
		v432 = int32(0)
		goto L100
	} else {
		goto L101
	}
L100:
	;
	if v349 == v7 {
		goto L92
	} else {
		goto L110
	}
L101:
	;
	v383 = int32(1)
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if base.Ui32(v384) < base.Ui32(int32(2)) {
		v411 = v383
		v413 = v384
		goto L102
	} else {
		goto L103
	}
L102:
	;
	if v411 != v413 {
		v432 = v411
		goto L100
	} else {
		goto L108
	}
L103:
	;
	v389 = int32(12)
	v391 = v383
	goto L104
L104:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+v389)), 0, 4)))
	v400 = v398 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v7)), 0, 4))) = v400
	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if v400 != 0 {
		v411 = v391
		v413 = v402
		goto L102
	} else {
		goto L106
	}
L105:
	;
	v411 = v406
	v413 = v402
	goto L102
L106:
	;
	v406 = v391 + int32(1)
	if base.Ui32(v406) < base.Ui32(v402) {
		v389 = v389 + int32(4)
		v391 = v406
		goto L104
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))))
	if base.Ui32(v417) <= base.Ui32(v411) {
		v607 = v356
		goto L89
	} else {
		goto L109
	}
L109:
	;
	v419 = int32(1)
	v420 = v369 + v419
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v420)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8)+v411<<(uint(int32(2))%32))), 0, 4))) = v419
	v432 = v411
	goto L100
L110:
	;
	v439 = v432 + int32(1)
	v440 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if base.Ui32(v440) <= base.Ui32(v439) {
		goto L92
	} else {
		goto L111
	}
L111:
	;
	v447 = v439
	v450 = v432<<(uint(int32(2))%32) + int32(12)
	goto L112
L112:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+v450)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v450)), 0, 4))) = v456
	v461 = v447 + int32(1)
	v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if base.Ui32(v461) < base.Ui32(v462) {
		v447 = v461
		v450 = v450 + int32(4)
		goto L112
	} else {
		goto L114
	}
L113:
	;
	goto L92
L114:
	;
	goto L113
L115:
	;
	goto L93
L116:
	;
	v587 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v587)
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v587)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v347 - v589
	goto L92
L117:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4)))
	if base.Ui32(v472) < base.Ui32(v347) {
		goto L116
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v474 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v474)
	v476 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v476)
	if v476 == v474 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L119
L121:
	;
	v480 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v480
	v619 = v480
	goto L88
L122:
	;
	goto L123
L123:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v483 - v347
	if base.Ui32(v347) <= base.Ui32(v483) {
		v526 = int32(1)
		goto L124
	} else {
		goto L125
	}
L124:
	;
	if v349 == v7 {
		goto L132
	} else {
		goto L133
	}
L125:
	;
	v488 = int32(2)
	v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if base.Ui32(v489) < base.Ui32(v488) {
		v526 = v488
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v495 = int32(12)
	v497 = int32(1)
	goto L127
L127:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+v495)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+v7)), 0, 4))) = v504 - int32(1)
	if v504 != 0 {
		v515 = v497
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v526 = v515 + int32(1)
	goto L124
L129:
	;
	goto L128
L130:
	;
	v511 = v497 + int32(1)
	v512 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if base.Ui32(v511) < base.Ui32(v512) {
		v495 = v495 + int32(4)
		v497 = v511
		goto L127
	} else {
		goto L131
	}
L131:
	;
	v515 = v511
	goto L129
L132:
	;
	v565 = v476<<(uint(int32(2))%32) + v7 + int32(4)
	v569 = v476
	goto L139
L133:
	;
	v528 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if base.Ui32(v528) <= base.Ui32(v526) {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v535 = v526<<(uint(int32(2))%32) + int32(8)
	v537 = v526
	goto L135
L135:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+v535)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535+v7)), 0, 4))) = v544
	v549 = v537 + int32(1)
	v550 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	if base.Ui32(v549) < base.Ui32(v550) {
		v535 = v535 + int32(4)
		v537 = v549
		goto L135
	} else {
		goto L137
	}
L136:
	;
	goto L132
L137:
	;
	goto L136
L138:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v585)
	goto L92
L139:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4)))
	if v573 != 0 {
		v585 = v569
		goto L138
	} else {
		goto L141
	}
L140:
	;
	v585 = int32(0)
	goto L138
L141:
	;
	if base.B2i32(v569 < int32(2)) == int32(0) {
		v565 = v565 - int32(4)
		v569 = v569 - int32(1)
		goto L139
	} else {
		goto L142
	}
L142:
	;
	goto L140
L143:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 4, 4)))
	v626 = int32(-98)
	if v621 == int32(0) {
		v651 = v626
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if v655 == int32(0) {
		v662 = v347
		v663 = v7
		goto L1
	} else {
		goto L158
	}
L145:
	;
	v655 = v651
	goto L144
L146:
	;
	if v7 == int32(0) {
		v651 = v626
		goto L145
	} else {
		goto L147
	}
L147:
	;
	if v623 == int32(0) {
		v651 = v626
		goto L145
	} else {
		goto L148
	}
L148:
	;
	v633 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 2))))
	if v7 == v623 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	if base.Ui32(int32(512)) < base.Ui32(v633) {
		v651 = v626
		goto L145
	} else {
		goto L157
	}
L150:
	;
	if base.Ui32(int32(512)) < base.Ui32(v633) {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v638 = F_sp_div_2(m, v621, v7, int32(0), v623)
	mBase = m.M
	if v638 != 0 {
		v651 = v638
		goto L145
	} else {
		goto L152
	}
L152:
	;
	v639 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 2))))
	if v639 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v655 = int32(0)
	goto L144
L154:
	;
	goto L155
L155:
	;
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 4, 1))))
	v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))))
	if v644 == v645 {
		v651 = int32(0)
		goto L145
	} else {
		goto L156
	}
L156:
	;
	v647 = F_sp_add(m, v623, v7, v623)
	mBase = m.M
	v655 = v647
	goto L144
L157:
	;
	v650 = F__sp_mod(m, v621, v7, v623)
	mBase = m.M
	v651 = v650
	goto L145
L158:
	;
	v662 = int32(-1)
	v663 = v7
	goto L1
L159:
	;
	m.G0 = v7 + int32(2064)
	return v662
L160:
	;
	v667 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 2, 2))))
	v669 = v667 << (uint(int32(2)) % 32)
	v670 = base.AtomicFence(m)
	v672 = v663 + int32(8)
	if v672&int32(3) == int32(0) {
		v715 = v669
		v716 = v672
		goto L164
	} else {
		goto L165
	}
L161:
	;
	goto L162
L162:
	;
	goto L159
L163:
	;
	v739 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 2))) = uint16(v739)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 8, 4))) = v739
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 4, 1))) = uint8(v739)
	goto L162
L164:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v715) {
		goto L176
	} else {
		goto L177
	}
L165:
	;
	if v667 == int32(0) {
		goto L163
	} else {
		goto L166
	}
L166:
	;
	v679 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 8, 1))) = uint8(v679)
	v682 = v663 + int32(9)
	if v682&int32(3) == v679 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v715 = v669 - int32(1)
	v716 = v682
	goto L164
L168:
	;
	goto L169
L169:
	;
	v689 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 9, 1))) = uint8(v689)
	v692 = v663 + int32(10)
	if v692&int32(3) == v689 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v715 = v669 - int32(2)
	v716 = v692
	goto L164
L171:
	;
	goto L172
L172:
	;
	v699 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 10, 1))) = uint8(v699)
	v702 = v663 + int32(11)
	if v702&int32(3) == v699 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v715 = v669 - int32(3)
	v716 = v702
	goto L164
L174:
	;
	goto L175
L175:
	;
	v709 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 11, 1))) = uint8(v709)
	v715 = v669 - int32(4)
	v716 = v663 + int32(12)
	goto L164
L176:
	;
	v720 = v715 & int32(-4)
	if v720 != 0 {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	v726 = v715
	v727 = v716
	goto L178
L178:
	;
	if v726 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L179:
	;
	base.MemoryFill(m, v716, int32(0), v720)
	goto L181
L180:
	;
	goto L181
L181:
	;
	v726 = v715 & int32(3)
	v727 = v716 + v720
	goto L178
L182:
	;
	v735 = base.AtomicFence(m)
	goto L163
L183:
	;
	if v726 == int32(0) {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	base.MemoryFill(m, v727, int32(0), v726)
	goto L182
}
func F_wolfSSL_RSA_clear_flags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v3 & (l1 ^ int32(-1))
	} else {
	}
	return
}
func F_wolfSSL_RSA_get0_factors(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l1 != 0 {
		if l0 != 0 {
			v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v6 = v4
		} else {
			v6 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
	} else {
	}
	if l2 != 0 {
		if l0 != 0 {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v10 = v8
		} else {
			v10 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v10
	} else {
	}
	return
}
func F_wolfSSL_RSA_get_default_method(m *base.Module) int32 {
	return int32(18524860)
}
func F_wolfSSL_RSA_private_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v269 int32
	_ = v269
	v6 = int32(0)
	if l0 < v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v269
L2:
	;
	v269 = int32(-1)
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l1 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v15 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	switch l4 {
	case 0, 3:
		v20 = v6
		v21 = v6
		goto L7
	case 1:
		goto L8
	default:
		goto L2
	}
L7:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	if v22&int32(1) != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v20 = int32(4)
	v21 = int32(26)
	goto L7
L9:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v247 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L10:
	;
	v135 = v22
	goto L12
L11:
	;
	if l3 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	if v135&int32(1) != 0 {
		goto L9
	} else {
		goto L67
	}
L13:
	;
	if v131 != int32(1) {
		goto L2
	} else {
		goto L66
	}
L14:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v30 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v27 != 0 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v131 = int32(-1)
	goto L13
L18:
	;
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16488, 4))) = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v58 != 0 {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16488, 4))) = int32(0)
	v131 = int32(-1)
	goto L13
L21:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v40 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L22:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v33 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v36 = F_sp_copy(m, v33, v27)
	mBase = m.M
	if v36 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if v43 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v48 = F_sp_copy(m, v43, v27+int32(2060))
	mBase = m.M
	if v48 == int32(0) {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	goto L20
L28:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v59 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	goto L30
L30:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v69 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16488, 4))) = int32(1)
	goto L30
L32:
	;
	v62 = F_sp_copy(m, v59, v27+int32(4120))
	mBase = m.M
	if v62 == int32(0) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v131 = int32(-1)
	goto L13
L35:
	;
	goto L34
L36:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v80 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if v72 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v75 = F_sp_copy(m, v72, v27+int32(6180))
	mBase = m.M
	if v75 == int32(0) {
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v131 = int32(-1)
	goto L13
L41:
	;
	goto L40
L42:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v91 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	if v83 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v86 = F_sp_copy(m, v83, v27+int32(8240))
	mBase = m.M
	if v86 == int32(0) {
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v131 = int32(-1)
	goto L13
L47:
	;
	goto L46
L48:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v102 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L49:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v94 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v97 = F_sp_copy(m, v94, v27+int32(10300))
	mBase = m.M
	if v97 == int32(0) {
		goto L48
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v131 = int32(-1)
	goto L13
L53:
	;
	goto L52
L54:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v113 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	if v105 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v108 = F_sp_copy(m, v105, v27+int32(12360))
	mBase = m.M
	if v108 == int32(0) {
		goto L54
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v131 = int32(-1)
	goto L13
L59:
	;
	goto L58
L60:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v125 = int32(1)
	v126 = v124 | v125
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))) = uint8(v126)
	v131 = v125
	goto L13
L61:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v116 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v119 = F_sp_copy(m, v116, v27+int32(14420))
	mBase = m.M
	if v119 == int32(0) {
		goto L60
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v131 = int32(-1)
	goto L13
L65:
	;
	goto L64
L66:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v135 = v134
	goto L12
L67:
	;
	if l3 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	if v244 == int32(1) {
		goto L9
	} else {
		goto L121
	}
L69:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v143 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L70:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v140 != 0 {
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v244 = int32(-1)
	goto L68
L73:
	;
	goto L72
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16488, 4))) = int32(0)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v171 != 0 {
		goto L83
	} else {
		goto L84
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16488, 4))) = int32(0)
	v244 = int32(-1)
	goto L68
L76:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v153 == int32(0) {
		goto L74
	} else {
		goto L80
	}
L77:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	if v146 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v149 = F_sp_copy(m, v146, v140)
	mBase = m.M
	if v149 == int32(0) {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L75
L80:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	if v156 == int32(0) {
		goto L75
	} else {
		goto L81
	}
L81:
	;
	v161 = F_sp_copy(m, v156, v140+int32(2060))
	mBase = m.M
	if v161 == int32(0) {
		goto L74
	} else {
		goto L82
	}
L82:
	;
	goto L75
L83:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	if v172 != 0 {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L85
L85:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v182 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16488, 4))) = int32(1)
	goto L85
L87:
	;
	v175 = F_sp_copy(m, v172, v140+int32(4120))
	mBase = m.M
	if v175 == int32(0) {
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v244 = int32(-1)
	goto L68
L90:
	;
	goto L89
L91:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v193 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L92:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	if v185 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v188 = F_sp_copy(m, v185, v140+int32(6180))
	mBase = m.M
	if v188 == int32(0) {
		goto L91
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v244 = int32(-1)
	goto L68
L96:
	;
	goto L95
L97:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v204 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L98:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	if v196 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v199 = F_sp_copy(m, v196, v140+int32(8240))
	mBase = m.M
	if v199 == int32(0) {
		goto L97
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v244 = int32(-1)
	goto L68
L102:
	;
	goto L101
L103:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v215 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L104:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	if v207 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v210 = F_sp_copy(m, v207, v140+int32(10300))
	mBase = m.M
	if v210 == int32(0) {
		goto L103
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v244 = int32(-1)
	goto L68
L108:
	;
	goto L107
L109:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v226 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L110:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	if v218 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v221 = F_sp_copy(m, v218, v140+int32(12360))
	mBase = m.M
	if v221 == int32(0) {
		goto L109
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v244 = int32(-1)
	goto L68
L114:
	;
	goto L113
L115:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v238 = int32(1)
	v239 = v237 | v238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))) = uint8(v239)
	v244 = v238
	goto L68
L116:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
	if v229 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v232 = F_sp_copy(m, v229, v140+int32(14420))
	mBase = m.M
	if v232 == int32(0) {
		goto L115
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v244 = int32(-1)
	goto L68
L120:
	;
	goto L119
L121:
	;
	goto L2
L122:
	;
	if v252 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	v252 = int32(-173)
	goto L122
L124:
	;
	goto L125
L125:
	;
	v251 = F_sp_unsigned_bin_size(m, v247)
	mBase = m.M
	v252 = v251
	goto L122
L126:
	;
	goto L2
L127:
	;
	goto L128
L128:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v256 = int32(0)
	v258 = F_wc_RsaPrivateDecrypt_ex(m, l1, l0, l2, v252, v255, l4, v20, v21, v256, v256)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	return int32(0)
L130:
	;
	if int32(0) < v258 {
		v269 = v258
		goto L1
	} else {
		goto L131
	}
L131:
	;
	goto L2
}
func F_wolfSSL_RSA_public_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v320 int32
	_ = v320
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l0 < v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v320
L2:
	;
	v320 = int32(-1)
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l1 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v21 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	switch l4 {
	case 0, 3:
		v26 = v6
		v27 = v6
		goto L7
	case 1:
		goto L8
	default:
		goto L2
	}
L7:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	if v28&int32(1) != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v26 = int32(4)
	v27 = int32(26)
	goto L7
L9:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v253 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L10:
	;
	v141 = v28
	goto L12
L11:
	;
	if l3 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	if v141&int32(1) != 0 {
		goto L9
	} else {
		goto L67
	}
L13:
	;
	if v137 != int32(1) {
		goto L2
	} else {
		goto L66
	}
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v36 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v33 != 0 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v137 = int32(-1)
	goto L13
L18:
	;
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16488, 4))) = int32(0)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v64 != 0 {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16488, 4))) = int32(0)
	v137 = int32(-1)
	goto L13
L21:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v46 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L22:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v39 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v42 = F_sp_copy(m, v39, v33)
	mBase = m.M
	if v42 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v49 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v54 = F_sp_copy(m, v49, v33+int32(2060))
	mBase = m.M
	if v54 == int32(0) {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	goto L20
L28:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if v65 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	goto L30
L30:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v75 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16488, 4))) = int32(1)
	goto L30
L32:
	;
	v68 = F_sp_copy(m, v65, v33+int32(4120))
	mBase = m.M
	if v68 == int32(0) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v137 = int32(-1)
	goto L13
L35:
	;
	goto L34
L36:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v86 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v78 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v81 = F_sp_copy(m, v78, v33+int32(6180))
	mBase = m.M
	if v81 == int32(0) {
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v137 = int32(-1)
	goto L13
L41:
	;
	goto L40
L42:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v97 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v89 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v92 = F_sp_copy(m, v89, v33+int32(8240))
	mBase = m.M
	if v92 == int32(0) {
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v137 = int32(-1)
	goto L13
L47:
	;
	goto L46
L48:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v108 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L49:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	if v100 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v103 = F_sp_copy(m, v100, v33+int32(10300))
	mBase = m.M
	if v103 == int32(0) {
		goto L48
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v137 = int32(-1)
	goto L13
L53:
	;
	goto L52
L54:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v119 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	if v111 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v114 = F_sp_copy(m, v111, v33+int32(12360))
	mBase = m.M
	if v114 == int32(0) {
		goto L54
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v137 = int32(-1)
	goto L13
L59:
	;
	goto L58
L60:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v131 = int32(1)
	v132 = v130 | v131
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))) = uint8(v132)
	v137 = v131
	goto L13
L61:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v122 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v125 = F_sp_copy(m, v122, v33+int32(14420))
	mBase = m.M
	if v125 == int32(0) {
		goto L60
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v137 = int32(-1)
	goto L13
L65:
	;
	goto L64
L66:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v141 = v140
	goto L12
L67:
	;
	if l3 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	if v250 == int32(1) {
		goto L9
	} else {
		goto L121
	}
L69:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v149 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L70:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v146 != 0 {
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v250 = int32(-1)
	goto L68
L73:
	;
	goto L72
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16488, 4))) = int32(0)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v177 != 0 {
		goto L83
	} else {
		goto L84
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16488, 4))) = int32(0)
	v250 = int32(-1)
	goto L68
L76:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v159 == int32(0) {
		goto L74
	} else {
		goto L80
	}
L77:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	if v152 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v155 = F_sp_copy(m, v152, v146)
	mBase = m.M
	if v155 == int32(0) {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L75
L80:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	if v162 == int32(0) {
		goto L75
	} else {
		goto L81
	}
L81:
	;
	v167 = F_sp_copy(m, v162, v146+int32(2060))
	mBase = m.M
	if v167 == int32(0) {
		goto L74
	} else {
		goto L82
	}
L82:
	;
	goto L75
L83:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	if v178 != 0 {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L85
L85:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v188 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16488, 4))) = int32(1)
	goto L85
L87:
	;
	v181 = F_sp_copy(m, v178, v146+int32(4120))
	mBase = m.M
	if v181 == int32(0) {
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v250 = int32(-1)
	goto L68
L90:
	;
	goto L89
L91:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v199 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L92:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
	if v191 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v194 = F_sp_copy(m, v191, v146+int32(6180))
	mBase = m.M
	if v194 == int32(0) {
		goto L91
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v250 = int32(-1)
	goto L68
L96:
	;
	goto L95
L97:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v210 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L98:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4)))
	if v202 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v205 = F_sp_copy(m, v202, v146+int32(8240))
	mBase = m.M
	if v205 == int32(0) {
		goto L97
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v250 = int32(-1)
	goto L68
L102:
	;
	goto L101
L103:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v221 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L104:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
	if v213 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v216 = F_sp_copy(m, v213, v146+int32(10300))
	mBase = m.M
	if v216 == int32(0) {
		goto L103
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v250 = int32(-1)
	goto L68
L108:
	;
	goto L107
L109:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v232 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L110:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4)))
	if v224 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v227 = F_sp_copy(m, v224, v146+int32(12360))
	mBase = m.M
	if v227 == int32(0) {
		goto L109
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v250 = int32(-1)
	goto L68
L114:
	;
	goto L113
L115:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v244 = int32(1)
	v245 = v243 | v244
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))) = uint8(v245)
	v250 = v244
	goto L68
L116:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4)))
	if v235 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v238 = F_sp_copy(m, v235, v146+int32(14420))
	mBase = m.M
	if v238 == int32(0) {
		goto L115
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v250 = int32(-1)
	goto L68
L120:
	;
	goto L119
L121:
	;
	goto L2
L122:
	;
	if v258 == int32(0) {
		goto L2
	} else {
		goto L126
	}
L123:
	;
	v258 = int32(-173)
	goto L122
L124:
	;
	goto L125
L125:
	;
	v257 = F_sp_unsigned_bin_size(m, v253)
	mBase = m.M
	v258 = v257
	goto L122
L126:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16500, 4)))
	if v262 != 0 {
		v297 = v262
		goto L129
	} else {
		goto L130
	}
L127:
	;
	if int32(0) < v310 {
		v320 = v310
		goto L1
	} else {
		goto L156
	}
L128:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v304 = int32(0)
	v306 = F_wc_RsaPublicEncrypt_ex(m, l1, l0, l2, v258, v303, v13, l4, v26, v27, v304, v304)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L131
	} else {
		goto L154
	}
L129:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v299 = int32(0)
	v301 = F_wc_RsaPublicEncrypt_ex(m, l1, l0, l2, v258, v298, v297, l4, v26, v27, v299, v299)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L131
	} else {
		goto L153
	}
L130:
	;
	v263 = F_wc_InitRng(m, v13)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	return int32(0)
L132:
	;
	if v263 == int32(0) {
		goto L128
	} else {
		goto L133
	}
L133:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v270 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v297 = int32(18995684)
	goto L129
L135:
	;
	goto L136
L136:
	;
	v275 = F___pthread_mutex_lock(m, int32(18995844))
	mBase = m.M
	if v275 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	if v276 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	v276 = int32(-106)
	goto L140
L139:
	;
	v276 = int32(0)
	goto L140
L140:
	;
	goto L137
L141:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v280 != 0 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L143
L143:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v293 == int32(0) {
		goto L2
	} else {
		goto L152
	}
L144:
	;
	v290 = F___pthread_mutex_unlock(m, int32(18995844))
	mBase = m.M
	goto L149
L145:
	;
	v282 = F_wc_InitRng(m, int32(18995684))
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L131
	} else {
		goto L146
	}
L146:
	;
	if v282 != 0 {
		goto L144
	} else {
		goto L147
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
	goto L144
L148:
	;
	goto L143
L149:
	;
	goto L151
L151:
	;
	goto L148
L152:
	;
	v297 = int32(18995684)
	goto L129
L153:
	;
	v310 = v301
	goto L127
L154:
	;
	v308 = F_wc_FreeRng(m, v13)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L131
	} else {
		goto L155
	}
L155:
	;
	v310 = v306
	goto L127
L156:
	;
	goto L2
}
func F_wolfSSL_RSA_sign_mgf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v544 int32
	_ = v544
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v740 int32
	_ = v740
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v810 int32
	_ = v810
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v845 int32
	_ = v845
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v869 int32
	_ = v869
	v11 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(1056)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v11
	if l6 == v11 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(1056)
	return v869
L2:
	;
	v23 = int32(0)
	v32 = base.B2i32(l1 != v23) & base.B2i32(l3 != v23) & base.B2i32(l4 != v23)
	if l7 != 0 {
		v60 = v32
		v61 = v23
		goto L7
	} else {
		goto L8
	}
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L5:
	;
	v869 = v81
	goto L1
L6:
	;
	v81 = v77
	goto L5
L7:
	;
	if l7 != 0 {
		goto L28
	} else {
		goto L29
	}
L8:
	;
	if l0 == int32(0) {
		v60 = v32
		v61 = v23
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v32 == int32(0) {
		v60 = v32
		v61 = v23
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v37 = int32(0)
	if l0 <= int32(1095) {
		goto L21
	} else {
		goto L22
	}
L11:
	;
	v60 = int32(1)
	v61 = v58
	goto L7
L12:
	;
	v58 = int32(2092137200)
	goto L11
L13:
	;
	v58 = int32(2092137203)
	goto L11
L14:
	;
	v58 = int32(2092137202)
	goto L11
L15:
	;
	v58 = int32(2092137213)
	goto L11
L16:
	;
	v58 = int32(2092137209)
	goto L11
L17:
	;
	v58 = int32(2092137208)
	goto L11
L18:
	;
	v58 = int32(2092137211)
	goto L11
L19:
	;
	v58 = int32(2092137214)
	goto L11
L20:
	;
	if l0 != int32(64) {
		v77 = v37
		goto L6
	} else {
		goto L26
	}
L21:
	;
	switch l0 - int32(672) {
	case 0:
		goto L18
	case 1:
		goto L17
	case 2:
		goto L16
	case 3:
		goto L19
	default:
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	switch l0 - int32(1096) {
	case 0:
		goto L15
	case 1:
		goto L14
	case 2:
		goto L13
	case 3:
		goto L12
	default:
		v77 = v37
		goto L6
	}
L24:
	;
	if l0 != int32(40) {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v58 = int32(55217117)
	goto L11
L26:
	;
	v58 = int32(2097410353)
	goto L11
L27:
	;
	v77 = int32(1)
	goto L6
L28:
	;
	if l7 == int32(0) {
		v77 = v60
		goto L6
	} else {
		goto L34
	}
L29:
	;
	if v60 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v64 = F_wc_EncodeSignature(m, l3, l1, l2, v61)
	mBase = m.M
	if v64 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v81 = int32(0)
	goto L5
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v64
	goto L27
L34:
	;
	if v60 == int32(0) {
		v77 = v60
		goto L6
	} else {
		goto L35
	}
L35:
	;
	if l2 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	base.MemoryCopy(m, l3, l1, l2)
	goto L38
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l2
	goto L27
L39:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))))
	if v89&int32(1) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L40:
	;
	v869 = int32(0)
	goto L1
L41:
	;
	if l3 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	if l4 == int32(0) {
		goto L40
	} else {
		goto L43
	}
L43:
	;
	if l5 != 0 {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L40
L45:
	;
	if l5 != 0 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	goto L47
L47:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v205 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L48:
	;
	if v201 != int32(1) {
		v869 = int32(0)
		goto L1
	} else {
		goto L101
	}
L49:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v100 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L50:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	if v97 != 0 {
		goto L49
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v201 = int32(-1)
	goto L48
L53:
	;
	goto L52
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16488, 4))) = int32(0)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	if v128 != 0 {
		goto L63
	} else {
		goto L64
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16488, 4))) = int32(0)
	v201 = int32(-1)
	goto L48
L56:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v110 == int32(0) {
		goto L54
	} else {
		goto L60
	}
L57:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	if v103 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v106 = F_sp_copy(m, v103, v97)
	mBase = m.M
	if v106 == int32(0) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L55
L60:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	if v113 == int32(0) {
		goto L55
	} else {
		goto L61
	}
L61:
	;
	v118 = F_sp_copy(m, v113, v97+int32(2060))
	mBase = m.M
	if v118 == int32(0) {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	goto L55
L63:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	if v129 != 0 {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	goto L65
L65:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	if v139 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16488, 4))) = int32(1)
	goto L65
L67:
	;
	v132 = F_sp_copy(m, v129, v97+int32(4120))
	mBase = m.M
	if v132 == int32(0) {
		goto L66
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v201 = int32(-1)
	goto L48
L70:
	;
	goto L69
L71:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	if v150 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L72:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	if v142 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v145 = F_sp_copy(m, v142, v97+int32(6180))
	mBase = m.M
	if v145 == int32(0) {
		goto L71
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v201 = int32(-1)
	goto L48
L76:
	;
	goto L75
L77:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	if v161 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L78:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	if v153 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v156 = F_sp_copy(m, v153, v97+int32(8240))
	mBase = m.M
	if v156 == int32(0) {
		goto L77
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v201 = int32(-1)
	goto L48
L82:
	;
	goto L81
L83:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v172 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	if v164 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v167 = F_sp_copy(m, v164, v97+int32(10300))
	mBase = m.M
	if v167 == int32(0) {
		goto L83
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v201 = int32(-1)
	goto L48
L88:
	;
	goto L87
L89:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4)))
	if v183 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	if v175 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v178 = F_sp_copy(m, v175, v97+int32(12360))
	mBase = m.M
	if v178 == int32(0) {
		goto L89
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v201 = int32(-1)
	goto L48
L94:
	;
	goto L93
L95:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))))
	v195 = int32(1)
	v196 = v194 | v195
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))) = uint8(v196)
	v201 = v195
	goto L48
L96:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4)))
	if v186 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v189 = F_sp_copy(m, v186, v97+int32(14420))
	mBase = m.M
	if v189 == int32(0) {
		goto L95
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v201 = int32(-1)
	goto L48
L100:
	;
	goto L99
L101:
	;
	goto L47
L102:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v275) < base.Ui32(v271) {
		goto L127
	} else {
		goto L128
	}
L103:
	;
	v869 = int32(0)
	goto L1
L104:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
	if v208 == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v211 = int32(0)
	if v208 == v211 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v271 != 0 {
		goto L102
	} else {
		goto L126
	}
L107:
	;
	v271 = int32(0)
	goto L106
L108:
	;
	goto L109
L109:
	;
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 2))))
	if v217 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v271 = (v261 + int32(7)) >> (uint(int32(3)) % 32)
	goto L106
L111:
	;
	v261 = v211
	goto L110
L112:
	;
	goto L113
L113:
	;
	v229 = v217<<(uint(int32(2))%32) + v208 + int32(4)
	v231 = v217 << (uint(int32(5)) % 32)
	v232 = v217 + int32(1)
	goto L115
L114:
	;
	if base.Ui32(v233) <= base.Ui32(int32(65535)) {
		goto L119
	} else {
		goto L120
	}
L115:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	if v233 != 0 {
		goto L114
	} else {
		goto L117
	}
L116:
	;
	v261 = int32(0)
	goto L110
L117:
	;
	v239 = v232 - int32(1)
	if int32(2) <= v239 {
		v229 = v229 - int32(4)
		v231 = v231 - int32(32)
		v232 = v239
		goto L115
	} else {
		goto L118
	}
L118:
	;
	goto L116
L119:
	;
	v261 = v231 - base.I32_clz(v233)
	goto L110
L120:
	;
	goto L121
L121:
	;
	if v233 < int32(0) {
		v261 = v231
		goto L110
	} else {
		goto L122
	}
L122:
	;
	v250 = v233
	v251 = v231
	goto L123
L123:
	;
	v253 = int32(1)
	v254 = v251 - v253
	v256 = v250 << (uint(v253) % 32)
	if int32(0) <= v256 {
		v250 = v256
		v251 = v254
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v261 = v254
	goto L110
L125:
	;
	goto L124
L126:
	;
	goto L103
L127:
	;
	v869 = int32(0)
	goto L1
L128:
	;
	goto L129
L129:
	;
	v278 = int32(1)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 16500, 4)))
	if v280 != 0 {
		v322 = v280
		v323 = v278
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v869 = v862
	goto L1
L131:
	;
	v325 = v17 + int32(16)
	v327 = v17 + int32(12)
	v328 = int32(0)
	v337 = base.B2i32(l1 != v328) & base.B2i32(v325 != v328) & base.B2i32(v327 != v328)
	if l7 != 0 {
		v365 = v337
		v366 = v328
		goto L160
	} else {
		goto L161
	}
L132:
	;
	v283 = F_wc_InitRng(m, v17+int32(1040))
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	return int32(0)
L134:
	;
	if v283 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v322 = v17 + int32(1040)
	v323 = int32(0)
	goto L131
L136:
	;
	goto L137
L137:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v294 != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v322 = int32(18995684)
	v323 = v278
	goto L131
L139:
	;
	goto L140
L140:
	;
	v299 = F___pthread_mutex_lock(m, int32(18995844))
	mBase = m.M
	if v299 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v300 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	v300 = int32(-106)
	goto L144
L143:
	;
	v300 = int32(0)
	goto L144
L144:
	;
	goto L141
L145:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v304 != 0 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L147
L147:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v317 == int32(0) {
		v862 = int32(0)
		goto L130
	} else {
		goto L156
	}
L148:
	;
	v314 = F___pthread_mutex_unlock(m, int32(18995844))
	mBase = m.M
	goto L153
L149:
	;
	v306 = F_wc_InitRng(m, int32(18995684))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L133
	} else {
		goto L150
	}
L150:
	;
	if v306 != 0 {
		goto L148
	} else {
		goto L151
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
	goto L148
L152:
	;
	goto L147
L153:
	;
	goto L155
L155:
	;
	goto L152
L156:
	;
	v322 = int32(18995684)
	v323 = v278
	goto L131
L157:
	;
	if v323 != 0 {
		v869 = v853
		goto L1
	} else {
		goto L574
	}
L158:
	;
	if v386 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L159:
	;
	v386 = v382
	goto L158
L160:
	;
	if l7 != 0 {
		goto L181
	} else {
		goto L182
	}
L161:
	;
	if l0 == int32(0) {
		v365 = v337
		v366 = v328
		goto L160
	} else {
		goto L162
	}
L162:
	;
	if v337 == int32(0) {
		v365 = v337
		v366 = v328
		goto L160
	} else {
		goto L163
	}
L163:
	;
	v342 = int32(0)
	if l0 <= int32(1095) {
		goto L174
	} else {
		goto L175
	}
L164:
	;
	v365 = int32(1)
	v366 = v363
	goto L160
L165:
	;
	v363 = int32(2092137200)
	goto L164
L166:
	;
	v363 = int32(2092137203)
	goto L164
L167:
	;
	v363 = int32(2092137202)
	goto L164
L168:
	;
	v363 = int32(2092137213)
	goto L164
L169:
	;
	v363 = int32(2092137209)
	goto L164
L170:
	;
	v363 = int32(2092137208)
	goto L164
L171:
	;
	v363 = int32(2092137211)
	goto L164
L172:
	;
	v363 = int32(2092137214)
	goto L164
L173:
	;
	if l0 != int32(64) {
		v382 = v342
		goto L159
	} else {
		goto L179
	}
L174:
	;
	switch l0 - int32(672) {
	case 0:
		goto L171
	case 1:
		goto L170
	case 2:
		goto L169
	case 3:
		goto L172
	default:
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	switch l0 - int32(1096) {
	case 0:
		goto L168
	case 1:
		goto L167
	case 2:
		goto L166
	case 3:
		goto L165
	default:
		v382 = v342
		goto L159
	}
L177:
	;
	if l0 != int32(40) {
		goto L173
	} else {
		goto L178
	}
L178:
	;
	v363 = int32(55217117)
	goto L164
L179:
	;
	v363 = int32(2097410353)
	goto L164
L180:
	;
	v382 = int32(1)
	goto L159
L181:
	;
	if l7 == int32(0) {
		v382 = v365
		goto L159
	} else {
		goto L187
	}
L182:
	;
	if v365 == int32(0) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v369 = F_wc_EncodeSignature(m, v325, l1, l2, v366)
	mBase = m.M
	if v369 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v386 = int32(0)
	goto L158
L185:
	;
	goto L186
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4))) = v369
	goto L180
L187:
	;
	if v365 == int32(0) {
		v382 = v365
		goto L159
	} else {
		goto L188
	}
L188:
	;
	if l2 != 0 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	base.MemoryCopy(m, v325, l1, l2)
	goto L191
L190:
	;
	goto L191
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4))) = l2
	goto L180
L192:
	;
	v853 = int32(0)
	goto L157
L193:
	;
	goto L194
L194:
	;
	switch l7 {
	case 0:
		goto L197
	case 1:
		goto L198
	case 2:
		goto L199
	default:
		goto L196
	}
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v845
	v853 = int32(1)
	goto L157
L196:
	;
	v853 = int32(0)
	goto L157
L197:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	v838 = F_wc_RsaSSL_Sign(m, v17+int32(16), v836, l3, v271, v837, v322)
	mBase = m.M
	v839 = m.ExcPending
	if v839 != 0 {
		goto L133
	} else {
		goto L572
	}
L198:
	;
	v853 = int32(0)
	goto L157
L199:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	switch int32(0) {
	case 0:
		goto L216
	case 1:
		goto L215
	case 2:
		goto L214
	case 3:
		goto L213
	case 4:
		goto L212
	default:
		v569 = int32(-1)
		goto L201
	case 6:
		goto L211
	case 7:
		goto L210
	case 8:
		goto L209
	case 9:
		goto L208
	case 10:
		goto L207
	case 11:
		goto L206
	case 12:
		goto L204
	case 13:
		goto L203
	case 14:
		goto L205
	}
L200:
	;
	switch v571 - int32(2092137208) {
	case 0:
		goto L365
	case 1:
		goto L364
	case 2, 4, 5:
		goto L363
	case 3:
		goto L366
	case 6:
		goto L367
	default:
		goto L368
	}
L201:
	;
	v571 = v569
	goto L200
L202:
	;
	v569 = int32(-1)
	goto L201
L203:
	;
	if l0 <= int32(33260063) {
		goto L348
	} else {
		goto L349
	}
L204:
	;
	switch l0 - int32(2142468823) {
	case 0, 12:
		v569 = l0
		goto L201
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L202
	default:
		goto L346
	}
L205:
	;
	if base.Ui32(int32(3)) <= base.Ui32(l0-int32(1)) {
		goto L202
	} else {
		goto L345
	}
L206:
	;
	v544 = int32(2092332078)
	if l0 != v544 {
		goto L202
	} else {
		goto L344
	}
L207:
	;
	if l0 <= int32(117571885) {
		goto L333
	} else {
		goto L334
	}
L208:
	;
	if l0 != int32(73) {
		goto L202
	} else {
		goto L332
	}
L209:
	;
	if l0 != int32(75) {
		goto L202
	} else {
		goto L331
	}
L210:
	;
	if l0 == int32(179) {
		goto L325
	} else {
		goto L326
	}
L211:
	;
	if l0 <= int32(2145394089) {
		goto L291
	} else {
		goto L292
	}
L212:
	;
	switch l0 - int32(66) {
	case 0:
		goto L287
	case 1:
		goto L286
	default:
		goto L288
	}
L213:
	;
	switch l0 - int32(704) {
	case 0:
		goto L277
	case 1:
		goto L276
	case 2:
		goto L275
	case 3:
		goto L274
	case 4:
		goto L268
	case 5:
		goto L273
	case 6:
		goto L272
	case 7:
		goto L267
	case 8:
		goto L266
	case 9:
		goto L271
	case 10:
		goto L265
	case 11:
		goto L270
	case 12:
		goto L269
	default:
		goto L278
	}
L214:
	;
	if l0 == int32(18) {
		goto L252
	} else {
		goto L253
	}
L215:
	;
	if l0 <= int32(415) {
		goto L242
	} else {
		goto L243
	}
L216:
	;
	if l0 <= int32(1095) {
		goto L226
	} else {
		goto L227
	}
L217:
	;
	v571 = int32(2092137200)
	goto L200
L218:
	;
	v571 = int32(2092137203)
	goto L200
L219:
	;
	v571 = int32(2092137202)
	goto L200
L220:
	;
	v571 = int32(2092137213)
	goto L200
L221:
	;
	v571 = int32(2092137209)
	goto L200
L222:
	;
	v571 = int32(2092137208)
	goto L200
L223:
	;
	v571 = int32(2092137211)
	goto L200
L224:
	;
	v571 = int32(2092137214)
	goto L200
L225:
	;
	if l0 != int32(64) {
		goto L202
	} else {
		goto L231
	}
L226:
	;
	switch l0 - int32(672) {
	case 0:
		goto L223
	case 1:
		goto L222
	case 2:
		goto L221
	case 3:
		goto L224
	default:
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	switch l0 - int32(1096) {
	case 0:
		goto L220
	case 1:
		goto L219
	case 2:
		goto L218
	case 3:
		goto L217
	default:
		goto L202
	}
L229:
	;
	if l0 != int32(40) {
		goto L225
	} else {
		goto L230
	}
L230:
	;
	v571 = int32(55217117)
	goto L200
L231:
	;
	v571 = int32(2097410353)
	goto L200
L232:
	;
	v571 = int32(1246462487)
	goto L200
L233:
	;
	v571 = int32(1296794135)
	goto L200
L234:
	;
	v571 = int32(1280016919)
	goto L200
L235:
	;
	v571 = int32(1330348567)
	goto L200
L236:
	;
	if l0 != int32(416) {
		goto L202
	} else {
		goto L251
	}
L237:
	;
	v571 = int32(2025223215)
	goto L200
L238:
	;
	v571 = int32(2025223214)
	goto L200
L239:
	;
	v571 = int32(2025223209)
	goto L200
L240:
	;
	v571 = int32(2025223212)
	goto L200
L241:
	;
	v571 = int32(2025223207)
	goto L200
L242:
	;
	if l0 == int32(9) {
		goto L245
	} else {
		goto L246
	}
L243:
	;
	goto L244
L244:
	;
	switch l0 - int32(668) {
	case 0:
		goto L239
	case 1:
		goto L238
	case 2:
		goto L237
	case 3:
		goto L240
	default:
		goto L250
	}
L245:
	;
	v571 = int32(2025223200)
	goto L200
L246:
	;
	goto L247
L247:
	;
	if l0 == int32(65) {
		goto L241
	} else {
		goto L248
	}
L248:
	;
	if l0 != int32(99) {
		goto L202
	} else {
		goto L249
	}
L249:
	;
	v571 = int32(2025223206)
	goto L200
L250:
	;
	switch l0 - int32(793) {
	case 0:
		goto L235
	case 1:
		goto L234
	case 2:
		goto L233
	case 3:
		goto L232
	default:
		goto L236
	}
L251:
	;
	v571 = int32(826901015)
	goto L200
L252:
	;
	v445 = int32(826901527)
	goto L254
L253:
	;
	v445 = int32(-1)
	goto L254
L254:
	;
	if l0 == int32(16) {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	v448 = int32(2025223203)
	goto L257
L256:
	;
	v448 = v445
	goto L257
L257:
	;
	v571 = v448
	goto L200
L258:
	;
	v571 = int32(2113786843)
	goto L200
L259:
	;
	v571 = int32(2113786845)
	goto L200
L260:
	;
	v571 = int32(2113786847)
	goto L200
L261:
	;
	v571 = int32(2113786833)
	goto L200
L262:
	;
	v571 = int32(2113786835)
	goto L200
L263:
	;
	v571 = int32(2113786837)
	goto L200
L264:
	;
	v571 = int32(2113786839)
	goto L200
L265:
	;
	v571 = int32(2131000865)
	goto L200
L266:
	;
	v571 = int32(2131000843)
	goto L200
L267:
	;
	v571 = int32(2131000884)
	goto L200
L268:
	;
	v571 = int32(2131000866)
	goto L200
L269:
	;
	v571 = int32(2131000840)
	goto L200
L270:
	;
	v571 = int32(2131000841)
	goto L200
L271:
	;
	v571 = int32(2131000842)
	goto L200
L272:
	;
	v571 = int32(2131000885)
	goto L200
L273:
	;
	v571 = int32(2131000867)
	goto L200
L274:
	;
	v571 = int32(2131000886)
	goto L200
L275:
	;
	v571 = int32(2131000887)
	goto L200
L276:
	;
	v571 = int32(2131000876)
	goto L200
L277:
	;
	v571 = int32(2131000877)
	goto L200
L278:
	;
	switch l0 - int32(409) {
	case 0:
		v569 = int32(1330218263)
		goto L201
	case 1:
		goto L284
	case 2:
		goto L283
	case 3:
		goto L282
	case 4:
		goto L281
	case 5, 7, 8:
		goto L202
	case 6:
		goto L279
	case 9:
		goto L280
	default:
		goto L285
	}
L279:
	;
	v571 = int32(1229554967)
	goto L200
L280:
	;
	v571 = int32(1212777751)
	goto L200
L281:
	;
	v571 = int32(1263109399)
	goto L200
L282:
	;
	v571 = int32(1246332183)
	goto L200
L283:
	;
	v571 = int32(1296663831)
	goto L200
L284:
	;
	v571 = int32(1279886615)
	goto L200
L285:
	;
	switch l0 - int32(921) {
	case 0:
		goto L264
	default:
		goto L202
	case 2:
		goto L263
	case 4:
		goto L262
	case 6:
		goto L261
	case 8:
		goto L260
	case 10:
		goto L259
	case 12:
		goto L258
	}
L286:
	;
	v571 = int32(21728221)
	goto L200
L287:
	;
	v571 = int32(2097410348)
	goto L200
L288:
	;
	switch l0 - int32(2142468844) {
	case 0, 12:
		v569 = l0
		goto L201
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L202
	default:
		goto L289
	}
L289:
	;
	if l0 != int32(2142468816) {
		goto L202
	} else {
		goto L290
	}
L290:
	;
	v569 = l0
	goto L201
L291:
	;
	if l0 <= int32(2145000873) {
		goto L294
	} else {
		goto L295
	}
L292:
	;
	goto L293
L293:
	;
	if l0 <= int32(2146311593) {
		goto L308
	} else {
		goto L309
	}
L294:
	;
	if l0 == int32(67109166) {
		goto L297
	} else {
		goto L298
	}
L295:
	;
	goto L296
L296:
	;
	if l0 == int32(2145000874) {
		goto L301
	} else {
		goto L302
	}
L297:
	;
	v571 = l0
	goto L200
L298:
	;
	goto L299
L299:
	;
	if l0 != int32(2143886762) {
		goto L202
	} else {
		goto L300
	}
L300:
	;
	v569 = l0
	goto L201
L301:
	;
	v571 = l0
	goto L200
L302:
	;
	goto L303
L303:
	;
	if l0 == int32(2145131946) {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v571 = l0
	goto L200
L305:
	;
	goto L306
L306:
	;
	if l0 != int32(2145328554) {
		goto L202
	} else {
		goto L307
	}
L307:
	;
	v569 = l0
	goto L201
L308:
	;
	if l0 == int32(2145394090) {
		goto L311
	} else {
		goto L312
	}
L309:
	;
	goto L310
L310:
	;
	if l0 == int32(2146311594) {
		goto L318
	} else {
		goto L319
	}
L311:
	;
	v571 = l0
	goto L200
L312:
	;
	goto L313
L313:
	;
	if l0 == int32(2145459626) {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	v571 = l0
	goto L200
L315:
	;
	goto L316
L316:
	;
	if l0 != int32(2146180522) {
		goto L202
	} else {
		goto L317
	}
L317:
	;
	v569 = l0
	goto L201
L318:
	;
	v571 = l0
	goto L200
L319:
	;
	goto L320
L320:
	;
	if l0 == int32(2146442666) {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v571 = l0
	goto L200
L322:
	;
	goto L323
L323:
	;
	if l0 != int32(2146508202) {
		goto L202
	} else {
		goto L324
	}
L324:
	;
	v569 = l0
	goto L201
L325:
	;
	v523 = int32(120652078)
	goto L327
L326:
	;
	v523 = int32(-1)
	goto L327
L327:
	;
	if l0 == int32(178) {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v526 = int32(70320430)
	goto L330
L329:
	;
	v526 = v523
	goto L330
L330:
	;
	v571 = v526
	goto L200
L331:
	;
	v571 = int32(14622122)
	goto L200
L332:
	;
	v571 = int32(17367342)
	goto L200
L333:
	;
	if l0 == int32(76) {
		goto L336
	} else {
		goto L337
	}
L334:
	;
	goto L335
L335:
	;
	if l0 == int32(201457966) {
		goto L340
	} else {
		goto L341
	}
L336:
	;
	v571 = int32(14294442)
	goto L200
L337:
	;
	goto L338
L338:
	;
	if l0 != int32(67240238) {
		goto L202
	} else {
		goto L339
	}
L339:
	;
	v569 = l0
	goto L201
L340:
	;
	v571 = l0
	goto L200
L341:
	;
	goto L342
L342:
	;
	if l0 != int32(117571886) {
		goto L202
	} else {
		goto L343
	}
L343:
	;
	v569 = l0
	goto L201
L344:
	;
	v569 = v544
	goto L201
L345:
	;
	v569 = l0
	goto L201
L346:
	;
	if l0 != int32(2142468863) {
		goto L202
	} else {
		goto L347
	}
L347:
	;
	v569 = l0
	goto L201
L348:
	;
	if l0 == int32(33259552) {
		goto L351
	} else {
		goto L352
	}
L349:
	;
	goto L350
L350:
	;
	if l0 == int32(33260064) {
		goto L355
	} else {
		goto L356
	}
L351:
	;
	v571 = l0
	goto L200
L352:
	;
	goto L353
L353:
	;
	if l0 != int32(33259808) {
		goto L202
	} else {
		goto L354
	}
L354:
	;
	v569 = l0
	goto L201
L355:
	;
	v571 = l0
	goto L200
L356:
	;
	goto L357
L357:
	;
	if l0 == int32(33260320) {
		goto L358
	} else {
		goto L359
	}
L358:
	;
	v571 = l0
	goto L200
L359:
	;
	goto L360
L360:
	;
	if l0 == int32(1875195472) {
		v569 = l0
		goto L201
	} else {
		goto L361
	}
L361:
	;
	goto L202
L362:
	;
	if l8 != 0 {
		goto L373
	} else {
		goto L374
	}
L363:
	;
	v585 = int32(0)
	goto L362
L364:
	;
	v585 = int32(8)
	goto L362
L365:
	;
	v585 = int32(7)
	goto L362
L366:
	;
	v585 = int32(6)
	goto L362
L367:
	;
	v585 = int32(5)
	goto L362
L368:
	;
	if v571 == int32(55217117) {
		goto L369
	} else {
		goto L370
	}
L369:
	;
	v585 = int32(3)
	goto L362
L370:
	;
	goto L371
L371:
	;
	if v571 != int32(2097410353) {
		goto L363
	} else {
		goto L372
	}
L372:
	;
	v585 = int32(4)
	goto L362
L373:
	;
	v586 = l8
	goto L375
L374:
	;
	v586 = l0
	goto L375
L375:
	;
	switch int32(0) {
	case 0:
		goto L392
	case 1:
		goto L391
	case 2:
		goto L390
	case 3:
		goto L389
	case 4:
		goto L388
	default:
		v765 = int32(-1)
		goto L377
	case 6:
		goto L387
	case 7:
		goto L386
	case 8:
		goto L385
	case 9:
		goto L384
	case 10:
		goto L383
	case 11:
		goto L382
	case 12:
		goto L380
	case 13:
		goto L379
	case 14:
		goto L381
	}
L376:
	;
	switch v767 - int32(2092137208) {
	case 0:
		goto L541
	case 1:
		goto L540
	case 2, 4, 5:
		goto L539
	case 3:
		goto L542
	case 6:
		goto L543
	default:
		goto L544
	}
L377:
	;
	v767 = v765
	goto L376
L378:
	;
	v765 = int32(-1)
	goto L377
L379:
	;
	if v586 <= int32(33260063) {
		goto L524
	} else {
		goto L525
	}
L380:
	;
	switch v586 - int32(2142468823) {
	case 0, 12:
		v765 = v586
		goto L377
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L378
	default:
		goto L522
	}
L381:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v586-int32(1)) {
		goto L378
	} else {
		goto L521
	}
L382:
	;
	v740 = int32(2092332078)
	if v586 != v740 {
		goto L378
	} else {
		goto L520
	}
L383:
	;
	if v586 <= int32(117571885) {
		goto L509
	} else {
		goto L510
	}
L384:
	;
	if v586 != int32(73) {
		goto L378
	} else {
		goto L508
	}
L385:
	;
	if v586 != int32(75) {
		goto L378
	} else {
		goto L507
	}
L386:
	;
	if v586 == int32(179) {
		goto L501
	} else {
		goto L502
	}
L387:
	;
	if v586 <= int32(2145394089) {
		goto L467
	} else {
		goto L468
	}
L388:
	;
	switch v586 - int32(66) {
	case 0:
		goto L463
	case 1:
		goto L462
	default:
		goto L464
	}
L389:
	;
	switch v586 - int32(704) {
	case 0:
		goto L453
	case 1:
		goto L452
	case 2:
		goto L451
	case 3:
		goto L450
	case 4:
		goto L444
	case 5:
		goto L449
	case 6:
		goto L448
	case 7:
		goto L443
	case 8:
		goto L442
	case 9:
		goto L447
	case 10:
		goto L441
	case 11:
		goto L446
	case 12:
		goto L445
	default:
		goto L454
	}
L390:
	;
	if v586 == int32(18) {
		goto L428
	} else {
		goto L429
	}
L391:
	;
	if v586 <= int32(415) {
		goto L418
	} else {
		goto L419
	}
L392:
	;
	if v586 <= int32(1095) {
		goto L402
	} else {
		goto L403
	}
L393:
	;
	v767 = int32(2092137200)
	goto L376
L394:
	;
	v767 = int32(2092137203)
	goto L376
L395:
	;
	v767 = int32(2092137202)
	goto L376
L396:
	;
	v767 = int32(2092137213)
	goto L376
L397:
	;
	v767 = int32(2092137209)
	goto L376
L398:
	;
	v767 = int32(2092137208)
	goto L376
L399:
	;
	v767 = int32(2092137211)
	goto L376
L400:
	;
	v767 = int32(2092137214)
	goto L376
L401:
	;
	if v586 != int32(64) {
		goto L378
	} else {
		goto L407
	}
L402:
	;
	switch v586 - int32(672) {
	case 0:
		goto L399
	case 1:
		goto L398
	case 2:
		goto L397
	case 3:
		goto L400
	default:
		goto L405
	}
L403:
	;
	goto L404
L404:
	;
	switch v586 - int32(1096) {
	case 0:
		goto L396
	case 1:
		goto L395
	case 2:
		goto L394
	case 3:
		goto L393
	default:
		goto L378
	}
L405:
	;
	if v586 != int32(40) {
		goto L401
	} else {
		goto L406
	}
L406:
	;
	v767 = int32(55217117)
	goto L376
L407:
	;
	v767 = int32(2097410353)
	goto L376
L408:
	;
	v767 = int32(1246462487)
	goto L376
L409:
	;
	v767 = int32(1296794135)
	goto L376
L410:
	;
	v767 = int32(1280016919)
	goto L376
L411:
	;
	v767 = int32(1330348567)
	goto L376
L412:
	;
	if v586 != int32(416) {
		goto L378
	} else {
		goto L427
	}
L413:
	;
	v767 = int32(2025223215)
	goto L376
L414:
	;
	v767 = int32(2025223214)
	goto L376
L415:
	;
	v767 = int32(2025223209)
	goto L376
L416:
	;
	v767 = int32(2025223212)
	goto L376
L417:
	;
	v767 = int32(2025223207)
	goto L376
L418:
	;
	if v586 == int32(9) {
		goto L421
	} else {
		goto L422
	}
L419:
	;
	goto L420
L420:
	;
	switch v586 - int32(668) {
	case 0:
		goto L415
	case 1:
		goto L414
	case 2:
		goto L413
	case 3:
		goto L416
	default:
		goto L426
	}
L421:
	;
	v767 = int32(2025223200)
	goto L376
L422:
	;
	goto L423
L423:
	;
	if v586 == int32(65) {
		goto L417
	} else {
		goto L424
	}
L424:
	;
	if v586 != int32(99) {
		goto L378
	} else {
		goto L425
	}
L425:
	;
	v767 = int32(2025223206)
	goto L376
L426:
	;
	switch v586 - int32(793) {
	case 0:
		goto L411
	case 1:
		goto L410
	case 2:
		goto L409
	case 3:
		goto L408
	default:
		goto L412
	}
L427:
	;
	v767 = int32(826901015)
	goto L376
L428:
	;
	v641 = int32(826901527)
	goto L430
L429:
	;
	v641 = int32(-1)
	goto L430
L430:
	;
	if v586 == int32(16) {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	v644 = int32(2025223203)
	goto L433
L432:
	;
	v644 = v641
	goto L433
L433:
	;
	v767 = v644
	goto L376
L434:
	;
	v767 = int32(2113786843)
	goto L376
L435:
	;
	v767 = int32(2113786845)
	goto L376
L436:
	;
	v767 = int32(2113786847)
	goto L376
L437:
	;
	v767 = int32(2113786833)
	goto L376
L438:
	;
	v767 = int32(2113786835)
	goto L376
L439:
	;
	v767 = int32(2113786837)
	goto L376
L440:
	;
	v767 = int32(2113786839)
	goto L376
L441:
	;
	v767 = int32(2131000865)
	goto L376
L442:
	;
	v767 = int32(2131000843)
	goto L376
L443:
	;
	v767 = int32(2131000884)
	goto L376
L444:
	;
	v767 = int32(2131000866)
	goto L376
L445:
	;
	v767 = int32(2131000840)
	goto L376
L446:
	;
	v767 = int32(2131000841)
	goto L376
L447:
	;
	v767 = int32(2131000842)
	goto L376
L448:
	;
	v767 = int32(2131000885)
	goto L376
L449:
	;
	v767 = int32(2131000867)
	goto L376
L450:
	;
	v767 = int32(2131000886)
	goto L376
L451:
	;
	v767 = int32(2131000887)
	goto L376
L452:
	;
	v767 = int32(2131000876)
	goto L376
L453:
	;
	v767 = int32(2131000877)
	goto L376
L454:
	;
	switch v586 - int32(409) {
	case 0:
		v765 = int32(1330218263)
		goto L377
	case 1:
		goto L460
	case 2:
		goto L459
	case 3:
		goto L458
	case 4:
		goto L457
	case 5, 7, 8:
		goto L378
	case 6:
		goto L455
	case 9:
		goto L456
	default:
		goto L461
	}
L455:
	;
	v767 = int32(1229554967)
	goto L376
L456:
	;
	v767 = int32(1212777751)
	goto L376
L457:
	;
	v767 = int32(1263109399)
	goto L376
L458:
	;
	v767 = int32(1246332183)
	goto L376
L459:
	;
	v767 = int32(1296663831)
	goto L376
L460:
	;
	v767 = int32(1279886615)
	goto L376
L461:
	;
	switch v586 - int32(921) {
	case 0:
		goto L440
	default:
		goto L378
	case 2:
		goto L439
	case 4:
		goto L438
	case 6:
		goto L437
	case 8:
		goto L436
	case 10:
		goto L435
	case 12:
		goto L434
	}
L462:
	;
	v767 = int32(21728221)
	goto L376
L463:
	;
	v767 = int32(2097410348)
	goto L376
L464:
	;
	switch v586 - int32(2142468844) {
	case 0, 12:
		v765 = v586
		goto L377
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L378
	default:
		goto L465
	}
L465:
	;
	if v586 != int32(2142468816) {
		goto L378
	} else {
		goto L466
	}
L466:
	;
	v765 = v586
	goto L377
L467:
	;
	if v586 <= int32(2145000873) {
		goto L470
	} else {
		goto L471
	}
L468:
	;
	goto L469
L469:
	;
	if v586 <= int32(2146311593) {
		goto L484
	} else {
		goto L485
	}
L470:
	;
	if v586 == int32(67109166) {
		goto L473
	} else {
		goto L474
	}
L471:
	;
	goto L472
L472:
	;
	if v586 == int32(2145000874) {
		goto L477
	} else {
		goto L478
	}
L473:
	;
	v767 = v586
	goto L376
L474:
	;
	goto L475
L475:
	;
	if v586 != int32(2143886762) {
		goto L378
	} else {
		goto L476
	}
L476:
	;
	v765 = v586
	goto L377
L477:
	;
	v767 = v586
	goto L376
L478:
	;
	goto L479
L479:
	;
	if v586 == int32(2145131946) {
		goto L480
	} else {
		goto L481
	}
L480:
	;
	v767 = v586
	goto L376
L481:
	;
	goto L482
L482:
	;
	if v586 != int32(2145328554) {
		goto L378
	} else {
		goto L483
	}
L483:
	;
	v765 = v586
	goto L377
L484:
	;
	if v586 == int32(2145394090) {
		goto L487
	} else {
		goto L488
	}
L485:
	;
	goto L486
L486:
	;
	if v586 == int32(2146311594) {
		goto L494
	} else {
		goto L495
	}
L487:
	;
	v767 = v586
	goto L376
L488:
	;
	goto L489
L489:
	;
	if v586 == int32(2145459626) {
		goto L490
	} else {
		goto L491
	}
L490:
	;
	v767 = v586
	goto L376
L491:
	;
	goto L492
L492:
	;
	if v586 != int32(2146180522) {
		goto L378
	} else {
		goto L493
	}
L493:
	;
	v765 = v586
	goto L377
L494:
	;
	v767 = v586
	goto L376
L495:
	;
	goto L496
L496:
	;
	if v586 == int32(2146442666) {
		goto L497
	} else {
		goto L498
	}
L497:
	;
	v767 = v586
	goto L376
L498:
	;
	goto L499
L499:
	;
	if v586 != int32(2146508202) {
		goto L378
	} else {
		goto L500
	}
L500:
	;
	v765 = v586
	goto L377
L501:
	;
	v719 = int32(120652078)
	goto L503
L502:
	;
	v719 = int32(-1)
	goto L503
L503:
	;
	if v586 == int32(178) {
		goto L504
	} else {
		goto L505
	}
L504:
	;
	v722 = int32(70320430)
	goto L506
L505:
	;
	v722 = v719
	goto L506
L506:
	;
	v767 = v722
	goto L376
L507:
	;
	v767 = int32(14622122)
	goto L376
L508:
	;
	v767 = int32(17367342)
	goto L376
L509:
	;
	if v586 == int32(76) {
		goto L512
	} else {
		goto L513
	}
L510:
	;
	goto L511
L511:
	;
	if v586 == int32(201457966) {
		goto L516
	} else {
		goto L517
	}
L512:
	;
	v767 = int32(14294442)
	goto L376
L513:
	;
	goto L514
L514:
	;
	if v586 != int32(67240238) {
		goto L378
	} else {
		goto L515
	}
L515:
	;
	v765 = v586
	goto L377
L516:
	;
	v767 = v586
	goto L376
L517:
	;
	goto L518
L518:
	;
	if v586 != int32(117571886) {
		goto L378
	} else {
		goto L519
	}
L519:
	;
	v765 = v586
	goto L377
L520:
	;
	v765 = v740
	goto L377
L521:
	;
	v765 = v586
	goto L377
L522:
	;
	if v586 != int32(2142468863) {
		goto L378
	} else {
		goto L523
	}
L523:
	;
	v765 = v586
	goto L377
L524:
	;
	if v586 == int32(33259552) {
		goto L527
	} else {
		goto L528
	}
L525:
	;
	goto L526
L526:
	;
	if v586 == int32(33260064) {
		goto L531
	} else {
		goto L532
	}
L527:
	;
	v767 = v586
	goto L376
L528:
	;
	goto L529
L529:
	;
	if v586 != int32(33259808) {
		goto L378
	} else {
		goto L530
	}
L530:
	;
	v765 = v586
	goto L377
L531:
	;
	v767 = v586
	goto L376
L532:
	;
	goto L533
L533:
	;
	if v586 == int32(33260320) {
		goto L534
	} else {
		goto L535
	}
L534:
	;
	v767 = v586
	goto L376
L535:
	;
	goto L536
L536:
	;
	if v586 == int32(1875195472) {
		v765 = v586
		goto L377
	} else {
		goto L537
	}
L537:
	;
	goto L378
L538:
	;
	v785 = v585 - int32(1)
	if base.Ui32(v785) <= base.Ui32(int32(19)) {
		goto L550
	} else {
		goto L551
	}
L539:
	;
	v781 = int32(0)
	goto L538
L540:
	;
	v781 = int32(8)
	goto L538
L541:
	;
	v781 = int32(7)
	goto L538
L542:
	;
	v781 = int32(6)
	goto L538
L543:
	;
	v781 = int32(5)
	goto L538
L544:
	;
	if v767 == int32(55217117) {
		goto L545
	} else {
		goto L546
	}
L545:
	;
	v781 = int32(3)
	goto L538
L546:
	;
	goto L547
L547:
	;
	if v767 != int32(2097410353) {
		goto L539
	} else {
		goto L548
	}
L548:
	;
	v781 = int32(4)
	goto L538
L549:
	;
	if l5 == int32(0) {
		goto L554
	} else {
		goto L555
	}
L550:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v793 = v792
	goto L552
L551:
	;
	v793 = int32(-173)
	goto L552
L552:
	;
	goto L549
L553:
	;
	if base.Ui32(int32(-4)) < base.Ui32(l9) {
		goto L560
	} else {
		goto L561
	}
L554:
	;
	goto L553
L555:
	;
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))))
	if v797&int32(1) == int32(0) {
		goto L556
	} else {
		goto L557
	}
L556:
	;
	v802 = F_SetRsaInternal(m, l5)
	mBase = m.M
	if v802 != int32(1) {
		goto L554
	} else {
		goto L559
	}
L557:
	;
	goto L558
L558:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	v806 = F_wc_RsaEncryptSize(m, v805)
	mBase = m.M
	goto L554
L559:
	;
	goto L558
L560:
	;
	v810 = v793
	goto L562
L561:
	;
	v810 = l9
	goto L562
L562:
	;
	if v810 < int32(0) {
		goto L563
	} else {
		goto L564
	}
L563:
	;
	v814 = int32(-3)
	goto L565
L564:
	;
	v814 = v810
	goto L565
L565:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v819 = int32(4)
	v820 = v781 - v819
	if base.Ui32(v820) <= base.Ui32(v819) {
		goto L567
	} else {
		goto L568
	}
L566:
	;
	v827 = F_wc_RsaPSS_Sign_ex(m, v17+int32(16), v817, l3, v271, v585, v826, v814, v390, v322)
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L133
	} else {
		goto L570
	}
L567:
	;
	v825 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820+int32(15987152))), 0, 1))))
	v826 = v825
	goto L569
L568:
	;
	v826 = int32(0)
	goto L569
L569:
	;
	goto L566
L570:
	;
	if int32(0) < v827 {
		v845 = v827
		goto L195
	} else {
		goto L571
	}
L571:
	;
	v853 = int32(0)
	goto L157
L572:
	;
	if int32(0) < v838 {
		v845 = v838
		goto L195
	} else {
		goto L573
	}
L573:
	;
	v853 = int32(0)
	goto L157
L574:
	;
	v857 = F_wc_FreeRng(m, v17+int32(1040))
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L133
	} else {
		goto L575
	}
L575:
	;
	v862 = v853
	goto L130
}
func F_wolfSSL_RSA_verify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = F_wolfSSL_RSA_verify_mgf(m, l0, l1, l2, l3, l4, l5, int32(0), l0, int32(-1))
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}

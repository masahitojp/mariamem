package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_decimal_bin_size(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v28 int32
	_ = v28
	v4 = l0 - l1
	v5 = int32(9)
	v6 = base.I32_div_s(v4, v5)
	v7 = int32(-36)
	v9 = int32(2)
	v12 = int32(16035104)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6*v7+v4<<(uint(v9)%32)+v12)), 0, 4)))
	v16 = base.I32_div_u_s(l1, v5)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16*v7+l1<<(uint(v9)%32)+v12)), 0, 4)))
	return v14 + (v6+v16)<<(uint(v9)%32) + v28
}
func F_decimal_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v152 int32
	_ = v152
	var v166 int32
	_ = v166
	var v180 int32
	_ = v180
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v211 int32
	_ = v211
	var v223 int32
	_ = v223
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v252 int32
	_ = v252
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v808 int32
	_ = v808
	var v815 int32
	_ = v815
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v5 == v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = int32(0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v8 < v26 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	if base.I32_extend8_s(v6) < base.I32_extend8_s(v5) {
		goto L164
	} else {
		goto L165
	}
L4:
	;
	return v808
L5:
	;
	v29 = int32(8)
	goto L7
L6:
	;
	v29 = v8
	goto L7
L7:
	;
	v32 = base.I32_div_s(v29+v26, int32(9))
	v34 = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v34 < v35 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v38 = int32(8)
	goto L10
L9:
	;
	v38 = v34
	goto L10
L10:
	;
	v41 = base.I32_div_s(v38+v35, int32(9))
	v43 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v43 < v44 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v47 = int32(8)
	goto L13
L12:
	;
	v47 = v43
	goto L13
L13:
	;
	v48 = v47 + v44
	v50 = base.I32_div_s(v48, int32(9))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v56 = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v56 < v57 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v60 = int32(8)
	goto L16
L15:
	;
	v60 = v56
	goto L16
L16:
	;
	v61 = v60 + v57
	v63 = base.I32_div_s(v61, int32(9))
	v66 = v54 + v63<<(uint(int32(2))%32)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v67 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v61 < int32(9) {
		v108 = v54
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v129 = v54
	v132 = v63
	goto L19
L19:
	;
	v137 = v50<<(uint(int32(2))%32) + v53
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v138 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v129 = v108
	v132 = (v66 - v108) >> (uint(int32(2)) % 32)
	goto L19
L21:
	;
	v79 = v54 + int32(4)
	goto L22
L22:
	;
	if base.Ui32(v66) <= base.Ui32(v79) {
		v108 = v79
		goto L20
	} else {
		goto L24
	}
L23:
	;
	v108 = v79
	goto L20
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v95 == int32(0) {
		v79 = v79 + int32(4)
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	if v48 < int32(9) {
		v180 = v53
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v196 = v50
	v201 = v53
	goto L28
L28:
	;
	if v132 < v196 {
		goto L38
	} else {
		goto L39
	}
L29:
	;
	v196 = (v137 - v180) >> (uint(int32(2)) % 32)
	v201 = v180
	goto L28
L30:
	;
	v152 = v53 + int32(4)
	goto L31
L31:
	;
	if base.Ui32(v137) <= base.Ui32(v152) {
		v180 = v152
		goto L29
	} else {
		goto L33
	}
L32:
	;
	v180 = v152
	goto L29
L33:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	if v166 == int32(0) {
		v152 = v152 + int32(4)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	goto L74
L36:
	;
	v223 = v41<<(uint(int32(2))%32) - int32(4)
	goto L42
L37:
	;
	v381 = v211
	goto L35
L38:
	;
	v211 = int32(1)
	goto L37
L39:
	;
	goto L40
L40:
	;
	if v196 == v132 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v211 = v8
	goto L37
L42:
	;
	v234 = v66 + v223
	v235 = base.B2i32(base.Ui32(v234) < base.Ui32(v129))
	if v235 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v252 = v32<<(uint(int32(2))%32) - int32(4)
	goto L48
L44:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	if v240 == int32(0) {
		v223 = v223 - int32(4)
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	goto L46
L48:
	;
	v266 = v137 + v252
	v267 = base.B2i32(base.Ui32(v266) < base.Ui32(v201))
	if v267 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if base.Ui32(v234) < base.Ui32(v129) {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	if v272 == int32(0) {
		v252 = v252 - int32(4)
		goto L48
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	goto L49
L53:
	;
	goto L52
L54:
	;
	if v331 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L55:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v381 = base.B2i32(v351 < v350)
	goto L35
L56:
	;
	if v330 != 0 {
		goto L54
	} else {
		goto L66
	}
L57:
	;
	v317 = v201
	v318 = v129
	v330 = v235
	v331 = v267
	goto L56
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v266) < base.Ui32(v201) {
		v317 = v201
		v318 = v129
		v330 = v235
		v331 = v267
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v289 = v201
	v290 = v129
	goto L61
L61:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	if v304 != v305 {
		v335 = v289
		v336 = v290
		goto L55
	} else {
		goto L63
	}
L62:
	;
	v317 = v308
	v318 = v311
	v330 = v312
	v331 = v309
	goto L56
L63:
	;
	v307 = int32(4)
	v308 = v289 + v307
	v309 = base.B2i32(base.Ui32(v266) < base.Ui32(v308))
	v311 = v290 + v307
	v312 = base.B2i32(base.Ui32(v234) < base.Ui32(v311))
	if base.Ui32(v234) < base.Ui32(v311) {
		v317 = v308
		v318 = v311
		v330 = v312
		v331 = v309
		goto L56
	} else {
		goto L64
	}
L64:
	;
	if base.Ui32(v308) <= base.Ui32(v266) {
		v289 = v308
		v290 = v311
		goto L61
	} else {
		goto L65
	}
L65:
	;
	goto L62
L66:
	;
	if v331 != 0 {
		v381 = v8
		goto L35
	} else {
		goto L67
	}
L67:
	;
	v335 = v317
	v336 = v318
	goto L55
L68:
	;
	v381 = int32(1)
	goto L35
L69:
	;
	goto L70
L70:
	;
	goto L71
L71:
	;
	v808 = int32(0)
	goto L4
L74:
	;
	if v381 == v385&int32(255) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v393 = int32(1)
	goto L79
L78:
	;
	v393 = int32(-1)
	goto L79
L79:
	;
	v808 = v393
	goto L4
L164:
	;
	v815 = int32(-1)
	goto L166
L165:
	;
	v815 = int32(1)
	goto L166
L166:
	;
	return v815
}
func F_decimal_mul(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v269 int64
	_ = v269
	var v270 int64
	_ = v270
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v285 int64
	_ = v285
	var v289 int32
	_ = v289
	var v290 int64
	_ = v290
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int64
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int64
	_ = v318
	var v320 int64
	_ = v320
	var v321 int64
	_ = v321
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v601 int32
	_ = v601
	var v602, v602__h uint64
	_, _ = v602, v602__h
	var v605 int32
	_ = v605
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v675 int32
	_ = v675
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v698 int32
	_ = v698
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v761 int32
	_ = v761
	var v787 int32
	_ = v787
	v4 = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v4 < v24 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = int32(8)
	goto L3
L2:
	;
	v27 = v4
	goto L3
L3:
	;
	v30 = base.I32_div_s(v27+v24, int32(9))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v35 = int32(0)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v35 < v36 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v39 = int32(8)
	goto L6
L5:
	;
	v39 = v35
	goto L6
L6:
	;
	v42 = base.I32_div_s(v39+v36, int32(9))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v47 = int32(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v47 < v48 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v51 = int32(8)
	goto L9
L8:
	;
	v51 = v47
	goto L9
L9:
	;
	v54 = base.I32_div_s(v51+v48, int32(9))
	v56 = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v56 < v57 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v60 = int32(8)
	goto L12
L11:
	;
	v60 = v56
	goto L12
L12:
	;
	v63 = base.I32_div_s(v60+v57, int32(9))
	v64 = v54 + v63
	v66 = int32(0)
	v67 = v24 + v36
	if v66 < v67 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v70 = int32(8)
	goto L15
L14:
	;
	v70 = v66
	goto L15
L15:
	;
	v73 = base.I32_div_s(v70+v67, int32(9))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v77 = base.B2i32(v73+v64 <= v75)
	if v73+v64 <= v75 {
		v83 = v73
		v84 = v64
		v85 = int32(0)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v86 = v30<<(uint(int32(2))%32) + v33
	v87 = v42<<(uint(int32(2))%32) + v45
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(base.B2i32(v88 != v89))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83 * int32(9)
	v97 = v93 + v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v97
	if v73+v64 <= v75 {
		v172 = v63
		v174 = v42
		v179 = v54
		v183 = v30
		goto L21
	} else {
		goto L22
	}
L17:
	;
	if v75 < v73 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v83 = v75
	v84 = int32(0)
	v85 = int32(2)
	goto L16
L19:
	;
	goto L20
L20:
	;
	v83 = v73
	v84 = v75 - v73
	v85 = int32(1)
	goto L16
L21:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v191 = (v83 + v84) << (uint(int32(2)) % 32)
	if v191 != 0 {
		goto L44
	} else {
		goto L45
	}
L22:
	;
	v100 = v84 * int32(9)
	if v100 < v97 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v100
	goto L25
L24:
	;
	goto L25
L25:
	;
	if v83 < v73 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v104 = v73 - v83
	v107 = int32(base.Ui32(v104) >> (uint(int32(1)) % 32))
	v110 = int32(0)
	v172 = v110
	v174 = v42 - v107
	v179 = v110
	v183 = v30 - v104 + v107
	goto L21
L27:
	;
	goto L28
L28:
	;
	if v64 <= v84 {
		v172 = v63
		v174 = v42
		v179 = v54
		v183 = v30
		goto L21
	} else {
		goto L29
	}
L29:
	;
	v113 = int32(4)
	v122 = v63
	v123 = v64
	v129 = v54
	goto L30
L30:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87-v113+v122<<(uint(int32(2))%32))), 0, 4)))
	if v141 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v172 = v162
	v174 = v42
	v179 = v163
	v183 = v30
	goto L21
L32:
	;
	v165 = v123 - int32(1)
	if v84 < v165 {
		v122 = v162
		v123 = v165
		v129 = v163
		goto L30
	} else {
		goto L43
	}
L33:
	;
	v162 = v122 - int32(1)
	v163 = v129
	goto L32
L34:
	;
	goto L35
L35:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-v113+v129<<(uint(int32(2))%32))), 0, 4)))
	if v149 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v162 = v122
	v163 = v129 - int32(1)
	goto L32
L37:
	;
	if v129 < v122 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v162 = v122 - int32(1)
	v163 = v129
	goto L32
L39:
	;
	goto L40
L40:
	;
	if v122 < v129 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	if v149 <= v141 {
		goto L36
	} else {
		goto L42
	}
L42:
	;
	v162 = v122 - int32(1)
	v163 = v129
	goto L32
L43:
	;
	goto L31
L44:
	;
	base.MemoryFill(m, v188, int32(0), v191)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v194 = int32(2)
	v198 = v87 + v172<<(uint(v194)%32) - int32(4)
	v201 = v87 - v174<<(uint(v194)%32)
	if base.Ui32(v201) <= base.Ui32(v198) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	return v787
L48:
	;
	v203 = int32(2)
	v204 = v183 << (uint(v203) % 32)
	v207 = v84 << (uint(v203) % 32)
	v209 = v83 << (uint(v203) % 32)
	v217 = v179 << (uint(v203) % 32)
	v220 = v86 + v217 - int32(4)
	v231 = v207 + (v188 + v209)
	v233 = v198
	v237 = v209 + v207 + v188 - int32(16)
	goto L51
L49:
	;
	goto L50
L50:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
	if v435 == int32(0) {
		v480 = v434
		goto L93
	} else {
		goto L94
	}
L51:
	;
	if v217 <= int32(0)-v204 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L50
L53:
	;
	v406 = int32(4)
	v411 = v233 - v406
	if base.Ui32(v201) <= base.Ui32(v411) {
		v231 = v231 - v406
		v233 = v411
		v237 = v237 - v406
		goto L51
	} else {
		goto L92
	}
L54:
	;
	v245 = int32(0)
	v247 = v245
	v250 = v245
	v251 = v237
	goto L55
L55:
	;
	v269 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v220)), 0, 4))))
	v270 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))))
	v271 = v269 * v270
	v272 = int64(1000000000)
	v273 = base.I64_div_s(v271, v272)
	v281 = v247 + v231 - int32(4)
	v282 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))))
	v285 = base.I64_extend32_s(v273*int64(3294967296)+v271) + (v282 + base.I64_extend_i32_s(v250))
	v289 = base.B2i32(int64(999999999) < v285)
	if int64(999999999) < v285 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v305 == int32(0) {
		goto L53
	} else {
		goto L67
	}
L57:
	;
	v290 = v285 - v272
	goto L59
L58:
	;
	v290 = v285
	goto L59
L59:
	;
	if int64(1000000000) <= v290 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if int64(999999999) < v285 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v300 = v289
	v301 = v290
	goto L62
L62:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = uint32(v301)
	v303 = int32(4)
	v305 = v300 + base.I32_wrap_i64(v273)
	v307 = v247 - v303
	if base.Ui32(v86-v204) <= base.Ui32(v220+v307) {
		v247 = v307
		v250 = v305
		v251 = v251 - v303
		goto L55
	} else {
		goto L66
	}
L63:
	;
	v299 = int32(2)
	goto L65
L64:
	;
	v299 = int32(1)
	goto L65
L65:
	;
	v300 = v299
	v301 = v290 - int64(1000000000)
	goto L62
L66:
	;
	goto L56
L67:
	;
	v312 = int32(2)
	v313 = v307 + v231
	v315 = v313 - int32(4)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v315) < base.Ui32(v316) {
		v787 = v312
		goto L47
	} else {
		goto L68
	}
L68:
	;
	v318 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))))
	v320 = v318 + base.I64_extend_i32_s(v305)
	v321 = int64(1000000000)
	v324 = base.B2i32(v320 < v321)
	if v320 < v321 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v339 = v313 - int32(8)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v339) < base.Ui32(v340) {
		v787 = v312
		goto L47
	} else {
		goto L80
	}
L70:
	;
	v325 = v320
	goto L72
L71:
	;
	v325 = v320 - v321
	goto L72
L72:
	;
	if int64(1000000000) <= v325 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = base.I32_wrap_i64(v325) - int32(1000000000)
	if v320 < v321 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = uint32(v325)
	if v320 < v321 {
		goto L53
	} else {
		goto L79
	}
L76:
	;
	v334 = int32(1)
	goto L78
L77:
	;
	v334 = int32(2)
	goto L78
L78:
	;
	v337 = v334
	goto L69
L79:
	;
	v337 = int32(1)
	goto L69
L80:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v343 = v342 + v337
	if int32(999999999) < v343 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v348 = v343 - int32(1000000000)
	goto L83
L82:
	;
	v348 = v343
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4))) = v348
	if v343 < int32(1000000000) {
		goto L53
	} else {
		goto L84
	}
L84:
	;
	v353 = v251
	goto L85
L85:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v353) < base.Ui32(v373) {
		v787 = v312
		goto L47
	} else {
		goto L87
	}
L86:
	;
	goto L53
L87:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v379 = base.B2i32(int32(999999998) < v375)
	if int32(999999998) < v375 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v380 = int32(-999999999)
	goto L90
L89:
	;
	v380 = int32(1)
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4))) = v375 + v380
	if int32(999999998) < v375 {
		v353 = v353 - int32(4)
		goto L85
	} else {
		goto L91
	}
L91:
	;
	goto L86
L92:
	;
	goto L52
L93:
	;
	v499 = int32(0)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v499 < v500 {
		goto L99
	} else {
		goto L100
	}
L94:
	;
	v438 = int32(2)
	v444 = int32(0)
	goto L95
L95:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+v434)), 0, 4)))
	if v466 != 0 {
		v480 = v434
		goto L93
	} else {
		goto L97
	}
L96:
	;
	v470 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4))) = v470
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v470)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v480 = v476
	goto L93
L97:
	;
	v468 = v444 + int32(4)
	if v83<<(uint(v438)%32)+v84<<(uint(v438)%32) != v468 {
		v444 = v468
		goto L95
	} else {
		goto L98
	}
L98:
	;
	goto L96
L99:
	;
	v503 = int32(8)
	goto L101
L100:
	;
	v503 = v499
	goto L101
L101:
	;
	v506 = base.I32_div_s(v503+v500, int32(9))
	v507 = v506 + v83
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4)))
	if v508 != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if base.Ui32(v547) <= base.Ui32(v480) {
		goto L113
	} else {
		goto L114
	}
L103:
	;
	v547 = v480
	v549 = v507
	goto L102
L104:
	;
	goto L105
L105:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v509 < int32(10) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v547 = v480
	v549 = v507
	goto L102
L107:
	;
	goto L108
L108:
	;
	v512 = v509
	v516 = v480
	v518 = v507
	goto L109
L109:
	;
	v534 = v512 - int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v534
	v537 = v518 - int32(1)
	v539 = v516 + int32(4)
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4)))
	if v540 != 0 {
		v547 = v539
		v549 = v537
		goto L102
	} else {
		goto L111
	}
L110:
	;
	v547 = v539
	v549 = v537
	goto L102
L111:
	;
	if int32(18) < v512 {
		v512 = v534
		v516 = v539
		v518 = v537
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	v787 = v85
	goto L47
L114:
	;
	if v549 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	if base.Ui32(v549) < base.Ui32(int32(4)) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v636 = v619 & int32(7)
	if v636 != 0 {
		goto L124
	} else {
		goto L125
	}
L117:
	;
	v612 = v480
	v613 = v547
	v619 = v549
	goto L116
L118:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v547-v480) {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v575 = v549 & int32(-4)
	v577 = v575 << (uint(int32(2)) % 32)
	v583 = v480
	v584 = v547
	v585 = v575
	goto L120
L120:
	;
	v601 = int32(0)
	base.Simd_p_fx0(m, v584, v583)
	v605 = int32(16)
	v610 = v585 - int32(4)
	if v610 != 0 {
		v583 = v583 + v605
		v584 = v584 + v605
		v585 = v610
		goto L120
	} else {
		goto L122
	}
L121:
	;
	if v549 == v575 {
		goto L113
	} else {
		goto L123
	}
L122:
	;
	goto L121
L123:
	;
	v612 = v577 + v480
	v613 = v547 + v577
	v619 = v549 & int32(3)
	goto L116
L124:
	;
	v639 = v612
	v640 = v613
	v642 = v636
	goto L127
L125:
	;
	v668 = v612
	v669 = v613
	v675 = v619
	goto L126
L126:
	;
	if base.Ui32(v619-int32(1)) < base.Ui32(int32(7)) {
		goto L113
	} else {
		goto L130
	}
L127:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4))) = v660
	v662 = int32(4)
	v663 = v640 + v662
	v665 = v639 + v662
	v667 = v642 - int32(1)
	if v667 != 0 {
		v639 = v665
		v640 = v663
		v642 = v667
		goto L127
	} else {
		goto L129
	}
L128:
	;
	v668 = v665
	v669 = v663
	v675 = v619 & int32(-8)
	goto L126
L129:
	;
	goto L128
L130:
	;
	v691 = v668
	v692 = v669
	v698 = v675
	goto L131
L131:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 4))) = v712
	v714 = int32(4)
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v714)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v714)), 0, 4))) = v718
	v720 = int32(8)
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v720)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v720)), 0, 4))) = v724
	v726 = int32(12)
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v726)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v726)), 0, 4))) = v730
	v732 = int32(16)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v732)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v732)), 0, 4))) = v736
	v738 = int32(20)
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v738)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v738)), 0, 4))) = v742
	v744 = int32(24)
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v744)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v744)), 0, 4))) = v748
	v750 = int32(28)
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v750)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v750)), 0, 4))) = v754
	v756 = int32(32)
	v761 = v698 - v720
	if v761 != 0 {
		v691 = v691 + v756
		v692 = v692 + v756
		v698 = v761
		goto L131
	} else {
		goto L133
	}
L132:
	;
	goto L113
L133:
	;
	goto L132
}

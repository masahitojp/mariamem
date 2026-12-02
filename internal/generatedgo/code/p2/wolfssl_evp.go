package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EVP_CIPHER_CTX_clear_flags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v3 & (l1 ^ int32(-1))
	} else {
	}
	return
}
func F_wolfSSL_EVP_CIPHER_CTX_get_iv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	v4 = int32(0)
	if l0 == v4 {
		v28 = v4
	} else {
		if l1 == int32(0) {
			v28 = v4
		} else {
			if l2 == int32(0) {
				v28 = v4
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
				switch v13 - int32(1) {
				case 0, 1, 2, 3, 4, 5, 38:
					v21 = int32(16)
					if l2 != v21 {
						v28 = v4
					} else {
						if l2 != 0 {
							base.MemoryCopy(m, l1, l0+int32(14), l2)
						} else {
						}
						v28 = int32(1)
					}
				default:
					v28 = v4
				case 9, 11:
					v21 = int32(8)
					if l2 != v21 {
						v28 = v4
					} else {
						if l2 != 0 {
							base.MemoryCopy(m, l1, l0+int32(14), l2)
						} else {
						}
						v28 = int32(1)
					}
				case 20, 21, 22:
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
					if v16 != 0 {
						v18 = v16
					} else {
						v18 = int32(12)
					}
					v21 = v18
					if l2 != v21 {
						v28 = v4
					} else {
						if l2 != 0 {
							base.MemoryCopy(m, l1, l0+int32(14), l2)
						} else {
						}
						v28 = int32(1)
					}
				case 37:
					v21 = int32(12)
					if l2 != v21 {
						v28 = v4
					} else {
						if l2 != 0 {
							base.MemoryCopy(m, l1, l0+int32(14), l2)
						} else {
						}
						v28 = int32(1)
					}
				}
			}
		}
	}
	return v28
}
func F_wolfSSL_EVP_CIPHER_CTX_nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v43 int32
	_ = v43
	if l0 == int32(0) {
		v43 = int32(0)
		return v43
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		switch v6 - int32(1) {
		case 0:
			v43 = int32(419)
			return v43
		case 1:
			return int32(423)
		case 2:
			return int32(427)
		case 3:
			return int32(904)
		case 4:
			return int32(905)
		case 5:
			return int32(906)
		case 6:
			return int32(418)
		case 7:
			return int32(422)
		case 8:
			return int32(426)
		case 9:
			return int32(31)
		default:
			v43 = int32(0)
			return v43
		case 11:
			return int32(44)
		case 13:
			return int32(5)
		case 14:
			v43 = int32(0)
			return v43
		case 20:
			return int32(895)
		case 21:
			return int32(898)
		case 22:
			return int32(901)
		case 37:
			return int32(1018)
		case 38:
			return int32(1019)
		}
	}
}
func F_wolfSSL_EVP_CIPHER_CTX_set_iv_length(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	v3 = int32(0)
	if l0 == v3 {
		v10 = v3
	} else {
		if base.Ui32(int32(16)) < base.Ui32(l1) {
			v10 = v3
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4))) = l1
			v10 = int32(1)
		}
	}
	return v10
}
func F_wolfSSL_EVP_CIPHER_nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	v2 = int32(0)
	if l0 == v2 {
		v618 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v618
L2:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15927313, 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		v35 = v11
		v36 = v12
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 8, 4)))
	v618 = v617
	goto L1
L4:
	;
	if v36-v35 == int32(0) {
		v616 = int32(18532384)
		goto L3
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	if v11 != v12 {
		v35 = v11
		v36 = v12
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v20 = l0 + int32(1)
	v21 = int32(15927314)
	goto L8
L8:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == int32(0) {
		v35 = v24
		v36 = v25
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v35 = v24
	v36 = v25
	goto L5
L10:
	;
	v28 = int32(1)
	if v24 == v25 {
		v20 = v20 + v28
		v21 = v21 + v28
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15927325, 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v46 == int32(0) {
		v69 = v45
		v70 = v46
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v70-v69 == int32(0) {
		v616 = int32(18532396)
		goto L3
	} else {
		goto L21
	}
L14:
	;
	goto L13
L15:
	;
	if v45 != v46 {
		v69 = v45
		v70 = v46
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v54 = l0 + int32(1)
	v55 = int32(15927326)
	goto L17
L17:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v59 == int32(0) {
		v69 = v58
		v70 = v59
		goto L14
	} else {
		goto L19
	}
L18:
	;
	v69 = v58
	v70 = v59
	goto L14
L19:
	;
	v62 = int32(1)
	if v58 == v59 {
		v54 = v54 + v62
		v55 = v55 + v62
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15927337, 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v80 == int32(0) {
		v103 = v79
		v104 = v80
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v104-v103 == int32(0) {
		v616 = int32(18532408)
		goto L3
	} else {
		goto L30
	}
L23:
	;
	goto L22
L24:
	;
	if v79 != v80 {
		v103 = v79
		v104 = v80
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v88 = l0 + int32(1)
	v89 = int32(15927338)
	goto L26
L26:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v93 == int32(0) {
		v103 = v92
		v104 = v93
		goto L23
	} else {
		goto L28
	}
L27:
	;
	v103 = v92
	v104 = v93
	goto L23
L28:
	;
	v96 = int32(1)
	if v92 == v93 {
		v88 = v88 + v96
		v89 = v89 + v96
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919765, 0, 1))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v114 == int32(0) {
		v137 = v113
		v138 = v114
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v138-v137 == int32(0) {
		v616 = int32(18532420)
		goto L3
	} else {
		goto L39
	}
L32:
	;
	goto L31
L33:
	;
	if v113 != v114 {
		v137 = v113
		v138 = v114
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v122 = l0 + int32(1)
	v123 = int32(15919766)
	goto L35
L35:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v127 == int32(0) {
		v137 = v126
		v138 = v127
		goto L32
	} else {
		goto L37
	}
L36:
	;
	v137 = v126
	v138 = v127
	goto L32
L37:
	;
	v130 = int32(1)
	if v126 == v127 {
		v122 = v122 + v130
		v123 = v123 + v130
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919777, 0, 1))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v148 == int32(0) {
		v171 = v147
		v172 = v148
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v172-v171 == int32(0) {
		v616 = int32(18532432)
		goto L3
	} else {
		goto L48
	}
L41:
	;
	goto L40
L42:
	;
	if v147 != v148 {
		v171 = v147
		v172 = v148
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v156 = l0 + int32(1)
	v157 = int32(15919778)
	goto L44
L44:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	if v161 == int32(0) {
		v171 = v160
		v172 = v161
		goto L41
	} else {
		goto L46
	}
L45:
	;
	v171 = v160
	v172 = v161
	goto L41
L46:
	;
	v164 = int32(1)
	if v160 == v161 {
		v156 = v156 + v164
		v157 = v157 + v164
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919789, 0, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v182 == int32(0) {
		v205 = v181
		v206 = v182
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v206-v205 == int32(0) {
		v616 = int32(18532444)
		goto L3
	} else {
		goto L57
	}
L50:
	;
	goto L49
L51:
	;
	if v181 != v182 {
		v205 = v181
		v206 = v182
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v190 = l0 + int32(1)
	v191 = int32(15919790)
	goto L53
L53:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v195 == int32(0) {
		v205 = v194
		v206 = v195
		goto L50
	} else {
		goto L55
	}
L54:
	;
	v205 = v194
	v206 = v195
	goto L50
L55:
	;
	v198 = int32(1)
	if v194 == v195 {
		v190 = v190 + v198
		v191 = v191 + v198
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919801, 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v216 == int32(0) {
		v239 = v215
		v240 = v216
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v240-v239 == int32(0) {
		v616 = int32(18532456)
		goto L3
	} else {
		goto L66
	}
L59:
	;
	goto L58
L60:
	;
	if v215 != v216 {
		v239 = v215
		v240 = v216
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v224 = l0 + int32(1)
	v225 = int32(15919802)
	goto L62
L62:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	if v229 == int32(0) {
		v239 = v228
		v240 = v229
		goto L59
	} else {
		goto L64
	}
L63:
	;
	v239 = v228
	v240 = v229
	goto L59
L64:
	;
	v232 = int32(1)
	if v228 == v229 {
		v224 = v224 + v232
		v225 = v225 + v232
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919813, 0, 1))))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v250 == int32(0) {
		v273 = v249
		v274 = v250
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v274-v273 == int32(0) {
		v616 = int32(18532468)
		goto L3
	} else {
		goto L75
	}
L68:
	;
	goto L67
L69:
	;
	if v249 != v250 {
		v273 = v249
		v274 = v250
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v258 = l0 + int32(1)
	v259 = int32(15919814)
	goto L71
L71:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	if v263 == int32(0) {
		v273 = v262
		v274 = v263
		goto L68
	} else {
		goto L73
	}
L72:
	;
	v273 = v262
	v274 = v263
	goto L68
L73:
	;
	v266 = int32(1)
	if v262 == v263 {
		v258 = v258 + v266
		v259 = v259 + v266
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919825, 0, 1))))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v284 == int32(0) {
		v307 = v283
		v308 = v284
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v308-v307 == int32(0) {
		v616 = int32(18532480)
		goto L3
	} else {
		goto L84
	}
L77:
	;
	goto L76
L78:
	;
	if v283 != v284 {
		v307 = v283
		v308 = v284
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v292 = l0 + int32(1)
	v293 = int32(15919826)
	goto L80
L80:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	if v297 == int32(0) {
		v307 = v296
		v308 = v297
		goto L77
	} else {
		goto L82
	}
L81:
	;
	v307 = v296
	v308 = v297
	goto L77
L82:
	;
	v300 = int32(1)
	if v296 == v297 {
		v292 = v292 + v300
		v293 = v293 + v300
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919837, 0, 1))))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v318 == int32(0) {
		v341 = v317
		v342 = v318
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v342-v341 == int32(0) {
		v616 = int32(18532492)
		goto L3
	} else {
		goto L93
	}
L86:
	;
	goto L85
L87:
	;
	if v317 != v318 {
		v341 = v317
		v342 = v318
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v326 = l0 + int32(1)
	v327 = int32(15919838)
	goto L89
L89:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	if v331 == int32(0) {
		v341 = v330
		v342 = v331
		goto L86
	} else {
		goto L91
	}
L90:
	;
	v341 = v330
	v342 = v331
	goto L86
L91:
	;
	v334 = int32(1)
	if v330 == v331 {
		v326 = v326 + v334
		v327 = v327 + v334
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919849, 0, 1))))
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v352 == int32(0) {
		v375 = v351
		v376 = v352
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v376-v375 == int32(0) {
		v616 = int32(18532504)
		goto L3
	} else {
		goto L102
	}
L95:
	;
	goto L94
L96:
	;
	if v351 != v352 {
		v375 = v351
		v376 = v352
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v360 = l0 + int32(1)
	v361 = int32(15919850)
	goto L98
L98:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))))
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	if v365 == int32(0) {
		v375 = v364
		v376 = v365
		goto L95
	} else {
		goto L100
	}
L99:
	;
	v375 = v364
	v376 = v365
	goto L95
L100:
	;
	v368 = int32(1)
	if v364 == v365 {
		v360 = v360 + v368
		v361 = v361 + v368
		goto L98
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919861, 0, 1))))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v386 == int32(0) {
		v409 = v385
		v410 = v386
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v410-v409 == int32(0) {
		v616 = int32(18532516)
		goto L3
	} else {
		goto L111
	}
L104:
	;
	goto L103
L105:
	;
	if v385 != v386 {
		v409 = v385
		v410 = v386
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v394 = l0 + int32(1)
	v395 = int32(15919862)
	goto L107
L107:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 1))))
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	if v399 == int32(0) {
		v409 = v398
		v410 = v399
		goto L104
	} else {
		goto L109
	}
L108:
	;
	v409 = v398
	v410 = v399
	goto L104
L109:
	;
	v402 = int32(1)
	if v398 == v399 {
		v394 = v394 + v402
		v395 = v395 + v402
		goto L107
	} else {
		goto L110
	}
L110:
	;
	goto L108
L111:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15927349, 0, 1))))
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v420 == int32(0) {
		v443 = v419
		v444 = v420
		goto L113
	} else {
		goto L114
	}
L112:
	;
	if v444-v443 == int32(0) {
		v616 = int32(18532528)
		goto L3
	} else {
		goto L120
	}
L113:
	;
	goto L112
L114:
	;
	if v419 != v420 {
		v443 = v419
		v444 = v420
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v428 = l0 + int32(1)
	v429 = int32(15927350)
	goto L116
L116:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 1))))
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	if v433 == int32(0) {
		v443 = v432
		v444 = v433
		goto L113
	} else {
		goto L118
	}
L117:
	;
	v443 = v432
	v444 = v433
	goto L113
L118:
	;
	v436 = int32(1)
	if v432 == v433 {
		v428 = v428 + v436
		v429 = v429 + v436
		goto L116
	} else {
		goto L119
	}
L119:
	;
	goto L117
L120:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919744, 0, 1))))
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v454 == int32(0) {
		v477 = v453
		v478 = v454
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v478-v477 == int32(0) {
		v616 = int32(18532540)
		goto L3
	} else {
		goto L129
	}
L122:
	;
	goto L121
L123:
	;
	if v453 != v454 {
		v477 = v453
		v478 = v454
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v462 = l0 + int32(1)
	v463 = int32(15919745)
	goto L125
L125:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))))
	if v467 == int32(0) {
		v477 = v466
		v478 = v467
		goto L122
	} else {
		goto L127
	}
L126:
	;
	v477 = v466
	v478 = v467
	goto L122
L127:
	;
	v470 = int32(1)
	if v466 == v467 {
		v462 = v462 + v470
		v463 = v463 + v470
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15927357, 0, 1))))
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v488 == int32(0) {
		v511 = v487
		v512 = v488
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v512-v511 == int32(0) {
		v616 = int32(18532552)
		goto L3
	} else {
		goto L138
	}
L131:
	;
	goto L130
L132:
	;
	if v487 != v488 {
		v511 = v487
		v512 = v488
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v496 = l0 + int32(1)
	v497 = int32(15927358)
	goto L134
L134:
	;
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))))
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 1))))
	if v501 == int32(0) {
		v511 = v500
		v512 = v501
		goto L131
	} else {
		goto L136
	}
L135:
	;
	v511 = v500
	v512 = v501
	goto L131
L136:
	;
	v504 = int32(1)
	if v500 == v501 {
		v496 = v496 + v504
		v497 = v497 + v504
		goto L134
	} else {
		goto L137
	}
L137:
	;
	goto L135
L138:
	;
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919752, 0, 1))))
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v522 == int32(0) {
		v545 = v521
		v546 = v522
		goto L140
	} else {
		goto L141
	}
L139:
	;
	if v546-v545 == int32(0) {
		v616 = int32(18532564)
		goto L3
	} else {
		goto L147
	}
L140:
	;
	goto L139
L141:
	;
	if v521 != v522 {
		v545 = v521
		v546 = v522
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v530 = l0 + int32(1)
	v531 = int32(15919753)
	goto L143
L143:
	;
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 1))))
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 1))))
	if v535 == int32(0) {
		v545 = v534
		v546 = v535
		goto L140
	} else {
		goto L145
	}
L144:
	;
	v545 = v534
	v546 = v535
	goto L140
L145:
	;
	v538 = int32(1)
	if v534 == v535 {
		v530 = v530 + v538
		v531 = v531 + v538
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919888, 0, 1))))
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v556 == int32(0) {
		v579 = v555
		v580 = v556
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v580-v579 == int32(0) {
		v616 = int32(18532576)
		goto L3
	} else {
		goto L156
	}
L149:
	;
	goto L148
L150:
	;
	if v555 != v556 {
		v579 = v555
		v580 = v556
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v564 = l0 + int32(1)
	v565 = int32(15919889)
	goto L152
L152:
	;
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 1))))
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 1))))
	if v569 == int32(0) {
		v579 = v568
		v580 = v569
		goto L149
	} else {
		goto L154
	}
L153:
	;
	v579 = v568
	v580 = v569
	goto L149
L154:
	;
	v572 = int32(1)
	if v568 == v569 {
		v564 = v564 + v572
		v565 = v565 + v572
		goto L152
	} else {
		goto L155
	}
L155:
	;
	goto L153
L156:
	;
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919906, 0, 1))))
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v588 == int32(0) {
		v611 = v587
		v612 = v588
		goto L158
	} else {
		goto L159
	}
L157:
	;
	if v612-v611 != 0 {
		v618 = v2
		goto L1
	} else {
		goto L165
	}
L158:
	;
	goto L157
L159:
	;
	if v587 != v588 {
		v611 = v587
		v612 = v588
		goto L158
	} else {
		goto L160
	}
L160:
	;
	v596 = l0 + int32(1)
	v597 = int32(15919907)
	goto L161
L161:
	;
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))))
	v601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	if v601 == int32(0) {
		v611 = v600
		v612 = v601
		goto L158
	} else {
		goto L163
	}
L162:
	;
	v611 = v600
	v612 = v601
	goto L158
L163:
	;
	v604 = int32(1)
	if v600 == v601 {
		v596 = v596 + v604
		v597 = v597 + v604
		goto L161
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v616 = int32(18532588)
	goto L3
}
func F_wolfSSL_EVP_DecodeFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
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
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v189 int32
	_ = v189
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v4
	v14 = int32(-1)
	if l2 == v4 {
		v189 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v189
L2:
	;
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v18 = l0
	goto L5
L4:
	;
	v18 = int32(0)
	goto L5
L5:
	;
	if v18 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v189 = v14
	goto L1
L7:
	;
	goto L8
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if int32(0) < v23 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v189 = int32(1)
	goto L1
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v23
	v27 = int32(8)
	v28 = l0 + v27
	v30 = v10 + v27
	v32 = v10 + int32(4)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v38 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L9
L13:
	;
	if v163 != 0 {
		goto L48
	} else {
		goto L49
	}
L14:
	;
	v163 = int32(-132)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v42)), 0, 1))))
	if v38 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	switch v74 - int32(10) {
	case 0, 3:
		goto L30
	default:
		v104 = v72
		v105 = v73
		v106 = v74
		goto L29
	}
L18:
	;
	v72 = v38
	v73 = v42
	v74 = v44
	goto L17
L19:
	;
	goto L20
L20:
	;
	if v44 != int32(32) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v72 = v38
	v73 = v42
	v74 = v44
	goto L17
L22:
	;
	goto L23
L23:
	;
	v54 = v38
	v57 = v42
	goto L24
L24:
	;
	v59 = int32(1)
	v60 = v57 + v59
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+(l0+int32(9)))), 0, 1))))
	v64 = v54 - v59
	if base.Ui32(v64) < base.Ui32(int32(2)) {
		v72 = v64
		v73 = v60
		v74 = v62
		goto L17
	} else {
		goto L26
	}
L25:
	;
	v72 = v64
	v73 = v60
	v74 = v62
	goto L17
L26:
	;
	if v62 == int32(32) {
		v54 = v64
		v57 = v60
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v163 = v154
	goto L13
L29:
	;
	if v106 != int32(32) {
		v138 = v104
		v139 = v105
		goto L39
	} else {
		goto L40
	}
L30:
	;
	v79 = int32(1)
	v80 = v73 + v79
	v82 = v72 - v79
	if v82 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v94 != int32(10) {
		v154 = int32(-154)
		goto L28
	} else {
		goto L35
	}
L32:
	;
	v93 = v82
	v94 = v74
	v95 = v80
	goto L31
L33:
	;
	if v74 != int32(13) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v87 = int32(2)
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v80)), 0, 1))))
	v93 = v72 - v87
	v94 = v90
	v95 = v73 + v87
	goto L31
L35:
	;
	if v93 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v163 = int32(-132)
	goto L13
L37:
	;
	goto L38
L38:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v95)), 0, 1))))
	v104 = v93
	v105 = v95
	v106 = v103
	goto L29
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v139
	v154 = int32(0)
	goto L28
L40:
	;
	v112 = v104 - int32(1)
	if v112 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v163 = int32(-132)
	goto L13
L42:
	;
	goto L43
L43:
	;
	v121 = v112
	v122 = v105 + int32(1)
	goto L44
L44:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v122)), 0, 1))))
	if v127 != int32(32) {
		v138 = v121
		v139 = v122
		goto L39
	} else {
		goto L46
	}
L45:
	;
	v163 = int32(-132)
	goto L13
L46:
	;
	v130 = int32(1)
	v133 = v121 - v130
	if v133 != 0 {
		v121 = v133
		v122 = v122 + v130
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	if v163 == int32(-132) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v171
	v175 = F_Base64_Decode(m, v28, v171, l1, v10+int32(12))
	mBase = m.M
	if v175 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	v170 = int32(1)
	goto L53
L52:
	;
	v170 = int32(-1)
	goto L53
L53:
	;
	v189 = v170
	goto L1
L54:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v178
	goto L9
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v189 = v14
	goto L1
}
func F_wolfSSL_EVP_DigestFinalXOF(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v4 {
		v26 = v4
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v13 != 0 {
			v26 = int32(8796163)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v18 = v16 - int32(3)
			if base.Ui32(int32(14)) < base.Ui32(v18) {
				v26 = v4
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18<<(uint(int32(2))%32)+int32(18534248))), 0, 4)))
				v26 = v25
			}
		}
	}
	v29 = v8 + int32(12)
	v30 = int32(0)
	if v26 == v30 {
		v112 = v30
	} else {
		v37 = F_strcmp(m, v26, int32(8811604))
		mBase = m.M
		if v37 == int32(0) {
			v110 = int32(18524560)
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
			v112 = v111
		} else {
			v43 = F_strcmp(m, v26, int32(8817347))
			mBase = m.M
			if v43 == int32(0) {
				v110 = int32(18524572)
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
				v112 = v111
			} else {
				v49 = F_strcmp(m, v26, int32(8799805))
				mBase = m.M
				if v49 == int32(0) {
					v110 = int32(18524584)
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
					v112 = v111
				} else {
					v55 = F_strcmp(m, v26, int32(8813221))
					mBase = m.M
					if v55 == int32(0) {
						v110 = int32(18524596)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
						v112 = v111
					} else {
						v61 = F_strcmp(m, v26, int32(8810609))
						mBase = m.M
						if v61 == int32(0) {
							v110 = int32(18524608)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
							v112 = v111
						} else {
							v67 = F_strcmp(m, v26, int32(8812810))
							mBase = m.M
							if v67 == int32(0) {
								v110 = int32(18524620)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
								v112 = v111
							} else {
								v73 = F_strcmp(m, v26, int32(8816124))
								mBase = m.M
								if v73 == int32(0) {
									v110 = int32(18524632)
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
									v112 = v111
								} else {
									v79 = F_strcmp(m, v26, int32(8813249))
									mBase = m.M
									if v79 == int32(0) {
										v110 = int32(18524644)
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
										v112 = v111
									} else {
										v85 = F_strcmp(m, v26, int32(8810708))
										mBase = m.M
										if v85 == int32(0) {
											v110 = int32(18524656)
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
											v112 = v111
										} else {
											v91 = F_strcmp(m, v26, int32(8813240))
											mBase = m.M
											if v91 == int32(0) {
												v110 = int32(18524668)
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
												v112 = v111
											} else {
												v97 = F_strcmp(m, v26, int32(8810699))
												mBase = m.M
												if v97 == int32(0) {
													v110 = int32(18524680)
													v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
													v112 = v111
												} else {
													v103 = F_strcmp(m, v26, int32(8812829))
													mBase = m.M
													if v103 == int32(0) {
														v110 = int32(18524692)
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
														v112 = v111
													} else {
														v107 = F_strcmp(m, v26, int32(8816145))
														mBase = m.M
														if v107 != 0 {
															v112 = v30
														} else {
															v110 = int32(18524704)
															v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
															v112 = v111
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
	switch v112 - int32(3) {
	case 0:
		v116 = F_wc_Md5Final(m, l0, l1)
		mBase = m.M
		v117 = int32(0)
		v118 = base.B2i32(v116 == v117)
		if v29 == v117 {
			v179 = v118
			v181 = v179
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(16)
			v181 = v118
		}
	case 1:
		v123 = F_wc_ShaFinal(m, l0, l1)
		mBase = m.M
		v124 = int32(0)
		v125 = base.B2i32(v123 == v124)
		if v29 == v124 {
			v179 = v125
			v181 = v179
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(20)
			v181 = v125
		}
	case 2:
		v130 = F_wc_Sha224Final(m, l0, l1)
		mBase = m.M
		F_wc_Sha224Free(m, l0)
		mBase = m.M
		v132 = int32(0)
		v133 = base.B2i32(v130 == v132)
		if v29 == v132 {
			v179 = v133
			v181 = v179
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(28)
			v181 = v133
		}
	case 3:
		v138 = F_wc_Sha256Final(m, l0, l1)
		mBase = m.M
		F_wc_Sha224Free(m, l0)
		mBase = m.M
		v140 = int32(0)
		v141 = base.B2i32(v138 == v140)
		if v29 == v140 {
			v179 = v141
			v181 = v179
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(32)
			v181 = v141
		}
	case 4:
		v146 = F_wc_Sha384Final(m, l0, l1)
		mBase = m.M
		F_wc_Sha512Free(m, l0)
		mBase = m.M
		v148 = int32(0)
		v149 = base.B2i32(v146 == v148)
		if v29 == v148 {
			v179 = v149
			v181 = v179
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(48)
			v181 = v149
		}
	case 5:
		v154 = F_wc_Sha512Final(m, l0, l1)
		mBase = m.M
		F_wc_Sha512Free(m, l0)
		mBase = m.M
		v156 = int32(0)
		v157 = base.B2i32(v154 == v156)
		if v29 == v156 {
			v179 = v157
			v181 = v179
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(64)
			v181 = v157
		}
	default:
		v179 = int32(0)
		v181 = v179
	case 11, 12, 15, 16, 17:
		v179 = int32(-174)
		v181 = v179
	case 13:
		v162 = F_wc_Sha512_224Final(m, l0, l1)
		mBase = m.M
		F_wc_Sha512_224Free(m, l0)
		mBase = m.M
		v164 = int32(0)
		v165 = base.B2i32(v162 == v164)
		if v29 == v164 {
			v179 = v165
			v181 = v179
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(28)
			v181 = v165
		}
	case 14:
		v170 = F_wc_Sha512_256Final(m, l0, l1)
		mBase = m.M
		F_wc_Sha512_224Free(m, l0)
		mBase = m.M
		v172 = int32(0)
		v173 = base.B2i32(v170 == v172)
		if v29 == v172 {
			v179 = v173
			v181 = v179
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(32)
			v181 = v173
		}
	}
	m.G0 = v8 + int32(16)
	return v181
}
func F_wolfSSL_EVP_DigestSignInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v6 = int32(0)
	if l0 == v6 {
		v15 = v6
		return v15
	} else {
		if l4 == int32(0) {
			v15 = v6
			return v15
		} else {
			v11 = F_wolfSSL_evp_digest_pk_init(m, l0, l1, l2, l3, l4)
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v15 = v11
				return v15
			}
		}
	}
}
func F_wolfSSL_EVP_MD_CTX_free(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	if l0 != 0 {
		v2 = F_wolfSSL_EVP_MD_CTX_cleanup(m, l0)
		v3 = m.ExcPending
		if v3 != 0 {
			return
		} else {
			F_wolfSSL_Free(m, l0)
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_EVP_MD_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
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
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v7 = int32(20)
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8799805, 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		v35 = v11
		v36 = v12
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return v306
L5:
	;
	if v36-v35 == int32(0) {
		v306 = v7
		goto L4
	} else {
		goto L13
	}
L6:
	;
	goto L5
L7:
	;
	if v11 != v12 {
		v35 = v11
		v36 = v12
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v20 = l0 + int32(1)
	v21 = int32(8799806)
	goto L9
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == int32(0) {
		v35 = v24
		v36 = v25
		goto L6
	} else {
		goto L11
	}
L10:
	;
	v35 = v24
	v36 = v25
	goto L6
L11:
	;
	v28 = int32(1)
	if v24 == v25 {
		v20 = v20 + v28
		v21 = v21 + v28
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817347, 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v44 == int32(0) {
		v67 = v43
		v68 = v44
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v68-v67 == int32(0) {
		v306 = v7
		goto L4
	} else {
		goto L22
	}
L15:
	;
	goto L14
L16:
	;
	if v43 != v44 {
		v67 = v43
		v68 = v44
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v52 = l0 + int32(1)
	v53 = int32(8817348)
	goto L18
L18:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v57 == int32(0) {
		v67 = v56
		v68 = v57
		goto L15
	} else {
		goto L20
	}
L19:
	;
	v67 = v56
	v68 = v57
	goto L15
L20:
	;
	v60 = int32(1)
	if v56 == v57 {
		v52 = v52 + v60
		v53 = v53 + v60
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810609, 0, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v76 == int32(0) {
		v99 = v75
		v100 = v76
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v100-v99 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	goto L23
L25:
	;
	if v75 != v76 {
		v99 = v75
		v100 = v76
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v84 = l0 + int32(1)
	v85 = int32(8810610)
	goto L27
L27:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v89 == int32(0) {
		v99 = v88
		v100 = v89
		goto L24
	} else {
		goto L29
	}
L28:
	;
	v99 = v88
	v100 = v89
	goto L24
L29:
	;
	v92 = int32(1)
	if v88 == v89 {
		v84 = v84 + v92
		v85 = v85 + v92
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	return int32(32)
L32:
	;
	goto L33
L33:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8811604, 0, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v110 == int32(0) {
		v133 = v109
		v134 = v110
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v134-v133 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	goto L34
L36:
	;
	if v109 != v110 {
		v133 = v109
		v134 = v110
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v118 = l0 + int32(1)
	v119 = int32(8811605)
	goto L38
L38:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v123 == int32(0) {
		v133 = v122
		v134 = v123
		goto L35
	} else {
		goto L40
	}
L39:
	;
	v133 = v122
	v134 = v123
	goto L35
L40:
	;
	v126 = int32(1)
	if v122 == v123 {
		v118 = v118 + v126
		v119 = v119 + v126
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	return int32(16)
L43:
	;
	goto L44
L44:
	;
	v140 = int32(28)
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813221, 0, 1))))
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v145 == int32(0) {
		v168 = v144
		v169 = v145
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v169-v168 == int32(0) {
		v306 = v140
		goto L4
	} else {
		goto L53
	}
L46:
	;
	goto L45
L47:
	;
	if v144 != v145 {
		v168 = v144
		v169 = v145
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v153 = l0 + int32(1)
	v154 = int32(8813222)
	goto L49
L49:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v158 == int32(0) {
		v168 = v157
		v169 = v158
		goto L46
	} else {
		goto L51
	}
L50:
	;
	v168 = v157
	v169 = v158
	goto L46
L51:
	;
	v161 = int32(1)
	if v157 == v158 {
		v153 = v153 + v161
		v154 = v154 + v161
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812810, 0, 1))))
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v177 == int32(0) {
		v200 = v176
		v201 = v177
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v201-v200 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	goto L54
L56:
	;
	if v176 != v177 {
		v200 = v176
		v201 = v177
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v185 = l0 + int32(1)
	v186 = int32(8812811)
	goto L58
L58:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if v190 == int32(0) {
		v200 = v189
		v201 = v190
		goto L55
	} else {
		goto L60
	}
L59:
	;
	v200 = v189
	v201 = v190
	goto L55
L60:
	;
	v193 = int32(1)
	if v189 == v190 {
		v185 = v185 + v193
		v186 = v186 + v193
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	return int32(48)
L63:
	;
	goto L64
L64:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816124, 0, 1))))
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v211 == int32(0) {
		v234 = v210
		v235 = v211
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v235-v234 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	goto L65
L67:
	;
	if v210 != v211 {
		v234 = v210
		v235 = v211
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v219 = l0 + int32(1)
	v220 = int32(8816125)
	goto L69
L69:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	if v224 == int32(0) {
		v234 = v223
		v235 = v224
		goto L66
	} else {
		goto L71
	}
L70:
	;
	v234 = v223
	v235 = v224
	goto L66
L71:
	;
	v227 = int32(1)
	if v223 == v224 {
		v219 = v219 + v227
		v220 = v220 + v227
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	return int32(64)
L74:
	;
	goto L75
L75:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813249, 0, 1))))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v245 == int32(0) {
		v268 = v244
		v269 = v245
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v269-v268 == int32(0) {
		v306 = v140
		goto L4
	} else {
		goto L84
	}
L77:
	;
	goto L76
L78:
	;
	if v244 != v245 {
		v268 = v244
		v269 = v245
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v253 = l0 + int32(1)
	v254 = int32(8813250)
	goto L80
L80:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))))
	if v258 == int32(0) {
		v268 = v257
		v269 = v258
		goto L77
	} else {
		goto L82
	}
L81:
	;
	v268 = v257
	v269 = v258
	goto L77
L82:
	;
	v261 = int32(1)
	if v257 == v258 {
		v253 = v253 + v261
		v254 = v254 + v261
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v273 = int32(0)
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810708, 0, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v279 == v273 {
		v302 = v278
		v303 = v279
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v303-v302 != 0 {
		goto L93
	} else {
		goto L94
	}
L86:
	;
	goto L85
L87:
	;
	if v278 != v279 {
		v302 = v278
		v303 = v279
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v287 = l0 + int32(1)
	v288 = int32(8810709)
	goto L89
L89:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
	if v292 == int32(0) {
		v302 = v291
		v303 = v292
		goto L86
	} else {
		goto L91
	}
L90:
	;
	v302 = v291
	v303 = v292
	goto L86
L91:
	;
	v295 = int32(1)
	if v291 == v292 {
		v287 = v287 + v295
		v288 = v288 + v295
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v305 = v273
	goto L95
L94:
	;
	v305 = int32(32)
	goto L95
L95:
	;
	v306 = v305
	goto L4
}
func F_wolfSSL_EVP_PKEY_base_id(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v2 = int32(0)
	if l0 == v2 {
		v14 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v7 = v5 - int32(16)
		if base.Ui32(int32(12)) < base.Ui32(v7) {
			v14 = v2
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(15928168))), 0, 1))))
			v14 = v12
		}
	}
	return v14
}
func F_wolfSSL_EVP_PKEY_derive_set_peer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	if l0 == int32(0) {
		return int32(0)
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v5 != int32(256) {
			return int32(0)
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			F_wolfSSL_EVP_PKEY_free(m, v8)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				if l1 != 0 {
					v16 = int32(1)
					v18 = base.AtomicRmwAdd32(m, l1+int32(16), int32(0), v16)
					return v16
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return int32(0)
				}
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_print_public(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168, v168__h uint64
	_, _ = v168, v168__h
	var v169 int32
	_ = v169
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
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
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v350 int32
	_ = v350
	var v351, v351__h uint64
	_, _ = v351, v351__h
	var v352 int32
	_ = v352
	var v356, v356__h uint64
	_, _ = v356, v356__h
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v489 int64
	_ = v489
	var v491 int32
	_ = v491
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v537 int32
	_ = v537
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v634 int32
	_ = v634
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v690, v690__h uint64
	_, _ = v690, v690__h
	var v695, v695__h uint64
	_, _ = v695, v695__h
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v711, v711__h uint64
	_, _ = v711, v711__h
	var v716, v716__h uint64
	_, _ = v716, v716__h
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v756, v756__h uint64
	_, _ = v756, v756__h
	var v761, v761__h uint64
	_, _ = v761, v761__h
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v796 int32
	_ = v796
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v855, v855__h uint64
	_, _ = v855, v855__h
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v923 int32
	_ = v923
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v960 int32
	_ = v960
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v979 int64
	_ = v979
	var v981 int32
	_ = v981
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1010 int32
	_ = v1010
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1027 int32
	_ = v1027
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1069 int32
	_ = v1069
	var v1076 int32
	_ = v1076
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1124 int32
	_ = v1124
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1180, v1180__h uint64
	_, _ = v1180, v1180__h
	var v1185, v1185__h uint64
	_, _ = v1185, v1185__h
	var v1186 int32
	_ = v1186
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1199, v1199__h uint64
	_, _ = v1199, v1199__h
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1223 int32
	_ = v1223
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1235 int32
	_ = v1235
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1260 int32
	_ = v1260
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1268 int32
	_ = v1268
	var v1275 int32
	_ = v1275
	var v1280 int32
	_ = v1280
	var v1293 int32
	_ = v1293
	var v1297 int32
	_ = v1297
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1318 int32
	_ = v1318
	var v1323 int32
	_ = v1323
	var v1329 int32
	_ = v1329
	var v1332 int32
	_ = v1332
	var v1334 int32
	_ = v1334
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1343, v1343__h uint64
	_, _ = v1343, v1343__h
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1362, v1362__h uint64
	_, _ = v1362, v1362__h
	var v1364 int32
	_ = v1364
	var v1369, v1369__h uint64
	_, _ = v1369, v1369__h
	var v1371, v1371__h uint64
	_, _ = v1371, v1371__h
	var v1372, v1372__h uint64
	_, _ = v1372, v1372__h
	var v1373, v1373__h uint64
	_, _ = v1373, v1373__h
	var v1382 int32
	_ = v1382
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1412, v1412__h uint64
	_, _ = v1412, v1412__h
	var v1413, v1413__h uint64
	_, _ = v1413, v1413__h
	var v1445, v1445__h uint64
	_, _ = v1445, v1445__h
	var v1477, v1477__h uint64
	_, _ = v1477, v1477__h
	var v1509, v1509__h uint64
	_, _ = v1509, v1509__h
	var v1523, v1523__h uint64
	_, _ = v1523, v1523__h
	var v1526, v1526__h uint64
	_, _ = v1526, v1526__h
	var v1529, v1529__h uint64
	_, _ = v1529, v1529__h
	var v1532, v1532__h uint64
	_, _ = v1532, v1532__h
	var v1535, v1535__h uint64
	_, _ = v1535, v1535__h
	var v1538, v1538__h uint64
	_, _ = v1538, v1538__h
	var v1541, v1541__h uint64
	_, _ = v1541, v1541__h
	var v1544, v1544__h uint64
	_, _ = v1544, v1544__h
	var v1547, v1547__h uint64
	_, _ = v1547, v1547__h
	var v1550, v1550__h uint64
	_, _ = v1550, v1550__h
	var v1553, v1553__h uint64
	_, _ = v1553, v1553__h
	var v1556, v1556__h uint64
	_, _ = v1556, v1556__h
	var v1559, v1559__h uint64
	_, _ = v1559, v1559__h
	var v1562, v1562__h uint64
	_, _ = v1562, v1562__h
	var v1565, v1565__h uint64
	_, _ = v1565, v1565__h
	var v1568, v1568__h uint64
	_, _ = v1568, v1568__h
	var v1571, v1571__h uint64
	_, _ = v1571, v1571__h
	var v1573 int32
	_ = v1573
	var v1579 int32
	_ = v1579
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1639 int32
	_ = v1639
	var v1658 int32
	_ = v1658
	var v1664 int32
	_ = v1664
	var v1675 int32
	_ = v1675
	var v1688 int32
	_ = v1688
	var v1690 int32
	_ = v1690
	var v1698 int32
	_ = v1698
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1715 int32
	_ = v1715
	var v1720 int32
	_ = v1720
	var v1724 int32
	_ = v1724
	var v1729 int32
	_ = v1729
	var v1733 int32
	_ = v1733
	var v1738 int32
	_ = v1738
	var v1747 int32
	_ = v1747
	var v1756 int32
	_ = v1756
	var v1765 int32
	_ = v1765
	var v1767 int32
	_ = v1767
	var v1774 int32
	_ = v1774
	var v1779 int32
	_ = v1779
	var v1781 int32
	_ = v1781
	var v1785 int32
	_ = v1785
	var v1805 int32
	_ = v1805
	var v1810 int32
	_ = v1810
	var v1829 int32
	_ = v1829
	var v1830 int32
	_ = v1830
	var v1831 int32
	_ = v1831
	var v1835 int32
	_ = v1835
	var v1836, v1836__h uint64
	_, _ = v1836, v1836__h
	var v1841, v1841__h uint64
	_, _ = v1841, v1841__h
	var v1842 int32
	_ = v1842
	var v1845 int32
	_ = v1845
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1856 int32
	_ = v1856
	var v1863 int32
	_ = v1863
	var v1866 int32
	_ = v1866
	var v1869 int32
	_ = v1869
	var v1872 int32
	_ = v1872
	var v1875 int32
	_ = v1875
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1881 int32
	_ = v1881
	var v1885 int32
	_ = v1885
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1893, v1893__h uint64
	_, _ = v1893, v1893__h
	var v1909 int32
	_ = v1909
	var v1913 int32
	_ = v1913
	var v1919 int32
	_ = v1919
	var v1922 int32
	_ = v1922
	var v1924 int32
	_ = v1924
	var v1928 int32
	_ = v1928
	var v1941 int32
	_ = v1941
	var v1943 int32
	_ = v1943
	var v1946 int32
	_ = v1946
	var v1950 int32
	_ = v1950
	var v1952 int32
	_ = v1952
	var v1955 int32
	_ = v1955
	var v1957 int32
	_ = v1957
	var v1959 int32
	_ = v1959
	var v1968 int32
	_ = v1968
	var v1977 int32
	_ = v1977
	var v1982 int32
	_ = v1982
	var v1997 int32
	_ = v1997
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2005 int32
	_ = v2005
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2011 int32
	_ = v2011
	var v2014 int32
	_ = v2014
	var v2017 int32
	_ = v2017
	var v2022 int32
	_ = v2022
	var v2023 int32
	_ = v2023
	var v2024 int32
	_ = v2024
	var v2025 int32
	_ = v2025
	var v2028 int32
	_ = v2028
	var v2032 int32
	_ = v2032
	var v2033 int32
	_ = v2033
	var v2035 int32
	_ = v2035
	var v2037 int32
	_ = v2037
	var v2058 int32
	_ = v2058
	var v2059 int32
	_ = v2059
	var v2061 int32
	_ = v2061
	var v2063 int32
	_ = v2063
	var v2065 int32
	_ = v2065
	var v2068 int32
	_ = v2068
	var v2072 int32
	_ = v2072
	var v2079 int32
	_ = v2079
	var v2082 int32
	_ = v2082
	var v2093 int32
	_ = v2093
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2103 int32
	_ = v2103
	var v2107 int32
	_ = v2107
	var v2111 int32
	_ = v2111
	var v2117 int32
	_ = v2117
	var v2120 int32
	_ = v2120
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2147 int32
	_ = v2147
	var v2149 int32
	_ = v2149
	var v2155 int32
	_ = v2155
	var v2156 int32
	_ = v2156
	var v2159 int32
	_ = v2159
	var v2165 int32
	_ = v2165
	var v2167 int32
	_ = v2167
	var v2175 int32
	_ = v2175
	var v2177 int32
	_ = v2177
	var v2183 int32
	_ = v2183
	var v2184 int32
	_ = v2184
	var v2185 int32
	_ = v2185
	var v2190 int32
	_ = v2190
	var v2193 int32
	_ = v2193
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2207 int32
	_ = v2207
	var v2210 int32
	_ = v2210
	var v2211 int32
	_ = v2211
	var v2212 int32
	_ = v2212
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2220 int32
	_ = v2220
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2224 int32
	_ = v2224
	var v2225 int32
	_ = v2225
	var v2228 int32
	_ = v2228
	var v2235 int32
	_ = v2235
	var v2237 int32
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2239 int32
	_ = v2239
	var v2248 int32
	_ = v2248
	var v2257 int32
	_ = v2257
	var v2266 int32
	_ = v2266
	var v2272 int32
	_ = v2272
	var v2284 int32
	_ = v2284
	var v2285 int32
	_ = v2285
	var v2289 int32
	_ = v2289
	var v2303 int32
	_ = v2303
	var v2304, v2304__h uint64
	_, _ = v2304, v2304__h
	var v2309, v2309__h uint64
	_, _ = v2309, v2309__h
	var v2312 int32
	_ = v2312
	var v2313 int32
	_ = v2313
	var v2314 int32
	_ = v2314
	var v2318 int32
	_ = v2318
	var v2322 int32
	_ = v2322
	var v2329 int32
	_ = v2329
	var v2331 int32
	_ = v2331
	var v2333 int32
	_ = v2333
	var v2342 int32
	_ = v2342
	var v2343 int32
	_ = v2343
	var v2348 int32
	_ = v2348
	var v2351 int32
	_ = v2351
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2373 int32
	_ = v2373
	var v2376 int32
	_ = v2376
	var v2384 int32
	_ = v2384
	var v2392 int32
	_ = v2392
	var v2396 int32
	_ = v2396
	var v2400 int32
	_ = v2400
	var v2402 int32
	_ = v2402
	var v2403 int32
	_ = v2403
	var v2405 int32
	_ = v2405
	var v2407 int32
	_ = v2407
	var v2408 int32
	_ = v2408
	var v2416 int32
	_ = v2416
	var v2417 int32
	_ = v2417
	var v2421 int32
	_ = v2421
	var v2429 int32
	_ = v2429
	var v2431 int32
	_ = v2431
	var v2432 int32
	_ = v2432
	var v2440 int64
	_ = v2440
	var v2442 int32
	_ = v2442
	var v2449 int32
	_ = v2449
	var v2452 int32
	_ = v2452
	var v2453 int32
	_ = v2453
	var v2454 int32
	_ = v2454
	var v2459 int32
	_ = v2459
	var v2462 int32
	_ = v2462
	var v2463 int32
	_ = v2463
	var v2466 int32
	_ = v2466
	var v2471 int32
	_ = v2471
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2488 int32
	_ = v2488
	var v2498 int32
	_ = v2498
	var v2500 int32
	_ = v2500
	var v2509 int32
	_ = v2509
	var v2511 int32
	_ = v2511
	var v2521 int32
	_ = v2521
	var v2524 int32
	_ = v2524
	var v2530 int32
	_ = v2530
	var v2537 int32
	_ = v2537
	var v2542 int32
	_ = v2542
	var v2544 int32
	_ = v2544
	var v2551 int32
	_ = v2551
	var v2553 int32
	_ = v2553
	var v2561 int32
	_ = v2561
	var v2562 int32
	_ = v2562
	var v2563 int32
	_ = v2563
	var v2566 int32
	_ = v2566
	var v2567 int32
	_ = v2567
	var v2568 int32
	_ = v2568
	var v2570 int32
	_ = v2570
	var v2571 int32
	_ = v2571
	var v2574 int32
	_ = v2574
	var v2577 int32
	_ = v2577
	var v2585 int32
	_ = v2585
	var v2593 int32
	_ = v2593
	var v2594 int32
	_ = v2594
	var v2596 int32
	_ = v2596
	var v2597 int32
	_ = v2597
	var v2612 int32
	_ = v2612
	var v2615 int32
	_ = v2615
	var v2633 int32
	_ = v2633
	var v2635 int32
	_ = v2635
	var v2638 int32
	_ = v2638
	var v2639 int32
	_ = v2639
	var v2640 int32
	_ = v2640
	var v2644 int32
	_ = v2644
	var v2645, v2645__h uint64
	_, _ = v2645, v2645__h
	var v2650, v2650__h uint64
	_, _ = v2650, v2650__h
	var v2653 int32
	_ = v2653
	var v2654 int32
	_ = v2654
	var v2655 int32
	_ = v2655
	var v2658 int32
	_ = v2658
	var v2659 int32
	_ = v2659
	var v2663 int32
	_ = v2663
	var v2664, v2664__h uint64
	_, _ = v2664, v2664__h
	var v2669, v2669__h uint64
	_, _ = v2669, v2669__h
	var v2672 int32
	_ = v2672
	var v2673 int32
	_ = v2673
	var v2674 int32
	_ = v2674
	var v2677 int32
	_ = v2677
	var v2681 int32
	_ = v2681
	var v2682 int32
	_ = v2682
	var v2685 int32
	_ = v2685
	var v2686 int32
	_ = v2686
	var v2690 int32
	_ = v2690
	var v2691, v2691__h uint64
	_, _ = v2691, v2691__h
	var v2696, v2696__h uint64
	_, _ = v2696, v2696__h
	var v2699 int32
	_ = v2699
	var v2700 int32
	_ = v2700
	var v2701 int32
	_ = v2701
	var v2704 int32
	_ = v2704
	var v2705 int32
	_ = v2705
	var v2706 int32
	_ = v2706
	var v2711 int32
	_ = v2711
	var v2712 int32
	_ = v2712
	var v2715 int32
	_ = v2715
	var v2716 int32
	_ = v2716
	var v2720 int32
	_ = v2720
	var v2721, v2721__h uint64
	_, _ = v2721, v2721__h
	var v2726, v2726__h uint64
	_, _ = v2726, v2726__h
	var v2729 int32
	_ = v2729
	var v2730 int32
	_ = v2730
	var v2731 int32
	_ = v2731
	var v2734 int32
	_ = v2734
	var v2735 int32
	_ = v2735
	var v2736 int32
	_ = v2736
	var v2741 int32
	_ = v2741
	var v2742 int32
	_ = v2742
	var v2748 int32
	_ = v2748
	var v2756 int32
	_ = v2756
	var v2760 int32
	_ = v2760
	var v2785 int32
	_ = v2785
	var v2795 int32
	_ = v2795
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(10416)
	m.G0 = v13
	if l0 == v5 {
		v2795 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(10416)
	return v2795
L2:
	;
	if l1 == int32(0) {
		v2795 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = int32(0)
	if v21 < l2 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v24 = l2
	goto L6
L5:
	;
	v24 = v21
	goto L6
L6:
	;
	if int32(128) <= v24 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v27 = int32(128)
	goto L9
L8:
	;
	v27 = v24
	goto L9
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	switch v29 - int32(16) {
	case 0:
		goto L11
	default:
		v2795 = int32(-465)
		goto L1
	case 2:
		goto L10
	}
L10:
	;
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v1863 == int32(0) {
		v1885 = v5
		goto L316
	} else {
		goto L317
	}
L11:
	;
	v32 = int32(0)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v33 == v32 {
		v162 = v5
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
	v168, v168__h = 0x0, 0x0
	v169 = int32(0)
	base.Simd_p_v128_store(m, v13, v169, v168, v168__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10384, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10376, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10372, 4))) = v169
	base.Simd_p_v128_store(m, v13, int32(8320), v168, v168__h)
	base.Simd_p_v128_store(m, v13, int32(8304), v168, v168__h)
	v184 = v13 + int32(32)
	if v184 == v169 {
		goto L79
	} else {
		goto L80
	}
L13:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 1))))
	if v36&int32(1) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v33 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	goto L16
L16:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 4)))
	if v150 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L17:
	;
	if v147 != int32(1) {
		v162 = v5
		goto L12
	} else {
		goto L70
	}
L18:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v46 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L19:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 4)))
	if v43 != 0 {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v147 = int32(-1)
	goto L17
L22:
	;
	goto L21
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16488, 4))) = int32(0)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v74 != 0 {
		goto L32
	} else {
		goto L33
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16488, 4))) = int32(0)
	v147 = int32(-1)
	goto L17
L25:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v56 == int32(0) {
		goto L23
	} else {
		goto L29
	}
L26:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v49 == int32(0) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v52 = F_sp_copy(m, v49, v43)
	mBase = m.M
	if v52 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	if v59 == int32(0) {
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v64 = F_sp_copy(m, v59, v43+int32(2060))
	mBase = m.M
	if v64 == int32(0) {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	goto L24
L32:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v75 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	goto L34
L34:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	if v85 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16488, 4))) = int32(1)
	goto L34
L36:
	;
	v78 = F_sp_copy(m, v75, v43+int32(4120))
	mBase = m.M
	if v78 == int32(0) {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v147 = int32(-1)
	goto L17
L39:
	;
	goto L38
L40:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	if v96 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v88 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v91 = F_sp_copy(m, v88, v43+int32(6180))
	mBase = m.M
	if v91 == int32(0) {
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v147 = int32(-1)
	goto L17
L45:
	;
	goto L44
L46:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	if v107 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v99 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v102 = F_sp_copy(m, v99, v43+int32(8240))
	mBase = m.M
	if v102 == int32(0) {
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v147 = int32(-1)
	goto L17
L51:
	;
	goto L50
L52:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4)))
	if v118 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v110 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v113 = F_sp_copy(m, v110, v43+int32(10300))
	mBase = m.M
	if v113 == int32(0) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v147 = int32(-1)
	goto L17
L57:
	;
	goto L56
L58:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
	if v129 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L59:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	if v121 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v124 = F_sp_copy(m, v121, v43+int32(12360))
	mBase = m.M
	if v124 == int32(0) {
		goto L58
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v147 = int32(-1)
	goto L17
L63:
	;
	goto L62
L64:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 1))))
	v141 = int32(1)
	v142 = v140 | v141
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 1))) = uint8(v142)
	v147 = v141
	goto L17
L65:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v132 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v135 = F_sp_copy(m, v132, v43+int32(14420))
	mBase = m.M
	if v135 == int32(0) {
		goto L64
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v147 = int32(-1)
	goto L17
L69:
	;
	goto L68
L70:
	;
	goto L16
L71:
	;
	v156 = int32(0)
	if v156 < v155 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v155 = int32(-173)
	goto L71
L73:
	;
	goto L74
L74:
	;
	v154 = F_sp_unsigned_bin_size(m, v150)
	mBase = m.M
	v155 = v154
	goto L71
L75:
	;
	v159 = v155
	goto L77
L76:
	;
	v159 = v156
	goto L77
L77:
	;
	v162 = v159 << (uint(int32(3)) % 32)
	goto L12
L78:
	;
	if v197 != 0 {
		v2795 = v32
		goto L1
	} else {
		goto L82
	}
L79:
	;
	v197 = int32(-98)
	goto L78
L80:
	;
	goto L81
L81:
	;
	v188 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 2))) = uint16(v188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 4))) = v188
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 1))) = uint8(v188)
	v194 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 2, 2))) = uint16(v194)
	v197 = v188
	goto L78
L82:
	;
	v199 = v13 + int32(10384)
	v201 = v13 + int32(10376)
	v203 = v13 + int32(10408)
	v205 = v13 + int32(10372)
	v207 = v13 + int32(10380)
	v208 = int32(0)
	v213 = m.G0
	v215 = v213 - int32(272)
	m.G0 = v215
	v217 = int32(-173)
	if v199 == v208 {
		v300 = v217
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v2795 = v1856
	goto L1
L84:
	;
	if v300 != 0 {
		v1856 = v32
		goto L83
	} else {
		goto L116
	}
L85:
	;
	m.G0 = v215 + int32(272)
	goto L84
L86:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v223 = int32(0)
	base.MemoryFill(m, v215+int32(16), v223, int32(252))
	if v165 == v223 {
		v300 = v217
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v233 = F_GetASN_Items(m, int32(15938552), v215+int32(184), int32(3), int32(0), v165, v199, v164)
	mBase = m.M
	if v233 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 88, 4))) = int32(2)
	v242 = F_GetASN_Items(m, int32(15938528), v215+int32(16), int32(9), int32(1), v165, v199, v164)
	mBase = m.M
	v243 = v242
	goto L90
L89:
	;
	v243 = v208
	goto L90
L90:
	;
	v244 = int32(2025223203)
	if v243 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if v243 != 0 {
		v277 = v254
		goto L96
	} else {
		goto L97
	}
L92:
	;
	v254 = v243
	v255 = v244
	goto L91
L93:
	;
	goto L94
L94:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 97, 1))))
	if v245 == int32(0) {
		v254 = v243
		v255 = v244
		goto L91
	} else {
		goto L95
	}
L95:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 92, 4)))
	switch v250 - int32(2025223203) {
	case 0, 5:
		v254 = int32(0)
		v255 = v250
		goto L91
	default:
		v300 = int32(-140)
		goto L85
	}
L96:
	;
	if v277 != 0 {
		v300 = v277
		goto L85
	} else {
		goto L101
	}
L97:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 153, 1))))
	if v256 == int32(0) {
		v277 = v254
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v259 = int32(-140)
	if v255 != int32(2025223208) {
		v300 = v259
		goto L85
	} else {
		goto L99
	}
L99:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 125, 1))))
	if v262 != 0 {
		v300 = v259
		goto L85
	} else {
		goto L100
	}
L100:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 128, 4)))
	v264 = v165 + v263
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 136, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 132, 4)))
	v275 = F_DecodeRsaPssParams(m, v264, v265+(v266-v264), v215+int32(12), v215+int32(8), v215+int32(4))
	mBase = m.M
	v277 = v275
	goto L96
L101:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 224, 4)))
	if base.Ui32(int32(5)) < base.Ui32(v278) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	if v201 != 0 {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	if base.Ui32(v164) <= base.Ui32(v281) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v281)), 0, 1))))
	if v284 != int32(2) {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	v300 = int32(-143)
	goto L85
L106:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v289
	goto L108
L107:
	;
	goto L108
L108:
	;
	if v203 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v278
	goto L111
L110:
	;
	goto L111
L111:
	;
	if v205 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v292
	goto L114
L113:
	;
	goto L114
L114:
	;
	v294 = int32(0)
	if v207 == v294 {
		v300 = v294
		goto L85
	} else {
		goto L115
	}
L115:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = v297
	v300 = v294
	goto L85
L116:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
	v309, v309__h = 0x0, 0x0
	v310 = int32(0)
	base.Simd_p_v128_store(m, v13, v310, v309, v309__h)
	v312 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10415, 1))) = uint8(v312)
	if l2 <= v310 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v350 = int32(0)
	v352 = int32(8304)
	base.Simd_p_fx362(m, v13)
	v360 = v13 + v352
	v363 = F_strlen(m, v360)
	mBase = m.M
	v364 = F_wolfSSL_BIO_write(m, l0, v360, v363)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L121
	} else {
		goto L125
	}
L118:
	;
	v320 = v27 - int32(1)
	goto L119
L119:
	;
	v331 = F_wolfSSL_BIO_write(m, l0, v13+int32(10415), int32(1))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L117
L121:
	;
	return int32(0)
L122:
	;
	if v331 < int32(0) {
		goto L117
	} else {
		goto L123
	}
L123:
	;
	if v320 != 0 {
		v320 = v320 - int32(1)
		goto L119
	} else {
		goto L124
	}
L124:
	;
	goto L120
L125:
	;
	if v364 <= int32(0) {
		v1856 = v32
		goto L83
	} else {
		goto L126
	}
L126:
	;
	v369 = v13 + int32(32)
	if v369 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	if v380 != 0 {
		v1856 = v32
		goto L83
	} else {
		goto L131
	}
L128:
	;
	v380 = int32(-98)
	goto L127
L129:
	;
	goto L130
L130:
	;
	v373 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 1))) = uint8(v373)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 8, 4))) = v162
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 2))) = uint16(base.B2i32(v162 != v373))
	v380 = v373
	goto L127
L131:
	;
	v382 = v13 + int32(32)
	v391 = m.G0
	v392 = int32(-98)
	if v382 == int32(0) {
		v664 = v392
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if v682 != 0 {
		v1856 = v32
		goto L83
	} else {
		goto L181
	}
L133:
	;
	v682 = v664
	goto L132
L134:
	;
	if v13 == int32(0) {
		v664 = v392
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 2))))
	if v397 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v400 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v400)
	v682 = int32(0)
	goto L132
L137:
	;
	goto L138
L138:
	;
	if base.Ui32(int32(512)) < base.Ui32(v397) {
		v664 = v392
		goto L133
	} else {
		goto L139
	}
L139:
	;
	v415 = v391 - ((v397+int32(3))&int32(65535)<<(uint(int32(2))%32)+int32(15))&int32(524272)
	v416 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 2))))
	if base.Ui32(int32(512)) < base.Ui32(v416) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	if base.Ui32(v416) < base.Ui32(int32(513)) {
		goto L178
	} else {
		goto L179
	}
L141:
	;
	v422 = v416 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 2, 2))) = uint16(v422)
	v425 = v415 + int32(8)
	if v416 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 2))) = uint16(v416)
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 4, 1))) = uint8(v441)
	if v441 == int32(1) {
		goto L147
	} else {
		goto L148
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4))) = int32(0)
	goto L142
L144:
	;
	goto L145
L145:
	;
	v433 = v416 << (uint(int32(2)) % 32) & int32(65532)
	if v433 == int32(0) {
		goto L142
	} else {
		goto L146
	}
L146:
	;
	base.MemoryCopy(m, v425, v13+int32(40), v433)
	goto L142
L147:
	;
	v445 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v445)
	v449 = v13 + int32(1)
	goto L149
L148:
	;
	v449 = v13
	goto L149
L149:
	;
	v451 = v415 + int32(4)
	v452 = int32(0)
	v454 = v452
	v456 = v416
	v457 = v452
	goto L150
L150:
	;
	v465 = v456 & int32(65535)
	v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 2, 2))))
	if base.Ui32(v465) <= base.Ui32(v466) {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	v586 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449+v579)), 0, 1))) = uint8(v586)
	v591 = int32(base.Ui32(v457) >> (uint(int32(1)) % 32))
	if v591 != 0 {
		goto L171
	} else {
		goto L172
	}
L152:
	;
	goto L151
L153:
	;
	if v465 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	v558 = v454
	v560 = v456
	goto L155
L155:
	;
	v570 = v558 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449+v457)), 0, 1))) = uint8(v570)
	v573 = v457 + int32(1)
	if v560&int32(65535) != 0 {
		v454 = v558
		v456 = v560
		v457 = v573
		goto L150
	} else {
		goto L170
	}
L156:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 2))) = uint16(v549)
	v558 = v547
	v560 = v549
	goto L155
L157:
	;
	v470 = int32(0)
	v547 = v470
	v549 = v470
	goto L156
L158:
	;
	goto L159
L159:
	;
	v478 = int32(0)
	v480 = v451 + v465<<(uint(int32(2))%32)
	v481 = v465 + int32(1)
	goto L160
L160:
	;
	v489 = int64(32)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4)))
	v498 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v478)<<(uint(v489)%64)|base.I64_extend_i32_u(v491))*int64(429496729)) >> (uint(v489) % 64)))
	v501 = v498*int32(-10) + v491
	v502 = int32(10)
	v503 = base.I32_div_u_s(v501, v502)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4))) = v503 + v498
	v508 = v501 - v503*v502
	v511 = int32(1)
	v512 = v481 - v511
	if base.Ui32(v511) < base.Ui32(v512) {
		v478 = v508
		v480 = v480 - int32(4)
		v481 = v512
		goto L160
	} else {
		goto L162
	}
L161:
	;
	v515 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 2))))
	if v515 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	goto L161
L163:
	;
	v520 = v508 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449+v457)), 0, 1))) = uint8(v520)
	v579 = v457 + int32(1)
	goto L152
L164:
	;
	goto L165
L165:
	;
	v529 = v515
	v530 = v451 + v515<<(uint(int32(2))%32)
	goto L166
L166:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4)))
	if v537 != 0 {
		v547 = v508
		v549 = v529
		goto L156
	} else {
		goto L168
	}
L167:
	;
	v547 = v508
	v549 = int32(0)
	goto L156
L168:
	;
	if base.B2i32(v529 < int32(2)) == int32(0) {
		v529 = v529 - int32(1)
		v530 = v530 - int32(4)
		goto L166
	} else {
		goto L169
	}
L169:
	;
	goto L167
L170:
	;
	v579 = v573
	goto L152
L171:
	;
	v593 = int32(0)
	v600 = v593
	v602 = v449
	goto L174
L172:
	;
	v634 = v586
	goto L173
L173:
	;
	v642 = v449 + v634
	v643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 1))))
	v645 = v449 + (v457 - v634)
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 1))) = uint8(v646)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 1))) = uint8(v643)
	goto L140
L174:
	;
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 1))))
	v611 = v600 + (v449 + v457)
	v612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 1))) = uint8(v612)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 1))) = uint8(v610)
	v615 = int32(1)
	v616 = v602 + v615
	v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 1))))
	v619 = v611 - v615
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 1))) = uint8(v620)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 0, 1))) = uint8(v617)
	v623 = int32(2)
	v626 = v600 - v623
	if v593-(v591+int32(1))&int32(2147483646) != v626 {
		v600 = v626
		v602 = v602 + v623
		goto L174
	} else {
		goto L176
	}
L175:
	;
	if v457&int32(2) != 0 {
		goto L140
	} else {
		goto L177
	}
L176:
	;
	goto L175
L177:
	;
	v634 = int32(0) - v626
	goto L173
L178:
	;
	v661 = int32(0)
	goto L180
L179:
	;
	v661 = int32(-98)
	goto L180
L180:
	;
	v664 = v661
	goto L133
L181:
	;
	v683 = F_strlen(m, v13)
	mBase = m.M
	v684 = F_wolfSSL_BIO_write(m, l0, v13, v683)
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		goto L121
	} else {
		goto L182
	}
L182:
	;
	if v684 <= int32(0) {
		v1856 = v32
		goto L83
	} else {
		goto L183
	}
L183:
	;
	v689 = int32(0)
	v696 = int32(8304)
	base.Simd_p_fx363(m, v13)
	v699 = v13 + v696
	v702 = F_strlen(m, v699)
	mBase = m.M
	v703 = F_wolfSSL_BIO_write(m, l0, v699, v702)
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L121
	} else {
		goto L184
	}
L184:
	;
	if v703 <= int32(0) {
		v1856 = v32
		goto L83
	} else {
		goto L185
	}
L185:
	;
	v707 = F_Indent(m, l0, v27)
	mBase = m.M
	v708 = m.ExcPending
	if v708 != 0 {
		goto L121
	} else {
		goto L186
	}
L186:
	;
	v710 = int32(0)
	v717 = int32(8304)
	base.Simd_p_fx364(m, v13)
	v720 = v13 + v717
	v723 = F_strlen(m, v720)
	mBase = m.M
	v724 = F_wolfSSL_BIO_write(m, l0, v720, v723)
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L121
	} else {
		goto L187
	}
L187:
	;
	if v724 <= int32(0) {
		v1856 = v32
		goto L83
	} else {
		goto L188
	}
L188:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10376, 4)))
	v729 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 1))))
	if int32(0) <= v729 {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	v744 = int32(0)
	v748 = F_PrintHexWithColon(m, l0, v741, v742, v27+int32(4), int32(1))
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L121
	} else {
		goto L194
	}
L190:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4)))
	v741 = v728
	v742 = v732
	goto L189
L191:
	;
	goto L192
L192:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4)))
	v735 = v728 - int32(1)
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 1))))
	if v736 != 0 {
		v741 = v728
		v742 = v733
		goto L189
	} else {
		goto L193
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10376, 4))) = v735
	v739 = v733 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4))) = v739
	v741 = v735
	v742 = v739
	goto L189
L194:
	;
	if v748 == int32(0) {
		v1856 = v744
		goto L83
	} else {
		goto L195
	}
L195:
	;
	v752 = F_Indent(m, l0, v27)
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L121
	} else {
		goto L196
	}
L196:
	;
	v755 = int32(0)
	v762 = int32(8304)
	base.Simd_p_fx365(m, v13)
	v765 = v13 + v762
	v768 = F_strlen(m, v765)
	mBase = m.M
	v769 = F_wolfSSL_BIO_write(m, l0, v765, v768)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L121
	} else {
		goto L197
	}
L197:
	;
	if v769 <= int32(0) {
		v1856 = v744
		goto L83
	} else {
		goto L198
	}
L198:
	;
	v773 = int32(0)
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10380, 4)))
	if v774 == v773 {
		v845 = v773
		goto L199
	} else {
		goto L200
	}
L199:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
	v855, v855__h = 0x0, 0x0
	v856 = int32(0)
	base.Simd_p_v128_store(m, v13, v856, v855, v855__h)
	v859 = v13 + int32(32)
	if v859 == v856 {
		goto L212
	} else {
		goto L213
	}
L200:
	;
	v778 = v774 & int32(3)
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10372, 4)))
	v780 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v774) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v786 = v780
	goto L204
L202:
	;
	v815 = v780
	v816 = v773
	goto L203
L203:
	;
	v826 = v815 + v779
	v827 = v816
	v832 = v778
	goto L208
L204:
	;
	v796 = v786 + int32(4)
	if v774&int32(-4) != v796 {
		v786 = v796
		goto L204
	} else {
		goto L206
	}
L205:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796+v779-int32(4))), 0, 4)))
	v807 = int32(8)
	v811 = int32(base.Ui32((v801^base.I32_rotr(v801, int32(16)))&int32(-16711936))>>(uint(v807)%32)) ^ base.I32_rotr(v801, v807)
	if v778 == int32(0) {
		v845 = v811
		goto L199
	} else {
		goto L207
	}
L206:
	;
	goto L205
L207:
	;
	v815 = v796
	v816 = v811
	goto L203
L208:
	;
	v835 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 0, 1))))
	v838 = v835 | v827<<(uint(int32(8))%32)
	v839 = int32(1)
	v842 = v832 - v839
	if v842 != 0 {
		v826 = v826 + v839
		v827 = v838
		v832 = v842
		goto L208
	} else {
		goto L210
	}
L209:
	;
	v845 = v838
	goto L199
L210:
	;
	goto L209
L211:
	;
	if v870 != 0 {
		v1856 = v744
		goto L83
	} else {
		goto L215
	}
L212:
	;
	v870 = int32(-98)
	goto L211
L213:
	;
	goto L214
L214:
	;
	v863 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 4, 1))) = uint8(v863)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 8, 4))) = v845
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 2))) = uint16(base.B2i32(v845 != v863))
	v870 = v863
	goto L211
L215:
	;
	v872 = v13 + int32(32)
	v881 = m.G0
	v882 = int32(-98)
	if v872 == int32(0) {
		v1154 = v882
		goto L217
	} else {
		goto L218
	}
L216:
	;
	if v1172 != 0 {
		v1856 = v744
		goto L83
	} else {
		goto L265
	}
L217:
	;
	v1172 = v1154
	goto L216
L218:
	;
	if v13 == int32(0) {
		v1154 = v882
		goto L217
	} else {
		goto L219
	}
L219:
	;
	v887 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 2))))
	if v887 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v890 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v890)
	v1172 = int32(0)
	goto L216
L221:
	;
	goto L222
L222:
	;
	if base.Ui32(int32(512)) < base.Ui32(v887) {
		v1154 = v882
		goto L217
	} else {
		goto L223
	}
L223:
	;
	v905 = v881 - ((v887+int32(3))&int32(65535)<<(uint(int32(2))%32)+int32(15))&int32(524272)
	v906 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 2))))
	if base.Ui32(int32(512)) < base.Ui32(v906) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	if base.Ui32(v906) < base.Ui32(int32(513)) {
		goto L262
	} else {
		goto L263
	}
L225:
	;
	v912 = v906 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 2, 2))) = uint16(v912)
	v915 = v905 + int32(8)
	if v906 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 2))) = uint16(v906)
	v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 4, 1))) = uint8(v931)
	if v931 == int32(1) {
		goto L231
	} else {
		goto L232
	}
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 4))) = int32(0)
	goto L226
L228:
	;
	goto L229
L229:
	;
	v923 = v906 << (uint(int32(2)) % 32) & int32(65532)
	if v923 == int32(0) {
		goto L226
	} else {
		goto L230
	}
L230:
	;
	base.MemoryCopy(m, v915, v13+int32(40), v923)
	goto L226
L231:
	;
	v935 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v935)
	v939 = v13 + int32(1)
	goto L233
L232:
	;
	v939 = v13
	goto L233
L233:
	;
	v941 = v905 + int32(4)
	v942 = int32(0)
	v944 = v942
	v946 = v906
	v947 = v942
	goto L234
L234:
	;
	v955 = v946 & int32(65535)
	v956 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 2, 2))))
	if base.Ui32(v955) <= base.Ui32(v956) {
		goto L237
	} else {
		goto L238
	}
L235:
	;
	v1076 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939+v1069)), 0, 1))) = uint8(v1076)
	v1081 = int32(base.Ui32(v947) >> (uint(int32(1)) % 32))
	if v1081 != 0 {
		goto L255
	} else {
		goto L256
	}
L236:
	;
	goto L235
L237:
	;
	if v955 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L238:
	;
	v1048 = v944
	v1050 = v946
	goto L239
L239:
	;
	v1060 = v1048 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939+v947)), 0, 1))) = uint8(v1060)
	v1063 = v947 + int32(1)
	if v1050&int32(65535) != 0 {
		v944 = v1048
		v946 = v1050
		v947 = v1063
		goto L234
	} else {
		goto L254
	}
L240:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 2))) = uint16(v1039)
	v1048 = v1037
	v1050 = v1039
	goto L239
L241:
	;
	v960 = int32(0)
	v1037 = v960
	v1039 = v960
	goto L240
L242:
	;
	goto L243
L243:
	;
	v968 = int32(0)
	v970 = v941 + v955<<(uint(int32(2))%32)
	v971 = v955 + int32(1)
	goto L244
L244:
	;
	v979 = int64(32)
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 4)))
	v988 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v968)<<(uint(v979)%64)|base.I64_extend_i32_u(v981))*int64(429496729)) >> (uint(v979) % 64)))
	v991 = v988*int32(-10) + v981
	v992 = int32(10)
	v993 = base.I32_div_u_s(v991, v992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 4))) = v993 + v988
	v998 = v991 - v993*v992
	v1001 = int32(1)
	v1002 = v971 - v1001
	if base.Ui32(v1001) < base.Ui32(v1002) {
		v968 = v998
		v970 = v970 - int32(4)
		v971 = v1002
		goto L244
	} else {
		goto L246
	}
L245:
	;
	v1005 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 2))))
	if v1005 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	goto L245
L247:
	;
	v1010 = v998 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939+v947)), 0, 1))) = uint8(v1010)
	v1069 = v947 + int32(1)
	goto L236
L248:
	;
	goto L249
L249:
	;
	v1019 = v1005
	v1020 = v941 + v1005<<(uint(int32(2))%32)
	goto L250
L250:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 0, 4)))
	if v1027 != 0 {
		v1037 = v998
		v1039 = v1019
		goto L240
	} else {
		goto L252
	}
L251:
	;
	v1037 = v998
	v1039 = int32(0)
	goto L240
L252:
	;
	if base.B2i32(v1019 < int32(2)) == int32(0) {
		v1019 = v1019 - int32(1)
		v1020 = v1020 - int32(4)
		goto L250
	} else {
		goto L253
	}
L253:
	;
	goto L251
L254:
	;
	v1069 = v1063
	goto L236
L255:
	;
	v1083 = int32(0)
	v1090 = v1083
	v1092 = v939
	goto L258
L256:
	;
	v1124 = v1076
	goto L257
L257:
	;
	v1132 = v939 + v1124
	v1133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 0, 1))))
	v1135 = v939 + (v947 - v1124)
	v1136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 0, 1))) = uint8(v1136)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 1))) = uint8(v1133)
	goto L224
L258:
	;
	v1100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 1))))
	v1101 = v1090 + (v939 + v947)
	v1102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 1))) = uint8(v1102)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 0, 1))) = uint8(v1100)
	v1105 = int32(1)
	v1106 = v1092 + v1105
	v1107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 0, 1))))
	v1109 = v1101 - v1105
	v1110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 0, 1))) = uint8(v1110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 0, 1))) = uint8(v1107)
	v1113 = int32(2)
	v1116 = v1090 - v1113
	if v1083-(v1081+int32(1))&int32(2147483646) != v1116 {
		v1090 = v1116
		v1092 = v1092 + v1113
		goto L258
	} else {
		goto L260
	}
L259:
	;
	if v947&int32(2) != 0 {
		goto L224
	} else {
		goto L261
	}
L260:
	;
	goto L259
L261:
	;
	v1124 = int32(0) - v1116
	goto L257
L262:
	;
	v1151 = int32(0)
	goto L264
L263:
	;
	v1151 = int32(-98)
	goto L264
L264:
	;
	v1154 = v1151
	goto L217
L265:
	;
	v1173 = F_strlen(m, v13)
	mBase = m.M
	v1174 = F_wolfSSL_BIO_write(m, l0, v13, v1173)
	mBase = m.M
	v1175 = m.ExcPending
	if v1175 != 0 {
		goto L121
	} else {
		goto L266
	}
L266:
	;
	if v1174 <= int32(0) {
		v1856 = v744
		goto L83
	} else {
		goto L267
	}
L267:
	;
	v1179 = int32(0)
	v1186 = int32(8304)
	base.Simd_p_fx366(m, v13)
	v1189 = v13 + v1186
	v1192 = F_strlen(m, v1189)
	mBase = m.M
	v1193 = F_wolfSSL_BIO_write(m, l0, v1189, v1192)
	mBase = m.M
	v1194 = m.ExcPending
	if v1194 != 0 {
		goto L121
	} else {
		goto L268
	}
L268:
	;
	if v1193 <= int32(0) {
		v1856 = v744
		goto L83
	} else {
		goto L269
	}
L269:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
	v1199, v1199__h = 0x0, 0x0
	v1200 = int32(0)
	base.Simd_p_v128_store(m, v13, v1200, v1199, v1199__h)
	v1203 = v13 + int32(32)
	v1223 = int32(-98)
	if v1203 == v1200 {
		v1810 = v1223
		goto L271
	} else {
		goto L272
	}
L270:
	;
	if v1810 != 0 {
		v1856 = v744
		goto L83
	} else {
		goto L312
	}
L271:
	;
	goto L270
L272:
	;
	if v13 == int32(0) {
		v1810 = v1223
		goto L271
	} else {
		goto L273
	}
L273:
	;
	v1228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 0, 2))))
	if v1228 == int32(0) {
		goto L275
	} else {
		goto L276
	}
L274:
	;
	v1805 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 0, 1))) = uint8(v1805)
	v1810 = v1805
	goto L271
L275:
	;
	v1231 = int32(12336)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v1231)
	v1785 = v13 + int32(2)
	goto L274
L276:
	;
	goto L277
L277:
	;
	v1235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 4, 1))))
	if v1235 != int32(1) {
		goto L281
	} else {
		goto L282
	}
L278:
	;
	if v1664 <= int32(0) {
		v1785 = v1658
		goto L274
	} else {
		goto L308
	}
L279:
	;
	v1332 = int32(3)
	v1334 = v1311 + int32(4)
	if base.Ui32(v1332) <= base.Ui32(v1334) {
		goto L295
	} else {
		goto L296
	}
L280:
	;
	v1268 = int32(24)
	v1275 = v1262
	v1280 = v1263
	goto L285
L281:
	;
	v1239 = v13 + int32(40)
	v1241 = v1228 - int32(1)
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1239+v1241<<(uint(int32(2))%32))), 0, 4)))
	v1260 = v13
	v1262 = v1241
	v1263 = v1245
	v1264 = v1239
	goto L280
L282:
	;
	goto L283
L283:
	;
	v1246 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v1246)
	v1249 = v13 + int32(40)
	v1250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 0, 2))))
	v1251 = int32(1)
	v1252 = v1250 - v1251
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249+v1252<<(uint(int32(2))%32))), 0, 4)))
	v1258 = v13 + v1251
	if v1250 != 0 {
		v1260 = v1258
		v1262 = v1252
		v1263 = v1256
		v1264 = v1249
		goto L280
	} else {
		goto L284
	}
L284:
	;
	v1311 = int32(24)
	v1312 = v1258
	v1318 = v1252
	v1323 = v1256
	v1329 = v1249
	goto L279
L285:
	;
	if int32(base.Ui32(v1280)>>(uint(v1268)%32))&int32(255) != 0 {
		v1311 = v1268
		v1312 = v1260
		v1318 = v1275
		v1323 = v1280
		v1329 = v1264
		goto L279
	} else {
		goto L287
	}
L286:
	;
	if v1301 < int32(4) {
		v1658 = v1260
		v1664 = v1299
		v1675 = v1264
		goto L278
	} else {
		goto L292
	}
L287:
	;
	if v1268 != 0 {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1299 = v1275
	v1300 = v1280
	v1301 = v1268
	goto L290
L289:
	;
	v1293 = v1275 - int32(1)
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(40)+v1293<<(uint(int32(2))%32))), 0, 4)))
	v1299 = v1293
	v1300 = v1297
	v1301 = int32(24)
	goto L290
L290:
	;
	v1302 = int32(8)
	v1303 = v1301 - v1302
	if base.B2i32(v1302 <= v1301)&base.B2i32(int32(0) <= v1299) != 0 {
		v1268 = v1303
		v1275 = v1299
		v1280 = v1300
		goto L285
	} else {
		goto L291
	}
L291:
	;
	goto L286
L292:
	;
	v1311 = v1303
	v1312 = v1260
	v1318 = v1299
	v1323 = v1300
	v1329 = v1264
	goto L279
L293:
	;
	v1658 = v1639
	v1664 = v1318
	v1675 = v1329
	goto L278
L294:
	;
	v1604 = v1583
	v1605 = v1584
	goto L305
L295:
	;
	v1337 = v1332
	goto L297
L296:
	;
	v1337 = v1334
	goto L297
L297:
	;
	v1340 = v1311 - v1337 + int32(7)
	if base.Ui32(v1340) < base.Ui32(int32(60)) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1583 = v1334
	v1584 = v1312
	goto L294
L299:
	;
	goto L300
L300:
	;
	v1343, v1343__h = base.Simd_p_i32x4_splat(v1334)
	v1352 = int32(2)
	v1355 = int32(base.Ui32(v1340)>>(uint(v1352)%32)) + int32(1)
	v1357 = v1355 & int32(2147483632)
	v1358 = v1312 + v1357
	v1362, v1362__h = base.Simd_p_i32x4_splat(v1323)
	v1364 = v1312
	v1369, v1369__h = base.Simd_p_i32x4_add(v1343, v1343__h, 0xfffffffc00000000, 0xfffffff4fffffff8)
	v1371, v1371__h = base.Simd_p_i32x4_add(v1343, v1343__h, 0xffffffccffffffd0, 0xffffffc4ffffffc8)
	v1372, v1372__h = base.Simd_p_i32x4_add(v1343, v1343__h, 0xffffffdcffffffe0, 0xffffffd4ffffffd8)
	v1373, v1373__h = base.Simd_p_i32x4_add(v1343, v1343__h, 0xffffffecfffffff0, 0xffffffe4ffffffe8)
	v1382 = v1357
	goto L301
L301:
	;
	v1384 = int32(15988896)
	v1385 = int32(0)
	v1386 = base.Simd_p_i32x4_extract_lane(v1362, v1362__h, v1385)
	v1391 = int32(1)
	v1392 = base.Simd_p_i32x4_extract_lane(v1362, v1362__h, v1391)
	v1398 = int32(2)
	v1399 = base.Simd_p_i32x4_extract_lane(v1362, v1362__h, v1398)
	v1405 = int32(3)
	v1406 = base.Simd_p_i32x4_extract_lane(v1362, v1362__h, v1405)
	v1412, v1412__h = 0xf0000000f, 0xf0000000f
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v1386) >> (uint(base.Simd_p_i32x4_extract_lane(v1371, v1371__h, v1385)) % 32)))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v1391, int32(base.Ui32(v1392)>>(uint(base.Simd_p_i32x4_extract_lane(v1371, v1371__h, v1391))%32)))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v1398, int32(base.Ui32(v1399)>>(uint(base.Simd_p_i32x4_extract_lane(v1371, v1371__h, v1398))%32)))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v1405, int32(base.Ui32(v1406)>>(uint(base.Simd_p_i32x4_extract_lane(v1371, v1371__h, v1405))%32)))
	v1413, v1413__h = base.Simd_p_v128_and(__sv1, __sv1__h, v1412, v1412__h)
	__sv8, __sv8__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v1386) >> (uint(base.Simd_p_i32x4_extract_lane(v1372, v1372__h, v1385)) % 32)))
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v1391, int32(base.Ui32(v1392)>>(uint(base.Simd_p_i32x4_extract_lane(v1372, v1372__h, v1391))%32)))
	__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v1398, int32(base.Ui32(v1399)>>(uint(base.Simd_p_i32x4_extract_lane(v1372, v1372__h, v1398))%32)))
	__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v1405, int32(base.Ui32(v1406)>>(uint(base.Simd_p_i32x4_extract_lane(v1372, v1372__h, v1405))%32)))
	v1445, v1445__h = base.Simd_p_v128_and(__sv5, __sv5__h, v1412, v1412__h)
	__sv12, __sv12__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v1386) >> (uint(base.Simd_p_i32x4_extract_lane(v1373, v1373__h, v1385)) % 32)))
	__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v1391, int32(base.Ui32(v1392)>>(uint(base.Simd_p_i32x4_extract_lane(v1373, v1373__h, v1391))%32)))
	__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v1398, int32(base.Ui32(v1399)>>(uint(base.Simd_p_i32x4_extract_lane(v1373, v1373__h, v1398))%32)))
	__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v1405, int32(base.Ui32(v1406)>>(uint(base.Simd_p_i32x4_extract_lane(v1373, v1373__h, v1405))%32)))
	v1477, v1477__h = base.Simd_p_v128_and(__sv9, __sv9__h, v1412, v1412__h)
	__sv16, __sv16__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v1386) >> (uint(base.Simd_p_i32x4_extract_lane(v1369, v1369__h, v1385)) % 32)))
	__sv15, __sv15__h = base.Simd_p_i32x4_replace_lane(__sv16, __sv16__h, v1391, int32(base.Ui32(v1392)>>(uint(base.Simd_p_i32x4_extract_lane(v1369, v1369__h, v1391))%32)))
	__sv14, __sv14__h = base.Simd_p_i32x4_replace_lane(__sv15, __sv15__h, v1398, int32(base.Ui32(v1399)>>(uint(base.Simd_p_i32x4_extract_lane(v1369, v1369__h, v1398))%32)))
	__sv13, __sv13__h = base.Simd_p_i32x4_replace_lane(__sv14, __sv14__h, v1405, int32(base.Ui32(v1406)>>(uint(base.Simd_p_i32x4_extract_lane(v1369, v1369__h, v1405))%32)))
	v1509, v1509__h = base.Simd_p_v128_and(__sv13, __sv13__h, v1412, v1412__h)
	v1523, v1523__h = base.Simd_p_v128_load8_splat(m, v1384+base.Simd_p_i32x4_extract_lane(v1509, v1509__h, v1385), v1385)
	v1526, v1526__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1509, v1509__h, v1391), v1385, v1391, v1523, v1523__h)
	v1529, v1529__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1509, v1509__h, v1398), v1385, v1398, v1526, v1526__h)
	v1532, v1532__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1509, v1509__h, v1405), v1385, v1405, v1529, v1529__h)
	v1535, v1535__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1477, v1477__h, v1385), v1385, int32(4), v1532, v1532__h)
	v1538, v1538__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1477, v1477__h, v1391), v1385, int32(5), v1535, v1535__h)
	v1541, v1541__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1477, v1477__h, v1398), v1385, int32(6), v1538, v1538__h)
	v1544, v1544__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1477, v1477__h, v1405), v1385, int32(7), v1541, v1541__h)
	v1547, v1547__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1445, v1445__h, v1385), v1385, int32(8), v1544, v1544__h)
	v1550, v1550__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1445, v1445__h, v1391), v1385, int32(9), v1547, v1547__h)
	v1553, v1553__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1445, v1445__h, v1398), v1385, int32(10), v1550, v1550__h)
	v1556, v1556__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1445, v1445__h, v1405), v1385, int32(11), v1553, v1553__h)
	v1559, v1559__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1413, v1413__h, v1385), v1385, int32(12), v1556, v1556__h)
	v1562, v1562__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1413, v1413__h, v1391), v1385, int32(13), v1559, v1559__h)
	v1565, v1565__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1413, v1413__h, v1398), v1385, int32(14), v1562, v1562__h)
	v1568, v1568__h = base.Simd_p_v128_load8_lane(m, v1384+base.Simd_p_i32x4_extract_lane(v1413, v1413__h, v1405), v1385, int32(15), v1565, v1565__h)
	base.Simd_p_v128_store(m, v1364, v1385, v1568, v1568__h)
	v1571, v1571__h = 0xffffffc0ffffffc0, 0xffffffc0ffffffc0
	v1573 = int32(16)
	v1579 = v1382 - v1573
	if v1579 != 0 {
		v1364 = v1364 + v1573
		v1369, v1369__h = base.Simd_p_i32x4_add(v1369, v1369__h, v1571, v1571__h)
		v1371, v1371__h = base.Simd_p_i32x4_add(v1371, v1371__h, v1571, v1571__h)
		v1372, v1372__h = base.Simd_p_i32x4_add(v1372, v1372__h, v1571, v1571__h)
		v1373, v1373__h = base.Simd_p_i32x4_add(v1373, v1373__h, v1571, v1571__h)
		v1382 = v1579
		goto L301
	} else {
		goto L303
	}
L302:
	;
	if v1357 == v1355 {
		v1639 = v1358
		goto L293
	} else {
		goto L304
	}
L303:
	;
	goto L302
L304:
	;
	v1583 = v1334 - v1357<<(uint(v1352)%32)
	v1584 = v1358
	goto L294
L305:
	;
	v1628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1323)>>(uint(v1604)%32))&int32(15)+int32(15988896))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1605)), 0, 1))) = uint8(v1628)
	v1631 = v1605 + int32(1)
	if base.Ui32(int32(3)) < base.Ui32(v1604) {
		v1604 = v1604 - int32(4)
		v1605 = v1631
		goto L305
	} else {
		goto L307
	}
L306:
	;
	v1639 = v1631
	goto L293
L307:
	;
	goto L306
L308:
	;
	v1688 = v1658
	v1690 = v1664<<(uint(int32(2))%32) + v1675 - int32(4)
	v1698 = v1664 + int32(1)
	goto L309
L309:
	;
	v1710 = int32(15988896)
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1690)), 0, 4)))
	v1712 = int32(15)
	v1715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+v1711&v1712)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688+int32(7))), 0, 1))) = uint8(v1715)
	v1720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(base.Ui32(v1711)>>(uint(int32(28))%32)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 0, 1))) = uint8(v1720)
	v1724 = int32(4)
	v1729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(base.Ui32(v1711)>>(uint(v1724)%32))&v1712)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688+int32(6))), 0, 1))) = uint8(v1729)
	v1733 = int32(8)
	v1738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(base.Ui32(v1711)>>(uint(v1733)%32))&v1712)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688+int32(5))), 0, 1))) = uint8(v1738)
	v1747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(base.Ui32(v1711)>>(uint(int32(12))%32))&v1712)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688+v1724)), 0, 1))) = uint8(v1747)
	v1756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(base.Ui32(v1711)>>(uint(int32(16))%32))&v1712)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688+int32(3))), 0, 1))) = uint8(v1756)
	v1765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(base.Ui32(v1711)>>(uint(int32(20))%32))&v1712)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688+int32(2))), 0, 1))) = uint8(v1765)
	v1767 = int32(1)
	v1774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(base.Ui32(v1711)>>(uint(int32(24))%32))&v1712)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688+v1767)), 0, 1))) = uint8(v1774)
	v1779 = v1688 + v1733
	v1781 = v1698 - v1767
	if base.Ui32(v1767) < base.Ui32(v1781) {
		v1688 = v1779
		v1690 = v1690 - v1724
		v1698 = v1781
		goto L309
	} else {
		goto L311
	}
L310:
	;
	v1785 = v1779
	goto L274
L311:
	;
	goto L310
L312:
	;
	v1829 = F_strlen(m, v13)
	mBase = m.M
	v1830 = F_wolfSSL_BIO_write(m, l0, v13, v1829)
	mBase = m.M
	v1831 = m.ExcPending
	if v1831 != 0 {
		goto L121
	} else {
		goto L313
	}
L313:
	;
	if v1830 <= int32(0) {
		v1856 = v744
		goto L83
	} else {
		goto L314
	}
L314:
	;
	v1835 = int32(0)
	v1842 = int32(8304)
	base.Simd_p_fx367(m, v13)
	v1845 = v13 + v1842
	v1848 = F_strlen(m, v1845)
	mBase = m.M
	v1849 = F_wolfSSL_BIO_write(m, l0, v1845, v1848)
	mBase = m.M
	v1850 = m.ExcPending
	if v1850 != 0 {
		goto L121
	} else {
		goto L315
	}
L315:
	;
	v1856 = base.B2i32(int32(0) < v1849)
	goto L83
L316:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1888 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4))) = v1888
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10400, 8))) = int64(0)
	v1893, v1893__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(10384), v1893, v1893__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10380, 4))) = v1888
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10376, 4))) = v1888
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10372, 4))) = v1888
	base.Simd_p_v128_store(m, v13, int32(16), v1893, v1893__h)
	base.Simd_p_v128_store(m, v13, v1888, v1893, v1893__h)
	v1909 = v13 + int32(8304)
	if v1909 == v1888 {
		goto L327
	} else {
		goto L328
	}
L317:
	;
	v1866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 12, 4)))
	if v1866 == int32(0) {
		v1885 = v5
		goto L316
	} else {
		goto L318
	}
L318:
	;
	v1869 = int32(0)
	if v1866 == v1869 {
		v1877 = v1869
		goto L320
	} else {
		goto L321
	}
L319:
	;
	v1878 = int32(0)
	if v1878 < v1877 {
		goto L323
	} else {
		goto L324
	}
L320:
	;
	goto L319
L321:
	;
	v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 16, 4)))
	if v1872 == int32(0) {
		v1877 = v1869
		goto L320
	} else {
		goto L322
	}
L322:
	;
	v1875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1872)), 0, 4)))
	v1877 = v1875
	goto L320
L323:
	;
	v1881 = v1877
	goto L325
L324:
	;
	v1881 = v1878
	goto L325
L325:
	;
	v1885 = v1881 << (uint(int32(3)) % 32)
	goto L316
L326:
	;
	if v1922 != 0 {
		v2795 = v1888
		goto L1
	} else {
		goto L330
	}
L327:
	;
	v1922 = int32(-98)
	goto L326
L328:
	;
	goto L329
L329:
	;
	v1913 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 0, 2))) = uint16(v1913)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 8, 4))) = v1913
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 4, 1))) = uint8(v1913)
	v1919 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 2, 2))) = uint16(v1919)
	v1922 = v1913
	goto L326
L330:
	;
	v1924 = v13 + int32(32)
	if v1924 == int32(0) {
		goto L332
	} else {
		goto L333
	}
L331:
	;
	if v1946 == int32(0) {
		goto L338
	} else {
		goto L339
	}
L332:
	;
	v1946 = int32(-173)
	goto L331
L333:
	;
	goto L334
L334:
	;
	v1928 = int32(0)
	base.MemoryFill(m, v1924, v1928, int32(8272))
	v1941 = F_sp_init_multi(m, v13+int32(6240), v13+int32(56), v13+int32(2116), v13+int32(4176), v1928, v1928)
	mBase = m.M
	if v1941 != 0 {
		goto L335
	} else {
		goto L336
	}
L335:
	;
	v1946 = int32(-125)
	goto L331
L336:
	;
	goto L337
L337:
	;
	v1943 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1924)), 20, 4))) = v1943
	v1946 = v1943
	goto L331
L338:
	;
	v1950 = v13 + int32(10380)
	v1952 = v13 + int32(32)
	v1955 = m.G0
	v1957 = v1955 - int32(240)
	m.G0 = v1957
	v1959 = int32(-173)
	if v1887 == int32(0) {
		v2028 = v1959
		goto L343
	} else {
		goto L344
	}
L339:
	;
	v2785 = v1888
	goto L340
L340:
	;
	v2795 = v2785
	goto L1
L341:
	;
	if v13+int32(32) != 0 {
		goto L550
	} else {
		goto L551
	}
L342:
	;
	if v2028 != 0 {
		v2760 = v1888
		goto L341
	} else {
		goto L363
	}
L343:
	;
	m.G0 = v1957 + int32(240)
	goto L342
L344:
	;
	if v1950 == int32(0) {
		v2028 = v1959
		goto L343
	} else {
		goto L345
	}
L345:
	;
	if v1952 == int32(0) {
		v2028 = v1959
		goto L343
	} else {
		goto L346
	}
L346:
	;
	if v1886 == int32(0) {
		v2028 = v1959
		goto L343
	} else {
		goto L347
	}
L347:
	;
	v1968 = int32(0)
	base.MemoryFill(m, v1957, v1968, int32(168))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 100, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 68, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 64, 4))) = int32(15937998)
	v1977 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 80, 1))) = uint8(v1977)
	v1982 = F_GetASN_Items(m, int32(15940080), v1957, v1977, int32(1), v1887, v1950, v1886)
	mBase = m.M
	if v1982 == v1968 {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	v2005 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2004)), 25, 1))))
	if v2005 == int32(0) {
		goto L355
	} else {
		goto L356
	}
L349:
	;
	v2003 = v1957 + int32(140)
	v2004 = v1957 + int32(84)
	goto L348
L350:
	;
	goto L351
L351:
	;
	base.MemoryFill(m, v1957, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 128, 4))) = int32(3)
	v1997 = F_GetASN_Items(m, int32(15940048), v1957, int32(8), int32(1), v1887, v1950, v1886)
	mBase = m.M
	if v1997 != 0 {
		goto L352
	} else {
		goto L353
	}
L352:
	;
	v2028 = int32(-140)
	goto L343
L353:
	;
	goto L354
L354:
	;
	v2003 = v1957 + int32(196)
	v2004 = v1957 + int32(112)
	goto L348
L355:
	;
	v2028 = int32(-140)
	goto L343
L356:
	;
	goto L357
L357:
	;
	v2009 = int32(-144)
	v2010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2004)), 20, 4)))
	v2011 = int32(0)
	v2014 = F_wc_ecc_get_oid(m, v2010, v2011, v1957+int32(236))
	mBase = m.M
	if v2014 < v2011 {
		v2028 = v2009
		goto L343
	} else {
		goto L358
	}
L358:
	;
	v2017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 236, 4)))
	if v2017 == int32(0) {
		v2028 = v2009
		goto L343
	} else {
		goto L359
	}
L359:
	;
	v2022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2003)), 8, 4)))
	v2023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2003)), 12, 4)))
	v2024 = F_wc_ecc_import_x963_ex(m, v2022, v2023, v1952, v2014)
	mBase = m.M
	if v2024 != 0 {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v2025 = int32(-171)
	goto L362
L361:
	;
	v2025 = int32(0)
	goto L362
L362:
	;
	v2028 = v2025
	goto L343
L363:
	;
	v2032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
	v2033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2032)), 44, 4)))
	v2035 = v13 + int32(10376)
	v2037 = v13 + int32(10372)
	if v2033 <= int32(2131000839) {
		goto L369
	} else {
		goto L370
	}
L364:
	;
	if v2065 <= int32(0) {
		v2760 = v1888
		goto L341
	} else {
		goto L385
	}
L365:
	;
	if v2037 != 0 {
		goto L379
	} else {
		goto L380
	}
L366:
	;
	v2058 = int32(18535420)
	goto L365
L367:
	;
	v2058 = int32(18535472)
	goto L365
L368:
	;
	v2065 = int32(-174)
	goto L364
L369:
	;
	if v2033 == int32(0) {
		goto L372
	} else {
		goto L373
	}
L370:
	;
	goto L371
L371:
	;
	switch v2033 - int32(2131000840) {
	case 0:
		goto L367
	case 1:
		goto L366
	case 2:
		v2058 = int32(18535264)
		goto L365
	default:
		goto L368
	}
L372:
	;
	v2065 = int32(-173)
	goto L364
L373:
	;
	goto L374
L374:
	;
	if v2033 != int32(1229554967) {
		goto L375
	} else {
		goto L376
	}
L375:
	;
	if v2033 != int32(1246332183) {
		goto L368
	} else {
		goto L378
	}
L376:
	;
	goto L377
L377:
	;
	v2058 = int32(18535368)
	goto L365
L378:
	;
	v2058 = int32(18535316)
	goto L365
L379:
	;
	v2059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2058)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037)), 0, 4))) = v2059
	goto L381
L380:
	;
	goto L381
L381:
	;
	if v2035 != 0 {
		goto L382
	} else {
		goto L383
	}
L382:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2058)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2035)), 0, 4))) = v2061
	goto L384
L383:
	;
	goto L384
L384:
	;
	v2063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2058)), 4, 4)))
	v2065 = v2063
	goto L364
L385:
	;
	v2068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10372, 4)))
	if v2068 == int32(0) {
		v2760 = v1888
		goto L341
	} else {
		goto L386
	}
L386:
	;
	v2072 = v2065 - int32(1)
	if base.Ui32(int32(26)) < base.Ui32(v2072) {
		v2760 = v1888
		goto L341
	} else {
		goto L387
	}
L387:
	;
	v2079 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2072<<(uint(int32(1))%32)+int32(15928232))), 0, 2))))
	v2082 = int32(-2160)
	goto L391
L388:
	;
	switch v2079 - int32(708) {
	case 0:
		goto L410
	case 1:
		v2147 = int32(8820074)
		goto L403
	case 2:
		goto L416
	case 3:
		goto L409
	case 4:
		goto L408
	case 5:
		goto L414
	case 6:
		goto L407
	case 7:
		goto L412
	case 8:
		goto L411
	default:
		goto L417
	}
L389:
	;
	v2123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082+int32(18529416))), 12, 4)))
	v2124 = v2123
	goto L388
L390:
	;
	v2120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082+int32(18529396))), 12, 4)))
	v2124 = v2120
	goto L388
L391:
	;
	v2093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082+int32(18529376))), 0, 4)))
	if v2079 == v2093 {
		goto L393
	} else {
		goto L394
	}
L392:
	;
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082+int32(18529436))), 12, 4)))
	v2124 = v2117
	goto L388
L393:
	;
	v2097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082+int32(18529376))), 12, 4)))
	v2124 = v2097
	goto L388
L394:
	;
	goto L395
L395:
	;
	v2098 = int32(0)
	if v2082 == v2098 {
		v2124 = v2098
		goto L388
	} else {
		goto L396
	}
L396:
	;
	v2103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082+int32(18529396))), 0, 4)))
	if v2103 == v2079 {
		goto L390
	} else {
		goto L397
	}
L397:
	;
	v2107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082+int32(18529416))), 0, 4)))
	if v2107 == v2079 {
		goto L389
	} else {
		goto L398
	}
L398:
	;
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082+int32(18529436))), 0, 4)))
	if v2079 != v2111 {
		goto L399
	} else {
		goto L400
	}
L399:
	;
	v2082 = v2082 + int32(80)
	goto L391
L400:
	;
	goto L401
L401:
	;
	goto L392
L402:
	;
	if v2149 == int32(0) {
		v2760 = v1888
		goto L341
	} else {
		goto L420
	}
L403:
	;
	v2149 = v2147
	goto L402
L404:
	;
	v2147 = int32(8816139)
	goto L403
L405:
	;
	v2149 = int32(8812823)
	goto L402
L406:
	;
	v2149 = int32(8810635)
	goto L402
L407:
	;
	v2149 = int32(8810629)
	goto L402
L408:
	;
	v2149 = int32(8813234)
	goto L402
L409:
	;
	v2149 = int32(8815791)
	goto L402
L410:
	;
	v2149 = int32(8820080)
	goto L402
L411:
	;
	v2149 = int32(8818042)
	goto L402
L412:
	;
	v2149 = int32(8812817)
	goto L402
L413:
	;
	v2149 = int32(8810623)
	goto L402
L414:
	;
	v2149 = int32(8813228)
	goto L402
L415:
	;
	v2149 = int32(8815785)
	goto L402
L416:
	;
	v2149 = int32(8816493)
	goto L402
L417:
	;
	switch v2079 - int32(927) {
	case 0:
		goto L406
	case 1, 2, 3, 5:
		goto L418
	case 4:
		goto L405
	case 6:
		goto L404
	default:
		goto L419
	}
L418:
	;
	v2149 = int32(0)
	goto L402
L419:
	;
	switch v2079 - int32(409) {
	case 0:
		goto L415
	default:
		goto L418
	case 6:
		goto L413
	}
L420:
	;
	if v2124 == int32(0) {
		v2760 = v1888
		goto L341
	} else {
		goto L421
	}
L421:
	;
	v2155 = F_wolfSSL_Malloc(m, int32(257))
	mBase = m.M
	v2156 = m.ExcPending
	if v2156 != 0 {
		goto L121
	} else {
		goto L422
	}
L422:
	;
	if v2155 == int32(0) {
		v2760 = v1888
		goto L341
	} else {
		goto L423
	}
L423:
	;
	v2159 = int32(257)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4))) = v2159
	base.MemoryFill(m, v2155, int32(0), v2159)
	v2165 = v13 + int32(32)
	v2167 = v13 + int32(10408)
	v2175 = m.G0
	v2177 = v2175 - int32(272)
	m.G0 = v2177
	if v2155 != 0 {
		goto L427
	} else {
		goto L428
	}
L424:
	;
	F_wolfSSL_Free(m, v2155)
	mBase = m.M
	v2756 = m.ExcPending
	if v2756 != 0 {
		goto L121
	} else {
		goto L548
	}
L425:
	;
	if v2257 != 0 {
		v2748 = v1888
		goto L424
	} else {
		goto L455
	}
L426:
	;
	m.G0 = v2177 + int32(272)
	goto L425
L427:
	;
	v2193 = int32(-170)
	if v2155 == int32(0) {
		v2257 = v2193
		goto L426
	} else {
		goto L434
	}
L428:
	;
	if v2165 == int32(0) {
		goto L427
	} else {
		goto L429
	}
L429:
	;
	if v2167 == int32(0) {
		goto L427
	} else {
		goto L430
	}
L430:
	;
	v2183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165)), 16, 4)))
	if v2183 != 0 {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	v2184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2183)), 0, 4)))
	v2185 = int32(1)
	v2190 = v2184<<(uint(v2185)%32) | v2185
	goto L433
L432:
	;
	v2190 = int32(133)
	goto L433
L433:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 0, 4))) = v2190
	v2257 = int32(-202)
	goto L426
L434:
	;
	if v2165 == int32(0) {
		v2257 = v2193
		goto L426
	} else {
		goto L435
	}
L435:
	;
	if v2167 == int32(0) {
		v2257 = v2193
		goto L426
	} else {
		goto L436
	}
L436:
	;
	v2201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165)), 0, 4)))
	switch v2201 {
	case 0:
		goto L438
	default:
		goto L439
	case 3:
		v2257 = int32(-246)
		goto L426
	}
L437:
	;
	v2210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2207)), 0, 4)))
	v2211 = int32(1)
	v2212 = v2210 << (uint(v2211) % 32)
	v2214 = v2212 | v2211
	v2215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 0, 4)))
	if base.Ui32(v2215) <= base.Ui32(v2212) {
		goto L442
	} else {
		goto L443
	}
L438:
	;
	v2257 = int32(-170)
	goto L426
L439:
	;
	v2202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165)), 4, 4)))
	if base.Ui32(v2202-int32(5)) < base.Ui32(int32(-6)) {
		goto L438
	} else {
		goto L440
	}
L440:
	;
	v2207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2165)), 16, 4)))
	if v2207 != 0 {
		goto L437
	} else {
		goto L441
	}
L441:
	;
	goto L438
L442:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 0, 4))) = v2214
	v2257 = int32(-132)
	goto L426
L443:
	;
	goto L444
L444:
	;
	v2220 = v13 + int32(56)
	v2221 = F_sp_unsigned_bin_size(m, v2220)
	mBase = m.M
	v2222 = int32(-132)
	v2224 = v13 + int32(2116)
	v2225 = F_sp_unsigned_bin_size(m, v2224)
	mBase = m.M
	if base.Ui32(v2210) < base.Ui32(v2221) {
		v2257 = v2222
		goto L426
	} else {
		goto L445
	}
L445:
	;
	if base.Ui32(v2210) < base.Ui32(v2225) {
		v2257 = v2222
		goto L426
	} else {
		goto L446
	}
L446:
	;
	v2228 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2155)), 0, 1))) = uint8(v2228)
	base.MemoryFill(m, v2177, int32(0), int32(257))
	v2235 = F_sp_to_unsigned_bin(m, v2220, v2177+(v2210-v2221))
	mBase = m.M
	if v2235 != 0 {
		v2257 = v2235
		goto L426
	} else {
		goto L447
	}
L447:
	;
	v2237 = v2155 + int32(1)
	v2238 = int32(0)
	v2239 = base.B2i32(v2210 == v2238)
	if v2239 == v2238 {
		goto L448
	} else {
		goto L449
	}
L448:
	;
	base.MemoryCopy(m, v2237, v2177, v2210)
	goto L450
L449:
	;
	goto L450
L450:
	;
	base.MemoryFill(m, v2177, int32(0), int32(257))
	v2248 = F_sp_to_unsigned_bin(m, v2224, v2177+(v2210-v2225))
	mBase = m.M
	if v2248 != 0 {
		v2257 = v2248
		goto L426
	} else {
		goto L451
	}
L451:
	;
	if v2239 == int32(0) {
		goto L452
	} else {
		goto L453
	}
L452:
	;
	base.MemoryCopy(m, v2237+v2210, v2177, v2210)
	goto L454
L453:
	;
	goto L454
L454:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 0, 4))) = v2214
	v2257 = int32(0)
	goto L426
L455:
	;
	v2266 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10415, 1))) = uint8(v2266)
	if l2 <= int32(0) {
		goto L456
	} else {
		goto L457
	}
L456:
	;
	v2303 = int32(0)
	base.Simd_p_fx368(m, v13)
	v2312 = F_strlen(m, v13)
	mBase = m.M
	v2313 = F_wolfSSL_BIO_write(m, l0, v13, v2312)
	mBase = m.M
	v2314 = m.ExcPending
	if v2314 != 0 {
		goto L121
	} else {
		goto L466
	}
L457:
	;
	v2272 = int32(0)
	goto L458
L458:
	;
	v2284 = F_wolfSSL_BIO_write(m, l0, v13+int32(10415), int32(1))
	mBase = m.M
	v2285 = m.ExcPending
	if v2285 != 0 {
		goto L121
	} else {
		goto L460
	}
L459:
	;
	if base.Ui32(v27) < base.Ui32(v2272) {
		v2748 = v1888
		goto L424
	} else {
		goto L465
	}
L460:
	;
	if int32(0) <= v2284 {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	v2289 = v2272 + int32(1)
	if v27 != v2289 {
		v2272 = v2289
		goto L458
	} else {
		goto L464
	}
L462:
	;
	goto L463
L463:
	;
	goto L459
L464:
	;
	goto L456
L465:
	;
	goto L456
L466:
	;
	if v2313 <= int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L467
	}
L467:
	;
	v2318 = v13 + int32(8304)
	if v2318 == int32(0) {
		goto L469
	} else {
		goto L470
	}
L468:
	;
	if v2329 != 0 {
		v2748 = v1888
		goto L424
	} else {
		goto L472
	}
L469:
	;
	v2329 = int32(-98)
	goto L468
L470:
	;
	goto L471
L471:
	;
	v2322 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2318)), 4, 1))) = uint8(v2322)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2318)), 8, 4))) = v1885
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2318)), 0, 2))) = uint16(base.B2i32(v1885 != v2322))
	v2329 = v2322
	goto L468
L472:
	;
	v2331 = v13 + int32(8304)
	v2333 = v13 + int32(10384)
	v2342 = m.G0
	v2343 = int32(-98)
	if v2331 == int32(0) {
		v2615 = v2343
		goto L474
	} else {
		goto L475
	}
L473:
	;
	if v2633 != 0 {
		v2748 = v1888
		goto L424
	} else {
		goto L522
	}
L474:
	;
	v2633 = v2615
	goto L473
L475:
	;
	if v2333 == int32(0) {
		v2615 = v2343
		goto L474
	} else {
		goto L476
	}
L476:
	;
	v2348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2331)), 0, 2))))
	if v2348 == int32(0) {
		goto L477
	} else {
		goto L478
	}
L477:
	;
	v2351 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2333)), 0, 2))) = uint16(v2351)
	v2633 = int32(0)
	goto L473
L478:
	;
	goto L479
L479:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2348) {
		v2615 = v2343
		goto L474
	} else {
		goto L480
	}
L480:
	;
	v2366 = v2342 - ((v2348+int32(3))&int32(65535)<<(uint(int32(2))%32)+int32(15))&int32(524272)
	v2367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2331)), 0, 2))))
	if base.Ui32(int32(512)) < base.Ui32(v2367) {
		goto L481
	} else {
		goto L482
	}
L481:
	;
	if base.Ui32(v2367) < base.Ui32(int32(513)) {
		goto L519
	} else {
		goto L520
	}
L482:
	;
	v2373 = v2367 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2366)), 2, 2))) = uint16(v2373)
	v2376 = v2366 + int32(8)
	if v2367 == int32(0) {
		goto L484
	} else {
		goto L485
	}
L483:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2366)), 0, 2))) = uint16(v2367)
	v2392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2331)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2366)), 4, 1))) = uint8(v2392)
	if v2392 == int32(1) {
		goto L488
	} else {
		goto L489
	}
L484:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2376)), 0, 4))) = int32(0)
	goto L483
L485:
	;
	goto L486
L486:
	;
	v2384 = v2367 << (uint(int32(2)) % 32) & int32(65532)
	if v2384 == int32(0) {
		goto L483
	} else {
		goto L487
	}
L487:
	;
	base.MemoryCopy(m, v2376, v13+int32(8312), v2384)
	goto L483
L488:
	;
	v2396 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2333)), 0, 1))) = uint8(v2396)
	v2400 = v13 + int32(10385)
	goto L490
L489:
	;
	v2400 = v2333
	goto L490
L490:
	;
	v2402 = v2366 + int32(4)
	v2403 = int32(0)
	v2405 = v2403
	v2407 = v2367
	v2408 = v2403
	goto L491
L491:
	;
	v2416 = v2407 & int32(65535)
	v2417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2366)), 2, 2))))
	if base.Ui32(v2416) <= base.Ui32(v2417) {
		goto L494
	} else {
		goto L495
	}
L492:
	;
	v2537 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2400+v2530)), 0, 1))) = uint8(v2537)
	v2542 = int32(base.Ui32(v2408) >> (uint(int32(1)) % 32))
	if v2542 != 0 {
		goto L512
	} else {
		goto L513
	}
L493:
	;
	goto L492
L494:
	;
	if v2416 == int32(0) {
		goto L498
	} else {
		goto L499
	}
L495:
	;
	v2509 = v2405
	v2511 = v2407
	goto L496
L496:
	;
	v2521 = v2509 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2400+v2408)), 0, 1))) = uint8(v2521)
	v2524 = v2408 + int32(1)
	if v2511&int32(65535) != 0 {
		v2405 = v2509
		v2407 = v2511
		v2408 = v2524
		goto L491
	} else {
		goto L511
	}
L497:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2366)), 0, 2))) = uint16(v2500)
	v2509 = v2498
	v2511 = v2500
	goto L496
L498:
	;
	v2421 = int32(0)
	v2498 = v2421
	v2500 = v2421
	goto L497
L499:
	;
	goto L500
L500:
	;
	v2429 = int32(0)
	v2431 = v2402 + v2416<<(uint(int32(2))%32)
	v2432 = v2416 + int32(1)
	goto L501
L501:
	;
	v2440 = int64(32)
	v2442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431)), 0, 4)))
	v2449 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v2429)<<(uint(v2440)%64)|base.I64_extend_i32_u(v2442))*int64(429496729)) >> (uint(v2440) % 64)))
	v2452 = v2449*int32(-10) + v2442
	v2453 = int32(10)
	v2454 = base.I32_div_u_s(v2452, v2453)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431)), 0, 4))) = v2454 + v2449
	v2459 = v2452 - v2454*v2453
	v2462 = int32(1)
	v2463 = v2432 - v2462
	if base.Ui32(v2462) < base.Ui32(v2463) {
		v2429 = v2459
		v2431 = v2431 - int32(4)
		v2432 = v2463
		goto L501
	} else {
		goto L503
	}
L502:
	;
	v2466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2366)), 0, 2))))
	if v2466 == int32(0) {
		goto L504
	} else {
		goto L505
	}
L503:
	;
	goto L502
L504:
	;
	v2471 = v2459 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2400+v2408)), 0, 1))) = uint8(v2471)
	v2530 = v2408 + int32(1)
	goto L493
L505:
	;
	goto L506
L506:
	;
	v2480 = v2466
	v2481 = v2402 + v2466<<(uint(int32(2))%32)
	goto L507
L507:
	;
	v2488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2481)), 0, 4)))
	if v2488 != 0 {
		v2498 = v2459
		v2500 = v2480
		goto L497
	} else {
		goto L509
	}
L508:
	;
	v2498 = v2459
	v2500 = int32(0)
	goto L497
L509:
	;
	if base.B2i32(v2480 < int32(2)) == int32(0) {
		v2480 = v2480 - int32(1)
		v2481 = v2481 - int32(4)
		goto L507
	} else {
		goto L510
	}
L510:
	;
	goto L508
L511:
	;
	v2530 = v2524
	goto L493
L512:
	;
	v2544 = int32(0)
	v2551 = v2544
	v2553 = v2400
	goto L515
L513:
	;
	v2585 = v2537
	goto L514
L514:
	;
	v2593 = v2400 + v2585
	v2594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2593)), 0, 1))))
	v2596 = v2400 + (v2408 - v2585)
	v2597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2596)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2593)), 0, 1))) = uint8(v2597)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2596)), 0, 1))) = uint8(v2594)
	goto L481
L515:
	;
	v2561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 0, 1))))
	v2562 = v2551 + (v2400 + v2408)
	v2563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2562)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 0, 1))) = uint8(v2563)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2562)), 0, 1))) = uint8(v2561)
	v2566 = int32(1)
	v2567 = v2553 + v2566
	v2568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2567)), 0, 1))))
	v2570 = v2562 - v2566
	v2571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2570)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2567)), 0, 1))) = uint8(v2571)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2570)), 0, 1))) = uint8(v2568)
	v2574 = int32(2)
	v2577 = v2551 - v2574
	if v2544-(v2542+int32(1))&int32(2147483646) != v2577 {
		v2551 = v2577
		v2553 = v2553 + v2574
		goto L515
	} else {
		goto L517
	}
L516:
	;
	if v2408&int32(2) != 0 {
		goto L481
	} else {
		goto L518
	}
L517:
	;
	goto L516
L518:
	;
	v2585 = int32(0) - v2577
	goto L514
L519:
	;
	v2612 = int32(0)
	goto L521
L520:
	;
	v2612 = int32(-98)
	goto L521
L521:
	;
	v2615 = v2612
	goto L474
L522:
	;
	v2635 = v13 + int32(10384)
	v2638 = F_strlen(m, v2635)
	mBase = m.M
	v2639 = F_wolfSSL_BIO_write(m, l0, v2635, v2638)
	mBase = m.M
	v2640 = m.ExcPending
	if v2640 != 0 {
		goto L121
	} else {
		goto L523
	}
L523:
	;
	if v2639 < int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L524
	}
L524:
	;
	v2644 = int32(0)
	base.Simd_p_fx369(m, v13)
	v2653 = F_strlen(m, v13)
	mBase = m.M
	v2654 = F_wolfSSL_BIO_write(m, l0, v13, v2653)
	mBase = m.M
	v2655 = m.ExcPending
	if v2655 != 0 {
		goto L121
	} else {
		goto L525
	}
L525:
	;
	if v2654 <= int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L526
	}
L526:
	;
	v2658 = F_Indent(m, l0, v27)
	mBase = m.M
	v2659 = m.ExcPending
	if v2659 != 0 {
		goto L121
	} else {
		goto L527
	}
L527:
	;
	if v2658 < int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L528
	}
L528:
	;
	v2663 = int32(0)
	base.Simd_p_fx370(m, v13)
	v2672 = F_strlen(m, v13)
	mBase = m.M
	v2673 = F_wolfSSL_BIO_write(m, l0, v13, v2672)
	mBase = m.M
	v2674 = m.ExcPending
	if v2674 != 0 {
		goto L121
	} else {
		goto L529
	}
L529:
	;
	if v2673 <= int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L530
	}
L530:
	;
	v2677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4)))
	v2681 = F_PrintHexWithColon(m, l0, v2155, v2677, v27+int32(4), int32(0))
	mBase = m.M
	v2682 = m.ExcPending
	if v2682 != 0 {
		goto L121
	} else {
		goto L531
	}
L531:
	;
	if v2681 == int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L532
	}
L532:
	;
	v2685 = F_Indent(m, l0, v27)
	mBase = m.M
	v2686 = m.ExcPending
	if v2686 != 0 {
		goto L121
	} else {
		goto L533
	}
L533:
	;
	if v2685 < int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L534
	}
L534:
	;
	v2690 = int32(0)
	base.Simd_p_fx371(m, v13)
	v2699 = F_strlen(m, v13)
	mBase = m.M
	v2700 = F_wolfSSL_BIO_write(m, l0, v13, v2699)
	mBase = m.M
	v2701 = m.ExcPending
	if v2701 != 0 {
		goto L121
	} else {
		goto L535
	}
L535:
	;
	if v2700 <= int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L536
	}
L536:
	;
	v2704 = F_strlen(m, v2124)
	mBase = m.M
	v2705 = F_wolfSSL_BIO_write(m, l0, v2124, v2704)
	mBase = m.M
	v2706 = m.ExcPending
	if v2706 != 0 {
		goto L121
	} else {
		goto L537
	}
L537:
	;
	if v2705 <= int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L538
	}
L538:
	;
	v2711 = F_wolfSSL_BIO_write(m, l0, int32(8951472), int32(1))
	mBase = m.M
	v2712 = m.ExcPending
	if v2712 != 0 {
		goto L121
	} else {
		goto L539
	}
L539:
	;
	if v2711 <= int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L540
	}
L540:
	;
	v2715 = F_Indent(m, l0, v27)
	mBase = m.M
	v2716 = m.ExcPending
	if v2716 != 0 {
		goto L121
	} else {
		goto L541
	}
L541:
	;
	if v2715 < int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L542
	}
L542:
	;
	v2720 = int32(0)
	base.Simd_p_fx372(m, v13)
	v2729 = F_strlen(m, v13)
	mBase = m.M
	v2730 = F_wolfSSL_BIO_write(m, l0, v13, v2729)
	mBase = m.M
	v2731 = m.ExcPending
	if v2731 != 0 {
		goto L121
	} else {
		goto L543
	}
L543:
	;
	if v2730 <= int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L544
	}
L544:
	;
	v2734 = F_strlen(m, v2149)
	mBase = m.M
	v2735 = F_wolfSSL_BIO_write(m, l0, v2149, v2734)
	mBase = m.M
	v2736 = m.ExcPending
	if v2736 != 0 {
		goto L121
	} else {
		goto L545
	}
L545:
	;
	if v2735 <= int32(0) {
		v2748 = v1888
		goto L424
	} else {
		goto L546
	}
L546:
	;
	v2741 = F_wolfSSL_BIO_write(m, l0, int32(8951472), int32(1))
	mBase = m.M
	v2742 = m.ExcPending
	if v2742 != 0 {
		goto L121
	} else {
		goto L547
	}
L547:
	;
	v2748 = base.B2i32(int32(0) < v2741)
	goto L424
L548:
	;
	v2760 = v2748
	goto L341
L549:
	;
	v2785 = v2760
	goto L340
L550:
	;
	F_sp_clear(m, v13+int32(56))
	mBase = m.M
	F_sp_clear(m, v13+int32(2116))
	mBase = m.M
	F_sp_clear(m, v13+int32(4176))
	mBase = m.M
	F_sp_forcezero(m, v13+int32(6240))
	mBase = m.M
	goto L552
L551:
	;
	goto L552
L552:
	;
	goto L549
}
func F_wolfSSL_EVP_PKEY_sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v355, v355__h uint64
	_, _ = v355, v355__h
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v371 int32
	_ = v371
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v600 int32
	_ = v600
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v701 int32
	_ = v701
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v745 int32
	_ = v745
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v863 int32
	_ = v863
	var v874 int32
	_ = v874
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(288)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
	if l0 == v6 {
		v874 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(288)
	return v874
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v16 != int32(8) {
		v874 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v21 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	switch v24 - int32(16) {
	case 0:
		goto L8
	default:
		v874 = v6
		goto L1
	case 2:
		goto L7
	}
L6:
	;
	v874 = int32(1)
	goto L1
L7:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	if l1 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v27
	if l1 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v223
	goto L6
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	if v31 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v43 = int32(0)
	if v42 == v43 {
		v125 = v43
		goto L22
	} else {
		goto L23
	}
L13:
	;
	v874 = v6
	goto L1
L14:
	;
	goto L15
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	if v34 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if int32(0) <= v39 {
		v223 = v39
		goto L9
	} else {
		goto L20
	}
L17:
	;
	v39 = int32(-173)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v38 = F_sp_unsigned_bin_size(m, v34)
	mBase = m.M
	v39 = v38
	goto L16
L20:
	;
	v874 = v6
	goto L1
L21:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v132 = int32(0)
	if v131 == v132 {
		v214 = v132
		goto L39
	} else {
		goto L40
	}
L22:
	;
	goto L21
L23:
	;
	v50 = F_strcmp(m, v42, int32(8811604))
	mBase = m.M
	if v50 == int32(0) {
		v123 = int32(18524560)
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	v125 = v124
	goto L22
L25:
	;
	v56 = F_strcmp(m, v42, int32(8817347))
	mBase = m.M
	if v56 == int32(0) {
		v123 = int32(18524572)
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v62 = F_strcmp(m, v42, int32(8799805))
	mBase = m.M
	if v62 == int32(0) {
		v123 = int32(18524584)
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v68 = F_strcmp(m, v42, int32(8813221))
	mBase = m.M
	if v68 == int32(0) {
		v123 = int32(18524596)
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v74 = F_strcmp(m, v42, int32(8810609))
	mBase = m.M
	if v74 == int32(0) {
		v123 = int32(18524608)
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v80 = F_strcmp(m, v42, int32(8812810))
	mBase = m.M
	if v80 == int32(0) {
		v123 = int32(18524620)
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v86 = F_strcmp(m, v42, int32(8816124))
	mBase = m.M
	if v86 == int32(0) {
		v123 = int32(18524632)
		goto L24
	} else {
		goto L31
	}
L31:
	;
	v92 = F_strcmp(m, v42, int32(8813249))
	mBase = m.M
	if v92 == int32(0) {
		v123 = int32(18524644)
		goto L24
	} else {
		goto L32
	}
L32:
	;
	v98 = F_strcmp(m, v42, int32(8810708))
	mBase = m.M
	if v98 == int32(0) {
		v123 = int32(18524656)
		goto L24
	} else {
		goto L33
	}
L33:
	;
	v104 = F_strcmp(m, v42, int32(8813240))
	mBase = m.M
	if v104 == int32(0) {
		v123 = int32(18524668)
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v110 = F_strcmp(m, v42, int32(8810699))
	mBase = m.M
	if v110 == int32(0) {
		v123 = int32(18524680)
		goto L24
	} else {
		goto L35
	}
L35:
	;
	v116 = F_strcmp(m, v42, int32(8812829))
	mBase = m.M
	if v116 == int32(0) {
		v123 = int32(18524692)
		goto L24
	} else {
		goto L36
	}
L36:
	;
	v120 = F_strcmp(m, v42, int32(8816145))
	mBase = m.M
	if v120 != 0 {
		v125 = v43
		goto L22
	} else {
		goto L37
	}
L37:
	;
	v123 = int32(18524704)
	goto L24
L38:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v216 = F_wolfSSL_RSA_sign_mgf(m, v125, l3, l4, l1, v11+int32(16), v128, int32(1), v130, v214, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L55
	} else {
		goto L56
	}
L39:
	;
	goto L38
L40:
	;
	v139 = F_strcmp(m, v131, int32(8811604))
	mBase = m.M
	if v139 == int32(0) {
		v212 = int32(18524560)
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	v214 = v213
	goto L39
L42:
	;
	v145 = F_strcmp(m, v131, int32(8817347))
	mBase = m.M
	if v145 == int32(0) {
		v212 = int32(18524572)
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v151 = F_strcmp(m, v131, int32(8799805))
	mBase = m.M
	if v151 == int32(0) {
		v212 = int32(18524584)
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v157 = F_strcmp(m, v131, int32(8813221))
	mBase = m.M
	if v157 == int32(0) {
		v212 = int32(18524596)
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v163 = F_strcmp(m, v131, int32(8810609))
	mBase = m.M
	if v163 == int32(0) {
		v212 = int32(18524608)
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v169 = F_strcmp(m, v131, int32(8812810))
	mBase = m.M
	if v169 == int32(0) {
		v212 = int32(18524620)
		goto L41
	} else {
		goto L47
	}
L47:
	;
	v175 = F_strcmp(m, v131, int32(8816124))
	mBase = m.M
	if v175 == int32(0) {
		v212 = int32(18524632)
		goto L41
	} else {
		goto L48
	}
L48:
	;
	v181 = F_strcmp(m, v131, int32(8813249))
	mBase = m.M
	if v181 == int32(0) {
		v212 = int32(18524644)
		goto L41
	} else {
		goto L49
	}
L49:
	;
	v187 = F_strcmp(m, v131, int32(8810708))
	mBase = m.M
	if v187 == int32(0) {
		v212 = int32(18524656)
		goto L41
	} else {
		goto L50
	}
L50:
	;
	v193 = F_strcmp(m, v131, int32(8813240))
	mBase = m.M
	if v193 == int32(0) {
		v212 = int32(18524668)
		goto L41
	} else {
		goto L51
	}
L51:
	;
	v199 = F_strcmp(m, v131, int32(8810699))
	mBase = m.M
	if v199 == int32(0) {
		v212 = int32(18524680)
		goto L41
	} else {
		goto L52
	}
L52:
	;
	v205 = F_strcmp(m, v131, int32(8812829))
	mBase = m.M
	if v205 == int32(0) {
		v212 = int32(18524692)
		goto L41
	} else {
		goto L53
	}
L53:
	;
	v209 = F_strcmp(m, v131, int32(8816145))
	mBase = m.M
	if v209 != 0 {
		v214 = v132
		goto L39
	} else {
		goto L54
	}
L54:
	;
	v212 = int32(18524704)
	goto L41
L55:
	;
	return int32(0)
L56:
	;
	if v216 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v874 = v6
	goto L1
L58:
	;
	goto L59
L59:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v223 = v222
	goto L9
L60:
	;
	if v225 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(257)
	if l3 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L119
	}
L63:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 1))))
	if v230&int32(1) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v349 = v225
	goto L66
L65:
	;
	v233 = int32(0)
	v239 = int32(-1)
	if v225 == v233 {
		v343 = v239
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 12, 4)))
	if v350 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L104
	}
L67:
	;
	if v343 != int32(1) {
		v874 = v6
		goto L1
	} else {
		goto L103
	}
L68:
	;
	goto L67
L69:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4)))
	if v242 == int32(0) {
		v343 = v239
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	if v245 == int32(0) {
		v343 = v239
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	if v248 < int32(0) {
		v332 = v239
		v333 = v233
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 1))))
	v337 = v334&int32(254) | v333
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 1))) = uint8(v337)
	v343 = v332
	goto L68
L73:
	;
	v251 = F_wc_ecc_is_valid_idx(m, v248)
	mBase = m.M
	if v251 == int32(0) {
		v332 = v239
		v333 = v233
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v255
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 16, 4))) = v257*int32(52) + int32(18535264)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	if v263 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4)))
	if v264 == int32(0) {
		v332 = v239
		v333 = v233
		goto L72
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 4)))
	if v307 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L78:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	if v267 != 0 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	v296 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 16, 1))) = uint8(v296)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4)))
	v302 = F_wc_ecc_copy_point(m, v299, v242+int32(24))
	mBase = m.M
	if v302 != 0 {
		v332 = v239
		v333 = v233
		goto L72
	} else {
		goto L94
	}
L80:
	;
	v293 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 16, 1))) = uint8(v293)
	v332 = v239
	v333 = v233
	goto L72
L81:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4)))
	if v268 == int32(0) {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	if v273 != 0 {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v271 = F_sp_copy(m, v268, v264)
	mBase = m.M
	if v271 != 0 {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4)))
	if v274 == int32(0) {
		goto L80
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 4)))
	if v281 == int32(0) {
		goto L79
	} else {
		goto L91
	}
L89:
	;
	v279 = F_sp_copy(m, v274, v264+int32(2060))
	mBase = m.M
	if v279 != 0 {
		goto L80
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4)))
	if v284 == int32(0) {
		goto L80
	} else {
		goto L92
	}
L92:
	;
	v289 = F_sp_copy(m, v284, v264+int32(4120))
	mBase = m.M
	if v289 == int32(0) {
		goto L79
	} else {
		goto L93
	}
L93:
	;
	goto L80
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(1)
	goto L77
L95:
	;
	v327 = int32(1)
	v332 = v327
	v333 = v327
	goto L72
L96:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4)))
	if v310 == int32(0) {
		v332 = v239
		v333 = v233
		goto L72
	} else {
		goto L97
	}
L97:
	;
	v314 = v242 + int32(6208)
	v315 = F_sp_copy(m, v310, v314)
	mBase = m.M
	if v315 != 0 {
		v332 = v239
		v333 = v233
		goto L72
	} else {
		goto L98
	}
L98:
	;
	v316 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 2))))
	if v316 == int32(0) {
		goto L95
	} else {
		goto L99
	}
L99:
	;
	if v263 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(2)
	goto L95
L101:
	;
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(3)
	v323 = int32(1)
	v332 = v323
	v333 = v323
	goto L72
L103:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 28, 4)))
	v349 = v348
	goto L66
L104:
	;
	v353 = int32(0)
	v355, v355__h = 0x0, 0x0
	v356 = m.G0
	v358 = v356 - int32(208)
	m.G0 = v358
	if v350 == v353 {
		v408 = v353
		goto L106
	} else {
		goto L107
	}
L105:
	;
	if v408 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L118
	}
L106:
	;
	m.G0 = v358 + int32(208)
	goto L105
L107:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 16, 4)))
	if v362 == int32(0) {
		v408 = v353
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 32, 8))) = int64(0)
	v368, v368__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v358, int32(16), v368, v368__h)
	v371 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 40, 4))) = v371
	base.Simd_p_v128_store(m, v358, v371, v355, v355__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 32, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 28, 4))) = v358 + int32(48)
	v381 = F_wc_ecc_curve_load(m, v362, v358, int32(8))
	mBase = m.M
	if v381 == v371 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 16, 4)))
	v385 = F_sp_count_bits(m, v384)
	mBase = m.M
	F_wc_ecc_curve_free(m, v358)
	mBase = m.M
	v387 = v385
	goto L111
L110:
	;
	v387 = v381
	goto L111
L111:
	;
	v390 = int32(3)
	if v365<<(uint(v390)%32) < v387 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v395 = (v387 + int32(7)) >> (uint(v390) % 32)
	goto L114
L113:
	;
	v395 = v365
	goto L114
L114:
	;
	v398 = int32(7)
	if v387&v398 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v402 = v398
	goto L117
L116:
	;
	v402 = int32(9)
	goto L117
L117:
	;
	v403 = v395<<(uint(int32(1))%32) + v402
	v408 = v403 - base.B2i32(v403 < int32(130))
	goto L106
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v408
	goto L6
L119:
	;
	if v225 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L120
	}
L120:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4)))
	if v421 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L121
	}
L121:
	;
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 1))))
	if v424&int32(1) == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v429 = int32(0)
	v435 = int32(-1)
	if v225 == v429 {
		v539 = v435
		goto L126
	} else {
		goto L127
	}
L123:
	;
	goto L124
L124:
	;
	v547 = F_wolfSSL_ECDSA_sign(m, v11, l3, l4, v11+int32(16), v11+int32(12), v225)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L55
	} else {
		goto L162
	}
L125:
	;
	if v539 != int32(1) {
		v874 = v6
		goto L1
	} else {
		goto L161
	}
L126:
	;
	goto L125
L127:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4)))
	if v438 == int32(0) {
		v539 = v435
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	if v441 == int32(0) {
		v539 = v435
		goto L126
	} else {
		goto L129
	}
L129:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	if v444 < int32(0) {
		v528 = v435
		v529 = v429
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 1))))
	v533 = v530&int32(254) | v529
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 1))) = uint8(v533)
	v539 = v528
	goto L126
L131:
	;
	v447 = F_wc_ecc_is_valid_idx(m, v444)
	mBase = m.M
	if v447 == int32(0) {
		v528 = v435
		v529 = v429
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 4, 4))) = v451
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 16, 4))) = v453*int32(52) + int32(18535264)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	if v459 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 12, 4)))
	if v460 == int32(0) {
		v528 = v435
		v529 = v429
		goto L130
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 4)))
	if v503 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L136:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	if v463 != 0 {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	v492 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 16, 1))) = uint8(v492)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 12, 4)))
	v498 = F_wc_ecc_copy_point(m, v495, v438+int32(24))
	mBase = m.M
	if v498 != 0 {
		v528 = v435
		v529 = v429
		goto L130
	} else {
		goto L152
	}
L138:
	;
	v489 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 16, 1))) = uint8(v489)
	v528 = v435
	v529 = v429
	goto L130
L139:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 4, 4)))
	if v464 == int32(0) {
		goto L138
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 4, 4)))
	if v469 != 0 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v467 = F_sp_copy(m, v464, v460)
	mBase = m.M
	if v467 != 0 {
		goto L138
	} else {
		goto L143
	}
L143:
	;
	goto L141
L144:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 4, 4)))
	if v470 == int32(0) {
		goto L138
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 8, 4)))
	if v477 == int32(0) {
		goto L137
	} else {
		goto L149
	}
L147:
	;
	v475 = F_sp_copy(m, v470, v460+int32(2060))
	mBase = m.M
	if v475 != 0 {
		goto L138
	} else {
		goto L148
	}
L148:
	;
	goto L146
L149:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 4, 4)))
	if v480 == int32(0) {
		goto L138
	} else {
		goto L150
	}
L150:
	;
	v485 = F_sp_copy(m, v480, v460+int32(4120))
	mBase = m.M
	if v485 == int32(0) {
		goto L137
	} else {
		goto L151
	}
L151:
	;
	goto L138
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = int32(1)
	goto L135
L153:
	;
	v523 = int32(1)
	v528 = v523
	v529 = v523
	goto L130
L154:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 4, 4)))
	if v506 == int32(0) {
		v528 = v435
		v529 = v429
		goto L130
	} else {
		goto L155
	}
L155:
	;
	v510 = v438 + int32(6208)
	v511 = F_sp_copy(m, v506, v510)
	mBase = m.M
	if v511 != 0 {
		v528 = v435
		v529 = v429
		goto L130
	} else {
		goto L156
	}
L156:
	;
	v512 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))))
	if v512 == int32(0) {
		goto L153
	} else {
		goto L157
	}
L157:
	;
	if v459 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = int32(2)
	goto L153
L159:
	;
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = int32(3)
	v519 = int32(1)
	v528 = v519
	v529 = v519
	goto L130
L161:
	;
	goto L124
L162:
	;
	if v547 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L163
	}
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(16)
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v558 = F_wolfSSL_d2i_ECDSA_SIG(m, int32(0), v11+int32(8), v557)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L55
	} else {
		goto L164
	}
L164:
	;
	if v558 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L165
	}
L165:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 4, 4)))
	v567 = int32(0)
	if v566 == v567 {
		v590 = v567
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v782 = v11 + int32(4)
	v783 = int32(0)
	v786 = m.G0
	v788 = v786 - int32(16)
	m.G0 = v788
	if v558 == v783 {
		v857 = v783
		goto L245
	} else {
		goto L246
	}
L167:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 4, 4)))
	v594 = int32(0)
	if v593 == v594 {
		goto L175
	} else {
		goto L176
	}
L168:
	;
	goto L167
L169:
	;
	v571 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 2))))
	if v571 == int32(0) {
		v590 = v567
		goto L168
	} else {
		goto L170
	}
L170:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566+v571<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v580 = v579
	goto L171
L171:
	;
	if base.Ui32(int32(255)) < base.Ui32(v580) {
		v580 = int32(base.Ui32(v580) >> (uint(int32(8)) % 32))
		goto L171
	} else {
		goto L173
	}
L172:
	;
	v590 = int32(base.Ui32(v580) >> (uint(int32(7)) % 32))
	goto L168
L173:
	;
	goto L172
L174:
	;
	v655 = v590 + v654
	if base.Ui32(v655) < base.Ui32(int32(256)) {
		goto L194
	} else {
		goto L195
	}
L175:
	;
	v654 = int32(0)
	goto L174
L176:
	;
	goto L177
L177:
	;
	v600 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 2))))
	if v600 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	v654 = (v644 + int32(7)) >> (uint(int32(3)) % 32)
	goto L174
L179:
	;
	v644 = v594
	goto L178
L180:
	;
	goto L181
L181:
	;
	v612 = v600<<(uint(int32(2))%32) + v593 + int32(4)
	v614 = v600 << (uint(int32(5)) % 32)
	v615 = v600 + int32(1)
	goto L183
L182:
	;
	if base.Ui32(v616) <= base.Ui32(int32(65535)) {
		goto L187
	} else {
		goto L188
	}
L183:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 4)))
	if v616 != 0 {
		goto L182
	} else {
		goto L185
	}
L184:
	;
	v644 = int32(0)
	goto L178
L185:
	;
	v622 = v615 - int32(1)
	if int32(2) <= v622 {
		v612 = v612 - int32(4)
		v614 = v614 - int32(32)
		v615 = v622
		goto L183
	} else {
		goto L186
	}
L186:
	;
	goto L184
L187:
	;
	v644 = v614 - base.I32_clz(v616)
	goto L178
L188:
	;
	goto L189
L189:
	;
	if v616 < int32(0) {
		v644 = v614
		goto L178
	} else {
		goto L190
	}
L190:
	;
	v633 = v616
	v634 = v614
	goto L191
L191:
	;
	v636 = int32(1)
	v637 = v634 - v636
	v639 = v633 << (uint(v636) % 32)
	if int32(0) <= v639 {
		v633 = v639
		v634 = v637
		goto L191
	} else {
		goto L193
	}
L192:
	;
	v644 = v637
	goto L178
L193:
	;
	goto L192
L194:
	;
	v661 = int32(3)
	goto L196
L195:
	;
	v661 = int32(4)
	goto L196
L196:
	;
	if base.Ui32(v655) < base.Ui32(int32(128)) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v664 = int32(2)
	goto L199
L198:
	;
	v664 = v661
	goto L199
L199:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 4, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 4, 4)))
	v668 = int32(0)
	if v667 == v668 {
		v691 = v668
		goto L201
	} else {
		goto L202
	}
L200:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 4, 4)))
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 4, 4)))
	v695 = int32(0)
	if v694 == v695 {
		goto L208
	} else {
		goto L209
	}
L201:
	;
	goto L200
L202:
	;
	v672 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 2))))
	if v672 == int32(0) {
		v691 = v668
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+v672<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v681 = v680
	goto L204
L204:
	;
	if base.Ui32(int32(255)) < base.Ui32(v681) {
		v681 = int32(base.Ui32(v681) >> (uint(int32(8)) % 32))
		goto L204
	} else {
		goto L206
	}
L205:
	;
	v691 = int32(base.Ui32(v681) >> (uint(int32(7)) % 32))
	goto L201
L206:
	;
	goto L205
L207:
	;
	v756 = v691 + v755
	if base.Ui32(v756) < base.Ui32(int32(256)) {
		goto L227
	} else {
		goto L228
	}
L208:
	;
	v755 = int32(0)
	goto L207
L209:
	;
	goto L210
L210:
	;
	v701 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 2))))
	if v701 == int32(0) {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v755 = (v745 + int32(7)) >> (uint(int32(3)) % 32)
	goto L207
L212:
	;
	v745 = v695
	goto L211
L213:
	;
	goto L214
L214:
	;
	v713 = v701<<(uint(int32(2))%32) + v694 + int32(4)
	v715 = v701 << (uint(int32(5)) % 32)
	v716 = v701 + int32(1)
	goto L216
L215:
	;
	if base.Ui32(v717) <= base.Ui32(int32(65535)) {
		goto L220
	} else {
		goto L221
	}
L216:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4)))
	if v717 != 0 {
		goto L215
	} else {
		goto L218
	}
L217:
	;
	v745 = int32(0)
	goto L211
L218:
	;
	v723 = v716 - int32(1)
	if int32(2) <= v723 {
		v713 = v713 - int32(4)
		v715 = v715 - int32(32)
		v716 = v723
		goto L216
	} else {
		goto L219
	}
L219:
	;
	goto L217
L220:
	;
	v745 = v715 - base.I32_clz(v717)
	goto L211
L221:
	;
	goto L222
L222:
	;
	if v717 < int32(0) {
		v745 = v715
		goto L211
	} else {
		goto L223
	}
L223:
	;
	v734 = v717
	v735 = v715
	goto L224
L224:
	;
	v737 = int32(1)
	v738 = v735 - v737
	v740 = v734 << (uint(v737) % 32)
	if int32(0) <= v740 {
		v734 = v740
		v735 = v738
		goto L224
	} else {
		goto L226
	}
L225:
	;
	v745 = v738
	goto L211
L226:
	;
	goto L225
L227:
	;
	v763 = int32(2)
	goto L229
L228:
	;
	v763 = int32(3)
	goto L229
L229:
	;
	if base.Ui32(v756) < base.Ui32(int32(128)) {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v766 = int32(1)
	goto L232
L231:
	;
	v766 = v763
	goto L232
L232:
	;
	v769 = v655 + v664 + v756 + v766 + int32(1)
	if base.Ui32(v769) < base.Ui32(int32(256)) {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v772 = int32(3)
	goto L235
L234:
	;
	v772 = int32(4)
	goto L235
L235:
	;
	if base.Ui32(v769) < base.Ui32(int32(128)) {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v775 = int32(2)
	goto L238
L237:
	;
	v775 = v772
	goto L238
L238:
	;
	v776 = v775 + v769
	if v776 != 0 {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v776 <= v777 {
		goto L166
	} else {
		goto L242
	}
L240:
	;
	goto L241
L241:
	;
	F_wolfSSL_ECDSA_SIG_free(m, v558)
	mBase = m.M
	v780 = m.ExcPending
	if v780 != 0 {
		goto L55
	} else {
		goto L243
	}
L242:
	;
	goto L241
L243:
	;
	v874 = v6
	goto L1
L244:
	;
	F_wolfSSL_ECDSA_SIG_free(m, v558)
	mBase = m.M
	v863 = m.ExcPending
	if v863 != 0 {
		goto L55
	} else {
		goto L268
	}
L245:
	;
	m.G0 = v788 + int32(16)
	goto L244
L246:
	;
	v792 = int32(2)
	v793 = int32(3)
	v794 = int32(4)
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 4, 4)))
	v797 = F_sp_leading_bit(m, v796)
	mBase = m.M
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 4, 4)))
	v800 = F_sp_unsigned_bin_size(m, v799)
	mBase = m.M
	v801 = v797 + v800
	if base.Ui32(v801) < base.Ui32(int32(256)) {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v807 = v793
	goto L249
L248:
	;
	v807 = v794
	goto L249
L249:
	;
	if base.Ui32(v801) < base.Ui32(int32(128)) {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v810 = v792
	goto L252
L251:
	;
	v810 = v807
	goto L252
L252:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 4, 4)))
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 4, 4)))
	v814 = F_sp_leading_bit(m, v813)
	mBase = m.M
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 4, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 4, 4)))
	v817 = F_sp_unsigned_bin_size(m, v816)
	mBase = m.M
	v818 = v814 + v817
	if base.Ui32(v818) < base.Ui32(int32(256)) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v825 = int32(2)
	goto L255
L254:
	;
	v825 = int32(3)
	goto L255
L255:
	;
	if base.Ui32(v818) < base.Ui32(int32(128)) {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v828 = int32(1)
	goto L258
L257:
	;
	v828 = v825
	goto L258
L258:
	;
	v831 = v801 + v810 + v818 + v828 + int32(1)
	if base.Ui32(v831) < base.Ui32(int32(256)) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v834 = v793
	goto L261
L260:
	;
	v834 = v794
	goto L261
L261:
	;
	if base.Ui32(v831) < base.Ui32(int32(128)) {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v837 = v792
	goto L264
L263:
	;
	v837 = v834
	goto L264
L264:
	;
	v838 = v837 + v831
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 12, 4))) = v838
	if v782 == int32(0) {
		v857 = v838
		goto L245
	} else {
		goto L265
	}
L265:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4)))
	if v842 == int32(0) {
		v857 = v838
		goto L245
	} else {
		goto L266
	}
L266:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 4, 4)))
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 4, 4)))
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 4, 4)))
	v852 = F_StoreECC_DSA_Sig(m, v842, v788+int32(12), v849, v851)
	mBase = m.M
	if v852 != 0 {
		v857 = int32(0)
		goto L245
	} else {
		goto L267
	}
L267:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 12, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4))) = v853 + v854
	v857 = v853
	goto L245
L268:
	;
	if v857 == int32(0) {
		v874 = v6
		goto L1
	} else {
		goto L269
	}
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v857
	goto L6
}
func F_wolfSSL_EVP_X_STATE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(0)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		if v9 == int32(14) {
			v12 = l0 + int32(32)
		} else {
			v12 = int32(0)
		}
		return v12
	}
}
func F_wolfSSL_EVP_add_digest(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 != int32(0))
}
func F_wolfSSL_EVP_aes_192_ecb(m *base.Module) int32 {
	return int32(15919849)
}
func F_wolfSSL_EVP_aes_256_ecb(m *base.Module) int32 {
	return int32(15919861)
}
func F_wolfSSL_EVP_chacha20_poly1305(m *base.Module) int32 {
	return int32(15919888)
}
func F_wolfSSL_EVP_get_hashinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	v4 = int32(0)
	v6 = F_strlen(m, l0)
	mBase = m.M
	if base.Ui32(v6) < base.Ui32(int32(3)) {
		v324 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v324
L2:
	;
	v9 = int32(4)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8799805, 0, 1))))
	if v14 == int32(0) {
		v37 = v13
		v38 = v14
		goto L5
	} else {
		goto L6
	}
L3:
	;
	if l1 != 0 {
		goto L97
	} else {
		goto L98
	}
L4:
	;
	if v38-v37 == int32(0) {
		v303 = v9
		goto L3
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	if v13 != v14 {
		v37 = v13
		v38 = v14
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v22 = int32(8799806)
	v23 = l0 + int32(1)
	goto L8
L8:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v27 == int32(0) {
		v37 = v26
		v38 = v27
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v37 = v26
	v38 = v27
	goto L5
L10:
	;
	v30 = int32(1)
	if v26 == v27 {
		v22 = v22 + v30
		v23 = v23 + v30
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817347, 0, 1))))
	if v46 == int32(0) {
		v69 = v45
		v70 = v46
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v70-v69 == int32(0) {
		v303 = v9
		goto L3
	} else {
		goto L21
	}
L14:
	;
	goto L13
L15:
	;
	if v45 != v46 {
		v69 = v45
		v70 = v46
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v54 = int32(8817348)
	v55 = l0 + int32(1)
	goto L17
L17:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v59 == int32(0) {
		v69 = v58
		v70 = v59
		goto L14
	} else {
		goto L19
	}
L18:
	;
	v69 = v58
	v70 = v59
	goto L14
L19:
	;
	v62 = int32(1)
	if v58 == v59 {
		v54 = v54 + v62
		v55 = v55 + v62
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813221, 0, 1))))
	if v78 == int32(0) {
		v101 = v77
		v102 = v78
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v102-v101 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	goto L22
L24:
	;
	if v77 != v78 {
		v101 = v77
		v102 = v78
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v86 = int32(8813222)
	v87 = l0 + int32(1)
	goto L26
L26:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v91 == int32(0) {
		v101 = v90
		v102 = v91
		goto L23
	} else {
		goto L28
	}
L27:
	;
	v101 = v90
	v102 = v91
	goto L23
L28:
	;
	v94 = int32(1)
	if v90 == v91 {
		v86 = v86 + v94
		v87 = v87 + v94
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v303 = int32(5)
	goto L3
L31:
	;
	goto L32
L32:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810609, 0, 1))))
	if v111 == int32(0) {
		v134 = v110
		v135 = v111
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v135-v134 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L34:
	;
	goto L33
L35:
	;
	if v110 != v111 {
		v134 = v110
		v135 = v111
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v119 = int32(8810610)
	v120 = l0 + int32(1)
	goto L37
L37:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v124 == int32(0) {
		v134 = v123
		v135 = v124
		goto L34
	} else {
		goto L39
	}
L38:
	;
	v134 = v123
	v135 = v124
	goto L34
L39:
	;
	v127 = int32(1)
	if v123 == v124 {
		v119 = v119 + v127
		v120 = v120 + v127
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v303 = int32(6)
	goto L3
L42:
	;
	goto L43
L43:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812810, 0, 1))))
	if v144 == int32(0) {
		v167 = v143
		v168 = v144
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v168-v167 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L45:
	;
	goto L44
L46:
	;
	if v143 != v144 {
		v167 = v143
		v168 = v144
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v152 = int32(8812811)
	v153 = l0 + int32(1)
	goto L48
L48:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	if v157 == int32(0) {
		v167 = v156
		v168 = v157
		goto L45
	} else {
		goto L50
	}
L49:
	;
	v167 = v156
	v168 = v157
	goto L45
L50:
	;
	v160 = int32(1)
	if v156 == v157 {
		v152 = v152 + v160
		v153 = v153 + v160
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v303 = int32(7)
	goto L3
L53:
	;
	goto L54
L54:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816124, 0, 1))))
	if v177 == int32(0) {
		v200 = v176
		v201 = v177
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v201-v200 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	goto L55
L57:
	;
	if v176 != v177 {
		v200 = v176
		v201 = v177
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v185 = int32(8816125)
	v186 = l0 + int32(1)
	goto L59
L59:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if v190 == int32(0) {
		v200 = v189
		v201 = v190
		goto L56
	} else {
		goto L61
	}
L60:
	;
	v200 = v189
	v201 = v190
	goto L56
L61:
	;
	v193 = int32(1)
	if v189 == v190 {
		v185 = v185 + v193
		v186 = v186 + v193
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v303 = int32(8)
	goto L3
L64:
	;
	goto L65
L65:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813249, 0, 1))))
	if v210 == int32(0) {
		v233 = v209
		v234 = v210
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v234-v233 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L67:
	;
	goto L66
L68:
	;
	if v209 != v210 {
		v233 = v209
		v234 = v210
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v218 = int32(8813250)
	v219 = l0 + int32(1)
	goto L70
L70:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	if v223 == int32(0) {
		v233 = v222
		v234 = v223
		goto L67
	} else {
		goto L72
	}
L71:
	;
	v233 = v222
	v234 = v223
	goto L67
L72:
	;
	v226 = int32(1)
	if v222 == v223 {
		v218 = v218 + v226
		v219 = v219 + v226
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	v303 = int32(16)
	goto L3
L75:
	;
	goto L76
L76:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810708, 0, 1))))
	if v243 == int32(0) {
		v266 = v242
		v267 = v243
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v267-v266 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L78:
	;
	goto L77
L79:
	;
	if v242 != v243 {
		v266 = v242
		v267 = v243
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v251 = int32(8810709)
	v252 = l0 + int32(1)
	goto L81
L81:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
	if v256 == int32(0) {
		v266 = v255
		v267 = v256
		goto L78
	} else {
		goto L83
	}
L82:
	;
	v266 = v255
	v267 = v256
	goto L78
L83:
	;
	v259 = int32(1)
	if v255 == v256 {
		v251 = v251 + v259
		v252 = v252 + v259
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	v303 = int32(17)
	goto L3
L86:
	;
	goto L87
L87:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8811604, 0, 1))))
	if v276 == int32(0) {
		v299 = v275
		v300 = v276
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v300-v299 != 0 {
		v324 = v4
		goto L1
	} else {
		goto L96
	}
L89:
	;
	goto L88
L90:
	;
	if v275 != v276 {
		v299 = v275
		v300 = v276
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v284 = int32(8811605)
	v285 = l0 + int32(1)
	goto L92
L92:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	if v289 == int32(0) {
		v299 = v288
		v300 = v289
		goto L89
	} else {
		goto L94
	}
L93:
	;
	v299 = v288
	v300 = v289
	goto L89
L94:
	;
	v292 = int32(1)
	if v288 == v289 {
		v284 = v284 + v292
		v285 = v285 + v292
		goto L92
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	v303 = int32(3)
	goto L3
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v303
	goto L99
L98:
	;
	goto L99
L99:
	;
	v308 = v303 - int32(1)
	if base.Ui32(v308) <= base.Ui32(int32(19)) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if l2 != 0 {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v316 = v315
	goto L103
L102:
	;
	v316 = int32(-173)
	goto L103
L103:
	;
	goto L100
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v316
	goto L106
L105:
	;
	goto L106
L106:
	;
	v324 = int32(base.Ui32(v316^int32(-1)) >> (uint(int32(31)) % 32))
	goto L1
}
func F_wolfSSL_EVP_sha1(m *base.Module) int32 {
	var v2 int32
	_ = v2
	v2 = F_wolfSSL_EVP_get_digestbyname(m, int32(8817347))
	return v2
}
func F_wolfSSL_EVP_sha384(m *base.Module) int32 {
	var v2 int32
	_ = v2
	v2 = F_wolfSSL_EVP_get_digestbyname(m, int32(8812810))
	return v2
}

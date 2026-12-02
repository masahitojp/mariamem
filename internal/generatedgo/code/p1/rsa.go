package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_RsaSign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	var v37 int32
	_ = v37
	if l5 == int32(8) {
		if base.Ui32(int32(2)) < base.Ui32(l6-int32(4)) {
			v37 = int32(-173)
			return v37
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v23 = F_wc_RsaPSS_Sign(m, l1, l2, l3, v17, l6+int32(2), l6-int32(3), l7, v22)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v32 = v23
				if v32 <= int32(0) {
					v37 = v32
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v32
					v37 = int32(0)
				}
				return v37
			}
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v29 = F_wc_RsaSSL_Sign(m, l1, l2, l3, v27, l7, v28)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v32 = v29
			if v32 <= int32(0) {
				v37 = v32
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v32
				v37 = int32(0)
			}
			return v37
		}
	}
}
func F_RsaVerify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	if l4&int32(-3) == int32(8) {
		if base.Ui32(int32(2)) < base.Ui32(l5-int32(4)) {
			v29 = int32(-173)
			return v29
		} else {
			v22 = F_wc_RsaPSS_VerifyInline(m, l1, l2, l3, l5+int32(2), l5-int32(3), l6)
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				return v22
			}
		}
	} else {
		v27 = F_wc_RsaSSL_VerifyInline(m, l1, l2, l3, l6)
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = v27
			return v29
		}
	}
}
func F_SetRsaExternal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v436 int32
	_ = v436
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v526 int32
	_ = v526
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v616 int32
	_ = v616
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v9 = F_wolfssl_bn_set_value(m, l0, v5)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	return int32(0)
L5:
	;
	goto L4
L6:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16488, 4)))
	if v106 != int32(1) {
		goto L44
	} else {
		goto L45
	}
L7:
	;
	return int32(0)
L8:
	;
	if v9 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v15 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	goto L11
L11:
	;
	return int32(0)
L12:
	;
	return int32(0)
L13:
	;
	if v85 == int32(0) {
		goto L6
	} else {
		goto L43
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L12
L15:
	;
	v19 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L18
	}
L16:
	;
	v43 = v15
	v44 = int32(0)
	goto L17
L17:
	;
	v46 = v5 + int32(2060)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v48 = int32(0)
	v57 = base.B2i32(v46 == v48) | base.B2i32(v47 == v48)
	if v57 != 0 {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	if v19 == int32(0) {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v23 = int32(0)
	base.MemoryFill(m, v19, v23, int32(2068))
	v27 = v19 + int32(8)
	if v27 == v23 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v19
	v43 = v19
	v44 = v19
	goto L17
L21:
	;
	goto L20
L22:
	;
	goto L23
L23:
	;
	v31 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v31
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 1))) = uint8(v31)
	v37 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2, 2))) = uint16(v37)
	goto L20
L24:
	;
	if v44 == int32(0) {
		goto L13
	} else {
		goto L40
	}
L25:
	;
	v58 = int32(-98)
	goto L27
L26:
	;
	v58 = v48
	goto L27
L27:
	;
	v60 = base.B2i32(v46 == v47)
	if v46 == v47 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v61 = v58
	goto L30
L29:
	;
	v61 = int32(-98)
	goto L30
L30:
	;
	if v46 == v47 {
		v85 = v61
		goto L31
	} else {
		goto L32
	}
L31:
	;
	goto L24
L32:
	;
	if v57 != 0 {
		v85 = v61
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 2))))
	if base.Ui32(v64) < base.Ui32(v63) {
		v85 = int32(-98)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	if v63 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v80)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))) = uint8(v82)
	v85 = int32(0)
	goto L31
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = int32(0)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v71 = v63 << (uint(int32(2)) % 32)
	if v71 == int32(0) {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	base.MemoryCopy(m, v47+int32(8), v5+int32(2068), v71)
	goto L35
L40:
	;
	if v85 == int32(0) {
		goto L13
	} else {
		goto L41
	}
L41:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	F_wolfSSL_Free(m, v44)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L7
	} else {
		goto L42
	}
L42:
	;
	goto L14
L43:
	;
	goto L12
L44:
	;
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v656 = v654 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v656)
	return int32(1)
L45:
	;
	v109 = int32(0)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v110 == v109 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	v199 = int32(0)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v200 == v199 {
		goto L83
	} else {
		goto L84
	}
L47:
	;
	return int32(0)
L48:
	;
	if v180 == int32(0) {
		goto L46
	} else {
		goto L78
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	goto L47
L50:
	;
	v114 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L7
	} else {
		goto L53
	}
L51:
	;
	v138 = v110
	v139 = v109
	goto L52
L52:
	;
	v141 = v5 + int32(4120)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
	v143 = int32(0)
	v152 = base.B2i32(v141 == v143) | base.B2i32(v142 == v143)
	if v152 != 0 {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	if v114 == int32(0) {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v118 = int32(0)
	base.MemoryFill(m, v114, v118, int32(2068))
	v122 = v114 + int32(8)
	if v122 == v118 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v114
	v138 = v114
	v139 = v114
	goto L52
L56:
	;
	goto L55
L57:
	;
	goto L58
L58:
	;
	v126 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))) = uint16(v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4))) = v126
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))) = uint8(v126)
	v132 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 2))) = uint16(v132)
	goto L55
L59:
	;
	if v139 == int32(0) {
		goto L48
	} else {
		goto L75
	}
L60:
	;
	v153 = int32(-98)
	goto L62
L61:
	;
	v153 = v143
	goto L62
L62:
	;
	v155 = base.B2i32(v141 == v142)
	if v141 == v142 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v156 = v153
	goto L65
L64:
	;
	v156 = int32(-98)
	goto L65
L65:
	;
	if v141 == v142 {
		v180 = v156
		goto L66
	} else {
		goto L67
	}
L66:
	;
	goto L59
L67:
	;
	if v152 != 0 {
		v180 = v156
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))))
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 2, 2))))
	if base.Ui32(v159) < base.Ui32(v158) {
		v180 = int32(-98)
		goto L66
	} else {
		goto L69
	}
L69:
	;
	if v158 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))) = uint16(v175)
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 1))) = uint8(v177)
	v180 = int32(0)
	goto L66
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4))) = int32(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v166 = v158 << (uint(int32(2)) % 32)
	if v166 == int32(0) {
		goto L70
	} else {
		goto L74
	}
L74:
	;
	base.MemoryCopy(m, v142+int32(8), v5+int32(4128), v166)
	goto L70
L75:
	;
	if v180 == int32(0) {
		goto L48
	} else {
		goto L76
	}
L76:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	F_wolfSSL_Free(m, v139)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L7
	} else {
		goto L77
	}
L77:
	;
	goto L49
L78:
	;
	goto L47
L79:
	;
	v289 = int32(0)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v290 == v289 {
		goto L116
	} else {
		goto L117
	}
L80:
	;
	return int32(0)
L81:
	;
	if v270 == int32(0) {
		goto L79
	} else {
		goto L111
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
	goto L80
L83:
	;
	v204 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L7
	} else {
		goto L86
	}
L84:
	;
	v228 = v200
	v229 = v199
	goto L85
L85:
	;
	v231 = v5 + int32(6180)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4)))
	v233 = int32(0)
	v242 = base.B2i32(v231 == v233) | base.B2i32(v232 == v233)
	if v242 != 0 {
		goto L93
	} else {
		goto L94
	}
L86:
	;
	if v204 == int32(0) {
		goto L82
	} else {
		goto L87
	}
L87:
	;
	v208 = int32(0)
	base.MemoryFill(m, v204, v208, int32(2068))
	v212 = v204 + int32(8)
	if v212 == v208 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v204
	v228 = v204
	v229 = v204
	goto L85
L89:
	;
	goto L88
L90:
	;
	goto L91
L91:
	;
	v216 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 2))) = uint16(v216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4))) = v216
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 1))) = uint8(v216)
	v222 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 2, 2))) = uint16(v222)
	goto L88
L92:
	;
	if v229 == int32(0) {
		goto L81
	} else {
		goto L108
	}
L93:
	;
	v243 = int32(-98)
	goto L95
L94:
	;
	v243 = v233
	goto L95
L95:
	;
	v245 = base.B2i32(v231 == v232)
	if v231 == v232 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v246 = v243
	goto L98
L97:
	;
	v246 = int32(-98)
	goto L98
L98:
	;
	if v231 == v232 {
		v270 = v246
		goto L99
	} else {
		goto L100
	}
L99:
	;
	goto L92
L100:
	;
	if v242 != 0 {
		v270 = v246
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))))
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2, 2))))
	if base.Ui32(v249) < base.Ui32(v248) {
		v270 = int32(-98)
		goto L99
	} else {
		goto L102
	}
L102:
	;
	if v248 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))) = uint16(v265)
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v267)
	v270 = int32(0)
	goto L99
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(0)
	goto L103
L105:
	;
	goto L106
L106:
	;
	v256 = v248 << (uint(int32(2)) % 32)
	if v256 == int32(0) {
		goto L103
	} else {
		goto L107
	}
L107:
	;
	base.MemoryCopy(m, v232+int32(8), v5+int32(6188), v256)
	goto L103
L108:
	;
	if v270 == int32(0) {
		goto L81
	} else {
		goto L109
	}
L109:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 4)))
	F_wolfSSL_Free(m, v229)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L7
	} else {
		goto L110
	}
L110:
	;
	goto L82
L111:
	;
	goto L80
L112:
	;
	v379 = int32(0)
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v380 == v379 {
		goto L149
	} else {
		goto L150
	}
L113:
	;
	return int32(0)
L114:
	;
	if v360 == int32(0) {
		goto L112
	} else {
		goto L144
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	goto L113
L116:
	;
	v294 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L7
	} else {
		goto L119
	}
L117:
	;
	v318 = v290
	v319 = v289
	goto L118
L118:
	;
	v321 = v5 + int32(8240)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	v323 = int32(0)
	v332 = base.B2i32(v321 == v323) | base.B2i32(v322 == v323)
	if v332 != 0 {
		goto L126
	} else {
		goto L127
	}
L119:
	;
	if v294 == int32(0) {
		goto L115
	} else {
		goto L120
	}
L120:
	;
	v298 = int32(0)
	base.MemoryFill(m, v294, v298, int32(2068))
	v302 = v294 + int32(8)
	if v302 == v298 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v294
	v318 = v294
	v319 = v294
	goto L118
L122:
	;
	goto L121
L123:
	;
	goto L124
L124:
	;
	v306 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 2))) = uint16(v306)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 8, 4))) = v306
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 1))) = uint8(v306)
	v312 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 2, 2))) = uint16(v312)
	goto L121
L125:
	;
	if v319 == int32(0) {
		goto L114
	} else {
		goto L141
	}
L126:
	;
	v333 = int32(-98)
	goto L128
L127:
	;
	v333 = v323
	goto L128
L128:
	;
	v335 = base.B2i32(v321 == v322)
	if v321 == v322 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v336 = v333
	goto L131
L130:
	;
	v336 = int32(-98)
	goto L131
L131:
	;
	if v321 == v322 {
		v360 = v336
		goto L132
	} else {
		goto L133
	}
L132:
	;
	goto L125
L133:
	;
	if v332 != 0 {
		v360 = v336
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v338 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 2))))
	v339 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 2, 2))))
	if base.Ui32(v339) < base.Ui32(v338) {
		v360 = int32(-98)
		goto L132
	} else {
		goto L135
	}
L135:
	;
	if v338 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v355 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 2))) = uint16(v355)
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 1))) = uint8(v357)
	v360 = int32(0)
	goto L132
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 8, 4))) = int32(0)
	goto L136
L138:
	;
	goto L139
L139:
	;
	v346 = v338 << (uint(int32(2)) % 32)
	if v346 == int32(0) {
		goto L136
	} else {
		goto L140
	}
L140:
	;
	base.MemoryCopy(m, v322+int32(8), v5+int32(8248), v346)
	goto L136
L141:
	;
	if v360 == int32(0) {
		goto L114
	} else {
		goto L142
	}
L142:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4)))
	F_wolfSSL_Free(m, v319)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L7
	} else {
		goto L143
	}
L143:
	;
	goto L115
L144:
	;
	goto L113
L145:
	;
	v469 = int32(0)
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v470 == v469 {
		goto L182
	} else {
		goto L183
	}
L146:
	;
	return int32(0)
L147:
	;
	if v450 == int32(0) {
		goto L145
	} else {
		goto L177
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	goto L146
L149:
	;
	v384 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L7
	} else {
		goto L152
	}
L150:
	;
	v408 = v380
	v409 = v379
	goto L151
L151:
	;
	v411 = v5 + int32(10300)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 4, 4)))
	v413 = int32(0)
	v422 = base.B2i32(v411 == v413) | base.B2i32(v412 == v413)
	if v422 != 0 {
		goto L159
	} else {
		goto L160
	}
L152:
	;
	if v384 == int32(0) {
		goto L148
	} else {
		goto L153
	}
L153:
	;
	v388 = int32(0)
	base.MemoryFill(m, v384, v388, int32(2068))
	v392 = v384 + int32(8)
	if v392 == v388 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4))) = v392
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v384
	v408 = v384
	v409 = v384
	goto L151
L155:
	;
	goto L154
L156:
	;
	goto L157
L157:
	;
	v396 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 2))) = uint16(v396)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 8, 4))) = v396
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 4, 1))) = uint8(v396)
	v402 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 2, 2))) = uint16(v402)
	goto L154
L158:
	;
	if v409 == int32(0) {
		goto L147
	} else {
		goto L174
	}
L159:
	;
	v423 = int32(-98)
	goto L161
L160:
	;
	v423 = v413
	goto L161
L161:
	;
	v425 = base.B2i32(v411 == v412)
	if v411 == v412 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v426 = v423
	goto L164
L163:
	;
	v426 = int32(-98)
	goto L164
L164:
	;
	if v411 == v412 {
		v450 = v426
		goto L165
	} else {
		goto L166
	}
L165:
	;
	goto L158
L166:
	;
	if v422 != 0 {
		v450 = v426
		goto L165
	} else {
		goto L167
	}
L167:
	;
	v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 2))))
	v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 2, 2))))
	if base.Ui32(v429) < base.Ui32(v428) {
		v450 = int32(-98)
		goto L165
	} else {
		goto L168
	}
L168:
	;
	if v428 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 2))) = uint16(v445)
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 4, 1))) = uint8(v447)
	v450 = int32(0)
	goto L165
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 8, 4))) = int32(0)
	goto L169
L171:
	;
	goto L172
L172:
	;
	v436 = v428 << (uint(int32(2)) % 32)
	if v436 == int32(0) {
		goto L169
	} else {
		goto L173
	}
L173:
	;
	base.MemoryCopy(m, v412+int32(8), v5+int32(10308), v436)
	goto L169
L174:
	;
	if v450 == int32(0) {
		goto L147
	} else {
		goto L175
	}
L175:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 4, 4)))
	F_wolfSSL_Free(m, v409)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L7
	} else {
		goto L176
	}
L176:
	;
	goto L148
L177:
	;
	goto L146
L178:
	;
	v559 = int32(0)
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v560 == v559 {
		goto L214
	} else {
		goto L215
	}
L179:
	;
	return int32(0)
L180:
	;
	if v540 == int32(0) {
		goto L178
	} else {
		goto L210
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	goto L179
L182:
	;
	v474 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L7
	} else {
		goto L185
	}
L183:
	;
	v498 = v470
	v499 = v469
	goto L184
L184:
	;
	v501 = v5 + int32(12360)
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 4, 4)))
	v503 = int32(0)
	v512 = base.B2i32(v501 == v503) | base.B2i32(v502 == v503)
	if v512 != 0 {
		goto L192
	} else {
		goto L193
	}
L185:
	;
	if v474 == int32(0) {
		goto L181
	} else {
		goto L186
	}
L186:
	;
	v478 = int32(0)
	base.MemoryFill(m, v474, v478, int32(2068))
	v482 = v474 + int32(8)
	if v482 == v478 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 4, 4))) = v482
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v474
	v498 = v474
	v499 = v474
	goto L184
L188:
	;
	goto L187
L189:
	;
	goto L190
L190:
	;
	v486 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 2))) = uint16(v486)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 8, 4))) = v486
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 4, 1))) = uint8(v486)
	v492 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 2, 2))) = uint16(v492)
	goto L187
L191:
	;
	if v499 == int32(0) {
		goto L180
	} else {
		goto L207
	}
L192:
	;
	v513 = int32(-98)
	goto L194
L193:
	;
	v513 = v503
	goto L194
L194:
	;
	v515 = base.B2i32(v501 == v502)
	if v501 == v502 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v516 = v513
	goto L197
L196:
	;
	v516 = int32(-98)
	goto L197
L197:
	;
	if v501 == v502 {
		v540 = v516
		goto L198
	} else {
		goto L199
	}
L198:
	;
	goto L191
L199:
	;
	if v512 != 0 {
		v540 = v516
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 2))))
	v519 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 2, 2))))
	if base.Ui32(v519) < base.Ui32(v518) {
		v540 = int32(-98)
		goto L198
	} else {
		goto L201
	}
L201:
	;
	if v518 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	v535 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 2))) = uint16(v535)
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 1))) = uint8(v537)
	v540 = int32(0)
	goto L198
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 8, 4))) = int32(0)
	goto L202
L204:
	;
	goto L205
L205:
	;
	v526 = v518 << (uint(int32(2)) % 32)
	if v526 == int32(0) {
		goto L202
	} else {
		goto L206
	}
L206:
	;
	base.MemoryCopy(m, v502+int32(8), v5+int32(12368), v526)
	goto L202
L207:
	;
	if v540 == int32(0) {
		goto L180
	} else {
		goto L208
	}
L208:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 4, 4)))
	F_wolfSSL_Free(m, v499)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L7
	} else {
		goto L209
	}
L209:
	;
	goto L181
L210:
	;
	goto L179
L211:
	;
	return int32(0)
L212:
	;
	if v630 == int32(0) {
		goto L44
	} else {
		goto L242
	}
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
	goto L211
L214:
	;
	v564 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L7
	} else {
		goto L217
	}
L215:
	;
	v588 = v560
	v589 = v559
	goto L216
L216:
	;
	v591 = v5 + int32(14420)
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 4, 4)))
	v593 = int32(0)
	v602 = base.B2i32(v591 == v593) | base.B2i32(v592 == v593)
	if v602 != 0 {
		goto L224
	} else {
		goto L225
	}
L217:
	;
	if v564 == int32(0) {
		goto L213
	} else {
		goto L218
	}
L218:
	;
	v568 = int32(0)
	base.MemoryFill(m, v564, v568, int32(2068))
	v572 = v564 + int32(8)
	if v572 == v568 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 4, 4))) = v572
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v564
	v588 = v564
	v589 = v564
	goto L216
L220:
	;
	goto L219
L221:
	;
	goto L222
L222:
	;
	v576 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 2))) = uint16(v576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 8, 4))) = v576
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 4, 1))) = uint8(v576)
	v582 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 2, 2))) = uint16(v582)
	goto L219
L223:
	;
	if v589 == int32(0) {
		goto L212
	} else {
		goto L239
	}
L224:
	;
	v603 = int32(-98)
	goto L226
L225:
	;
	v603 = v593
	goto L226
L226:
	;
	v605 = base.B2i32(v591 == v592)
	if v591 == v592 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v606 = v603
	goto L229
L228:
	;
	v606 = int32(-98)
	goto L229
L229:
	;
	if v591 == v592 {
		v630 = v606
		goto L230
	} else {
		goto L231
	}
L230:
	;
	goto L223
L231:
	;
	if v602 != 0 {
		v630 = v606
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v608 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 2))))
	v609 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 2, 2))))
	if base.Ui32(v609) < base.Ui32(v608) {
		v630 = int32(-98)
		goto L230
	} else {
		goto L233
	}
L233:
	;
	if v608 == int32(0) {
		goto L235
	} else {
		goto L236
	}
L234:
	;
	v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))) = uint16(v625)
	v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 4, 1))) = uint8(v627)
	v630 = int32(0)
	goto L230
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 8, 4))) = int32(0)
	goto L234
L236:
	;
	goto L237
L237:
	;
	v616 = v608 << (uint(int32(2)) % 32)
	if v616 == int32(0) {
		goto L234
	} else {
		goto L238
	}
L238:
	;
	base.MemoryCopy(m, v592+int32(8), v5+int32(14428), v616)
	goto L234
L239:
	;
	if v630 == int32(0) {
		goto L212
	} else {
		goto L240
	}
L240:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 4, 4)))
	F_wolfSSL_Free(m, v589)
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L7
	} else {
		goto L241
	}
L241:
	;
	goto L213
L242:
	;
	goto L211
}

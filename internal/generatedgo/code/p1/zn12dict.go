package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12dict_index_t17clear_instant_addEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v52 int32
	_ = v52
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v9 = int32(1023)
	v10 = int32(base.Ui32(v6)>>(uint(int32(20))%32)) & v9
	v12 = v6 & v9
	if base.Ui32(v10) < base.Ui32(v12) {
		v18 = v10
		v19 = v10 * int32(12)
		for {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v19)), 0, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 8))) = int64(-8589934592)
			v29 = v18 + int32(1)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v32 = v30 & int32(1023)
			if base.Ui32(v29) < base.Ui32(v32) {
				v18 = v29
				v19 = v19 + int32(12)
				continue
			} else {
				break
			}
			break
		}
		v35 = v30
		v38 = v32
	} else {
		v35 = v6
		v38 = v12
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v35&int32(-1072693249) | v38<<(uint(int32(20))%32)
	v52 = int32(base.Ui32(int32(base.Ui32(v35)>>(uint(int32(10))%32))&int32(1023)+int32(7)) >> (uint(int32(3)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v52)
	return
}
func F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v113 int64
	_ = v113
	var v115 int64
	_ = v115
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452, v452__h uint64
	_, _ = v452, v452__h
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492, v492__h uint64
	_, _ = v492, v492__h
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v531 int32
	_ = v531
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int64
	_ = v586
	var v603 int32
	_ = v603
	if l4&int32(1) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8891138), int32(8703950), int32(131))
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L20
	} else {
		goto L128
	}
L2:
	;
	if base.Ui32(int32(127)) < base.Ui32(l5) {
		goto L1
	} else {
		goto L17
	}
L3:
	;
	v16 = l4 & int32(-66)
	v57 = base.B2i32(v16 == int32(0)) | base.B2i32(v16 == int32(12288))
	goto L2
L4:
	;
	goto L5
L5:
	;
	v25 = int32(base.Ui32(l4)>>(uint(int32(1))%32)) & int32(15)
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if l4&int32(32) == int32(0) {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v41 = int32(base.Ui32(l4)>>(uint(int32(8))%32)) & int32(15)
	if base.Ui32(int32(9)) <= base.Ui32(v41-int32(1)) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	if base.Ui32(int32(5)) < base.Ui32(v25) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(v33) < base.Ui32(v25) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32(int32(14)) < base.Ui32(v33) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	if v41 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v57 = base.B2i32(v25 == int32(0)) & int32(base.Ui32(l4)>>(uint(int32(7))%32))
	goto L2
L16:
	;
	v57 = base.B2i32(l4&int32(128) == int32(0))
	goto L2
L17:
	;
	if v57 == int32(0) {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v62 = int32(0)
	v65 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v62, int32(100), v62)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(36))), 0, 4)))
	v86 = v84 + int32(400)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(24))), 0, 4)))
	if base.Ui32(v89) < base.Ui32(v86) {
		goto L25
	} else {
		goto L26
	}
L20:
	;
	return int32(0)
L21:
	;
	if v65 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v81 = v72
	goto L19
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v65
	v81 = v65
	goto L19
L25:
	;
	v92 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v65, int32(400))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L20
	} else {
		goto L28
	}
L26:
	;
	v99 = v81
	v100 = v84
	v101 = v86
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(36))), 0, 4))) = v101
	v105 = v99 + v100
	base.MemoryFill(m, v105, int32(0), int32(400))
	v110 = v105 + int32(356)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 8))) = int64(17179869184)
	v113 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8))) = v113
	v115 = int64(240518168576)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 112, 8))) = v115
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 104, 8))) = v113
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 96, 8))) = v115
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 8))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4))) = v65
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 36, 4))) = l4&int32(16383) | v126&int32(-2097152) | l5<<(uint(int32(14))%32)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v135 = int32(1)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v139 = F___wrap_malloc(m, v134+v135)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L20
	} else {
		goto L29
	}
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(36))), 0, 4)))
	v99 = v92
	v100 = v96
	v101 = v96 + int32(400)
	goto L27
L29:
	;
	v142 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v139)), 0, 1))) = uint8(v142)
	if v134 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	base.MemoryCopy(m, v139, v136, v134)
	goto L32
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 176, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4))) = v139
	v147 = int32(47)
	v148 = F___strchrnul(m, v139, v147)
	mBase = m.M
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v150 == v147 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 4))) = l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 79, 1))) = uint8(v323)
	if l1 != 0 {
		goto L90
	} else {
		goto L91
	}
L34:
	;
	if v154 == int32(0) {
		v323 = v135
		goto L33
	} else {
		goto L38
	}
L35:
	;
	v154 = v148
	goto L37
L36:
	;
	v154 = int32(0)
	goto L37
L37:
	;
	goto L34
L38:
	;
	v157 = F_strlen(m, v139)
	mBase = m.M
	if base.Ui32(v157) < base.Ui32(int32(7)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v323 = int32(0)
	goto L33
L40:
	;
	v160 = int32(8826746)
	goto L43
L41:
	;
	if v201-v203 == int32(0) {
		v323 = v135
		goto L33
	} else {
		goto L56
	}
L43:
	;
	goto L44
L44:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	if v167 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	goto L41
L46:
	;
	v199 = v160
	v201 = int32(0)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v175 = v139 + int32(1)
	v176 = v160
	v177 = int32(5)
	v178 = v167
	goto L50
L49:
	;
	v199 = v195
	v201 = v197
	goto L45
L50:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	if v178 != v180 {
		v195 = v176
		v197 = v178
		goto L49
	} else {
		goto L52
	}
L51:
	;
	v195 = v189
	v197 = int32(0)
	goto L49
L52:
	;
	if v180 == int32(0) {
		v195 = v176
		v197 = v178
		goto L49
	} else {
		goto L53
	}
L53:
	;
	if v177 == int32(0) {
		v195 = v176
		v197 = v178
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v186 = int32(1)
	v189 = v176 + v186
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	if v190 != 0 {
		v175 = v175 + v186
		v176 = v189
		v177 = v177 - v186
		v178 = v190
		goto L50
	} else {
		goto L55
	}
L55:
	;
	goto L51
L56:
	;
	if base.Ui32(v157) < base.Ui32(int32(20)) {
		goto L39
	} else {
		goto L57
	}
L57:
	;
	v215 = int32(8826939)
	goto L60
L58:
	;
	if v256-v258 == int32(0) {
		v323 = v135
		goto L33
	} else {
		goto L73
	}
L60:
	;
	goto L61
L61:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	if v222 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	goto L58
L63:
	;
	v254 = v215
	v256 = int32(0)
	goto L62
L64:
	;
	goto L65
L65:
	;
	v230 = v139 + int32(1)
	v231 = v215
	v232 = int32(18)
	v233 = v222
	goto L67
L66:
	;
	v254 = v250
	v256 = v252
	goto L62
L67:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
	if v233 != v235 {
		v250 = v231
		v252 = v233
		goto L66
	} else {
		goto L69
	}
L68:
	;
	v250 = v244
	v252 = int32(0)
	goto L66
L69:
	;
	if v235 == int32(0) {
		v250 = v231
		v252 = v233
		goto L66
	} else {
		goto L70
	}
L70:
	;
	if v232 == int32(0) {
		v250 = v231
		v252 = v233
		goto L66
	} else {
		goto L71
	}
L71:
	;
	v241 = int32(1)
	v244 = v231 + v241
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
	if v245 != 0 {
		v230 = v230 + v241
		v231 = v244
		v232 = v232 - v241
		v233 = v245
		goto L67
	} else {
		goto L72
	}
L72:
	;
	goto L68
L73:
	;
	v268 = int32(8826959)
	goto L76
L74:
	;
	if v309-v311 == int32(0) {
		v323 = v135
		goto L33
	} else {
		goto L89
	}
L76:
	;
	goto L77
L77:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	if v275 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	goto L74
L79:
	;
	v307 = v268
	v309 = int32(0)
	goto L78
L80:
	;
	goto L81
L81:
	;
	v283 = v139 + int32(1)
	v284 = v268
	v285 = int32(18)
	v286 = v275
	goto L83
L82:
	;
	v307 = v303
	v309 = v305
	goto L78
L83:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	if v286 != v288 {
		v303 = v284
		v305 = v286
		goto L82
	} else {
		goto L85
	}
L84:
	;
	v303 = v297
	v305 = int32(0)
	goto L82
L85:
	;
	if v288 == int32(0) {
		v303 = v284
		v305 = v286
		goto L82
	} else {
		goto L86
	}
L86:
	;
	if v285 == int32(0) {
		v303 = v284
		v305 = v286
		goto L82
	} else {
		goto L87
	}
L87:
	;
	v294 = int32(1)
	v297 = v284 + v294
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))))
	if v298 != 0 {
		v283 = v283 + v294
		v284 = v297
		v285 = v285 - v294
		v286 = v298
		goto L83
	} else {
		goto L88
	}
L88:
	;
	goto L84
L89:
	;
	goto L39
L90:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v328 = v326
	goto L92
L91:
	;
	v328 = int32(-1)
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 4))) = v328
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 44, 4)))
	v331 = int32(-1072693249)
	v333 = int32(20)
	v335 = int32(1072693248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 44, 4))) = v330&v331 | l3<<(uint(v333)%32)&v335
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 40, 4)))
	v348 = v339&v331 | (l2<<(uint(v333)%32)+int32(3145728))&v335
	v351 = int32(base.Ui32(v348)>>(uint(v333)%32)) - l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 40, 4))) = v351<<(uint(int32(10))%32)&int32(1047552) | v348&int32(-1047553)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+int32(24))), 0, 4)))
	v367 = v351 & int32(1023) * v333
	v371 = (v367 + int32(4)) & int32(65528)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+int32(36))), 0, 4)))
	v375 = v371 + v374
	if base.Ui32(v363) < base.Ui32(v375) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 52, 4))) = v396
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+int32(24))), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+int32(36))), 0, 4)))
	v406 = l3 << (uint(int32(5)) % 32)
	v407 = v404 + v406
	if base.Ui32(v401) < base.Ui32(v407) {
		goto L100
	} else {
		goto L101
	}
L94:
	;
	v378 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v65, v367)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L20
	} else {
		goto L97
	}
L95:
	;
	v386 = v375
	v387 = v360
	v388 = v374
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+int32(36))), 0, 4))) = v386
	v396 = v387 + v388
	goto L93
L97:
	;
	if v378 == int32(0) {
		v396 = int32(0)
		goto L93
	} else {
		goto L98
	}
L98:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+int32(36))), 0, 4)))
	v386 = v384 + v371
	v387 = v378
	v388 = v384
	goto L96
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4))) = v428
	if l3 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L100:
	;
	v410 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v65, v406)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L20
	} else {
		goto L103
	}
L101:
	;
	v418 = v407
	v419 = v398
	v420 = v404
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+int32(36))), 0, 4))) = v418
	v428 = v419 + v420
	goto L99
L103:
	;
	if v410 == int32(0) {
		v428 = int32(0)
		goto L99
	} else {
		goto L104
	}
L104:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(36))), 0, 4)))
	v418 = v416 + v406
	v419 = v410
	v420 = v416
	goto L102
L105:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+int32(24))), 0, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+int32(36))), 0, 4)))
	v550 = v548 - int32(-64)
	if base.Ui32(v545) < base.Ui32(v550) {
		goto L118
	} else {
		goto L119
	}
L106:
	;
	v433 = l3 & int32(3)
	if v433 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v444 = l3<<(uint(int32(5))%32) - int32(32)
	v445 = v433
	goto L110
L108:
	;
	v462 = l3
	goto L109
L109:
	;
	if base.Ui32(l3) < base.Ui32(int32(4)) {
		goto L105
	} else {
		goto L113
	}
L110:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4)))
	v451 = v450 + v444
	v452, v452__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v451, int32(16), v452, v452__h)
	base.Simd_p_v128_store(m, v451, int32(0), v452, v452__h)
	v461 = v445 - int32(1)
	if v461 != 0 {
		v444 = v444 - int32(32)
		v445 = v461
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v462 = l3 & int32(-4)
	goto L109
L112:
	;
	goto L111
L113:
	;
	v478 = v462
	v482 = v462<<(uint(int32(5))%32) + int32(-64)
	goto L114
L114:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4)))
	v489 = v488 + v482
	v492, v492__h = 0x0, 0x0
	v493 = int32(0)
	base.Simd_p_v128_store(m, v489+int32(48), v493, v492, v492__h)
	v495 = int32(32)
	base.Simd_p_v128_store(m, v489+v495, v493, v492, v492__h)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4)))
	v501 = v500 + v482
	v503 = int32(16)
	base.Simd_p_v128_store(m, v501, v503, v492, v492__h)
	base.Simd_p_v128_store(m, v501, v493, v492, v492__h)
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4)))
	v511 = v508 + v482 - v495
	base.Simd_p_v128_store(m, v511, v503, v492, v492__h)
	base.Simd_p_v128_store(m, v511, v493, v492, v492__h)
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4)))
	v521 = v518 + v482 + int32(-64)
	base.Simd_p_v128_store(m, v521, v503, v492, v492__h)
	base.Simd_p_v128_store(m, v521, v493, v492, v492__h)
	v531 = v478 - int32(4)
	if v531 != 0 {
		v478 = v531
		v482 = v482 - int32(128)
		goto L114
	} else {
		goto L116
	}
L115:
	;
	goto L105
L116:
	;
	goto L115
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 252, 4))) = v573
	v575 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 37, 2))))
	if v575&int32(896) != 0 {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	v554 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v65, int32(64))
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L20
	} else {
		goto L121
	}
L119:
	;
	v563 = v550
	v564 = v542
	v565 = v548
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+int32(36))), 0, 4))) = v563
	v573 = v564 + v565
	goto L117
L121:
	;
	if v554 == int32(0) {
		v573 = int32(0)
		goto L117
	} else {
		goto L122
	}
L122:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+int32(36))), 0, 4)))
	v563 = v560 - int32(-64)
	v564 = v554
	v565 = v560
	goto L120
L123:
	;
	v578 = F__Z10fts_createP12dict_table_t(m, v105)
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L20
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v586 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 196, 8))) = v586
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 184, 8))) = v586
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 180, 4))) = v105 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 192, 4))) = v105 + int32(196)
	return v105
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 340, 4))) = v578
	v581 = F__Z16fts_cache_createP12dict_table_t(m, v105)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L20
	} else {
		goto L127
	}
L127:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 8, 4))) = v581
	goto L125
L128:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

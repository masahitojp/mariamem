package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_unexpected_eos(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-3)
	return int32(1)
}
func F_unlink(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v12 = m.G1
	v14 = v12 + int32(328)
	v17 = F___wasilibc_find_relpath_alloc(m, l0, v7+int32(12), v14, v12+int32(332))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(-1) {
			v23 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(44)
			v28 = int32(-1)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v27 = F___wasilibc_nocwd___wasilibc_unlinkat(m, v17, v26)
			mBase = m.M
			v28 = v27
		}
		m.G0 = v7 + int32(16)
		return v28
	}
}
func F_unmap_range(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v175 int64
	_ = v175
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int64
	_ = v203
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v252 int64
	_ = v252
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v277 int32
	_ = v277
	var v279 int64
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int64
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int64
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v326 int64
	_ = v326
	var v330 int64
	_ = v330
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v365 int64
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v406 int64
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int64
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v436 int64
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
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v463 int64
	_ = v463
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v522 int64
	_ = v522
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v540 int32
	_ = v540
	var v558 int32
	_ = v558
	var v566 int32
	_ = v566
	var v587 int32
	_ = v587
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	v3 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(48)
	m.G0 = v27
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4)))
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v35 = v30
	v38 = v3
	goto L4
L2:
	;
	v78 = v3
	goto L3
L3:
	;
	if base.Ui32(v78) < base.Ui32(v30) {
		goto L15
	} else {
		goto L16
	}
L4:
	;
	v58 = int32(1)
	v60 = int32(base.Ui32(v35-v38)>>(uint(v58)%32)) + v38
	v65 = v32 + v60*int32(48)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v69 = base.B2i32(base.Ui32(l0) < base.Ui32(v66+v67))
	if base.Ui32(l0) < base.Ui32(v66+v67) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v78 = v70
	goto L3
L6:
	;
	v70 = v38
	goto L8
L7:
	;
	v70 = v60 + v58
	goto L8
L8:
	;
	if base.Ui32(l0) < base.Ui32(v66+v67) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v71 = v60
	goto L11
L10:
	;
	v71 = v35
	goto L11
L11:
	;
	if base.Ui32(v70) < base.Ui32(v71) {
		v35 = v71
		v38 = v70
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	m.G0 = v27 + int32(48)
	return
L14:
	;
	v615 = v594
	v618 = int32(0)
	goto L98
L15:
	;
	v98 = m.G1
	v100 = v27 + int32(16)
	v102 = v27 + int32(40)
	v108 = v78
	v109 = v30
	goto L18
L16:
	;
	v566 = v30
	goto L17
L17:
	;
	if v566 == int32(0) {
		goto L13
	} else {
		goto L97
	}
L18:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v130 = v108 * int32(48)
	v131 = v128 + v130
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v132) {
		v594 = v109
		v595 = v128
		goto L14
	} else {
		goto L20
	}
L19:
	;
	v566 = v540
	goto L17
L20:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	if v136 == int32(0) {
		v540 = v109
		v558 = v108 + int32(1)
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(v558) < base.Ui32(v540) {
		v108 = v558
		v109 = v540
		goto L18
	} else {
		goto L96
	}
L22:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4)))
	v140 = v139 + v132
	if base.Ui32(v140) < base.Ui32(l1) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v142 = v140
	goto L25
L24:
	;
	v142 = l1
	goto L25
L25:
	;
	if base.Ui32(l0) < base.Ui32(v132) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v144 = v132
	goto L28
L27:
	;
	v144 = l0
	goto L28
L28:
	;
	if v136 != int32(2) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v228 = base.B2i32(base.Ui32(v132) < base.Ui32(l0))
	if base.Ui32(v132) < base.Ui32(l0) {
		goto L45
	} else {
		goto L46
	}
L30:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4)))
	if v147 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 1))))
	if v150&int32(2) == int32(0) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 4)))
	v156 = v155 + v132
	if base.Ui32(v142) < base.Ui32(v156) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v158 = v142
	goto L35
L34:
	;
	v158 = v156
	goto L35
L35:
	;
	if base.Ui32(v158) <= base.Ui32(v144) {
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 32, 8)))
	v169 = v158 - v144
	v171 = v144
	v175 = v161 + base.I64_extend_i32_u(v144-v132)
	goto L37
L37:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v191 = F___wrap_pwrite(m, v190, v171, v169, v175)
	mBase = m.M
	if v191 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L29
L39:
	;
	if v201 != 0 {
		v169 = v201
		v171 = v202
		v175 = v203
		goto L37
	} else {
		goto L44
	}
L40:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v194 == int32(27) {
		v201 = v169
		v202 = v171
		v203 = v175
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v201 = v169 - v191
	v202 = v171 + v191
	v203 = v175 + base.I64_extend_i32_u(v191)
	goto L39
L43:
	;
	goto L29
L44:
	;
	goto L38
L45:
	;
	if v228 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L46:
	;
	if base.Ui32(l1) < base.Ui32(v140) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	if v230 != int32(2) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v256 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4))) = v256
	v258 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 1))) = uint8(v258)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4))) = v256
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4)))
	v540 = v263
	v558 = v108 + v258
	goto L21
L49:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4)))
	if v233 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
	v238 = v236 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4))) = v238
	if v238 != 0 {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v241 = F___wrap_close(m, v240)
	mBase = m.M
	if v233 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L48
L53:
	;
	F_dlfree(m, v233)
	mBase = m.M
	goto L52
L54:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v245 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v249 = F_malloc_usable_size(m, v233)
	mBase = m.M
	v252 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v249))
	goto L53
L56:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(20))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v404
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 8))) = v406
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 44, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 4)))
	v410 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 32, 8)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 28, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	if v413 == int32(2) {
		goto L78
	} else {
		goto L79
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4))) = v398
	v540 = v398
	v558 = v108 + int32(2)
	goto L21
L58:
	;
	v270 = v27 + int32(32)
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(20))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 8))) = v273
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(28))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v277
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 8))) = v279
	v281 = v142 - v132
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 4)))
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 32, 8)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	if v284 == int32(2) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(l1) < base.Ui32(v140) {
		goto L56
	} else {
		goto L70
	}
L61:
	;
	v289 = v282 - v281
	if base.Ui32(v289) <= base.Ui32(v282) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v293 = v282
	v295 = v283
	goto L63
L63:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v281
	v299 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4))) = v299
	v301 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 1))) = uint8(v301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4))) = v299
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v308 = v108 + v301
	v309 = int32(48)
	v311 = v306 + v308*v309
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4)))
	v316 = (v313 - v308) * v309
	if v316 != 0 {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v292 = v289
	goto L66
L65:
	;
	v292 = int32(0)
	goto L66
L66:
	;
	v293 = v292
	v295 = v283 + base.I64_extend_i32_u(v281)
	goto L63
L67:
	;
	base.MemoryCopy(m, v311+int32(48), v311, v316)
	goto L69
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4))) = v140 - v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 44, 4))) = v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 40, 4))) = v293
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 8, 4))) = v284
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 32, 8))) = v295
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 8))) = v326
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+int32(20))), 0, 8))) = v330
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+int32(28))), 0, 4))) = v334
	v398 = v313 + int32(1)
	goto L57
L70:
	;
	v339 = v144 - v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v339
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	if v341 != int32(2) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v351 = v108 + int32(1)
	v352 = int32(48)
	v354 = v349 + v351*v352
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4)))
	v359 = (v356 - v351) * v352
	if v359 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 4)))
	if base.Ui32(v344) <= base.Ui32(v339) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 4))) = v339
	goto L71
L74:
	;
	base.MemoryCopy(m, v354+int32(48), v354, v359)
	goto L76
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4, 4))) = v140 - v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4))) = v144
	v365 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 13, 8))) = v365
	v367 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 12, 1))) = uint8(v367)
	v369 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 4))) = v369
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(21))), 0, 8))) = v365
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(29))), 0, 8))) = v365
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(37))), 0, 8))) = v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(44))), 0, 4))) = v369
	v398 = v356 + v367
	goto L57
L77:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v443 = v130 + v442
	v444 = int32(48)
	v445 = v443 + v444
	v447 = v443 + int32(96)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4)))
	v454 = (v449-v108)*v444 - v444
	v455 = int32(0)
	v456 = base.B2i32(v454 == v455)
	if v456 == v455 {
		goto L90
	} else {
		goto L91
	}
L78:
	;
	v416 = v142 - v132
	v417 = v409 - v416
	if v412 != 0 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v144 - v132
	v434 = v409
	v436 = v410
	goto L77
L81:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 4, 4))) = v419 + int32(1)
	goto L83
L82:
	;
	goto L83
L83:
	;
	if base.Ui32(v409) < base.Ui32(v417) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v425 = int32(0)
	goto L86
L85:
	;
	v425 = v417
	goto L86
L86:
	;
	v427 = v144 - v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v427
	if base.Ui32(v427) < base.Ui32(v409) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 4))) = v427
	goto L89
L88:
	;
	goto L89
L89:
	;
	v434 = v425
	v436 = v410 + base.I64_extend_i32_u(v416)
	goto L77
L90:
	;
	base.MemoryCopy(m, v447, v445, v454)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v463 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(61))), 0, 8))) = v463
	v467 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(60))), 0, 1))) = uint8(v467)
	v471 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(56))), 0, 4))) = v471
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(52))), 0, 4))) = v142 - v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v144
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(69))), 0, 8))) = v463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(77))), 0, 8))) = v463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(85))), 0, 8))) = v463
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(92))), 0, 4))) = v471
	if v456 == v471 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	base.MemoryCopy(m, v443+int32(144), v447, v454)
	goto L95
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(100))), 0, 4))) = v140 - v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(140))), 0, 4))) = v408
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(136))), 0, 4))) = v434
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(124))), 0, 4))) = v411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(104))), 0, 4))) = v413
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(128))), 0, 8))) = v436
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(120))), 0, 4))) = v412
	v522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(108))), 0, 8))) = v522
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(116))), 0, 4))) = v526
	v530 = v449 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4))) = v530
	v540 = v530
	v558 = v108 + int32(3)
	goto L21
L96:
	;
	goto L19
L97:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v594 = v566
	v595 = v587
	goto L14
L98:
	;
	v638 = int32(1)
	v640 = int32(base.Ui32(v615-v618)>>(uint(v638)%32)) + v618
	v645 = v595 + v640*int32(48)
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 4, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	v649 = base.B2i32(base.Ui32(l0) < base.Ui32(v646+v647))
	if base.Ui32(l0) < base.Ui32(v646+v647) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v654 = v650 - int32(1)
	if base.Ui32(v654) <= base.Ui32(v650) {
		goto L107
	} else {
		goto L108
	}
L100:
	;
	v650 = v618
	goto L102
L101:
	;
	v650 = v640 + v638
	goto L102
L102:
	;
	if base.Ui32(l0) < base.Ui32(v646+v647) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v651 = v640
	goto L105
L104:
	;
	v651 = v615
	goto L105
L105:
	;
	if base.Ui32(v650) < base.Ui32(v651) {
		v615 = v651
		v618 = v650
		goto L98
	} else {
		goto L106
	}
L106:
	;
	goto L99
L107:
	;
	v657 = v654
	goto L109
L108:
	;
	v657 = int32(0)
	goto L109
L109:
	;
	v659 = v657 + int32(1)
	if base.Ui32(v594) <= base.Ui32(v659) {
		goto L13
	} else {
		goto L110
	}
L110:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v665 = v659
	v668 = v657
	v669 = v594
	goto L111
L111:
	;
	v689 = v662 + v668*int32(48)
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
	if base.Ui32(l1) < base.Ui32(v690) {
		goto L13
	} else {
		goto L113
	}
L112:
	;
	goto L13
L113:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 8, 4)))
	if v692 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v731 = v726 + int32(1)
	if base.Ui32(v731) < base.Ui32(v727) {
		v665 = v731
		v668 = v726
		v669 = v727
		goto L111
	} else {
		goto L130
	}
L115:
	;
	v726 = v665
	v727 = v669
	goto L114
L116:
	;
	goto L117
L117:
	;
	v695 = v662 + v665*int32(48)
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 8, 4)))
	if v696 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v726 = v665
	v727 = v669
	goto L114
L119:
	;
	goto L120
L120:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 4)))
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 4, 4)))
	if v697 != v698+v690 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v726 = v665
	v727 = v669
	goto L114
L122:
	;
	goto L123
L123:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 4, 4))) = v701 + v698
	v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 12, 1))))
	if v707 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v709 = int32(1)
	goto L126
L125:
	;
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 12, 1))))
	v709 = v708
	goto L126
L126:
	;
	v711 = v709 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689+int32(12))), 0, 1))) = uint8(v711)
	v717 = (v669-v668)*int32(48) - int32(96)
	if v717 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	base.MemoryCopy(m, v695, v695+int32(48), v717)
	goto L129
L128:
	;
	goto L129
L129:
	;
	v723 = v669 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4))) = v723
	v726 = v668
	v727 = v723
	goto L114
L130:
	;
	goto L112
}

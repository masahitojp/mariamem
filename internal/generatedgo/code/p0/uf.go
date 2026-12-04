package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_uf_constant_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v5 = l3 - l2
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		base.MemoryCopy(m, l2, v7, v5)
	} else {
	}
	return
}
func F_uf_endspace_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v315 int32
	_ = v315
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v13) <= base.Ui32(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v63 = v62 + l2
	if base.Ui32(l3) < base.Ui32(v63) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v15 = v12 - v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17<<(uint(int32(2))%32))), 16003888, 4)))
	v62 = v20 & int32(base.Ui32(v11)>>(uint(v15)%32))
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32))), 16003888, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v27) <= base.Ui32(v26) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v47
	v50 = v13 - v12
	v51 = int32(32) - v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v51
	v62 = v11&v25<<(uint(v50)%32) | int32(base.Ui32(v47)>>(uint(v51)%32))
	goto L1
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v47 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v26 + int32(4)
	v41 = int32(8)
	v47 = int32(base.Ui32((v32^base.I32_rotr(v32, int32(16)))&int32(-16711936))>>(uint(v41)%32)) ^ base.I32_rotr(v32, v41)
	goto L5
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	return
L10:
	;
	goto L11
L11:
	;
	v68 = int32(0) - v62
	if l3 != v63 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v80 = int32(-1)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v89 = l2
	v91 = v86
	goto L16
L13:
	;
	goto L14
L14:
	;
	if v62 != 0 {
		goto L46
	} else {
		goto L47
	}
L15:
	;
	goto L14
L16:
	;
	if base.Ui32(v82) <= base.Ui32(v91) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v305
	goto L15
L18:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v134 = v129 - v82
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(base.Ui32(v131)>>(uint(v134)%32))&(v80<<(uint(v82)%32)^v80)<<(uint(int32(1))%32))), 0, 2))))
	v141 = base.I32_extend16_s(v140)
	if v141 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v129 = v91
	v131 = v101
	goto L18
L20:
	;
	goto L21
L21:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v103+int32(1)) < base.Ui32(v102) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L15
L23:
	;
	goto L24
L24:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v102 + int32(3)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v116 = int32(24)
	v124 = v110 | v115<<(uint(v116)%32) | v111<<(uint(int32(8))%32) | v109<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v124
	v129 = v91 + v116
	v131 = v124
	goto L18
L25:
	;
	v315 = v89 + int32(1)
	if v315 != l3+v68 {
		v89 = v315
		v91 = v305
		goto L16
	} else {
		goto L45
	}
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v141)
	v305 = v129 - int32(base.Ui32(v140)>>(uint(int32(8))%32))&int32(31)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v153 = v133 + v140<<(uint(int32(1))%32)
	v160 = v131
	v161 = v134
	goto L30
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v296)
	v305 = v299
	goto L25
L30:
	;
	if base.Ui32(int32(7)) < base.Ui32(v161) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v296 = v290
	v299 = v196
	goto L29
L32:
	;
	v190 = v160
	v192 = v161
	goto L34
L33:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 2, 1))))
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v168 + int32(3)
	v175 = int32(24)
	v183 = v170 | v160<<(uint(v175)%32) | v171<<(uint(int32(8))%32) | v169<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v183
	v190 = v183
	v192 = v161 | v175
	goto L34
L34:
	;
	v196 = v192 - int32(8)
	v197 = int32(base.Ui32(v190) >> (uint(v196) % 32))
	v202 = v153 + int32(base.Ui32(v197)>>(uint(int32(6))%32))&int32(2)
	v203 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 2))))
	if v203 < int32(0) {
		v296 = v203
		v299 = v192 - int32(1)
		goto L29
	} else {
		goto L35
	}
L35:
	;
	v206 = int32(2)
	v215 = v202 + v203<<(uint(int32(1))%32) + int32(base.Ui32(v197)>>(uint(int32(5))%32))&v206
	v216 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 2))))
	if v216 < int32(0) {
		v296 = v216
		v299 = v192 - v206
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v228 = v215 + v216<<(uint(int32(1))%32) + int32(base.Ui32(v197)>>(uint(int32(4))%32))&int32(2)
	v229 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 2))))
	if v229 < int32(0) {
		v296 = v229
		v299 = v192 - int32(3)
		goto L29
	} else {
		goto L37
	}
L37:
	;
	v241 = v228 + v229<<(uint(int32(1))%32) + int32(base.Ui32(v197)>>(uint(int32(3))%32))&int32(2)
	v242 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 2))))
	if v242 < int32(0) {
		v296 = v242
		v299 = v192 - int32(4)
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v250 = int32(2)
	v254 = v241 + v242<<(uint(int32(1))%32) + int32(base.Ui32(v197)>>(uint(v250)%32))&v250
	v255 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 2))))
	if v255 < int32(0) {
		v296 = v255
		v299 = v192 - int32(5)
		goto L29
	} else {
		goto L39
	}
L39:
	;
	v260 = int32(1)
	v267 = v254 + v255<<(uint(v260)%32) + int32(base.Ui32(v197)>>(uint(v260)%32))&int32(2)
	v268 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 2))))
	if v268 < int32(0) {
		v296 = v268
		v299 = v192 - int32(6)
		goto L29
	} else {
		goto L40
	}
L40:
	;
	v278 = v267 + v268<<(uint(int32(1))%32) + v197&int32(2)
	v279 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 2))))
	if v279 < int32(0) {
		v296 = v279
		v299 = v192 - int32(7)
		goto L29
	} else {
		goto L41
	}
L41:
	;
	v282 = int32(1)
	v289 = v278 + v279<<(uint(v282)%32) + v197<<(uint(v282)%32)&int32(2)
	v290 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 2))))
	if int32(0) <= v290 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v153 = v289 + v290<<(uint(int32(1))%32)
	v160 = v190
	v161 = v196
	goto L30
L43:
	;
	goto L44
L44:
	;
	goto L31
L45:
	;
	goto L17
L46:
	;
	base.MemoryFill(m, l3+v68, int32(32), v62)
	goto L48
L47:
	;
	goto L48
L48:
	;
	return
}
func F_uf_prespace_selected_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v615 int32
	_ = v615
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v719 int32
	_ = v719
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v749 int32
	_ = v749
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v826 int32
	_ = v826
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v871 int32
	_ = v871
	var v881 int32
	_ = v881
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v646 = int32(-1)
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 4, 4)))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v655 = l2
	v657 = v652
	goto L91
L2:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v314) <= base.Ui32(v308) {
		goto L43
	} else {
		goto L44
	}
L3:
	;
	v12 = int32(1)
	v13 = v11 - v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v15)>>(uint(v13)%32))&v12 != 0 {
		v308 = v13
		v309 = v15
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v20) <= base.Ui32(v19) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v35 = int32(-1)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v44 = l2
	v46 = v41
	goto L11
L8:
	;
	goto L9
L9:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))))
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v290 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v290
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v19 + int32(4)
	v297 = v286 << (uint(int32(24)) % 32)
	v304 = v297 | (v287 | v288<<(uint(int32(8))%32) | v289<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v304
	if int32(0) <= v297 {
		goto L1
	} else {
		goto L41
	}
L10:
	;
	return
L11:
	;
	if base.Ui32(v37) <= base.Ui32(v46) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v260
	goto L10
L13:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v89 = v84 - v37
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(base.Ui32(v86)>>(uint(v89)%32))&(v35<<(uint(v37)%32)^v35)<<(uint(int32(1))%32))), 0, 2))))
	v96 = base.I32_extend16_s(v95)
	if v96 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v84 = v46
	v86 = v56
	goto L13
L15:
	;
	goto L16
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v58+int32(1)) < base.Ui32(v57) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L10
L18:
	;
	goto L19
L19:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v57 + int32(3)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v71 = int32(24)
	v79 = v65 | v70<<(uint(v71)%32) | v66<<(uint(int32(8))%32) | v64<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v79
	v84 = v46 + v71
	v86 = v79
	goto L13
L20:
	;
	v270 = v44 + int32(1)
	if v270 != l3 {
		v44 = v270
		v46 = v260
		goto L11
	} else {
		goto L40
	}
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v96)
	v260 = v84 - int32(base.Ui32(v95)>>(uint(int32(8))%32))&int32(31)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v108 = v88 + v95<<(uint(int32(1))%32)
	v115 = v86
	v116 = v89
	goto L25
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v251)
	v260 = v254
	goto L20
L25:
	;
	if base.Ui32(int32(7)) < base.Ui32(v116) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v251 = v245
	v254 = v151
	goto L24
L27:
	;
	v145 = v115
	v147 = v116
	goto L29
L28:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v123 + int32(3)
	v130 = int32(24)
	v138 = v125 | v115<<(uint(v130)%32) | v126<<(uint(int32(8))%32) | v124<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v138
	v145 = v138
	v147 = v116 | v130
	goto L29
L29:
	;
	v151 = v147 - int32(8)
	v152 = int32(base.Ui32(v145) >> (uint(v151) % 32))
	v157 = v108 + int32(base.Ui32(v152)>>(uint(int32(6))%32))&int32(2)
	v158 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 2))))
	if v158 < int32(0) {
		v251 = v158
		v254 = v147 - int32(1)
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v161 = int32(2)
	v170 = v157 + v158<<(uint(int32(1))%32) + int32(base.Ui32(v152)>>(uint(int32(5))%32))&v161
	v171 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 2))))
	if v171 < int32(0) {
		v251 = v171
		v254 = v147 - v161
		goto L24
	} else {
		goto L31
	}
L31:
	;
	v183 = v170 + v171<<(uint(int32(1))%32) + int32(base.Ui32(v152)>>(uint(int32(4))%32))&int32(2)
	v184 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 2))))
	if v184 < int32(0) {
		v251 = v184
		v254 = v147 - int32(3)
		goto L24
	} else {
		goto L32
	}
L32:
	;
	v196 = v183 + v184<<(uint(int32(1))%32) + int32(base.Ui32(v152)>>(uint(int32(3))%32))&int32(2)
	v197 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 2))))
	if v197 < int32(0) {
		v251 = v197
		v254 = v147 - int32(4)
		goto L24
	} else {
		goto L33
	}
L33:
	;
	v205 = int32(2)
	v209 = v196 + v197<<(uint(int32(1))%32) + int32(base.Ui32(v152)>>(uint(v205)%32))&v205
	v210 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 2))))
	if v210 < int32(0) {
		v251 = v210
		v254 = v147 - int32(5)
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v215 = int32(1)
	v222 = v209 + v210<<(uint(v215)%32) + int32(base.Ui32(v152)>>(uint(v215)%32))&int32(2)
	v223 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 2))))
	if v223 < int32(0) {
		v251 = v223
		v254 = v147 - int32(6)
		goto L24
	} else {
		goto L35
	}
L35:
	;
	v233 = v222 + v223<<(uint(int32(1))%32) + v152&int32(2)
	v234 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 2))))
	if v234 < int32(0) {
		v251 = v234
		v254 = v147 - int32(7)
		goto L24
	} else {
		goto L36
	}
L36:
	;
	v237 = int32(1)
	v244 = v233 + v234<<(uint(v237)%32) + v152<<(uint(v237)%32)&int32(2)
	v245 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 2))))
	if int32(0) <= v245 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v108 = v244 + v245<<(uint(int32(1))%32)
	v115 = v145
	v116 = v151
	goto L25
L38:
	;
	goto L39
L39:
	;
	goto L26
L40:
	;
	goto L12
L41:
	;
	v308 = v290
	v309 = v304
	goto L2
L42:
	;
	v364 = v363 + l2
	if base.Ui32(l3) < base.Ui32(v364) {
		goto L50
	} else {
		goto L51
	}
L43:
	;
	v316 = v308 - v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v316
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318<<(uint(int32(2))%32))), 16003888, 4)))
	v363 = v321 & int32(base.Ui32(v309)>>(uint(v316)%32))
	goto L42
L44:
	;
	goto L45
L45:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308<<(uint(int32(2))%32))), 16003888, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v328) <= base.Ui32(v327) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v348
	v351 = v314 - v308
	v352 = int32(32) - v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v352
	v363 = v309&v326<<(uint(v351)%32) | int32(base.Ui32(v348)>>(uint(v352)%32))
	goto L42
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v348 = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v327 + int32(4)
	v342 = int32(8)
	v348 = int32(base.Ui32((v333^base.I32_rotr(v333, int32(16)))&int32(-16711936))>>(uint(v342)%32)) ^ base.I32_rotr(v333, v342)
	goto L46
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	return
L51:
	;
	goto L52
L52:
	;
	if v363 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	base.MemoryFill(m, l2, int32(32), v363)
	goto L55
L54:
	;
	goto L55
L55:
	;
	if l3 != v364 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v380 = int32(-1)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 4, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v389 = v364
	v391 = v386
	goto L60
L57:
	;
	goto L58
L58:
	;
	return
L59:
	;
	goto L58
L60:
	;
	if base.Ui32(v382) <= base.Ui32(v391) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v605
	goto L59
L62:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	v434 = v429 - v382
	v440 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433+int32(base.Ui32(v431)>>(uint(v434)%32))&(v380<<(uint(v382)%32)^v380)<<(uint(int32(1))%32))), 0, 2))))
	v441 = base.I32_extend16_s(v440)
	if v441 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L63:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v429 = v391
	v431 = v401
	goto L62
L64:
	;
	goto L65
L65:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v403+int32(1)) < base.Ui32(v402) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L59
L67:
	;
	goto L68
L68:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))))
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 2, 1))))
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v402 + int32(3)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v416 = int32(24)
	v424 = v410 | v415<<(uint(v416)%32) | v411<<(uint(int32(8))%32) | v409<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v424
	v429 = v391 + v416
	v431 = v424
	goto L62
L69:
	;
	v615 = v389 + int32(1)
	if v615 != l3 {
		v389 = v615
		v391 = v605
		goto L60
	} else {
		goto L89
	}
L70:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v441)
	v605 = v429 - int32(base.Ui32(v440)>>(uint(int32(8))%32))&int32(31)
	goto L69
L71:
	;
	goto L72
L72:
	;
	v453 = v433 + v440<<(uint(int32(1))%32)
	v460 = v431
	v461 = v434
	goto L74
L73:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v596)
	v605 = v599
	goto L69
L74:
	;
	if base.Ui32(int32(7)) < base.Ui32(v461) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v596 = v590
	v599 = v496
	goto L73
L76:
	;
	v490 = v460
	v492 = v461
	goto L78
L77:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 1))))
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 2, 1))))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v468 + int32(3)
	v475 = int32(24)
	v483 = v470 | v460<<(uint(v475)%32) | v471<<(uint(int32(8))%32) | v469<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v483
	v490 = v483
	v492 = v461 | v475
	goto L78
L78:
	;
	v496 = v492 - int32(8)
	v497 = int32(base.Ui32(v490) >> (uint(v496) % 32))
	v502 = v453 + int32(base.Ui32(v497)>>(uint(int32(6))%32))&int32(2)
	v503 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 2))))
	if v503 < int32(0) {
		v596 = v503
		v599 = v492 - int32(1)
		goto L73
	} else {
		goto L79
	}
L79:
	;
	v506 = int32(2)
	v515 = v502 + v503<<(uint(int32(1))%32) + int32(base.Ui32(v497)>>(uint(int32(5))%32))&v506
	v516 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 2))))
	if v516 < int32(0) {
		v596 = v516
		v599 = v492 - v506
		goto L73
	} else {
		goto L80
	}
L80:
	;
	v528 = v515 + v516<<(uint(int32(1))%32) + int32(base.Ui32(v497)>>(uint(int32(4))%32))&int32(2)
	v529 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 2))))
	if v529 < int32(0) {
		v596 = v529
		v599 = v492 - int32(3)
		goto L73
	} else {
		goto L81
	}
L81:
	;
	v541 = v528 + v529<<(uint(int32(1))%32) + int32(base.Ui32(v497)>>(uint(int32(3))%32))&int32(2)
	v542 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 2))))
	if v542 < int32(0) {
		v596 = v542
		v599 = v492 - int32(4)
		goto L73
	} else {
		goto L82
	}
L82:
	;
	v550 = int32(2)
	v554 = v541 + v542<<(uint(int32(1))%32) + int32(base.Ui32(v497)>>(uint(v550)%32))&v550
	v555 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 2))))
	if v555 < int32(0) {
		v596 = v555
		v599 = v492 - int32(5)
		goto L73
	} else {
		goto L83
	}
L83:
	;
	v560 = int32(1)
	v567 = v554 + v555<<(uint(v560)%32) + int32(base.Ui32(v497)>>(uint(v560)%32))&int32(2)
	v568 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 2))))
	if v568 < int32(0) {
		v596 = v568
		v599 = v492 - int32(6)
		goto L73
	} else {
		goto L84
	}
L84:
	;
	v578 = v567 + v568<<(uint(int32(1))%32) + v497&int32(2)
	v579 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 2))))
	if v579 < int32(0) {
		v596 = v579
		v599 = v492 - int32(7)
		goto L73
	} else {
		goto L85
	}
L85:
	;
	v582 = int32(1)
	v589 = v578 + v579<<(uint(v582)%32) + v497<<(uint(v582)%32)&int32(2)
	v590 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 2))))
	if int32(0) <= v590 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v453 = v589 + v590<<(uint(int32(1))%32)
	v460 = v490
	v461 = v496
	goto L74
L87:
	;
	goto L88
L88:
	;
	goto L75
L89:
	;
	goto L61
L90:
	;
	return
L91:
	;
	if base.Ui32(v648) <= base.Ui32(v657) {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v871
	goto L90
L93:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 0, 4)))
	v700 = v695 - v648
	v706 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+int32(base.Ui32(v697)>>(uint(v700)%32))&(v646<<(uint(v648)%32)^v646)<<(uint(int32(1))%32))), 0, 2))))
	v707 = base.I32_extend16_s(v706)
	if v707 < int32(0) {
		goto L101
	} else {
		goto L102
	}
L94:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v695 = v657
	v697 = v667
	goto L93
L95:
	;
	goto L96
L96:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v669+int32(1)) < base.Ui32(v668) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L90
L98:
	;
	goto L99
L99:
	;
	v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 1))))
	v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 2, 1))))
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v668 + int32(3)
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v682 = int32(24)
	v690 = v676 | v681<<(uint(v682)%32) | v677<<(uint(int32(8))%32) | v675<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v690
	v695 = v657 + v682
	v697 = v690
	goto L93
L100:
	;
	v881 = v655 + int32(1)
	if v881 != l3 {
		v655 = v881
		v657 = v871
		goto L91
	} else {
		goto L120
	}
L101:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))) = uint8(v707)
	v871 = v695 - int32(base.Ui32(v706)>>(uint(int32(8))%32))&int32(31)
	goto L100
L102:
	;
	goto L103
L103:
	;
	v719 = v699 + v706<<(uint(int32(1))%32)
	v726 = v697
	v727 = v700
	goto L105
L104:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))) = uint8(v862)
	v871 = v865
	goto L100
L105:
	;
	if base.Ui32(int32(7)) < base.Ui32(v727) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v862 = v856
	v865 = v762
	goto L104
L107:
	;
	v756 = v726
	v758 = v727
	goto L109
L108:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v735 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 0, 1))))
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 2, 1))))
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v734 + int32(3)
	v741 = int32(24)
	v749 = v736 | v726<<(uint(v741)%32) | v737<<(uint(int32(8))%32) | v735<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v749
	v756 = v749
	v758 = v727 | v741
	goto L109
L109:
	;
	v762 = v758 - int32(8)
	v763 = int32(base.Ui32(v756) >> (uint(v762) % 32))
	v768 = v719 + int32(base.Ui32(v763)>>(uint(int32(6))%32))&int32(2)
	v769 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 0, 2))))
	if v769 < int32(0) {
		v862 = v769
		v865 = v758 - int32(1)
		goto L104
	} else {
		goto L110
	}
L110:
	;
	v772 = int32(2)
	v781 = v768 + v769<<(uint(int32(1))%32) + int32(base.Ui32(v763)>>(uint(int32(5))%32))&v772
	v782 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 2))))
	if v782 < int32(0) {
		v862 = v782
		v865 = v758 - v772
		goto L104
	} else {
		goto L111
	}
L111:
	;
	v794 = v781 + v782<<(uint(int32(1))%32) + int32(base.Ui32(v763)>>(uint(int32(4))%32))&int32(2)
	v795 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 2))))
	if v795 < int32(0) {
		v862 = v795
		v865 = v758 - int32(3)
		goto L104
	} else {
		goto L112
	}
L112:
	;
	v807 = v794 + v795<<(uint(int32(1))%32) + int32(base.Ui32(v763)>>(uint(int32(3))%32))&int32(2)
	v808 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 2))))
	if v808 < int32(0) {
		v862 = v808
		v865 = v758 - int32(4)
		goto L104
	} else {
		goto L113
	}
L113:
	;
	v816 = int32(2)
	v820 = v807 + v808<<(uint(int32(1))%32) + int32(base.Ui32(v763)>>(uint(v816)%32))&v816
	v821 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 2))))
	if v821 < int32(0) {
		v862 = v821
		v865 = v758 - int32(5)
		goto L104
	} else {
		goto L114
	}
L114:
	;
	v826 = int32(1)
	v833 = v820 + v821<<(uint(v826)%32) + int32(base.Ui32(v763)>>(uint(v826)%32))&int32(2)
	v834 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 0, 2))))
	if v834 < int32(0) {
		v862 = v834
		v865 = v758 - int32(6)
		goto L104
	} else {
		goto L115
	}
L115:
	;
	v844 = v833 + v834<<(uint(int32(1))%32) + v763&int32(2)
	v845 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 2))))
	if v845 < int32(0) {
		v862 = v845
		v865 = v758 - int32(7)
		goto L104
	} else {
		goto L116
	}
L116:
	;
	v848 = int32(1)
	v855 = v844 + v845<<(uint(v848)%32) + v763<<(uint(v848)%32)&int32(2)
	v856 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 0, 2))))
	if int32(0) <= v856 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v719 = v855 + v856<<(uint(int32(1))%32)
	v726 = v756
	v727 = v762
	goto L105
L118:
	;
	goto L119
L119:
	;
	goto L106
L120:
	;
	goto L92
}
func F_uf_space_endspace_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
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
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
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
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v369 int32
	_ = v369
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return
L2:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v67) <= base.Ui32(v61) {
		goto L14
	} else {
		goto L15
	}
L3:
	;
	v56 = l3 - l2
	if v56 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	v12 = int32(1)
	v13 = v11 - v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v15)>>(uint(v13)%32))&v12 != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v20) <= base.Ui32(v19) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v61 = v13
	v62 = v15
	goto L2
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v61 = int32(31)
	v62 = int32(0)
	goto L2
L9:
	;
	goto L10
L10:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v32 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v19 + int32(4)
	v39 = v28 << (uint(int32(24)) % 32)
	v46 = v39 | (v29 | v30<<(uint(int32(8))%32) | v31<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v46
	if int32(0) <= v39 {
		v61 = v32
		v62 = v46
		goto L2
	} else {
		goto L11
	}
L11:
	;
	goto L3
L12:
	;
	base.MemoryFill(m, l2, int32(32), v56)
	return
L13:
	;
	v117 = v116 + l2
	if base.Ui32(l3) < base.Ui32(v117) {
		goto L21
	} else {
		goto L22
	}
L14:
	;
	v69 = v61 - v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71<<(uint(int32(2))%32))), 15996368, 4)))
	v116 = v74 & int32(base.Ui32(v62)>>(uint(v69)%32))
	goto L13
L15:
	;
	goto L16
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(int32(2))%32))), 15996368, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v81) <= base.Ui32(v80) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v101
	v104 = v67 - v61
	v105 = int32(32) - v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v105
	v116 = v62&v79<<(uint(v104)%32) | int32(base.Ui32(v101)>>(uint(v105)%32))
	goto L13
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v101 = int32(0)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v80 + int32(4)
	v95 = int32(8)
	v101 = int32(base.Ui32((v86^base.I32_rotr(v86, int32(16)))&int32(-16711936))>>(uint(v95)%32)) ^ base.I32_rotr(v86, v95)
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	return
L22:
	;
	goto L23
L23:
	;
	v122 = int32(0) - v116
	if l3 != v117 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v134 = int32(-1)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v143 = l2
	v145 = v140
	goto L28
L25:
	;
	goto L26
L26:
	;
	if v116 == int32(0) {
		goto L1
	} else {
		goto L58
	}
L27:
	;
	goto L26
L28:
	;
	if base.Ui32(v136) <= base.Ui32(v145) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v359
	goto L27
L30:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v188 = v183 - v136
	v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(base.Ui32(v185)>>(uint(v188)%32))&(v134<<(uint(v136)%32)^v134)<<(uint(int32(1))%32))), 0, 2))))
	v195 = base.I32_extend16_s(v194)
	if v195 < int32(0) {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v183 = v145
	v185 = v155
	goto L30
L32:
	;
	goto L33
L33:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v157+int32(1)) < base.Ui32(v156) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L27
L35:
	;
	goto L36
L36:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2, 1))))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v156 + int32(3)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v170 = int32(24)
	v178 = v164 | v169<<(uint(v170)%32) | v165<<(uint(int32(8))%32) | v163<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v178
	v183 = v145 + v170
	v185 = v178
	goto L30
L37:
	;
	v369 = v143 + int32(1)
	if v369 != l3+v122 {
		v143 = v369
		v145 = v359
		goto L28
	} else {
		goto L57
	}
L38:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v195)
	v359 = v183 - int32(base.Ui32(v194)>>(uint(int32(8))%32))&int32(31)
	goto L37
L39:
	;
	goto L40
L40:
	;
	v207 = v187 + v194<<(uint(int32(1))%32)
	v214 = v185
	v215 = v188
	goto L42
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v350)
	v359 = v353
	goto L37
L42:
	;
	if base.Ui32(int32(7)) < base.Ui32(v215) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v350 = v344
	v353 = v250
	goto L41
L44:
	;
	v244 = v214
	v246 = v215
	goto L46
L45:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 2, 1))))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v222 + int32(3)
	v229 = int32(24)
	v237 = v224 | v214<<(uint(v229)%32) | v225<<(uint(int32(8))%32) | v223<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v237
	v244 = v237
	v246 = v215 | v229
	goto L46
L46:
	;
	v250 = v246 - int32(8)
	v251 = int32(base.Ui32(v244) >> (uint(v250) % 32))
	v256 = v207 + int32(base.Ui32(v251)>>(uint(int32(6))%32))&int32(2)
	v257 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 2))))
	if v257 < int32(0) {
		v350 = v257
		v353 = v246 - int32(1)
		goto L41
	} else {
		goto L47
	}
L47:
	;
	v260 = int32(2)
	v269 = v256 + v257<<(uint(int32(1))%32) + int32(base.Ui32(v251)>>(uint(int32(5))%32))&v260
	v270 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 2))))
	if v270 < int32(0) {
		v350 = v270
		v353 = v246 - v260
		goto L41
	} else {
		goto L48
	}
L48:
	;
	v282 = v269 + v270<<(uint(int32(1))%32) + int32(base.Ui32(v251)>>(uint(int32(4))%32))&int32(2)
	v283 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 2))))
	if v283 < int32(0) {
		v350 = v283
		v353 = v246 - int32(3)
		goto L41
	} else {
		goto L49
	}
L49:
	;
	v295 = v282 + v283<<(uint(int32(1))%32) + int32(base.Ui32(v251)>>(uint(int32(3))%32))&int32(2)
	v296 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))))
	if v296 < int32(0) {
		v350 = v296
		v353 = v246 - int32(4)
		goto L41
	} else {
		goto L50
	}
L50:
	;
	v304 = int32(2)
	v308 = v295 + v296<<(uint(int32(1))%32) + int32(base.Ui32(v251)>>(uint(v304)%32))&v304
	v309 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 2))))
	if v309 < int32(0) {
		v350 = v309
		v353 = v246 - int32(5)
		goto L41
	} else {
		goto L51
	}
L51:
	;
	v314 = int32(1)
	v321 = v308 + v309<<(uint(v314)%32) + int32(base.Ui32(v251)>>(uint(v314)%32))&int32(2)
	v322 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 2))))
	if v322 < int32(0) {
		v350 = v322
		v353 = v246 - int32(6)
		goto L41
	} else {
		goto L52
	}
L52:
	;
	v332 = v321 + v322<<(uint(int32(1))%32) + v251&int32(2)
	v333 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 2))))
	if v333 < int32(0) {
		v350 = v333
		v353 = v246 - int32(7)
		goto L41
	} else {
		goto L53
	}
L53:
	;
	v336 = int32(1)
	v343 = v332 + v333<<(uint(v336)%32) + v251<<(uint(v336)%32)&int32(2)
	v344 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 2))))
	if int32(0) <= v344 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v207 = v343 + v344<<(uint(int32(1))%32)
	v214 = v244
	v215 = v250
	goto L42
L55:
	;
	goto L56
L56:
	;
	goto L43
L57:
	;
	goto L29
L58:
	;
	base.MemoryFill(m, l3+v122, int32(32), v116)
	goto L1
}
func F_uf_space_prespace_selected_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v515 int32
	_ = v515
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v667 int32
	_ = v667
	var v677 int32
	_ = v677
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v11 != 0 {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	return
L2:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v376) <= base.Ui32(v370) {
		goto L54
	} else {
		goto L55
	}
L3:
	;
	v119 = int32(-1)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v128 = l2
	v130 = v125
	goto L23
L4:
	;
	v98 = int32(1)
	v99 = v92 - v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v99
	if int32(base.Ui32(v93)>>(uint(v99)%32))&v98 != 0 {
		v370 = v99
		v371 = v93
		goto L2
	} else {
		goto L21
	}
L5:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v64) <= base.Ui32(v63) {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	v58 = l3 - l2
	if v58 == int32(0) {
		goto L1
	} else {
		goto L16
	}
L7:
	;
	v12 = int32(1)
	v13 = v11 - v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v15)>>(uint(v13)%32))&v12 != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v22) <= base.Ui32(v21) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	if v13 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v92 = v13
	v93 = v15
	goto L4
L12:
	;
	v24 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v92 = int32(31)
	v93 = v24
	goto L4
L13:
	;
	goto L14
L14:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 1))))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v34 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v21 + int32(4)
	v41 = v30 << (uint(int32(24)) % 32)
	v48 = v41 | (v31 | v32<<(uint(int32(8))%32) | v33<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v48
	if int32(0) <= v41 {
		v92 = v34
		v93 = v48
		goto L4
	} else {
		goto L15
	}
L15:
	;
	goto L6
L16:
	;
	base.MemoryFill(m, l2, int32(32), v58)
	return
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L3
L18:
	;
	goto L19
L19:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 3, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 2, 1))))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v74 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v63 + int32(4)
	v81 = v70 << (uint(int32(24)) % 32)
	v88 = v81 | (v71 | v72<<(uint(int32(8))%32) | v73<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v88
	if int32(0) <= v81 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v370 = v74
	v371 = v88
	goto L2
L21:
	;
	goto L3
L22:
	;
	return
L23:
	;
	if base.Ui32(v121) <= base.Ui32(v130) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v344
	goto L22
L25:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v173 = v168 - v121
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(base.Ui32(v170)>>(uint(v173)%32))&(v119<<(uint(v121)%32)^v119)<<(uint(int32(1))%32))), 0, 2))))
	v180 = base.I32_extend16_s(v179)
	if v180 < int32(0) {
		goto L33
	} else {
		goto L34
	}
L26:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v168 = v130
	v170 = v140
	goto L25
L27:
	;
	goto L28
L28:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v142+int32(1)) < base.Ui32(v141) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L22
L30:
	;
	goto L31
L31:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 2, 1))))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v141 + int32(3)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v155 = int32(24)
	v163 = v149 | v154<<(uint(v155)%32) | v150<<(uint(int32(8))%32) | v148<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v163
	v168 = v130 + v155
	v170 = v163
	goto L25
L32:
	;
	v354 = v128 + int32(1)
	if v354 != l3 {
		v128 = v354
		v130 = v344
		goto L23
	} else {
		goto L52
	}
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))) = uint8(v180)
	v344 = v168 - int32(base.Ui32(v179)>>(uint(int32(8))%32))&int32(31)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v192 = v172 + v179<<(uint(int32(1))%32)
	v199 = v170
	v200 = v173
	goto L37
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))) = uint8(v335)
	v344 = v338
	goto L32
L37:
	;
	if base.Ui32(int32(7)) < base.Ui32(v200) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v335 = v329
	v338 = v235
	goto L36
L39:
	;
	v229 = v199
	v231 = v200
	goto L41
L40:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 2, 1))))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v207 + int32(3)
	v214 = int32(24)
	v222 = v209 | v199<<(uint(v214)%32) | v210<<(uint(int32(8))%32) | v208<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v222
	v229 = v222
	v231 = v200 | v214
	goto L41
L41:
	;
	v235 = v231 - int32(8)
	v236 = int32(base.Ui32(v229) >> (uint(v235) % 32))
	v241 = v192 + int32(base.Ui32(v236)>>(uint(int32(6))%32))&int32(2)
	v242 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 2))))
	if v242 < int32(0) {
		v335 = v242
		v338 = v231 - int32(1)
		goto L36
	} else {
		goto L42
	}
L42:
	;
	v245 = int32(2)
	v254 = v241 + v242<<(uint(int32(1))%32) + int32(base.Ui32(v236)>>(uint(int32(5))%32))&v245
	v255 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 2))))
	if v255 < int32(0) {
		v335 = v255
		v338 = v231 - v245
		goto L36
	} else {
		goto L43
	}
L43:
	;
	v267 = v254 + v255<<(uint(int32(1))%32) + int32(base.Ui32(v236)>>(uint(int32(4))%32))&int32(2)
	v268 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 2))))
	if v268 < int32(0) {
		v335 = v268
		v338 = v231 - int32(3)
		goto L36
	} else {
		goto L44
	}
L44:
	;
	v280 = v267 + v268<<(uint(int32(1))%32) + int32(base.Ui32(v236)>>(uint(int32(3))%32))&int32(2)
	v281 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
	if v281 < int32(0) {
		v335 = v281
		v338 = v231 - int32(4)
		goto L36
	} else {
		goto L45
	}
L45:
	;
	v289 = int32(2)
	v293 = v280 + v281<<(uint(int32(1))%32) + int32(base.Ui32(v236)>>(uint(v289)%32))&v289
	v294 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 2))))
	if v294 < int32(0) {
		v335 = v294
		v338 = v231 - int32(5)
		goto L36
	} else {
		goto L46
	}
L46:
	;
	v299 = int32(1)
	v306 = v293 + v294<<(uint(v299)%32) + int32(base.Ui32(v236)>>(uint(v299)%32))&int32(2)
	v307 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 2))))
	if v307 < int32(0) {
		v335 = v307
		v338 = v231 - int32(6)
		goto L36
	} else {
		goto L47
	}
L47:
	;
	v317 = v306 + v307<<(uint(int32(1))%32) + v236&int32(2)
	v318 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 2))))
	if v318 < int32(0) {
		v335 = v318
		v338 = v231 - int32(7)
		goto L36
	} else {
		goto L48
	}
L48:
	;
	v321 = int32(1)
	v328 = v317 + v318<<(uint(v321)%32) + v236<<(uint(v321)%32)&int32(2)
	v329 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 2))))
	if int32(0) <= v329 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v192 = v328 + v329<<(uint(int32(1))%32)
	v199 = v229
	v200 = v235
	goto L37
L50:
	;
	goto L51
L51:
	;
	goto L38
L52:
	;
	goto L24
L53:
	;
	v426 = v425 + l2
	if base.Ui32(l3) < base.Ui32(v426) {
		goto L61
	} else {
		goto L62
	}
L54:
	;
	v378 = v370 - v376
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v378
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380<<(uint(int32(2))%32))), 16003888, 4)))
	v425 = v383 & int32(base.Ui32(v371)>>(uint(v378)%32))
	goto L53
L55:
	;
	goto L56
L56:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370<<(uint(int32(2))%32))), 16003888, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v390) <= base.Ui32(v389) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v410
	v413 = v376 - v370
	v414 = int32(32) - v413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v414
	v425 = v371&v388<<(uint(v413)%32) | int32(base.Ui32(v410)>>(uint(v414)%32))
	goto L53
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v410 = int32(0)
	goto L57
L59:
	;
	goto L60
L60:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v389 + int32(4)
	v404 = int32(8)
	v410 = int32(base.Ui32((v395^base.I32_rotr(v395, int32(16)))&int32(-16711936))>>(uint(v404)%32)) ^ base.I32_rotr(v395, v404)
	goto L57
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	return
L62:
	;
	goto L63
L63:
	;
	if v425 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	base.MemoryFill(m, l2, int32(32), v425)
	goto L66
L65:
	;
	goto L66
L66:
	;
	if l3 == v426 {
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v442 = int32(-1)
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 4, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v451 = v426
	v453 = v448
	goto L69
L68:
	;
	goto L1
L69:
	;
	if base.Ui32(v444) <= base.Ui32(v453) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v667
	goto L68
L71:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 4)))
	v496 = v491 - v444
	v502 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(base.Ui32(v493)>>(uint(v496)%32))&(v442<<(uint(v444)%32)^v442)<<(uint(int32(1))%32))), 0, 2))))
	v503 = base.I32_extend16_s(v502)
	if v503 < int32(0) {
		goto L79
	} else {
		goto L80
	}
L72:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v491 = v453
	v493 = v463
	goto L71
L73:
	;
	goto L74
L74:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v465+int32(1)) < base.Ui32(v464) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L68
L76:
	;
	goto L77
L77:
	;
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))))
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 2, 1))))
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v464 + int32(3)
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v478 = int32(24)
	v486 = v472 | v477<<(uint(v478)%32) | v473<<(uint(int32(8))%32) | v471<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v486
	v491 = v453 + v478
	v493 = v486
	goto L71
L78:
	;
	v677 = v451 + int32(1)
	if v677 != l3 {
		v451 = v677
		v453 = v667
		goto L69
	} else {
		goto L98
	}
L79:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v503)
	v667 = v491 - int32(base.Ui32(v502)>>(uint(int32(8))%32))&int32(31)
	goto L78
L80:
	;
	goto L81
L81:
	;
	v515 = v495 + v502<<(uint(int32(1))%32)
	v522 = v493
	v523 = v496
	goto L83
L82:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v658)
	v667 = v661
	goto L78
L83:
	;
	if base.Ui32(int32(7)) < base.Ui32(v523) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v658 = v652
	v661 = v558
	goto L82
L85:
	;
	v552 = v522
	v554 = v523
	goto L87
L86:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 1))))
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 2, 1))))
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v530 + int32(3)
	v537 = int32(24)
	v545 = v532 | v522<<(uint(v537)%32) | v533<<(uint(int32(8))%32) | v531<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v545
	v552 = v545
	v554 = v523 | v537
	goto L87
L87:
	;
	v558 = v554 - int32(8)
	v559 = int32(base.Ui32(v552) >> (uint(v558) % 32))
	v564 = v515 + int32(base.Ui32(v559)>>(uint(int32(6))%32))&int32(2)
	v565 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 2))))
	if v565 < int32(0) {
		v658 = v565
		v661 = v554 - int32(1)
		goto L82
	} else {
		goto L88
	}
L88:
	;
	v568 = int32(2)
	v577 = v564 + v565<<(uint(int32(1))%32) + int32(base.Ui32(v559)>>(uint(int32(5))%32))&v568
	v578 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 2))))
	if v578 < int32(0) {
		v658 = v578
		v661 = v554 - v568
		goto L82
	} else {
		goto L89
	}
L89:
	;
	v590 = v577 + v578<<(uint(int32(1))%32) + int32(base.Ui32(v559)>>(uint(int32(4))%32))&int32(2)
	v591 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))))
	if v591 < int32(0) {
		v658 = v591
		v661 = v554 - int32(3)
		goto L82
	} else {
		goto L90
	}
L90:
	;
	v603 = v590 + v591<<(uint(int32(1))%32) + int32(base.Ui32(v559)>>(uint(int32(3))%32))&int32(2)
	v604 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 2))))
	if v604 < int32(0) {
		v658 = v604
		v661 = v554 - int32(4)
		goto L82
	} else {
		goto L91
	}
L91:
	;
	v612 = int32(2)
	v616 = v603 + v604<<(uint(int32(1))%32) + int32(base.Ui32(v559)>>(uint(v612)%32))&v612
	v617 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 2))))
	if v617 < int32(0) {
		v658 = v617
		v661 = v554 - int32(5)
		goto L82
	} else {
		goto L92
	}
L92:
	;
	v622 = int32(1)
	v629 = v616 + v617<<(uint(v622)%32) + int32(base.Ui32(v559)>>(uint(v622)%32))&int32(2)
	v630 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 2))))
	if v630 < int32(0) {
		v658 = v630
		v661 = v554 - int32(6)
		goto L82
	} else {
		goto L93
	}
L93:
	;
	v640 = v629 + v630<<(uint(int32(1))%32) + v559&int32(2)
	v641 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 0, 2))))
	if v641 < int32(0) {
		v658 = v641
		v661 = v554 - int32(7)
		goto L82
	} else {
		goto L94
	}
L94:
	;
	v644 = int32(1)
	v651 = v640 + v641<<(uint(v644)%32) + v559<<(uint(v644)%32)&int32(2)
	v652 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 2))))
	if int32(0) <= v652 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v515 = v651 + v652<<(uint(int32(1))%32)
	v522 = v552
	v523 = v558
	goto L83
L96:
	;
	goto L97
L97:
	;
	goto L84
L98:
	;
	goto L70
}
func F_uf_varchar2_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v63) <= base.Ui32(v57) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v55 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v55)
	return
L3:
	;
	v11 = int32(1)
	v12 = v10 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v14)>>(uint(v12)%32))&v11 != 0 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v57 = v12
	v58 = v14
	goto L1
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v57 = int32(31)
	v58 = int32(0)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v31 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v18 + int32(4)
	v38 = v27 << (uint(int32(24)) % 32)
	v45 = v38 | (v28 | v29<<(uint(int32(8))%32) | v30<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v45
	if int32(0) <= v38 {
		v57 = v31
		v58 = v45
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L2
L11:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v112)
	v115 = l2 + int32(2)
	v126 = int32(-1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v135 = v115
	v137 = v132
	goto L20
L12:
	;
	v65 = v57 - v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32))), 16003888, 4)))
	v112 = v70 & int32(base.Ui32(v58)>>(uint(v65)%32))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(int32(2))%32))), 16003888, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v77) <= base.Ui32(v76) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v97
	v100 = v63 - v57
	v101 = int32(32) - v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v101
	v112 = v58&v75<<(uint(v100)%32) | int32(base.Ui32(v97)>>(uint(v101)%32))
	goto L11
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v97 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v76 + int32(4)
	v91 = int32(8)
	v97 = int32(base.Ui32((v82^base.I32_rotr(v82, int32(16)))&int32(-16711936))>>(uint(v91)%32)) ^ base.I32_rotr(v82, v91)
	goto L15
L19:
	;
	return
L20:
	;
	if base.Ui32(v128) <= base.Ui32(v137) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v351
	goto L19
L22:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v180 = v175 - v128
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(base.Ui32(v177)>>(uint(v180)%32))&(v126<<(uint(v128)%32)^v126)<<(uint(int32(1))%32))), 0, 2))))
	v187 = base.I32_extend16_s(v186)
	if v187 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v175 = v137
	v177 = v147
	goto L22
L24:
	;
	goto L25
L25:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v149+int32(1)) < base.Ui32(v148) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L19
L27:
	;
	goto L28
L28:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2, 1))))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v148 + int32(3)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v162 = int32(24)
	v170 = v156 | v161<<(uint(v162)%32) | v157<<(uint(int32(8))%32) | v155<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
	v175 = v137 + v162
	v177 = v170
	goto L22
L29:
	;
	v361 = v135 + int32(1)
	if v361 != v115+v112 {
		v135 = v361
		v137 = v351
		goto L20
	} else {
		goto L49
	}
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v187)
	v351 = v175 - int32(base.Ui32(v186)>>(uint(int32(8))%32))&int32(31)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v199 = v179 + v186<<(uint(int32(1))%32)
	v206 = v177
	v207 = v180
	goto L34
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v342)
	v351 = v345
	goto L29
L34:
	;
	if base.Ui32(int32(7)) < base.Ui32(v207) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v342 = v336
	v345 = v242
	goto L33
L36:
	;
	v236 = v206
	v238 = v207
	goto L38
L37:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 2, 1))))
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v214 + int32(3)
	v221 = int32(24)
	v229 = v216 | v206<<(uint(v221)%32) | v217<<(uint(int32(8))%32) | v215<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v229
	v236 = v229
	v238 = v207 | v221
	goto L38
L38:
	;
	v242 = v238 - int32(8)
	v243 = int32(base.Ui32(v236) >> (uint(v242) % 32))
	v248 = v199 + int32(base.Ui32(v243)>>(uint(int32(6))%32))&int32(2)
	v249 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 2))))
	if v249 < int32(0) {
		v342 = v249
		v345 = v238 - int32(1)
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v252 = int32(2)
	v261 = v248 + v249<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(5))%32))&v252
	v262 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 2))))
	if v262 < int32(0) {
		v342 = v262
		v345 = v238 - v252
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v274 = v261 + v262<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(4))%32))&int32(2)
	v275 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 2))))
	if v275 < int32(0) {
		v342 = v275
		v345 = v238 - int32(3)
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v287 = v274 + v275<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(3))%32))&int32(2)
	v288 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 2))))
	if v288 < int32(0) {
		v342 = v288
		v345 = v238 - int32(4)
		goto L33
	} else {
		goto L42
	}
L42:
	;
	v296 = int32(2)
	v300 = v287 + v288<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(v296)%32))&v296
	v301 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 2))))
	if v301 < int32(0) {
		v342 = v301
		v345 = v238 - int32(5)
		goto L33
	} else {
		goto L43
	}
L43:
	;
	v306 = int32(1)
	v313 = v300 + v301<<(uint(v306)%32) + int32(base.Ui32(v243)>>(uint(v306)%32))&int32(2)
	v314 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 2))))
	if v314 < int32(0) {
		v342 = v314
		v345 = v238 - int32(6)
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v324 = v313 + v314<<(uint(int32(1))%32) + v243&int32(2)
	v325 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 2))))
	if v325 < int32(0) {
		v342 = v325
		v345 = v238 - int32(7)
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v328 = int32(1)
	v335 = v324 + v325<<(uint(v328)%32) + v243<<(uint(v328)%32)&int32(2)
	v336 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	if int32(0) <= v336 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v199 = v335 + v336<<(uint(int32(1))%32)
	v206 = v236
	v207 = v242
	goto L34
L47:
	;
	goto L48
L48:
	;
	goto L35
L49:
	;
	goto L21
}

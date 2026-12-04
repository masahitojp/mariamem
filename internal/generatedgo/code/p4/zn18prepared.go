package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Prepared_statement12cleanup_stmtEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v5 = F__ZN3LEX25restore_set_statement_varEv(m, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v9 = int32(0)
	goto L3
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v12 = v10 + int32(184)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v17 = v10 + int32(188)
	if v15 == v17 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return int32(0)
L5:
	;
	v9 = v5
	goto L3
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__Z13cleanup_itemsP4Item(m, v34)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L14
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v12
	goto L6
L8:
	;
	if v15 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v22 = v15
	goto L10
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v27 == v17 {
		goto L7
	} else {
		goto L12
	}
L11:
	;
	goto L7
L12:
	;
	if v27 != 0 {
		v22 = v27
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	F__ZN3THD19cleanup_after_queryEv(m, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	return v9
}
func F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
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
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int64
	_ = v243
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v312 int32
	_ = v312
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v428 int32
	_ = v428
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v456 int32
	_ = v456
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v514 int32
	_ = v514
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v546 int32
	_ = v546
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v660 int32
	_ = v660
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v719 int32
	_ = v719
	v9 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(16)
	m.G0 = v24
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 1))) = uint8(v9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 1))) = uint8(v9)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2356, 1))))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.B2i32(v33 == int32(1))&base.B2i32(v36 != int32(-1)) == v9 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v24 + int32(16)
	return v719
L2:
	;
	v64 = v32
	v65 = v55
	v67 = v9
	goto L11
L3:
	;
	if v36 == int32(-1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v55 = int32(1)
	goto L2
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	F_my_message(m, v44, l0+int32(292), int32(0))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v55 = int32(0)
	goto L2
L9:
	;
	return int32(0)
L10:
	;
	v719 = int32(1)
	goto L1
L11:
	;
	if v65 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v65 = int32(0)
	goto L11
L14:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v673 == int32(0) {
		v719 = v660
		goto L1
	} else {
		goto L145
	}
L15:
	;
	v660 = int32(1)
	goto L14
L16:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 4, 4)))
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599<<(uint(int32(2))%32))), 27475920, 1))))
	if v602&int32(32) != 0 {
		goto L130
	} else {
		goto L131
	}
L17:
	;
	v79 = int32(0)
	v80 = m.G0
	v82 = v80 - int32(16)
	m.G0 = v82
	if l6 == v79 {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	goto L19
L19:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4058, 4)))
	v565 = F__ZN18Prepared_statement9reprepareEv(m, l0)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L9
	} else {
		goto L127
	}
L20:
	;
	if v546 == int32(0) {
		goto L16
	} else {
		goto L126
	}
L21:
	;
	F_abort(m)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L9
	} else {
		goto L125
	}
L22:
	;
	m.G0 = v82 + int32(16)
	goto L20
L23:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 1))))
	if v467 != 0 {
		goto L109
	} else {
		goto L110
	}
L24:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 48, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L9
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v324 == int32(0) {
		v456 = v79
		goto L23
	} else {
		goto L82
	}
L27:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v101 == int32(0) {
		v456 = v79
		goto L23
	} else {
		goto L35
	}
L28:
	;
	if v90 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4836, 4)))
	if v92 != 0 {
		goto L27
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 48, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32, int32) int32)(m, l0, v95+int32(4380), l1)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L9
	} else {
		goto L34
	}
L32:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4376, 4)))
	if v93 != 0 {
		goto L27
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v456 = v99
	goto L23
L35:
	;
	v105 = m.G0
	v107 = v105 - int32(16)
	m.G0 = v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v109 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	m.G0 = v107 + int32(16)
	if v312 == int32(0) {
		v456 = v79
		goto L23
	} else {
		goto L81
	}
L37:
	;
	v127 = int32(0)
	goto L40
L38:
	;
	goto L39
L39:
	;
	v312 = int32(0)
	goto L36
L40:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v133 = v127 + v132
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 48, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4396, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2352, 4)))
	if base.Ui32(v133) < base.Ui32(v137) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	v140 = v136 + int32(2348)
	v142 = v107 + int32(12)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	if base.Ui32(v144) <= base.Ui32(v133) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v164 = int32(0)
	v165 = v134
	goto L44
L44:
	;
	v166 = int32(1)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v171 = F___dynamic_cast(m, v164, int32(17031224), int32(17031268), int32(0))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L9
	} else {
		goto L53
	}
L45:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	v164 = v163
	v165 = v162
	goto L44
L46:
	;
	goto L45
L47:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4)))
	if v146 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4)))
	if v151 == int32(0) {
		goto L46
	} else {
		goto L51
	}
L50:
	;
	base.MemoryFill(m, v142, int32(0), v146)
	goto L45
L51:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	base.MemoryCopy(m, v142, v154+v133*v151, v151)
	goto L46
L52:
	;
	if v221 != 0 {
		v312 = v166
		goto L36
	} else {
		goto L64
	}
L53:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 292, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v173<<(uint(int32(2))%32))), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 112, 4)))
	v180 = v171 + int32(116)
	v182 = v171 + int32(152)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v183 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 120, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 104, 4))) = v178
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 468, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v178, v165, v177, v180, v182)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L9
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 12, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 16, 4)))
	v193 = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 120, 4))) = v193
	v195 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 108, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4))) = v190
	v198 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 2))) = uint16(v198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))) = v198
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 74, 1))) = uint8(v195)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 104, 4))) = v193
	v206 = int32(6)
	if v192 <= v206 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v221 = v188
	goto L52
L58:
	;
	v209 = v206
	goto L60
L59:
	;
	v209 = v192
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4))) = v209
	if v191&int32(4096) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v215 = int32(223)
	goto L63
L62:
	;
	v215 = int32(255)
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 20, 4))) = v215
	v221 = int32(0)
	goto L52
L64:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 100, 1))))
	if v222 != int32(1) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v272 = v127 + int32(1)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if base.Ui32(v272) < base.Ui32(v273) {
		v127 = v272
		goto L40
	} else {
		goto L80
	}
L66:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 108, 4)))
	if v225 == int32(2) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 120, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 56, 4)))
	v231 = m.T0[v230].(func(*base.Module, int32) int32)(m, v228)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L9
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v237 = F__ZNK10Item_param16can_return_valueEv(m, v177)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L9
	} else {
		goto L72
	}
L70:
	;
	if v231 == int32(2) {
		goto L65
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	if v237 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v243 = F__ZNK10Item_param6PValue7val_intEPK19Type_std_attributes(m, v177+int32(120), v177+int32(4))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L9
	} else {
		goto L76
	}
L74:
	;
	v245 = int64(0)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 120, 4))) = int32(18769752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 108, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 128, 8))) = v245
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4))) = int32(18522012)
	v256 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 2))) = uint16(v256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))) = int32(21)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 74, 1))) = uint8(v256)
	v261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 68, 2))))
	v263 = v261 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 68, 2))) = uint16(v263)
	goto L77
L76:
	;
	v245 = v243
	goto L75
L77:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 10, 1))))
	if v265 != 0 {
		goto L65
	} else {
		goto L78
	}
L78:
	;
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 128, 8)))
	if v266 < int64(0) {
		v312 = v166
		goto L36
	} else {
		goto L79
	}
L79:
	;
	goto L65
L80:
	;
	goto L41
L81:
	;
	v546 = int32(1)
	goto L22
L82:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 572, 1))))
	if v328 == int32(1) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 540, 4)))
	if v331 != 0 {
		goto L21
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4)))
	v443 = m.T0[v442].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L9
	} else {
		goto L108
	}
L86:
	;
	v333 = int32(1)
	v335 = base.AtomicRmwAdd32(m, int32(0), int32(27479228), v333)
	v340 = l6 + int32(base.Ui32(v324+int32(7))>>(uint(int32(3))%32))
	v342 = v340 + v333
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	if v343 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v356 = v344
	v358 = v342
	goto L90
L88:
	;
	v428 = v342
	goto L89
L89:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v440 = m.T0[v439].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l6, v428, l7, l1)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L9
	} else {
		goto L107
	}
L90:
	;
	v369 = int32(1)
	v370 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 2))))
	if v370&int32(32512) != 0 {
		v456 = v369
		goto L23
	} else {
		goto L92
	}
L91:
	;
	v428 = v406
	goto L89
L92:
	;
	if base.Ui32((v370-int32(17))&int32(255)) < base.Ui32(int32(229)) {
		v456 = v369
		goto L23
	} else {
		goto L93
	}
L93:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v381 = int32(base.Ui32(v370) >> (uint(int32(15)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 10, 1))) = uint8(v381)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v384 = int32(255)
	v385 = v370 & v384
	if base.Ui32(v385) <= base.Ui32(v384) {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v406 = v358 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 104, 4))) = v404
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 456, 4)))
	m.T0[v409].(func(*base.Module, int32, int32, int32))(m, v404, v327, v383)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L9
	} else {
		goto L104
	}
L95:
	;
	if v393 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385<<(uint(int32(2))%32))), 16992840, 4)))
	v393 = v392
	goto L98
L97:
	;
	v393 = int32(18770040)
	goto L98
L98:
	;
	goto L95
L99:
	;
	v404 = int32(18770040)
	goto L94
L100:
	;
	goto L101
L101:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 10, 1))))
	if v397 != int32(1) {
		v404 = v393
		goto L94
	} else {
		goto L102
	}
L102:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 140, 4)))
	v402 = m.T0[v401].(func(*base.Module, int32) int32)(m, v393)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L9
	} else {
		goto L103
	}
L103:
	;
	v404 = v402
	goto L94
L104:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	F__ZN10Item_param11sync_clonesEv(m, v412)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L9
	} else {
		goto L105
	}
L105:
	;
	v416 = v356 + int32(4)
	if base.Ui32(v416) < base.Ui32(v344+v324<<(uint(int32(2))%32)) {
		v356 = v416
		v358 = v406
		goto L90
	} else {
		goto L106
	}
L106:
	;
	goto L91
L107:
	;
	v456 = v440
	goto L23
L108:
	;
	v456 = v443
	goto L23
L109:
	;
	v474 = int32(262144)
	goto L111
L110:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 48, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 4058, 4)))
	v474 = v471 & int32(262144)
	goto L111
L111:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 4058, 4)))
	v476 = int32(-262145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 4058, 4))) = v474 | v475&v476
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 48, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 4058, 4))) = v482 & v476
	if v456 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v546 = int32(0)
	goto L22
L113:
	;
	goto L114
L114:
	;
	if l6 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v491 = int32(8619153)
	goto L117
L116:
	;
	v491 = int32(8773212)
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v491
	F_my_error(m, int32(1210), int32(0), v82)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L9
	} else {
		goto L118
	}
L118:
	;
	v497 = int32(1)
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v498 == int32(0) {
		v546 = v497
		goto L22
	} else {
		goto L119
	}
L119:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v514 = v501
	goto L120
L120:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	F__ZN10Item_param5resetEv(m, v526)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L9
	} else {
		goto L122
	}
L121:
	;
	v546 = v497
	goto L22
L122:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	F__ZN10Item_param11sync_clonesEv(m, v529)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L9
	} else {
		goto L123
	}
L123:
	;
	v533 = v514 + int32(4)
	if base.Ui32(v533) < base.Ui32(v501+v498<<(uint(int32(2))%32)) {
		v514 = v533
		goto L120
	} else {
		goto L124
	}
L124:
	;
	goto L121
L125:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L126:
	;
	v719 = int32(1)
	goto L1
L127:
	;
	if v565 != 0 {
		goto L15
	} else {
		goto L128
	}
L128:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 4058, 4))) = v568 | v564&int32(262144)
	if v67&int32(1) == int32(0) {
		goto L13
	} else {
		goto L129
	}
L129:
	;
	goto L16
L130:
	;
	v605 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 1))) = uint8(v605)
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 204, 4))) = v24 + int32(8)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v611 = F__ZN18Prepared_statement7executeEP6StringbP13select_resultPP18Server_side_cursor(m, l0, l1, l2, l3, l4)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L9
	} else {
		goto L133
	}
L133:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v611 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v625 = int32(1)
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 4, 4)))
	v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627<<(uint(int32(2))%32))), 27475920, 1))))
	if v630&int32(32) == int32(0) {
		v660 = v625
		goto L14
	} else {
		goto L139
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 204, 4))) = int32(0)
	goto L134
L136:
	;
	goto L137
L137:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 16248, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 556, 4)))
	v618 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 204, 4))) = v618
	if v617 != int32(5) {
		v660 = v618
		goto L14
	} else {
		goto L138
	}
L138:
	;
	goto L134
L139:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 10448, 1))))
	if v636 != 0 {
		v660 = v625
		goto L14
	} else {
		goto L140
	}
L140:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 10404, 4)))
	if v637 != 0 {
		v660 = v625
		goto L14
	} else {
		goto L141
	}
L141:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 1))))
	if v638&int32(1) == int32(0) {
		v660 = v625
		goto L14
	} else {
		goto L142
	}
L142:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	if int32(3) < v643 {
		v660 = v625
		goto L14
	} else {
		goto L143
	}
L143:
	;
	F__ZN3THD11clear_errorEb(m, v635)
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L9
	} else {
		goto L144
	}
L144:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v649 = int32(1)
	v64 = v648
	v65 = v649
	v67 = v649
	goto L11
L145:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v680 = v676
	goto L146
L146:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	F__ZN10Item_param5resetEv(m, v701)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L9
	} else {
		goto L148
	}
L147:
	;
	v719 = v660
	goto L1
L148:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	F__ZN10Item_param11sync_clonesEv(m, v704)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L9
	} else {
		goto L149
	}
L149:
	;
	v708 = v680 + int32(4)
	if base.Ui32(v708) < base.Ui32(v676+v673<<(uint(int32(2))%32)) {
		v680 = v708
		goto L146
	} else {
		goto L150
	}
L150:
	;
	goto L147
}
func F__ZN18Prepared_statementD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(16828728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16828700)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	F__Z8cdestroyP18Server_side_cursor(m, v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F__ZN11Query_arena10free_itemsEv(m, l0+int32(12))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if v17 == int32(0) {
				F_free_root(m, l0+int32(824), int32(0))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v54 = F__ZN9StatementD2Ev(m, l0)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						return v54
					}
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4396, 4)))
				F__ZN7sp_head7destroyEPS_(m, v20)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2392, 4)))
					if v24 != 0 {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
						m.T0[v26].(func(*base.Module, int32))(m, v24)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							m.ExcPending = 0
							m.G0 = v5
							F__ZSt9terminatev(m)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							if v29 == int32(0) {
								F_free_root(m, l0+int32(824), int32(0))
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									m.ExcPending = 0
									m.G0 = v5
									F__ZSt9terminatev(m)
									mBase = m.M
									v53 = m.ExcPending
									if v53 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v54 = F__ZN9StatementD2Ev(m, l0)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										return v54
									}
								}
							} else {
								v32 = v29
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
								m.T0[v34].(func(*base.Module, int32))(m, v32)
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									m.ExcPending = 0
									m.G0 = v5
									F__ZSt9terminatev(m)
									mBase = m.M
									v53 = m.ExcPending
									if v53 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F_free_root(m, l0+int32(824), int32(0))
									mBase = m.M
									v43 = m.ExcPending
									if v43 != 0 {
										m.ExcPending = 0
										m.G0 = v5
										F__ZSt9terminatev(m)
										mBase = m.M
										v53 = m.ExcPending
										if v53 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v54 = F__ZN9StatementD2Ev(m, l0)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return int32(0)
										} else {
											return v54
										}
									}
								}
							}
						}
					} else {
						v32 = v23
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
						m.T0[v34].(func(*base.Module, int32))(m, v32)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							m.ExcPending = 0
							m.G0 = v5
							F__ZSt9terminatev(m)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F_free_root(m, l0+int32(824), int32(0))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								m.ExcPending = 0
								m.G0 = v5
								F__ZSt9terminatev(m)
								mBase = m.M
								v53 = m.ExcPending
								if v53 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v54 = F__ZN9StatementD2Ev(m, l0)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									return v54
								}
							}
						}
					}
				}
			}
		}
	}
}

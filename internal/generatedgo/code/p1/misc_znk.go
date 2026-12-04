package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Alter_info9algorithmEPK3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if v2 != int32(5) {
		v6 = v2
	} else {
		v6 = int32(0)
	}
	return v6
}
func F__ZNK10Lt_creator6symbolEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l1 != 0 {
		v5 = int32(8802675)
	} else {
		v5 = int32(8802715)
	}
	return v5
}
func F__ZNK10dict_col_t4nameERK12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v8&int32(32) != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
		if v11 == int32(0) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			return
		} else {
			v16 = F_strlen(m, v11)
			mBase = m.M
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
			if v17 != l1 {
				v25 = v11
				v26 = v16
				v27 = (l1 - v17) >> (uint(int32(5)) % 32)
				for {
					v30 = int32(1)
					v31 = v25 + v26 + v30
					v32 = F_strlen(m, v31)
					mBase = m.M
					v34 = v27 - v30
					if v34 != 0 {
						v25 = v31
						v26 = v32
						v27 = v34
						continue
					} else {
						break
					}
					break
				}
				v38 = v31
				v39 = v32
			} else {
				v38 = v11
				v39 = v16
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v39
			return
		}
	} else {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
		v47 = base.I32_div_s(l1-v44, int32(20))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
		if v48 == int32(0) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			return
		} else {
			v53 = F_strlen(m, v48)
			mBase = m.M
			if l1 != v44 {
				v58 = v48
				v59 = v53
				v60 = v47
				for {
					v63 = int32(1)
					v64 = v58 + v59 + v63
					v65 = F_strlen(m, v64)
					mBase = m.M
					v67 = v60 - v63
					if v67 != 0 {
						v58 = v64
						v59 = v65
						v60 = v67
						continue
					} else {
						break
					}
					break
				}
				v71 = v64
				v72 = v65
			} else {
				v71 = v48
				v72 = v53
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
			return
		}
	}
}
func F__ZNK10dict_sys_t10find_tableEy(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4)))
	v14 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64)))+base.I32_wrap_i64(l0)*int32(31), v13)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v14<<(uint(int32(2))%32))), 0, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = v18
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if l0 == v21 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return v20
L7:
	;
	goto L8
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v24 != 0 {
		v20 = v24
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F__ZNK10in_decimal12type_handlerEv(m *base.Module, l0 int32) int32 {
	return int32(18769884)
}
func F__ZNK10my_decimal11to_longlongEb(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v131 int64
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v147 int64
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int64
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int64
	_ = v182
	var v183 int32
	_ = v183
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int64
	_ = v213
	var v216 int64
	_ = v216
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v245 int64
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v259 int64
	_ = v259
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v402 int32
	_ = v402
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v623 int32
	_ = v623
	var v633 int32
	_ = v633
	var v642 int32
	_ = v642
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v802 int64
	_ = v802
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v273&int32(30) != 0 {
		goto L92
	} else {
		goto L93
	}
L2:
	;
	v11 = int64(0)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v131 = int64(0)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v139 <= int32(0) {
		goto L44
	} else {
		goto L45
	}
L5:
	;
	v273 = v129
	goto L1
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(0)
	v129 = int32(2)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v22 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v61
	if v20 <= int32(0) {
		v116 = v20
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v61 = v11
	v62 = v21
	goto L9
L11:
	;
	goto L12
L12:
	;
	v27 = v22 + int32(9)
	v30 = v11
	v31 = v21
	goto L13
L13:
	;
	if base.Ui64(v30) <= base.Ui64(int64(18446744072)) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v61 = v53
	v62 = v49
	goto L9
L15:
	;
	v49 = v31 + int32(4)
	v53 = base.I64_extend_i32_s(v47) + v30*int64(1000000000)
	v54 = int32(9)
	v55 = v27 - v54
	if v54 < v55 {
		v27 = v55
		v30 = v53
		v31 = v49
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v47 = v37
	goto L15
L17:
	;
	goto L18
L18:
	;
	if v30 == int64(18446744073) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v40 < int32(709551616) {
		v47 = v40
		goto L15
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(-1)
	v129 = int32(2)
	goto L5
L22:
	;
	goto L21
L23:
	;
	goto L14
L24:
	;
	v129 = base.B2i32(int32(0) < v116)
	goto L5
L25:
	;
	v69 = v62
	v74 = v20
	goto L26
L26:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v77 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	switch int32(1) {
	case 0:
		goto L34
	case 1:
		goto L35
	case 2:
		goto L33
	default:
		v116 = v87
		goto L24
	}
L28:
	;
	v82 = int32(9)
	v85 = v74 - v82
	if v82 < v74 {
		v69 = v69 + int32(4)
		v74 = v85
		goto L26
	} else {
		goto L31
	}
L29:
	;
	v87 = v74
	goto L30
L30:
	;
	goto L27
L31:
	;
	v87 = v85
	goto L30
L32:
	;
	if v61 == int64(-1) {
		goto L39
	} else {
		goto L40
	}
L33:
	;
	if v77 == int32(0) {
		v116 = v87
		goto L24
	} else {
		goto L38
	}
L34:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if (int32(6)-base.I32_wrap_i64(v61)&int32(1))*int32(100000000) <= v94 {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if int32(499999999) < v91 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v116 = v87
	goto L24
L37:
	;
	v116 = v87
	goto L24
L38:
	;
	goto L32
L39:
	;
	v129 = int32(2)
	goto L5
L40:
	;
	goto L41
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v61 + int64(1)
	v116 = v87
	goto L24
L42:
	;
	v273 = v272
	goto L1
L43:
	;
	if v137 <= int32(0) {
		v245 = v182
		v248 = v137
		goto L61
	} else {
		goto L62
	}
L44:
	;
	v182 = v131
	v183 = v138
	goto L43
L45:
	;
	goto L46
L46:
	;
	v147 = v131
	v148 = v138
	v149 = v139 + int32(9)
	goto L47
L47:
	;
	if int64(-9223372035) <= v147 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v182 = v174
	v183 = v170
	goto L43
L49:
	;
	v170 = v148 + int32(4)
	v174 = v147*int64(1000000000) - base.I64_extend_i32_s(v168)
	v175 = int32(9)
	v176 = v149 - v175
	if v175 < v176 {
		v147 = v174
		v148 = v170
		v149 = v176
		goto L47
	} else {
		goto L60
	}
L50:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v168 = v155
	goto L49
L51:
	;
	goto L52
L52:
	;
	if v147 == int64(-9223372036) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v158 < int32(854775809) {
		v168 = v158
		goto L49
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v164 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L55
L57:
	;
	v165 = int64(-9223372036854775807 - 1)
	goto L59
L58:
	;
	v165 = int64(9223372036854775807)
	goto L59
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v165
	v272 = int32(2)
	goto L42
L60:
	;
	goto L48
L61:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v251 != 0 {
		goto L86
	} else {
		goto L87
	}
L62:
	;
	v195 = v183
	v196 = v137
	goto L63
L63:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	if v199 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	switch int32(1) {
	case 0:
		goto L73
	case 1:
		goto L70
	case 2:
		goto L72
	case 3:
		goto L71
	default:
		v245 = v182
		v248 = v209
		goto L61
	}
L65:
	;
	v204 = int32(9)
	v207 = v196 - v204
	if v204 < v196 {
		v195 = v195 + int32(4)
		v196 = v207
		goto L63
	} else {
		goto L68
	}
L66:
	;
	v209 = v196
	goto L67
L67:
	;
	goto L64
L68:
	;
	v209 = v207
	goto L67
L69:
	;
	if v182 == int64(-9223372036854775807-1) {
		goto L80
	} else {
		goto L81
	}
L70:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	if v229 < int32(500000000) {
		v245 = v182
		v248 = v209
		goto L61
	} else {
		goto L79
	}
L71:
	;
	if v199 == int32(0) {
		v245 = v182
		v248 = v209
		goto L61
	} else {
		goto L77
	}
L72:
	;
	if v199 == int32(0) {
		v245 = v182
		v248 = v209
		goto L61
	} else {
		goto L75
	}
L73:
	;
	v213 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))))
	v216 = base.I64_rem_s(v182, int64(2))
	if (int64(6)-v216)*int64(100000000) <= v213 {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v245 = v182
	v248 = v209
	goto L61
L75:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v223 == int32(0) {
		goto L69
	} else {
		goto L76
	}
L76:
	;
	v245 = v182
	v248 = v209
	goto L61
L77:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v228 != 0 {
		goto L69
	} else {
		goto L78
	}
L78:
	;
	v245 = v182
	v248 = v209
	goto L61
L79:
	;
	goto L69
L80:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v236 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	v245 = v182 - int64(1)
	v248 = v209
	goto L61
L83:
	;
	v237 = int64(-9223372036854775807 - 1)
	goto L85
L84:
	;
	v237 = int64(9223372036854775807)
	goto L85
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v237
	v272 = int32(2)
	goto L42
L86:
	;
	if v251 != 0 {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	if v245 != int64(-9223372036854775807-1) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(9223372036854775807)
	v272 = int32(2)
	goto L42
L89:
	;
	v259 = v245
	goto L91
L90:
	;
	v259 = int64(0) - v245
	goto L91
L91:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v259
	v272 = base.B2i32(int32(0) < v248)
	goto L42
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(83)
	v278 = int32(16)
	v279 = v8 + v278
	v281 = v8 + int32(12)
	v282 = int32(0)
	v293 = m.G0
	v295 = v293 - v278
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v301 = base.I32_rem_s(v297-int32(1), int32(9))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v278)), 0, 4)))
	if v297 == v282 {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	goto L94
L94:
	;
	v802 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
	m.G0 = v8 + int32(112)
	return v802
L95:
	;
	if l1 != 0 {
		goto L216
	} else {
		goto L217
	}
L96:
	;
	v427 = v416 & int32(65535)
	if int32(0)-v427 == v296 {
		goto L121
	} else {
		goto L122
	}
L97:
	;
	v416 = int32(0)
	v421 = v304
	goto L96
L98:
	;
	goto L99
L99:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	if v308 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v367 = base.I32_rem_u_s((v354-int32(1))&int32(65535), int32(9))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367<<(uint(int32(2))%32))), 16037152, 4)))
	if v358 < v370 {
		goto L115
	} else {
		goto L116
	}
L101:
	;
	v354 = v297
	v356 = v304
	v358 = v308
	goto L100
L102:
	;
	goto L103
L103:
	;
	v310 = v304 + int32(4)
	v313 = v297 + (v301 ^ int32(-1))
	v315 = v313 & int32(65535)
	if v315 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v416 = int32(0)
	v421 = v310
	goto L96
L105:
	;
	goto L106
L106:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if v319 != 0 {
		v354 = v313
		v356 = v310
		v358 = v319
		goto L100
	} else {
		goto L107
	}
L107:
	;
	v329 = v315
	v333 = v304 + int32(8)
	goto L109
L108:
	;
	v354 = v337
	v356 = v342 - int32(4)
	v358 = v340
	goto L100
L109:
	;
	v337 = v329 - int32(9)
	v339 = v337 & int32(65535)
	if v339 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v416 = int32(0)
	v421 = v333
	goto L96
L111:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v342 = v333 + int32(4)
	if v340 == int32(0) {
		v329 = v339
		v333 = v342
		goto L109
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	goto L110
L114:
	;
	goto L108
L115:
	;
	v378 = v354
	v379 = v367
	goto L118
L116:
	;
	v402 = v354
	goto L117
L117:
	;
	v416 = v402
	v421 = v356
	goto L96
L118:
	;
	v386 = int32(1)
	v387 = v378 - v386
	v389 = v379 - v386
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v358 < v394 {
		v378 = v387
		v379 = v389
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v402 = v387
	goto L117
L120:
	;
	goto L119
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4))) = int32(0)
	v435 = int32(1)
	v436 = v295 + int32(12)
	goto L123
L122:
	;
	v435 = v427
	v436 = v421
	goto L123
L123:
	;
	v438 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	goto L125
L125:
	;
	goto L126
L126:
	;
	if base.Ui32(v435) <= base.Ui32(int32(1)) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v443 = int32(1)
	goto L129
L128:
	;
	v443 = v435
	goto L129
L129:
	;
	goto L131
L131:
	;
	goto L132
L132:
	;
	v449 = v438 + (v443 + (base.B2i32(v296 != int32(0)) + v296))
	goto L135
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v492
	v500 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+v492)), 0, 1))) = uint8(v500)
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v502 != 0 {
		goto L161
	} else {
		goto L162
	}
L135:
	;
	goto L136
L136:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	v460 = v458 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v460
	if v449 < v458 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v491 = v296
	v492 = v449
	v494 = v435
	v495 = v296
	goto L133
L147:
	;
	goto L148
L148:
	;
	v463 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v464 = int32(0)
	v465 = v449 - v460
	v470 = v465 - base.B2i32(v296 != v464)&base.B2i32(v296 < v465)
	v471 = v296 - v470
	v472 = base.B2i32(v296 < v470)
	if v296 < v470 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v473 = v464
	goto L151
L150:
	;
	v473 = v471
	goto L151
L151:
	;
	v475 = int32(0)
	if v296 < v470 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v480 = v471
	goto L154
L153:
	;
	v480 = v475
	goto L154
L154:
	;
	goto L155
L155:
	;
	goto L157
L157:
	;
	goto L158
L158:
	;
	goto L160
L160:
	;
	v491 = v473
	v492 = v463 + (v473 + v443 + base.B2i32(v473 != v475))
	v494 = v480 + v435
	v495 = v473
	goto L133
L161:
	;
	v503 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))) = uint8(v503)
	v507 = v8 + int32(17)
	goto L163
L162:
	;
	v507 = v279
	goto L163
L163:
	;
	if v495 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v663 = v443 - v494 - base.B2i32(v494 == int32(0))
	if v663 != 0 {
		goto L189
	} else {
		goto L190
	}
L165:
	;
	v510 = v507 + v443
	v511 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v511)
	v514 = v510 + int32(1)
	if int32(0) < v495 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v518 = int32(0)
	if v518 < v494 {
		goto L169
	} else {
		goto L170
	}
L167:
	;
	v633 = v514
	goto L168
L168:
	;
	if v491 == v495 {
		goto L164
	} else {
		goto L187
	}
L169:
	;
	v521 = int32(8)
	goto L171
L170:
	;
	v521 = v518
	goto L171
L171:
	;
	v524 = base.I32_div_s(v521+v494, int32(9))
	v530 = v436 + v524<<(uint(int32(2))%32)
	v531 = v495
	v534 = v514
	goto L172
L172:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4)))
	v543 = int32(9)
	if base.Ui32(v543) <= base.Ui32(v531) {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	v633 = v613
	goto L168
L174:
	;
	v546 = v543
	goto L176
L175:
	;
	v546 = v531
	goto L176
L176:
	;
	if v546&int32(1) != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v550 = base.I32_div_s(v542, int32(100000000))
	v552 = v550 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))) = uint8(v552)
	v554 = int32(1)
	v564 = v534 + v554
	v565 = (v550*int32(-100000000) + v542) * int32(10)
	v566 = v546 - v554
	goto L179
L178:
	;
	v564 = v534
	v565 = v542
	v566 = v546
	goto L179
L179:
	;
	if v531 != int32(1) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v575 = v564
	v576 = v565
	v579 = v566
	goto L183
L181:
	;
	v613 = v564
	goto L182
L182:
	;
	v623 = int32(9)
	if v623 < v531 {
		v530 = v530 + int32(4)
		v531 = v531 - v623
		v534 = v613
		goto L172
	} else {
		goto L186
	}
L183:
	;
	v584 = base.I32_div_s(v576, int32(100000000))
	v585 = int32(48)
	v586 = v584 + v585
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 1))) = uint8(v586)
	v592 = v584*int32(-100000000) + v576
	v594 = base.I32_div_s(v592, int32(10000000))
	v596 = v594 + v585
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+int32(1))), 0, 1))) = uint8(v596)
	v603 = int32(2)
	v604 = v575 + v603
	v606 = v579 - v603
	if v606 != 0 {
		v575 = v604
		v576 = v594*int32(-1000000000) + v592*int32(100)
		v579 = v606
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v613 = v604
	goto L182
L185:
	;
	goto L184
L186:
	;
	goto L173
L187:
	;
	v642 = v491 - v495
	if v642 == int32(0) {
		goto L164
	} else {
		goto L188
	}
L188:
	;
	base.MemoryFill(m, v633, v282, v642)
	goto L164
L189:
	;
	if v663 != 0 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	v666 = v507
	goto L191
L191:
	;
	if v494 != 0 {
		goto L196
	} else {
		goto L197
	}
L192:
	;
	base.MemoryFill(m, v507, v282, v663)
	goto L194
L193:
	;
	goto L194
L194:
	;
	v666 = v507 + v663
	goto L191
L195:
	;
	goto L95
L196:
	;
	if v494 <= int32(0) {
		goto L195
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	v777 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 1))) = uint8(v777)
	goto L195
L199:
	;
	v673 = base.I32_div_u_s(v494+int32(8), int32(9))
	v677 = v666 + v494
	v679 = v436 + v673<<(uint(int32(2))%32)
	v685 = v494
	goto L200
L200:
	;
	v692 = v679 - int32(4)
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	v694 = int32(9)
	if base.Ui32(v694) <= base.Ui32(v685) {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	goto L195
L202:
	;
	if v685 != int32(1) {
		goto L209
	} else {
		goto L210
	}
L203:
	;
	v697 = v694
	goto L205
L204:
	;
	v697 = v685
	goto L205
L205:
	;
	if v697&int32(1) == int32(0) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v714 = v677
	v715 = v693
	v716 = v697
	goto L202
L207:
	;
	goto L208
L208:
	;
	v702 = int32(1)
	v703 = v677 - v702
	v705 = base.I32_div_s(v693, int32(10))
	v710 = v705*int32(246) + v693 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 1))) = uint8(v710)
	v714 = v703
	v715 = v705
	v716 = v697 - v702
	goto L202
L209:
	;
	v727 = v715
	v728 = v714 - int32(2)
	v731 = v716
	goto L212
L210:
	;
	v759 = v714
	goto L211
L211:
	;
	v773 = int32(9)
	if v773 < v685 {
		v677 = v759
		v679 = v692
		v685 = v685 - v773
		goto L200
	} else {
		goto L215
	}
L212:
	;
	v736 = base.I32_div_s(v727, int32(10))
	v738 = base.I32_div_s(v727, int32(100))
	v739 = int32(246)
	v742 = int32(48)
	v743 = v736 + v738*v739 + v742
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 1))) = uint8(v743)
	v751 = v736*v739 + v727 + v742
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(1))), 0, 1))) = uint8(v751)
	v753 = int32(2)
	v754 = v728 - v753
	v756 = v731 - v753
	if v756 != 0 {
		v727 = v738
		v728 = v754
		v731 = v756
		goto L212
	} else {
		goto L214
	}
L213:
	;
	v759 = v754 + int32(2)
	goto L211
L214:
	;
	goto L213
L215:
	;
	goto L201
L216:
	;
	v797 = int32(8726124)
	goto L218
L217:
	;
	v797 = int32(8726133)
	goto L218
L218:
	;
	v798 = F__Z25decimal_operation_resultsiPKcS0_(m, v273, v8+int32(16), v797)
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	return int64(0)
L220:
	;
	goto L94
}
func F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int64
	_ = v149
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170, v170__h uint64
	_, _ = v170, v170__h
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int64
	_ = v206
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228, v228__h uint64
	_, _ = v228, v228__h
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int64
	_ = v260
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280, v280__h uint64
	_, _ = v280, v280__h
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v314 int64
	_ = v314
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v348 int32
	_ = v348
	v3 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v9 != 0 {
		switch v8 {
		case 0:
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v72 = F_alloc_root(m, v70, int32(176))
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v72 == int32(0) {
					v348 = v3
					return v348
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v84 = F__ZN4ItemC2EP3THD(m, v72, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 96, 4))) = int32(2)
					v87 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 80, 4))) = v87
					v89 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 112, 1))) = uint8(v89)
					v91 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 104, 8))) = v91
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 92, 4))) = v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 88, 4))) = v82
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 120, 8))) = v91
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 84, 4))) = v84 + int32(88)
					v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 68, 2))))
					v104 = v102 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 68, 2))) = uint16(v104)
					v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 70, 2))))
					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 70, 2))))
					v108 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 128, 4))) = v108
					v110 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 2))) = uint16(v110)
					v112, v112__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v84, int32(132), v112, v112__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 148, 2))) = uint16(v87)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 152, 4))) = v108
					base.Simd_p_v128_store(m, v84, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 172, 2))) = uint16(v87)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(16555636)
					v125 = v106 | v107
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 70, 2))) = uint16(v125)
					return v84
				}
			}
		case 1:
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v130 = F_alloc_root(m, v128, int32(176))
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v137 = m.ExcPending
				if v137 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v130 == int32(0) {
					v348 = v3
					return v348
				} else {
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v142 = F__ZN4ItemC2EP3THD(m, v130, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 96, 4))) = int32(2)
					v145 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 80, 4))) = v145
					v147 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 112, 1))) = uint8(v147)
					v149 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 104, 8))) = v149
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 92, 4))) = v141
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 88, 4))) = v140
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 120, 8))) = v149
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 84, 4))) = v142 + int32(88)
					v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 68, 2))))
					v162 = v160 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 68, 2))) = uint16(v162)
					v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 70, 2))))
					v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 70, 2))))
					v166 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 128, 4))) = v166
					v168 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 2))) = uint16(v168)
					v170, v170__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v142, int32(132), v170, v170__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 148, 2))) = uint16(v145)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 152, 4))) = v166
					base.Simd_p_v128_store(m, v142, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 172, 2))) = uint16(v145)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(16556564)
					v183 = v164 | v165
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 70, 2))) = uint16(v183)
					return v142
				}
			}
		case 2:
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v12 = F_alloc_root(m, v10, int32(176))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v12 == int32(0) {
					v348 = v3
					return v348
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v26 = F__ZN4ItemC2EP3THD(m, v12, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = int32(2)
					v29 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 4))) = v29
					v31 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 1))) = uint8(v31)
					v33 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 8))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4))) = v25
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4))) = v24
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 120, 8))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4))) = v26 + int32(88)
					v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 2))))
					v46 = v44 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 2))) = uint16(v46)
					v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 70, 2))))
					v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 70, 2))))
					v50 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))) = uint16(v50)
					v52 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16554708)
					v56, v56__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v26, int32(132), v56, v56__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 2))) = uint16(v29)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 4))) = v52
					base.Simd_p_v128_store(m, v26, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 172, 2))) = uint16(v29)
					v67 = v48 | v49
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 70, 2))) = uint16(v67)
					return v26
				}
			}
		default:
			v348 = v3
			return v348
		}
	} else {
		switch v8 {
		case 0:
			v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v242 = F_alloc_root(m, v240, int32(176))
			mBase = m.M
			v243 = m.ExcPending
			if v243 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v249 = m.ExcPending
				if v249 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v242 == int32(0) {
					v348 = v3
					return v348
				} else {
					v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v253 = F__ZN4ItemC2EP3THD(m, v242, l1)
					mBase = m.M
					v254 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 96, 4))) = v254
					v256 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 80, 4))) = v256
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 112, 1))) = uint8(v254)
					v260 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 104, 8))) = v260
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 88, 4))) = v252
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 120, 8))) = v260
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 84, 4))) = v253 + int32(88)
					v270 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 68, 2))))
					v272 = v270 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 68, 2))) = uint16(v272)
					v274 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 70, 2))))
					v275 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 128, 4))) = v275
					v277 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 2))) = uint16(v277)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 70, 2))) = uint16(v274)
					v280, v280__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v253, int32(132), v280, v280__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 148, 2))) = uint16(v256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 152, 4))) = v275
					base.Simd_p_v128_store(m, v253, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 172, 2))) = uint16(v256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4))) = int32(16555636)
					return v253
				}
			}
		case 1:
			v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v296 = F_alloc_root(m, v294, int32(176))
			mBase = m.M
			v297 = m.ExcPending
			if v297 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v303 = m.ExcPending
				if v303 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v296 == int32(0) {
					v348 = v3
				} else {
					v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v307 = F__ZN4ItemC2EP3THD(m, v296, l1)
					mBase = m.M
					v308 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 96, 4))) = v308
					v310 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 80, 4))) = v310
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 112, 1))) = uint8(v308)
					v314 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 104, 8))) = v314
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 88, 4))) = v306
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 120, 8))) = v314
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 84, 4))) = v307 + int32(88)
					v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 68, 2))))
					v326 = v324 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 68, 2))) = uint16(v326)
					v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 70, 2))))
					v329 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 128, 4))) = v329
					v331 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 2))) = uint16(v331)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 70, 2))) = uint16(v328)
					v334, v334__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v307, int32(132), v334, v334__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 148, 2))) = uint16(v310)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 152, 4))) = v329
					base.Simd_p_v128_store(m, v307, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 172, 2))) = uint16(v310)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(16556564)
					v348 = v307
				}
				return v348
			}
		case 2:
			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v188 = F_alloc_root(m, v186, int32(176))
			mBase = m.M
			v189 = m.ExcPending
			if v189 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v195 = m.ExcPending
				if v195 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v188 == int32(0) {
					v348 = v3
					return v348
				} else {
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v199 = F__ZN4ItemC2EP3THD(m, v188, l1)
					mBase = m.M
					v200 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 96, 4))) = v200
					v202 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 80, 4))) = v202
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 112, 1))) = uint8(v200)
					v206 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 104, 8))) = v206
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 88, 4))) = v198
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 120, 8))) = v206
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 84, 4))) = v199 + int32(88)
					v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 68, 2))))
					v218 = v216 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 68, 2))) = uint16(v218)
					v220 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 70, 2))))
					v221 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 2))) = uint16(v221)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 70, 2))) = uint16(v220)
					v224 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 128, 4))) = v224
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = int32(16554708)
					v228, v228__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v199, int32(132), v228, v228__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 148, 2))) = uint16(v202)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 152, 4))) = v224
					base.Simd_p_v128_store(m, v199, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 172, 2))) = uint16(v202)
					return v199
				}
			}
		default:
			v348 = v3
			return v348
		}
	}
}
func F__ZNK12Time_zone_db15TIME_to_gmt_secEPK13st_mysql_timePj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v93 int64
	_ = v93
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v119 int64
	_ = v119
	var v124 int64
	_ = v124
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v128 int32
	_ = v128
	var v132 int64
	_ = v132
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v159 int32
	_ = v159
	var v163 int64
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int64
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v225 int64
	_ = v225
	var v226 int64
	_ = v226
	var v232 int64
	_ = v232
	v4 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v16-int32(2039)) < base.Ui32(int32(-70)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
		return int32(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v16 != int32(1969) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v39 = base.B2i32(base.Ui32(v37) < base.Ui32(int32(60)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v41 == int32(2038) {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v51 = base.B2i32(v40 != int32(1)) | base.B2i32(base.Ui32(v48) < base.Ui32(int32(3)))
				if v51 != 0 {
					v52 = int32(0)
				} else {
					v52 = int32(2)
				}
				if base.Ui32(v37) < base.Ui32(int32(60)) {
					v54 = v37
				} else {
					v54 = int32(0)
				}
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v76 = v48
				v77 = v52
				v78 = v51
				v79 = v54
				v80 = v55
				v81 = v56
				v82 = int32(0)
			} else {
				if base.Ui32(v37) < base.Ui32(int32(60)) {
					v59 = v37
				} else {
					v59 = int32(0)
				}
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v63 = int32(1)
				if v41&int32(3) != 0 {
					v76 = v62
					v77 = v4
					v78 = v63
					v79 = v59
					v80 = v60
					v81 = v61
					v82 = int32(0)
				} else {
					v68 = base.I32_rem_s(v41, int32(100))
					if v68 != 0 {
						v76 = v62
						v77 = v4
						v78 = v63
						v79 = v59
						v80 = v60
						v81 = v61
						v82 = int32(1)
					} else {
						if v41 != 0 {
							v71 = base.I32_rem_s(v41, int32(400))
							v73 = v71
						} else {
							v73 = int32(1)
						}
						v76 = v62
						v77 = v4
						v78 = v63
						v79 = v59
						v80 = v60
						v81 = v61
						v82 = base.B2i32(v73 == int32(0))
					}
				}
			}
			v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82*int32(48)+v40<<(uint(int32(2))%32)+int32(16845212))), 0, 4))))
			v101 = v41 - int32(1)
			v103 = base.I32_div_s(v101, int32(4))
			v106 = base.I32_div_s(v101, int32(-100))
			v109 = base.I32_div_s(v101, int32(400))
			v119 = int64(60)
			v124 = base.I64_extend_i32_s(v79) + (base.I64_extend_i32_s(v80)+(base.I64_extend_i32_s(v81)+(v93+(base.I64_extend_i32_s(v76+(v77^int32(-1)))+base.I64_extend_i32_s(v41*int32(365)+v103+v106+v109-int32(719527))))*int64(24))*v119)*v119
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
			v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8)))
			if v126 <= v124 {
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
				v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v128<<(uint(int32(3))%32))), 0, 8)))
				if v124 <= v132 {
					v139 = int32(0)
					if base.Ui32(int32(2)) <= base.Ui32(v128) {
						v142 = v139
						v143 = v128
						for {
							v159 = int32(base.Ui32(v142+v143) >> (uint(int32(1)) % 32))
							v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v159<<(uint(int32(3))%32))), 0, 8)))
							v164 = base.B2i32(v124 < v163)
							if v124 < v163 {
								v165 = v159
							} else {
								v165 = v143
							}
							if v124 < v163 {
								v166 = v142
							} else {
								v166 = v159
							}
							if base.Ui32(int32(1)) < base.Ui32(v165-v166) {
								v142 = v166
								v143 = v165
								continue
							} else {
								break
							}
							break
						}
						v170 = v166
					} else {
						v170 = v139
					}
					if base.Ui32(v37) < base.Ui32(int32(60)) {
						v186 = int32(0)
					} else {
						v186 = v37
					}
					if v78 != 0 {
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
						v207 = v187
						v208 = v124
						v211 = v170 << (uint(int32(3)) % 32)
						v212 = v207 + v211
						v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
						if v213 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
							v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 8)))
							v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
							v221 = v219 + v211
							v222 = v218
						} else {
							v221 = v212
							v222 = v208
						}
						v225 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))))
						v226 = v222 + base.I64_extend_i32_u(v186) - v225
						if base.Ui64(int64(2147483648)) <= base.Ui64(v226) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
							v232 = int64(0)
						} else {
							v232 = v226
						}
						return base.I32_wrap_i64(v232)
					} else {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+v170<<(uint(int32(3))%32))), 0, 4)))
						v194 = v77 * int32(86400)
						if base.I64_extend_i32_u(v192+(v194^int32(2147483647)-v186)) < v124 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
							return int32(0)
						} else {
							v207 = v188
							v208 = v124 + base.I64_extend_i32_u(v194)
							v211 = v170 << (uint(int32(3)) % 32)
							v212 = v207 + v211
							v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
							if v213 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
								v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 8)))
								v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
								v221 = v219 + v211
								v222 = v218
							} else {
								v221 = v212
								v222 = v208
							}
							v225 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))))
							v226 = v222 + base.I64_extend_i32_u(v186) - v225
							if base.Ui64(int64(2147483648)) <= base.Ui64(v226) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
								v232 = int64(0)
							} else {
								v232 = v226
							}
							return base.I32_wrap_i64(v232)
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
					return int32(0)
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
				return int32(0)
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if base.Ui32(v24) < base.Ui32(int32(12)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if base.Ui32(int32(30)) < base.Ui32(v27) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v39 = base.B2i32(base.Ui32(v37) < base.Ui32(int32(60)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v41 == int32(2038) {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v51 = base.B2i32(v40 != int32(1)) | base.B2i32(base.Ui32(v48) < base.Ui32(int32(3)))
						if v51 != 0 {
							v52 = int32(0)
						} else {
							v52 = int32(2)
						}
						if base.Ui32(v37) < base.Ui32(int32(60)) {
							v54 = v37
						} else {
							v54 = int32(0)
						}
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v76 = v48
						v77 = v52
						v78 = v51
						v79 = v54
						v80 = v55
						v81 = v56
						v82 = int32(0)
					} else {
						if base.Ui32(v37) < base.Ui32(int32(60)) {
							v59 = v37
						} else {
							v59 = int32(0)
						}
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v63 = int32(1)
						if v41&int32(3) != 0 {
							v76 = v62
							v77 = v4
							v78 = v63
							v79 = v59
							v80 = v60
							v81 = v61
							v82 = int32(0)
						} else {
							v68 = base.I32_rem_s(v41, int32(100))
							if v68 != 0 {
								v76 = v62
								v77 = v4
								v78 = v63
								v79 = v59
								v80 = v60
								v81 = v61
								v82 = int32(1)
							} else {
								if v41 != 0 {
									v71 = base.I32_rem_s(v41, int32(400))
									v73 = v71
								} else {
									v73 = int32(1)
								}
								v76 = v62
								v77 = v4
								v78 = v63
								v79 = v59
								v80 = v60
								v81 = v61
								v82 = base.B2i32(v73 == int32(0))
							}
						}
					}
					v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82*int32(48)+v40<<(uint(int32(2))%32)+int32(16845212))), 0, 4))))
					v101 = v41 - int32(1)
					v103 = base.I32_div_s(v101, int32(4))
					v106 = base.I32_div_s(v101, int32(-100))
					v109 = base.I32_div_s(v101, int32(400))
					v119 = int64(60)
					v124 = base.I64_extend_i32_s(v79) + (base.I64_extend_i32_s(v80)+(base.I64_extend_i32_s(v81)+(v93+(base.I64_extend_i32_s(v76+(v77^int32(-1)))+base.I64_extend_i32_s(v41*int32(365)+v103+v106+v109-int32(719527))))*int64(24))*v119)*v119
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
					v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8)))
					if v126 <= v124 {
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
						v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v128<<(uint(int32(3))%32))), 0, 8)))
						if v124 <= v132 {
							v139 = int32(0)
							if base.Ui32(int32(2)) <= base.Ui32(v128) {
								v142 = v139
								v143 = v128
								for {
									v159 = int32(base.Ui32(v142+v143) >> (uint(int32(1)) % 32))
									v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v159<<(uint(int32(3))%32))), 0, 8)))
									v164 = base.B2i32(v124 < v163)
									if v124 < v163 {
										v165 = v159
									} else {
										v165 = v143
									}
									if v124 < v163 {
										v166 = v142
									} else {
										v166 = v159
									}
									if base.Ui32(int32(1)) < base.Ui32(v165-v166) {
										v142 = v166
										v143 = v165
										continue
									} else {
										break
									}
									break
								}
								v170 = v166
							} else {
								v170 = v139
							}
							if base.Ui32(v37) < base.Ui32(int32(60)) {
								v186 = int32(0)
							} else {
								v186 = v37
							}
							if v78 != 0 {
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
								v207 = v187
								v208 = v124
								v211 = v170 << (uint(int32(3)) % 32)
								v212 = v207 + v211
								v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
								if v213 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
									v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 8)))
									v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
									v221 = v219 + v211
									v222 = v218
								} else {
									v221 = v212
									v222 = v208
								}
								v225 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))))
								v226 = v222 + base.I64_extend_i32_u(v186) - v225
								if base.Ui64(int64(2147483648)) <= base.Ui64(v226) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
									v232 = int64(0)
								} else {
									v232 = v226
								}
								return base.I32_wrap_i64(v232)
							} else {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+v170<<(uint(int32(3))%32))), 0, 4)))
								v194 = v77 * int32(86400)
								if base.I64_extend_i32_u(v192+(v194^int32(2147483647)-v186)) < v124 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
									return int32(0)
								} else {
									v207 = v188
									v208 = v124 + base.I64_extend_i32_u(v194)
									v211 = v170 << (uint(int32(3)) % 32)
									v212 = v207 + v211
									v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
									if v213 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
										v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 8)))
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
										v221 = v219 + v211
										v222 = v218
									} else {
										v221 = v212
										v222 = v208
									}
									v225 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))))
									v226 = v222 + base.I64_extend_i32_u(v186) - v225
									if base.Ui64(int64(2147483648)) <= base.Ui64(v226) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
										v232 = int64(0)
									} else {
										v232 = v226
									}
									return base.I32_wrap_i64(v232)
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
							return int32(0)
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
						return int32(0)
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
					return int32(0)
				}
			}
		}
	}
}
func F__ZNK12Write_record19get_last_unique_keyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	v6 = int32(64)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4)))
	if v8 != int32(1) {
		v84 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v84 & int32(65535)
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 260, 4)))
	if v13 == int32(0) {
		v84 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v17&int32(16) != 0 {
		v84 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(644))), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v24&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v63 = v22*v40 + v13 - v40
	v64 = int32(1) - v22
	goto L18
L6:
	;
	v45 = v22*v31 + v23 - v31
	v46 = int32(1) - v22
	goto L12
L7:
	;
	if v22 == int32(0) {
		v84 = v6
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v22 == int32(0) {
		v84 = v6
		goto L1
	} else {
		goto L11
	}
L10:
	;
	v31 = int32(120)
	goto L6
L11:
	;
	v40 = int32(120)
	goto L5
L12:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v50&int32(1) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v84 = int32(0) - v46
	goto L1
L14:
	;
	v57 = int32(1)
	v58 = v46 + v57
	if v58 != v57 {
		v45 = v45 - int32(120)
		v46 = v58
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v84 = v6
	goto L1
L18:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v68&int32(1) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v84 = int32(0) - v64
	goto L1
L20:
	;
	v75 = int32(1)
	v76 = v64 + v75
	if v76 != v75 {
		v63 = v63 - int32(120)
		v64 = v76
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	v84 = v6
	goto L1
}
func F__ZNK12dict_table_t17rename_tablespaceEN3st_4spanIKcEEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int64
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int64
	_ = v312
	var v318 int32
	_ = v318
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v16 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return v318
L2:
	;
	v318 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v23 = v21 & int32(64)
	if v23 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v106 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v26 = v24 + v25
	if v25 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v98 = int32(0)
	v101 = F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m, v98, l1, int32(1), v98)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L27
	} else {
		goto L33
	}
L9:
	;
	v60 = F_strlen(m, v20)
	mBase = m.M
	v67 = v60 + int32(1)
	goto L20
L10:
	;
	v50 = v24
	goto L9
L11:
	;
	goto L12
L12:
	;
	v33 = v26
	goto L13
L13:
	;
	v41 = v33 - int32(1)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v42 == int32(47) {
		v50 = v33
		goto L9
	} else {
		goto L15
	}
L14:
	;
	v50 = v24
	goto L9
L15:
	;
	if base.Ui32(v24) < base.Ui32(v41) {
		v33 = v41
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v83 = v26 - v50
	v85 = v83 + int32(6)
	v87 = F___wrap_malloc(m, v82+v85)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	if v79 != 0 {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	goto L18
L20:
	;
	v69 = int32(0)
	if v67 == v69 {
		v79 = v69
		goto L19
	} else {
		goto L22
	}
L21:
	;
	v79 = v74
	goto L19
L22:
	;
	v73 = v67 - int32(1)
	v74 = v73 + v20
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v75 != int32(47) {
		v67 = v73
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v82 = v79 - v20
	goto L17
L25:
	;
	goto L26
L26:
	;
	v81 = F_strlen(m, v20)
	mBase = m.M
	v82 = v81
	goto L17
L27:
	;
	return int32(0)
L28:
	;
	if v82 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryCopy(m, v87, v20, v82)
	goto L31
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v83
	v96 = F_snprintf(m, v87+v82, v85, int32(8693267), v14)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v106 = v87
	goto L5
L33:
	;
	v106 = v101
	goto L5
L34:
	;
	if v106 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L35:
	;
	v299 = int32(13)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	if v120 == int32(0) {
		v143 = v119
		v144 = v120
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v144-v143 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L39:
	;
	goto L38
L40:
	;
	if v119 != v120 {
		v143 = v119
		v144 = v120
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v124 = int32(1)
	v128 = v106 + v124
	v129 = v20 + v124
	goto L42
L42:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	if v133 == int32(0) {
		v143 = v132
		v144 = v133
		goto L39
	} else {
		goto L44
	}
L43:
	;
	v143 = v132
	v144 = v133
	goto L39
L44:
	;
	v136 = int32(1)
	if v132 == v133 {
		v128 = v128 + v136
		v129 = v129 + v136
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v299 = int32(0)
	goto L34
L47:
	;
	goto L48
L48:
	;
	if v23 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	goto L53
L50:
	;
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = v151
	v155 = F__ZN14RemoteDatafile16create_link_fileEN3st_4spanIKcEEPS2_(m, v14+int32(24), v106)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L27
	} else {
		goto L51
	}
L51:
	;
	if v155 == int32(0) {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v299 = int32(39)
	goto L34
L53:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v162 = v160 + int32(96)
	v165 = F___pthread_rwlock_trywrlock(m, v162)
	mBase = m.M
	if v165 != int32(10) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v234 = m.G1
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(4))), 0, 4)))
	goto L81
L56:
	;
	goto L54
L57:
	;
	goto L56
L58:
	;
	v170 = int32(-100)
	goto L59
L59:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	if v172 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v185 = F___pthread_rwlock_trywrlock(m, v162)
	mBase = m.M
	if v185 != int32(10) {
		goto L57
	} else {
		goto L67
	}
L61:
	;
	goto L60
L62:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	if v175 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v176 = base.AtomicFence(m)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	if v177 == int32(0) {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	if v180 != 0 {
		goto L61
	} else {
		goto L65
	}
L65:
	;
	v181 = base.AtomicFence(m)
	v183 = v170 + int32(2)
	if v183 != 0 {
		v170 = v183
		goto L59
	} else {
		goto L66
	}
L66:
	;
	goto L61
L67:
	;
	goto L68
L68:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	if v191 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L57
L70:
	;
	v225 = F___pthread_rwlock_trywrlock(m, v162)
	mBase = m.M
	if v225 == int32(10) {
		goto L68
	} else {
		goto L80
	}
L71:
	;
	goto L72
L72:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	v201 = base.AtomicRmwCmpxchg32(m, v162, int32(4), v197, v197+int32(1))
	if v197 != v201 {
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v204 = v191 | int32(-2147483648)
	v206 = base.AtomicRmwCmpxchg32(m, v162, int32(0), v191, v204)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 8, 4)))
	v208 = F___timedwait(m, v162, v204)
	mBase = m.M
	goto L75
L74:
	;
	goto L73
L75:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	v216 = base.AtomicRmwCmpxchg32(m, v162, int32(4), v212, v212-int32(1))
	if v212 != v216 {
		goto L75
	} else {
		goto L77
	}
L76:
	;
	if v208 == int32(0) {
		goto L70
	} else {
		goto L78
	}
L77:
	;
	goto L76
L78:
	;
	if v208 != int32(27) {
		goto L57
	} else {
		goto L79
	}
L79:
	;
	goto L70
L80:
	;
	goto L69
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 128, 4))) = v237
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v241 = F__ZN11fil_space_t6renameEPKcbb(m, v239, v106, int32(1), l2)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L27
	} else {
		goto L82
	}
L82:
	;
	if v23 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	if v241 != 0 {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L85
L85:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 128, 4))) = int32(0)
	goto L91
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v249
	F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE(m, v14+int32(16))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L27
	} else {
		goto L90
	}
L87:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v249 = v244
	v250 = v243
	goto L86
L88:
	;
	goto L89
L89:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v246 = F_strlen(m, v245)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v245
	v249 = v245
	v250 = v246
	goto L86
L90:
	;
	goto L85
L91:
	;
	v263 = v259 + int32(96)
	goto L95
L92:
	;
	v299 = v241
	goto L34
L94:
	;
	goto L92
L95:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v275 = int32(1)
	v279 = v274 & int32(2147483647)
	if v279 != v275 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	if v286 != 0 {
		goto L104
	} else {
		goto L105
	}
L97:
	;
	v282 = v274 - v275
	goto L99
L98:
	;
	v282 = int32(0)
	goto L99
L99:
	;
	if v279 != int32(2147483647) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v286 = v282
	goto L102
L101:
	;
	v286 = int32(0)
	goto L102
L102:
	;
	v288 = base.AtomicRmwCmpxchg32(m, v263, int32(0), v274, v286)
	if v288 != v274 {
		goto L95
	} else {
		goto L103
	}
L103:
	;
	goto L96
L104:
	;
	goto L94
L105:
	;
	v290 = int32(0)
	if base.B2i32(v273 == v290)&base.B2i32(v290 <= v274) != 0 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	F___wasilibc_futex_wake_wasix(m, v263, v279)
	mBase = m.M
	goto L104
L107:
	;
	v318 = v299
	goto L1
L108:
	;
	F_dlfree(m, v106)
	mBase = m.M
	goto L107
L109:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v305 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v309 = F_malloc_usable_size(m, v106)
	mBase = m.M
	v312 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v309))
	goto L108
}
func F__ZNK13cmp_item_real7compareEPK8cmp_item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v7 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.F64_lt(v6, v7) != 0 {
		v10 = int32(-1)
	} else {
		v10 = base.F64_ne(v6, v7)
	}
	return v10
}
func F__ZNK13st_select_lex16semijoin_enabledEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	if v4 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4)))
		if v6 != 0 {
			v51 = int32(0)
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 136, 4)))
			if v7 != 0 {
				v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 1))))
				if v8&int32(128) == int32(0) {
					v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27752444, 0, 1))))
					if v14 != int32(1) {
						v36 = int32(0)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 140, 4)))
						if v37 == v36 {
							v51 = v36
						} else {
							v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1865, 1))))
							v51 = int32(base.Ui32(v43&int32(32)) >> (uint(int32(5)) % 32))
						}
					} else {
						v19 = v4
						for {
							v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
							v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 1))))
							if v21&int32(128) == int32(0) {
								v19 = v20
								continue
							} else {
								break
							}
							break
						}
						v28 = v20
						v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 1))))
						if v30&int32(128) != 0 {
							v51 = int32(1)
						} else {
							v36 = int32(0)
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 140, 4)))
							if v37 == v36 {
								v51 = v36
							} else {
								v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1865, 1))))
								v51 = int32(base.Ui32(v43&int32(32)) >> (uint(int32(5)) % 32))
							}
						}
					}
				} else {
					v28 = v4
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 1))))
					if v30&int32(128) != 0 {
						v51 = int32(1)
					} else {
						v36 = int32(0)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 140, 4)))
						if v37 == v36 {
							v51 = v36
						} else {
							v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1865, 1))))
							v51 = int32(base.Ui32(v43&int32(32)) >> (uint(int32(5)) % 32))
						}
					}
				}
			} else {
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1865, 1))))
				v51 = int32(base.Ui32(v43&int32(32)) >> (uint(int32(5)) % 32))
			}
		}
		return v51
	} else {
		v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1865, 1))))
		return int32(base.Ui32(v53&int32(32)) >> (uint(int32(5)) % 32))
	}
}
func F__ZNK13st_select_lex27subquery_strategies_allowedEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 148, 4)))
		if v4 != 0 {
			v16 = v4
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1864, 4)))
			v7 = int32(8)
			v16 = int32(base.Ui32(v6)>>(uint(v7)%32))&v7 | int32(base.Ui32(v6)>>(uint(int32(10))%32))&int32(4)
		}
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1864, 4)))
		v7 = int32(8)
		v16 = int32(base.Ui32(v6)>>(uint(v7)%32))&v7 | int32(base.Ui32(v6)>>(uint(int32(10))%32))&int32(4)
	}
	return v16
}
func F__ZNK14Rows_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	return base.B2i32(v2 != int32(0))
}
func F__ZNK14Sql_cmd_delete16sql_command_codeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v4 != 0 {
		v5 = int32(71)
	} else {
		v5 = int32(7)
	}
	return v5
}
func F__ZNK14sp_instr_cpush14get_expr_queryEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int64
	_ = v157
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4)))
	v5 = int32(8742425)
	goto L4
L1:
	;
	v81 = int32(8735884)
	goto L25
L2:
	;
	if v49-v51 != 0 {
		v80 = v4
		goto L1
	} else {
		goto L19
	}
L4:
	;
	goto L5
L5:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if v12 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v49 = F_tolower(m, v47)
	mBase = m.M
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	v51 = F_tolower(m, v50)
	mBase = m.M
	goto L2
L7:
	;
	v17 = v4 + int32(1)
	v18 = v5
	v19 = int32(2)
	v20 = v12
	goto L10
L8:
	;
	v39 = v5
	goto L9
L9:
	;
	v45 = v39
	v47 = int32(0)
	goto L6
L10:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v22 == int32(0) {
		v45 = v18
		v47 = v20
		goto L6
	} else {
		goto L12
	}
L11:
	;
	v39 = v34
	goto L9
L12:
	;
	if v19 == int32(0) {
		v45 = v18
		v47 = v20
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v20 != v22 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v28 = F_tolower(m, v20)
	mBase = m.M
	v29 = F_tolower(m, v22)
	mBase = m.M
	if v28 != v29 {
		v45 = v18
		v47 = v20
		goto L6
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v31 = int32(1)
	v34 = v18 + v31
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v35 != 0 {
		v17 = v17 + v31
		v18 = v34
		v19 = v19 - v31
		v20 = v35
		goto L10
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	goto L11
L19:
	;
	v59 = m.G1
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(372))), 0, 4)))
	goto L20
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2484, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 3, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v66)), 1, 1))))
	if v68&int32(8) == int32(0) {
		v80 = v65
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v73 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v65 + v73
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v76 - v73
	return
L22:
	;
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v157
	return
L23:
	;
	if v125-v127 != 0 {
		goto L22
	} else {
		goto L40
	}
L25:
	;
	goto L26
L26:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v88 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v125 = F_tolower(m, v123)
	mBase = m.M
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	v127 = F_tolower(m, v126)
	mBase = m.M
	goto L23
L28:
	;
	v89 = int32(1)
	v93 = v80 + v89
	v94 = v81
	v95 = v89
	v96 = v88
	goto L31
L29:
	;
	v115 = v81
	goto L30
L30:
	;
	v121 = v115
	v123 = int32(0)
	goto L27
L31:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	if v98 == int32(0) {
		v121 = v94
		v123 = v96
		goto L27
	} else {
		goto L33
	}
L32:
	;
	v115 = v110
	goto L30
L33:
	;
	if v95 == int32(0) {
		v121 = v94
		v123 = v96
		goto L27
	} else {
		goto L34
	}
L34:
	;
	if v96 != v98 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v104 = F_tolower(m, v96)
	mBase = m.M
	v105 = F_tolower(m, v98)
	mBase = m.M
	if v104 != v105 {
		v121 = v94
		v123 = v96
		goto L27
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v107 = int32(1)
	v110 = v94 + v107
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v111 != 0 {
		v93 = v93 + v107
		v94 = v110
		v95 = v95 - v107
		v96 = v111
		goto L31
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	goto L32
L40:
	;
	v135 = m.G1
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(372))), 0, 4)))
	goto L41
L41:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2484, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 2, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v142)), 1, 1))))
	if v144&int32(8) == int32(0) {
		goto L22
	} else {
		goto L42
	}
L42:
	;
	v149 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v141 + v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v152 - v149
	return
}
func F__ZNK16Lex_cast_type_st29create_typecast_item_or_errorEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	v7 = m.G0
	v9 = v7 - int32(688)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v12
	v14 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = v14
	v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if v18&int32(32) != 0 {
		v21 = int64(4294967296)
	} else {
		v21 = v17
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 8))) = v21
	v25 = int32(1)
	v26 = int32(base.Ui32(v18)>>(uint(int32(4))%32)) & v25
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 57, 1))) = uint8(v26)
	v31 = int32(base.Ui32(v18)>>(uint(int32(3))%32)) & v25
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 1))) = uint8(v31)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 528, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v11, l1, l2, v9+int32(32))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		return int32(0)
	} else {
		if v37 == int32(0) {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = base.I64_rotl(v44, int64(32))
			v54 = F_my_snprintf(m, v9+int32(560), int32(128), int32(8874301), v9+int32(16))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
				v59 = v9 + int32(36)
				v61 = int32(512)
				base.MemoryFill(m, v59, int32(0), v61)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4))) = v57
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 552, 4))) = v54
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(16060348)
				v68 = v9 + int32(560)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 548, 4))) = v68
				v73 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v59, v61, v68, v54, v57)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v59
					F_my_error(m, int32(4162), int32(0), v9)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(688)
						return v37
					}
				}
			}
		} else {
			m.G0 = v9 + int32(688)
			return v37
		}
	}
}
func F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v6 == v4 {
		v62 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v62
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v9 == int32(0) {
		v62 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	if v17 == int32(0) {
		v40 = v16
		v41 = v17
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v41-v40 != 0 {
		v62 = v4
		goto L1
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	if v16 != v17 {
		v40 = v16
		v41 = v17
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v25 = v6 + int32(1)
	v26 = l0 + int32(13)
	goto L8
L8:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v30 == int32(0) {
		v40 = v29
		v41 = v30
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v40 = v29
	v41 = v30
	goto L5
L10:
	;
	v33 = int32(1)
	if v29 == v30 {
		v25 = v25 + v33
		v26 = v26 + v33
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v50 = l0 + int32(1041)
	v51 = F_strlen(m, v50)
	mBase = m.M
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v44), base.I32_wrap_i64(int64(base.Ui64(v44)>>(uint(int64(32))%64))), v50, v51, int32(0))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v62 = base.B2i32(v56 == int32(0))
	goto L1
}
func F__ZNK16sp_instr_freturn10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	return base.B2i32(v2 == int32(0))
}
func F__ZNK18Sp_handler_package14show_create_spEP3THDP6StringRK25st_mysql_const_lex_stringS6_S6_S6_S6_RK14st_sp_chisticsRK6AUTHID14DDL_options_sty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v144 int32
	_ = v144
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = l11
	goto L2
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
	m.G0 = v17 + int32(16)
	return v144
L2:
	;
	v23 = F__ZN6String6appendEPKcm(m, l2, int32(8927713), int32(7))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v144 = v128
	goto L1
L4:
	;
	v134 = int32(m.ExcTag)
	v135 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v19
	{
		m.ExcTag = uint32(v134)
		m.ExcVals[0] = uint64(v135)
		m.ExcPending = 1
	}
	goto L53
L5:
	;
	v25 = int32(1)
	if v23 != 0 {
		v144 = v25
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if l10&int32(16) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v30 = F__ZN6String6appendEPKcm(m, l2, int32(8927900), int32(11))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v34 = F__Z14append_definerP3THDP6StringPK25st_mysql_const_lex_stringS5_(m, l1, l2, l9, l9+int32(8))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	if v30 != 0 {
		v144 = v25
		goto L1
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	if v34 != 0 {
		v144 = v25
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
	m.T0[v39].(func(*base.Module, int32, int32))(m, v17+int32(4), l0)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v44 = F__ZN6String6appendEPKcm(m, l2, v42, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	if v44 != 0 {
		v144 = v25
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v46 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 1))) = uint8(v46)
	v51 = F__ZN6String6appendEPKcm(m, l2, v17+int32(13), int32(1))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	if v51 != 0 {
		v144 = v25
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if l10&int32(2) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v63 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v59 = F__ZN6String6appendEPKcm(m, l2, int32(8927036), int32(14))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	if v59 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v144 = v25
	goto L1
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v65 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v64, v63)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v79 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v77, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L4
	} else {
		goto L32
	}
L26:
	;
	if v65 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v144 = int32(1)
	goto L1
L28:
	;
	goto L29
L29:
	;
	v68 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 1))) = uint8(v68)
	v70 = int32(1)
	v74 = F__ZN6String6appendEPKcm(m, l2, v17+int32(14), v70)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	if v74 != 0 {
		v144 = v70
		goto L1
	} else {
		goto L31
	}
L31:
	;
	goto L25
L32:
	;
	if v79 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v144 = int32(1)
	goto L1
L34:
	;
	goto L35
L35:
	;
	v82 = m.G0
	v84 = v82 - int32(16)
	m.G0 = v84
	v86 = int32(1)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
	if v87 == v86 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	m.G0 = v84 + int32(16)
	v118 = int32(1)
	if v114 != 0 {
		v144 = v118
		goto L1
	} else {
		goto L49
	}
L37:
	;
	v92 = F__ZN6String6appendEPKcm(m, l2, int32(8939877), int32(25))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 4)))
	if v94 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	if v92 != 0 {
		v114 = v86
		goto L36
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v114 = int32(0)
	goto L36
L43:
	;
	goto L44
L44:
	;
	v100 = F__ZN6String6appendEPKcm(m, l2, int32(8926931), int32(12))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L45
	}
L45:
	;
	if v100 != 0 {
		v114 = v86
		goto L36
	} else {
		goto L46
	}
L46:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 4)))
	F__Z16append_unescapedP6StringPKcmb(m, l2, v102, v103, int32(0))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L4
	} else {
		goto L47
	}
L47:
	;
	v107 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 15, 1))) = uint8(v107)
	v112 = F__ZN6String6appendEPKcm(m, l2, v84+int32(15), int32(1))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L48
	}
L48:
	;
	v114 = v112
	goto L36
L49:
	;
	v119 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v119)
	v124 = F__ZN6String6appendEPKcm(m, l2, v17+int32(15), int32(1))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L4
	} else {
		goto L50
	}
L50:
	;
	if v124 != 0 {
		v144 = v118
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	v128 = F__ZN6String6appendEPKcm(m, l2, v126, v127)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L4
	} else {
		goto L52
	}
L52:
	;
	goto L3
L53:
	;
	return int32(0)
}
func F__ZNK19Gtid_list_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	return base.B2i32(v2 != int32(0))
}
func F__ZNK19Row_definition_list9deep_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59 int32
	_ = v59
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63 int32
	_ = v63
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	v8 = m.G0
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(12))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v11 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v11
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = v31
	v37 = v30
	goto L13
L11:
	;
	goto L12
L12:
	;
	return v11
L13:
	;
	goto L15
L14:
	;
	goto L12
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v41 = F_alloc_root(m, v39, int32(136))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v41 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	return int32(0)
L21:
	;
	goto L22
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v53
	v55 = int32(24)
	v59 = int32(8)
	v63 = int32(44)
	base.Simd_p_fx306(m, v34, v41)
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 8))) = v67
	v69 = int32(60)
	base.Simd_p_fx114(m, v34, v41)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 84, 4))) = v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 76, 4))) = v75
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4)))
	if v73 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v80 = v77
	goto L25
L24:
	;
	v80 = v41 + int32(76)
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 80, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 4))) = v82
	v84 = int32(96)
	base.Simd_p_fx206(m, v34, v41)
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 8))) = v88
	v90 = int32(116)
	base.Simd_p_fx307(m, v34, v41)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 132, 4))) = v94
	goto L26
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v98 = F_alloc_root(m, v96, int32(8))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v98 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L5
	} else {
		goto L30
	}
L29:
	;
	goto L27
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v109 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v109
	return v109
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(18586424)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v98
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v119
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v121 + int32(1)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	if v126 != 0 {
		v34 = v126
		v37 = v125
		goto L13
	} else {
		goto L34
	}
L34:
	;
	goto L14
}
func F__ZNK20Explain_table_access16fill_key_len_strEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v243 int64
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int64
	_ = v276
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int64
	_ = v286
	var v291 int32
	_ = v291
	var v297 int64
	_ = v297
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v408 int64
	_ = v408
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	if v13 == int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v146 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v17 = base.I64_extend_i32_u(v13)
	v23 = m.G0
	v25 = v23 - int32(80)
	if int64(0) <= v17 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v129 = F__ZN6String6appendEPKcm(m, l1, v11, v123-v11)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L24
	} else {
		goto L25
	}
L4:
	;
	goto L3
L5:
	;
	v44 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 1))) = uint8(v44)
	v47 = v25 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v17) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	if v17 != int64(0) {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L6
L9:
	;
	v38 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v38)
	v123 = v11 + int32(1)
	goto L4
L10:
	;
	v110 = v11 - int32(1)
	v111 = v102
	goto L21
L11:
	;
	v50 = v17
	v53 = v47
	goto L14
L12:
	;
	v71 = v17
	v74 = v47
	goto L13
L13:
	;
	v81 = base.I32_wrap_i64(v71)
	v82 = v74
	goto L18
L14:
	;
	v58 = v53 - int32(1)
	v60 = base.I64_div_u_s(v50, int64(10))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v50+v60*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v65)
	if base.Ui64(int64(21474836479)) < base.Ui64(v50) {
		v50 = v60
		v53 = v58
		goto L14
	} else {
		goto L16
	}
L15:
	;
	if base.Ui64(v50) < base.Ui64(int64(10)) {
		v102 = v58
		goto L10
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v71 = v60
	v74 = v58
	goto L13
L18:
	;
	v87 = v82 - int32(1)
	v89 = base.I32_div_u_s(v81, int32(10))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v89*int32(246)+v81)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v95)
	if base.Ui32(int32(9)) < base.Ui32(v81) {
		v81 = v89
		v82 = v87
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v102 = v87
	goto L10
L20:
	;
	goto L19
L21:
	;
	v115 = int32(1)
	v116 = v110 + v115
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v117)
	if v117 != 0 {
		v110 = v116
		v111 = v111 + v115
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v123 = v116
	goto L4
L23:
	;
	goto L22
L24:
	;
	return
L25:
	;
	if base.Ui32(int32(3)) < base.Ui32(v16-int32(14)) {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v135 == int32(14) {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v138 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 95, 1))) = uint8(v138)
	v143 = F__ZN6String6appendEPKcm(m, l1, v11+int32(95), int32(1))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	goto L1
L29:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v240 == int32(16) {
		goto L61
	} else {
		goto L62
	}
L30:
	;
	v149 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 2))) = uint16(v149)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v11 + int32(22)
	goto L33
L31:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))))
	if v222 != int32(1) {
		goto L29
	} else {
		goto L55
	}
L32:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v210 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v167)), 0, 1))) = uint8(v210)
	if v162 != 0 {
		goto L52
	} else {
		goto L53
	}
L33:
	;
	F__ZN20Explain_quick_select13print_key_lenEP6String(m, v146, v11)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v182 != 0 {
		goto L31
	} else {
		goto L51
	}
L35:
	;
	v188 = int32(m.ExcTag)
	v189 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))))
	if v192 == int32(1) {
		goto L43
	} else {
		goto L44
	}
L36:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v162 == int32(0) {
		goto L31
	} else {
		goto L37
	}
L37:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v167 = v166 + v162
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v167) < base.Ui32(v168) {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v170) <= base.Ui32(int32(4095)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v176 = v170<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v176
	v178 = v176
	goto L41
L40:
	;
	v178 = v170
	goto L41
L41:
	;
	v182 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v178+v167)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	goto L34
L43:
	;
	v195 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v195)
	goto L46
L44:
	;
	goto L45
L45:
	;
	{
		m.ExcTag = uint32(v188)
		m.ExcVals[0] = uint64(v189)
		m.ExcPending = 1
	}
	goto L24
L46:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	F_my_free(m, v197)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L45
L48:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L24
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	goto L32
L52:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v212+v213, v165, v162)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v216 + v162
	goto L31
L55:
	;
	v225 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v225)
	goto L56
L56:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	F_my_free(m, v227)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L29
L58:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L24
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	v243 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))))
	v249 = m.G0
	v251 = v249 - int32(80)
	if int64(0) <= v243 {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	goto L63
L63:
	;
	if l2 != 0 {
		goto L86
	} else {
		goto L87
	}
L64:
	;
	v355 = F__ZN6String6appendEPKcm(m, l1, v11, v349-v11)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L24
	} else {
		goto L85
	}
L65:
	;
	goto L64
L66:
	;
	v270 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 64, 1))) = uint8(v270)
	v273 = v251 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v243) {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	if v243 != int64(0) {
		goto L66
	} else {
		goto L70
	}
L68:
	;
	goto L67
L70:
	;
	v264 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v264)
	v349 = v11 + int32(1)
	goto L65
L71:
	;
	v336 = v11 - int32(1)
	v337 = v328
	goto L82
L72:
	;
	v276 = v243
	v279 = v273
	goto L75
L73:
	;
	v297 = v243
	v300 = v273
	goto L74
L74:
	;
	v307 = base.I32_wrap_i64(v297)
	v308 = v300
	goto L79
L75:
	;
	v284 = v279 - int32(1)
	v286 = base.I64_div_u_s(v276, int64(10))
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v276+v286*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))) = uint8(v291)
	if base.Ui64(int64(21474836479)) < base.Ui64(v276) {
		v276 = v286
		v279 = v284
		goto L75
	} else {
		goto L77
	}
L76:
	;
	if base.Ui64(v276) < base.Ui64(int64(10)) {
		v328 = v284
		goto L71
	} else {
		goto L78
	}
L77:
	;
	goto L76
L78:
	;
	v297 = v286
	v300 = v284
	goto L74
L79:
	;
	v313 = v308 - int32(1)
	v315 = base.I32_div_u_s(v307, int32(10))
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v315*int32(246)+v307)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v321)
	if base.Ui32(int32(9)) < base.Ui32(v307) {
		v307 = v315
		v308 = v313
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v328 = v313
	goto L71
L81:
	;
	goto L80
L82:
	;
	v341 = int32(1)
	v342 = v336 + v341
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))) = uint8(v343)
	if v343 != 0 {
		v336 = v342
		v337 = v337 + v341
		goto L82
	} else {
		goto L84
	}
L83:
	;
	v349 = v342
	goto L65
L84:
	;
	goto L83
L85:
	;
	goto L63
L86:
	;
	m.G0 = v11 + int32(96)
	return
L87:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	if v357 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v360 = int32(124)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v360)
	v363 = F__ZN6String6appendEPKcm(m, l1, v11, int32(1))
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L24
	} else {
		goto L89
	}
L89:
	;
	v365 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v11 + int32(22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 2))) = uint16(v365)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(274877906944)
	goto L92
L90:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))))
	if v443 != int32(1) {
		goto L86
	} else {
		goto L114
	}
L91:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v430 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+v385)), 0, 1))) = uint8(v430)
	if v380 != 0 {
		goto L111
	} else {
		goto L112
	}
L92:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	F__ZN20Explain_quick_select13print_key_lenEP6String(m, v377, v11)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v400 != 0 {
		goto L90
	} else {
		goto L110
	}
L94:
	;
	v407 = int32(m.ExcTag)
	v408 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))))
	if v411 == int32(1) {
		goto L102
	} else {
		goto L103
	}
L95:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v380 == int32(0) {
		goto L90
	} else {
		goto L96
	}
L96:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v385 = v384 + v380
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v385) < base.Ui32(v386) {
		goto L91
	} else {
		goto L97
	}
L97:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v390) <= base.Ui32(int32(4095)) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v396 = v390<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v396
	v398 = v396
	goto L100
L99:
	;
	v398 = v390
	goto L100
L100:
	;
	v400 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v385+v398)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L94
	} else {
		goto L101
	}
L101:
	;
	goto L93
L102:
	;
	v414 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v414)
	goto L105
L103:
	;
	goto L104
L104:
	;
	{
		m.ExcTag = uint32(v407)
		m.ExcVals[0] = uint64(v408)
		m.ExcPending = 1
	}
	goto L24
L105:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	F_my_free(m, v416)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L104
L107:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L24
	} else {
		goto L109
	}
L108:
	;
	goto L106
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	goto L91
L111:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v432+v433, v383, v380)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v436 + v380
	goto L90
L114:
	;
	v446 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v446)
	goto L115
L115:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	F_my_free(m, v448)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L86
L117:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L24
	} else {
		goto L119
	}
L118:
	;
	goto L116
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK21Optimizer_hint_parser13Semijoin_hint19resolve_for_qb_nameEP13Parse_contextbPK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	v8 = F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m, l1, l3, int32(7), l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			return int32(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 4)))
			if v16 != 0 {
				v88 = int32(0)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v89, int32(4219), int32(7), l2, l3, v88, v88, l0)
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					return int32(0)
				} else {
					v100 = v88
					return v100
				}
			} else {
				v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
				if v17&int64(128) != int64(0) {
					v88 = int32(0)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v89, int32(4219), int32(7), l2, l3, v88, v88, l0)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						return int32(0)
					} else {
						v100 = v88
						return v100
					}
				} else {
					v22 = int64(128)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v17 | v22
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
					if l2 != 0 {
						v30 = v22
					} else {
						v30 = int64(0)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v25&int64(-129) | v30
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					if v33 != int32(18586424) {
						v38 = v33
						for {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
							v45 = v43 - int32(269)
							if base.Ui32(v45) <= base.Ui32(int32(3)) {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4)))
								v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45<<(uint(int32(1))%32))), 17040656, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4))) = v48 | v51
							} else {
							}
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							if v54 != int32(18586424) {
								v38 = v54
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					if v63 == int32(18586424) {
						v100 = v8
					} else {
						v68 = v63
						for {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
							v75 = v73 - int32(269)
							if base.Ui32(v75) <= base.Ui32(int32(3)) {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4)))
								v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(1))%32))), 17040656, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4))) = v78 | v81
							} else {
							}
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
							if v84 != int32(18586424) {
								v68 = v84
								continue
							} else {
								break
							}
							break
						}
						v100 = v8
					}
					return v100
				}
			}
		}
	}
}
func F__ZNK21Optimizer_hint_parser23Max_execution_time_hint11append_argsEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v6 = m.G0
	v8 = v6 - int32(528)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v13 = v8 + int32(4)
	v15 = int32(512)
	base.MemoryFill(m, v13, int32(0), v15)
	v17 = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 520, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 516, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16060348)
	v25 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v13, v15, v10, v11, v17)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return
	} else {
		v27 = F__ZN6String6appendEPKcm(m, l2, v13, v25)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			m.G0 = v8 + int32(528)
			return
		}
	}
}
func F__ZNK22Frame_n_rows_following29is_outside_computation_boundsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	return v2 & v3 & int32(1)
}
func F__ZNK22Qualified_column_ident9append_toEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v11, v10)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v43 = int32(1)
				m.G0 = v8 + int32(16)
				return v43
			} else {
				v17 = int32(46)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v17)
				v19 = int32(1)
				v23 = F__ZN6String6appendEPKcm(m, l2, v8+int32(14), v19)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					if v23 != 0 {
						v43 = v19
						m.G0 = v8 + int32(16)
						return v43
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v28 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v26, v27)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							if v28 != 0 {
								v43 = int32(1)
								m.G0 = v8 + int32(16)
								return v43
							} else {
								v31 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v31)
								v33 = int32(1)
								v37 = F__ZN6String6appendEPKcm(m, l2, v8+int32(15), v33)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return int32(0)
								} else {
									if v37 != 0 {
										v43 = v33
										m.G0 = v8 + int32(16)
										return v43
									} else {
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v41 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v39, v40)
										mBase = m.M
										v42 = m.ExcPending
										if v42 != 0 {
											return int32(0)
										} else {
											v43 = v41
											m.G0 = v8 + int32(16)
											return v43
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
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v28 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v26, v27)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			if v28 != 0 {
				v43 = int32(1)
				m.G0 = v8 + int32(16)
				return v43
			} else {
				v31 = int32(46)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v31)
				v33 = int32(1)
				v37 = F__ZN6String6appendEPKcm(m, l2, v8+int32(15), v33)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v37 != 0 {
						v43 = v33
						m.G0 = v8 + int32(16)
						return v43
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v41 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v39, v40)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v43 = v41
							m.G0 = v8 + int32(16)
							return v43
						}
					}
				}
			}
		}
	}
}
func F__ZNK22Sql_cmd_alter_sequence16sql_command_codeEv(m *base.Module, l0 int32) int32 {
	return int32(149)
}
func F__ZNK22Sys_var_optimizer_cost17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 float64
	_ = v9
	var v12 int32
	_ = v12
	var v15 float64
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v5+int32(1800))), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 8))) = v9
	v12 = l1 + int32(10536)
	if base.F64_gt(v9, float64(0)) != 0 {
		v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = base.F64_mul(v9, v15)
	} else {
	}
	return v12
}
func F__ZNK26Start_encryption_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	return base.B2i32(v2 == int32(1))
}
func F__ZNK28Column_definition_attributes14frm_pack_basicEPh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 2))) = uint16(v3)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v5)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v7)
	return
}
func F__ZNK29Sp_rcontext_handler_statement17get_cursor_by_refEP3THDRK16sp_rcontext_addrb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v90 int64
	_ = v90
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	v10 = l1 + int32(268)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32) int32)(m, v11, l1, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4)))
	v21 = m.G0
	v23 = v21 - int32(32)
	m.G0 = v23
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 108, 4)))
	m.T0[v28].(func(*base.Module, int32, int32, int32))(m, v23+int32(8), v19, l1)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 1))))
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v23 + int32(32)
	return v160
L5:
	;
	if l3 == int32(0) {
		v160 = int32(0)
		goto L4
	} else {
		goto L8
	}
L6:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8)))
	if base.Ui64(base.I64_extend_i32_u(v31)) <= base.Ui64(v33) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+base.I32_wrap_i64(v33)<<(uint(int32(2))%32))), 0, 4)))
	v160 = v41
	goto L4
L8:
	;
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = v126
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 1))) = uint8(v129)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 92, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32, int32, int32) int32)(m, v19, v23+int32(8), int32(1))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L1
	} else {
		goto L29
	}
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v47 = v45
	v52 = v31
	v53 = int64(0)
	goto L13
L11:
	;
	goto L12
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(0)
	v78 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 1))) = uint8(v78)
	v81 = F__Znwm(m, int32(80))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L20
	}
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 72, 4)))
	if v56 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 76, 4)))
	if v59 == int32(0) {
		v126 = v53
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v67 = v52 - int32(1)
	if v67 != 0 {
		v47 = v47 + int32(4)
		v52 = v67
		v53 = v53 + int64(1)
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L14
L20:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 1))) = uint8(v83)
	v85, v85__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v81, int32(8), v85, v85__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 1))) = uint8(v83)
	v90 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 8))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4))) = v83
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 1))) = uint8(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4))) = int32(16770344)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 8))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(17035196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v81
	v105 = F_insert_dynamic(m, v10, v23+int32(28))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v105 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	if v107 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v117 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))))
	v126 = v117 - int64(1)
	goto L9
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(80)
	F_my_error(m, int32(1037), int32(0), v23)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v160 = int32(0)
	goto L4
L28:
	;
	goto L27
L29:
	;
	if v137 != 0 {
		v160 = v129
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	v141 = v139 << (uint(int32(2)) % 32)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v142)), 0, 4)))
	v145 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 1))) = uint8(v145)
	v147, v147__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v144, int32(8), v147, v147__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 72, 8))) = int64(4294967296)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 56, 1))) = uint8(v145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 40, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 36, 4))) = l1
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v141)), 0, 4)))
	v160 = v159
	goto L4
}
func F__ZNK35Type_handler_general_purpose_string28Column_definition_bulk_alterEP17Column_definitionPK25Column_derived_attributesPK28Column_bulk_alter_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v5 == int32(0) {
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		if v8 != 0 {
			v10 = v8
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v10 = v9
		}
		if v10 == int32(18521900) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
			if v13&int32(131072) != 0 {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v5
			}
		}
	}
	return int32(0)
}
func F__ZNK38Lex_exact_charset_opt_extended_collate18find_bin_collationEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	v4 = m.G0
	v6 = v4 - int32(112)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))))
	if v9&int32(16) != 0 {
		v78 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v6 + int32(112)
	return v78
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v15 = F_get_charset_by_csname(m, v12, int32(16), int32(0))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v15 != 0 {
		v78 = v15
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(8565025)
	v26 = v6 + int32(32)
	v28 = int32(16)
	v31 = m.G0
	v33 = v31 - v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v6 + v28
	if v20 == v21 {
		v63 = v26
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v6 + int32(32)
	F_my_error(m, int32(1273), int32(0), v6)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L3
	} else {
		goto L20
	}
L7:
	;
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v68)
	goto L6
L8:
	;
	v37 = v6 + int32(96)
	v38 = v26
	v40 = v20
	goto L9
L9:
	;
	if v38 == v37 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v63 = v44
	goto L7
L11:
	;
	v63 = v37
	goto L7
L12:
	;
	goto L13
L13:
	;
	v44 = v38
	v46 = v40
	goto L15
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v58 + int32(4)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v62 != 0 {
		v38 = v44
		v40 = v62
		goto L9
	} else {
		goto L19
	}
L15:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v49)
	if v49 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v63 = v37
	goto L7
L17:
	;
	v53 = int32(1)
	v56 = v44 + v53
	if v56 != v37 {
		v44 = v56
		v46 = v46 + v53
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	goto L10
L20:
	;
	v78 = int32(0)
	goto L1
}
func F__ZNK3LEX23is_partition_managementEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4280, 4)))
	return base.B2i32(v2 == int32(3)) & base.B2i32(v5&int32(24594) != int32(0))
}
func F__ZNK3THD18convert_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	v10 = m.G0
	v12 = v10 - int32(560)
	m.G0 = v12
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v17 = v16 * l5
	v20 = F_alloc_root(m, v15, v17+v14)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v20
		if v20 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
			v71 = v14
			m.G0 = v12 + int32(560)
			return v71
		} else {
			v33 = F_my_convert_fix(m, l1, v20, v17, l3, l4, l5, l5, v12+int32(20), v12+int32(28))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v33
				v36 = int32(0)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v37)), 0, 1))) = uint8(v36)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
				if v41|v42 == v36 {
					v71 = v36
					m.G0 = v12 + int32(560)
					return v71
				} else {
					v47 = v12 + int32(36)
					v49 = int32(512)
					base.MemoryFill(m, v47, int32(0), v49)
					v51 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = v51
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = l5
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4))) = l4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(16060348)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
					v60 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v47, v49, l4, l5, v51)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v47
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v57
						F_my_error(m, int32(1300), int32(0), v12)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							v71 = int32(1)
							m.G0 = v12 + int32(560)
							return v71
						}
					}
				}
			}
		}
	}
}
func F__ZNK49Func_handler_date_add_interval_datetime_arg0_time8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8635969)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1441), v12, v8)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v21)
		m.G0 = v8 + int32(16)
		return v21
	}
}
func F__ZNK4Item10precedenceEv(m *base.Module, l0 int32) int32 {
	return int32(19)
}
func F__ZNK4Item17decimal_precisionEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 92, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 268, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32, int32) int32)(m, v5, l0)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK5Field12sort_charsetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 444, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK5Field22can_optimize_hash_joinEPK14Item_bool_funcPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 544, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNK5Field6eq_defEPKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 244, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 244, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v6 != v12 {
				v33 = v3
				return v33
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 444, 4)))
				v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 444, 4)))
					v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v17 != v21 {
							v33 = v3
							return v33
						} else {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
							v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return int32(0)
							} else {
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 152, 4)))
								v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									v33 = base.B2i32(v26 == v30)
									return v33
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK5Field7key_cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 268, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNK5Field9real_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 236, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v4)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__ZNK5Float9to_stringEP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 float32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v4 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, base.F64_promote_f32(v4), l2, int32(18522012), int32(0))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZNK5Inet69to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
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
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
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
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v344 int32
	_ = v344
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v20, v20__h = base.Simd_p_fx338(m, l0, v14, 0x0, 0x0)
	v24 = base.Simd_p_i16x8_extract_lane_u(v20, v20__h, v3)
	if base.Simd_p_i16x8_extract_lane_u(v20, v20__h, int32(1)) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Simd_p_i16x8_extract_lane_u(v20, v20__h, int32(2)) != 0 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v27 = int32(-1)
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
	v38 = v24 & int32(65535)
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v30 = v27
	goto L7
L6:
	;
	v30 = int32(0)
	goto L7
L7:
	;
	v31 = int32(-1)
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v34 = v31
	goto L10
L9:
	;
	v34 = int32(1)
	goto L10
L10:
	;
	v44 = v27
	v46 = v31
	v47 = v30
	v48 = v34
	goto L1
L11:
	;
	v39 = int32(1)
	goto L13
L12:
	;
	v39 = int32(2)
	goto L13
L13:
	;
	v42 = int32(-1)
	v44 = v39
	v46 = base.B2i32(v38 != int32(0))
	v47 = v42
	v48 = v42
	goto L1
L14:
	;
	if base.Simd_p_i16x8_extract_lane_u(v20, v20__h, int32(3)) != 0 {
		goto L32
	} else {
		goto L33
	}
L15:
	;
	if v46 < int32(0) {
		v67 = v44
		v68 = v48
		v70 = v47
		v71 = int32(-1)
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v59 = int32(1)
	v63 = base.B2i32(int32(0) <= v46)
	if int32(0) <= v46 {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	v54 = base.B2i32(v48 < v44)
	if v48 < v44 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v55 = v46
	goto L21
L20:
	;
	v55 = v47
	goto L21
L21:
	;
	if v48 < v44 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v56 = v44
	goto L24
L23:
	;
	v56 = v48
	goto L24
L24:
	;
	v57 = int32(-1)
	v67 = v57
	v68 = v56
	v70 = v55
	v71 = v57
	goto L14
L25:
	;
	v64 = v44 + v59
	goto L27
L26:
	;
	v64 = v59
	goto L27
L27:
	;
	if int32(0) <= v46 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v66 = v46
	goto L30
L29:
	;
	v66 = int32(2)
	goto L30
L30:
	;
	v67 = v64
	v68 = v48
	v70 = v47
	v71 = v66
	goto L14
L31:
	;
	if base.Simd_p_i16x8_extract_lane_u(v20, v20__h, int32(4)) != 0 {
		goto L49
	} else {
		goto L50
	}
L32:
	;
	if v71 < int32(0) {
		v90 = v67
		v91 = v68
		v93 = v70
		v94 = int32(-1)
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v82 = int32(1)
	v86 = base.B2i32(int32(0) <= v71)
	if int32(0) <= v71 {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v77 = base.B2i32(v68 < v67)
	if v68 < v67 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v78 = v71
	goto L38
L37:
	;
	v78 = v70
	goto L38
L38:
	;
	if v68 < v67 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v79 = v67
	goto L41
L40:
	;
	v79 = v68
	goto L41
L41:
	;
	v80 = int32(-1)
	v90 = v80
	v91 = v79
	v93 = v78
	v94 = v80
	goto L31
L42:
	;
	v87 = v67 + v82
	goto L44
L43:
	;
	v87 = v82
	goto L44
L44:
	;
	if int32(0) <= v71 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v89 = v71
	goto L47
L46:
	;
	v89 = int32(3)
	goto L47
L47:
	;
	v90 = v87
	v91 = v68
	v93 = v70
	v94 = v89
	goto L31
L48:
	;
	v119 = base.Simd_p_i16x8_extract_lane_u(v20, v20__h, int32(5))
	if v119 != 0 {
		goto L66
	} else {
		goto L67
	}
L49:
	;
	if v94 < int32(0) {
		v113 = v90
		v114 = v91
		v116 = v93
		v117 = int32(-1)
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v105 = int32(1)
	v109 = base.B2i32(int32(0) <= v94)
	if int32(0) <= v94 {
		goto L59
	} else {
		goto L60
	}
L52:
	;
	v100 = base.B2i32(v91 < v90)
	if v91 < v90 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v101 = v94
	goto L55
L54:
	;
	v101 = v93
	goto L55
L55:
	;
	if v91 < v90 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v102 = v90
	goto L58
L57:
	;
	v102 = v91
	goto L58
L58:
	;
	v103 = int32(-1)
	v113 = v103
	v114 = v102
	v116 = v101
	v117 = v103
	goto L48
L59:
	;
	v110 = v90 + v105
	goto L61
L60:
	;
	v110 = v105
	goto L61
L61:
	;
	if int32(0) <= v94 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v112 = v94
	goto L64
L63:
	;
	v112 = int32(4)
	goto L64
L64:
	;
	v113 = v110
	v114 = v91
	v116 = v93
	v117 = v112
	goto L48
L65:
	;
	if base.Simd_p_i16x8_extract_lane_u(v20, v20__h, int32(6)) != 0 {
		goto L83
	} else {
		goto L84
	}
L66:
	;
	if v117 < int32(0) {
		v136 = v113
		v137 = v114
		v139 = v116
		v140 = int32(-1)
		goto L65
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v128 = int32(1)
	v132 = base.B2i32(int32(0) <= v117)
	if int32(0) <= v117 {
		goto L76
	} else {
		goto L77
	}
L69:
	;
	v123 = base.B2i32(v114 < v113)
	if v114 < v113 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v124 = v117
	goto L72
L71:
	;
	v124 = v116
	goto L72
L72:
	;
	if v114 < v113 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v125 = v113
	goto L75
L74:
	;
	v125 = v114
	goto L75
L75:
	;
	v126 = int32(-1)
	v136 = v126
	v137 = v125
	v139 = v124
	v140 = v126
	goto L65
L76:
	;
	v133 = v113 + v128
	goto L78
L77:
	;
	v133 = v128
	goto L78
L78:
	;
	if int32(0) <= v117 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v135 = v117
	goto L81
L80:
	;
	v135 = int32(5)
	goto L81
L81:
	;
	v136 = v133
	v137 = v114
	v139 = v116
	v140 = v135
	goto L65
L82:
	;
	if base.Simd_p_i16x8_extract_lane_u(v20, v20__h, int32(7)) != 0 {
		goto L100
	} else {
		goto L101
	}
L83:
	;
	if v140 < int32(0) {
		v159 = v136
		v160 = v137
		v162 = v139
		v163 = int32(-1)
		goto L82
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v151 = int32(1)
	v155 = base.B2i32(int32(0) <= v140)
	if int32(0) <= v140 {
		goto L93
	} else {
		goto L94
	}
L86:
	;
	v146 = base.B2i32(v137 < v136)
	if v137 < v136 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v147 = v140
	goto L89
L88:
	;
	v147 = v139
	goto L89
L89:
	;
	if v137 < v136 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v148 = v136
	goto L92
L91:
	;
	v148 = v137
	goto L92
L92:
	;
	v149 = int32(-1)
	v159 = v149
	v160 = v148
	v162 = v147
	v163 = v149
	goto L82
L93:
	;
	v156 = v136 + v151
	goto L95
L94:
	;
	v156 = v151
	goto L95
L95:
	;
	if int32(0) <= v140 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v158 = v140
	goto L98
L97:
	;
	v158 = int32(6)
	goto L98
L98:
	;
	v159 = v156
	v160 = v137
	v162 = v139
	v163 = v158
	goto L82
L99:
	;
	v190 = base.B2i32(v183 < v182) & base.B2i32(int32(0) <= v186)
	if v190 != 0 {
		goto L116
	} else {
		goto L117
	}
L100:
	;
	if v163 < int32(0) {
		v182 = v159
		v183 = v160
		v185 = v162
		v186 = int32(-1)
		goto L99
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v174 = int32(1)
	v178 = base.B2i32(int32(0) <= v163)
	if int32(0) <= v163 {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v169 = base.B2i32(v160 < v159)
	if v160 < v159 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v170 = v163
	goto L106
L105:
	;
	v170 = v162
	goto L106
L106:
	;
	if v160 < v159 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v171 = v159
	goto L109
L108:
	;
	v171 = v160
	goto L109
L109:
	;
	v172 = int32(-1)
	v182 = v172
	v183 = v171
	v185 = v170
	v186 = v172
	goto L99
L110:
	;
	v179 = v159 + v174
	goto L112
L111:
	;
	v179 = v174
	goto L112
L112:
	;
	if int32(0) <= v163 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v181 = v163
	goto L115
L114:
	;
	v181 = int32(7)
	goto L115
L115:
	;
	v182 = v179
	v183 = v160
	v185 = v162
	v186 = v181
	goto L99
L116:
	;
	v191 = v182
	goto L118
L117:
	;
	v191 = v183
	goto L118
L118:
	;
	v193 = v191 - int32(1)
	v195 = l1 + int32(40)
	if v190 != 0 {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	m.G0 = v14 - int32(-64)
	return v344
L120:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = int32(base.Ui32(v309) >> (uint(int32(24)) % 32))
	v313 = int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v309 & v313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = int32(base.Ui32(v309)>>(uint(int32(16))%32)) & v313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(base.Ui32(v309)>>(uint(int32(8))%32)) & v313
	v329 = F_my_snprintf(m, v256, v265, int32(8696093), v12+int32(-48))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L135
	} else {
		goto L150
	}
L121:
	;
	v306 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))) = uint8(v306)
	v344 = v297 - l1
	goto L119
L122:
	;
	v196 = v186
	goto L124
L123:
	;
	v196 = v185
	goto L124
L124:
	;
	if v196 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v201 = l1
	v202 = int32(0)
	goto L128
L126:
	;
	goto L127
L127:
	;
	v245 = int32(65535)
	v256 = l1
	v257 = int32(0)
	goto L139
L128:
	;
	v210 = v195 - v201
	if base.Ui32(v210) < base.Ui32(int32(5)) {
		v297 = v201
		goto L121
	} else {
		goto L130
	}
L129:
	;
	v297 = v240
	goto L121
L130:
	;
	if v202 != v196 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v237 = int32(1)
	v240 = v235 + v237
	if v236 < int32(7) {
		v201 = v240
		v202 = v236 + v237
		goto L128
	} else {
		goto L138
	}
L132:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(-16)+v202<<(uint(int32(1))%32))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v219
	v224 = F_snprintf(m, v201, v210, int32(8421963), v12+int32(-32))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	goto L134
L134:
	;
	v233 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))) = uint8(v233)
	v235 = v201
	v236 = v196 + v193
	goto L131
L135:
	;
	return int32(0)
L136:
	;
	v228 = v224 + v201
	if v202 == int32(7) {
		v297 = v228
		goto L121
	} else {
		goto L137
	}
L137:
	;
	v231 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v231)
	v235 = v228
	v236 = v202
	goto L131
L138:
	;
	goto L129
L139:
	;
	v265 = v195 - v256
	if base.Ui32(v265) < base.Ui32(int32(5)) {
		v297 = v256
		goto L121
	} else {
		goto L141
	}
L140:
	;
	v297 = v289
	goto L121
L141:
	;
	switch v257 {
	case 0:
		goto L145
	default:
		goto L143
	case 6:
		goto L144
	}
L142:
	;
	if v290 < int32(7) {
		v256 = v289
		v257 = v290 + int32(1)
		goto L139
	} else {
		goto L149
	}
L143:
	;
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(-16)+v257<<(uint(int32(1))%32))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v277
	v280 = F_snprintf(m, v256, v265, int32(8421963), v14)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L135
	} else {
		goto L147
	}
L144:
	;
	if base.B2i32(v191 == int32(5))&base.B2i32(v119&v245 == v245)|base.B2i32(v191 == int32(6)) != 0 {
		goto L120
	} else {
		goto L146
	}
L145:
	;
	v268 = int32(14906)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 2))) = uint16(v268)
	v289 = v256 + int32(2)
	v290 = v193
	goto L142
L146:
	;
	goto L143
L147:
	;
	v282 = v280 + v256
	if v257 == int32(7) {
		v297 = v282
		goto L121
	} else {
		goto L148
	}
L148:
	;
	v285 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))) = uint8(v285)
	v289 = v282 + int32(1)
	v290 = v257
	goto L142
L149:
	;
	goto L140
L150:
	;
	v344 = v329 + (v256 - l1)
	goto L119
}
func F__ZNK5TABLE14fill_item_listEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v9 == int32(0) {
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
	v14 = m.G0
	v18 = v8
	goto L4
L4:
	;
	goto L6
L5:
	;
	return base.B2i32(v25 == int32(0))
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v25 = F_alloc_root(m, v23, int32(176))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v25 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v39 = F__ZN10Item_fieldC2EP3THDP5Field(m, v25, v37, v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L5
L15:
	;
	goto L16
L16:
	;
	v41 = m.G1
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(372))), 0, 4)))
	goto L19
L17:
	;
	if v46 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L10
	} else {
		goto L21
	}
L19:
	;
	v46 = F_thd_alloc(m, v44, int32(8))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(0)
	return int32(1)
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(18586424)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v46
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v69 + int32(1)
	v74 = v18 + int32(4)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v75 != 0 {
		v18 = v74
		goto L4
	} else {
		goto L25
	}
L25:
	;
	goto L14
}
func F__ZNK5TABLE39validate_default_values_of_unset_fieldsEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int64
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = v9
	v15 = v8 + int32(4)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 2))))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(base.Ui32(v21)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(base.I64_extend_i32_u(v21))%64)))&int32(1) != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v66 != 0 {
		v14 = v66
		v15 = v15 + int32(4)
		goto L4
	} else {
		goto L17
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4)))
	if v33&int32(402657280) != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 288, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4)))
	if base.Ui32(v38) < base.Ui32(v40) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v49 = F__ZN5Field34validate_value_in_record_with_warnEP3THDPKh(m, v14, l1, v37)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if base.Ui32(v42) < base.Ui32(v38) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 102, 1))))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+(v38-v40))), 0, 1))))
	if v44&v47 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	return int32(0)
L14:
	;
	if v49 == int32(0) {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 556, 4)))
	if v56 != int32(5) {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	return int32(1)
L17:
	;
	goto L5
}
func F__ZNK6Parser26Currency_with_postfix_sign13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v47 int32
	_ = v47
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int64
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v203 float64
	_ = v203
	var v208 int32
	_ = v208
	var v225, v225__h uint64
	_, _ = v225, v225__h
	v5 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v23 = F__ZNK6Parser12Postfix_sign3getEPbPN9Tokenizer2LSE(m, l1+int32(96), v17+int32(39), l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return
	} else {
		if v23 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
			v27 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v27)
			m.G0 = v17 + int32(48)
			return
		} else {
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			v31 = int64(base.Ui64(v29) >> (uint(int64(32)) % 64))
			v32 = base.I32_wrap_i64(v31)
			v33 = base.I32_wrap_i64(v29)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v34 != 0 {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if base.Ui32(int32(4)) <= base.Ui32(v34) {
					v39 = v34 & int32(-4)
					v42 = v35
					v45, v45__h = 0x0, 0x0
					v47 = v39
					for {
						v62, v62__h = base.Simd_p_fx291(m, v42, v45, v45__h, 0x2424242424242424, 0x2424242424242424, 0x100000001, 0x100000001)
						v63 = int32(4)
						v66 = v47 - v63
						if v66 != 0 {
							v42 = v42 + v63
							v45, v45__h = v62, v62__h
							v47 = v66
							continue
						} else {
							break
						}
						break
					}
					v69, v69__h = base.Simd_p_fx96(m, v62, v62__h)
					__sv1, __sv1__h = base.Simd_p_fx97(m, v69, v69__h)
					v74 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
					if v34 == v39 {
						v121 = v74
					} else {
						v83 = v74
						v85 = v39
						v94 = v85 + v35
						v98 = v34 - v85
						v99 = v83
						for {
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
							v109 = v99 + base.B2i32(v106 == int32(36))
							v110 = int32(1)
							v113 = v98 - v110
							if v113 != 0 {
								v94 = v94 + v110
								v98 = v113
								v99 = v109
								continue
							} else {
								break
							}
							break
						}
						v121 = v109
					}
				} else {
					v83 = v5
					v85 = v5
					v94 = v85 + v35
					v98 = v34 - v85
					v99 = v83
					for {
						v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
						v109 = v99 + base.B2i32(v106 == int32(36))
						v110 = int32(1)
						v113 = v98 - v110
						if v113 != 0 {
							v94 = v94 + v110
							v98 = v113
							v99 = v109
							continue
						} else {
							break
						}
						break
					}
					v121 = v109
				}
				if v121 != 0 {
					if v31 == int64(0) {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
						v208 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
						v225, v225__h = base.Simd_p_fx302(m, v17, l0)
						m.G0 = v17 + int32(48)
						return
					} else {
						v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
						if v162 != int32(36) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
							v208 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
							v225, v225__h = base.Simd_p_fx302(m, v17, l0)
							m.G0 = v17 + int32(48)
							return
						} else {
							v165 = int32(1)
							v177 = v33 + v165
							v179 = v32 - v165
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v179
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v177
							v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v185
							v187 = int32(16)
							F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v17+v187, l1+v187, v17+int32(8), l3)
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								return
							} else {
								v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
								if v195 != 0 {
									v225, v225__h = base.Simd_p_fx302(m, v17, l0)
								} else {
									v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 39, 1))))
									if v196&int32(1) == int32(0) {
										v225, v225__h = base.Simd_p_fx302(m, v17, l0)
									} else {
										v201 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v201)
										v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_neg(v203)
									}
								}
								m.G0 = v17 + int32(48)
								return
							}
						}
					}
				} else {
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					if v142 != 0 {
						if v31 == int64(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
							v208 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
							v225, v225__h = base.Simd_p_fx302(m, v17, l0)
							m.G0 = v17 + int32(48)
							return
						} else {
							v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
							if v162 != int32(36) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
								v208 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
								v225, v225__h = base.Simd_p_fx302(m, v17, l0)
								m.G0 = v17 + int32(48)
								return
							} else {
								v165 = int32(1)
								v177 = v33 + v165
								v179 = v32 - v165
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v179
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v177
								v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v185
								v187 = int32(16)
								F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v17+v187, l1+v187, v17+int32(8), l3)
								mBase = m.M
								v194 = m.ExcPending
								if v194 != 0 {
									return
								} else {
									v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
									if v195 != 0 {
										v225, v225__h = base.Simd_p_fx302(m, v17, l0)
									} else {
										v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 39, 1))))
										if v196&int32(1) == int32(0) {
											v225, v225__h = base.Simd_p_fx302(m, v17, l0)
										} else {
											v201 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v201)
											v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
											*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_neg(v203)
										}
									}
									m.G0 = v17 + int32(48)
									return
								}
							}
						}
					} else {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
						if v143 == int32(0) {
							v177 = v33
							v179 = v32
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v179
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v177
							v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v185
							v187 = int32(16)
							F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v17+v187, l1+v187, v17+int32(8), l3)
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								return
							} else {
								v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
								if v195 != 0 {
									v225, v225__h = base.Simd_p_fx302(m, v17, l0)
								} else {
									v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 39, 1))))
									if v196&int32(1) == int32(0) {
										v225, v225__h = base.Simd_p_fx302(m, v17, l0)
									} else {
										v201 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v201)
										v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_neg(v203)
									}
								}
								m.G0 = v17 + int32(48)
								return
							}
						} else {
							if v31 == int64(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
								v208 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
								v225, v225__h = base.Simd_p_fx302(m, v17, l0)
								m.G0 = v17 + int32(48)
								return
							} else {
								v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
								if v162 != int32(36) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
									v208 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
									v225, v225__h = base.Simd_p_fx302(m, v17, l0)
									m.G0 = v17 + int32(48)
									return
								} else {
									v165 = int32(1)
									v177 = v33 + v165
									v179 = v32 - v165
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v179
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v177
									v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v185
									v187 = int32(16)
									F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v17+v187, l1+v187, v17+int32(8), l3)
									mBase = m.M
									v194 = m.ExcPending
									if v194 != 0 {
										return
									} else {
										v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
										if v195 != 0 {
											v225, v225__h = base.Simd_p_fx302(m, v17, l0)
										} else {
											v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 39, 1))))
											if v196&int32(1) == int32(0) {
												v225, v225__h = base.Simd_p_fx302(m, v17, l0)
											} else {
												v201 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v201)
												v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
												*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_neg(v203)
											}
										}
										m.G0 = v17 + int32(48)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				if v142 != 0 {
					if v31 == int64(0) {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
						v208 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
						v225, v225__h = base.Simd_p_fx302(m, v17, l0)
						m.G0 = v17 + int32(48)
						return
					} else {
						v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
						if v162 != int32(36) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
							v208 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
							v225, v225__h = base.Simd_p_fx302(m, v17, l0)
							m.G0 = v17 + int32(48)
							return
						} else {
							v165 = int32(1)
							v177 = v33 + v165
							v179 = v32 - v165
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v179
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v177
							v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v185
							v187 = int32(16)
							F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v17+v187, l1+v187, v17+int32(8), l3)
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								return
							} else {
								v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
								if v195 != 0 {
									v225, v225__h = base.Simd_p_fx302(m, v17, l0)
								} else {
									v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 39, 1))))
									if v196&int32(1) == int32(0) {
										v225, v225__h = base.Simd_p_fx302(m, v17, l0)
									} else {
										v201 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v201)
										v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_neg(v203)
									}
								}
								m.G0 = v17 + int32(48)
								return
							}
						}
					}
				} else {
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
					if v143 == int32(0) {
						v177 = v33
						v179 = v32
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v179
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v177
						v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v185
						v187 = int32(16)
						F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v17+v187, l1+v187, v17+int32(8), l3)
						mBase = m.M
						v194 = m.ExcPending
						if v194 != 0 {
							return
						} else {
							v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
							if v195 != 0 {
								v225, v225__h = base.Simd_p_fx302(m, v17, l0)
							} else {
								v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 39, 1))))
								if v196&int32(1) == int32(0) {
									v225, v225__h = base.Simd_p_fx302(m, v17, l0)
								} else {
									v201 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v201)
									v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_neg(v203)
								}
							}
							m.G0 = v17 + int32(48)
							return
						}
					} else {
						if v31 == int64(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
							v208 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
							v225, v225__h = base.Simd_p_fx302(m, v17, l0)
							m.G0 = v17 + int32(48)
							return
						} else {
							v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
							if v162 != int32(36) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
								v208 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v208)
								v225, v225__h = base.Simd_p_fx302(m, v17, l0)
								m.G0 = v17 + int32(48)
								return
							} else {
								v165 = int32(1)
								v177 = v33 + v165
								v179 = v32 - v165
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v179
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v177
								v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v185
								v187 = int32(16)
								F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v17+v187, l1+v187, v17+int32(8), l3)
								mBase = m.M
								v194 = m.ExcPending
								if v194 != 0 {
									return
								} else {
									v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
									if v195 != 0 {
										v225, v225__h = base.Simd_p_fx302(m, v17, l0)
									} else {
										v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 39, 1))))
										if v196&int32(1) == int32(0) {
											v225, v225__h = base.Simd_p_fx302(m, v17, l0)
										} else {
											v201 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v201)
											v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
											*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_neg(v203)
										}
									}
									m.G0 = v17 + int32(48)
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK6st_key18actual_rec_per_keyEj(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if v3 == int32(1) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+l1<<(uint(int32(3))%32))), 0, 8)))
		return base.F64_div(base.F64_convert_i64_u(v11), float64(100000))
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v16 == int32(0) {
			return float64(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+l1<<(uint(int32(2))%32))), 0, 4)))
			return base.F64_convert_i32_u(v24)
		}
	}
}
func F__ZNK6st_key22rec_per_key_null_awareEjj(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v4&l2 != 0 {
		return float64(1)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
		if v8 == int32(1) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+l1<<(uint(int32(3))%32))), 0, 8)))
			return base.F64_div(base.F64_convert_i64_u(v16), float64(100000))
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			if v21 == int32(0) {
				return float64(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+l1<<(uint(int32(2))%32))), 0, 4)))
				return base.F64_convert_i32_u(v29)
			}
		}
	}
}
func F__ZNK7SEL_ARG19number_of_eq_groupsEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	v3 = int32(0)
	v11 = l1 - int32(1)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if base.Ui32(v11) < base.Ui32(v12) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v16 != int32(3) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(-1)
L5:
	;
	goto L6
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v21 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v24 = l0
	goto L10
L8:
	;
	v37 = v3
	goto L9
L9:
	;
	v46 = v37
	v48 = v3
	goto L13
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	if v31 != int32(18561072) {
		v24 = v31
		goto L10
	} else {
		goto L12
	}
L11:
	;
	v37 = v24
	goto L9
L12:
	;
	goto L11
L13:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if (v52|v53)&int32(143) != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	return v102
L15:
	;
	return int32(-1)
L16:
	;
	goto L17
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v59 == v60 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v11 == v88 {
		v101 = int32(1)
		goto L30
	} else {
		goto L31
	}
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	if v63 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v64 != v65 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v72 = int32(0)
	goto L22
L22:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 284, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32) int32)(m, v62, v59+v72, v72+v60)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	return int32(-1)
L24:
	;
	goto L25
L25:
	;
	if v64 != 0 {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v72 = int32(1)
	goto L22
L27:
	;
	return int32(0)
L28:
	;
	if v77 == int32(0) {
		goto L18
	} else {
		goto L29
	}
L29:
	;
	return int32(-1)
L30:
	;
	v102 = v101 + v48
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
	if v103 != 0 {
		v46 = v103
		v48 = v102
		goto L13
	} else {
		goto L37
	}
L31:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v90 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return int32(-1)
L33:
	;
	goto L34
L34:
	;
	v95 = F__ZNK7SEL_ARG19number_of_eq_groupsEj(m, v90, l1)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L27
	} else {
		goto L35
	}
L35:
	;
	if int32(0) <= v95 {
		v101 = v95
		goto L30
	} else {
		goto L36
	}
L36:
	;
	return int32(-1)
L37:
	;
	goto L14
}
func F__ZNK7handler10table_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3<<(uint(int32(2))%32))), 27460256, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	return v7
}
func F__ZNK7handler28check_if_updates_are_ignoredEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v10 == v3 {
		v36 = v3
		m.G0 = v8 + int32(16)
		return v36
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10446, 1))))
		if v15&int32(1) == int32(0) {
			v36 = v3
			m.G0 = v8 + int32(16)
			return v36
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4)))
			if v20 == int32(0) {
				v36 = v3
				m.G0 = v8 + int32(16)
				return v36
			} else {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 9, 1))))
				if v23&int32(64) == int32(0) {
					v36 = v3
					m.G0 = v8 + int32(16)
					return v36
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l1
					F_my_error(m, int32(4168), int32(1024), v8)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v36 = int32(1)
						m.G0 = v8 + int32(16)
						return v36
					}
				}
			}
		}
	}
}
func F__ZNK7handler29max_supported_key_part_lengthEv(m *base.Module, l0 int32) int32 {
	return int32(255)
}
func F__ZNK8Geometry9is_closedEPi(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(-1)
}
func F__ZNK8Sql_path21try_resolve_in_schemaEP3THDRK23Lex_ident_db_normalizedP7sp_namePPK10Sp_handlerP23Database_qualified_namePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v62 int64
	_ = v62
	var v65 int64
	_ = v65
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int64
	_ = v161
	var v163 int64
	_ = v163
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v216 int64
	_ = v216
	var v218 int64
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int64
	_ = v239
	var v240 int64
	_ = v240
	var v243 int64
	_ = v243
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v281 int32
	_ = v281
	v7 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(48)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = F__Z22check_db_dir_existencePKc(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 != 0 {
			v281 = v7
			m.G0 = v19 + int32(48)
			return v281
		} else {
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = v26
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))))
			if v28 == int32(0) {
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8))) = v31
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v36 = v19 + int32(32)
				v37 = int32(0)
				v38 = m.G0
				v40 = v38 - int32(3744)
				m.G0 = v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = v37
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 52, 4)))
				v47 = m.T0[v46].(func(*base.Module, int32, int32) int32)(m, v34, l0)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					v49 = F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m, v47, v36)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						if v49 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = v42
							v129 = v37
							m.G0 = v40 + int32(3744)
							switch v129 + int32(1) {
							case 0:
								v281 = int32(0)
								m.G0 = v19 + int32(48)
								return v281
							case 1:
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v141 = F_strmake_root(m, v138, v139, v140)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
									v146 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
									v281 = int32(0)
									m.G0 = v19 + int32(48)
									return v281
								}
							default:
								v281 = int32(1)
								m.G0 = v19 + int32(48)
								return v281
							}
						} else {
							v52 = F__ZN15start_new_transC2EP3THD(m, v40, l0)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								base.MemoryFill(m, v40+int32(2440), int32(0), int32(1304))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2996, 4))) = int32(3)
								v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2460, 8))) = v62
								v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632664, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2484, 8))) = v65
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2468, 8))) = v65
								F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v40+int32(3196), int32(2), base.I32_wrap_i64(v62), base.I32_wrap_i64(v65), int32(3), int32(1), int32(8595252), int32(2687))
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									v107 = int32(m.ExcTag)
									v108 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v40
									F__ZN15start_new_transD2Ev(m, v52)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
									} else {
										{
											m.ExcTag = uint32(v107)
											m.ExcVals[0] = uint64(v108)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v81 = F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m, l0, v40+int32(2440))
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										v107 = int32(m.ExcTag)
										v108 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v40
										F__ZN15start_new_transD2Ev(m, v52)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
										} else {
											{
												m.ExcTag = uint32(v107)
												m.ExcVals[0] = uint64(v108)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										if v81 == int32(0) {
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2588, 4)))
											v88 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18561432), v86, int32(16768524))
											mBase = m.M
											v89 = m.ExcPending
											if v89 != 0 {
												v107 = int32(m.ExcTag)
												v108 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v40
												F__ZN15start_new_transD2Ev(m, v52)
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
												} else {
													{
														m.ExcTag = uint32(v107)
														m.ExcVals[0] = uint64(v108)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												if v88 == int32(0) {
													v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2588, 4)))
													if v95 == int32(0) {
														v103 = int32(-2)
														F__ZN15start_new_trans23restore_old_transactionEv(m, v52)
														mBase = m.M
														v105 = m.ExcPending
														if v105 != 0 {
															v107 = int32(m.ExcTag)
															v108 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v40
															F__ZN15start_new_transD2Ev(m, v52)
															mBase = m.M
															v112 = m.ExcPending
															if v112 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v107)
																	m.ExcVals[0] = uint64(v108)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = v42
															v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2420, 4)))
															if v115 != 0 {
																F__ZN15start_new_trans23restore_old_transactionEv(m, v52)
																mBase = m.M
																v117 = m.ExcPending
																if v117 != 0 {
																	m.ExcPending = 0
																	m.G0 = v40
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	F_free_root(m, v52+int32(2324), int32(0))
																	mBase = m.M
																	v122 = m.ExcPending
																	if v122 != 0 {
																		m.ExcPending = 0
																		m.G0 = v40
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v128 = m.ExcPending
																		if v128 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v129 = v103
																		m.G0 = v40 + int32(3744)
																		switch v129 + int32(1) {
																		case 0:
																			v281 = int32(0)
																			m.G0 = v19 + int32(48)
																			return v281
																		case 1:
																			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																			v141 = F_strmake_root(m, v138, v139, v140)
																			mBase = m.M
																			v142 = m.ExcPending
																			if v142 != 0 {
																				return int32(0)
																			} else {
																				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
																				v146 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
																				v281 = int32(0)
																				m.G0 = v19 + int32(48)
																				return v281
																			}
																		default:
																			v281 = int32(1)
																			m.G0 = v19 + int32(48)
																			return v281
																		}
																	}
																}
															} else {
																F_free_root(m, v52+int32(2324), int32(0))
																mBase = m.M
																v122 = m.ExcPending
																if v122 != 0 {
																	m.ExcPending = 0
																	m.G0 = v40
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v129 = v103
																	m.G0 = v40 + int32(3744)
																	switch v129 + int32(1) {
																	case 0:
																		v281 = int32(0)
																		m.G0 = v19 + int32(48)
																		return v281
																	case 1:
																		v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																		v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																		v141 = F_strmake_root(m, v138, v139, v140)
																		mBase = m.M
																		v142 = m.ExcPending
																		if v142 != 0 {
																			return int32(0)
																		} else {
																			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
																			v146 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
																			v281 = int32(0)
																			m.G0 = v19 + int32(48)
																			return v281
																		}
																	default:
																		v281 = int32(1)
																		m.G0 = v19 + int32(48)
																		return v281
																	}
																}
															}
														}
													} else {
														v99 = F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE(m, v34, v36, v95)
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
															v107 = int32(m.ExcTag)
															v108 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v40
															F__ZN15start_new_transD2Ev(m, v52)
															mBase = m.M
															v112 = m.ExcPending
															if v112 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v107)
																	m.ExcVals[0] = uint64(v108)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v101 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
															mBase = m.M
															v102 = m.ExcPending
															if v102 != 0 {
																v107 = int32(m.ExcTag)
																v108 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v40
																F__ZN15start_new_transD2Ev(m, v52)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v107)
																		m.ExcVals[0] = uint64(v108)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v103 = v99
																F__ZN15start_new_trans23restore_old_transactionEv(m, v52)
																mBase = m.M
																v105 = m.ExcPending
																if v105 != 0 {
																	v107 = int32(m.ExcTag)
																	v108 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v40
																	F__ZN15start_new_transD2Ev(m, v52)
																	mBase = m.M
																	v112 = m.ExcPending
																	if v112 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v107)
																			m.ExcVals[0] = uint64(v108)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = v42
																	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2420, 4)))
																	if v115 != 0 {
																		F__ZN15start_new_trans23restore_old_transactionEv(m, v52)
																		mBase = m.M
																		v117 = m.ExcPending
																		if v117 != 0 {
																			m.ExcPending = 0
																			m.G0 = v40
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v128 = m.ExcPending
																			if v128 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			F_free_root(m, v52+int32(2324), int32(0))
																			mBase = m.M
																			v122 = m.ExcPending
																			if v122 != 0 {
																				m.ExcPending = 0
																				m.G0 = v40
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v128 = m.ExcPending
																				if v128 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				v129 = v103
																				m.G0 = v40 + int32(3744)
																				switch v129 + int32(1) {
																				case 0:
																					v281 = int32(0)
																					m.G0 = v19 + int32(48)
																					return v281
																				case 1:
																					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																					v141 = F_strmake_root(m, v138, v139, v140)
																					mBase = m.M
																					v142 = m.ExcPending
																					if v142 != 0 {
																						return int32(0)
																					} else {
																						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
																						v146 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
																						v281 = int32(0)
																						m.G0 = v19 + int32(48)
																						return v281
																					}
																				default:
																					v281 = int32(1)
																					m.G0 = v19 + int32(48)
																					return v281
																				}
																			}
																		}
																	} else {
																		F_free_root(m, v52+int32(2324), int32(0))
																		mBase = m.M
																		v122 = m.ExcPending
																		if v122 != 0 {
																			m.ExcPending = 0
																			m.G0 = v40
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v128 = m.ExcPending
																			if v128 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			v129 = v103
																			m.G0 = v40 + int32(3744)
																			switch v129 + int32(1) {
																			case 0:
																				v281 = int32(0)
																				m.G0 = v19 + int32(48)
																				return v281
																			case 1:
																				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																				v141 = F_strmake_root(m, v138, v139, v140)
																				mBase = m.M
																				v142 = m.ExcPending
																				if v142 != 0 {
																					return int32(0)
																				} else {
																					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
																					v146 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
																					v281 = int32(0)
																					m.G0 = v19 + int32(48)
																					return v281
																				}
																			default:
																				v281 = int32(1)
																				m.G0 = v19 + int32(48)
																				return v281
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v92 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
													mBase = m.M
													v93 = m.ExcPending
													if v93 != 0 {
														v107 = int32(m.ExcTag)
														v108 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v40
														F__ZN15start_new_transD2Ev(m, v52)
														mBase = m.M
														v112 = m.ExcPending
														if v112 != 0 {
														} else {
															{
																m.ExcTag = uint32(v107)
																m.ExcVals[0] = uint64(v108)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v103 = int32(-2)
														F__ZN15start_new_trans23restore_old_transactionEv(m, v52)
														mBase = m.M
														v105 = m.ExcPending
														if v105 != 0 {
															v107 = int32(m.ExcTag)
															v108 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v40
															F__ZN15start_new_transD2Ev(m, v52)
															mBase = m.M
															v112 = m.ExcPending
															if v112 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v107)
																	m.ExcVals[0] = uint64(v108)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = v42
															v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2420, 4)))
															if v115 != 0 {
																F__ZN15start_new_trans23restore_old_transactionEv(m, v52)
																mBase = m.M
																v117 = m.ExcPending
																if v117 != 0 {
																	m.ExcPending = 0
																	m.G0 = v40
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	F_free_root(m, v52+int32(2324), int32(0))
																	mBase = m.M
																	v122 = m.ExcPending
																	if v122 != 0 {
																		m.ExcPending = 0
																		m.G0 = v40
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v128 = m.ExcPending
																		if v128 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v129 = v103
																		m.G0 = v40 + int32(3744)
																		switch v129 + int32(1) {
																		case 0:
																			v281 = int32(0)
																			m.G0 = v19 + int32(48)
																			return v281
																		case 1:
																			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																			v141 = F_strmake_root(m, v138, v139, v140)
																			mBase = m.M
																			v142 = m.ExcPending
																			if v142 != 0 {
																				return int32(0)
																			} else {
																				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
																				v146 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
																				v281 = int32(0)
																				m.G0 = v19 + int32(48)
																				return v281
																			}
																		default:
																			v281 = int32(1)
																			m.G0 = v19 + int32(48)
																			return v281
																		}
																	}
																}
															} else {
																F_free_root(m, v52+int32(2324), int32(0))
																mBase = m.M
																v122 = m.ExcPending
																if v122 != 0 {
																	m.ExcPending = 0
																	m.G0 = v40
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v129 = v103
																	m.G0 = v40 + int32(3744)
																	switch v129 + int32(1) {
																	case 0:
																		v281 = int32(0)
																		m.G0 = v19 + int32(48)
																		return v281
																	case 1:
																		v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																		v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																		v141 = F_strmake_root(m, v138, v139, v140)
																		mBase = m.M
																		v142 = m.ExcPending
																		if v142 != 0 {
																			return int32(0)
																		} else {
																			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
																			v146 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
																			v281 = int32(0)
																			m.G0 = v19 + int32(48)
																			return v281
																		}
																	default:
																		v281 = int32(1)
																		m.G0 = v19 + int32(48)
																		return v281
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v103 = int32(-2)
											F__ZN15start_new_trans23restore_old_transactionEv(m, v52)
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												v107 = int32(m.ExcTag)
												v108 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v40
												F__ZN15start_new_transD2Ev(m, v52)
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
												} else {
													{
														m.ExcTag = uint32(v107)
														m.ExcVals[0] = uint64(v108)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = v42
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2420, 4)))
												if v115 != 0 {
													F__ZN15start_new_trans23restore_old_transactionEv(m, v52)
													mBase = m.M
													v117 = m.ExcPending
													if v117 != 0 {
														m.ExcPending = 0
														m.G0 = v40
														F__ZSt9terminatev(m)
														mBase = m.M
														v128 = m.ExcPending
														if v128 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														F_free_root(m, v52+int32(2324), int32(0))
														mBase = m.M
														v122 = m.ExcPending
														if v122 != 0 {
															m.ExcPending = 0
															m.G0 = v40
															F__ZSt9terminatev(m)
															mBase = m.M
															v128 = m.ExcPending
															if v128 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v129 = v103
															m.G0 = v40 + int32(3744)
															switch v129 + int32(1) {
															case 0:
																v281 = int32(0)
																m.G0 = v19 + int32(48)
																return v281
															case 1:
																v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v141 = F_strmake_root(m, v138, v139, v140)
																mBase = m.M
																v142 = m.ExcPending
																if v142 != 0 {
																	return int32(0)
																} else {
																	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
																	v146 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
																	v281 = int32(0)
																	m.G0 = v19 + int32(48)
																	return v281
																}
															default:
																v281 = int32(1)
																m.G0 = v19 + int32(48)
																return v281
															}
														}
													}
												} else {
													F_free_root(m, v52+int32(2324), int32(0))
													mBase = m.M
													v122 = m.ExcPending
													if v122 != 0 {
														m.ExcPending = 0
														m.G0 = v40
														F__ZSt9terminatev(m)
														mBase = m.M
														v128 = m.ExcPending
														if v128 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v129 = v103
														m.G0 = v40 + int32(3744)
														switch v129 + int32(1) {
														case 0:
															v281 = int32(0)
															m.G0 = v19 + int32(48)
															return v281
														case 1:
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
															v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															v141 = F_strmake_root(m, v138, v139, v140)
															mBase = m.M
															v142 = m.ExcPending
															if v142 != 0 {
																return int32(0)
															} else {
																v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v143
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141
																v146 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
																v281 = int32(0)
																m.G0 = v19 + int32(48)
																return v281
															}
														default:
															v281 = int32(1)
															m.G0 = v19 + int32(48)
															return v281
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
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 24, 4)))
				v153 = m.T0[v152].(func(*base.Module, int32) int32)(m, v150)
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					return int32(0)
				} else {
					v155 = m.G0
					v157 = v155 - int32(48)
					m.G0 = v157
					v159 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 44, 4))) = v159
					v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 24, 8))) = v161
					v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 32, 8))) = v163
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 20, 4))) = v159
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4))) = int32(16769836)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 8))) = int64(0)
					v172 = v157 + int32(8)
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
					if v174 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4))) = v174
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v172
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
					v180 = int32(18561412)
					v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561412, 0, 4)))
					v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 76, 4)))
					v188 = m.T0[v187].(func(*base.Module, int32, int32, int32, int32) int32)(m, v180, l0, v157+int32(24), v157+int32(44))
					mBase = m.M
					v189 = m.ExcPending
					if v189 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = v177
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v192
						if v188 != 0 {
							v210 = v7
							m.G0 = v157 + int32(48)
							if v210 == int32(0) {
								v281 = int32(0)
								m.G0 = v19 + int32(48)
								return v281
							} else {
								v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v216
								v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8))) = v218
								v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
								v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4)))
								v223 = m.T0[v222].(func(*base.Module, int32) int32)(m, v220)
								mBase = m.M
								v224 = m.ExcPending
								if v224 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v223
									v226 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v226)
									v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
									v234 = v230 + v231 + int32(2)
									v235 = F_alloc_root(m, v229, v234)
									mBase = m.M
									v236 = m.ExcPending
									if v236 != 0 {
										return int32(0)
									} else {
										if v235 == int32(0) {
											v281 = v226
											m.G0 = v19 + int32(48)
											return v281
										} else {
											v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
											v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = int32(46)
											v243 = int64(32)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 8))) = base.I64_rotl(v240, v243)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.I64_rotl(v239, v243)
											v250 = F_my_snprintf(m, v235, v234, int32(8505069), v19)
											mBase = m.M
											v251 = m.ExcPending
											if v251 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v235
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v250
												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v256 = F_strmake_root(m, v229, v254, v255)
												mBase = m.M
												v257 = m.ExcPending
												if v257 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v256
													if v256 == int32(0) {
														v281 = v226
													} else {
														v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v261
														v281 = int32(0)
													}
													m.G0 = v19 + int32(48)
													return v281
												}
											}
										}
									}
								}
							}
						} else {
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 44, 4)))
							if v194 == int32(0) {
								v210 = v7
								m.G0 = v157 + int32(48)
								if v210 == int32(0) {
									v281 = int32(0)
									m.G0 = v19 + int32(48)
									return v281
								} else {
									v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v216
									v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8))) = v218
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
									v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4)))
									v223 = m.T0[v222].(func(*base.Module, int32) int32)(m, v220)
									mBase = m.M
									v224 = m.ExcPending
									if v224 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v223
										v226 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v226)
										v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
										v234 = v230 + v231 + int32(2)
										v235 = F_alloc_root(m, v229, v234)
										mBase = m.M
										v236 = m.ExcPending
										if v236 != 0 {
											return int32(0)
										} else {
											if v235 == int32(0) {
												v281 = v226
												m.G0 = v19 + int32(48)
												return v281
											} else {
												v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
												v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = int32(46)
												v243 = int64(32)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 8))) = base.I64_rotl(v240, v243)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.I64_rotl(v239, v243)
												v250 = F_my_snprintf(m, v235, v234, int32(8505069), v19)
												mBase = m.M
												v251 = m.ExcPending
												if v251 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v235
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v250
													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v256 = F_strmake_root(m, v229, v254, v255)
													mBase = m.M
													v257 = m.ExcPending
													if v257 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v256
														if v256 == int32(0) {
															v281 = v226
														} else {
															v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v261
															v281 = int32(0)
														}
														m.G0 = v19 + int32(48)
														return v281
													}
												}
											}
										}
									}
								}
							} else {
								v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 20, 4)))
								v199 = m.T0[v198].(func(*base.Module, int32) int32)(m, v194)
								mBase = m.M
								v200 = m.ExcPending
								if v200 != 0 {
									return int32(0)
								} else {
									if v199 == int32(0) {
										v210 = v7
										m.G0 = v157 + int32(48)
										if v210 == int32(0) {
											v281 = int32(0)
											m.G0 = v19 + int32(48)
											return v281
										} else {
											v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v216
											v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8))) = v218
											v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4)))
											v223 = m.T0[v222].(func(*base.Module, int32) int32)(m, v220)
											mBase = m.M
											v224 = m.ExcPending
											if v224 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v223
												v226 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v226)
												v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
												v234 = v230 + v231 + int32(2)
												v235 = F_alloc_root(m, v229, v234)
												mBase = m.M
												v236 = m.ExcPending
												if v236 != 0 {
													return int32(0)
												} else {
													if v235 == int32(0) {
														v281 = v226
														m.G0 = v19 + int32(48)
														return v281
													} else {
														v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
														v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = int32(46)
														v243 = int64(32)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 8))) = base.I64_rotl(v240, v243)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.I64_rotl(v239, v243)
														v250 = F_my_snprintf(m, v235, v234, int32(8505069), v19)
														mBase = m.M
														v251 = m.ExcPending
														if v251 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v235
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v250
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															v256 = F_strmake_root(m, v229, v254, v255)
															mBase = m.M
															v257 = m.ExcPending
															if v257 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v256
																if v256 == int32(0) {
																	v281 = v226
																} else {
																	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v261
																	v281 = int32(0)
																}
																m.G0 = v19 + int32(48)
																return v281
															}
														}
													}
												}
											}
										}
									} else {
										v205 = F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m, v199+int32(2532), l2+int32(8), v153)
										mBase = m.M
										v206 = m.ExcPending
										if v206 != 0 {
											return int32(0)
										} else {
											v210 = base.B2i32(v205 != int32(0))
											m.G0 = v157 + int32(48)
											if v210 == int32(0) {
												v281 = int32(0)
												m.G0 = v19 + int32(48)
												return v281
											} else {
												v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v216
												v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8))) = v218
												v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4)))
												v223 = m.T0[v222].(func(*base.Module, int32) int32)(m, v220)
												mBase = m.M
												v224 = m.ExcPending
												if v224 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v223
													v226 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v226)
													v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
													v234 = v230 + v231 + int32(2)
													v235 = F_alloc_root(m, v229, v234)
													mBase = m.M
													v236 = m.ExcPending
													if v236 != 0 {
														return int32(0)
													} else {
														if v235 == int32(0) {
															v281 = v226
															m.G0 = v19 + int32(48)
															return v281
														} else {
															v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
															v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = int32(46)
															v243 = int64(32)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 8))) = base.I64_rotl(v240, v243)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = base.I64_rotl(v239, v243)
															v250 = F_my_snprintf(m, v235, v234, int32(8505069), v19)
															mBase = m.M
															v251 = m.ExcPending
															if v251 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v235
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v250
																v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v256 = F_strmake_root(m, v229, v254, v255)
																mBase = m.M
																v257 = m.ExcPending
																if v257 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v256
																	if v256 == int32(0) {
																		v281 = v226
																	} else {
																		v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v261
																		v281 = int32(0)
																	}
																	m.G0 = v19 + int32(48)
																	return v281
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
}
func F__ZNK8Sql_path5printEPcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	v4 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v13 == v4 {
		v164 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v174 = v164 - base.B2i32(base.Ui32(l1) < base.Ui32(v164))
	if base.Ui32(v174) < base.Ui32(l1+l2) {
		goto L35
	} else {
		goto L36
	}
L2:
	;
	v21 = l1
	v24 = v4
	goto L3
L3:
	;
	v32 = l0 + v24<<(uint(int32(3))%32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v164 = v156
	goto L1
L5:
	;
	v35 = v32
	goto L7
L6:
	;
	v35 = int32(17040960)
	goto L7
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if base.Ui32(l2) < base.Ui32(v36+(v21+(int32(3)-l1))) {
		v164 = v21
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v40 == int32(8799276) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v158 = v24 + int32(1)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(v158) < base.Ui32(v159) {
		v21 = v156
		v24 = v158
		goto L3
	} else {
		goto L34
	}
L10:
	;
	if v36 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v50 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v50)
	v53 = v21 + int32(1)
	if v36 == int32(0) {
		v131 = v53
		goto L16
	} else {
		goto L17
	}
L13:
	;
	base.MemoryCopy(m, v21, int32(8799276), v36)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v45 = v21 + v36
	v46 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v46)
	v156 = v45 + int32(1)
	goto L9
L16:
	;
	v140 = int32(11360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 2))) = uint16(v140)
	v156 = v131 + int32(2)
	goto L9
L17:
	;
	v56 = int32(0)
	if v36 != int32(1) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v66 = v53
	v67 = v56
	goto L21
L19:
	;
	v108 = v53
	v109 = v56
	goto L20
L20:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v40)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v118)
	if v118 != int32(96) {
		goto L31
	} else {
		goto L32
	}
L21:
	;
	v75 = v67 + v40
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v76)
	if v76 != int32(96) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v36&int32(1) == int32(0) {
		v131 = v99
		goto L16
	} else {
		goto L30
	}
L23:
	;
	v86 = v66 + int32(1)
	goto L25
L24:
	;
	v82 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1, 1))) = uint8(v82)
	v86 = v66 + int32(2)
	goto L25
L25:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v89)
	if v89 != int32(96) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v99 = v86 + int32(1)
	goto L28
L27:
	;
	v95 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1, 1))) = uint8(v95)
	v99 = v86 + int32(2)
	goto L28
L28:
	;
	v101 = v67 + int32(2)
	if v36&int32(-2) != v101 {
		v66 = v99
		v67 = v101
		goto L21
	} else {
		goto L29
	}
L29:
	;
	goto L22
L30:
	;
	v108 = v99
	v109 = v101
	goto L20
L31:
	;
	v131 = v108 + int32(1)
	goto L16
L32:
	;
	goto L33
L33:
	;
	v124 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 1))) = uint8(v124)
	v131 = v108 + int32(2)
	goto L16
L34:
	;
	goto L4
L35:
	;
	v177 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))) = uint8(v177)
	goto L37
L36:
	;
	goto L37
L37:
	;
	return v174 - l1
}
func F__ZNK8ha_maria12get_row_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1480, 4)))
	if base.Ui32(v6) <= base.Ui32(int32(3)) {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16006940, 1))))
		v10 = v9
	} else {
		v10 = int32(-1)
	}
	return v10
}
func F__ZNK9Opt_hints12find_by_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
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
	var v27 int32
	_ = v27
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v8 == v3 {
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
	v16 = v3
	v17 = v3
	goto L5
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v16)), 0, 4)))
	return v49
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v16)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	return int32(0)
L8:
	;
	if v24 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 108, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v27, v24, v23, v31, v32)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v42 = v17 + int32(1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v42) < base.Ui32(v43) {
		v16 = v16 + int32(4)
		v17 = v42
		goto L5
	} else {
		goto L14
	}
L12:
	;
	if v35 == int32(0) {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L6
}
func F__ZNK9Opt_hints12ignore_printE14opt_hints_enum(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1*int32(12))), 27752362, 1))))
	return v5
}
func F__ZNK9TRP_RANGE16trace_basic_infoEP5PARAMP18Json_writer_object(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 64, 4)))
	v20 = v12 + v17*int32(120)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v22 != 0 {
		v25 = F__ZN18Json_writer_object3addEPKcS1_(m, l2, int32(8631794), int32(8570257))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			v30 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v25, int32(8421124), v20+int32(56))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				v34 = F__ZN18Json_writer_object3addEPKcy(m, v30, int32(8458825), v33)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10300, 4)))
					if v37 != 0 {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
						if v38 == int32(0) {
							v48 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v48)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16764744)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v52
							if v52 == v48 {
								v64 = v48
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v9, l1, v65, v66, v21)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									v69 = int32(m.ExcTag)
									v70 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v73 = F__ZN17Json_writer_arrayD2Ev(m, v9)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
									} else {
										{
											m.ExcTag = uint32(v69)
											m.ExcVals[0] = uint64(v70)
											m.ExcPending = 1
										}
									}
									return
								} else {
									if v64 != 0 {
										F__ZN11Json_writer9end_arrayEv(m, v64)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v9 + int32(16)
											return
										}
									} else {
										m.G0 = v9 + int32(16)
										return
									}
								}
							} else {
								v59 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8495429))
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return
								} else {
									F__ZN11Json_writer11start_arrayEv(m, v52)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return
									} else {
										v64 = v52
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v9, l1, v65, v66, v21)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											v69 = int32(m.ExcTag)
											v70 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											v73 = F__ZN17Json_writer_arrayD2Ev(m, v9)
											mBase = m.M
											v74 = m.ExcPending
											if v74 != 0 {
											} else {
												{
													m.ExcTag = uint32(v69)
													m.ExcVals[0] = uint64(v70)
													m.ExcPending = 1
												}
											}
											return
										} else {
											if v64 != 0 {
												F__ZN11Json_writer9end_arrayEv(m, v64)
												mBase = m.M
												v77 = m.ExcPending
												if v77 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v83 = m.ExcPending
													if v83 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v9 + int32(16)
													return
												}
											} else {
												m.G0 = v9 + int32(16)
												return
											}
										}
									}
								}
							}
						} else {
							v41 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v41)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16764744)
							v64 = v41
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v9, l1, v65, v66, v21)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								v69 = int32(m.ExcTag)
								v70 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v73 = F__ZN17Json_writer_arrayD2Ev(m, v9)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
								} else {
									{
										m.ExcTag = uint32(v69)
										m.ExcVals[0] = uint64(v70)
										m.ExcPending = 1
									}
								}
								return
							} else {
								if v64 != 0 {
									F__ZN11Json_writer9end_arrayEv(m, v64)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(16)
										return
									}
								} else {
									m.G0 = v9 + int32(16)
									return
								}
							}
						}
					} else {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v41)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16764744)
						v64 = v41
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v9, l1, v65, v66, v21)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							v69 = int32(m.ExcTag)
							v70 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v73 = F__ZN17Json_writer_arrayD2Ev(m, v9)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
							} else {
								{
									m.ExcTag = uint32(v69)
									m.ExcVals[0] = uint64(v70)
									m.ExcPending = 1
								}
							}
							return
						} else {
							if v64 != 0 {
								F__ZN11Json_writer9end_arrayEv(m, v64)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(16)
									return
								}
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10300, 4)))
		if v37 != 0 {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
			if v38 == int32(0) {
				v48 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v48)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16764744)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v52
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v52
				if v52 == v48 {
					v64 = v48
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v9, l1, v65, v66, v21)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						v69 = int32(m.ExcTag)
						v70 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v73 = F__ZN17Json_writer_arrayD2Ev(m, v9)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
						} else {
							{
								m.ExcTag = uint32(v69)
								m.ExcVals[0] = uint64(v70)
								m.ExcPending = 1
							}
						}
						return
					} else {
						if v64 != 0 {
							F__ZN11Json_writer9end_arrayEv(m, v64)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					}
				} else {
					v59 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8495429))
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return
					} else {
						F__ZN11Json_writer11start_arrayEv(m, v52)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return
						} else {
							v64 = v52
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v9, l1, v65, v66, v21)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								v69 = int32(m.ExcTag)
								v70 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v73 = F__ZN17Json_writer_arrayD2Ev(m, v9)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
								} else {
									{
										m.ExcTag = uint32(v69)
										m.ExcVals[0] = uint64(v70)
										m.ExcPending = 1
									}
								}
								return
							} else {
								if v64 != 0 {
									F__ZN11Json_writer9end_arrayEv(m, v64)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(16)
										return
									}
								} else {
									m.G0 = v9 + int32(16)
									return
								}
							}
						}
					}
				}
			} else {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v41)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16764744)
				v64 = v41
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v9, l1, v65, v66, v21)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					v69 = int32(m.ExcTag)
					v70 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v73 = F__ZN17Json_writer_arrayD2Ev(m, v9)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
					} else {
						{
							m.ExcTag = uint32(v69)
							m.ExcVals[0] = uint64(v70)
							m.ExcPending = 1
						}
					}
					return
				} else {
					if v64 != 0 {
						F__ZN11Json_writer9end_arrayEv(m, v64)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					} else {
						m.G0 = v9 + int32(16)
						return
					}
				}
			}
		} else {
			v41 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v41)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16764744)
			v64 = v41
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v9, l1, v65, v66, v21)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				v69 = int32(m.ExcTag)
				v70 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v73 = F__ZN17Json_writer_arrayD2Ev(m, v9)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
				} else {
					{
						m.ExcTag = uint32(v69)
						m.ExcVals[0] = uint64(v70)
						m.ExcPending = 1
					}
				}
				return
			} else {
				if v64 != 0 {
					F__ZN11Json_writer9end_arrayEv(m, v64)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v9 + int32(16)
						return
					}
				} else {
					m.G0 = v9 + int32(16)
					return
				}
			}
		}
	}
}
func F__ZNKSt16nested_exception14rethrow_nestedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = F__ZNSt13exception_ptrD2Ev(m, v6+int32(12))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		if v10 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4))) = v19
			F___cxa_increment_exception_refcount(m, v19)
			mBase = m.M
			F__ZSt17rethrow_exceptionSt13exception_ptr(m, v6+int32(8))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				v26 = int32(m.ExcTag)
				v27 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v32 = F__ZNSt13exception_ptrD2Ev(m, v6+int32(8))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
				} else {
					{
						m.ExcTag = uint32(v26)
						m.ExcVals[0] = uint64(v27)
						m.ExcPending = 1
					}
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__ZSt9terminatev(m)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}

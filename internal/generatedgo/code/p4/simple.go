package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_get_simple_key_cache_statistics(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	v4 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v4
	v6 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = v6
	v8 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v8
	v10 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8))) = v10
	v12 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8))) = v12
	v14 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8))) = v14
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8))) = v16
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 8))) = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 8))) = v20
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 8))) = v22
	return
}
func F_simple_key_cache_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v120 int32
	_ = v120
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v130 int64
	_ = v130
	var __phi130 int64
	_ = __phi130
	var v132 int32
	_ = v132
	var __phi132 int32
	_ = __phi132
	var v133 int32
	_ = v133
	var __phi133 int32
	_ = __phi133
	var v138 int32
	_ = v138
	var __phi138 int32
	_ = __phi138
	var v141 int32
	_ = v141
	var __phi141 int32
	_ = __phi141
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int64
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v192 int64
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int64
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430, v430__h uint64
	_, _ = v430, v430__h
	var v432, v432__h uint64
	_, _ = v432, v432__h
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v672 int32
	_ = v672
	var v691 int32
	_ = v691
	var v700 int32
	_ = v700
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v735 int32
	_ = v735
	var v746 int32
	_ = v746
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v829 int32
	_ = v829
	var v830, v830__h uint64
	_, _ = v830, v830__h
	var v832, v832__h uint64
	_, _ = v832, v832__h
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v868 int32
	_ = v868
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v904 int32
	_ = v904
	var v935 int32
	_ = v935
	var v950 int32
	_ = v950
	v10 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	if l8 == v10 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return v950
L2:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v860 = v858 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v860
	if v860 != 0 {
		goto L214
	} else {
		goto L215
	}
L3:
	;
	v829 = int32(168)
	base.Simd_p_fx640(m, l0, 0x1, 0x1)
	v836 = F_my_pwrite(m, l1, l5, l6, l3, int32(36))
	mBase = m.M
	v837 = m.ExcPending
	if v837 != 0 {
		goto L8
	} else {
		goto L213
	}
L4:
	;
	v42 = l0 + int32(108)
	v43 = F___pthread_mutex_lock(m, v42)
	mBase = m.M
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v44 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v25 = int32(168)
	base.Simd_p_fx640(m, l0, 0x1, 0x1)
	v32 = F_my_pwrite(m, l1, l5, l6, l3, int32(36))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v38 == int32(0) {
		goto L3
	} else {
		goto L14
	}
L8:
	;
	return int32(0)
L9:
	;
	if v32 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v950 = int32(1)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v37 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v950 = v10
	goto L1
L14:
	;
	goto L4
L15:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v120 + int32(1)
	v124 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v125 = base.I64_rem_u_s(l3, v124)
	__phi130 = l3
	__phi132 = l5
	__phi133 = l6
	__phi138 = base.I32_wrap_i64(v125)
	__phi141 = v10
	v130 = __phi130
	v132 = __phi132
	v133 = __phi133
	v138 = __phi138
	v141 = __phi141
	goto L30
L16:
	;
	goto L17
L17:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v65 != 0 {
		goto L15
	} else {
		goto L19
	}
L18:
	;
	goto L15
L19:
	;
	v66 = m.G1
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(368))), 0, 4)))
	goto L20
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v70 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v69
	goto L25
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 4))) = v69
	goto L21
L23:
	;
	goto L24
L24:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4))) = v69
	goto L21
L25:
	;
	v99 = F___pthread_cond_timedwait(m, v69+int32(4), v42, int32(0))
	mBase = m.M
	goto L27
L26:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v101 != 0 {
		goto L17
	} else {
		goto L29
	}
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 4)))
	if v100 != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L18
L30:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v145 != 0 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v672 & int32(-33)
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	if v707 != 0 {
		goto L181
	} else {
		goto L182
	}
L32:
	;
	goto L31
L33:
	;
	v700 = v133 - v153
	if v700 != 0 {
		__phi130 = v155 + base.I64_extend_i32_u(v138+v153)
		__phi132 = v132 + v153
		__phi133 = v700
		__phi138 = int32(0)
		__phi141 = v691
		v130 = __phi130
		v132 = __phi132
		v133 = __phi133
		v138 = __phi138
		v141 = __phi141
		goto L30
	} else {
		goto L179
	}
L34:
	;
	if v444&int32(1) == int32(0) {
		goto L115
	} else {
		goto L116
	}
L35:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v146 + int64(1)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v151 = v150 - v138
	if base.Ui32(v133) < base.Ui32(v151) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	if l8 == int32(0) {
		v854 = v141
		goto L2
	} else {
		goto L110
	}
L38:
	;
	v153 = v133
	goto L40
L39:
	;
	v153 = v151
	goto L40
L40:
	;
	v155 = v130 - base.I64_extend_i32_u(v138)
	v159 = F_find_key_block(m, l0, l1, v155, l4, int32(1), v21+int32(12))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L8
	} else {
		goto L41
	}
L41:
	;
	if v159 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	if l8 == int32(0) {
		v691 = v141
		goto L33
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	if v177 != int32(2) {
		goto L53
	} else {
		goto L54
	}
L45:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v165 + int64(1)
	v169 = F___pthread_mutex_unlock(m, v42)
	mBase = m.M
	v171 = F_my_pwrite(m, l1, v132, v153, v130, int32(36))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L8
	} else {
		goto L46
	}
L46:
	;
	v173 = F___pthread_mutex_lock(m, v42)
	mBase = m.M
	if v171 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v175 = int32(1)
	goto L49
L48:
	;
	v175 = v141
	goto L49
L49:
	;
	v691 = v175
	goto L33
L50:
	;
	if v351&int32(256) == int32(0) {
		v444 = v351
		goto L34
	} else {
		goto L97
	}
L51:
	;
	v347 = v330 | int32(512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v347
	v351 = v347
	goto L50
L52:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	v330 = v327
	goto L51
L53:
	;
	v181 = v176 | int32(512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v181
	if v177 != int32(1) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	if v176&int32(1) != 0 {
		v351 = v176
		goto L50
	} else {
		goto L87
	}
L56:
	;
	v351 = v181
	goto L50
L57:
	;
	goto L58
L58:
	;
	if v176&int32(1) != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v351 = v181
	goto L50
L60:
	;
	goto L61
L61:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v138 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if base.Ui32(v187) <= base.Ui32(v153) {
		v351 = v181
		goto L50
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v192 + int64(1)
	v196 = F___pthread_mutex_unlock(m, v42)
	mBase = m.M
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 12, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 32, 4)))
	if base.Ui32(v138+v153) < base.Ui32(v187) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L64
L66:
	;
	v202 = v187
	goto L68
L67:
	;
	v202 = v138
	goto L68
L68:
	;
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 8)))
	v205 = F_my_pread(m, v198, v199, v202, v203, int32(0))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L8
	} else {
		goto L69
	}
L69:
	;
	v207 = F___pthread_mutex_lock(m, v42)
	mBase = m.M
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	if base.Ui32(v205) < base.Ui32(v138) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v215 = v208 | int32(1)
	goto L72
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 40, 4))) = v205
	v215 = v208 | int32(2)
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v215
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4)))
	if v217 == int32(0) {
		v330 = v215
		goto L51
	} else {
		goto L73
	}
L73:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 84, 4)))
	v223 = v220
	goto L74
L74:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 84, 4)))
	v240 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 84, 4))) = v240
	v243 = v223 + int32(4)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	if v245 == v240 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4))) = int32(0)
	goto L52
L76:
	;
	if v223 != v217 {
		v223 = v239
		goto L74
	} else {
		goto L86
	}
L77:
	;
	v249 = F___private_cond_signal(m, v243, int32(1))
	mBase = m.M
	goto L76
L78:
	;
	goto L79
L79:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
	if v250 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v252 = v223 + int32(12)
	goto L83
L81:
	;
	goto L82
L82:
	;
	goto L76
L83:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v259 = base.AtomicRmwCmpxchg32(m, v252, int32(0), v255, v255+int32(1))
	if v255 != v259 {
		goto L83
	} else {
		goto L85
	}
L84:
	;
	F___wasilibc_futex_wake_wasix(m, v252, int32(1))
	mBase = m.M
	goto L82
L85:
	;
	goto L84
L86:
	;
	goto L75
L87:
	;
	v274 = m.G1
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(368))), 0, 4)))
	goto L88
L88:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4)))
	if v278 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4))) = v277
	goto L93
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 84, 4))) = v277
	goto L89
L91:
	;
	goto L92
L92:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 84, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 84, 4))) = v277
	goto L89
L93:
	;
	v307 = F___pthread_cond_timedwait(m, v277+int32(4), v42, int32(0))
	mBase = m.M
	goto L95
L94:
	;
	goto L52
L95:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 84, 4)))
	if v308 != 0 {
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	goto L98
L98:
	;
	v389 = m.G1
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+int32(368))), 0, 4)))
	goto L100
L99:
	;
	v444 = v424
	goto L34
L100:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 24, 4)))
	if v393 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 24, 4))) = v392
	goto L105
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 84, 4))) = v392
	goto L101
L103:
	;
	goto L104
L104:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 84, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 84, 4))) = v392
	goto L101
L105:
	;
	v422 = F___pthread_cond_timedwait(m, v392+int32(4), v42, int32(0))
	mBase = m.M
	goto L107
L106:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	if v424&int32(256) != 0 {
		goto L98
	} else {
		goto L109
	}
L107:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 84, 4)))
	if v423 != 0 {
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	goto L99
L110:
	;
	v429 = int32(168)
	base.Simd_p_fx640(m, l0, 0x1, 0x1)
	v435 = F___pthread_mutex_unlock(m, v42)
	mBase = m.M
	v437 = F_my_pwrite(m, l1, v132, v133, v130, int32(36))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L8
	} else {
		goto L111
	}
L111:
	;
	v439 = F___pthread_mutex_lock(m, v42)
	mBase = m.M
	if v437 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v441 = int32(1)
	goto L114
L113:
	;
	v441 = v141
	goto L114
L114:
	;
	v854 = v441
	goto L2
L115:
	;
	v464 = F___pthread_mutex_unlock(m, v42)
	mBase = m.M
	if v153 != 0 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	v471 = v469 & int32(32)
	if l8 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 32, 4)))
	base.MemoryCopy(m, v465+v138, v132, v153)
	goto L120
L119:
	;
	goto L120
L120:
	;
	v468 = F___pthread_mutex_lock(m, v42)
	mBase = m.M
	goto L117
L121:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v554&int32(-515) | int32(2)
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 36, 4)))
	if base.Ui32(v138) < base.Ui32(v560) {
		goto L143
	} else {
		goto L144
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v539
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v544 + v542
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v547 + v542
	goto L121
L123:
	;
	if v471 == int32(0) {
		goto L121
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	if v471 != 0 {
		goto L121
	} else {
		goto L136
	}
L126:
	;
	if v138 != 0 {
		goto L121
	} else {
		goto L127
	}
L127:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v153) < base.Ui32(v476) {
		goto L121
	} else {
		goto L128
	}
L128:
	;
	v479 = v159 + int32(8)
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 12, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	if v483 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 12, 4))) = v482
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
	v487 = v485
	goto L131
L130:
	;
	v487 = int32(0)
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 4))) = v487
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v496 = v489 + (v490-int32(1))&v481<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4))) = v496
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4))) = v498
	if v498 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 12, 4))) = v479
	goto L134
L133:
	;
	goto L134
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4))) = v159
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	if v502&int32(32) == int32(0) {
		goto L121
	} else {
		goto L135
	}
L135:
	;
	v539 = v502 & int32(-33)
	v542 = int32(-1)
	goto L122
L136:
	;
	v511 = v159 + int32(8)
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	if v513 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 12, 4))) = v512
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	v517 = v515
	goto L139
L138:
	;
	v517 = int32(0)
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v517
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 12, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v528 = v519 + v521&(v522-int32(1))<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4))) = v528
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4))) = v530
	if v530 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 12, 4))) = v511
	goto L142
L141:
	;
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4))) = v159
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	v539 = v534 | int32(32)
	v542 = int32(1)
	goto L122
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 36, 4))) = v138
	goto L145
L144:
	;
	goto L145
L145:
	;
	v563 = v138 + v153
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 40, 4)))
	if base.Ui32(v564) < base.Ui32(v563) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 40, 4))) = v563
	goto L148
L147:
	;
	goto L148
L148:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4)))
	if v567 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 84, 4)))
	v571 = v568
	goto L152
L150:
	;
	goto L151
L151:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 24, 4)))
	v641 = v639 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 24, 4))) = v641
	if v641 != 0 {
		goto L165
	} else {
		goto L166
	}
L152:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 84, 4)))
	v588 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 84, 4))) = v588
	v591 = v571 + int32(4)
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
	if v593 == v588 {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4))) = int32(0)
	goto L151
L154:
	;
	if v571 != v567 {
		v571 = v587
		goto L152
	} else {
		goto L164
	}
L155:
	;
	v597 = F___private_cond_signal(m, v591, int32(1))
	mBase = m.M
	goto L154
L156:
	;
	goto L157
L157:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 12, 4)))
	if v598 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v600 = v571 + int32(12)
	goto L161
L159:
	;
	goto L160
L160:
	;
	goto L154
L161:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 4)))
	v607 = base.AtomicRmwCmpxchg32(m, v600, int32(0), v603, v603+int32(1))
	if v603 != v607 {
		goto L161
	} else {
		goto L163
	}
L162:
	;
	F___wasilibc_futex_wake_wasix(m, v600, int32(1))
	mBase = m.M
	goto L160
L163:
	;
	goto L162
L164:
	;
	goto L153
L165:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	if v672&int32(1) != 0 {
		goto L32
	} else {
		goto L178
	}
L166:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 64, 4)))
	if v643 == int32(0) {
		goto L165
	} else {
		goto L167
	}
L167:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 4)))
	if v647 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	goto L165
L169:
	;
	v651 = F___private_cond_signal(m, v643, int32(1))
	mBase = m.M
	goto L168
L170:
	;
	goto L171
L171:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 12, 4)))
	if v652 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v654 = v643 + int32(8)
	goto L175
L173:
	;
	goto L174
L174:
	;
	goto L168
L175:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 4)))
	v661 = base.AtomicRmwCmpxchg32(m, v654, int32(0), v657, v657+int32(1))
	if v657 != v661 {
		goto L175
	} else {
		goto L177
	}
L176:
	;
	F___wasilibc_futex_wake_wasix(m, v654, int32(1))
	mBase = m.M
	goto L174
L177:
	;
	goto L176
L178:
	;
	F_unreg_request_1(m, l0, v159, int32(1))
	mBase = m.M
	v691 = v141
	goto L33
L179:
	;
	v854 = v691
	goto L2
L180:
	;
	v854 = int32(1)
	goto L2
L181:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v708 | int32(8)
	v712 = F__my_thread_var(m)
	mBase = m.M
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 24, 4)))
	if v714 != 0 {
		goto L184
	} else {
		goto L185
	}
L182:
	;
	goto L183
L183:
	;
	F_unreg_request_1(m, l0, v159, int32(0))
	mBase = m.M
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	if v746&int32(128) != 0 {
		goto L190
	} else {
		goto L191
	}
L184:
	;
	v718 = v712 + int32(4)
	goto L187
L185:
	;
	goto L186
L186:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v735 & int32(-9)
	goto L183
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 64, 4))) = v718
	v725 = F_pthread_cond_wait(m, v718, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 64, 4))) = int32(0)
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 24, 4)))
	if v729 != 0 {
		goto L187
	} else {
		goto L189
	}
L188:
	;
	goto L186
L189:
	;
	goto L188
L190:
	;
	goto L180
L191:
	;
	if v746&int32(1) == int32(0) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v159 == v753 {
		goto L196
	} else {
		goto L197
	}
L193:
	;
	goto L194
L194:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 48, 4)))
	if v774 == int32(1) {
		goto L203
	} else {
		goto L204
	}
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = int32(0)
	goto L194
L196:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L195
L197:
	;
	goto L198
L198:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 4, 4))) = v757
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 4))) = v759
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v159 == v761 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v763
	goto L201
L200:
	;
	goto L201
L201:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v765 != v159 {
		goto L195
	} else {
		goto L202
	}
L202:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v767
	goto L195
L203:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v777 - int32(1)
	goto L205
L204:
	;
	goto L205
L205:
	;
	v781 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 48, 4))) = v781
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	if v785 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 12, 4))) = v784
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	v788 = v787
	goto L208
L207:
	;
	v788 = v781
	goto L208
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 4))) = v788
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4)))
	F_unlink_hash_1(m, l0, v790)
	mBase = m.M
	v792 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 4))) = v792
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 40, 8))) = int64(0)
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 36, 4))) = v796
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v798
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v159
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v801 + int32(1)
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 24, 4)))
	if v805 == v792 {
		goto L190
	} else {
		goto L209
	}
L209:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 84, 4)))
	v811 = v808
	goto L210
L210:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 84, 4))) = int32(0)
	v819 = F_pthread_cond_signal(m, v811+int32(4))
	mBase = m.M
	if v811 != v805 {
		v811 = v814
		goto L210
	} else {
		goto L212
	}
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 24, 4))) = int32(0)
	goto L190
L212:
	;
	goto L211
L213:
	;
	v950 = base.B2i32(v836 != int32(0))
	goto L1
L214:
	;
	v935 = F___pthread_mutex_unlock(m, v42)
	mBase = m.M
	v950 = v854
	goto L1
L215:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v862 == int32(0) {
		goto L214
	} else {
		goto L216
	}
L216:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 84, 4)))
	v868 = v865
	goto L217
L217:
	;
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 84, 4)))
	v885 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 84, 4))) = v885
	v888 = v868 + int32(4)
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 0, 4)))
	if v890 == v885 {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
	goto L214
L219:
	;
	if v868 != v862 {
		v868 = v884
		goto L217
	} else {
		goto L229
	}
L220:
	;
	v894 = F___private_cond_signal(m, v888, int32(1))
	mBase = m.M
	goto L219
L221:
	;
	goto L222
L222:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 12, 4)))
	if v895 != 0 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v897 = v868 + int32(12)
	goto L226
L224:
	;
	goto L225
L225:
	;
	goto L219
L226:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4)))
	v904 = base.AtomicRmwCmpxchg32(m, v897, int32(0), v900, v900+int32(1))
	if v900 != v904 {
		goto L226
	} else {
		goto L228
	}
L227:
	;
	F___wasilibc_futex_wake_wasix(m, v897, int32(1))
	mBase = m.M
	goto L225
L228:
	;
	goto L227
L229:
	;
	goto L218
}
func F_simple_raw_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = int32(0)
	if v4 == v5 {
		v29 = v5
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v29
L2:
	;
	goto L1
L3:
	;
	v10 = l1
	v11 = l2
	v12 = v4
	goto L4
L4:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v16 == v17 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v29 = v16 - v17
	goto L2
L6:
	;
	v19 = int32(1)
	v24 = v12 - v19
	if v24 != 0 {
		v10 = v10 + v19
		v11 = v11 + v19
		v12 = v24
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v29 = v5
	goto L2
}

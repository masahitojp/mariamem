package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_big5_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(32)
		v26 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v65 = v23
			v66 = int32(0)
		} else {
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v28 = base.I32_extend8_s(v27)
			if int32(0) <= v28 {
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 13679056, 1))))
				v62 = v31
				v65 = v62
				v66 = int32(1)
			} else {
				if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
					v62 = v27 | int32(65280)
					v65 = v62
					v66 = int32(1)
				} else {
					if base.Ui32(int32(88)) < base.Ui32((v28+int32(95))&int32(255)) {
						v62 = v27 | int32(65280)
						v65 = v62
						v66 = int32(1)
					} else {
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
						if base.Ui32((v41-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
							if base.Ui32((v41+int32(1))&int32(255)) < base.Ui32(int32(162)) {
								v62 = v27 | int32(65280)
								v65 = v62
								v66 = int32(1)
							} else {
								v65 = v27<<(uint(int32(8))%32) | v41
								v66 = int32(2)
							}
						} else {
							v65 = v27<<(uint(int32(8))%32) | v41
							v66 = int32(2)
						}
					}
				}
			}
		}
		v68 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v106 = v23
			v108 = int32(0)
		} else {
			v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v70 = base.I32_extend8_s(v69)
			if int32(0) <= v70 {
				v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 13679056, 1))))
				v104 = v73
				v106 = v104
				v108 = int32(1)
			} else {
				if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
					v104 = v69 | int32(65280)
					v106 = v104
					v108 = int32(1)
				} else {
					if base.Ui32(int32(88)) < base.Ui32((v70+int32(95))&int32(255)) {
						v104 = v69 | int32(65280)
						v106 = v104
						v108 = int32(1)
					} else {
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
						if base.Ui32((v83-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
							if base.Ui32((v83+int32(1))&int32(255)) < base.Ui32(int32(162)) {
								v104 = v69 | int32(65280)
								v106 = v104
								v108 = int32(1)
							} else {
								v106 = v69<<(uint(int32(8))%32) | v83
								v108 = int32(2)
							}
						} else {
							v106 = v69<<(uint(int32(8))%32) | v83
							v108 = int32(2)
						}
					}
				}
			}
		}
		if v26&v68 != 0 {
			break
		} else {
			if v65 != v106 {
				break
			} else {
				v14 = v66 + v14
				v16 = v16 + v108
				continue
			}
			break
		}
		break
	}
	return v65 - v106
}
func F_my_strnncollsp_big5_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	goto L1
L1:
	;
	if base.Ui32(v14) < base.Ui32(v12) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	return v163
L3:
	;
	goto L2
L4:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v116 = base.I32_extend8_s(v115)
	if v116 < int32(0) {
		goto L27
	} else {
		goto L28
	}
L5:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v111 = v102
		v112 = v103
		goto L4
	} else {
		goto L25
	}
L6:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v25 = base.I32_extend8_s(v24)
	if v25 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v96 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v163 = v96
		goto L3
	} else {
		goto L24
	}
L9:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v58 = v24
	goto L11
L11:
	;
	v59 = int32(1)
	v61 = v14 + int32(4)
	if base.Ui32(v12) < base.Ui32(v61) {
		v102 = v59
		v103 = v58
		goto L5
	} else {
		goto L19
	}
L12:
	;
	v58 = v24 | int32(65280)
	goto L11
L13:
	;
	if base.Ui32(int32(88)) < base.Ui32((v25+int32(95))&int32(255)) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v37-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32((v37+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L12
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v102 = int32(2)
	v103 = v24<<(uint(int32(8))%32) | v37
	goto L5
L18:
	;
	goto L17
L19:
	;
	v64 = v16 + int32(4)
	if base.Ui32(v11) < base.Ui32(v64) {
		v102 = v59
		v103 = v58
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v66&int32(-2139062144) != 0 {
		v102 = v59
		v103 = v58
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v69&int32(-2139062144) != 0 {
		v102 = v59
		v103 = v58
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v66 == v69 {
		v14 = v61
		v16 = v64
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v73 = int32(16)
	v76 = int32(-16711936)
	v78 = int32(8)
	v82 = int32(base.Ui32((v69^base.I32_rotr(v69, v73))&v76)>>(uint(v78)%32)) ^ base.I32_rotr(v69, v78)
	v92 = int32(base.Ui32((v66^base.I32_rotr(v66, v73))&v76)>>(uint(v78)%32)) ^ base.I32_rotr(v66, v78)
	v163 = base.B2i32(base.Ui32(v92) < base.Ui32(v82)) - base.B2i32(base.Ui32(v82) < base.Ui32(v92))
	goto L3
L24:
	;
	v111 = v96
	v112 = int32(32)
	goto L4
L25:
	;
	return int32(1)
L26:
	;
	if v111 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L27:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v149 = v115
	goto L29
L29:
	;
	v152 = v149
	v153 = int32(1)
	goto L26
L30:
	;
	v149 = v115 | int32(65280)
	goto L29
L31:
	;
	if base.Ui32(int32(88)) < base.Ui32((v116+int32(95))&int32(255)) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v128-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if base.Ui32((v128+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L30
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v152 = v115<<(uint(int32(8))%32) | v128
	v153 = int32(2)
	goto L26
L36:
	;
	goto L35
L37:
	;
	return int32(-1)
L38:
	;
	goto L39
L39:
	;
	v158 = v112 - v152
	if v158 != 0 {
		v163 = v158
		goto L3
	} else {
		goto L40
	}
L40:
	;
	v14 = v14 + v111
	v16 = v153 + v16
	goto L1
}
func F_my_strnncollsp_czech(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v170 int32
	_ = v170
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v382 int32
	_ = v382
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v430 int32
	_ = v430
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v476 int32
	_ = v476
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v519 int32
	_ = v519
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v563 int32
	_ = v563
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v587 int32
	_ = v587
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v653 int32
	_ = v653
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v679 int32
	_ = v679
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v782 int32
	_ = v782
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	v6 = int32(0)
	if l2 == v6 {
		v31 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l4 == int32(0) {
		v53 = v6
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v14 = l2
	goto L3
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(1)+v14)), 0, 1))))
	if v19 != int32(32) {
		v31 = v14
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v31 = int32(0)
	goto L1
L5:
	;
	v23 = v14 - int32(1)
	if v23 != 0 {
		v14 = v23
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v54 = int32(0)
	goto L17
L8:
	;
	v40 = l4
	goto L9
L9:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3-int32(1)+v40)), 0, 1))))
	if v43 != int32(32) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v53 = v6
	goto L7
L11:
	;
	v53 = v40
	goto L7
L12:
	;
	goto L13
L13:
	;
	v47 = v40 - int32(1)
	if v47 != 0 {
		v40 = v47
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	return v448 - v782
L17:
	;
	goto L18
L18:
	;
	v78 = int32(1)
	v82 = l3
	v90 = l1
	v93 = v54
	v94 = v54
	v96 = v54
	v97 = l1
	v100 = l3
	goto L22
L22:
	;
	if v31 <= v90-l1 {
		v382 = v90
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L15
L24:
	;
	if v53 <= v82-l3 {
		v743 = v82
		goto L74
	} else {
		goto L75
	}
L25:
	;
	v439 = v414
	v442 = v417
	v445 = v420
	v448 = v430
	v451 = v97
	goto L24
L26:
	;
	if v93 == int32(3) {
		goto L67
	} else {
		goto L68
	}
L27:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93<<(uint(int32(2))%32)+int32(14060064))), 0, 4)))
	v122 = v90
	v127 = v90 + (v78 - l1)
	goto L28
L28:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v138)), 0, 1))))
	if v140 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v140 != int32(2) {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	v143 = int32(1)
	v146 = v122 + v143
	if v146-l1 < v31 {
		v122 = v146
		v127 = v127 + v143
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v382 = v146
	goto L26
L34:
	;
	v414 = v354 + int32(1)
	v417 = v93
	v420 = v360
	v430 = v352 & int32(255)
	goto L25
L35:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329<<(uint(int32(3))%32))), 14060084, 4)))
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v93)), 0, 1))))
	v352 = v345
	v354 = v323 - int32(1)
	v360 = v329
	goto L34
L36:
	;
	if v140 != int32(255) {
		v352 = v140
		v354 = v122
		v360 = v96
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v240 = v122 + int32(1)
	if v31 <= v240-l1 {
		goto L55
	} else {
		goto L56
	}
L39:
	;
	if v31 <= v122-l1 {
		v323 = v122
		v329 = v96
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v170 = int32(0)
	goto L41
L41:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170<<(uint(int32(3))%32))), 14060080, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	if v183 == int32(0) {
		v323 = v122
		v329 = v170
		goto L35
	} else {
		goto L43
	}
L42:
	;
	v352 = int32(255)
	v354 = v122
	v360 = v235
	goto L34
L43:
	;
	v195 = v127
	v196 = int32(0)
	v198 = v183
	goto L45
L44:
	;
	v235 = v170 + int32(1)
	if v235 != int32(40) {
		v170 = v235
		goto L41
	} else {
		goto L53
	}
L45:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v122)), 0, 1))))
	if v214 != v198&int32(255) {
		goto L44
	} else {
		goto L47
	}
L46:
	;
	if v221 != 0 {
		goto L44
	} else {
		goto L52
	}
L47:
	;
	v219 = v196 + int32(1)
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+(v182+int32(1)))), 0, 1))))
	if v221 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	if v195 < v31 {
		v195 = v195 + int32(1)
		v196 = v219
		v198 = v221
		goto L45
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	goto L46
L51:
	;
	goto L50
L52:
	;
	v323 = v122 + v219
	v329 = v170
	goto L35
L53:
	;
	goto L42
L54:
	;
	if v93 < int32(3) {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v290 = v240
	v291 = v240
	goto L54
L56:
	;
	goto L57
L57:
	;
	v243 = l1 + v31
	v251 = int32(0)
	goto L58
L58:
	;
	v271 = v251 + v122 + int32(1)
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v272)), 0, 1))))
	if v274 != int32(2) {
		v290 = v271
		v291 = v240
		goto L54
	} else {
		goto L60
	}
L59:
	;
	v290 = v243
	v291 = v243
	goto L54
L60:
	;
	v278 = v251 + int32(1)
	if v127+v278 < v31 {
		v251 = v278
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v307 = v290
	goto L64
L63:
	;
	v307 = v291
	goto L64
L64:
	;
	if v31 <= v307-l1 {
		v382 = v307
		goto L26
	} else {
		goto L65
	}
L65:
	;
	v310 = int32(2)
	if int32(1) < v93 {
		v414 = v307
		v417 = v93
		v420 = v96
		v430 = v310
		goto L25
	} else {
		goto L66
	}
L66:
	;
	v439 = v97
	v442 = int32(1) - v93
	v445 = v96
	v448 = v310
	v451 = v307
	goto L24
L67:
	;
	v439 = v382
	v442 = int32(3)
	v445 = v96
	v448 = int32(0)
	v451 = v97
	goto L24
L68:
	;
	goto L69
L69:
	;
	if v93 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v402 = l1
	goto L72
L71:
	;
	v402 = v97
	goto L72
L72:
	;
	v403 = int32(1)
	v414 = v402
	v417 = v93 + v403
	v420 = v96
	v430 = v403
	goto L25
L73:
	;
	goto L125
L74:
	;
	if v94 == int32(3) {
		goto L119
	} else {
		goto L120
	}
L75:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94<<(uint(int32(2))%32)+int32(14060064))), 0, 4)))
	v463 = v82
	v476 = v82 + (v78 - l3)
	goto L76
L76:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+v487)), 0, 1))))
	if v489 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v489 != int32(2) {
		goto L82
	} else {
		goto L83
	}
L78:
	;
	v492 = int32(1)
	v495 = v463 + v492
	if v495-l3 < v53 {
		v463 = v495
		v476 = v476 + v492
		goto L76
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	v743 = v495
	goto L74
L82:
	;
	if v489 != int32(255) {
		v639 = v463
		v645 = v489
		v653 = v445
		goto L85
	} else {
		goto L86
	}
L83:
	;
	goto L84
L84:
	;
	v668 = v463 + int32(1)
	if v53 <= v668-l3 {
		goto L103
	} else {
		goto L104
	}
L85:
	;
	v775 = v639 + int32(1)
	v782 = v645 & int32(255)
	v787 = v94
	v789 = v653
	v793 = v100
	goto L73
L86:
	;
	v519 = int32(0)
	goto L87
L87:
	;
	v530 = v519 << (uint(int32(3)) % 32)
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 14060080, 4)))
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 1))))
	if v532 == int32(0) {
		v587 = v532
		v602 = v463
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v639 = v463
	v645 = int32(255)
	v653 = v635
	goto L85
L89:
	;
	v635 = v519 + int32(1)
	if v635 != int32(40) {
		v519 = v635
		goto L87
	} else {
		goto L101
	}
L90:
	;
	if v587 != 0 {
		goto L89
	} else {
		goto L100
	}
L91:
	;
	if v53 <= v463-l3 {
		v587 = v532
		v602 = v463
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v544 = v476
	v545 = int32(0)
	v547 = v532
	goto L93
L93:
	;
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+v545)), 0, 1))))
	if v563 != v547&int32(255) {
		goto L89
	} else {
		goto L95
	}
L94:
	;
	v587 = v570
	v602 = v463 + v568
	goto L90
L95:
	;
	v568 = v545 + int32(1)
	v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545+(v531+int32(1)))), 0, 1))))
	if v570 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	if v544 < v53 {
		v544 = v544 + int32(1)
		v545 = v568
		v547 = v570
		goto L93
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	goto L94
L99:
	;
	goto L98
L100:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530+int32(14060080))), 4, 4)))
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607+v94)), 0, 1))))
	v639 = v602 - int32(1)
	v645 = v609
	v653 = v519
	goto L85
L101:
	;
	goto L88
L102:
	;
	if v94 < int32(3) {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v718 = v668
	v719 = v668
	goto L102
L104:
	;
	goto L105
L105:
	;
	v671 = l3 + v53
	v679 = int32(0)
	goto L106
L106:
	;
	v699 = v463 + v679 + int32(1)
	v700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))))
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+v700)), 0, 1))))
	if v702 != int32(2) {
		v718 = v699
		v719 = v668
		goto L102
	} else {
		goto L108
	}
L107:
	;
	v718 = v671
	v719 = v671
	goto L102
L108:
	;
	v706 = v679 + int32(1)
	if v476+v706 < v53 {
		v679 = v706
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v735 = v718
	goto L112
L111:
	;
	v735 = v719
	goto L112
L112:
	;
	if v53 <= v735-l3 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v743 = v735
	goto L74
L114:
	;
	goto L115
L115:
	;
	v738 = int32(2)
	if int32(1) < v94 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v775 = v735
	v782 = v738
	v787 = v94
	v789 = v445
	v793 = v100
	goto L73
L117:
	;
	goto L118
L118:
	;
	v775 = v100
	v782 = v738
	v787 = int32(1) - v94
	v789 = v445
	v793 = v735
	goto L73
L119:
	;
	v775 = v743
	v782 = int32(0)
	v787 = int32(3)
	v789 = v445
	v793 = v100
	goto L73
L120:
	;
	goto L121
L121:
	;
	if v94 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v771 = l3
	goto L124
L123:
	;
	v771 = v100
	goto L124
L124:
	;
	v772 = int32(1)
	v775 = v771
	v782 = v772
	v787 = v94 + v772
	v789 = v445
	v793 = v100
	goto L73
L125:
	;
	if v782 == v448 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	if v448 != 0 {
		v82 = v775
		v90 = v439
		v93 = v442
		v94 = v787
		v96 = v789
		v97 = v451
		v100 = v793
		goto L22
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	goto L23
L131:
	;
	goto L130
}
func F_my_strnncollsp_gb2312_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v47 int32
	_ = v47
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	v14 = l3 + l4
	v15 = l1 + l2
	v17 = l1
	v19 = l3
	goto L1
L1:
	;
	v29 = int32(32)
	v30 = int32(0)
	v33 = base.B2i32(base.Ui32(v15) <= base.Ui32(v17))
	if base.Ui32(v15) <= base.Ui32(v17) {
		v101 = v29
		v102 = v30
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v150
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v14) <= base.Ui32(v19) {
		v136 = v29
		v137 = v30
		goto L18
	} else {
		goto L19
	}
L5:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v35 = base.I32_extend8_s(v34)
	if v35 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(2)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v61 = v34
	goto L8
L8:
	;
	v63 = int32(1)
	v65 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v65) {
		v101 = v61
		v102 = v63
		goto L4
	} else {
		goto L13
	}
L9:
	;
	v61 = v34 | int32(65280)
	goto L8
L10:
	;
	if base.Ui32(int32(86)) < base.Ui32((v35+int32(95))&int32(255)) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v47+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v101 = v34<<(uint(int32(8))%32) | v47
	v102 = int32(2)
	goto L4
L13:
	;
	v68 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v68) {
		v101 = v61
		v102 = v63
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v70&int32(-2139062144) != 0 {
		v101 = v61
		v102 = v63
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v73&int32(-2139062144) != 0 {
		v101 = v61
		v102 = v63
		goto L4
	} else {
		goto L16
	}
L16:
	;
	if v70 == v73 {
		v17 = v65
		v19 = v68
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v77 = int32(16)
	v80 = int32(-16711936)
	v82 = int32(8)
	v86 = int32(base.Ui32((v73^base.I32_rotr(v73, v77))&v80)>>(uint(v82)%32)) ^ base.I32_rotr(v73, v82)
	v96 = int32(base.Ui32((v70^base.I32_rotr(v70, v77))&v80)>>(uint(v82)%32)) ^ base.I32_rotr(v70, v82)
	v150 = base.B2i32(base.Ui32(v96) < base.Ui32(v86)) - base.B2i32(base.Ui32(v86) < base.Ui32(v96))
	goto L3
L18:
	;
	v138 = v101 - v136
	if v138 != 0 {
		v150 = v138
		goto L3
	} else {
		goto L25
	}
L19:
	;
	v107 = int32(1)
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v109 = base.I32_extend8_s(v108)
	if int32(0) <= v109 {
		v136 = v108
		v137 = v107
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(2)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v136 = v108 | int32(65280)
	v137 = v107
	goto L18
L22:
	;
	if base.Ui32(int32(86)) < base.Ui32((v109+int32(95))&int32(255)) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v121+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v136 = v108<<(uint(int32(8))%32) | v121
	v137 = int32(2)
	goto L18
L25:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v17 = v17 + v102
	v19 = v19 + v137
	goto L1
L27:
	;
	if v33 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	return int32(0)
}
func F_my_strnncollsp_gbk_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v120 int32
	_ = v120
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v156 int32
	_ = v156
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	goto L1
L1:
	;
	v27 = int32(32)
	v30 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
	if base.Ui32(v14) <= base.Ui32(v16) {
		v101 = v27
		v102 = int32(0)
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v156
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v13) <= base.Ui32(v18) {
		v142 = v27
		v143 = int32(0)
		goto L22
	} else {
		goto L23
	}
L5:
	;
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v33 = v31 & int32(255)
	if v31 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if base.Ui32(v14) < base.Ui32(v16+int32(2)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v61 = v33
	goto L8
L8:
	;
	v63 = int32(1)
	v65 = v16 + int32(4)
	if base.Ui32(v14) < base.Ui32(v65) {
		v101 = v61
		v102 = v63
		goto L4
	} else {
		goto L17
	}
L9:
	;
	v61 = v33 | int32(65280)
	goto L8
L10:
	;
	if v33 == int32(128) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v33 == int32(255) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if int32(-1) <= v43 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if base.Ui32((v43-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v101 = v43&int32(255) | v33<<(uint(int32(8))%32)
	v102 = int32(2)
	goto L4
L16:
	;
	goto L15
L17:
	;
	v68 = v18 + int32(4)
	if base.Ui32(v13) < base.Ui32(v68) {
		v101 = v61
		v102 = v63
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v70&int32(-2139062144) != 0 {
		v101 = v61
		v102 = v63
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v73&int32(-2139062144) != 0 {
		v101 = v61
		v102 = v63
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v70 == v73 {
		v16 = v65
		v18 = v68
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v77 = int32(16)
	v80 = int32(-16711936)
	v82 = int32(8)
	v86 = int32(base.Ui32((v73^base.I32_rotr(v73, v77))&v80)>>(uint(v82)%32)) ^ base.I32_rotr(v73, v82)
	v96 = int32(base.Ui32((v70^base.I32_rotr(v70, v77))&v80)>>(uint(v82)%32)) ^ base.I32_rotr(v70, v82)
	v156 = base.B2i32(base.Ui32(v96) < base.Ui32(v86)) - base.B2i32(base.Ui32(v86) < base.Ui32(v96))
	goto L3
L22:
	;
	v144 = v101 - v142
	if v144 != 0 {
		v156 = v144
		goto L3
	} else {
		goto L35
	}
L23:
	;
	v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v110 = v108 & int32(255)
	if v108 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if base.Ui32(v13) < base.Ui32(v18+int32(2)) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v139 = v110
	goto L26
L26:
	;
	v142 = v139
	v143 = int32(1)
	goto L22
L27:
	;
	v139 = v110 | int32(65280)
	goto L26
L28:
	;
	if v110 == int32(128) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if v110 == int32(255) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-1) <= v120 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32((v120-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L27
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v142 = v120&int32(255) | v110<<(uint(int32(8))%32)
	v143 = int32(2)
	goto L22
L34:
	;
	goto L33
L35:
	;
	if base.Ui32(v18) < base.Ui32(v13) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v16 = v16 + v102
	v18 = v143 + v18
	goto L1
L37:
	;
	if v30 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	return int32(0)
}
func F_my_strnncollsp_nchars_big5_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	if l5 == int32(0) {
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
	v15 = l3 + l4
	v16 = l1 + l2
	v18 = l1
	v20 = l3
	v22 = l5
	goto L4
L4:
	;
	v27 = int32(32)
	v30 = base.B2i32(base.Ui32(v16) <= base.Ui32(v18))
	if base.Ui32(v16) <= base.Ui32(v18) {
		v68 = v27
		v69 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v121
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v108 = v27
		v110 = int32(0)
		goto L18
	} else {
		goto L19
	}
L7:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v32 = base.I32_extend8_s(v31)
	if v32 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v65 = v31
	goto L10
L10:
	;
	v68 = v65
	v69 = int32(1)
	goto L6
L11:
	;
	v65 = v31 | int32(65280)
	goto L10
L12:
	;
	if base.Ui32(int32(88)) < base.Ui32((v32+int32(95))&int32(255)) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v44-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if base.Ui32((v44+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v68 = v31<<(uint(int32(8))%32) | v44
	v69 = int32(2)
	goto L6
L17:
	;
	goto L16
L18:
	;
	v111 = v68 - v108
	if v111 != 0 {
		v121 = v111
		goto L30
	} else {
		goto L31
	}
L19:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v73 = base.I32_extend8_s(v72)
	if v73 < int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v105 = v72
	goto L22
L22:
	;
	v108 = v105
	v110 = int32(1)
	goto L18
L23:
	;
	v105 = v72 | int32(65280)
	goto L22
L24:
	;
	if base.Ui32(int32(88)) < base.Ui32((v73+int32(95))&int32(255)) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if base.Ui32((v85-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if base.Ui32((v85+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L23
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v108 = v72<<(uint(int32(8))%32) | v85
	v110 = int32(2)
	goto L18
L29:
	;
	goto L28
L30:
	;
	goto L5
L31:
	;
	v112 = int32(0)
	if v30&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v121 = v112
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v118 = v22 - int32(1)
	if v118 != 0 {
		v18 = v69 + v18
		v20 = v20 + v110
		v22 = v118
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v121 = v112
	goto L30
}
func F_my_strnncollsp_nchars_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if base.Ui32(l2) < base.Ui32(l5) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v55 = int32(0)
	if v15 == v13 {
		v100 = v55
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v13 = l2
	goto L4
L3:
	;
	v13 = l5
	goto L4
L4:
	;
	if base.Ui32(l4) < base.Ui32(l5) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v15 = l4
	goto L7
L6:
	;
	v15 = l5
	goto L7
L7:
	;
	if base.Ui32(v13) < base.Ui32(v15) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v17 = v13
	goto L10
L9:
	;
	v17 = v15
	goto L10
L10:
	;
	if v17 == int32(0) {
		v46 = l1
		v48 = l3
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v22 = l1
	v24 = l3
	goto L12
L12:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v31)), 0, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v34)), 0, 1))))
	if v33 == v36 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	return v33 - v36
L14:
	;
	v38 = int32(1)
	v39 = v24 + v38
	v41 = v22 + v38
	if base.Ui32(v41) < base.Ui32(l1+v17) {
		v22 = v41
		v24 = v39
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
	v46 = v41
	v48 = v39
	goto L1
L18:
	;
	return v100
L19:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v58 = v13
	goto L22
L21:
	;
	v58 = v15
	goto L22
L22:
	;
	v59 = v58 - v17
	if v59 <= int32(0) {
		v100 = v55
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v62 = base.B2i32(base.Ui32(l2) < base.Ui32(v15))
	if base.Ui32(l2) < base.Ui32(v15) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v63 = v48
	goto L26
L25:
	;
	v63 = v46
	goto L26
L26:
	;
	if base.Ui32(l2) < base.Ui32(v15) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v67 = int32(-1)
	goto L29
L28:
	;
	v67 = int32(1)
	goto L29
L29:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
	v70 = v63
	goto L30
L30:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v79)), 0, 1))))
	if v68 == v81 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if base.Ui32(v81) < base.Ui32(v68&int32(255)) {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	v84 = v70 + int32(1)
	if base.Ui32(v84) < base.Ui32(v63+v59) {
		v70 = v84
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	v100 = v55
	goto L18
L36:
	;
	v91 = int32(0) - v67
	goto L38
L37:
	;
	v91 = v67
	goto L38
L38:
	;
	v100 = v91
	goto L18
}
func F_my_strnncollsp_nchars_tis620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	if base.Ui32(l2) < base.Ui32(l5) {
		v9 = l2
	} else {
		v9 = l5
	}
	if base.Ui32(l4) < base.Ui32(l5) {
		v11 = l4
	} else {
		v11 = l5
	}
	v12 = F_my_strnncollsp_tis620(m, l5, l1, v9, l3, v11)
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		return v12
	}
}
func F_my_strnncollsp_utf16_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	for {
		v27 = int32(0)
		v28 = int32(32)
		v31 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
		if base.Ui32(v14) <= base.Ui32(v16) {
			v72 = v27
			v75 = v28
		} else {
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v34 = v16 + int32(2)
			if base.Ui32(v14) < base.Ui32(v34) {
				v72 = int32(1)
				v75 = v32 | int32(16711680)
			} else {
				if v32&int32(248) != int32(216) {
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
					v41 = int32(2)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32<<(uint(v41)%32))), 18127264, 4)))
					if v47 == int32(0) {
						v72 = v41
						v75 = v32<<(uint(int32(8))%32) | v40
					} else {
						v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v40<<(uint(int32(1))%32))), 0, 2))))
						v72 = v41
						v75 = v53
					}
				} else {
					if base.Ui32(v14) < base.Ui32(v16+int32(4)) {
						v72 = int32(1)
						v75 = v32 | int32(16711680)
					} else {
						if v32&int32(220) != int32(216) {
							v72 = int32(1)
							v75 = v32 | int32(16711680)
						} else {
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
							if v61&int32(252) != int32(220) {
								v72 = int32(1)
								v75 = v32 | int32(16711680)
							} else {
								v72 = int32(4)
								v75 = int32(65533)
							}
						}
					}
				}
			}
		}
		v76 = base.B2i32(base.Ui32(v13) <= base.Ui32(v18))
		if base.Ui32(v13) <= base.Ui32(v18) {
			v116 = v27
			v117 = v28
		} else {
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
			v79 = v18 + int32(2)
			if base.Ui32(v13) < base.Ui32(v79) {
				v116 = int32(1)
				v117 = v77 | int32(16711680)
			} else {
				if v77&int32(248) != int32(216) {
					v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
					v86 = int32(2)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(v86)%32))), 18127264, 4)))
					if v89 == int32(0) {
						v116 = v86
						v117 = v77<<(uint(int32(8))%32) | v85
					} else {
						v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v85<<(uint(int32(1))%32))), 0, 2))))
						v116 = v86
						v117 = v98
					}
				} else {
					if base.Ui32(v13) < base.Ui32(v18+int32(4)) {
						v116 = int32(1)
						v117 = v77 | int32(16711680)
					} else {
						if v77&int32(220) != int32(216) {
							v116 = int32(1)
							v117 = v77 | int32(16711680)
						} else {
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
							if v106&int32(252) != int32(220) {
								v116 = int32(1)
								v117 = v77 | int32(16711680)
							} else {
								v116 = int32(4)
								v117 = int32(65533)
							}
						}
					}
				}
			}
		}
		if v76&v31 != 0 {
			break
		} else {
			if v75 != v117 {
				break
			} else {
				v16 = v16 + v72
				v18 = v116 + v18
				continue
			}
			break
		}
		break
	}
	return v75 - v117
}
func F_my_strnncollsp_utf8mb4_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v224 int32
	_ = v224
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v451 int32
	_ = v451
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v598 int32
	_ = v598
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v670 int32
	_ = v670
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v693 int32
	_ = v693
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v809 int32
	_ = v809
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v825 int32
	_ = v825
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v881 int32
	_ = v881
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v897 int32
	_ = v897
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v920 int32
	_ = v920
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v947 int32
	_ = v947
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = v12 + int32(12)
	v16 = l1 + l2
	if base.Ui32(v16) <= base.Ui32(l1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v242 = v12 + int32(8)
	v243 = l3 + l4
	if base.Ui32(v243) <= base.Ui32(l3) {
		goto L40
	} else {
		goto L41
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(32)
	v240 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v29 = v27 & int32(255)
	if int32(0) <= v27 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v224
	v240 = int32(1)
	goto L1
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v33) < base.Ui32(v29) {
		v224 = v29
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if base.Ui32(v27) < base.Ui32(int32(-62)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v37 == int32(0) {
		v224 = v29
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v29<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v43
	v240 = int32(1)
	goto L1
L11:
	;
	v224 = v29 | int32(16711680)
	goto L5
L12:
	;
	v49 = l1 + int32(2)
	if base.Ui32(v16) < base.Ui32(v49) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v27) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v88 = l1 + int32(3)
	if base.Ui32(v16) < base.Ui32(v88) {
		goto L11
	} else {
		goto L20
	}
L15:
	;
	v53 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if int32(-65) < v53 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v61 = v27 & int32(31)
	v64 = v53&int32(255) ^ int32(128) | v61<<(uint(int32(6))%32)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v66) < base.Ui32(v64) {
		v82 = v64
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v82
	v240 = int32(2)
	goto L1
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v61&int32(28))), 0, 4)))
	if v73 == int32(0) {
		v82 = v64
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v64&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v82 = v81
	goto L17
L20:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v27) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(v16) < base.Ui32(l1+int32(4)) {
		goto L11
	} else {
		goto L29
	}
L22:
	;
	v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if int32(-65) < v92 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if int32(-65) < v95 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	if base.B2i32(base.Ui32(v92) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v27) <= base.Ui32(int32(-32))) != 0 {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v103 = int32(255)
	v105 = int32(128)
	v113 = (v92&v103^v105)<<(uint(int32(6))%32) | v27&int32(15)<<(uint(int32(12))%32)
	v118 = v113 | (v95&v103 ^ v105)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v120) < base.Ui32(v118) {
		v139 = v118
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v139
	v240 = int32(3)
	goto L1
L27:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(base.Ui32(v113)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v129 == int32(0) {
		v139 = v118
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v118&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v139 = v137
	goto L26
L29:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v27) {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	v149 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if int32(-65) < v149 {
		goto L11
	} else {
		goto L31
	}
L31:
	;
	v152 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if int32(-65) < v152 {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v155 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if int32(-65) < v155 {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	if base.B2i32(base.Ui32(v149) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v27) <= base.Ui32(int32(-16))) != 0 {
		goto L11
	} else {
		goto L34
	}
L34:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v149))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v27)) != 0 {
		goto L11
	} else {
		goto L35
	}
L35:
	;
	v168 = int32(255)
	v170 = int32(128)
	v185 = (v149&v168^v170)<<(uint(int32(12))%32) | v27&int32(7)<<(uint(int32(18))%32) | (v152&v168^v170)<<(uint(int32(6))%32)
	v190 = v185 | (v155&v168 ^ v170)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v192) < base.Ui32(v190) {
		v211 = v190
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v211
	v240 = int32(4)
	goto L1
L37:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(base.Ui32(v185)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v201 == int32(0) {
		v211 = v190
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v190&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v211 = v209
	goto L36
L39:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v468 != v469 {
		v941 = v468
		v947 = v469
		goto L77
	} else {
		goto L78
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(32)
	v467 = int32(0)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v254 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v256 = v254 & int32(255)
	if int32(0) <= v254 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v451
	v467 = int32(1)
	goto L39
L44:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v260) < base.Ui32(v256) {
		v451 = v256
		goto L43
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v254) < base.Ui32(int32(-62)) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	if v264 == int32(0) {
		v451 = v256
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v256<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v270
	v467 = int32(1)
	goto L39
L49:
	;
	v451 = v256 | int32(16711680)
	goto L43
L50:
	;
	v276 = l3 + int32(2)
	if base.Ui32(v243) < base.Ui32(v276) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v254) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v315 = l3 + int32(3)
	if base.Ui32(v243) < base.Ui32(v315) {
		goto L49
	} else {
		goto L58
	}
L53:
	;
	v280 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if int32(-65) < v280 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v288 = v254 & int32(31)
	v291 = v280&int32(255) ^ int32(128) | v288<<(uint(int32(6))%32)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v293) < base.Ui32(v291) {
		v309 = v291
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v309
	v467 = int32(2)
	goto L39
L56:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v288&int32(28))), 0, 4)))
	if v300 == int32(0) {
		v309 = v291
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+v291&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v309 = v308
	goto L55
L58:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v254) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if base.Ui32(v243) < base.Ui32(l3+int32(4)) {
		goto L49
	} else {
		goto L67
	}
L60:
	;
	v319 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if int32(-65) < v319 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v322 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	if int32(-65) < v322 {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	if base.B2i32(base.Ui32(v319) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v254) <= base.Ui32(int32(-32))) != 0 {
		goto L59
	} else {
		goto L63
	}
L63:
	;
	v330 = int32(255)
	v332 = int32(128)
	v340 = (v319&v330^v332)<<(uint(int32(6))%32) | v254&int32(15)<<(uint(int32(12))%32)
	v345 = v340 | (v322&v330 ^ v332)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v347) < base.Ui32(v345) {
		v366 = v345
		goto L64
	} else {
		goto L65
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v366
	v467 = int32(3)
	goto L39
L65:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(base.Ui32(v340)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v356 == int32(0) {
		v366 = v345
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+v345&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v366 = v364
	goto L64
L67:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v254) {
		goto L49
	} else {
		goto L68
	}
L68:
	;
	v376 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if int32(-65) < v376 {
		goto L49
	} else {
		goto L69
	}
L69:
	;
	v379 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	if int32(-65) < v379 {
		goto L49
	} else {
		goto L70
	}
L70:
	;
	v382 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
	if int32(-65) < v382 {
		goto L49
	} else {
		goto L71
	}
L71:
	;
	if base.B2i32(base.Ui32(v376) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v254) <= base.Ui32(int32(-16))) != 0 {
		goto L49
	} else {
		goto L72
	}
L72:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v376))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v254)) != 0 {
		goto L49
	} else {
		goto L73
	}
L73:
	;
	v395 = int32(255)
	v397 = int32(128)
	v412 = (v376&v395^v397)<<(uint(int32(12))%32) | v254&int32(7)<<(uint(int32(18))%32) | (v379&v395^v397)<<(uint(int32(6))%32)
	v417 = v412 | (v382&v395 ^ v397)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v419) < base.Ui32(v417) {
		v438 = v417
		goto L74
	} else {
		goto L75
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v438
	v467 = int32(4)
	goto L39
L75:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+int32(base.Ui32(v412)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v428 == int32(0) {
		v438 = v417
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+v417&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v438 = v436
	goto L74
L77:
	;
	m.G0 = v12 + int32(16)
	return v941 - v947
L78:
	;
	if v240|v467 == int32(0) {
		v941 = v468
		v947 = v468
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v475 = l1
	v476 = v240
	v477 = l3
	v478 = v467
	goto L80
L80:
	;
	v484 = v12 + int32(12)
	v485 = v475 + v476
	if base.Ui32(v16) <= base.Ui32(v485) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v941 = v937
	v947 = v937
	goto L77
L82:
	;
	v711 = v12 + int32(8)
	v712 = v477 + v478
	if base.Ui32(v243) <= base.Ui32(v712) {
		goto L121
	} else {
		goto L122
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4))) = int32(32)
	v709 = int32(0)
	goto L82
L84:
	;
	goto L85
L85:
	;
	v496 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 1))))
	v498 = v496 & int32(255)
	if int32(0) <= v496 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4))) = v693
	v709 = int32(1)
	goto L82
L87:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v502) < base.Ui32(v498) {
		v693 = v498
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	if base.Ui32(v496) < base.Ui32(int32(-62)) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4)))
	if v506 == int32(0) {
		v693 = v498
		goto L86
	} else {
		goto L91
	}
L91:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+v498<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4))) = v512
	v709 = int32(1)
	goto L82
L92:
	;
	v693 = v498 | int32(16711680)
	goto L86
L93:
	;
	v518 = v485 + int32(2)
	if base.Ui32(v16) < base.Ui32(v518) {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v496) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v557 = v485 + int32(3)
	if base.Ui32(v16) < base.Ui32(v557) {
		goto L92
	} else {
		goto L101
	}
L96:
	;
	v522 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 1, 1))))
	if int32(-65) < v522 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v530 = v496 & int32(31)
	v533 = v522&int32(255) ^ int32(128) | v530<<(uint(int32(6))%32)
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v535) < base.Ui32(v533) {
		v551 = v533
		goto L98
	} else {
		goto L99
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4))) = v551
	v709 = int32(2)
	goto L82
L99:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538+v530&int32(28))), 0, 4)))
	if v542 == int32(0) {
		v551 = v533
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+v533&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v551 = v550
	goto L98
L101:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v496) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	if base.Ui32(v16) < base.Ui32(v485+int32(4)) {
		goto L92
	} else {
		goto L110
	}
L103:
	;
	v561 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 1, 1))))
	if int32(-65) < v561 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v564 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	if int32(-65) < v564 {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	if base.B2i32(base.Ui32(v561) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v496) <= base.Ui32(int32(-32))) != 0 {
		goto L102
	} else {
		goto L106
	}
L106:
	;
	v572 = int32(255)
	v574 = int32(128)
	v582 = (v561&v572^v574)<<(uint(int32(6))%32) | v496&int32(15)<<(uint(int32(12))%32)
	v587 = v582 | (v564&v572 ^ v574)
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v589) < base.Ui32(v587) {
		v608 = v587
		goto L107
	} else {
		goto L108
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4))) = v608
	v709 = int32(3)
	goto L82
L108:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592+int32(base.Ui32(v582)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v598 == int32(0) {
		v608 = v587
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598+v587&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v608 = v606
	goto L107
L110:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v496) {
		goto L92
	} else {
		goto L111
	}
L111:
	;
	v618 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 1, 1))))
	if int32(-65) < v618 {
		goto L92
	} else {
		goto L112
	}
L112:
	;
	v621 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	if int32(-65) < v621 {
		goto L92
	} else {
		goto L113
	}
L113:
	;
	v624 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 1))))
	if int32(-65) < v624 {
		goto L92
	} else {
		goto L114
	}
L114:
	;
	if base.B2i32(base.Ui32(v618) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v496) <= base.Ui32(int32(-16))) != 0 {
		goto L92
	} else {
		goto L115
	}
L115:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v618))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v496)) != 0 {
		goto L92
	} else {
		goto L116
	}
L116:
	;
	v637 = int32(255)
	v639 = int32(128)
	v654 = (v618&v637^v639)<<(uint(int32(12))%32) | v496&int32(7)<<(uint(int32(18))%32) | (v621&v637^v639)<<(uint(int32(6))%32)
	v659 = v654 | (v624&v637 ^ v639)
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v661) < base.Ui32(v659) {
		v680 = v659
		goto L117
	} else {
		goto L118
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4))) = v680
	v709 = int32(4)
	goto L82
L118:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+int32(base.Ui32(v654)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v670 == int32(0) {
		v680 = v659
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670+v659&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v680 = v678
	goto L117
L120:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v937 != v938 {
		v941 = v937
		v947 = v938
		goto L77
	} else {
		goto L158
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = int32(32)
	v936 = int32(0)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v723 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 1))))
	v725 = v723 & int32(255)
	if int32(0) <= v723 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v920
	v936 = int32(1)
	goto L120
L125:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v729) < base.Ui32(v725) {
		v920 = v725
		goto L124
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	if base.Ui32(v723) < base.Ui32(int32(-62)) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 4)))
	if v733 == int32(0) {
		v920 = v725
		goto L124
	} else {
		goto L129
	}
L129:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733+v725<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v739
	v936 = int32(1)
	goto L120
L130:
	;
	v920 = v725 | int32(16711680)
	goto L124
L131:
	;
	v745 = v712 + int32(2)
	if base.Ui32(v243) < base.Ui32(v745) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v723) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v784 = v712 + int32(3)
	if base.Ui32(v243) < base.Ui32(v784) {
		goto L130
	} else {
		goto L139
	}
L134:
	;
	v749 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 1, 1))))
	if int32(-65) < v749 {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v757 = v723 & int32(31)
	v760 = v749&int32(255) ^ int32(128) | v757<<(uint(int32(6))%32)
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v762) < base.Ui32(v760) {
		v778 = v760
		goto L136
	} else {
		goto L137
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v778
	v936 = int32(2)
	goto L120
L137:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765+v757&int32(28))), 0, 4)))
	if v769 == int32(0) {
		v778 = v760
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769+v760&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v778 = v777
	goto L136
L139:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v723) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	if base.Ui32(v243) < base.Ui32(v712+int32(4)) {
		goto L130
	} else {
		goto L148
	}
L141:
	;
	v788 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 1, 1))))
	if int32(-65) < v788 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v791 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 1))))
	if int32(-65) < v791 {
		goto L140
	} else {
		goto L143
	}
L143:
	;
	if base.B2i32(base.Ui32(v788) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v723) <= base.Ui32(int32(-32))) != 0 {
		goto L140
	} else {
		goto L144
	}
L144:
	;
	v799 = int32(255)
	v801 = int32(128)
	v809 = (v788&v799^v801)<<(uint(int32(6))%32) | v723&int32(15)<<(uint(int32(12))%32)
	v814 = v809 | (v791&v799 ^ v801)
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v816) < base.Ui32(v814) {
		v835 = v814
		goto L145
	} else {
		goto L146
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v835
	v936 = int32(3)
	goto L120
L146:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+int32(base.Ui32(v809)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v825 == int32(0) {
		v835 = v814
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825+v814&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v835 = v833
	goto L145
L148:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v723) {
		goto L130
	} else {
		goto L149
	}
L149:
	;
	v845 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 1, 1))))
	if int32(-65) < v845 {
		goto L130
	} else {
		goto L150
	}
L150:
	;
	v848 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 1))))
	if int32(-65) < v848 {
		goto L130
	} else {
		goto L151
	}
L151:
	;
	v851 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 1))))
	if int32(-65) < v851 {
		goto L130
	} else {
		goto L152
	}
L152:
	;
	if base.B2i32(base.Ui32(v845) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v723) <= base.Ui32(int32(-16))) != 0 {
		goto L130
	} else {
		goto L153
	}
L153:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v845))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v723)) != 0 {
		goto L130
	} else {
		goto L154
	}
L154:
	;
	v864 = int32(255)
	v866 = int32(128)
	v881 = (v845&v864^v866)<<(uint(int32(12))%32) | v723&int32(7)<<(uint(int32(18))%32) | (v848&v864^v866)<<(uint(int32(6))%32)
	v886 = v881 | (v851&v864 ^ v866)
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v888) < base.Ui32(v886) {
		v907 = v886
		goto L155
	} else {
		goto L156
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v907
	v936 = int32(4)
	goto L120
L156:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891+int32(base.Ui32(v881)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v897 == int32(0) {
		v907 = v886
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+v886&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v907 = v905
	goto L155
L158:
	;
	if v709|v936 != 0 {
		v475 = v485
		v476 = v709
		v477 = v712
		v478 = v936
		goto L80
	} else {
		goto L159
	}
L159:
	;
	goto L81
}
func F_my_strnncollsp_utf8mb4_general_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	goto L1
L1:
	;
	if base.Ui32(v16) < base.Ui32(v14) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v280
L3:
	;
	goto L2
L4:
	;
	v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v158 = v156 & int32(255)
	if int32(0) <= v156 {
		goto L36
	} else {
		goto L37
	}
L5:
	;
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v30 = v28 & int32(255)
	if int32(0) <= v28 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v147 = int32(0)
	if base.Ui32(v13) <= base.Ui32(v18) {
		v280 = v147
		goto L3
	} else {
		goto L34
	}
L8:
	;
	if base.Ui32(v18) < base.Ui32(v13) {
		v152 = v141
		v153 = v142
		goto L4
	} else {
		goto L33
	}
L9:
	;
	v33 = int32(1)
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(v33)%32))), 8964432, 2))))
	v141 = v33
	v142 = v36
	goto L8
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v28) < base.Ui32(int32(-62)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v141 = int32(1)
	v142 = v30 | int32(16711680)
	goto L8
L13:
	;
	v40 = v16 + int32(2)
	if base.Ui32(v14) < base.Ui32(v40) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v28) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v64 = v16 + int32(3)
	if base.Ui32(v14) < base.Ui32(v64) {
		goto L12
	} else {
		goto L18
	}
L16:
	;
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if int32(-65) < v44 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28&int32(28))), 18127264, 4)))
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+(v44&int32(63)|v28<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v141 = int32(2)
	v142 = v60
	goto L8
L18:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v28) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(v14) < base.Ui32(v16+int32(4)) {
		goto L12
	} else {
		goto L25
	}
L20:
	;
	v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if int32(-65) < v68 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if int32(-65) < v71 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	if base.B2i32(base.Ui32(v68) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v28) <= base.Ui32(int32(-32))) != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v83 = int32(63)
	v85 = int32(6)
	v87 = v30<<(uint(int32(12))%32)&int32(61440) | v68&v83<<(uint(v85)%32)
	v90 = v87 | v71&v83
	v91 = int32(3)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v87)>>(uint(v85)%32))&int32(1020))), 18127264, 4)))
	if v96 == int32(0) {
		v141 = v91
		v142 = v90
		goto L8
	} else {
		goto L24
	}
L24:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v90&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v141 = v91
	v142 = v104
	goto L8
L25:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v28) {
		goto L12
	} else {
		goto L26
	}
L26:
	;
	v112 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if int32(-65) < v112 {
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if int32(-65) < v115 {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	if int32(-65) < v118 {
		goto L12
	} else {
		goto L29
	}
L29:
	;
	if base.B2i32(base.Ui32(v112) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v28) <= base.Ui32(int32(-16))) != 0 {
		goto L12
	} else {
		goto L30
	}
L30:
	;
	v126 = int32(4)
	v127 = int32(65533)
	if base.Ui32(v28) < base.Ui32(int32(-12)) {
		v141 = v126
		v142 = v127
		goto L8
	} else {
		goto L31
	}
L31:
	;
	if base.Ui32(v112) < base.Ui32(int32(-112)) {
		v141 = v126
		v142 = v127
		goto L8
	} else {
		goto L32
	}
L32:
	;
	goto L12
L33:
	;
	v280 = int32(1)
	goto L3
L34:
	;
	v152 = v147
	v153 = int32(32)
	goto L4
L35:
	;
	if v152 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L36:
	;
	v161 = int32(1)
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158<<(uint(v161)%32))), 8964432, 2))))
	v267 = v164
	v269 = v161
	goto L35
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(v156) < base.Ui32(int32(-62)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v267 = v158 | int32(16711680)
	v269 = int32(1)
	goto L35
L40:
	;
	v168 = v18 + int32(2)
	if base.Ui32(v13) < base.Ui32(v168) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v156) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v192 = v18 + int32(3)
	if base.Ui32(v13) < base.Ui32(v192) {
		goto L39
	} else {
		goto L45
	}
L43:
	;
	v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-65) < v172 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156&int32(28))), 18127264, 4)))
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+(v172&int32(63)|v156<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v267 = v188
	v269 = int32(2)
	goto L35
L45:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v156) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(v13) < base.Ui32(v18+int32(4)) {
		goto L39
	} else {
		goto L52
	}
L47:
	;
	v196 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-65) < v196 {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if int32(-65) < v199 {
		goto L46
	} else {
		goto L49
	}
L49:
	;
	if base.B2i32(base.Ui32(v196) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v156) <= base.Ui32(int32(-32))) != 0 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	v211 = int32(63)
	v213 = int32(6)
	v215 = v158<<(uint(int32(12))%32)&int32(61440) | v196&v211<<(uint(v213)%32)
	v218 = v215 | v199&v211
	v219 = int32(3)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v215)>>(uint(v213)%32))&int32(1020))), 18127264, 4)))
	if v224 == int32(0) {
		v267 = v218
		v269 = v219
		goto L35
	} else {
		goto L51
	}
L51:
	;
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v218&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v267 = v232
	v269 = v219
	goto L35
L52:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v156) {
		goto L39
	} else {
		goto L53
	}
L53:
	;
	v240 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-65) < v240 {
		goto L39
	} else {
		goto L54
	}
L54:
	;
	v243 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if int32(-65) < v243 {
		goto L39
	} else {
		goto L55
	}
L55:
	;
	v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	if int32(-65) < v246 {
		goto L39
	} else {
		goto L56
	}
L56:
	;
	if base.B2i32(base.Ui32(v240) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v156) <= base.Ui32(int32(-16))) != 0 {
		goto L39
	} else {
		goto L57
	}
L57:
	;
	v254 = int32(4)
	v255 = int32(65533)
	if base.Ui32(v156) < base.Ui32(int32(-12)) {
		v267 = v255
		v269 = v254
		goto L35
	} else {
		goto L58
	}
L58:
	;
	if base.Ui32(v240) < base.Ui32(int32(-112)) {
		v267 = v255
		v269 = v254
		goto L35
	} else {
		goto L59
	}
L59:
	;
	goto L39
L60:
	;
	return int32(-1)
L61:
	;
	goto L62
L62:
	;
	v276 = v153 - v267
	if v276 != 0 {
		v280 = v276
		goto L3
	} else {
		goto L63
	}
L63:
	;
	v16 = v16 + v152
	v18 = v18 + v269
	goto L1
}

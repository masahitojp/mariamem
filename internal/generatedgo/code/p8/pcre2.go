package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__pcre2_compile_find_dupname_details8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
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
	var v83 int32
	_ = v83
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 120, 2))))
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v68
	v96 = int32(1)
	v97 = v67
	goto L26
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	v19 = v11
	v20 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(153)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 84, 4))) = l0 - v83
	return int32(0)
L5:
	;
	if l1 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	if base.Ui32(v68) < base.Ui32(v66&int32(65535)) {
		goto L1
	} else {
		goto L25
	}
L7:
	;
	goto L6
L8:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 122, 2))))
	v61 = v19 + v60
	v63 = v20 + int32(1)
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 120, 2))))
	if base.Ui32(v63) < base.Ui32(v64) {
		v19 = v61
		v20 = v63
		goto L5
	} else {
		goto L24
	}
L9:
	;
	if v54 != 0 {
		goto L8
	} else {
		goto L22
	}
L10:
	;
	v25 = l0
	v26 = v19 + int32(2)
	v27 = l1
	goto L13
L11:
	;
	goto L12
L12:
	;
	v54 = int32(0)
	goto L9
L13:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v30 != v31 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	if base.Ui32(v31) < base.Ui32(v30) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v37 = int32(1)
	v42 = v27 - v37
	if v42 != 0 {
		v25 = v25 + v37
		v26 = v26 + v37
		v27 = v42
		goto L13
	} else {
		goto L21
	}
L18:
	;
	v36 = int32(1)
	goto L20
L19:
	;
	v36 = int32(-1)
	goto L20
L20:
	;
	v54 = v36
	goto L9
L21:
	;
	goto L14
L22:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v19+int32(2))), 0, 1))))
	if v58 != 0 {
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 120, 2))))
	v66 = v59
	v67 = v19
	v68 = v20
	goto L7
L24:
	;
	v66 = v64
	v67 = v61
	v68 = v63
	goto L7
L25:
	;
	goto L4
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	v100 = int32(1)
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	v106 = v102 | v103<<(uint(int32(8))%32)
	if base.Ui32(int32(32)) <= base.Ui32(v106) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v96
	return int32(1)
L28:
	;
	v110 = v100
	goto L30
L29:
	;
	v110 = v100 << (uint(v106) % 32)
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4))) = v99 | v110
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 164, 4)))
	if base.Ui32(v113) < base.Ui32(v106) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 164, 4))) = v106
	goto L33
L32:
	;
	goto L33
L33:
	;
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 120, 2))))
	if base.Ui32(v116) <= base.Ui32(v96+v68) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	goto L27
L35:
	;
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 122, 2))))
	v120 = v97 + v119
	v122 = v120 + int32(2)
	if l1 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v154 != 0 {
		goto L34
	} else {
		goto L49
	}
L37:
	;
	v125 = l0
	v126 = v122
	v127 = l1
	goto L40
L38:
	;
	goto L39
L39:
	;
	v154 = int32(0)
	goto L36
L40:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	if v130 != v131 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	if base.Ui32(v131) < base.Ui32(v130) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	v137 = int32(1)
	v142 = v127 - v137
	if v142 != 0 {
		v125 = v125 + v137
		v126 = v126 + v137
		v127 = v142
		goto L40
	} else {
		goto L48
	}
L45:
	;
	v136 = int32(1)
	goto L47
L46:
	;
	v136 = int32(-1)
	goto L47
L47:
	;
	v154 = v136
	goto L36
L48:
	;
	goto L41
L49:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v122)), 0, 1))))
	if v158 == int32(0) {
		v96 = v96 + int32(1)
		v97 = v120
		goto L26
	} else {
		goto L50
	}
L50:
	;
	goto L34
}
func F__pcre2_was_newline_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v50 int32
	_ = v50
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v121 int32
	_ = v121
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	if l4 != 0 {
		v11 = l0
		for {
			v22 = v11 - int32(1)
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
			if v23&int32(192) == int32(128) {
				v11 = v22
				continue
			} else {
				break
			}
			break
		}
		if base.Ui32(v23) < base.Ui32(int32(192)) {
			v144 = v22
			v149 = v23
		} else {
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(1))), 0, 1))))
			v34 = v32 & int32(63)
			if v23&int32(32) == int32(0) {
				v144 = v22
				v149 = v23<<(uint(int32(6))%32)&int32(1984) | v34
			} else {
				if v23&int32(16) == int32(0) {
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(2))), 0, 1))))
					v144 = v22
					v149 = v50&int32(63) | (v23<<(uint(int32(12))%32)&int32(61440) | v34<<(uint(int32(6))%32))
				} else {
					if v23&int32(8) == int32(0) {
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(3))), 0, 1))))
						v68 = int32(63)
						v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(2))), 0, 1))))
						v144 = v22
						v149 = v67&v68 | (v23<<(uint(int32(18))%32)&int32(1835008) | v34<<(uint(int32(12))%32) | v79&v68<<(uint(int32(6))%32))
					} else {
						v86 = int32(4)
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v86)), 0, 1))))
						v89 = int32(63)
						v90 = v88 & v89
						v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(3))), 0, 1))))
						v95 = v93 & v89
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(2))), 0, 1))))
						v100 = v98 & v89
						if v23&v86 == int32(0) {
							v144 = v22
							v149 = v23<<(uint(int32(24))%32)&int32(50331648) | v34<<(uint(int32(18))%32) | v100<<(uint(int32(12))%32) | v95<<(uint(int32(6))%32) | v90
						} else {
							v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(5))), 0, 1))))
							v144 = v22
							v149 = v121&int32(63) | (v23<<(uint(int32(30))%32)&int32(1073741824) | v34<<(uint(int32(24))%32) | v100<<(uint(int32(18))%32) | v95<<(uint(int32(12))%32) | v90<<(uint(int32(6))%32))
						}
					}
				}
			}
		}
	} else {
		v142 = l0 - int32(1)
		v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
		v144 = v142
		v149 = v143
	}
	if l1 == int32(2) {
		v156 = int32(1)
		switch v149 - int32(10) {
		case 0:
			if base.Ui32(v144) <= base.Ui32(l2) {
				v193 = v156
			} else {
				v162 = int32(1)
				v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144-v162)), 0, 1))))
				if v165 == int32(13) {
					v168 = int32(2)
				} else {
					v168 = v162
				}
				v193 = v168
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v193
			v198 = int32(1)
		default:
			v198 = int32(0)
		case 3:
			v193 = v156
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v193
			v198 = int32(1)
		}
		return v198
	} else {
		v169 = int32(1)
		switch v149 - int32(10) {
		case 0:
			if base.Ui32(v144) <= base.Ui32(l2) {
				v193 = v169
			} else {
				v182 = int32(1)
				v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144-v182)), 0, 1))))
				if v185 == int32(13) {
					v188 = int32(2)
				} else {
					v188 = v182
				}
				v193 = v188
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v193
			v198 = int32(1)
			return v198
		case 1, 2, 3:
			v193 = v169
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v193
			v198 = int32(1)
			return v198
		default:
			if base.Ui32(v149-int32(8232)) < base.Ui32(int32(2)) {
				v193 = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v193
				v198 = int32(1)
				return v198
			} else {
				if v149 == int32(133) {
					if l4 != 0 {
						v191 = int32(2)
					} else {
						v191 = int32(1)
					}
					v193 = v191
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v193
					v198 = int32(1)
					return v198
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F__pcre2_xclass_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v489 int32
	_ = v489
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v529 int32
	_ = v529
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v561 int32
	_ = v561
	var v567 int32
	_ = v567
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v658 int32
	_ = v658
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v696 int32
	_ = v696
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v828 int32
	_ = v828
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v883 int32
	_ = v883
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v930 int32
	_ = v930
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v972 int32
	_ = v972
	var v976 int32
	_ = v976
	var v981 int32
	_ = v981
	var v985 int32
	_ = v985
	var v998 int32
	_ = v998
	v29 = l1 + int32(1)
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v30&int32(2) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(l0) <= base.Ui32(int32(255)) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v47 = v29
	goto L3
L3:
	;
	v50 = int32(1)
	v51 = (v30 ^ int32(-1)) & v50
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if base.Ui32((v52-int32(3))&int32(255)) <= base.Ui32(v50) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(base.Ui32(l0)>>(uint(int32(3))%32)))), 0, 1))))
	return int32(base.Ui32(v38)>>(uint(l0&int32(7))%32)) & int32(1)
L5:
	;
	goto L6
L6:
	;
	v47 = l1 + int32(33)
	goto L3
L7:
	;
	return v998
L8:
	;
	v61 = int32(-6)
	v70 = int32(-10)
	v88 = base.B2i32(base.Ui32(l0-int32(8298)) < base.Ui32(int32(-4)))
	v93 = base.I32_div_s(l0, int32(128))
	v94 = int32(1)
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93<<(uint(v94)%32)+int32(16106256))), 0, 2))))
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(8))%32)+int32(16123664)+(l0-v93<<(uint(int32(7))%32))<<(uint(v94)%32))), 0, 2))))
	v113 = v109*int32(12) + int32(16087488)
	v119 = l0 - int32(9)
	v147 = v52
	v149 = v47
	goto L11
L9:
	;
	v417 = v52
	v419 = v47
	goto L10
L10:
	;
	if base.Ui32(v417&int32(255)) <= base.Ui32(int32(15)) {
		goto L95
	} else {
		goto L96
	}
L11:
	;
	v176 = base.B2i32(v147&int32(255) == int32(3))
	v177 = int32(0)
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(1))), 0, 1))))
	switch v180 {
	case 0:
		goto L29
	case 1:
		goto L28
	case 2:
		goto L27
	case 3:
		goto L26
	case 4:
		goto L25
	case 5:
		goto L24
	case 6, 7:
		goto L23
	case 8:
		goto L22
	default:
		v998 = v177
		goto L7
	case 10:
		goto L21
	case 11:
		goto L20
	case 12:
		goto L19
	case 14:
		goto L18
	case 15:
		goto L17
	case 16:
		goto L16
	case 17:
		goto L15
	}
L12:
	;
	v417 = v409
	v419 = v408
	goto L10
L13:
	;
	v407 = int32(3)
	v408 = v149 + v407
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	if base.Ui32((v409-v407)&int32(255)) < base.Ui32(int32(2)) {
		v147 = v409
		v149 = v408
		goto L11
	} else {
		goto L94
	}
L14:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395<<(uint(int32(2))%32))), 16075744, 4)))
	if v176^base.B2i32(v398 != int32(6)) == int32(0) {
		goto L13
	} else {
		goto L93
	}
L15:
	;
	if v176^base.B2i32(base.Ui32(l0-int32(65319)) < base.Ui32(v61))&base.B2i32(base.Ui32(l0-int32(65351)) < base.Ui32(v61))&(base.B2i32(base.Ui32(l0-int32(58)) < base.Ui32(v70))&base.B2i32(base.Ui32(l0&int32(-33)-int32(71)) < base.Ui32(v61))&base.B2i32(base.Ui32(l0-int32(65306)) < base.Ui32(v70))) == int32(0) {
		goto L13
	} else {
		goto L92
	}
L16:
	;
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377<<(uint(int32(2))%32))), 16075744, 4)))
	if base.B2i32(v380 != int32(4))&(base.B2i32(base.Ui32(int32(127)) < base.Ui32(l0))|base.B2i32(v380 != int32(5)))^v176 == int32(0) {
		goto L13
	} else {
		goto L91
	}
L17:
	;
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	if base.Ui32(int32(253)) < base.Ui32((v360-int32(29))&int32(255)) {
		v374 = int32(0)
		goto L87
	} else {
		goto L88
	}
L18:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343<<(uint(int32(2))%32))), 16075744, 4)))
	switch v346 {
	case 0:
		goto L82
	default:
		goto L81
	case 6:
		v356 = v177
		goto L80
	}
L19:
	;
	v322 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10, 2))))
	v325 = int32(2)
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v325)), 0, 1))))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322&int32(4095)<<(uint(v325)%32)+int32(16085952)+int32(base.Ui32(v331)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if (v176^int32(base.Ui32(v337)>>(uint(v331)%32)))&int32(1) != 0 {
		goto L13
	} else {
		goto L79
	}
L20:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(2))), 0, 1))))
	v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 2))))
	if v176^base.B2i32(v313 != int32(base.Ui32(v314)>>(uint(int32(11))%32))) == int32(0) {
		goto L13
	} else {
		goto L78
	}
L21:
	;
	if base.B2i32(base.Ui32(int32(159)) < base.Ui32(l0)) == int32(0) {
		goto L69
	} else {
		goto L70
	}
L22:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277<<(uint(int32(2))%32))), 16075744, 4)))
	if v280 == int32(1) {
		goto L63
	} else {
		goto L64
	}
L23:
	;
	if base.B2i32(int32(6157) < l0) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L24:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249<<(uint(int32(2))%32))), 16075744, 4)))
	if v252 != int32(1) {
		goto L42
	} else {
		goto L43
	}
L25:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(2))), 0, 1))))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v225 != v226 {
		goto L37
	} else {
		goto L38
	}
L26:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(2))), 0, 1))))
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v176^base.B2i32(v216 != v217) == int32(0) {
		goto L13
	} else {
		goto L36
	}
L27:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(2))), 0, 1))))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	if v176^base.B2i32(v207 != v208) == int32(0) {
		goto L13
	} else {
		goto L35
	}
L28:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	v194 = int32(2)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193<<(uint(v194)%32))), 16075744, 4)))
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v194)), 0, 1))))
	if v176^base.B2i32(v196 != v199) == int32(0) {
		goto L13
	} else {
		goto L34
	}
L29:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	switch v181 - int32(5) {
	case 0, 4:
		goto L30
	default:
		goto L31
	}
L30:
	;
	if v176 == int32(0) {
		goto L13
	} else {
		goto L33
	}
L31:
	;
	if v176^base.B2i32(v181 != int32(8)) == int32(0) {
		goto L13
	} else {
		goto L32
	}
L32:
	;
	return v51
L33:
	;
	return v51
L34:
	;
	return v51
L35:
	;
	return v51
L36:
	;
	return v51
L37:
	;
	v228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 2))))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228&int32(1023)<<(uint(int32(2))%32)+int32(16084048)+int32(base.Ui32(v225)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if (v176^int32(base.Ui32(v240)>>(uint(v225)%32)))&int32(1) != 0 {
		goto L13
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if v176 == int32(0) {
		goto L13
	} else {
		goto L41
	}
L40:
	;
	return v51
L41:
	;
	return v51
L42:
	;
	if v176^base.B2i32(v252 != int32(3)) == int32(0) {
		goto L13
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	if v176 == int32(0) {
		goto L13
	} else {
		goto L46
	}
L45:
	;
	return v51
L46:
	;
	return v51
L47:
	;
	if v176 == int32(0) {
		goto L13
	} else {
		goto L62
	}
L48:
	;
	if base.B2i32(int32(132) < l0) == int32(0) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	switch l0 + int32(-8192) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		goto L47
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto L14
	default:
		goto L59
	}
L51:
	;
	if base.Ui32(int32(23)) < base.Ui32(v119) {
		goto L14
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if l0 == int32(133) {
		goto L47
	} else {
		goto L56
	}
L54:
	;
	if int32(1)<<(uint(v119)%32)&int32(8388639) != 0 {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	goto L14
L56:
	;
	if l0 == int32(160) {
		goto L47
	} else {
		goto L57
	}
L57:
	;
	if base.B2i32(l0 == int32(5760)) == int32(0) {
		goto L14
	} else {
		goto L58
	}
L58:
	;
	goto L47
L59:
	;
	if l0 == int32(12288) {
		goto L47
	} else {
		goto L60
	}
L60:
	;
	if l0 != int32(6158) {
		goto L14
	} else {
		goto L61
	}
L61:
	;
	goto L47
L62:
	;
	return v51
L63:
	;
	if v176 == int32(0) {
		goto L13
	} else {
		goto L68
	}
L64:
	;
	if v277 == int32(12) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	if v280 == int32(3) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	if v176^base.B2i32(v277 != int32(16)) == int32(0) {
		goto L13
	} else {
		goto L67
	}
L67:
	;
	return v51
L68:
	;
	return v51
L69:
	;
	if l0 == int32(36) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	if v176^base.B2i32(l0&int32(-2048) == int32(55296)) == int32(0) {
		goto L13
	} else {
		goto L77
	}
L72:
	;
	if v176 == int32(0) {
		goto L13
	} else {
		goto L76
	}
L73:
	;
	if l0 == int32(64) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	if v176^base.B2i32(l0 != int32(96)) == int32(0) {
		goto L13
	} else {
		goto L75
	}
L75:
	;
	return v51
L76:
	;
	return v51
L77:
	;
	return v51
L78:
	;
	return v51
L79:
	;
	return v51
L80:
	;
	if v176 != v356 {
		goto L13
	} else {
		goto L86
	}
L81:
	;
	v356 = int32(1)
	goto L80
L82:
	;
	if v343&int32(255) != int32(1) {
		v356 = v177
		goto L80
	} else {
		goto L83
	}
L83:
	;
	if l0 == int32(1564) {
		v356 = v177
		goto L80
	} else {
		goto L84
	}
L84:
	;
	if l0 == int32(6158) {
		v356 = v177
		goto L80
	} else {
		goto L85
	}
L85:
	;
	v356 = v88
	goto L80
L86:
	;
	return v51
L87:
	;
	if v374 != v176 {
		goto L13
	} else {
		goto L90
	}
L88:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360<<(uint(int32(2))%32))), 16075744, 4)))
	if v370 != 0 {
		v374 = int32(1)
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v374 = base.B2i32(v360 == int32(1)) & (v88 & base.B2i32(l0 != int32(1564)))
	goto L87
L90:
	;
	return v51
L91:
	;
	return v51
L92:
	;
	return v51
L93:
	;
	return v51
L94:
	;
	goto L12
L95:
	;
	if v417&int32(255) != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	v767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 3, 1))))
	v770 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 2, 1))))
	v774 = l2 - (v767<<(uint(int32(1))%32) | v770<<(uint(int32(9))%32))
	v775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 1, 1))))
	if base.Ui32(int32(32768)) <= base.Ui32(l0) {
		goto L146
	} else {
		goto L147
	}
L98:
	;
	v450 = v417
	v452 = v419
	goto L101
L99:
	;
	goto L100
L100:
	;
	return v30 & int32(1)
L101:
	;
	v477 = v452 + int32(2)
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 1, 1))))
	if base.Ui32(v478) < base.Ui32(int32(192)) {
		v590 = v478
		v594 = v477
		goto L103
	} else {
		goto L104
	}
L102:
	;
	goto L100
L103:
	;
	if v450&int32(255) == int32(1) {
		goto L118
	} else {
		goto L119
	}
L104:
	;
	if v478&int32(32) == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 2, 1))))
	v590 = v478<<(uint(int32(6))%32)&int32(1984) | v489&int32(63)
	v594 = v452 + int32(3)
	goto L103
L106:
	;
	goto L107
L107:
	;
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 1))))
	v497 = v495 & int32(63)
	if v478&int32(16) == int32(0) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 3, 1))))
	v590 = v502&int32(63) | (v478<<(uint(int32(12))%32)&int32(61440) | v497<<(uint(int32(6))%32))
	v594 = v452 + int32(4)
	goto L103
L109:
	;
	goto L110
L110:
	;
	if v478&int32(8) == int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 4, 1))))
	v520 = int32(63)
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 3, 1))))
	v590 = v519&v520 | (v478<<(uint(int32(18))%32)&int32(1835008) | v497<<(uint(int32(12))%32) | v529&v520<<(uint(int32(6))%32))
	v594 = v452 + int32(5)
	goto L103
L112:
	;
	goto L113
L113:
	;
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 5, 1))))
	v539 = int32(63)
	v540 = v538 & v539
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 4, 1))))
	v543 = v541 & v539
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 3, 1))))
	v546 = v544 & v539
	if v478&int32(4) == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v561 = int32(6)
	v590 = v478<<(uint(int32(24))%32)&int32(50331648) | v497<<(uint(int32(18))%32) | v546<<(uint(int32(12))%32) | v543<<(uint(v561)%32) | v540
	v594 = v452 + v561
	goto L103
L115:
	;
	goto L116
L116:
	;
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 6, 1))))
	v590 = v567&int32(63) | (v478<<(uint(int32(30))%32)&int32(1073741824) | v497<<(uint(int32(24))%32) | v546<<(uint(int32(18))%32) | v543<<(uint(int32(12))%32) | v540<<(uint(int32(6))%32))
	v594 = v452 + int32(7)
	goto L103
L117:
	;
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 1))))
	if v736 != 0 {
		v450 = v736
		v452 = v732
		goto L101
	} else {
		goto L143
	}
L118:
	;
	if base.Ui32(v590) < base.Ui32(l0) {
		v732 = v594
		goto L117
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v606 = v594 + int32(1)
	v607 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 1))))
	if base.Ui32(v607) < base.Ui32(int32(192)) {
		v718 = v607
		v723 = v606
		goto L125
	} else {
		goto L126
	}
L121:
	;
	if l0 == v590 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v603 = v51
	goto L124
L123:
	;
	v603 = v30 & int32(1)
	goto L124
L124:
	;
	return v603
L125:
	;
	if base.Ui32(v718) < base.Ui32(l0) {
		v732 = v723
		goto L117
	} else {
		goto L139
	}
L126:
	;
	if v607&int32(32) == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 1, 1))))
	v718 = v607<<(uint(int32(6))%32)&int32(1984) | v618&int32(63)
	v723 = v594 + int32(2)
	goto L125
L128:
	;
	goto L129
L129:
	;
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 1))))
	v626 = v624 & int32(63)
	if v607&int32(16) == int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v631 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 2, 1))))
	v718 = v631&int32(63) | (v607<<(uint(int32(12))%32)&int32(61440) | v626<<(uint(int32(6))%32))
	v723 = v594 + int32(3)
	goto L125
L131:
	;
	goto L132
L132:
	;
	if v607&int32(8) == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 3, 1))))
	v649 = int32(63)
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 2, 1))))
	v718 = v648&v649 | (v607<<(uint(int32(18))%32)&int32(1835008) | v626<<(uint(int32(12))%32) | v658&v649<<(uint(int32(6))%32))
	v723 = v594 + int32(4)
	goto L125
L134:
	;
	goto L135
L135:
	;
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 4, 1))))
	v668 = int32(63)
	v669 = v667 & v668
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 3, 1))))
	v672 = v670 & v668
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 2, 1))))
	v675 = v673 & v668
	if v607&int32(4) == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v718 = v607<<(uint(int32(24))%32)&int32(50331648) | v626<<(uint(int32(18))%32) | v675<<(uint(int32(12))%32) | v672<<(uint(int32(6))%32) | v669
	v723 = v594 + int32(5)
	goto L125
L137:
	;
	goto L138
L138:
	;
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 5, 1))))
	v712 = int32(6)
	v718 = v696&int32(63) | (v607<<(uint(int32(30))%32)&int32(1073741824) | v626<<(uint(int32(24))%32) | v675<<(uint(int32(18))%32) | v672<<(uint(int32(12))%32) | v669<<(uint(v712)%32))
	v723 = v594 + v712
	goto L125
L139:
	;
	if base.Ui32(l0) < base.Ui32(v590) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v728 = v30 & int32(1)
	goto L142
L141:
	;
	v728 = v51
	goto L142
L142:
	;
	return v728
L143:
	;
	goto L102
L144:
	;
	v893 = int32(3)
	v894 = v788 & v893
	if v894 != v893 {
		goto L168
	} else {
		goto L169
	}
L145:
	;
	if v806 != 0 {
		goto L155
	} else {
		goto L156
	}
L146:
	;
	v778 = int32(3)
	v779 = v775 & v778
	if v779 != v778 {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	v796 = v775
	v797 = v774
	goto L148
L148:
	;
	v799 = int32(3)
	v800 = v796 & v799
	if v800 != v799 {
		v806 = v800
		v807 = v797
		goto L145
	} else {
		goto L153
	}
L149:
	;
	v785 = v779
	v786 = v774
	goto L151
L150:
	;
	v782 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 2))))
	v785 = v782
	v786 = v774 + int32(2)
	goto L151
L151:
	;
	v788 = int32(base.Ui32(v775) >> (uint(int32(3)) % 32))
	v791 = v786 + v785<<(uint(int32(1))%32)
	if base.Ui32(int32(65535)) < base.Ui32(l0) {
		goto L144
	} else {
		goto L152
	}
L152:
	;
	v796 = v788
	v797 = v791
	goto L148
L153:
	;
	v803 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 2))))
	v806 = v803
	v807 = v797 + int32(2)
	goto L145
L154:
	;
	v828 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807+v806<<(uint(int32(1))%32)-int32(2))), 0, 2))))
	if base.Ui32(v828) <= base.Ui32(v813) {
		goto L159
	} else {
		goto L160
	}
L155:
	;
	v808 = int32(1)
	v813 = l0<<(uint(v808)%32)&int32(65534) | v808
	v814 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 2))))
	if base.Ui32(v814) <= base.Ui32(v813) {
		goto L154
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	return base.B2i32(int32(base.Ui32(v796)>>(uint(int32(2))%32))&int32(1) == v51)
L158:
	;
	goto L157
L159:
	;
	return base.B2i32(v51 == base.B2i32(v828&int32(1) == int32(0))|base.B2i32(v828 == v813))
L160:
	;
	goto L161
L161:
	;
	v846 = int32(0)
	v848 = v806 - int32(2)
	goto L162
L162:
	;
	v868 = v846 + v848
	v870 = int32(base.Ui32(v868) >> (uint(int32(1)) % 32))
	v874 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807+v868&int32(-2))), 0, 2))))
	if base.Ui32(v813) < base.Ui32(v874) {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	return base.B2i32(v51 == base.B2i32(v874&int32(1) == int32(0))|base.B2i32(v874 == v813))
L164:
	;
	v848 = v870 - int32(1)
	goto L162
L165:
	;
	goto L166
L166:
	;
	v878 = int32(1)
	v879 = v870 + v878
	v883 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807+v879<<(uint(v878)%32))), 0, 2))))
	if base.Ui32(v883) <= base.Ui32(v813) {
		v846 = v879
		goto L162
	} else {
		goto L167
	}
L167:
	;
	goto L163
L168:
	;
	v900 = v894
	v901 = v791
	goto L170
L169:
	;
	v897 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 2))))
	v900 = v897
	v901 = v791 + int32(2)
	goto L170
L170:
	;
	v904 = v901 + v900<<(uint(int32(1))%32)
	v906 = int32(base.Ui32(v775) >> (uint(int32(6)) % 32))
	if v906 != int32(3) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v912 = v906
	v913 = v904
	goto L173
L172:
	;
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 0, 4)))
	v912 = v909
	v913 = v904 + int32(4)
	goto L173
L173:
	;
	if v912 != 0 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913+v912<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	if base.Ui32(v930) <= base.Ui32(v917) {
		goto L179
	} else {
		goto L180
	}
L175:
	;
	v914 = int32(1)
	v917 = l0<<(uint(v914)%32) | v914
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 0, 4)))
	if base.Ui32(v918) <= base.Ui32(v917) {
		goto L174
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	return base.B2i32(v51 == v417&int32(1))
L178:
	;
	goto L177
L179:
	;
	return base.B2i32(v51 == base.B2i32(v930&int32(1) == int32(0))|base.B2i32(v917 == v930))
L180:
	;
	goto L181
L181:
	;
	v947 = int32(0)
	v948 = v912 - int32(2)
	goto L182
L182:
	;
	v972 = int32(base.Ui32(v947+v948) >> (uint(int32(1)) % 32))
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913+v972<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v917) < base.Ui32(v976) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	v998 = base.B2i32(v51 == base.B2i32(v976&int32(1) == int32(0))|base.B2i32(v917 == v976))
	goto L7
L184:
	;
	v948 = v972 - int32(1)
	goto L182
L185:
	;
	goto L186
L186:
	;
	v981 = v972 + int32(1)
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913+v981<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v985) <= base.Ui32(v917) {
		v947 = v981
		goto L182
	} else {
		goto L187
	}
L187:
	;
	goto L183
}

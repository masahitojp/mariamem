package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_Find(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v3 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	if l1 == v5 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return v3
L7:
	;
	goto L8
L8:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 4)))
	if v8 != 0 {
		v3 = v8
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F_TLSX_KeyShare_Choose(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v142 int32
	_ = v142
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	v7 = int32(0)
	v13 = int32(-173)
	if l0 == v7 {
		v246 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v246
L2:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v16&int32(3) != 0 {
		v246 = v13
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v19)
	if l1 == v19 {
		v235 = v7
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v235
	v240 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v240)
	v246 = int32(0)
	goto L1
L5:
	;
	v25 = l1
	goto L6
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v35 != int32(51) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 1))))
	if v40 == int32(1) {
		v246 = int32(-310)
		goto L1
	} else {
		goto L12
	}
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	if v38 != 0 {
		v25 = v38
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v235 = v7
	goto L4
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v43 == int32(0) {
		v235 = v7
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v56 = v43
	v57 = v7
	v58 = int32(10)
	goto L14
L14:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	if v61 == int32(0) {
		v222 = v57
		v223 = v58
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v235 = v222
	goto L4
L16:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 36, 4)))
	if v226 != 0 {
		v56 = v226
		v57 = v222
		v58 = v223
		goto L14
	} else {
		goto L68
	}
L17:
	;
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	v67 = l1
	goto L19
L18:
	;
	v115 = v103
	goto L28
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v77 == int32(10) {
		v103 = v67
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 344, 4)))
	if v82 == int32(0) {
		v222 = v57
		v223 = v58
		goto L16
	} else {
		goto L23
	}
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	if v80 != 0 {
		v67 = v80
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v87 = v82
	goto L24
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	if v97 == int32(10) {
		v103 = v87
		goto L18
	} else {
		goto L26
	}
L25:
	;
	v222 = v57
	v223 = v58
	goto L16
L26:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v100 != 0 {
		v87 = v100
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v125 == int32(0) {
		v222 = v57
		v223 = v58
		goto L16
	} else {
		goto L30
	}
L29:
	;
	if v64&int32(65280) != int32(256) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 2))))
	if v128 != v64 {
		v115 = v125
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	if base.Ui32(int32(41)) < base.Ui32(v64) {
		v222 = v57
		v223 = v58
		goto L16
	} else {
		goto L35
	}
L33:
	;
	v156 = v64
	goto L34
L34:
	;
	if v156 != int32(256) {
		goto L47
	} else {
		goto L48
	}
L35:
	;
	if base.Ui32(int32(255)) < base.Ui32(v64) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v154 != 0 {
		v222 = v57
		v223 = v58
		goto L16
	} else {
		goto L46
	}
L37:
	;
	v154 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(int32(46)) < base.Ui32(v64) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v154 = int32(1)
	goto L36
L41:
	;
	goto L42
L42:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 908, 4)))
	if base.Ui32(int32(32)) <= base.Ui32(v64) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v154 = int32(base.Ui32(v142)>>(uint(v64-int32(32))%32)) & int32(1)
	goto L36
L44:
	;
	goto L45
L45:
	;
	v154 = int32(base.Ui32(v142)>>(uint(v64)%32)) & int32(1)
	goto L36
L46:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	v156 = v155
	goto L34
L47:
	;
	if int32(1)<<(uint(v156)%32)&int32(60817408) != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v168 = int32(1)
	goto L49
L49:
	;
	if v168 == int32(0) {
		v222 = v57
		v223 = v58
		goto L16
	} else {
		goto L53
	}
L50:
	;
	v166 = base.B2i32(base.Ui32(v156) <= base.Ui32(int32(25)))
	goto L52
L51:
	;
	v166 = int32(0)
	goto L52
L52:
	;
	v168 = v166
	goto L49
L53:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))))
	if v171 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v211 = base.B2i32(v199 != int32(-1)) & base.B2i32(v199 < v58)
	if v211 != 0 {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v199 = int32(0)
	goto L54
L56:
	;
	goto L57
L57:
	;
	v178 = l0 + int32(928)
	v179 = int32(0)
	goto L58
L58:
	;
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 2))))
	if v156 == v188 {
		v199 = v179
		goto L54
	} else {
		goto L60
	}
L59:
	;
	v199 = int32(-1)
	goto L54
L60:
	;
	v193 = v179 + int32(1)
	if v171 != v193 {
		v178 = v178 + int32(2)
		v179 = v193
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v212 = v199
	goto L64
L63:
	;
	v212 = v58
	goto L64
L64:
	;
	if v211 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v213 = v56
	goto L67
L66:
	;
	v213 = v57
	goto L67
L67:
	;
	v222 = v213
	v223 = v212
	goto L16
L68:
	;
	goto L15
}
func F_TLSX_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v305 int32
	_ = v305
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v367 int32
	_ = v367
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v472 int32
	_ = v472
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v508, v508__h uint64
	_, _ = v508, v508__h
	var v510, v510__h uint64
	_, _ = v510, v510__h
	var v512, v512__h uint64
	_, _ = v512, v512__h
	var v514, v514__h uint64
	_, _ = v514, v514__h
	var v516, v516__h uint64
	_, _ = v516, v516__h
	var v528 int32
	_ = v528
	var v537 int32
	_ = v537
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v573 int32
	_ = v573
	var v582, v582__h uint64
	_, _ = v582, v582__h
	var v584, v584__h uint64
	_, _ = v584, v584__h
	var v587, v587__h uint64
	_, _ = v587, v587__h
	var v589 int32
	_ = v589
	var v590, v590__h uint64
	_, _ = v590, v590__h
	var v592, v592__h uint64
	_, _ = v592, v592__h
	var v595, v595__h uint64
	_, _ = v595, v595__h
	var v599, v599__h uint64
	_, _ = v599, v599__h
	var v601, v601__h uint64
	_, _ = v601, v601__h
	var v607 int32
	_ = v607
	var v640 int32
	_ = v640
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v734 int32
	_ = v734
	var v739 int32
	_ = v739
	var v742 int64
	_ = v742
	var v745, v745__h uint64
	_, _ = v745, v745__h
	var v749, v749__h uint64
	_, _ = v749, v749__h
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v759 int32
	_ = v759
	var v767 int32
	_ = v767
	var v775 int32
	_ = v775
	var v780 int32
	_ = v780
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v838 int32
	_ = v838
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v881 int32
	_ = v881
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v980 int32
	_ = v980
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1001, v1001__h uint64
	_, _ = v1001, v1001__h
	var v1002 int32
	_ = v1002
	var v1005, v1005__h uint64
	_, _ = v1005, v1005__h
	var v1008 int32
	_ = v1008
	var v1016 int32
	_ = v1016
	var v1020 int32
	_ = v1020
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1087 int32
	_ = v1087
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1119 int32
	_ = v1119
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1147 int32
	_ = v1147
	var v1167 int32
	_ = v1167
	var v1175 int32
	_ = v1175
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1206 int32
	_ = v1206
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1243 int32
	_ = v1243
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1266 int32
	_ = v1266
	var v1282 int32
	_ = v1282
	v6 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(1472)
	m.G0 = v30
	v32 = int32(-173)
	if l0 == v6 {
		v1282 = v32
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v30 + int32(1472)
	return v1282
L2:
	;
	if l1 == int32(0) {
		v1282 = v32
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v41 = base.B2i32(l3 == int32(1)) | base.B2i32(l3 == int32(13))
	if v41&base.B2i32(l4 == int32(0)) != 0 {
		v1282 = v32
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 1))) = uint8(v45)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 8))) = int64(0)
	if l2 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v56 = l0 + int32(494)
	v58 = l3 - int32(1)
	v62 = (l3 - int32(3)) & int32(255)
	v64 = base.B2i32(base.Ui32(v62) < base.Ui32(int32(254)))
	v66 = base.B2i32(base.Ui32(int32(6)) < base.Ui32(l3))
	v76 = v6
	v82 = v6
	v95 = v6
	goto L8
L6:
	;
	v1175 = v6
	v1196 = int32(0)
	goto L7
L7:
	;
	v1197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 2))) = uint16(v1197)
	v1200 = l0 + int32(494)
	v1202 = v30 + int32(4)
	v1203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 1))))
	v1204 = int32(3)
	v1206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 1, 1))))
	goto L260
L8:
	;
	v96 = int32(-328)
	if l2-int32(4) < v76 {
		v1282 = v96
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v1175 = v1147
	v1196 = v1167
	goto L7
L10:
	;
	v100 = int32(65535)
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v82+int32(2))&v100)), 0, 2))))
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v76)), 0, 2))))
	v106 = int32(8)
	v110 = v105<<(uint(v106)%32) | int32(base.Ui32(v105)>>(uint(v106)%32))
	v112 = v110 & v100
	if base.B2i32(base.Ui32(int32(63)) <= base.Ui32(v112))&base.B2i32(v112 != int32(65281)) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v112 == int32(65281) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v144 = v82 + int32(4)
	v145 = int32(65535)
	v146 = v144 & v145
	v148 = int32(8)
	v152 = v103<<(uint(v148)%32) | int32(base.Ui32(v103)>>(uint(v148)%32))
	v154 = v152 & v145
	if l2-v146 < v154 {
		v1282 = v96
		goto L1
	} else {
		goto L20
	}
L14:
	;
	v125 = int32(63)
	goto L16
L15:
	;
	v125 = v110
	goto L16
L16:
	;
	v130 = v30 + int32(32) + int32(base.Ui32(v125&int32(65528))>>(uint(int32(3))%32))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	v135 = int32(1) << (uint(v125&int32(7)) % 32)
	if v131&v135 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v1282 = int32(-457)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v138 = v131 | v135
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))) = uint8(v138)
	goto L13
L20:
	;
	switch v58 {
	case 0:
		goto L42
	case 1, 5:
		goto L41
	default:
		goto L40
	}
L21:
	;
	goto L9
L22:
	;
	if v1119 != 0 {
		goto L253
	} else {
		goto L254
	}
L23:
	;
	v1097 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 30, 2))) = uint16(v1097)
	v1100 = v30 + int32(30)
	v1101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 1))))
	v1104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 1, 1))))
	goto L252
L24:
	;
	v1074 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 2))) = uint16(v1074)
	v1077 = v30 + int32(28)
	v1078 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 0, 1))))
	v1079 = int32(3)
	v1081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 1, 1))))
	goto L247
L25:
	;
	v908 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 26, 2))) = uint16(v908)
	v911 = v30 + int32(26)
	v912 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 0, 1))))
	v913 = int32(3)
	v915 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 1, 1))))
	goto L217
L26:
	;
	v867 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 2))) = uint16(v867)
	v870 = v30 + int32(24)
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 1))))
	v872 = int32(3)
	v874 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 1, 1))))
	goto L206
L27:
	;
	v860 = int32(-424)
	if base.Ui32(int32(6)) < base.Ui32(l3) {
		v1282 = v860
		goto L1
	} else {
		goto L204
	}
L28:
	;
	v684 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v684 == int32(3) {
		goto L169
	} else {
		goto L170
	}
L29:
	;
	if v64 == int32(0) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L166
	}
L30:
	;
	if v64 == int32(0) {
		v1119 = v677
		v1134 = v95
		goto L22
	} else {
		goto L165
	}
L31:
	;
	v437 = l1 + v146
	v438 = int32(-388)
	if v154 == int32(0) {
		v640 = v438
		goto L118
	} else {
		goto L119
	}
L32:
	;
	v418 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 18, 2))) = uint16(v418)
	v421 = v30 + int32(18)
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	v423 = int32(3)
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 1, 1))))
	goto L110
L33:
	;
	if v64 == int32(0) {
		v1119 = v412
		v1134 = v95
		goto L22
	} else {
		goto L109
	}
L34:
	;
	v390 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 2))) = uint16(v390)
	v393 = v30 + int32(16)
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
	v395 = int32(3)
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 1, 1))))
	goto L102
L35:
	;
	v268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 14, 2))) = uint16(v268)
	v271 = v30 + int32(14)
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
	v273 = int32(3)
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 1, 1))))
	goto L83
L36:
	;
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 2))) = uint16(v247)
	v250 = v30 + int32(12)
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	v252 = int32(3)
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))))
	goto L76
L37:
	;
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10, 2))) = uint16(v233)
	v236 = v30 + int32(10)
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
	v238 = int32(3)
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 1, 1))))
	goto L72
L38:
	;
	v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 2))) = uint16(v216)
	v219 = v30 + int32(8)
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v221 = int32(3)
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	goto L67
L39:
	;
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 6, 2))) = uint16(v202)
	v205 = v30 + int32(6)
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	v207 = int32(3)
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 1, 1))))
	goto L64
L40:
	;
	v181 = int32(0)
	switch v112 - int32(1) {
	case 0:
		goto L38
	case 1, 5, 6, 7, 8, 11, 13, 14, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 43, 44, 45, 47, 48:
		v1119 = v181
		v1134 = v95
		goto L22
	case 2:
		v201 = v181
		goto L39
	case 3:
		v232 = v181
		goto L37
	case 4:
		v389 = v181
		goto L34
	case 9:
		goto L36
	case 10:
		goto L35
	case 12:
		goto L28
	case 15:
		goto L29
	case 16:
		v412 = v181
		goto L33
	case 22:
		v417 = v181
		goto L32
	case 34:
		v677 = v181
		goto L30
	case 42:
		v859 = v181
		goto L27
	case 46:
		goto L25
	case 49:
		goto L26
	case 50:
		goto L24
	default:
		goto L59
	}
L41:
	;
	v169 = int32(1)
	v170 = int32(0)
	switch v112 - v169 {
	case 0, 10, 18, 19, 50, 53:
		v177 = v169
		goto L53
	case 1, 5, 6, 7, 8, 11, 14, 17, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 41, 44, 45, 47, 48, 51, 52:
		v1119 = v170
		v1134 = v95
		goto L22
	case 2:
		v201 = v170
		goto L39
	case 3:
		v232 = v170
		goto L37
	case 4:
		v389 = v170
		goto L34
	case 9, 12, 15, 40, 49:
		goto L55
	case 13, 43, 46:
		goto L54
	case 16:
		v412 = v170
		goto L33
	case 22:
		v417 = v170
		goto L32
	case 34:
		v677 = v170
		goto L30
	case 42:
		v859 = v170
		goto L27
	default:
		goto L56
	}
L42:
	;
	v157 = int32(0)
	switch v112 {
	case 0:
		v167 = int32(4)
		goto L43
	case 1, 11, 19, 20, 45, 51, 54:
		goto L48
	case 2, 6, 7, 8, 9, 12, 15, 18, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 42, 43, 46, 48, 49, 52, 53:
		v1119 = v157
		v1134 = v95
		goto L22
	case 3, 10, 13, 16, 41, 50:
		goto L47
	case 4:
		goto L23
	case 5:
		goto L46
	case 14, 44, 47:
		goto L45
	case 17:
		goto L44
	case 23:
		v417 = v157
		goto L32
	default:
		goto L49
	}
L43:
	;
	if base.Ui32(v167) <= base.Ui32(v154) {
		goto L40
	} else {
		goto L52
	}
L44:
	;
	v167 = int32(7)
	goto L43
L45:
	;
	v167 = int32(3)
	goto L43
L46:
	;
	v167 = int32(5)
	goto L43
L47:
	;
	v167 = int32(2)
	goto L43
L48:
	;
	v167 = int32(1)
	goto L43
L49:
	;
	if v112 == int32(65037) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if v112 != int32(65281) {
		v1119 = v157
		v1134 = v95
		goto L22
	} else {
		goto L51
	}
L51:
	;
	goto L48
L52:
	;
	v1282 = v96
	goto L1
L53:
	;
	if base.Ui32(v154) < base.Ui32(v177) {
		v1282 = v96
		goto L1
	} else {
		goto L58
	}
L54:
	;
	v177 = int32(3)
	goto L53
L55:
	;
	v177 = int32(2)
	goto L53
L56:
	;
	if v112 == int32(65281) {
		v177 = v169
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v1119 = v170
	v1134 = v95
	goto L22
L58:
	;
	goto L40
L59:
	;
	if v112 != int32(65281) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L60
	}
L60:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 2))) = uint16(v186)
	v189 = v30 + int32(20)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	v191 = int32(3)
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 1, 1))))
	goto L61
L61:
	;
	if base.B2i32(v190 == v191)&base.B2i32(base.Ui32(v191) < base.Ui32(v193)) != 0 {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L62
	}
L62:
	;
	if v64 == int32(0) {
		goto L31
	} else {
		goto L63
	}
L63:
	;
	v1282 = int32(-424)
	goto L1
L64:
	;
	if base.Ui32(int32(253)) < base.Ui32(v62) {
		v1119 = v201
		v1134 = v95
		goto L22
	} else {
		goto L65
	}
L65:
	;
	if base.B2i32(v206 == v207)&base.B2i32(base.Ui32(v207) < base.Ui32(v209)) != 0 {
		v1119 = v201
		v1134 = v95
		goto L22
	} else {
		goto L66
	}
L66:
	;
	v1282 = int32(-424)
	goto L1
L67:
	;
	if base.B2i32(v220 == v221)&base.B2i32(base.Ui32(v221) < base.Ui32(v223)) != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	switch v58 {
	case 0, 7:
		v1119 = v181
		v1134 = v95
		goto L22
	default:
		v1282 = int32(-424)
		goto L1
	}
L69:
	;
	goto L70
L70:
	;
	if v64 == int32(0) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L71
	}
L71:
	;
	v1282 = int32(-424)
	goto L1
L72:
	;
	if l3 == int32(1) {
		v1119 = v232
		v1134 = v95
		goto L22
	} else {
		goto L73
	}
L73:
	;
	if base.B2i32(v237 == v238)&base.B2i32(base.Ui32(v238) < base.Ui32(v240)) != 0 {
		v1119 = v232
		v1134 = v95
		goto L22
	} else {
		goto L74
	}
L74:
	;
	v1282 = int32(-424)
	goto L1
L75:
	;
	v264 = F_TLSX_SupportedCurve_Parse(m, l0, l1+v146, v154, v41, l0+int32(4496))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L81
	} else {
		goto L82
	}
L76:
	;
	if base.B2i32(v251 == v252)&base.B2i32(base.Ui32(v252) < base.Ui32(v254)) != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	switch v58 {
	case 0, 7:
		goto L75
	default:
		v1282 = int32(-424)
		goto L1
	}
L78:
	;
	goto L79
L79:
	;
	if l3 == int32(1) {
		goto L75
	} else {
		goto L80
	}
L80:
	;
	v1282 = int32(-424)
	goto L1
L81:
	;
	return int32(0)
L82:
	;
	v1119 = v264
	v1134 = v95
	goto L22
L83:
	;
	if base.B2i32(v272 == v273)&base.B2i32(base.Ui32(v273) < base.Ui32(v275)) != 0 {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L84
	}
L84:
	;
	if base.Ui32(v62) < base.Ui32(int32(254)) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v1282 = int32(-424)
	goto L1
L86:
	;
	goto L87
L87:
	;
	v281 = int32(-328)
	if v154 == int32(0) {
		v367 = v281
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v1119 = v367
	v1134 = v95
	goto L22
L89:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v146)), 0, 1))))
	if v284+int32(1) != v154 {
		v367 = v281
		goto L88
	} else {
		goto L90
	}
L90:
	;
	if v41 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v367 = int32(0)
	goto L88
L92:
	;
	v291 = l0 + int32(4496)
	v293 = F_TLSX_UsePointFormat(m, v291, int32(0), v291)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L81
	} else {
		goto L93
	}
L93:
	;
	if v293 != int32(1) {
		v367 = v293
		goto L88
	} else {
		goto L94
	}
L94:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	if v297 == int32(0) {
		goto L91
	} else {
		goto L95
	}
L95:
	;
	v305 = v297
	goto L96
L96:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	if v327 != int32(11) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v331 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 12, 1))) = uint8(v331)
	goto L91
L98:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 16, 4)))
	if v330 != 0 {
		v305 = v330
		goto L96
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	goto L97
L101:
	;
	goto L91
L102:
	;
	if base.B2i32(v394 == v395)&base.B2i32(base.Ui32(v395) < base.Ui32(v397)) != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v401 = int32(-424)
	if base.Ui32(int32(13)) < base.Ui32(l3) {
		v1282 = v401
		goto L1
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	if v64 == int32(0) {
		v1119 = v389
		v1134 = v95
		goto L22
	} else {
		goto L108
	}
L106:
	;
	if int32(1)<<(uint(l3)%32)&int32(10242) == int32(0) {
		v1282 = v401
		goto L1
	} else {
		goto L107
	}
L107:
	;
	v1119 = v389
	v1134 = v95
	goto L22
L108:
	;
	v1282 = int32(-424)
	goto L1
L109:
	;
	v1282 = int32(-424)
	goto L1
L110:
	;
	if base.B2i32(v422 == v423)&base.B2i32(base.Ui32(v423) < base.Ui32(v425)) != 0 {
		v1119 = v417
		v1134 = v95
		goto L22
	} else {
		goto L111
	}
L111:
	;
	if base.Ui32(v62) < base.Ui32(int32(254)) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v1282 = int32(-424)
	goto L1
L113:
	;
	goto L114
L114:
	;
	if v154 != 0 {
		v1282 = v96
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v430 = int32(1)
	if l3 != v430 {
		v1119 = v417
		v1134 = v430
		goto L22
	} else {
		goto L116
	}
L116:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v433 | int32(16384)
	v1119 = v417
	v1134 = v430
	goto L22
L117:
	;
	v1119 = v675
	v1134 = v95
	goto L22
L118:
	;
	v646 = F_SendAlert(m, l0, int32(2), int32(40))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L81
	} else {
		goto L164
	}
L119:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v41 != 0 {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	v675 = int32(0)
	goto L117
L121:
	;
	if v607 != 0 {
		v640 = v607
		goto L118
	} else {
		goto L163
	}
L122:
	;
	if v441 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	goto L124
L124:
	;
	if v441 == int32(0) {
		v640 = v438
		goto L118
	} else {
		goto L155
	}
L125:
	;
	v445 = F_wolfSSL_UseSecureRenegotiation(m, l0)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L81
	} else {
		goto L131
	}
L126:
	;
	v453 = v441
	v454 = v438
	goto L127
L127:
	;
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))))
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
	if v456 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L128:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v450 == int32(0) {
		v607 = v449
		goto L121
	} else {
		goto L133
	}
L129:
	;
	v449 = v445
	goto L128
L130:
	;
	if v445 == int32(-388) {
		goto L129
	} else {
		goto L132
	}
L131:
	;
	switch v445 {
	case 0:
		goto L129
	case 1:
		v449 = int32(0)
		goto L128
	default:
		goto L130
	}
L132:
	;
	v640 = v445
	goto L118
L133:
	;
	v453 = v450
	v454 = v449
	goto L127
L134:
	;
	if v455&int32(255) != 0 {
		v607 = v454
		goto L121
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	if v455&int32(255) != int32(12) {
		v607 = v454
		goto L121
	} else {
		goto L145
	}
L137:
	;
	v461 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v461)
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v463 == int32(0) {
		goto L120
	} else {
		goto L138
	}
L138:
	;
	v472 = v463
	goto L139
L139:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 4)))
	if v493 != int32(65281) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v497 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 12, 1))) = uint8(v497)
	v675 = int32(0)
	goto L117
L141:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 16, 4)))
	if v496 != 0 {
		v472 = v496
		goto L139
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	goto L140
L144:
	;
	goto L120
L145:
	;
	if base.Ui32(v154) < base.Ui32(int32(13)) {
		v640 = int32(-132)
		goto L118
	} else {
		goto L146
	}
L146:
	;
	v508, v508__h = base.Simd_p_v128_load64_zero(m, v453, int32(8))
	v510, v510__h = base.Simd_p_v128_load64_zero(m, v437, int32(1))
	v512, v512__h = base.Simd_p_fx627(m, v508, v508__h, v510, v510__h)
	v514, v514__h = base.Simd_p_v128_load32_zero(m, v453, int32(16))
	v516, v516__h = base.Simd_p_v128_load32_zero(m, v437, int32(9))
	__sv1, __sv1__h = base.Simd_p_fx628(m, v512, v512__h, v514, v514__h, v516, v516__h)
	if base.Simd_p_i16x8_all_true(__sv1, __sv1__h) == int32(0) {
		v607 = v454
		goto L121
	} else {
		goto L147
	}
L147:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v528 == int32(0) {
		goto L120
	} else {
		goto L148
	}
L148:
	;
	v537 = v528
	goto L149
L149:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4)))
	if v558 != int32(65281) {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v562 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 12, 1))) = uint8(v562)
	v675 = int32(0)
	goto L117
L151:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 16, 4)))
	if v561 != 0 {
		v537 = v561
		goto L149
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	goto L150
L154:
	;
	goto L120
L155:
	;
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))))
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))))
	if v568 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	if v567&int32(255) != 0 {
		v640 = v438
		goto L118
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	if v154 != int32(25) {
		v640 = v438
		goto L118
	} else {
		goto L160
	}
L159:
	;
	v573 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))) = uint8(v573)
	goto L120
L160:
	;
	if v567&int32(255) != int32(24) {
		v640 = v438
		goto L118
	} else {
		goto L161
	}
L161:
	;
	v582, v582__h = base.Simd_p_v128_load64_zero(m, v441, int32(20))
	v584, v584__h = base.Simd_p_v128_load64_zero(m, v437, int32(13))
	v589 = int32(1)
	v590, v590__h, v595, v595__h = base.Simd_p_fx629(m, v441, v437)
	v599, v599__h = base.Simd_p_v128_load64_zero(m, v441, int32(12))
	v601, v601__h = base.Simd_p_v128_load64_zero(m, v437, int32(5))
	__sv2, __sv2__h = base.Simd_p_fx630(m, v582, v582__h, v584, v584__h, v590, v590__h, v595, v595__h, v599, v599__h, v601, v601__h)
	if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
		v640 = v438
		goto L118
	} else {
		goto L162
	}
L162:
	;
	goto L120
L163:
	;
	goto L120
L164:
	;
	v675 = v640
	goto L117
L165:
	;
	v1282 = int32(-424)
	goto L1
L166:
	;
	v1282 = int32(-424)
	goto L1
L167:
	;
	if v692 == int32(0) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L173
	}
L168:
	;
	goto L167
L169:
	;
	v688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(2)) < base.Ui32(v688) {
		v692 = int32(1)
		goto L168
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	v692 = int32(0)
	goto L168
L172:
	;
	goto L171
L173:
	;
	v695 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 22, 2))) = uint16(v695)
	v698 = v30 + int32(22)
	v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 1))))
	v700 = int32(3)
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 1, 1))))
	goto L175
L174:
	;
	v711 = l1 + v146
	v712 = int32(-328)
	if v41 == int32(0) {
		v838 = v712
		goto L180
	} else {
		goto L181
	}
L175:
	;
	if base.B2i32(v699 == v700)&base.B2i32(base.Ui32(v700) < base.Ui32(v702)) != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	switch v58 {
	case 0, 12:
		goto L174
	default:
		v1282 = int32(-424)
		goto L1
	}
L177:
	;
	goto L178
L178:
	;
	if l3 == int32(1) {
		goto L174
	} else {
		goto L179
	}
L179:
	;
	v1282 = int32(-424)
	goto L1
L180:
	;
	v1119 = v838
	v1134 = v95
	goto L22
L181:
	;
	if base.Ui32(v154) < base.Ui32(int32(4)) {
		v838 = v712
		goto L180
	} else {
		goto L182
	}
L182:
	;
	if v154&int32(1) != 0 {
		v838 = v712
		goto L180
	} else {
		goto L183
	}
L183:
	;
	v719 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 2))))
	v720 = int32(8)
	v724 = v719<<(uint(v720)%32) | int32(base.Ui32(v719)>>(uint(v720)%32))
	v726 = v724 & int32(65535)
	if v154 != v726+int32(2) {
		v838 = v712
		goto L180
	} else {
		goto L184
	}
L184:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))) = uint16(v724)
	if v726&int32(1) != 0 {
		v838 = v712
		goto L180
	} else {
		goto L185
	}
L185:
	;
	v734 = v711 + int32(2)
	if base.Ui32(int32(45)) <= base.Ui32(v724&int32(65535)) {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v775 = int32(0)
	v780 = v181
	goto L194
L187:
	;
	v739 = int32(44)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))) = uint16(v739)
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 304, 8))) = v742
	base.Simd_p_fx631(m, v734, l4)
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 344, 4))) = v752
	v754 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 950, 2))) = uint16(v754)
	v767 = v739
	goto L186
L188:
	;
	goto L189
L189:
	;
	if v726 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	base.MemoryCopy(m, l4+int32(304), v734, v726)
	goto L192
L191:
	;
	goto L192
L192:
	;
	v759 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 950, 2))) = uint16(v759)
	if v724&int32(65535) == v759 {
		v838 = v759
		goto L180
	} else {
		goto L193
	}
L193:
	;
	v767 = v726
	goto L186
L194:
	;
	v796 = v734 + v780
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 1))))
	if v797 != int32(8) {
		v824 = v775
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v838 = int32(0)
	goto L180
L196:
	;
	v828 = (v780 + int32(2)) & int32(65535)
	if base.Ui32(v828) < base.Ui32(v767) {
		v775 = v824
		v780 = v828
		goto L194
	} else {
		goto L203
	}
L197:
	;
	v800 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 1, 1))))
	if base.Ui32(v800) <= base.Ui32(int32(6)) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v805 = v775 | int32(1)<<(uint(v800)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 950, 2))) = uint16(v805)
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 1))))
	if v807 != int32(8) {
		v824 = v805
		goto L196
	} else {
		goto L201
	}
L199:
	;
	v811 = v800
	v812 = v775
	goto L200
L200:
	;
	if base.Ui32(int32(2)) < base.Ui32((v811-int32(9))&int32(255)) {
		v824 = v812
		goto L196
	} else {
		goto L202
	}
L201:
	;
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 1, 1))))
	v811 = v810
	v812 = v805
	goto L200
L202:
	;
	v821 = v812 | int32(1)<<(uint(v811)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 950, 2))) = uint16(v821)
	v824 = v821
	goto L196
L203:
	;
	goto L195
L204:
	;
	if int32(1)<<(uint(l3)%32)&int32(70) == int32(0) {
		v1282 = v860
		goto L1
	} else {
		goto L205
	}
L205:
	;
	v1119 = v859
	v1134 = v95
	goto L22
L206:
	;
	if base.B2i32(v871 == v872)&base.B2i32(base.Ui32(v872) < base.Ui32(v874)) == int32(0) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L207
	}
L207:
	;
	switch v58 {
	case 0, 12:
		goto L208
	default:
		v1282 = int32(-424)
		goto L1
	}
L208:
	;
	v881 = int32(-328)
	switch v58 {
	case 0, 12:
		goto L209
	default:
		v1147 = v881
		v1167 = v95
		goto L21
	}
L209:
	;
	if base.Ui32(v154) < base.Ui32(int32(4)) {
		v1147 = v881
		v1167 = v95
		goto L21
	} else {
		goto L210
	}
L210:
	;
	if v154&int32(1) != 0 {
		v1147 = v881
		v1167 = v95
		goto L21
	} else {
		goto L211
	}
L211:
	;
	v886 = l1 + v146
	v887 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 2))))
	v888 = int32(8)
	v894 = (v887<<(uint(v888)%32) | int32(base.Ui32(v887)>>(uint(v888)%32))) & int32(65535)
	if v894+int32(2) != v154 {
		v1147 = v881
		v1167 = v95
		goto L21
	} else {
		goto L212
	}
L212:
	;
	v898 = int32(44)
	if base.Ui32(v898) <= base.Ui32(v894) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v901 = v898
	goto L215
L214:
	;
	v901 = v894
	goto L215
L215:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 952, 2))) = uint16(v901)
	if v901 == int32(0) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L216
	}
L216:
	;
	base.MemoryCopy(m, l0+int32(954), v886+int32(2), v901)
	v1119 = v181
	v1134 = v95
	goto L22
L217:
	;
	if base.B2i32(v912 == v913)&base.B2i32(base.Ui32(v913) < base.Ui32(v915)) == int32(0) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L218
	}
L218:
	;
	switch v58 {
	case 0, 12:
		goto L219
	default:
		v1282 = int32(-424)
		goto L1
	}
L219:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4536, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v922, int32(0))
	mBase = m.M
	v925 = m.ExcPending
	if v925 != 0 {
		goto L81
	} else {
		goto L220
	}
L220:
	;
	v927 = F_wolfSSL_sk_X509_NAME_new(m, int32(0))
	mBase = m.M
	v928 = m.ExcPending
	if v928 != 0 {
		goto L81
	} else {
		goto L221
	}
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4536, 4))) = v927
	if v927 == int32(0) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1147 = int32(-303)
	v1167 = v95
	goto L21
L223:
	;
	goto L224
L224:
	;
	v933 = int32(-328)
	if base.Ui32(v154) < base.Ui32(int32(2)) {
		v1147 = v933
		v1167 = v95
		goto L21
	} else {
		goto L225
	}
L225:
	;
	v936 = l1 + v146
	v937 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 2))))
	v938 = int32(8)
	v942 = v937<<(uint(v938)%32) | int32(base.Ui32(v937)>>(uint(v938)%32))
	v943 = int32(65535)
	if v942&v943 != (v152-int32(2))&v943 {
		v1147 = v933
		v1167 = v95
		goto L21
	} else {
		goto L226
	}
L226:
	;
	v959 = v936 + int32(2)
	v960 = v942
	goto L227
L227:
	;
	v980 = v960 & int32(65535)
	if v980 == int32(0) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L229
	}
L228:
	;
	v1147 = v1062
	v1167 = v95
	goto L21
L229:
	;
	if v980 == int32(1) {
		v1147 = v933
		v1167 = v95
		goto L21
	} else {
		goto L230
	}
L230:
	;
	v987 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 2))))
	v988 = int32(8)
	v992 = v987<<(uint(v988)%32) | int32(base.Ui32(v987)>>(uint(v988)%32))
	v994 = v992 & int32(65535)
	if base.Ui32(v980-int32(2)) < base.Ui32(v994) {
		v1147 = v933
		v1167 = v95
		goto L21
	} else {
		goto L231
	}
L231:
	;
	v997 = v30 + int32(48)
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v1001, v1001__h = 0x0, 0x0
	if v997 != 0 {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	v1037 = v992 + int32(2)
	v1041 = F_GetName(m, v30+int32(48), int32(1), v994)
	mBase = m.M
	v1042 = m.ExcPending
	if v1042 != 0 {
		goto L81
	} else {
		goto L237
	}
L233:
	;
	v1002 = int32(0)
	base.MemoryFill(m, v997, v1002, int32(1420))
	v1005, v1005__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v997, int32(1272), v1005, v1005__h)
	v1008 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1148, 1))) = uint8(v1008)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1136, 1))) = uint8(v1008)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1124, 1))) = uint8(v1008)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1112, 1))) = uint8(v1008)
	v1016 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1100, 1))) = uint8(v1016)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1088, 1))) = uint8(v1008)
	v1020 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1006, 2))) = uint16(v1020)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 856, 4))) = v1000
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 852, 4))) = v994
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 844, 4))) = v959 + int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 116, 1))) = uint8(v1008)
	base.Simd_p_v128_store(m, v997, int32(1256), v1001, v1001__h)
	base.Simd_p_v128_store(m, v997, int32(1288), v1001, v1001__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1304, 4))) = v1002
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1252, 4))) = v1000
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 1276, 4))) = int32(-2)
	goto L235
L234:
	;
	goto L235
L235:
	;
	goto L232
L236:
	;
	F_FreeDecodedCert(m, v30+int32(48))
	mBase = m.M
	v1071 = m.ExcPending
	if v1071 != 0 {
		goto L81
	} else {
		goto L245
	}
L237:
	;
	if v1041 != 0 {
		v1062 = v1041
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v1044 = F_wolfSSL_X509_NAME_new(m)
	mBase = m.M
	v1045 = m.ExcPending
	if v1045 != 0 {
		goto L81
	} else {
		goto L239
	}
L239:
	;
	if v1044 == int32(0) {
		v1062 = int32(-303)
		goto L236
	} else {
		goto L240
	}
L240:
	;
	F_CopyDecodedName(m, v1044, v30+int32(48), int32(1))
	mBase = m.M
	v1052 = m.ExcPending
	if v1052 != 0 {
		goto L81
	} else {
		goto L241
	}
L241:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4536, 4)))
	v1055 = F_wolfSSL_sk_X509_NAME_push(m, v1054, v1044)
	mBase = m.M
	v1056 = m.ExcPending
	if v1056 != 0 {
		goto L81
	} else {
		goto L242
	}
L242:
	;
	if int32(0) < v1055 {
		v1062 = int32(0)
		goto L236
	} else {
		goto L243
	}
L243:
	;
	F_wolfSSL_X509_NAME_free(m, v1044)
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L81
	} else {
		goto L244
	}
L244:
	;
	v1062 = int32(-303)
	goto L236
L245:
	;
	if v1062 == int32(0) {
		v959 = v959 + v1037&int32(65535)
		v960 = v960 - v1037
		goto L227
	} else {
		goto L246
	}
L246:
	;
	goto L228
L247:
	;
	if base.B2i32(v1078 == v1079)&base.B2i32(base.Ui32(v1079) < base.Ui32(v1081)) == int32(0) {
		v1119 = v181
		v1134 = v95
		goto L22
	} else {
		goto L248
	}
L248:
	;
	v1087 = int32(-424)
	if base.Ui32(int32(6)) < base.Ui32(l3) {
		v1282 = v1087
		goto L1
	} else {
		goto L249
	}
L249:
	;
	if int32(1)<<(uint(l3)%32)&int32(70) == int32(0) {
		v1282 = v1087
		goto L1
	} else {
		goto L250
	}
L250:
	;
	v1095 = F_TLSX_KeyShare_Parse(m, l0, l1+v146, v154, l3)
	mBase = m.M
	v1096 = m.ExcPending
	if v1096 != 0 {
		goto L81
	} else {
		goto L251
	}
L251:
	;
	v1119 = v1095
	v1134 = v95
	goto L22
L252:
	;
	v1119 = v157
	v1134 = v95
	goto L22
L253:
	;
	v1147 = v1119
	v1167 = v1134
	goto L21
L254:
	;
	goto L255
L255:
	;
	v1135 = v152 + v144
	v1137 = v1135 & int32(65535)
	if base.Ui32(v1137) < base.Ui32(l2) {
		v76 = v1137
		v82 = v1135
		v95 = v1134
		goto L8
	} else {
		goto L256
	}
L256:
	;
	v1147 = v1119
	v1167 = v1134
	goto L21
L257:
	;
	v1282 = v1175
	goto L1
L258:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v1251 = int32(0)
	if (base.B2i32(v1248&int32(16384) == v1251)|v1196)&int32(1) == v1251 {
		goto L271
	} else {
		goto L272
	}
L259:
	;
	v1218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 2))) = uint16(v1218)
	v1221 = v30 + int32(2)
	v1222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 0, 1))))
	v1223 = int32(3)
	v1225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 1, 1))))
	goto L266
L260:
	;
	if base.B2i32(v1203 == v1204)&base.B2i32(base.Ui32(v1204) < base.Ui32(v1206)) != 0 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	if base.Ui32(int32(13)) < base.Ui32(l3) {
		goto L258
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	switch l3 - int32(1) {
	case 0, 12:
		goto L259
	default:
		goto L258
	}
L264:
	;
	if int32(1)<<(uint(l3)%32)&int32(8266) != 0 {
		goto L259
	} else {
		goto L265
	}
L265:
	;
	goto L258
L266:
	;
	if l3 != int32(1) {
		goto L257
	} else {
		goto L267
	}
L267:
	;
	if base.B2i32(v1222 == v1223)&base.B2i32(base.Ui32(v1223) < base.Ui32(v1225)) == int32(0) {
		goto L257
	} else {
		goto L268
	}
L268:
	;
	v1233 = int32(-310)
	v1234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 38, 1))))
	v1237 = int32(0)
	v1238 = base.B2i32(v1234&int32(8) == v1237)
	v1239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 33, 1))))
	v1243 = int32(base.Ui32(v1239&int32(4)) >> (uint(int32(2)) % 32))
	if v1238|v1243 == v1237 {
		v1282 = v1233
		goto L1
	} else {
		goto L269
	}
L269:
	;
	if v1243&v1238 != 0 {
		v1282 = v1233
		goto L1
	} else {
		goto L270
	}
L270:
	;
	goto L257
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1248 & int32(-16385)
	goto L273
L272:
	;
	goto L273
L273:
	;
	v1261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))) = uint16(v1261)
	v1263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v1266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	goto L274
L274:
	;
	goto L257
}
func F_TLSX_Remove(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if l1 != v9 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v13 = v6
	goto L7
L5:
	;
	v23 = v6
	v24 = l0
	goto L6
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v23, v23)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if v14 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v23 = v14
	v24 = v13 + int32(16)
	goto L6
L9:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v17 != l1 {
		v13 = v14
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	return
L12:
	;
	goto L1
}
func F_TLSX_Write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v258 int64
	_ = v258
	var v261 int32
	_ = v261
	var v263 int64
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v535 int32
	_ = v535
	var v548 int32
	_ = v548
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v572 int32
	_ = v572
	var v582 int32
	_ = v582
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v891 int32
	_ = v891
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v913 int32
	_ = v913
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v934 int32
	_ = v934
	var v949 int32
	_ = v949
	var v956 int32
	_ = v956
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v971 int32
	_ = v971
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1004 int32
	_ = v1004
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v25 = l3 - int32(1)
	v30 = l0
	v37 = int32(0)
	goto L2
L1:
	;
	v1028 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	v1029 = v1028 + v1016
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v1029)
	m.G0 = v22 + int32(16)
	return v1014
L2:
	;
	if v30 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v1014 = int32(0)
	v1016 = v37
	goto L1
L4:
	;
	v1014 = int32(0)
	v1016 = v37
	goto L1
L5:
	;
	goto L6
L6:
	;
	v62 = v30
	goto L7
L7:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4)))
	switch v25 {
	case 0, 12:
		goto L10
	default:
		goto L11
	}
L8:
	;
	goto L3
L9:
	;
	if v71 != 0 {
		v62 = v71
		goto L7
	} else {
		goto L184
	}
L10:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v76&int32(65535) == int32(65281) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 1))))
	if v72 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v81 = int32(63)
	goto L15
L14:
	;
	v81 = v76
	goto L15
L15:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(base.Ui32(v81&int32(65528))>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v87)>>(uint(v81&int32(7))%32))&int32(1) != 0 {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v96 = int32(8)
	v102 = v76<<(uint(v96)%32) | int32(base.Ui32(v76&int32(65280))>>(uint(v96)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v37&int32(65535))), 0, 2))) = uint16(v102)
	v105 = v37 + int32(4)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	switch v106 - int32(10) {
	case 0:
		goto L26
	case 1:
		goto L25
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 38, 39:
		goto L27
	case 3:
		goto L23
	case 33:
		goto L21
	case 37:
		goto L19
	case 40:
		goto L20
	case 41:
		goto L22
	default:
		goto L28
	}
L17:
	;
	v982 = v966 - v105
	v983 = int32(8)
	v989 = v982<<(uint(v983)%32) | int32(base.Ui32(v982&int32(65280))>>(uint(v983)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v971-int32(2))), 0, 2))) = uint16(v989)
	v992 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	if v992 == int32(65281) {
		goto L180
	} else {
		goto L181
	}
L18:
	;
	v966 = v956
	v967 = int32(1)
	v971 = v949
	v978 = int32(0)
	goto L17
L19:
	;
	v717 = v105 & int32(65535)
	v718 = l1 + v717
	v720 = v718 + int32(2)
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 805, 1))))
	if v722&int32(3) == int32(0) {
		goto L124
	} else {
		goto L125
	}
L20:
	;
	v696 = v105 & int32(65535)
	v697 = l1 + v696
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v699 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 952, 2))))
	v700 = int32(8)
	v704 = v699<<(uint(v700)%32) | int32(base.Ui32(v699)>>(uint(v700)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 2))) = uint16(v704)
	v706 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 952, 2))))
	if v706 != 0 {
		goto L119
	} else {
		goto L120
	}
L21:
	;
	v596 = v105 & int32(65535)
	v597 = l1 + v596
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if l3 == int32(1) {
		goto L98
	} else {
		goto L99
	}
L22:
	;
	v406 = v105 & int32(65535)
	v407 = l1 + v406
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if l3 == int32(6) {
		goto L76
	} else {
		goto L77
	}
L23:
	;
	v273 = v105 & int32(65535)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 4)))
	if v276 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L24:
	;
	v243 = v105 & int32(65535)
	v244 = l1 + v243
	v245 = int32(1)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v247 == int32(0) {
		v266 = v245
		goto L43
	} else {
		goto L44
	}
L25:
	;
	v186 = v105 & int32(65535)
	v187 = l1 + v186
	v188 = int32(1)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v190 != 0 {
		goto L37
	} else {
		goto L38
	}
L26:
	;
	v116 = v105 & int32(65535)
	v117 = l1 + v116
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v118 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v966 = v105
	v967 = int32(1)
	v971 = v105 & int32(65535)
	v978 = int32(0)
	goto L17
L28:
	;
	if v106 == int32(65281) {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v175 = v160 - int32(2)
	v176 = int32(8)
	v182 = v175<<(uint(v176)%32) | int32(base.Ui32(v175&int32(65280))>>(uint(v176)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 2))) = uint16(v182)
	v949 = v116
	v956 = v160 + v105
	goto L18
L31:
	;
	v160 = int32(2)
	goto L30
L32:
	;
	goto L33
L33:
	;
	v128 = int32(2)
	v129 = v118
	goto L34
L34:
	;
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 2))))
	v146 = int32(8)
	v150 = v145<<(uint(v146)%32) | int32(base.Ui32(v145)>>(uint(v146)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v128&int32(65535))), 0, 2))) = uint16(v150)
	v153 = v128 + int32(2)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v154 != 0 {
		v128 = v153
		v129 = v154
		goto L34
	} else {
		goto L36
	}
L35:
	;
	v160 = v153
	goto L30
L36:
	;
	goto L35
L37:
	;
	v196 = v188
	v197 = v190
	goto L40
L38:
	;
	v223 = v188
	goto L39
L39:
	;
	v238 = v223 - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v238)
	v966 = v223 + v105
	v967 = v188
	v971 = v186
	v978 = int32(0)
	goto L17
L40:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v196&int32(65535))), 0, 1))) = uint8(v213)
	v216 = v196 + int32(1)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	if v217 != 0 {
		v196 = v216
		v197 = v217
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v223 = v216
	goto L39
L42:
	;
	goto L41
L43:
	;
	v268 = v266 - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v268)
	v966 = v266 + v105
	v967 = v245
	v971 = v243
	v978 = int32(0)
	goto L17
L44:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	if v250 == int32(0) {
		v266 = v245
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 1, 1))))
	if v253 == int32(0) {
		v266 = v245
		goto L43
	} else {
		goto L46
	}
L46:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 9, 4))) = v256
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 1, 8))) = v258
	switch v25 {
	case 0, 12:
		v266 = int32(13)
		goto L43
	default:
		goto L47
	}
L47:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 21, 4))) = v261
	v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 13, 8))) = v263
	v266 = int32(25)
	goto L43
L48:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 116, 4)))
	v281 = v280
	goto L50
L49:
	;
	v281 = v276
	goto L50
L50:
	;
	v282 = l1 + v273
	v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 2))))
	if v283 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v949 = v273
	v956 = v37 + v318 + int32(6)
	goto L18
L52:
	;
	v318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 2))))
	if v318&int32(1) != 0 {
		goto L51
	} else {
		goto L62
	}
L53:
	;
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 2, 2))))
	v287 = int32(8)
	v291 = v286<<(uint(v287)%32) | int32(base.Ui32(v286)>>(uint(v287)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 2))) = uint16(v291)
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 2, 2))))
	if v293 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	v301 = int32(8)
	v305 = v283<<(uint(v301)%32) | int32(base.Ui32(v283)>>(uint(v301)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 2))) = uint16(v305)
	v307 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 2))))
	if v307 != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	base.MemoryCopy(m, v282+int32(2), v281+int32(304), v293)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v317 = v281 + int32(2)
	goto L52
L59:
	;
	base.MemoryCopy(m, v282+int32(2), v274+int32(6), v307)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v317 = v274 + int32(4)
	goto L52
L62:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v322 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 950, 2))) = uint16(v322)
	if v318 == v322 {
		goto L51
	} else {
		goto L63
	}
L63:
	;
	v328 = int32(0)
	v335 = v328
	v343 = v328
	goto L64
L64:
	;
	v349 = v335 + (v282 + int32(2))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	if v350 != int32(8) {
		v377 = v343
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L51
L66:
	;
	v381 = (v335 + int32(2)) & int32(65535)
	if base.Ui32(v381) < base.Ui32(v318) {
		v335 = v381
		v343 = v377
		goto L64
	} else {
		goto L73
	}
L67:
	;
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 1, 1))))
	if base.Ui32(v353) <= base.Ui32(int32(6)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v358 = v343 | int32(1)<<(uint(v353)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 950, 2))) = uint16(v358)
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	if v360 != int32(8) {
		v377 = v358
		goto L66
	} else {
		goto L71
	}
L69:
	;
	v364 = v353
	v365 = v343
	goto L70
L70:
	;
	if base.Ui32(int32(2)) < base.Ui32((v364-int32(9))&int32(255)) {
		v377 = v365
		goto L66
	} else {
		goto L72
	}
L71:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 1, 1))))
	v364 = v363
	v365 = v358
	goto L70
L72:
	;
	v374 = v365 | int32(1)<<(uint(v364)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 950, 2))) = uint16(v374)
	v377 = v374
	goto L66
L73:
	;
	goto L65
L74:
	;
	v949 = v406
	v956 = v582 + v105
	goto L18
L75:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 1, 1))) = uint8(v558)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v572)
	v582 = v560
	goto L74
L76:
	;
	v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 2))))
	v558 = v412
	v560 = int32(2)
	v572 = int32(base.Ui32(v412) >> (uint(int32(8)) % 32))
	goto L75
L77:
	;
	goto L78
L78:
	;
	if l3 != int32(1) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v423 = v408
	v425 = int32(0)
	goto L82
L80:
	;
	goto L81
L81:
	;
	v475 = int32(2)
	if v408 != 0 {
		goto L89
	} else {
		goto L90
	}
L82:
	;
	if v423 == int32(0) {
		v582 = v425
		goto L74
	} else {
		goto L84
	}
L84:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 36, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 20, 4)))
	if v440 == int32(0) {
		v423 = v439
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v443 = int32(65535)
	v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 2))))
	v447 = int32(8)
	v451 = v446<<(uint(v447)%32) | int32(base.Ui32(v446)>>(uint(v447)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v425&v443)), 0, 2))) = uint16(v451)
	v458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 24, 2))))
	v463 = v458<<(uint(v447)%32) | int32(base.Ui32(v458)>>(uint(v447)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+(v425+int32(2))&v443)), 0, 2))) = uint16(v463)
	v466 = v425 + int32(4)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 24, 4)))
	if v467 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 20, 4)))
	base.MemoryCopy(m, v407+v466&int32(65535), v471, v467)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v473 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 24, 2))))
	v423 = v439
	v425 = v466 + v473
	goto L82
L89:
	;
	v481 = v408
	v483 = v475
	goto L92
L90:
	;
	v535 = v475
	goto L91
L91:
	;
	v548 = v535 - int32(2)
	v558 = v548
	v560 = v535
	v572 = int32(base.Ui32(v548&int32(65280)) >> (uint(int32(8)) % 32))
	goto L75
L92:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 36, 4)))
	v496 = int32(65535)
	v499 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 2))))
	v500 = int32(8)
	v504 = v499<<(uint(v500)%32) | int32(base.Ui32(v499)>>(uint(v500)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+v483&v496)), 0, 2))) = uint16(v504)
	v511 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 24, 2))))
	v516 = v511<<(uint(v500)%32) | int32(base.Ui32(v511)>>(uint(v500)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+(v483+int32(2))&v496)), 0, 2))) = uint16(v516)
	v519 = v483 + int32(4)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 24, 4)))
	if v520 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v535 = v527
	goto L91
L94:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 20, 4)))
	base.MemoryCopy(m, v407+v519&int32(65535), v524, v520)
	goto L96
L95:
	;
	goto L96
L96:
	;
	v526 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 24, 2))))
	v527 = v519 + v526
	if v495 != 0 {
		v481 = v495
		v483 = v527
		goto L92
	} else {
		goto L97
	}
L97:
	;
	goto L93
L98:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 4)))
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 1))))
	v604 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))) = uint8(v604)
	v607 = v597 + int32(1)
	v608 = int32(2)
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 829, 1))))
	if base.Ui32(int32(4)) < base.Ui32(v609) {
		v623 = v607
		v624 = v608
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L100
L100:
	;
	if l3&int32(251) != int32(2) {
		goto L116
	} else {
		goto L117
	}
L101:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 805, 1))))
	if v625&int32(64) == int32(0) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	v612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 803, 1))))
	if v612&int32(32) != 0 {
		v623 = v607
		v624 = v608
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v615 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 2, 1))) = uint8(v615)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 1, 1))) = uint8(v603)
	v619 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))) = uint8(v619)
	v623 = v597 + int32(3)
	v624 = v615
	goto L101
L104:
	;
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))))
	v949 = v596
	v956 = v37 + v683 + int32(5)
	goto L18
L105:
	;
	v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 829, 1))))
	if base.Ui32(int32(3)) < base.Ui32(v630) {
		v663 = v623
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 806, 1))))
	if v665&int32(64) != 0 {
		goto L104
	} else {
		goto L113
	}
L107:
	;
	v633 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 803, 1))))
	if v633&int32(8) == int32(0) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))) = uint8(v624)
	v639 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 1, 1))) = uint8(v639)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))) = uint8(v603)
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 829, 1))))
	v645 = v623 + int32(2)
	v646 = v642
	goto L110
L109:
	;
	v645 = v623
	v646 = v630
	goto L110
L110:
	;
	if base.Ui32(int32(2)) < base.Ui32(v646&int32(255)) {
		v663 = v645
		goto L106
	} else {
		goto L111
	}
L111:
	;
	v651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 803, 1))))
	if v651&int32(4) != 0 {
		v663 = v645
		goto L106
	} else {
		goto L112
	}
L112:
	;
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))))
	v655 = int32(2)
	v656 = v654 + v655
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))) = uint8(v656)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 1, 1))) = uint8(v655)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 1))) = uint8(v603)
	v663 = v645 + v655
	goto L106
L113:
	;
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 829, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v668) {
		goto L104
	} else {
		goto L114
	}
L114:
	;
	v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 801, 1))))
	if v671&int32(32) != 0 {
		goto L104
	} else {
		goto L115
	}
L115:
	;
	v674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))))
	v676 = v674 + int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))) = uint8(v676)
	v678 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 1, 1))) = uint8(v678)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 1))) = uint8(v603)
	goto L104
L116:
	;
	v966 = v105
	v967 = int32(0)
	v971 = v596
	v978 = int32(-394)
	goto L17
L117:
	;
	goto L118
L118:
	;
	v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))) = uint8(v689)
	v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 495, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 1, 1))) = uint8(v691)
	v949 = v596
	v956 = v37 + int32(6)
	goto L18
L119:
	;
	base.MemoryCopy(m, v697+int32(2), v698+int32(954), v706)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v712 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 952, 2))))
	v949 = v696
	v956 = v37 + v712 + int32(6)
	goto L18
L122:
	;
	v925 = v913 - v718
	v927 = v925 - int32(2)
	v928 = int32(8)
	v934 = v927<<(uint(v928)%32) | int32(base.Ui32(v927&int32(65280))>>(uint(v928)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 2))) = uint16(v934)
	v949 = v717
	v956 = v925 + v105
	goto L18
L123:
	;
	v743 = v736
	v744 = v720
	goto L131
L124:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 4528, 4)))
	if v727 != 0 {
		v736 = v727
		goto L123
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 4532, 4)))
	if v731 != 0 {
		v736 = v731
		goto L123
	} else {
		goto L129
	}
L127:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4)))
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 64, 4)))
	if v729 != 0 {
		v736 = v729
		goto L123
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 68, 4)))
	if v733 == int32(0) {
		v913 = v720
		goto L122
	} else {
		goto L130
	}
L130:
	;
	v736 = v733
	goto L123
L131:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 4, 4)))
	if v756 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v913 = v903
	goto L122
L133:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 1280, 4)))
	v759 = v22 + int32(10)
	v760 = int32(0)
	if v759 == v760 {
		goto L139
	} else {
		goto L140
	}
L134:
	;
	v903 = v744
	goto L135
L135:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 16, 4)))
	if v905 != 0 {
		v743 = v905
		v744 = v903
		goto L131
	} else {
		goto L179
	}
L136:
	;
	v822 = v817 + int32(1) + v757
	v823 = int32(8)
	v829 = v822<<(uint(v823)%32) | int32(base.Ui32(v822&int32(65280))>>(uint(v823)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 2))) = uint16(v829)
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 1280, 4)))
	v833 = v744 + int32(2)
	v834 = int32(0)
	if v833 == v834 {
		goto L159
	} else {
		goto L160
	}
L137:
	;
	goto L136
L138:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v757) {
		v789 = int32(4)
		goto L144
	} else {
		goto L145
	}
L139:
	;
	v765 = int32(1)
	if base.Ui32(v757) < base.Ui32(int32(128)) {
		v817 = v765
		goto L137
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v768 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 1))) = uint8(v768)
	v770 = int32(1)
	v772 = v22 + int32(11)
	if base.Ui32(int32(127)) < base.Ui32(v757) {
		v776 = v770
		v777 = v772
		goto L138
	} else {
		goto L143
	}
L142:
	;
	v776 = v765
	v777 = v760
	goto L138
L143:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 1))) = uint8(v757)
	v817 = v770
	goto L137
L144:
	;
	if v759 != 0 {
		goto L150
	} else {
		goto L151
	}
L145:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v757) {
		v789 = int32(3)
		goto L144
	} else {
		goto L146
	}
L146:
	;
	if base.Ui32(v757) < base.Ui32(int32(256)) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v788 = int32(1)
	goto L149
L148:
	;
	v788 = int32(2)
	goto L149
L149:
	;
	v789 = v788
	goto L144
L150:
	;
	v791 = v789 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 1))) = uint8(v791)
	v795 = v776
	v796 = v789
	goto L153
L151:
	;
	goto L152
L152:
	;
	v817 = v789 + int32(1)
	goto L137
L153:
	;
	v799 = int32(255)
	v805 = int32(base.Ui32(v757) >> (uint(v796&v799<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795+v777)), 0, 1))) = uint8(v805)
	v807 = int32(1)
	v808 = v795 + v807
	v810 = v796 - v807
	if v810&v799 != 0 {
		v795 = v808
		v796 = v810
		goto L153
	} else {
		goto L155
	}
L154:
	;
	v817 = v808
	goto L137
L155:
	;
	goto L154
L156:
	;
	v896 = v891 + int32(1) + v833
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 1280, 4)))
	if v897 != 0 {
		goto L176
	} else {
		goto L177
	}
L157:
	;
	goto L156
L158:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v831) {
		v863 = int32(4)
		goto L164
	} else {
		goto L165
	}
L159:
	;
	v839 = int32(1)
	if base.Ui32(v831) < base.Ui32(int32(128)) {
		v891 = v839
		goto L157
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	v842 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 0, 1))) = uint8(v842)
	v844 = int32(1)
	v846 = v744 + int32(3)
	if base.Ui32(int32(127)) < base.Ui32(v831) {
		v850 = v844
		v851 = v846
		goto L158
	} else {
		goto L163
	}
L162:
	;
	v850 = v839
	v851 = v834
	goto L158
L163:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 0, 1))) = uint8(v831)
	v891 = v844
	goto L157
L164:
	;
	if v833 != 0 {
		goto L170
	} else {
		goto L171
	}
L165:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v831) {
		v863 = int32(3)
		goto L164
	} else {
		goto L166
	}
L166:
	;
	if base.Ui32(v831) < base.Ui32(int32(256)) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v862 = int32(1)
	goto L169
L168:
	;
	v862 = int32(2)
	goto L169
L169:
	;
	v863 = v862
	goto L164
L170:
	;
	v865 = v863 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 1))) = uint8(v865)
	v869 = v850
	v870 = v863
	goto L173
L171:
	;
	goto L172
L172:
	;
	v891 = v863 + int32(1)
	goto L157
L173:
	;
	v873 = int32(255)
	v879 = int32(base.Ui32(v831) >> (uint(v870&v873<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+v851)), 0, 1))) = uint8(v879)
	v881 = int32(1)
	v882 = v869 + v881
	v884 = v870 - v881
	if v884&v873 != 0 {
		v869 = v882
		v870 = v884
		goto L173
	} else {
		goto L175
	}
L174:
	;
	v891 = v882
	goto L157
L175:
	;
	goto L174
L176:
	;
	base.MemoryCopy(m, v896, v756+int32(920), v897)
	goto L178
L177:
	;
	goto L178
L178:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 1280, 4)))
	v903 = v896 + v901
	goto L135
L179:
	;
	goto L132
L180:
	;
	v995 = int32(63)
	goto L182
L181:
	;
	v995 = v992
	goto L182
L182:
	;
	v998 = l2 + int32(base.Ui32(v995)>>(uint(int32(3))%32))
	v999 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 0, 1))))
	v1004 = v999 | int32(1)<<(uint(v995&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 0, 1))) = uint8(v1004)
	if v967 != 0 {
		v30 = v71
		v37 = v966
		goto L2
	} else {
		goto L183
	}
L183:
	;
	v1014 = v978
	v1016 = v966
	goto L1
L184:
	;
	goto L8
}

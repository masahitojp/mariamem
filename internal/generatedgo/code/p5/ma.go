package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ma_apply_redo_insert_row_head_or_tail(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v47 int64
	_ = v47
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v166 int64
	_ = v166
	var v169 int64
	_ = v169
	var v173 int64
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v381 int32
	_ = v381
	var __phi381 int32
	_ = __phi381
	var v382 int32
	_ = v382
	var __phi382 int32
	_ = __phi382
	var v391 int32
	_ = v391
	var __phi391 int32
	_ = __phi391
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v482 int32
	_ = v482
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v533 int32
	_ = v533
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v560 int64
	_ = v560
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v664 int32
	_ = v664
	var v673 int32
	_ = v673
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v731 int32
	_ = v731
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v804 int32
	_ = v804
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v843 int32
	_ = v843
	var v857 int32
	_ = v857
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int64
	_ = v911
	var v930 int32
	_ = v930
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v952 int32
	_ = v952
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v979 int64
	_ = v979
	var v987 int32
	_ = v987
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1015 int32
	_ = v1015
	var v1021 int32
	_ = v1021
	v3 = l2
	v7 = l6
	v28 = m.G0
	v30 = v28 - int32(32)
	m.G0 = v30
	v32 = int32(4)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1464, 4)))
	v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v32)), 0, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 5, 1))))
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 336, 4))) = v40 | int32(385)
	v47 = v39 | v37<<(uint(int64(32))%64)
	v50 = base.I64_extend_i32_u(v34) * (v47 + int64(1))
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 8)))
	v52 = base.B2i32(base.Ui64(v50) <= base.Ui64(v51))
	if v52 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L1:
	;
	m.G0 = v30 + int32(32)
	return v1021
L2:
	;
	F__ma_mark_file_crashed(m, v33)
	mBase = m.M
	v1011 = m.ExcPending
	if v1011 != 0 {
		goto L23
	} else {
		goto L114
	}
L3:
	;
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1196, 4)))
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v979 = int64(0)
	F_pagecache_unlock_by_link(m, v975, v976, int32(6), int32(3), v979, v979, int32(0))
	mBase = m.M
	v987 = v952
	goto L2
L4:
	;
	v941 = m.G1
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941+int32(368))), 0, 4)))
	goto L112
L5:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 2, 2))) = uint16(v7)
	if v7 != 0 {
		goto L86
	} else {
		goto L87
	}
L6:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2128, 4)))
	v704 = v702 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))) = v704
	v706 = v215 - v232
	v709 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706-int32(6))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v236 - v229 + v709
	v718 = v704
	v719 = v706 - int32(8)
	v722 = v179
	v731 = v214
	v742 = int32(0)
	goto L5
L7:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 7, 1))) = uint8(v241)
	if v241 == int32(255) {
		goto L6
	} else {
		goto L85
	}
L8:
	;
	v664 = v341 - int32(12)
	goto L7
L9:
	;
	v630 = m.G1
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630+int32(368))), 0, 4)))
	goto L84
L10:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	v718 = v601
	v719 = v578
	v722 = v179
	v731 = int32(2)
	v742 = int32(0)
	goto L5
L11:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L23
	} else {
		goto L83
	}
L12:
	;
	if l3 == int32(0) {
		v596 = v32
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1196, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 228, 4))) = v109 & int32(-17)
	v113 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1548, 1))) = uint8(v113)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1196, 4)))
	v118 = int32(0)
	v124 = F_pagecache_read(m, v115, l0+int32(768), v47, v118, v118, v113, int32(4), v30+int32(8))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	if v38 != 0 {
		v596 = v32
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v57 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v57)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1464, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2128, 4)))
	v64 = v62 + int32(12)
	if v64 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	base.MemoryFill(m, v61, int32(0), v64)
	goto L19
L18:
	;
	goto L19
L19:
	;
	if v3 == int32(3) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v81 = int32(65281)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 2))) = uint16(v81)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7, 1))) = uint8(v3)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2128, 2))))
	v86 = v60 + v61
	v89 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(6))), 0, 2))) = uint16(v89)
	v91 = int32(8)
	v93 = int32(12)
	v94 = v85 + v93
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-v91)), 0, 2))) = uint16(v94)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2128, 4)))
	v98 = v96 + v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v34 - v96 - int32(20)
	v718 = v98
	v719 = v61 + v34 - v91
	v722 = v61
	v731 = v32
	v742 = int32(2)
	goto L5
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2128, 4)))
	v72 = v70 + int32(12)
	v73 = v60 - v72
	if v73 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	base.MemoryFill(m, v72+v61, int32(0), v73)
	goto L20
L23:
	;
	return int32(0)
L24:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1196, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 228, 4))) = v129
	v131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1548, 1))) = uint8(v131)
	if v124 == v131 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v596 = int32(2)
	goto L11
L26:
	;
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 1))))
	v565 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 10, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v565
	if base.Ui32(v564) <= base.Ui32(v38) {
		goto L77
	} else {
		goto L78
	}
L27:
	;
	F_check_skipped_lsn(m, l0, v173, int32(1), v47)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L23
	} else {
		goto L60
	}
L28:
	;
	if v180 == v3 {
		goto L26
	} else {
		goto L41
	}
L29:
	;
	if l3 == int32(0) {
		goto L9
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 3, 4))))
	v166 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(2))), 0, 1))))
	v169 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 2))))
	v173 = v163 | (v166<<(uint(int64(48))%64) | v169<<(uint(int64(32))%64))
	if l1 <= v173 {
		goto L27
	} else {
		goto L40
	}
L32:
	;
	v137 = m.G1
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(368))), 0, 4)))
	goto L34
L33:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 7, 1))) = uint8(v160)
	v179 = v159
	v180 = v160
	goto L28
L34:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	if v141 == int32(175) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v144 = m.G1
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(368))), 0, 4)))
	goto L36
L36:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v148 == int32(176) {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v151 = m.G1
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(368))), 0, 4)))
	goto L38
L38:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v155 != int32(192) {
		goto L9
	} else {
		goto L39
	}
L39:
	;
	goto L33
L40:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 7, 1))))
	v179 = v124
	v180 = v175 & int32(7)
	goto L28
L41:
	;
	if l3 == int32(0) {
		goto L25
	} else {
		goto L42
	}
L42:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 1464, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 2128, 4)))
	v188 = v186 + int32(12)
	if v188 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	base.MemoryFill(m, v179, int32(0), v188)
	goto L45
L44:
	;
	goto L45
L45:
	;
	if v3 == int32(3) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v205 = int32(65280)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 2))) = uint16(v205)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 7, 1))) = uint8(v3)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2128, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2128, 4)))
	v212 = v38 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 1))) = uint8(v212)
	v214 = int32(2)
	v215 = v179 + v34
	v219 = (v38 ^ int32(-1)) << (uint(v214) % 32)
	v222 = v215 + v219 - int32(4)
	v224 = v210 + int32(12)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 2))) = uint16(v224)
	v229 = v219 + v34 - v210 - int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 2, 2))) = uint16(v229)
	v232 = v38 << (uint(v214) % 32)
	v236 = v34 - (v208 + v232) - int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v236
	if v38 == int32(0) {
		goto L6
	} else {
		goto L49
	}
L47:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 2128, 4)))
	v196 = v194 + int32(12)
	v197 = v185 - v196
	if v197 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	base.MemoryFill(m, v196+v179, int32(0), v197)
	goto L46
L49:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 9, 1))))
	v243 = v38 - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 9, 1))) = uint8(v243)
	v246 = v38 & int32(3)
	if base.Ui32(int32(4)) <= base.Ui32(v38) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v251 = v38 << (uint(int32(2)) % 32)
	v261 = v38
	v271 = int32(0)
	v272 = int32(255)
	goto L53
L51:
	;
	v351 = int32(255)
	v361 = v243
	v362 = v222
	goto L52
L52:
	;
	__phi381 = v351
	__phi382 = int32(0)
	__phi391 = v361
	v381 = __phi381
	v382 = __phi382
	v391 = __phi391
	goto L57
L53:
	;
	v285 = v271 + (v179 + (v34 - v251))
	v286 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))) = uint16(v286)
	v288 = int32(1)
	v290 = int32(2)
	v291 = v261 - v290
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285-v288)), 0, 1))) = uint8(v291)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285-v290)), 0, 1))) = uint8(v272)
	v296 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285-v296)), 0, 2))) = uint16(v286)
	v300 = int32(3)
	v303 = v261 - v300
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v300)), 0, 1))) = uint8(v303)
	v308 = v261 - v288
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v290)), 0, 1))) = uint8(v308)
	v313 = v261 - v296
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(7))), 0, 1))) = uint8(v313)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(6))), 0, 1))) = uint8(v291)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v296)), 0, 2))) = uint16(v286)
	v325 = v261 - int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(11))), 0, 1))) = uint8(v325)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(10))), 0, 1))) = uint8(v303)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(8))), 0, 2))) = uint16(v286)
	v335 = v271 + int32(16)
	if v251&int32(1008) != v335 {
		v261 = v313
		v271 = v335
		v272 = v313
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v341 = v179 + (v34 - v38<<(uint(int32(2))%32)) + v335
	if v246 == int32(0) {
		goto L8
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	v351 = v313
	v361 = v313 - int32(1)
	v362 = v341 - int32(8)
	goto L52
L57:
	;
	v405 = v382 + v362
	v409 = v391 - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+int32(7))), 0, 1))) = uint8(v409)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+int32(6))), 0, 1))) = uint8(v381)
	v414 = int32(4)
	v416 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v414)), 0, 2))) = uint16(v416)
	v419 = v382 + v414
	if v246<<(uint(int32(2))%32) != v419 {
		__phi381 = v391
		__phi382 = v419
		__phi391 = v409
		v381 = __phi381
		v382 = __phi382
		v391 = __phi391
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v664 = v419 + v362 - int32(4)
	goto L7
L59:
	;
	goto L58
L60:
	;
	v427 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 10, 2))))
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 7, 1))))
	if v428&int32(127) == int32(1) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v553 = F__ma_bitmap_set(m, l0, v47, base.B2i32(v3 == int32(1)), v533&int32(65535))
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L23
	} else {
		goto L75
	}
L62:
	;
	v533 = int32(0)
	goto L61
L63:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 1))))
	if v433 != int32(255) {
		v533 = v427
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 900, 4)))
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 1))))
	v443 = v439 + v440 + int32(1)
	if base.Ui32(v443) < base.Ui32(int32(256)) {
		v533 = v427
		goto L61
	} else {
		goto L68
	}
L66:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 9, 1))))
	if v436 == int32(255) {
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v533 = v427
	goto L61
L68:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 9, 1))))
	if v446 == int32(255) {
		goto L62
	} else {
		goto L69
	}
L69:
	;
	v450 = v443 - int32(256)
	if v450 == int32(0) {
		v533 = v427
		goto L61
	} else {
		goto L70
	}
L70:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1464, 4)))
	v458 = v450
	v459 = v446
	goto L71
L71:
	;
	v482 = int32(255)
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v453-v459&v482<<(uint(int32(2))%32)-int32(5))), 0, 1))))
	if v489 == v482 {
		goto L62
	} else {
		goto L73
	}
L72:
	;
	v533 = v427
	goto L61
L73:
	;
	v493 = v458 - int32(1)
	if v493 != 0 {
		v458 = v493
		v459 = v489
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	if v553 != 0 {
		goto L9
	} else {
		goto L76
	}
L76:
	;
	v555 = int32(0)
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1196, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v560 = int64(0)
	F_pagecache_unlock_by_link(m, v556, v557, int32(6), int32(3), v560, v560, v555)
	mBase = m.M
	v1021 = v555
	goto L1
L77:
	;
	v572 = F_extend_directory(m, l0, v179, v34, v564, v38, v30+int32(28), base.B2i32(v3 == int32(1)))
	mBase = m.M
	if v572 != 0 {
		goto L25
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v578 = v179 + v34 - v38<<(uint(int32(2))%32) - int32(8)
	v587 = F_extend_area_on_page(m, l0, v179, v578, v38, v7, v30+int32(28), v30+int32(24), v30+int32(4), base.B2i32(v3 == int32(1)))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L23
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	if v587 == int32(0) {
		goto L10
	} else {
		goto L82
	}
L82:
	;
	goto L25
L83:
	;
	v930 = v596
	goto L4
L84:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	v952 = v634
	goto L3
L85:
	;
	v673 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215-v241<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v673)
	goto L6
L86:
	;
	base.MemoryCopy(m, v718+v722, l5, v7)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	v747 = v746 - v7
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 10, 2))) = uint16(v747)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v747
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 7, 1))))
	if v750&int32(127) == int32(1) {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	v875 = F__ma_bitmap_set(m, l0, v47, base.B2i32(v3 == int32(1)), v857)
	mBase = m.M
	v876 = m.ExcPending
	if v876 != 0 {
		goto L23
	} else {
		goto L103
	}
L90:
	;
	v843 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v843
	v857 = v843
	goto L89
L91:
	;
	v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 8, 1))))
	if v755 != int32(255) {
		v857 = v747
		goto L89
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 900, 4)))
	v762 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 8, 1))))
	v765 = v761 + v762 + int32(1)
	if base.Ui32(v765) < base.Ui32(int32(256)) {
		v857 = v747
		goto L89
	} else {
		goto L96
	}
L94:
	;
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 9, 1))))
	if v758 == int32(255) {
		goto L90
	} else {
		goto L95
	}
L95:
	;
	v857 = v747
	goto L89
L96:
	;
	v768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 9, 1))))
	if v768 == int32(255) {
		goto L90
	} else {
		goto L97
	}
L97:
	;
	v772 = v765 - int32(256)
	if v772 == int32(0) {
		v857 = v747
		goto L89
	} else {
		goto L98
	}
L98:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1464, 4)))
	v780 = v772
	v781 = v768
	goto L99
L99:
	;
	v804 = int32(255)
	v811 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722+v775-v781&v804<<(uint(int32(2))%32)-int32(5))), 0, 1))))
	if v811 == v804 {
		goto L90
	} else {
		goto L101
	}
L100:
	;
	v857 = v747
	goto L89
L101:
	;
	v815 = v780 - int32(1)
	if v815 != 0 {
		v780 = v815
		v781 = v811
		goto L99
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	if v875 != 0 {
		v930 = v731
		goto L4
	} else {
		goto L104
	}
L104:
	;
	v877 = int32(0)
	if base.Ui64(v50) <= base.Ui64(v51) {
		v900 = v877
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v901 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 1))) = uint8(v901)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = int32(6)
	v909 = F_insert_dynamic(m, l0+int32(512), v30+int32(8))
	mBase = m.M
	v910 = m.ExcPending
	if v910 != 0 {
		goto L23
	} else {
		goto L110
	}
L106:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1196, 4)))
	v881 = int32(0)
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 72, 4)))
	v890 = F_pagecache_write_part(m, v878, l0+int32(768), v47, v881, v722, int32(1), int32(4), v742, v881, v30+int32(8), int64(0), v881, v889)
	mBase = m.M
	v891 = m.ExcPending
	if v891 != 0 {
		goto L23
	} else {
		goto L107
	}
L107:
	;
	if v890 == int32(0) {
		v900 = v877
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v894 = m.G1
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894+int32(368))), 0, 4)))
	goto L109
L109:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4)))
	v900 = v898
	goto L105
L110:
	;
	v911 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 8)))
	if base.Ui64(v50) <= base.Ui64(v911) {
		v1021 = v900
		goto L1
	} else {
		goto L111
	}
L111:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 8))) = v50
	v1021 = v900
	goto L1
L112:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 0, 4)))
	if v930 != int32(2) {
		v987 = v945
		goto L2
	} else {
		goto L113
	}
L113:
	;
	v952 = v945
	goto L3
L114:
	;
	v1012 = m.G1
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012+int32(368))), 0, 4)))
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 0, 4))) = v987
	v1021 = v987
	goto L1
}
func F__ma_bitmap_flushable(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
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
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1543, 1))))
	if v8 != 0 {
		v10 = v7 + int32(1920)
		v11 = F___pthread_mutex_lock(m, v10)
		mBase = m.M
		if l1 == int32(-1) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1872, 4)))
			v16 = v14 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1872, 4))) = v16
			if v16 != 0 {
				v116 = int32(0)
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2056, 4)))
				if v19 != 0 {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2052, 4)))
					v24 = v19 << (uint(int32(4)) % 32)
					for {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1196, 4)))
						v30 = v24 + v20
						v31 = int32(16)
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-v31)), 0, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(12))), 0, 4)))
						v38 = int64(0)
						F_pagecache_unlock_by_link(m, v29, v33, v36, int32(3), v38, v38, int32(0))
						mBase = m.M
						v43 = v24 - v31
						if v43 != 0 {
							v24 = v43
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v50 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2056, 4))) = v50
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1876, 4)))
				if v53 == v50 {
					v116 = v50
				} else {
					v57 = v7 + int32(1948)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
					if v59 == int32(0) {
						v63 = F___private_cond_signal(m, v57, int32(-1))
						mBase = m.M
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
						if v64 != 0 {
							v66 = v7 + int32(1956)
							for {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
								v73 = base.AtomicRmwCmpxchg32(m, v66, int32(0), v69, v69+int32(1))
								if v69 != v73 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v66, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
					v116 = v50
				}
			}
		} else {
			v83 = int32(1)
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1868, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1868, 4))) = v84 + v83
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1864, 4)))
			if v88 != 0 {
				for {
					v98 = F___pthread_cond_timedwait(m, v7+int32(1948), v10, int32(0))
					mBase = m.M
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1864, 4)))
					if v99 != 0 {
						continue
					} else {
						break
					}
					break
				}
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1868, 4)))
				v109 = v100 - int32(1)
			} else {
				v109 = v84
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1868, 4))) = v109
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1872, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1872, 4))) = v111 + int32(1)
			v116 = v83
		}
		v121 = F___pthread_mutex_unlock(m, v10)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v116
	} else {
	}
	return
}
func F__ma_block_start_trans(m *base.Module, l0 int32) int32 {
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
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1539, 1))))
	if v5 != 0 {
		v6 = F__ma_setup_live_state(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			return v6
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v11
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 72, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = v13
		v25 = int32(0)
		base.Simd_p_fx270(m, v4, v11)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 992, 1))))
		if v29 == v25 {
			v39 = v25
			return v39
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v32 != 0 {
				v39 = v25
				return v39
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396192, 0, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v39 = base.B2i32(v35 != int32(0))
					return v39
				}
			}
		}
	}
}
func F__ma_calc_static_key_length(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = v9 + (v10 + l1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v12
	return v12
}
func F__ma_ck_write_btree(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v75 int32
	_ = v75
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v253 int64
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v374 int64
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	v15 = m.G0
	v17 = v15 - int32(2576)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 260, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 45, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2568, 8))) = int64(0)
	v29 = v23 + v24<<(uint(int32(3))%32)
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2560, 8))) = v30
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1543, 1))))
	if v32 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v30 != int64(-1) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v35
	v37 = int32(0)
	base.Simd_p_fx149(m, l1, v17)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v43 = v41 + v42
	if v43 == v37 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	base.MemoryCopy(m, v17+int32(32), v48, v43)
	goto L1
L4:
	;
	if v32 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v54 = int32(0)
	v57 = F_w_search_2(m, l0, v19|v21, l1, v30, v54, v54, int32(1))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v66 = F__ma_enlarge_root(m, l0, l1, v17+int32(2560))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L8
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	if v57 <= int32(0) {
		v68 = v57
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	v68 = v66
	goto L4
L12:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v122 != 0 {
		goto L23
	} else {
		goto L24
	}
L13:
	;
	v88 = int32(0)
	v89 = base.B2i32(v68 != v88)
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2560, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v90
	v92 = int64(0)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
	if v93 == v88 {
		v117 = v89
		v118 = v92
		goto L12
	} else {
		goto L17
	}
L14:
	;
	if v68 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	base.Simd_p_fx666(m, v17, l1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v17 + int32(32)
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2560, 8)))
	v83 = F__ma_write_undo_key_insert(m, l0, l1, v29, v80, v17+int32(2568))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2568, 8)))
	v117 = base.B2i32(v83 != int32(0))
	v118 = v87
	goto L12
L17:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
	if v98 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v117 = v89
	v118 = v92
	goto L12
L19:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v103 = v101 + int32(1700)
	v104 = F___pthread_mutex_lock(m, v103)
	mBase = m.M
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1545, 1))) = uint8(v105)
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1336, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 264, 8))) = v107
	v109 = F___pthread_mutex_unlock(m, v103)
	mBase = m.M
	v112 = F_pthread_cond_signal(m, v101+int32(1728))
	mBase = m.M
	goto L21
L20:
	;
	goto L21
L21:
	;
	v115 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v115)
	goto L18
L22:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 80, 8))) = int64(0)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	if v161 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v128 = v122 << (uint(int32(4)) % 32)
	goto L26
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L22
L26:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1196, 4)))
	v133 = v128 + v123
	v134 = int32(16)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-v134)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 80, 8)))
	v145 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v132, v136, v139, int32(3), v142, v118, v145)
	mBase = m.M
	v148 = v128 - v134
	if v148 != 0 {
		v128 = v148
		goto L26
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	goto L27
L29:
	;
	m.G0 = v17 + int32(2576)
	return v428
L30:
	;
	v428 = v117
	goto L29
L31:
	;
	goto L32
L32:
	;
	if v117 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v406 = int32(1)
	v418 = v161
	goto L35
L34:
	;
	v165 = m.G0
	v167 = v165 - int32(96)
	m.G0 = v167
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 68, 4))) = v167 + int32(72)
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1050, 2))))
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1054, 2))))
	v179 = base.I32_div_s(v175-int32(2), v178)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	if base.Ui32(v179) < base.Ui32(v180) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	F_delete_dynamic(m, v418)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L8
	} else {
		goto L72
	}
L36:
	;
	v182 = v179
	goto L38
L37:
	;
	v182 = v180
	goto L38
L38:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	if v184 != int32(255) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v197 = v178 * v182
	v199 = v169 + int32(1004)
	goto L43
L40:
	;
	v196 = v184 + int32(1)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 2, 1))))
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 1, 1))))
	v196 = v189 | v190<<(uint(int32(8))%32) + int32(3)
	goto L39
L43:
	;
	v214 = F__ma_ck_delete(m, l0, l1)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L8
	} else {
		goto L45
	}
L44:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1380, 4)))
	if v218 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	if v214 == int32(0) {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	base.MemoryFill(m, v219, int32(0), v218)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1380, 4)))
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1049, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+v223-int32(4))), 0, 1))) = uint8(v227)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1380, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v234 = v197 + v229
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v230-int32(1))), 0, 1))) = uint8(v234)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1380, 4)))
	v242 = int32(base.Ui32(v234) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v237-int32(2))), 0, 1))) = uint8(v242)
	if v197 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1380, 4)))
	base.MemoryCopy(m, v244+v245, v171, v197)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v248 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 2))) = uint16(v248)
	v253 = F__ma_new(m, l0, int32(3), v167+int32(68))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L8
	} else {
		goto L53
	}
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 88, 8))) = v253
	v256 = int32(1)
	if v253 == int64(-1) {
		v392 = v256
		goto L54
	} else {
		goto L55
	}
L54:
	;
	m.G0 = v167 + int32(96)
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v406 = v392
	v418 = v403
	goto L35
L55:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 8))) = v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v199
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = l0
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 1380, 4)))
	v267 = v259 + v266
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267-int32(2))), 0, 1))))
	v273 = int32(1)
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267-v273)), 0, 1))))
	v276 = v270<<(uint(int32(8))%32) | v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 28, 4))) = v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 24, 4))) = v276
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 1380, 4)))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+v279-int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 36, 4))) = v283
	if v283&v273 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 68, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4)))
	v294 = F__ma_write_keypage(m, v167, v292, int32(3))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L8
	} else {
		goto L60
	}
L57:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 888, 4)))
	v289 = v288
	goto L59
L58:
	;
	v289 = int32(0)
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 32, 4))) = v289
	goto L56
L60:
	;
	if v294 != 0 {
		v392 = v256
		goto L54
	} else {
		goto L61
	}
L61:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 52, 4))) = v199
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 4)))
	v300 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 64, 4))) = v300
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 60, 4))) = v300
	v304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1054, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 56, 4))) = v304
	v306 = v197 + v171
	v308 = v296 + v299*v297
	if base.Ui32(v306) < base.Ui32(v308) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v313 = v306
	goto L65
L63:
	;
	v347 = v297
	goto L64
L64:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v353 = int32(0) - v347
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+v196)), 3, 1))) = uint8(v353)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v358 = int32(base.Ui32(v353) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v196)), 2, 1))) = uint8(v358)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v363 = int32(base.Ui32(v353) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+v196)), 1, 1))) = uint8(v363)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v368 = int32(base.Ui32(v353) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+v196)), 0, 1))) = uint8(v368)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 88, 8)))
	F__ma_dpointer(m, v169, v370+v196+int32(4), v374)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L8
	} else {
		goto L70
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 48, 4))) = v313
	v330 = F__ma_ck_real_write_btree(m, l0, v167+int32(48), v167+int32(88), int32(4))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L8
	} else {
		goto L67
	}
L66:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	v347 = v335
	goto L64
L67:
	;
	if v330 != 0 {
		v392 = v256
		goto L54
	} else {
		goto L68
	}
L68:
	;
	v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1054, 2))))
	v333 = v313 + v332
	if base.Ui32(v333) < base.Ui32(v308) {
		v313 = v333
		goto L65
	} else {
		goto L69
	}
L69:
	;
	goto L66
L70:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 260, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 45, 1))))
	v384 = F__ma_ck_real_write_btree(m, l0, l1, v377+v379<<(uint(int32(3))%32), int32(4))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L8
	} else {
		goto L71
	}
L71:
	;
	v392 = v384
	goto L54
L72:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	F_my_free(m, v421)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L8
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = int32(0)
	v428 = v406
	goto L29
}
func F__ma_cmp_block_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = v14 + int32(12) - v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 836, 4)))
	if base.Ui32(v20) <= base.Ui32(v22+int32(32768)) {
		v41 = F_my_malloc(m, v22, int32(65552))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			if v41 == int32(0) {
				v80 = int32(1)
				m.G0 = v14 + int32(16)
				return v80
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v49 = v41
				v50 = int32(0)
				v51 = v48
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 900, 4)))
				if v54 != 0 {
					v55 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v55
				} else {
				}
				v60 = F__ma_read_block_record(m, l0, v49, l3)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					if v60 == int32(0) {
						v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
						v65 = F_mi_unique_comp(m, l1, l2, v49, v64)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v69 = base.B2i32(v65 != int32(0))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
							if v71 != 0 {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
								F_my_free(m, v72)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
									if v50 != 0 {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									} else {
										F_my_free(m, v49)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v80 = v69
											m.G0 = v14 + int32(16)
											return v80
										}
									}
								}
							} else {
								if v50 != 0 {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								} else {
									F_my_free(m, v49)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									}
								}
							}
						}
					} else {
						v69 = int32(1)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
						if v71 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
							F_my_free(m, v72)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
								if v50 != 0 {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								} else {
									F_my_free(m, v49)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									}
								}
							}
						} else {
							if v50 != 0 {
								v80 = v69
								m.G0 = v14 + int32(16)
								return v80
							} else {
								F_my_free(m, v49)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								}
							}
						}
					}
				}
			}
		}
	} else {
		if base.B2i32(base.Ui32(v20) <= base.Ui32(v22+int32(65536)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v22)) != 0 {
			v41 = F_my_malloc(m, v22, int32(65552))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				if v41 == int32(0) {
					v80 = int32(1)
					m.G0 = v14 + int32(16)
					return v80
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v49 = v41
					v50 = int32(0)
					v51 = v48
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 900, 4)))
					if v54 != 0 {
						v55 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v55
					} else {
					}
					v60 = F__ma_read_block_record(m, l0, v49, l3)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						if v60 == int32(0) {
							v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
							v65 = F_mi_unique_comp(m, l1, l2, v49, v64)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								v69 = base.B2i32(v65 != int32(0))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
								if v71 != 0 {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
									F_my_free(m, v72)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
										if v50 != 0 {
											v80 = v69
											m.G0 = v14 + int32(16)
											return v80
										} else {
											F_my_free(m, v49)
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												v80 = v69
												m.G0 = v14 + int32(16)
												return v80
											}
										}
									}
								} else {
									if v50 != 0 {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									} else {
										F_my_free(m, v49)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v80 = v69
											m.G0 = v14 + int32(16)
											return v80
										}
									}
								}
							}
						} else {
							v69 = int32(1)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
							if v71 != 0 {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
								F_my_free(m, v72)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
									if v50 != 0 {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									} else {
										F_my_free(m, v49)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v80 = v69
											m.G0 = v14 + int32(16)
											return v80
										}
									}
								}
							} else {
								if v50 != 0 {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								} else {
									F_my_free(m, v49)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									}
								}
							}
						}
					}
				}
			}
		} else {
			v36 = v14 - (v22+int32(15))&int32(-16)
			m.G0 = v36
			v49 = v36
			v50 = int32(1)
			v51 = v21
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 900, 4)))
			if v54 != 0 {
				v55 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v55
			} else {
			}
			v60 = F__ma_read_block_record(m, l0, v49, l3)
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				return int32(0)
			} else {
				if v60 == int32(0) {
					v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
					v65 = F_mi_unique_comp(m, l1, l2, v49, v64)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						v69 = base.B2i32(v65 != int32(0))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
						if v71 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
							F_my_free(m, v72)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
								if v50 != 0 {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								} else {
									F_my_free(m, v49)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									}
								}
							}
						} else {
							if v50 != 0 {
								v80 = v69
								m.G0 = v14 + int32(16)
								return v80
							} else {
								F_my_free(m, v49)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								}
							}
						}
					}
				} else {
					v69 = int32(1)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
					if v71 != 0 {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
						F_my_free(m, v72)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
							if v50 != 0 {
								v80 = v69
								m.G0 = v14 + int32(16)
								return v80
							} else {
								F_my_free(m, v49)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								}
							}
						}
					} else {
						if v50 != 0 {
							v80 = v69
							m.G0 = v14 + int32(16)
							return v80
						} else {
							F_my_free(m, v49)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								v80 = v69
								m.G0 = v14 + int32(16)
								return v80
							}
						}
					}
				}
			}
		}
	}
}
func F__ma_cmp_static_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	if v5&int32(16) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v78
L2:
	;
	v8 = int32(1)
	v12 = F_my_b_flush_io_cache(m, l0+int32(808), v8)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v19 = v5
	goto L4
L4:
	;
	v21 = int32(0)
	if v19&int32(4) == v21 {
		v78 = v21
		goto L1
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	if v12 != 0 {
		v78 = v8
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	v19 = v18
	goto L4
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 836, 4)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1316, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v28, v30, v31, int32(4))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v34 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 836, 4)))
	v41 = int32(0)
	if v40 == v41 {
		v65 = v41
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L12
L12:
	;
	v78 = int32(1)
	goto L1
L13:
	;
	if v65 == int32(0) {
		v78 = v21
		goto L1
	} else {
		goto L22
	}
L14:
	;
	goto L13
L15:
	;
	v46 = v38
	v47 = l1
	v48 = v40
	goto L16
L16:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if v52 == v53 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v65 = v52 - v53
	goto L14
L18:
	;
	v55 = int32(1)
	v60 = v48 - v55
	if v60 != 0 {
		v46 = v46 + v55
		v47 = v47 + v55
		v48 = v60
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v65 = v41
	goto L14
L22:
	;
	v70 = m.G1
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(368))), 0, 4)))
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(123)
	goto L12
}
func F__ma_dispose(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v55 int64
	_ = v55
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v89 int32
	_ = v89
	var v110 int32
	_ = v110
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v132 int64
	_ = v132
	var v133 int32
	_ = v133
	var v136 int64
	_ = v136
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	var v143 int32
	_ = v143
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	v12 = m.G0
	v14 = v12 - int32(80)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1464, 4))))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
	if v22 != int32(1) {
		v26 = v21 + int32(1700)
		v27 = F___pthread_mutex_lock(m, v26)
		mBase = m.M
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1545, 1))))
		if v31 != 0 {
			for {
				v38 = F_pthread_cond_wait(m, v21+int32(1728), v26)
				mBase = m.M
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1545, 1))))
				if v39 != 0 {
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v44 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v44)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1545, 1))) = uint8(v44)
		v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 264, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1336, 8))) = v48
		v50 = F___pthread_mutex_unlock(m, v26)
		mBase = m.M
	} else {
	}
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1336, 8)))
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1336, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1336, 8))) = l1
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1380, 4)))
	if v69 != 0 {
		base.MemoryFill(m, v14+int32(48), int32(0), v69)
	} else {
	}
	v76 = v14 + int32(48) + v69
	v77 = int32(1)
	v79 = int32(8)
	v80 = v69 + v79
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76-v77)), 0, 1))) = uint8(v80)
	v82 = int32(4)
	v84 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76-v82)), 0, 1))) = uint8(v84)
	v86 = int32(2)
	v89 = int32(base.Ui32(v80) >> (uint(v79) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76-v86)), 0, 1))) = uint8(v89)
	v110 = base.I32_wrap_i64(v67)
	v125 = int32(0)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v67) >> (uint(int64(56)) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v77, base.I32_wrap_i64(int64(base.Ui64(v67)>>(uint(int64(48))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, v86, base.I32_wrap_i64(int64(base.Ui64(v67)>>(uint(int64(40))%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v67)>>(uint(int64(32))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v82, int32(base.Ui32(v110)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v110)>>(uint(int32(16))%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v110)>>(uint(v79)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v110)
	base.Simd_p_v128_store64_lane(m, v76, v125, v125, __sv1, __sv1__h)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 4))) = v128 | int32(32)
	v132 = base.I64_div_u_s(l1, v17)
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1543, 1))))
	if v133 != 0 {
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 30, 4))) = uint32(v132)
		v136 = int64(base.Ui64(v132) >> (uint(int64(32)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 34, 1))) = uint8(v136)
		if v67 == int64(-1) {
			v142 = int64(1099511627775)
		} else {
			v141 = base.I64_div_u_s(v67, v17)
			v142 = v141
		}
		v143 = int32(12)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v143
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 35, 4))) = uint32(v142)
		v147 = int64(base.Ui64(v142) >> (uint(int64(32)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 39, 1))) = uint8(v147)
		v150 = v14 + int32(28)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v150
		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v161 = F_translog_write_record(m, v14+int32(40), int32(14), v155, l0, v143, int32(3), v14, v150, int32(0))
		mBase = m.M
		v164 = m.ExcPending
		if v164 != 0 {
			return int32(0)
		} else {
			v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1380, 4)))
			v171 = v167 + int32(8)
			v172 = base.B2i32(v161 != int32(0))
			v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1196, 4)))
			v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1484, 4)))
			if l2 != 0 {
				v182 = int32(4)
			} else {
				v182 = int32(2)
			}
			if l2 != 0 {
				v185 = int32(2)
			} else {
				v185 = int32(0)
			}
			v186 = int32(0)
			v189 = F_pagecache_write_part(m, v173, v16+int32(1388), v132, int32(0), v14+int32(48), v179, v182, v185, v186, v14, int64(0), v186, v171)
			mBase = m.M
			v190 = m.ExcPending
			if v190 != 0 {
				return int32(0)
			} else {
				if l2 != 0 {
					v191 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v191)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(6)
					v197 = F_insert_dynamic(m, l0+int32(512), v14)
					mBase = m.M
					v198 = m.ExcPending
					if v198 != 0 {
						return int32(0)
					} else {
						m.G0 = v14 + int32(80)
						if v189 != 0 {
							v203 = int32(1)
						} else {
							v203 = v172
						}
						return v203
					}
				} else {
					m.G0 = v14 + int32(80)
					if v189 != 0 {
						v203 = int32(1)
					} else {
						v203 = v172
					}
					return v203
				}
			}
		}
	} else {
		v171 = v80
		v172 = int32(0)
		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1196, 4)))
		v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1484, 4)))
		if l2 != 0 {
			v182 = int32(4)
		} else {
			v182 = int32(2)
		}
		if l2 != 0 {
			v185 = int32(2)
		} else {
			v185 = int32(0)
		}
		v186 = int32(0)
		v189 = F_pagecache_write_part(m, v173, v16+int32(1388), v132, int32(0), v14+int32(48), v179, v182, v185, v186, v14, int64(0), v186, v171)
		mBase = m.M
		v190 = m.ExcPending
		if v190 != 0 {
			return int32(0)
		} else {
			if l2 != 0 {
				v191 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v191)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(6)
				v197 = F_insert_dynamic(m, l0+int32(512), v14)
				mBase = m.M
				v198 = m.ExcPending
				if v198 != 0 {
					return int32(0)
				} else {
					m.G0 = v14 + int32(80)
					if v189 != 0 {
						v203 = int32(1)
					} else {
						v203 = v172
					}
					return v203
				}
			} else {
				m.G0 = v14 + int32(80)
				if v189 != 0 {
					v203 = int32(1)
				} else {
					v203 = v172
				}
				return v203
			}
		}
	}
}
func F__ma_end_block_record(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	F_my_free(m, v2)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		F_delete_dynamic(m, l0+int32(484))
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			F_my_free(m, v9)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
				F_my_free(m, v12)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = int32(-1)
					return
				}
			}
		}
	}
}
func F__ma_killed_ptr(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v2 = int32(0)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v3 == v2 {
		v19 = v2
		return v19
	} else {
		v6 = F_thd_kill_level(m, v3)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 != int32(100) {
				v19 = v2
			} else {
				v12 = m.G1
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(188)
				v19 = int32(1)
			}
			return v19
		}
	}
}
func F__ma_reset_status(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v17 int64
	_ = v17
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v2 = int32(0)
	v4, v4__h = 0x0, 0x0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 336, 4))) = v2
	v8 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 192, 8))) = v8
	base.Simd_p_v128_store(m, v5, int32(24), v4, v4__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 64, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 328, 8))) = int64(65535)
	v17 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 200, 8))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 4))) = v2
	base.Simd_p_v128_store(m, v5, int32(40), v4, v4__h)
	v23 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1534, 2))) = uint16(v23)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 56, 8))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 8))) = v28
	base.Simd_p_fx647(m, v27, v5, v4, v4__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 264, 8))) = v17
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 892, 4)))
	if v40 != 0 {
		v42 = int32(0)
		v44 = v2
		for {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 260, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v44)), 0, 8))) = int64(-1)
			v53 = v42 + int32(1)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 892, 4)))
			if base.Ui32(v53) < base.Ui32(v54) {
				v42 = v53
				v44 = v44 + int32(8)
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__ma_safe_mul(m *base.Module, l0 int64, l1 int64) int64 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v29 int64
	_ = v29
	var v36 int64
	_ = v36
	var v47 int64
	_ = v47
	var v51 int64
	_ = v51
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	v4 = int64(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v15 = int64(32)
	v16 = int64(base.Ui64(l1) >> (uint(v15) % 64))
	v18 = int64(base.Ui64(l0) >> (uint(v15) % 64))
	v21 = int64(4294967295)
	v22 = l1 & v21
	v24 = l0 & v21
	v25 = v22 * v24
	v29 = int64(base.Ui64(v25)>>(uint(v15)%64)) + v22*v18
	v36 = v24*v16 + v29&v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = l0*v4 + v4*l1 + v16*v18 + int64(base.Ui64(v29)>>(uint(v15)%64)) + int64(base.Ui64(v36)>>(uint(v15)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v25&v21 | v36<<(uint(v15)%64)
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
	m.G0 = v7 + int32(16)
	v51 = int64(-1)
	if v47 != int64(0) {
		v56 = v51
	} else {
		v56 = l0 * l1
	}
	if l0 == int64(0) {
		v59 = v51
	} else {
		v59 = v56
	}
	return v59
}
func F__ma_scan_end_block_record(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	F_my_free(m, v3)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = int32(0)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
		if v8 != 0 {
			F_my_free(m, v8)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
				return
			}
		} else {
			return
		}
	}
}
func F__ma_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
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
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 1))) = uint8(v11)
	v17 = F__ma_search_no_save(m, l0, l1, l2, l3, v9+int32(12), v9+int32(8))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if l2&int32(32) == int32(0) {
		} else {
			if v17 != 0 {
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1464, 4)))
				if v26 != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					base.MemoryCopy(m, v27, v28, v26)
				} else {
				}
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = v30 + v31
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v30 + v34
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4)))
				v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 8))) = v39
				v41 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 2))) = uint16(v41)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v38
			}
		}
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
		if v49 != 0 {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
			v55 = v49 << (uint(int32(4)) % 32)
			for {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1196, 4)))
				v60 = v55 + v50
				v61 = int32(16)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60-v61)), 0, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60-int32(12))), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 80, 8)))
				v72 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60-int32(4))), 0, 1))))
				F_pagecache_unlock_by_link(m, v59, v63, v66, int32(3), v69, int64(0), v72)
				mBase = m.M
				v75 = v55 - v61
				if v75 != 0 {
					v55 = v75
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
		m.G0 = v9 + int32(16)
		return v17
	}
}
func F__ma_seq_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v117 int32
	_ = v117
	v7 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(2560)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1380, 4)))
	v27 = v21 + (v22 + v25)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v27
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v17 + int32(32)
	v36 = v20 + v22
	if base.Ui32(v36) <= base.Ui32(v27) {
		v100 = v7
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(2560)
	return v117
L2:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v106 == v36))
	v117 = v100
	goto L1
L3:
	;
	goto L4
L4:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32) int32)(m, v17+int32(8), v19, v21, v17+int32(28))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	if v78 != 0 {
		v100 = v78
		goto L2
	} else {
		goto L22
	}
L6:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	v78 = F_ha_key_cmp(m, v67, v17+int32(32), v70, v71+v72, v74|l2, v17+int32(2552))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L7
	} else {
		goto L14
	}
L7:
	;
	return int32(0)
L8:
	;
	if v57 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	if base.Ui32(v61) <= base.Ui32(v36) {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	F__ma_set_fatal_error_with_share(m, v24, int32(126))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	v117 = int32(2147483647)
	goto L1
L14:
	;
	if v78 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v57 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	goto L5
L18:
	;
	base.MemoryCopy(m, l4, v17+int32(32), v57)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v85
	if base.Ui32(v85) < base.Ui32(v36) {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v100 = v78
	goto L2
L22:
	;
	if v57 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	base.MemoryCopy(m, l4, v17+int32(32), v57)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v100 = int32(0)
	goto L2
}
func F__ma_sort_write_record(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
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
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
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
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v188 int32
	_ = v188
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
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int64
	_ = v249
	var v250 int64
	_ = v250
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v274 int64
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v383 int64
	_ = v383
	var v388 int64
	_ = v388
	var v392 int64
	_ = v392
	var v393 int64
	_ = v393
	var v396 int64
	_ = v396
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int64
	_ = v419
	var v421 int64
	_ = v421
	var v423 int32
	_ = v423
	var v429 int64
	_ = v429
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v456 int32
	_ = v456
	v2 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(144)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v24 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(144)
	return v456
L2:
	;
	v415 = int32(0)
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1229, 1))))
	if v416 == v415 {
		v456 = v415
		goto L1
	} else {
		goto L113
	}
L3:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 8))) = v27
	v29 = int32(1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 172, 4)))
	switch v30 {
	case 0:
		goto L7
	case 1:
		goto L6
	case 2:
		goto L5
	case 3:
		goto L8
	case 4:
		v456 = v29
		goto L1
	default:
		goto L2
	}
L4:
	;
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v393 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 840, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v392 + v393
	v396 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 8))) = v396 + int64(1)
	goto L2
L5:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 752, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4))) = v279
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1144, 1))))
	v283 = v18 + int32(128)
	if base.Ui32(v279) <= base.Ui32(int32(253)) {
		goto L68
	} else {
		goto L69
	}
L6:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 452, 4)))
	if v82 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L7:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 852, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 840, 4)))
	if base.Ui32(v55+v56) <= base.Ui32(v54) {
		goto L16
	} else {
		goto L17
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1264, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32) int64)(m, v22, v31)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 8))) = v33
	if v33 == int64(-1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v40 = m.G1
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(368))), 0, 4)))
	goto L14
L12:
	;
	goto L13
L13:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v51
	goto L2
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v44
	F__ma_check_print_error(m, v21, int32(8638798), v18+int32(16))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v456 = v29
	goto L1
L16:
	;
	if v56 == int32(0) {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v67 = F__my_b_write(m, v22+int32(808), v53, v56)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L9
	} else {
		goto L23
	}
L19:
	;
	if v56 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	base.MemoryCopy(m, v55, v53, v56)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4))) = v62 + v56
	goto L4
L23:
	;
	if v67 == int32(0) {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v71 = m.G1
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
	goto L25
L25:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v75
	F__ma_check_print_error(m, v21, int32(8638798), v18+int32(32))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v456 = v29
	goto L1
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4))) = v188
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1296, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32, int32) int32)(m, v22, v190)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L9
	} else {
		goto L46
	}
L28:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v188 = v85
	goto L27
L29:
	;
	goto L30
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 840, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v88 = int32(0)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 900, 4)))
	if v90 == v88 {
		v153 = v88
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
	v157 = v153 + v86 + int32(92)
	v158 = base.I64_extend_i32_u(v157)
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 8)))
	if base.Ui64(v159) < base.Ui64(v158) {
		goto L41
	} else {
		goto L42
	}
L32:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 452, 4)))
	v100 = v95
	v107 = v2
	v109 = v90 * int32(12)
	goto L33
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v112 = v87 + v111
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(4))), 0, 4)))
	switch v116 - int32(1) {
	case 0:
		goto L39
	case 1:
		goto L38
	case 2:
		goto L37
	case 3:
		goto L36
	default:
		v129 = int32(0)
		goto L35
	}
L34:
	;
	v153 = v135
	goto L31
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(8))), 0, 4))) = v129
	v133 = int32(12)
	v135 = v129 + v107
	v137 = v109 - v133
	if v137 != 0 {
		v100 = v100 + v133
		v107 = v135
		v109 = v137
		goto L33
	} else {
		goto L40
	}
L36:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v129 = v128
	goto L35
L37:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(2))), 0, 1))))
	v129 = v121 | v124<<(uint(int32(16))%32)
	goto L35
L38:
	;
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
	v129 = v120
	goto L35
L39:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	v129 = v119
	goto L35
L40:
	;
	goto L34
L41:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 101628, 4)))
	v164 = F_my_realloc(m, v154, v157, v161|int32(192))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L9
	} else {
		goto L44
	}
L42:
	;
	v170 = v154
	goto L43
L43:
	;
	v188 = v170 + int32(24)
	goto L27
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = v164
	if v164 == int32(0) {
		v456 = v29
		goto L1
	} else {
		goto L45
	}
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 8))) = v158
	v170 = v164
	goto L43
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4))) = v192
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v196 = F__ma_rec_pack(m, v22, v188, v195)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4))) = v196
	if v196 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v200 = m.G1
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(368))), 0, 4)))
	goto L50
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(0)
	v214 = v196
	goto L52
L50:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v204
	F__ma_check_print_error(m, v21, int32(8661148), v18+int32(48))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L9
	} else {
		goto L51
	}
L51:
	;
	v456 = v29
	goto L1
L52:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 852, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1032, 4))) = v229 | int32(256)
	v239 = v214 + base.B2i32(base.Ui32(int32(65516)) < base.Ui32(v214)) + int32(3)
	if base.Ui32(v228) < base.Ui32(v239) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L2
L54:
	;
	v241 = v239
	goto L56
L55:
	;
	v241 = v228
	goto L56
L56:
	;
	v245 = (v241 + int32(3)) & int32(-4)
	if base.Ui32(int32(16777212)) <= base.Ui32(v245) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v248 = int32(16777212)
	goto L59
L58:
	;
	v248 = v245
	goto L59
L59:
	;
	v249 = base.I64_extend_i32_u(v248)
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v258 = F__ma_write_part_record(m, v22, int64(0), v248, v249+v250, v18+int32(136), v18+int32(140), v18+int32(128))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L9
	} else {
		goto L60
	}
L60:
	;
	if v258 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v260 = m.G1
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(368))), 0, 4)))
	goto L64
L62:
	;
	goto L63
L63:
	;
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v271 + v249
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 8))) = v274 + int64(1)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4)))
	if v278 != 0 {
		v214 = v278
		goto L52
	} else {
		goto L66
	}
L64:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = v264
	F__ma_check_print_error(m, v21, int32(8638798), v18-int32(-64))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L9
	} else {
		goto L65
	}
L65:
	;
	v456 = v29
	goto L1
L66:
	;
	goto L53
L67:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 900, 4)))
	if v306 != 0 {
		goto L77
	} else {
		goto L78
	}
L68:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))) = uint8(v279)
	v305 = int32(1)
	goto L67
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v279) <= base.Ui32(int32(65535)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 1, 2))) = uint16(v279)
	v291 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))) = uint8(v291)
	v305 = int32(3)
	goto L67
L72:
	;
	goto L73
L73:
	;
	v294 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))) = uint8(v294)
	if v281 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 1, 2))) = uint16(v279)
	v300 = int32(base.Ui32(v279) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 3, 1))) = uint8(v300)
	v305 = int32(4)
	goto L67
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 1, 4))) = v279
	v305 = int32(5)
	goto L67
L77:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1144, 1))))
	v310 = v18 + int32(128) + v305
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 756, 4)))
	if base.Ui32(v311) <= base.Ui32(int32(253)) {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	v335 = v305
	goto L79
L79:
	;
	v337 = v22 + int32(808)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 852, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4)))
	if base.Ui32(v339+v335) <= base.Ui32(v338) {
		goto L93
	} else {
		goto L94
	}
L80:
	;
	v335 = v333 + v305
	goto L79
L81:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))) = uint8(v311)
	v333 = int32(1)
	goto L80
L82:
	;
	goto L83
L83:
	;
	if base.Ui32(v311) <= base.Ui32(int32(65535)) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 1, 2))) = uint16(v311)
	v319 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))) = uint8(v319)
	v333 = int32(3)
	goto L80
L85:
	;
	goto L86
L86:
	;
	v322 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))) = uint8(v322)
	if v307 == int32(1) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 1, 2))) = uint16(v311)
	v328 = int32(base.Ui32(v311) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 3, 1))) = uint8(v328)
	v333 = int32(4)
	goto L80
L88:
	;
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 1, 4))) = v311
	v333 = int32(5)
	goto L80
L90:
	;
	v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v383 + base.I64_extend_i32_u(v335+v279)
	v388 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 8))) = v388 + int64(1)
	goto L2
L91:
	;
	v372 = m.G1
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+int32(368))), 0, 4)))
	goto L111
L92:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 852, 4)))
	if base.Ui32(v279+v355) <= base.Ui32(v357) {
		goto L102
	} else {
		goto L103
	}
L93:
	;
	if v335 == int32(0) {
		v355 = v339
		goto L92
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v352 = F__my_b_write(m, v337, v18+int32(128), v335)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L9
	} else {
		goto L100
	}
L96:
	;
	if v335 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	base.MemoryCopy(m, v339, v18+int32(128), v335)
	goto L99
L98:
	;
	goto L99
L99:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4)))
	v348 = v347 + v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4))) = v348
	v355 = v348
	goto L92
L100:
	;
	if v352 != 0 {
		goto L91
	} else {
		goto L101
	}
L101:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4)))
	v355 = v354
	goto L92
L102:
	;
	if v279 == int32(0) {
		goto L90
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v366 = F__my_b_write(m, v337, v356, v279)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L9
	} else {
		goto L109
	}
L105:
	;
	if v279 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	base.MemoryCopy(m, v355, v356, v279)
	goto L108
L107:
	;
	goto L108
L108:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 848, 4))) = v363 + v279
	goto L90
L109:
	;
	if v366 == int32(0) {
		goto L90
	} else {
		goto L110
	}
L110:
	;
	goto L91
L111:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v376
	F__ma_check_print_error(m, v21, int32(8638798), v18+int32(80))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L9
	} else {
		goto L112
	}
L112:
	;
	v456 = v29
	goto L1
L113:
	;
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
	v421 = v419 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8))) = v421
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2811, 1))))
	if v423&int32(128) == int32(0) {
		v456 = v415
		goto L1
	} else {
		goto L114
	}
L114:
	;
	v429 = base.I64_rem_u_s(v421, int64(100000))
	if v429 != int64(0) {
		v456 = v415
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v433 = v18 + int32(96)
	v435 = F_longlong10_to_str(m, v421, v433, int32(-10))
	mBase = m.M
	goto L116
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v433
	F_printf(m, int32(8931090), v18)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L9
	} else {
		goto L117
	}
L117:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8965744, 0, 4)))
	v442 = F_fflush(m, v441)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L9
	} else {
		goto L118
	}
L118:
	;
	v456 = v415
	goto L1
}
func F__ma_static_keypos_to_recpos(m *base.Module, l0 int32, l1 int64) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 4))))
	return l1 * v3
}
func F__ma_transaction_recpos_to_keypos(m *base.Module, l0 int32, l1 int64) int64 {
	return l1 << (uint(int64(1)) % 64)
}
func F__ma_transparent_recpos(m *base.Module, l0 int32, l1 int64) int64 {
	return l1
}
func F__ma_unlock_key_del(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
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
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
	if v4 == int32(1) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = v7 + int32(1700)
		v10 = F___pthread_mutex_lock(m, v9)
		mBase = m.M
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1545, 1))) = uint8(v11)
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1336, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 264, 8))) = v13
		v15 = F___pthread_mutex_unlock(m, v9)
		mBase = m.M
		v17 = v7 + int32(1728)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		if v19 == v11 {
			v23 = F___private_cond_signal(m, v17, int32(1))
			mBase = m.M
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
			if v24 != 0 {
				v26 = v7 + int32(1736)
				for {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					v33 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v29, v29+int32(1))
					if v29 != v33 {
						continue
					} else {
						break
					}
					break
				}
				F___wasilibc_futex_wake_wasix(m, v26, int32(1))
				mBase = m.M
			} else {
			}
		}
	} else {
	}
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v45)
	return
}
func F__ma_update_state_lsns(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v8 = l0 + int32(1672)
	v9 = F___pthread_mutex_lock(m, v8)
	v10 = F__ma_update_state_lsns_sub(m, l0, l1, l2, l3, l4)
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = F___pthread_mutex_unlock(m, v8)
		return v10
	}
}
func F__ma_write_static_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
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
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v77 int64
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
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
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v181 int32
	_ = v181
	var v182 int64
	_ = v182
	var v197 int32
	_ = v197
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 200, 8)))
	if v14 == int64(-1) {
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 40, 8)))
		v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 792, 8)))
		v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 840, 4))))
		if base.Ui64(v61-v62) < base.Ui64(v60) {
			v65 = m.G1
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(135)
			v197 = int32(2)
			m.G0 = v11 + int32(16)
			return v197
		} else {
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1488, 1))))
			if v72 == int32(0) {
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
				if v88&int32(16) != 0 {
					v92 = l0 + int32(808)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 836, 4)))
					if base.Ui32(v94+v96) <= base.Ui32(v93) {
						if v96 == int32(0) {
						} else {
							if v96 != 0 {
								base.MemoryCopy(m, v94, l1, v96)
							} else {
							}
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v102 + v96
						}
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 840, 4)))
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 836, 4)))
						if v141 == v142 {
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
							v197 = int32(0)
							m.G0 = v11 + int32(16)
							return v197
						} else {
							v144 = v141 - v142
							v145 = int32(0)
							v146 = base.B2i32(v144 == v145)
							if v146 == v145 {
								base.MemoryFill(m, v11+int32(8), int32(0), v144)
							} else {
							}
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
							if base.Ui32(v154+v144) <= base.Ui32(v153) {
								if v146 == int32(0) {
									base.MemoryFill(m, v154, int32(0), v144)
								} else {
								}
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v161 + v144
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
								v197 = int32(0)
								m.G0 = v11 + int32(16)
								return v197
							} else {
								v166 = F__my_b_write(m, v92, v11+int32(8), v144)
								mBase = m.M
								v167 = m.ExcPending
								if v167 != 0 {
									return int32(0)
								} else {
									if v166 == int32(0) {
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
										v197 = int32(0)
									} else {
										v197 = int32(1)
									}
									m.G0 = v11 + int32(16)
									return v197
								}
							}
						}
					} else {
						v105 = F__my_b_write(m, v92, l1, v96)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							if v105 == int32(0) {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 840, 4)))
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 836, 4)))
								if v141 == v142 {
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
									v197 = int32(0)
									m.G0 = v11 + int32(16)
									return v197
								} else {
									v144 = v141 - v142
									v145 = int32(0)
									v146 = base.B2i32(v144 == v145)
									if v146 == v145 {
										base.MemoryFill(m, v11+int32(8), int32(0), v144)
									} else {
									}
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
									if base.Ui32(v154+v144) <= base.Ui32(v153) {
										if v146 == int32(0) {
											base.MemoryFill(m, v154, int32(0), v144)
										} else {
										}
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v161 + v144
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
										v197 = int32(0)
										m.G0 = v11 + int32(16)
										return v197
									} else {
										v166 = F__my_b_write(m, v92, v11+int32(8), v144)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											if v166 == int32(0) {
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
												v197 = int32(0)
											} else {
												v197 = int32(1)
											}
											m.G0 = v11 + int32(16)
											return v197
										}
									}
								}
							} else {
								v197 = int32(1)
								m.G0 = v11 + int32(16)
								return v197
							}
						}
					}
				} else {
					v110 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v110
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 836, 4)))
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 40, 8)))
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1476, 4)))
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1320, 4)))
					v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l1, v114, v116, v117)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						return int32(0)
					} else {
						if v119 != 0 {
							v197 = v110
							m.G0 = v11 + int32(16)
							return v197
						} else {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 840, 4)))
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 836, 4)))
							if v122 == v123 {
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
								v197 = int32(0)
								m.G0 = v11 + int32(16)
								return v197
							} else {
								v125 = v122 - v123
								if v125 != 0 {
									base.MemoryFill(m, v11+int32(8), int32(0), v125)
								} else {
								}
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 40, 8)))
								v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 836, 4))))
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1476, 4)))
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1320, 4)))
								v138 = m.T0[v137].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v11+int32(8), v125, v133+v134, v136)
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
									return int32(0)
								} else {
									if v138 != 0 {
										v197 = v110
									} else {
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
										v197 = int32(0)
									}
									m.G0 = v11 + int32(16)
									return v197
								}
							}
						}
					}
				}
			} else {
				v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8)))
				v83 = F__ma_update_tmp_file_size(m, v13+int32(1496), (v62+v77+int64(8191))&int64(-8192))
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					if v83 == int32(0) {
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
						if v88&int32(16) != 0 {
							v92 = l0 + int32(808)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 836, 4)))
							if base.Ui32(v94+v96) <= base.Ui32(v93) {
								if v96 == int32(0) {
								} else {
									if v96 != 0 {
										base.MemoryCopy(m, v94, l1, v96)
									} else {
									}
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v102 + v96
								}
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 840, 4)))
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 836, 4)))
								if v141 == v142 {
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
									v197 = int32(0)
									m.G0 = v11 + int32(16)
									return v197
								} else {
									v144 = v141 - v142
									v145 = int32(0)
									v146 = base.B2i32(v144 == v145)
									if v146 == v145 {
										base.MemoryFill(m, v11+int32(8), int32(0), v144)
									} else {
									}
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
									if base.Ui32(v154+v144) <= base.Ui32(v153) {
										if v146 == int32(0) {
											base.MemoryFill(m, v154, int32(0), v144)
										} else {
										}
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v161 + v144
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
										v197 = int32(0)
										m.G0 = v11 + int32(16)
										return v197
									} else {
										v166 = F__my_b_write(m, v92, v11+int32(8), v144)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											if v166 == int32(0) {
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
												v197 = int32(0)
											} else {
												v197 = int32(1)
											}
											m.G0 = v11 + int32(16)
											return v197
										}
									}
								}
							} else {
								v105 = F__my_b_write(m, v92, l1, v96)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									if v105 == int32(0) {
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 840, 4)))
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 836, 4)))
										if v141 == v142 {
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
											v197 = int32(0)
											m.G0 = v11 + int32(16)
											return v197
										} else {
											v144 = v141 - v142
											v145 = int32(0)
											v146 = base.B2i32(v144 == v145)
											if v146 == v145 {
												base.MemoryFill(m, v11+int32(8), int32(0), v144)
											} else {
											}
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
											if base.Ui32(v154+v144) <= base.Ui32(v153) {
												if v146 == int32(0) {
													base.MemoryFill(m, v154, int32(0), v144)
												} else {
												}
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v161 + v144
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
												v197 = int32(0)
												m.G0 = v11 + int32(16)
												return v197
											} else {
												v166 = F__my_b_write(m, v92, v11+int32(8), v144)
												mBase = m.M
												v167 = m.ExcPending
												if v167 != 0 {
													return int32(0)
												} else {
													if v166 == int32(0) {
														v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
														v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
														v197 = int32(0)
													} else {
														v197 = int32(1)
													}
													m.G0 = v11 + int32(16)
													return v197
												}
											}
										}
									} else {
										v197 = int32(1)
										m.G0 = v11 + int32(16)
										return v197
									}
								}
							}
						} else {
							v110 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v110
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 836, 4)))
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 40, 8)))
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1476, 4)))
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1320, 4)))
							v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l1, v114, v116, v117)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								return int32(0)
							} else {
								if v119 != 0 {
									v197 = v110
									m.G0 = v11 + int32(16)
									return v197
								} else {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 840, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 836, 4)))
									if v122 == v123 {
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
										v197 = int32(0)
										m.G0 = v11 + int32(16)
										return v197
									} else {
										v125 = v122 - v123
										if v125 != 0 {
											base.MemoryFill(m, v11+int32(8), int32(0), v125)
										} else {
										}
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 40, 8)))
										v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 836, 4))))
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1476, 4)))
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1320, 4)))
										v138 = m.T0[v137].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v11+int32(8), v125, v133+v134, v136)
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
											return int32(0)
										} else {
											if v138 != 0 {
												v197 = v110
											} else {
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
												v197 = int32(0)
											}
											m.G0 = v11 + int32(16)
											return v197
										}
									}
								}
							}
						}
					} else {
						v197 = int32(2)
						m.G0 = v11 + int32(16)
						return v197
					}
				}
			}
		}
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))))
		if v17 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 40, 8)))
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 792, 8)))
			v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 840, 4))))
			if base.Ui64(v61-v62) < base.Ui64(v60) {
				v65 = m.G1
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(135)
				v197 = int32(2)
				m.G0 = v11 + int32(16)
				return v197
			} else {
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1488, 1))))
				if v72 == int32(0) {
					v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
					if v88&int32(16) != 0 {
						v92 = l0 + int32(808)
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 836, 4)))
						if base.Ui32(v94+v96) <= base.Ui32(v93) {
							if v96 == int32(0) {
							} else {
								if v96 != 0 {
									base.MemoryCopy(m, v94, l1, v96)
								} else {
								}
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v102 + v96
							}
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 840, 4)))
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 836, 4)))
							if v141 == v142 {
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
								v197 = int32(0)
								m.G0 = v11 + int32(16)
								return v197
							} else {
								v144 = v141 - v142
								v145 = int32(0)
								v146 = base.B2i32(v144 == v145)
								if v146 == v145 {
									base.MemoryFill(m, v11+int32(8), int32(0), v144)
								} else {
								}
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
								if base.Ui32(v154+v144) <= base.Ui32(v153) {
									if v146 == int32(0) {
										base.MemoryFill(m, v154, int32(0), v144)
									} else {
									}
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v161 + v144
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
									v197 = int32(0)
									m.G0 = v11 + int32(16)
									return v197
								} else {
									v166 = F__my_b_write(m, v92, v11+int32(8), v144)
									mBase = m.M
									v167 = m.ExcPending
									if v167 != 0 {
										return int32(0)
									} else {
										if v166 == int32(0) {
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
											v197 = int32(0)
										} else {
											v197 = int32(1)
										}
										m.G0 = v11 + int32(16)
										return v197
									}
								}
							}
						} else {
							v105 = F__my_b_write(m, v92, l1, v96)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								if v105 == int32(0) {
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 840, 4)))
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 836, 4)))
									if v141 == v142 {
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
										v197 = int32(0)
										m.G0 = v11 + int32(16)
										return v197
									} else {
										v144 = v141 - v142
										v145 = int32(0)
										v146 = base.B2i32(v144 == v145)
										if v146 == v145 {
											base.MemoryFill(m, v11+int32(8), int32(0), v144)
										} else {
										}
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
										if base.Ui32(v154+v144) <= base.Ui32(v153) {
											if v146 == int32(0) {
												base.MemoryFill(m, v154, int32(0), v144)
											} else {
											}
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v161 + v144
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
											v197 = int32(0)
											m.G0 = v11 + int32(16)
											return v197
										} else {
											v166 = F__my_b_write(m, v92, v11+int32(8), v144)
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int32(0)
											} else {
												if v166 == int32(0) {
													v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
													v197 = int32(0)
												} else {
													v197 = int32(1)
												}
												m.G0 = v11 + int32(16)
												return v197
											}
										}
									}
								} else {
									v197 = int32(1)
									m.G0 = v11 + int32(16)
									return v197
								}
							}
						}
					} else {
						v110 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v110
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 836, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 40, 8)))
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1476, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1320, 4)))
						v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l1, v114, v116, v117)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							if v119 != 0 {
								v197 = v110
								m.G0 = v11 + int32(16)
								return v197
							} else {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 840, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 836, 4)))
								if v122 == v123 {
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
									v197 = int32(0)
									m.G0 = v11 + int32(16)
									return v197
								} else {
									v125 = v122 - v123
									if v125 != 0 {
										base.MemoryFill(m, v11+int32(8), int32(0), v125)
									} else {
									}
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 40, 8)))
									v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 836, 4))))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1476, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1320, 4)))
									v138 = m.T0[v137].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v11+int32(8), v125, v133+v134, v136)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										return int32(0)
									} else {
										if v138 != 0 {
											v197 = v110
										} else {
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
											v197 = int32(0)
										}
										m.G0 = v11 + int32(16)
										return v197
									}
								}
							}
						}
					}
				} else {
					v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8)))
					v83 = F__ma_update_tmp_file_size(m, v13+int32(1496), (v62+v77+int64(8191))&int64(-8192))
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return int32(0)
					} else {
						if v83 == int32(0) {
							v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
							if v88&int32(16) != 0 {
								v92 = l0 + int32(808)
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 836, 4)))
								if base.Ui32(v94+v96) <= base.Ui32(v93) {
									if v96 == int32(0) {
									} else {
										if v96 != 0 {
											base.MemoryCopy(m, v94, l1, v96)
										} else {
										}
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v102 + v96
									}
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 840, 4)))
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 836, 4)))
									if v141 == v142 {
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
										v197 = int32(0)
										m.G0 = v11 + int32(16)
										return v197
									} else {
										v144 = v141 - v142
										v145 = int32(0)
										v146 = base.B2i32(v144 == v145)
										if v146 == v145 {
											base.MemoryFill(m, v11+int32(8), int32(0), v144)
										} else {
										}
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
										if base.Ui32(v154+v144) <= base.Ui32(v153) {
											if v146 == int32(0) {
												base.MemoryFill(m, v154, int32(0), v144)
											} else {
											}
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v161 + v144
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
											v197 = int32(0)
											m.G0 = v11 + int32(16)
											return v197
										} else {
											v166 = F__my_b_write(m, v92, v11+int32(8), v144)
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int32(0)
											} else {
												if v166 == int32(0) {
													v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
													v197 = int32(0)
												} else {
													v197 = int32(1)
												}
												m.G0 = v11 + int32(16)
												return v197
											}
										}
									}
								} else {
									v105 = F__my_b_write(m, v92, l1, v96)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										if v105 == int32(0) {
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 840, 4)))
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 836, 4)))
											if v141 == v142 {
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
												v197 = int32(0)
												m.G0 = v11 + int32(16)
												return v197
											} else {
												v144 = v141 - v142
												v145 = int32(0)
												v146 = base.B2i32(v144 == v145)
												if v146 == v145 {
													base.MemoryFill(m, v11+int32(8), int32(0), v144)
												} else {
												}
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
												if base.Ui32(v154+v144) <= base.Ui32(v153) {
													if v146 == int32(0) {
														base.MemoryFill(m, v154, int32(0), v144)
													} else {
													}
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v161 + v144
													v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
													v197 = int32(0)
													m.G0 = v11 + int32(16)
													return v197
												} else {
													v166 = F__my_b_write(m, v92, v11+int32(8), v144)
													mBase = m.M
													v167 = m.ExcPending
													if v167 != 0 {
														return int32(0)
													} else {
														if v166 == int32(0) {
															v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
															v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
															v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
															v197 = int32(0)
														} else {
															v197 = int32(1)
														}
														m.G0 = v11 + int32(16)
														return v197
													}
												}
											}
										} else {
											v197 = int32(1)
											m.G0 = v11 + int32(16)
											return v197
										}
									}
								}
							} else {
								v110 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v110
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 836, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 40, 8)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1476, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1320, 4)))
								v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l1, v114, v116, v117)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									return int32(0)
								} else {
									if v119 != 0 {
										v197 = v110
										m.G0 = v11 + int32(16)
										return v197
									} else {
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 840, 4)))
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 836, 4)))
										if v122 == v123 {
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
											v197 = int32(0)
											m.G0 = v11 + int32(16)
											return v197
										} else {
											v125 = v122 - v123
											if v125 != 0 {
												base.MemoryFill(m, v11+int32(8), int32(0), v125)
											} else {
											}
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 40, 8)))
											v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 836, 4))))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1476, 4)))
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1320, 4)))
											v138 = m.T0[v137].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v11+int32(8), v125, v133+v134, v136)
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
												return int32(0)
											} else {
												if v138 != 0 {
													v197 = v110
												} else {
													v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8)))
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 840, 4))))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 8))) = v176 + v178
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 192, 8))) = v182 + int64(1)
													v197 = int32(0)
												}
												m.G0 = v11 + int32(16)
												return v197
											}
										}
									}
								}
							}
						} else {
							v197 = int32(2)
							m.G0 = v11 + int32(16)
							return v197
						}
					}
				}
			}
		} else {
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v18
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 884, 4)))
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 200, 8)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1316, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v11+int32(8), v23, v24+int64(1), int32(4))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if v29 != 0 {
					v197 = v18
					m.G0 = v11 + int32(16)
					return v197
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v36 = F__ma_rec_pos(m, v33, v11+int32(8))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 200, 8))) = v36
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 8))) = v41 - int64(1)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 8)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 840, 4))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 8))) = v46 - v48
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 836, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1320, 4)))
						v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l1, v52, v14, int32(4))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return int32(0)
						} else {
							if v55 == int32(0) {
								v197 = int32(0)
							} else {
								v197 = v18
							}
							m.G0 = v11 + int32(16)
							return v197
						}
					}
				}
			}
		}
	}
}
func F_ma_service_thread_control_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int64
	_ = v74
	var v78 int64
	_ = v78
	var v82 int64
	_ = v82
	var v86 int64
	_ = v86
	var v90 int64
	_ = v90
	var v94 int64
	_ = v94
	v4 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(0)
	v14 = m.G0
	v16 = v14 - int32(32)
	v17 = int32(16)
	v18 = v16 + v17
	v19 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v19
	v22 = v16 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v19
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 8))) = v31
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v17)), 0, 8))) = v35
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4))) = int32(0)
	v49 = m.G0
	v51 = v49 - int32(48)
	v52 = int32(8)
	v53 = v51 + v52
	v54 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = v54
	v56 = int32(16)
	v57 = v51 + v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v54
	v60 = int32(24)
	v61 = v51 + v60
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8))) = v54
	v64 = int32(32)
	v65 = v51 + v64
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8))) = v54
	v68 = int32(40)
	v69 = v51 + v68
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = v54
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8))) = v74
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v52)), 0, 8))) = v78
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v56)), 0, 8))) = v82
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v60)), 0, 8))) = v86
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v64)), 0, 8))) = v90
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v68)), 0, 8))) = v94
	return int32(0)
}

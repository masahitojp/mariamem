package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ma_bin_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v135 int32
	_ = v135
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))))
	if v19&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v135
L2:
	;
	v22 = F__ma_seq_search(m, l0, l1, l2, l3, l4, l5)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1380, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v32 = v26 + (v29 + v30)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 50, 2))))
	v37 = v26 + v36
	v38 = base.I32_div_u_s(v33-(v26+v29), v37)
	v40 = v38 - int32(1)
	if v40 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	v135 = v22
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v32 + (int32(base.Ui32(v113)>>(uint(int32(31))%32))+v107)*v37
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v107 == v40))
	v135 = v113
	goto L1
L8:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v104 = F_ha_key_cmp(m, v95, v32+v82*v37, v98, v99+v100, l2, v17+int32(8))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L5
	} else {
		goto L23
	}
L9:
	;
	v82 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v46 = v40
	v49 = int32(0)
	goto L12
L12:
	;
	v60 = int32(1)
	v61 = int32(base.Ui32(v46+v49) >> (uint(v60) % 32))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v73 = F_ha_key_cmp(m, v64, v32+v61*v37, v67, v68+v69, l2, v17+int32(8))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	if v78 == v61 {
		v107 = v78
		v113 = v73
		goto L7
	} else {
		goto L22
	}
L14:
	;
	v76 = base.B2i32(int32(0) <= v73)
	if int32(0) <= v73 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v77 = v49
	goto L17
L16:
	;
	v77 = v61 + v60
	goto L17
L17:
	;
	if int32(0) <= v73 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v78 = v61
	goto L20
L19:
	;
	v78 = v46
	goto L20
L20:
	;
	if v77 != v78 {
		v46 = v78
		v49 = v77
		goto L12
	} else {
		goto L21
	}
L21:
	;
	goto L13
L22:
	;
	v82 = v78
	goto L8
L23:
	;
	v107 = v82
	v113 = v104
	goto L7
}
func F__ma_calc_var_pack_key_length(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v241 int32
	_ = v241
	var v264 int32
	_ = v264
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v481 int32
	_ = v481
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v563 int32
	_ = v563
	var v577 int32
	_ = v577
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v736 int32
	_ = v736
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v788 int32
	_ = v788
	var v796 int32
	_ = v796
	var v806 int32
	_ = v806
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v855 int32
	_ = v855
	var v868 int32
	_ = v868
	v7 = int32(0)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v7
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 1))))
	if v33 != int32(4) {
		v51 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v52 = v29 + l1 + v31
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 2))))
	v57 = base.B2i32(base.Ui32(int32(126)) < base.Ui32(v55))
	if base.Ui32(int32(126)) < base.Ui32(v55) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 1))))
	if base.Ui32(int32(17)) < base.Ui32(v36) {
		v51 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(1)<<(uint(v36)%32)&int32(163842) == int32(0) {
		v51 = v7
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 1))))
	if v46&int32(64) != 0 {
		v51 = v7
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 52, 4)))
	v51 = v49
	goto L1
L6:
	;
	v58 = int32(32768)
	goto L8
L7:
	;
	v58 = int32(128)
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 44, 4))) = v58
	if base.Ui32(int32(126)) < base.Ui32(v55) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v62 = int32(2)
	goto L11
L10:
	;
	v62 = int32(1)
	goto L11
L11:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 14, 1))))
	if v63&int32(16) != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v101
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v104)), 0, 1))))
	if v108 != int32(255) {
		goto L28
	} else {
		goto L29
	}
L13:
	;
	v101 = int32(0)
	v102 = v86
	v103 = v87
	v104 = v82
	v105 = v67
	goto L12
L14:
	;
	v67 = v23 + int32(1)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v68 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v98 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))) = uint8(v98)
	v101 = l3
	v102 = v52
	v103 = l4
	v104 = v7
	v105 = v23
	goto L12
L17:
	;
	v71 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v71
	v78 = v52 + v62 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 32, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v78
	return v78
L18:
	;
	goto L19
L19:
	;
	v82 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))) = uint8(v82)
	v86 = v52 - v82
	v87 = int32(0)
	if l4 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v88 == int32(0) {
		goto L13
	} else {
		goto L23
	}
L21:
	;
	v93 = v87
	goto L22
L22:
	;
	if l3 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v93 = l4 + int32(1)
	goto L22
L24:
	;
	v97 = l3 + int32(1)
	goto L26
L25:
	;
	v97 = int32(0)
	goto L26
L26:
	;
	v101 = v97
	v102 = v86
	v103 = v93
	v104 = v82
	v105 = v67
	goto L12
L27:
	;
	v123 = v105 + v122
	v124 = v123 + v120
	if v103 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v120 = v108
	v121 = int32(-1)
	v122 = int32(1)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))))
	v120 = v113 | v114<<(uint(int32(8))%32)
	v121 = int32(-3)
	v122 = int32(3)
	goto L27
L31:
	;
	if v285 != v123 {
		goto L66
	} else {
		goto L67
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v123
	v285 = v123
	v291 = v120
	v292 = v124
	v296 = l5 + int32(20)
	v299 = v7
	v303 = v101
	goto L31
L33:
	;
	goto L34
L34:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	if v131 != int32(255) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v141 = v131
	v142 = int32(1)
	goto L37
L36:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2, 1))))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1, 1))))
	v141 = v135 | v136<<(uint(int32(8))%32)
	v142 = int32(3)
	goto L37
L37:
	;
	v143 = v142 + v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v143
	if base.Ui32(v120) <= base.Ui32(v141) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v147 = v124
	goto L40
L39:
	;
	v147 = v123 + v141
	goto L40
L40:
	;
	v151 = base.B2i32(v120 == v141) & base.B2i32(v120 != int32(0))
	if v151 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v152 = v124
	goto L43
L42:
	;
	v152 = v147
	goto L43
L43:
	;
	if v51 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v241
	v264 = v124 - v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v264
	if base.B2i32(v241 == v124)&v151 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L45:
	;
	v241 = v152
	goto L44
L46:
	;
	if base.Ui32(v152) <= base.Ui32(v123) {
		v241 = v123
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if base.Ui32(v152) <= base.Ui32(v123) {
		v241 = v123
		goto L44
	} else {
		goto L54
	}
L49:
	;
	v154 = v123
	v160 = v143
	goto L50
L50:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v176)), 0, 1))))
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v179)), 0, 1))))
	if v178 != v181 {
		v241 = v154
		goto L44
	} else {
		goto L52
	}
L51:
	;
	goto L45
L52:
	;
	v183 = int32(1)
	v186 = v154 + v183
	if v186 != v152 {
		v154 = v186
		v160 = v160 + v183
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v189 = v123
	v195 = v143
	goto L55
L55:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
	if v211 != v212 {
		v241 = v189
		goto L44
	} else {
		goto L57
	}
L56:
	;
	goto L45
L57:
	;
	v214 = int32(1)
	v217 = v189 + v214
	if v217 != v152 {
		v189 = v217
		v195 = v195 + v214
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v285 = v241
	v291 = v264
	v292 = v152
	v296 = l5 + int32(20)
	v299 = v141
	v303 = v143
	goto L31
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v58
	v275 = v102 + v62 + v121 - v120
	if l2 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v276
	goto L64
L63:
	;
	goto L64
L64:
	;
	v278 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4))) = v278
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 32, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v278
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v275
	return v275
L65:
	;
	v329 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 32, 4))) = v328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = l2
	if l2 == v329 {
		v806 = v328
		goto L74
	} else {
		goto L75
	}
L66:
	;
	v308 = v285 - v123
	v309 = v308 + v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v309
	if base.Ui32(int32(254)) < base.Ui32(v120-v308) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v291 + v104
	v327 = int32(0)
	v328 = v102 + v62 + v121
	goto L65
L69:
	;
	v319 = int32(3)
	goto L71
L70:
	;
	v319 = int32(1)
	goto L71
L71:
	;
	v327 = v309
	v328 = v102 + v62 + v121 - v308 + v319
	goto L65
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4))) = v855
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v855
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v855
	v868 = v328 + v855
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v868
	return v868
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4))) = v577
	v823 = v577 - v58
	v824 = v359 - v823
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4))) = v824
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v823 + v303
	v828 = v824 + v598
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v828
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v828
	if base.Ui32(int32(254)) < base.Ui32(v828) {
		goto L155
	} else {
		goto L156
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v806
	return v806
L75:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v337 = v335 & int32(128)
	if base.Ui32(int32(127)) <= base.Ui32(v55) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v354 = int32(0)
	if v353 != 0 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v352 = l2 + int32(2)
	v353 = v342 | v335<<(uint(int32(8))%32)&int32(32512)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v352 = l2 + int32(1)
	v353 = v335 & int32(127)
	goto L76
L80:
	;
	v357 = v104
	goto L82
L81:
	;
	v357 = v354
	goto L82
L82:
	;
	if v337 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v358 = v354
	goto L85
L84:
	;
	v358 = v357
	goto L85
L85:
	;
	v359 = v353 - v358
	if v359|v337 == int32(0) {
		v806 = v328
		goto L74
	} else {
		goto L86
	}
L86:
	;
	if v337 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v637 = v123 + v628
	if base.Ui32(v617+v628) < base.Ui32(v120) {
		goto L128
	} else {
		goto L129
	}
L88:
	;
	v615 = v352
	v617 = v359
	v624 = int32(0)
	v628 = v354
	goto L87
L89:
	;
	goto L90
L90:
	;
	if v103 != 0 {
		v511 = v327
		v514 = v299
		goto L93
	} else {
		goto L94
	}
L91:
	;
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	if v588 != int32(255) {
		goto L121
	} else {
		goto L122
	}
L92:
	;
	v563 = int32(0)
	if v359 == v563 {
		v855 = v378
		goto L72
	} else {
		goto L120
	}
L93:
	;
	if v359 != 0 {
		v577 = v511
		goto L91
	} else {
		goto L115
	}
L94:
	;
	if v101 == int32(0) {
		v511 = v327
		v514 = v299
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v368 != int32(255) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v378 = v368
	v379 = int32(1)
	goto L98
L97:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 1))))
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1, 1))))
	v378 = v372 | v373<<(uint(int32(8))%32)
	v379 = int32(3)
	goto L98
L98:
	;
	v380 = v379 + v101
	if v51 != 0 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	if v123 == v481 {
		goto L92
	} else {
		goto L114
	}
L100:
	;
	v481 = v292
	goto L99
L101:
	;
	if base.Ui32(v292) <= base.Ui32(v123) {
		goto L92
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	if base.Ui32(v292) <= base.Ui32(v123) {
		goto L92
	} else {
		goto L109
	}
L104:
	;
	v386 = v380
	v390 = v123
	v393 = v105 + v122 - v292
	goto L105
L105:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v406)), 0, 1))))
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))))
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v409)), 0, 1))))
	if v408 != v411 {
		v481 = v390
		goto L99
	} else {
		goto L107
	}
L106:
	;
	goto L100
L107:
	;
	v413 = int32(1)
	v418 = v393 + v413
	if v418 != 0 {
		v386 = v386 + v413
		v390 = v390 + v413
		v393 = v418
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v424 = v380
	v428 = v123
	v431 = v105 + v122 - v292
	goto L110
L110:
	;
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))))
	if v444 != v445 {
		v481 = v428
		goto L99
	} else {
		goto L112
	}
L111:
	;
	goto L100
L112:
	;
	v447 = int32(1)
	v452 = v431 + v447
	if v452 != 0 {
		v424 = v424 + v447
		v428 = v428 + v447
		v431 = v452
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v511 = v58 - v123 + v481
	v514 = v378
	goto L93
L115:
	;
	if v511 == int32(0) {
		v855 = v514
		goto L72
	} else {
		goto L116
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4))) = v511
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v511
	v526 = v511 - v58
	v527 = v514 - v526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4))) = v527
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v527
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v526 + v303
	if base.Ui32(int32(254)) < base.Ui32(v527) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v536 = int32(3)
	goto L119
L118:
	;
	v536 = int32(1)
	goto L119
L119:
	;
	v538 = v536 + v527 + v328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v538
	return v538
L120:
	;
	v577 = v563
	goto L91
L121:
	;
	v598 = v588
	v599 = int32(1)
	goto L123
L122:
	;
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 2, 1))))
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1, 1))))
	v598 = v592 | v593<<(uint(int32(8))%32)
	v599 = int32(3)
	goto L123
L123:
	;
	if v577 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4))) = v359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4))) = int32(0)
	v605 = v598 + v359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v605
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v605
	v609 = v328 + v359 - v599
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v609
	return v609
L125:
	;
	goto L126
L126:
	;
	if base.Ui32(v577) < base.Ui32(v359+v58) {
		goto L73
	} else {
		goto L127
	}
L127:
	;
	v615 = v352 + v599
	v617 = v598
	v624 = v599
	v628 = v359
	goto L87
L128:
	;
	v641 = v637 + v617
	goto L130
L129:
	;
	v641 = v124
	goto L130
L130:
	;
	if v51 != 0 {
		goto L135
	} else {
		goto L136
	}
L131:
	;
	v779 = v736 - v637
	v780 = v779 + v628
	v782 = v328 - (v779 + v624)
	if v779 != v617 {
		goto L149
	} else {
		goto L150
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v328
	return v328
L133:
	;
	if v637 != v736 {
		goto L131
	} else {
		goto L148
	}
L134:
	;
	v736 = v641
	goto L133
L135:
	;
	if base.Ui32(v641) <= base.Ui32(v637) {
		goto L132
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	if base.Ui32(v641) <= base.Ui32(v637) {
		goto L132
	} else {
		goto L143
	}
L138:
	;
	v643 = v615
	v649 = v637
	goto L139
L139:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 1))))
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v665)), 0, 1))))
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 1))))
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v668)), 0, 1))))
	if v667 != v670 {
		v736 = v649
		goto L133
	} else {
		goto L141
	}
L140:
	;
	goto L134
L141:
	;
	v672 = int32(1)
	v675 = v649 + v672
	if base.Ui32(v675) < base.Ui32(v641) {
		v643 = v643 + v672
		v649 = v675
		goto L139
	} else {
		goto L142
	}
L142:
	;
	goto L140
L143:
	;
	v678 = v615
	v684 = v637
	goto L144
L144:
	;
	v700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 1))))
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 1))))
	if v700 != v701 {
		v736 = v684
		goto L133
	} else {
		goto L146
	}
L145:
	;
	goto L134
L146:
	;
	v703 = int32(1)
	v706 = v684 + v703
	if base.Ui32(v706) < base.Ui32(v641) {
		v678 = v678 + v703
		v684 = v706
		goto L144
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	goto L132
L149:
	;
	v788 = v617 - v779
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v788
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v780 | v58
	if base.Ui32(int32(254)) < base.Ui32(v788) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	if v120 != v780 {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v782
	return v782
L152:
	;
	v796 = int32(3)
	goto L154
L153:
	;
	v796 = int32(1)
	goto L154
L154:
	;
	v806 = v796 + v782
	goto L74
L155:
	;
	v837 = int32(3)
	goto L157
L156:
	;
	v837 = int32(1)
	goto L157
L157:
	;
	v838 = v824 + v328 - v599 + v837
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 52, 4))) = v838
	return v838
}
func F__ma_flush_table_files_before_swap(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(1)
	v13 = F__ma_flush_table_files(m, l1, int32(3), v9, v9)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 == int32(0) {
			v29 = int32(0)
			m.G0 = v7 + int32(16)
			return v29
		} else {
			v20 = m.G1
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(368))), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v24
			F__ma_check_print_error(m, l0, int32(8467976), v7)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = v9
				m.G0 = v7 + int32(16)
				return v29
			}
		}
	}
}
func F__ma_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	v12 = l2 * int32(116)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1120, 4)))
	v15 = v12 + v14
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 2))))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	F_maria_ft_parse_init(m, l0, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1120, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v12)), 80, 4)))
	v29 = int32(0)
	v30 = v17
	v34 = int32(0)
	v36 = v16
	goto L6
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v122 = v36 - int32(1)
	if v122 != 0 {
		v29 = v117
		v30 = v118
		v34 = v119
		v36 = v122
		goto L6
	} else {
		goto L36
	}
L9:
	;
	v39 = v30 - int32(24)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(3))), 0, 1))))
	if v42 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v103 = v29
	v105 = v34
	v107 = int32(0)
	goto L11
L11:
	;
	if v103 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(20))), 0, 4)))
	v57 = l3 + v56
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(10))), 0, 2))))
	if v60&int32(8) != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(16))), 0, 4)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v47)), 0, 1))))
	if v49&v42 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v117 = int32(0)
	v118 = v39
	v119 = v34
	goto L8
L15:
	;
	v103 = v99
	v105 = v101
	v107 = v39
	goto L11
L16:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(2))), 0, 1))))
	if v65 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if v60&int32(32) != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v99 = v57 + v65
	v101 = v68
	goto L15
L20:
	;
	goto L21
L21:
	;
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v99 = v57 + v65
	v101 = v70
	goto L15
L22:
	;
	v75 = v30 - int32(2)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	switch v76 - int32(1) {
	case 0:
		goto L30
	case 1:
		goto L29
	case 2:
		goto L28
	case 3:
		goto L27
	default:
		v90 = int32(0)
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(8))), 0, 2))))
	v99 = v57
	v101 = v98
	goto L15
L25:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v93)), 0, 4)))
	v99 = v95
	v101 = v92
	goto L15
L26:
	;
	v92 = v90
	goto L25
L27:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v90 = v89
	goto L26
L28:
	;
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(2))), 0, 1))))
	v92 = v82 | v85<<(uint(int32(16))%32)
	goto L25
L29:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v92 = v81
	goto L25
L30:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v92 = v80
	goto L25
L31:
	;
	v117 = int32(0)
	v118 = v107
	v119 = v105
	goto L8
L32:
	;
	goto L33
L33:
	;
	v111 = F_maria_ft_parse(m, l0, v103, v105, v26, l4, l5)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	if v111 == int32(0) {
		v117 = v103
		v118 = v107
		v119 = v105
		goto L8
	} else {
		goto L35
	}
L35:
	;
	return int32(1)
L36:
	;
	goto L7
}
func F__ma_initialize_data_file(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 4)))
	if v4 == int32(3) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4))) = l1
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4))) = v8
		v10 = F__ma_bitmap_create_first(m, l0)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = v10
			return v14
		}
	} else {
		v14 = int32(0)
		return v14
	}
}
func F__ma_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v323 int32
	_ = v323
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v526 int64
	_ = v526
	var v527 int64
	_ = v527
	var v536 int64
	_ = v536
	var v544 int64
	_ = v544
	var v550 int64
	_ = v550
	var v558 int64
	_ = v558
	var v559 int64
	_ = v559
	var v569 int64
	_ = v569
	var v580 int64
	_ = v580
	var v594 int64
	_ = v594
	var v595 int64
	_ = v595
	var v600 int32
	_ = v600
	var v606 int32
	_ = v606
	var v615 int64
	_ = v615
	var v616 int64
	_ = v616
	var v617 int64
	_ = v617
	var v621 int64
	_ = v621
	var v625 int64
	_ = v625
	var v631 int64
	_ = v631
	var v632 int64
	_ = v632
	var v633 int64
	_ = v633
	var v637 int64
	_ = v637
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v656 int64
	_ = v656
	var v659 int64
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v670 int64
	_ = v670
	var v671 int64
	_ = v671
	var v680 int64
	_ = v680
	var v688 int64
	_ = v688
	var v694 int64
	_ = v694
	var v702 int64
	_ = v702
	var v703 int64
	_ = v703
	var v713 int64
	_ = v713
	var v724 int64
	_ = v724
	var v738 int64
	_ = v738
	var v739 int64
	_ = v739
	var v744 int32
	_ = v744
	var v750 int32
	_ = v750
	var v759 int64
	_ = v759
	var v760 int64
	_ = v760
	var v761 int64
	_ = v761
	var v765 int64
	_ = v765
	var v769 int64
	_ = v769
	var v775 int64
	_ = v775
	var v776 int64
	_ = v776
	var v777 int64
	_ = v777
	var v781 int64
	_ = v781
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v800 int64
	_ = v800
	var v803 int64
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int64
	_ = v809
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v941 int64
	_ = v941
	var v942 int64
	_ = v942
	var v943 int64
	_ = v943
	var v946 int64
	_ = v946
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v978 int32
	_ = v978
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1011 int32
	_ = v1011
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1042 int32
	_ = v1042
	var v1049 int32
	_ = v1049
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1061, v1061__h uint64
	_, _ = v1061, v1061__h
	var v1064 int32
	_ = v1064
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1076 int32
	_ = v1076
	var v1082 int32
	_ = v1082
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1106 int32
	_ = v1106
	var v1111 int32
	_ = v1111
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1148 int32
	_ = v1148
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1178 int32
	_ = v1178
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1228 int32
	_ = v1228
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1234 int32
	_ = v1234
	var v1236 int64
	_ = v1236
	var v1237 int64
	_ = v1237
	var v1238 int64
	_ = v1238
	var v1241 int64
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1250 int32
	_ = v1250
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1282 int32
	_ = v1282
	var v1284 int32
	_ = v1284
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1321 int32
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1332 int32
	_ = v1332
	var v1334 int32
	_ = v1334
	var v1339 int32
	_ = v1339
	var v1344 int32
	_ = v1344
	var v1349 int32
	_ = v1349
	var v1351 int32
	_ = v1351
	var v1355 int32
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1381 int32
	_ = v1381
	var v1394 int32
	_ = v1394
	var v1401 int32
	_ = v1401
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1413, v1413__h uint64
	_, _ = v1413, v1413__h
	var v1416 int32
	_ = v1416
	var v1421 int32
	_ = v1421
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1428 int32
	_ = v1428
	var v1434 int32
	_ = v1434
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1458 int32
	_ = v1458
	var v1463 int32
	_ = v1463
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1475 int32
	_ = v1475
	var v1479 int32
	_ = v1479
	var v1481 int32
	_ = v1481
	var v1485 int32
	_ = v1485
	var v1487 int32
	_ = v1487
	var v1491 int32
	_ = v1491
	var v1493 int32
	_ = v1493
	var v1495 int32
	_ = v1495
	var v1500 int32
	_ = v1500
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1527 int32
	_ = v1527
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1540 int64
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1545 int32
	_ = v1545
	var v1548 int32
	_ = v1548
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1556 int32
	_ = v1556
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1561 int64
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1563 int32
	_ = v1563
	var v1564 int64
	_ = v1564
	var v1565 int64
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1577 int32
	_ = v1577
	var v1579 int32
	_ = v1579
	var v1580 int32
	_ = v1580
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1587 int64
	_ = v1587
	var v1589 int32
	_ = v1589
	var v1590 int32
	_ = v1590
	var v1593 int32
	_ = v1593
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1611 int32
	_ = v1611
	var v1613 int32
	_ = v1613
	var v1617 int64
	_ = v1617
	var v1620 int32
	_ = v1620
	var v1623 int32
	_ = v1623
	var v1625 int32
	_ = v1625
	var v1626 int32
	_ = v1626
	var v1627 int32
	_ = v1627
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1635 int32
	_ = v1635
	var v1636 int32
	_ = v1636
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1645 int32
	_ = v1645
	var v1649 int32
	_ = v1649
	var v1651 int32
	_ = v1651
	var v1658 int32
	_ = v1658
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1672 int32
	_ = v1672
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1701 int32
	_ = v1701
	var v1702 int32
	_ = v1702
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1723 int32
	_ = v1723
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1759 int32
	_ = v1759
	var v1761 int32
	_ = v1761
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1787 int32
	_ = v1787
	var v1795 int32
	_ = v1795
	var v1812 int32
	_ = v1812
	var v1820 int32
	_ = v1820
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1847 int32
	_ = v1847
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1852 int32
	_ = v1852
	v9 = int32(0)
	v32 = m.G0
	v34 = v32 + int32(-64)
	m.G0 = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v40 = v38 + v39
	v41 = base.B2i32(l3 != v40)
	if l3 != v40 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v34 - int32(-64)
	return v1852
L2:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 100, 4)))
	m.T0[v221].(func(*base.Module, int32, int32, int32))(m, v52, l3, v32+int32(-60))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L9
	} else {
		goto L47
	}
L3:
	;
	v42 = l3
	goto L5
L4:
	;
	v42 = v9
	goto L5
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1380, 4)))
	if l3 != v36+(v38+v45) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v49 = l4
	goto L8
L7:
	;
	v49 = int32(0)
	goto L8
L8:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 96, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, v36, v42, v49, v49, v32+int32(-60))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if int32(0) < v54 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 54, 2))))
	if base.Ui32(v60<<(uint(int32(1))%32)+int32(21)) <= base.Ui32(v54) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v200 = int32(0) - v54
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 54, 2))))
	if base.Ui32(v201<<(uint(int32(1))%32)+int32(21)) <= base.Ui32(v200) {
		goto L42
	} else {
		goto L43
	}
L14:
	;
	F__ma_set_fatal_error(m, l0, int32(126))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v70 = v40 + v54
	v71 = v40 - l3
	if v71 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v1852 = int32(-1)
	goto L1
L18:
	;
	goto L2
L19:
	;
	goto L18
L20:
	;
	if base.Ui32(v71) < base.Ui32(int32(16)) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v124 = v118 & int32(3)
	if v124 != 0 {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	v113 = v70
	v114 = v40
	v118 = v71
	goto L21
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v70-v40) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v113 = v70
	v114 = v40
	v118 = v71
	goto L21
L26:
	;
	goto L27
L27:
	;
	v84 = int32(16)
	v91 = v71 & int32(-16)
	v97 = v40 - v84
	v98 = v70 - v84
	v101 = v91
	goto L28
L28:
	;
	v102 = int32(0)
	base.Simd_p_fx0(m, v97, v98)
	v106 = int32(16)
	v111 = v101 - v106
	if v111 != 0 {
		v97 = v97 - v106
		v98 = v98 - v106
		v101 = v111
		goto L28
	} else {
		goto L30
	}
L29:
	;
	if v71 == v91 {
		goto L19
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	v113 = v70 - v91
	v114 = v40 - v91
	v118 = v71 & int32(15)
	goto L21
L32:
	;
	v127 = v113
	v128 = v114
	v130 = v124
	goto L35
L33:
	;
	v143 = v113
	v144 = v114
	v148 = v118
	goto L34
L34:
	;
	if base.Ui32(v118-int32(1)) < base.Ui32(int32(3)) {
		goto L19
	} else {
		goto L38
	}
L35:
	;
	v135 = int32(1)
	v136 = v127 - v135
	v138 = v128 - v135
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v139)
	v142 = v130 - v135
	if v142 != 0 {
		v127 = v136
		v128 = v138
		v130 = v142
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v143 = v136
	v144 = v138
	v148 = v118 & int32(-4)
	goto L34
L37:
	;
	goto L36
L38:
	;
	v153 = int32(4)
	v160 = v143 - v153
	v161 = v144 - v153
	v162 = v148
	goto L39
L39:
	;
	v165 = int32(3)
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v165)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v165)), 0, 1))) = uint8(v169)
	v171 = int32(2)
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v171)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v171)), 0, 1))) = uint8(v175)
	v177 = int32(1)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v177)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v177)), 0, 1))) = uint8(v181)
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v183)
	v185 = int32(4)
	v190 = v162 - v185
	if v190 != 0 {
		v160 = v160 - v185
		v161 = v161 - v185
		v162 = v190
		goto L39
	} else {
		goto L41
	}
L40:
	;
	goto L19
L41:
	;
	goto L40
L42:
	;
	F__ma_set_fatal_error(m, l0, int32(126))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L9
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v212 = v40 - l3 + v54
	if v212 == int32(0) {
		goto L2
	} else {
		goto L46
	}
L45:
	;
	v1852 = int32(-1)
	goto L1
L46:
	;
	base.MemoryCopy(m, l3, l3+v200, v212)
	goto L2
L47:
	;
	v224 = v54 + v39
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 18, 1))))
	if v225&int32(24) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v230 = v228 | int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4))) = v230
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v233-int32(3))), 0, 1))) = uint8(v230)
	goto L50
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v224
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v241-int32(1))), 0, 1))) = uint8(v224)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1380, 4)))
	v252 = int32(base.Ui32(v224) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v247-int32(2))), 0, 1))) = uint8(v252)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1468, 4)))
	if base.Ui32(v224) <= base.Ui32(v254) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	if base.Ui32(int32(31)) < base.Ui32(v254-v224) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	if v36 != 0 {
		goto L83
	} else {
		goto L84
	}
L54:
	;
	v1852 = int32(0)
	goto L1
L55:
	;
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1543, 1))))
	if v411 == int32(0) {
		goto L54
	} else {
		goto L77
	}
L56:
	;
	if l3 != v40 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 44, 1))))
	if v259 != int32(4) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 888, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1372, 4)))
	if base.Ui32(v263) < base.Ui32(v262) {
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1356, 1))))
	if v265&int32(5) == int32(0) {
		goto L55
	} else {
		goto L60
	}
L60:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1380, 4)))
	v271 = v270 + v36
	v272 = v38 + v271
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
	if v275 != int32(255) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v285 = v275
	v286 = int32(1)
	goto L63
L62:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 2, 1))))
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 1, 1))))
	v285 = v279 | v280<<(uint(int32(8))%32)
	v286 = int32(3)
	goto L63
L63:
	;
	if v285 != v273 {
		goto L54
	} else {
		goto L64
	}
L64:
	;
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1054, 2))))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 72, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 108, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 8, 4)))
	v296 = m.T0[v295].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v290, v274+v286, v273, v272+int32(1), v273)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L9
	} else {
		goto L65
	}
L65:
	;
	if v296 != 0 {
		goto L54
	} else {
		goto L66
	}
L66:
	;
	v300 = F_my_malloc(m, int32(28), int32(16))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L9
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v300
	v303 = int32(0)
	v308 = F_init_dynamic_array2(m, v303, v300, v288, v303, int32(300), int32(50), v303)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L9
	} else {
		goto L68
	}
L68:
	;
	if v36 != 0 {
		goto L54
	} else {
		goto L69
	}
L69:
	;
	v310 = v273 + v288
	if base.Ui32(v310+v271+int32(3)) < base.Ui32(v224) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v323 = v288 + v271 + v38 + int32(3)
	goto L73
L71:
	;
	goto L72
L72:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1380, 4)))
	v393 = int32(2)
	v394 = v310 + v391 + v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v394
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+v397-int32(1))), 0, 1))) = uint8(v394)
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1380, 4)))
	v408 = int32(base.Ui32(v394) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+v403-v393)), 0, 1))) = uint8(v408)
	v1852 = int32(0)
	goto L1
L73:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v355 = F_insert_dynamic(m, v353, v323+v273)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L9
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	v357 = v323 + (v288 + int32(2))
	if base.Ui32(v357+v273) < base.Ui32(v38+v224) {
		v323 = v357
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4)))
	v416 = F__ma_log_add(m, l2, l3, v415, v54)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L9
	} else {
		goto L78
	}
L78:
	;
	if v416 != 0 {
		v1852 = int32(-1)
		goto L1
	} else {
		goto L79
	}
L79:
	;
	goto L54
L80:
	;
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1844)), 1468, 4)))
	if base.Ui32(v39) < base.Ui32(v1845) {
		goto L332
	} else {
		goto L333
	}
L81:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1114, 1))))
	if v437 != 0 {
		v1844 = v436
		goto L80
	} else {
		goto L89
	}
L82:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1844 = v435
	goto L80
L83:
	;
	v427 = int32(0)
	goto L85
L84:
	;
	v427 = l7
	goto L85
L85:
	;
	if v427 != 0 {
		goto L82
	} else {
		goto L86
	}
L86:
	;
	if l5 == int32(0) {
		goto L82
	} else {
		goto L87
	}
L87:
	;
	v430 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 42, 2))))
	if v430&int32(40) == int32(0) {
		goto L81
	} else {
		goto L88
	}
L88:
	;
	goto L82
L89:
	;
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 992, 1))))
	if v438 != 0 {
		v1844 = v436
		goto L80
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = l3
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4)))
	v445 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v441<<(uint(int32(4))%32))), 12, 1))) = uint8(v445)
	v448 = v32 + int32(-60)
	v449 = m.G0
	v451 = v449 - int32(240)
	m.G0 = v451
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 104, 4))) = v451 + int32(108)
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v461 = v451 + int32(124) - v460
	v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 2))))
	if base.Ui32(v461) <= base.Ui32(v462+int32(32768)) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	m.G0 = v451 + int32(240)
	v1852 = v1820
	goto L1
L92:
	;
	v486 = l2 + int32(8)
	v488 = l2 + int32(24)
	v490 = v451 - int32(-64)
	v492 = v451 + int32(80)
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 888, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v496 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 50, 2))))
	v497 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 1))) = uint8(v497)
	v499 = v494 + v496
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	if l6 == v493+v500 {
		goto L101
	} else {
		goto L102
	}
L93:
	;
	v480 = F_my_malloc(m, v462, int32(65552))
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L9
	} else {
		goto L96
	}
L94:
	;
	if base.B2i32(base.Ui32(v461) <= base.Ui32(v462|int32(65536)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v462)) != 0 {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v476 = v451 - (v462+int32(15))&int32(131056)
	m.G0 = v476
	v483 = v476
	v484 = int32(1)
	goto L92
L96:
	;
	if v480 != 0 {
		v483 = v480
		v484 = v9
		goto L92
	} else {
		goto L97
	}
L97:
	;
	v1820 = int32(-1)
	goto L91
L98:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 72, 8))) = v809
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v818 = F__ma_fetch_keypage(m, v451+int32(56), l0, v52, v809, int32(4), v817)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L9
	} else {
		goto L125
	}
L99:
	;
	v660 = int32(1)
	v663 = l6 - v499
	v665 = v663 - v510
	switch v510 - v660 {
	case 0:
		goto L116
	case 1:
		goto L117
	case 2:
		goto L118
	case 3:
		goto L119
	case 4:
		goto L120
	case 5:
		goto L121
	case 6:
		goto L122
	default:
		v800 = int64(-1)
		goto L115
	}
L100:
	;
	v521 = v499 + l6 - v515
	switch v515 - int32(1) {
	case 0:
		goto L107
	case 1:
		goto L108
	case 2:
		goto L109
	case 3:
		goto L110
	case 4:
		goto L111
	case 5:
		goto L112
	case 6:
		goto L113
	default:
		v656 = int64(-1)
		goto L106
	}
L101:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 888, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	if l6 != v510+(v500+v511) {
		goto L99
	} else {
		goto L104
	}
L102:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))))
	if v504&int32(1) == int32(0) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 888, 4)))
	v515 = v509
	goto L100
L104:
	;
	v515 = v510
	goto L100
L105:
	;
	v804 = v488
	v805 = v486
	v806 = v490
	v807 = v492
	v808 = l6
	v809 = v659
	v810 = v451 + int32(56)
	v811 = l2
	v812 = int32(0)
	goto L98
L106:
	;
	v659 = v656
	goto L105
L107:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))))
	v656 = base.I64_extend_i32_u(v652 * v653)
	goto L106
L108:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 1, 1))))
	v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))))
	v659 = base.I64_extend_i32_u(v643 * (v644 | v645<<(uint(int32(8))%32)))
	goto L105
L109:
	;
	v631 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v632 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 2, 1))))
	v633 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 1, 1))))
	v637 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))))
	v659 = v631 * (v632 | v633<<(uint(int64(8))%64) | v637<<(uint(int64(16))%64))
	goto L105
L110:
	;
	v615 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v616 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 3, 1))))
	v617 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 2, 1))))
	v621 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 1, 1))))
	v625 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))))
	v659 = v615 * (v616 | v617<<(uint(int64(8))%64) | v621<<(uint(int64(16))%64) | v625<<(uint(int64(24))%64))
	goto L105
L111:
	;
	v594 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v595 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521+int32(1))), 0, 4)))
	v606 = int32(8)
	v659 = v594 * (v595<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v600^base.I32_rotr(v600, int32(16)))&int32(-16711936))>>(uint(v606)%32))^base.I32_rotr(v600, v606)))
	goto L105
L112:
	;
	v558 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v559 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4))))
	v569 = int64(8)
	v580 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521+int32(4))), 0, 2))))
	v659 = v558 * (v559<<(uint(int64(40))%64)&int64(280375465082880) | v559<<(uint(int64(24))%64)&int64(1095216660480) | (v559<<(uint(v569)%64)&int64(4278190080) | int64(base.Ui64(v559)>>(uint(v569)%64))&int64(16711680) | (v580<<(uint(v569)%64)&int64(65280) | int64(base.Ui64(v580<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L105
L113:
	;
	v526 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v527 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4))))
	v536 = int64(16)
	v544 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 4, 2))))
	v550 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 6, 1))))
	v659 = v526 * (v527<<(uint(int64(48))%64)&int64(71776119061217280) | (v527<<(uint(int64(32))%64)&int64(280375465082880) | v527<<(uint(v536)%64)&int64(1095216660480)) | (v527&int64(4278190080) | v544<<(uint(v536)%64)&int64(16711680) | (v550 | v544&int64(65280))))
	goto L105
L114:
	;
	v804 = v492
	v805 = v490
	v806 = v486
	v807 = v488
	v808 = v663
	v809 = v803
	v810 = l2
	v811 = v451 + int32(56)
	v812 = v660
	goto L98
L115:
	;
	v803 = v800
	goto L114
L116:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 1))))
	v800 = base.I64_extend_i32_u(v796 * v797)
	goto L115
L117:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 1, 1))))
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 1))))
	v803 = base.I64_extend_i32_u(v787 * (v788 | v789<<(uint(int32(8))%32)))
	goto L114
L118:
	;
	v775 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v776 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 2, 1))))
	v777 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 1, 1))))
	v781 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 1))))
	v803 = v775 * (v776 | v777<<(uint(int64(8))%64) | v781<<(uint(int64(16))%64))
	goto L114
L119:
	;
	v759 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v760 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 3, 1))))
	v761 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 2, 1))))
	v765 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 1, 1))))
	v769 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 1))))
	v803 = v759 * (v760 | v761<<(uint(int64(8))%64) | v765<<(uint(int64(16))%64) | v769<<(uint(int64(24))%64))
	goto L114
L120:
	;
	v738 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v739 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 1))))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665+int32(1))), 0, 4)))
	v750 = int32(8)
	v803 = v738 * (v739<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v744^base.I32_rotr(v744, int32(16)))&int32(-16711936))>>(uint(v750)%32))^base.I32_rotr(v744, v750)))
	goto L114
L121:
	;
	v702 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v703 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4))))
	v713 = int64(8)
	v724 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665+int32(4))), 0, 2))))
	v803 = v702 * (v703<<(uint(int64(40))%64)&int64(280375465082880) | v703<<(uint(int64(24))%64)&int64(1095216660480) | (v703<<(uint(v713)%64)&int64(4278190080) | int64(base.Ui64(v703)>>(uint(v713)%64))&int64(16711680) | (v724<<(uint(v713)%64)&int64(65280) | int64(base.Ui64(v724<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L114
L122:
	;
	v670 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v671 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4))))
	v680 = int64(16)
	v688 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 4, 2))))
	v694 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 6, 1))))
	v803 = v670 * (v671<<(uint(int64(48))%64)&int64(71776119061217280) | (v671<<(uint(int64(32))%64)&int64(280375465082880) | v671<<(uint(v680)%64)&int64(1095216660480)) | (v671&int64(4278190080) | v688<<(uint(v680)%64)&int64(16711680) | (v694 | v688&int64(65280))))
	goto L114
L123:
	;
	F_my_free(m, v483)
	mBase = m.M
	v1812 = m.ExcPending
	if v1812 != 0 {
		goto L9
	} else {
		goto L331
	}
L124:
	;
	v1787 = int32(-1)
	if v484 != 0 {
		v1820 = v1787
		goto L91
	} else {
		goto L330
	}
L125:
	;
	if v818 != 0 {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 96, 4)))
	v825 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820+v821<<(uint(int32(4))%32))), 12, 1))) = uint8(v825)
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 4)))
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4)))
	v829 = v827 + v828
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v831 = v830 + v495
	v835 = v496 + v495
	v836 = base.I32_div_u_s(v829-v831<<(uint(v825)%32), v835)
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1468, 4)))
	if v812 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v838 = v828
	goto L129
L128:
	;
	v838 = v827
	goto L129
L129:
	;
	if base.Ui32(v838+v835) <= base.Ui32(v837) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v841 = int32(1)
	v844 = int32(base.Ui32(v836)>>(uint(v841)%32))*v835 + v831
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4))) = v844
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846+v847-v841)), 0, 1))) = uint8(v844)
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v855 = int32(2)
	v857 = int32(8)
	v858 = int32(base.Ui32(v844) >> (uint(v857) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852+v853-v855)), 0, 1))) = uint8(v858)
	v865 = int32(base.Ui32(v836+v841)>>(uint(v841)%32))*v835 + v831
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 4))) = v865
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867+v868-v841)), 0, 1))) = uint8(v865)
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v879 = int32(base.Ui32(v865) >> (uint(v857) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+v874-v855)), 0, 1))) = uint8(v879)
	if base.Ui32(v828) < base.Ui32(v844) {
		goto L134
	} else {
		goto L135
	}
L131:
	;
	goto L132
L132:
	;
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 920, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4))) = l0
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v1282 = base.I32_div_u_s(v836+int32(1), int32(3))
	v1284 = v1282*v835 + v831
	if v836 == int32(5) {
		goto L223
	} else {
		goto L224
	}
L133:
	;
	v1224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1543, 1))))
	if v1224 != 0 {
		goto L213
	} else {
		goto L214
	}
L134:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	v883 = v882 + v828
	v884 = int32(0)
	v885 = base.B2i32(v496 == v884)
	if v885 == v884 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	goto L136
L136:
	;
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1026 = v1025 + v865
	v1027 = v1025 + v827
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v1029 = v827 - v1028
	if v1029 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L137:
	;
	base.MemoryCopy(m, v883, v808, v496)
	goto L139
L138:
	;
	goto L139
L139:
	;
	v889 = v844 - v828
	v890 = v889 - v496
	if v890 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	base.MemoryCopy(m, v883+v496, v892+v893, v890)
	goto L142
L141:
	;
	goto L142
L142:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v898 = v896 + v897
	if v885 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	base.MemoryCopy(m, v808, v898+v890, v496)
	goto L145
L144:
	;
	goto L145
L145:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v904 = v865 - v903
	if v904 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	base.MemoryCopy(m, v905+v903, v898+v889, v904)
	goto L148
L147:
	;
	goto L148
L148:
	;
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1543, 1))))
	if v909 == int32(0) {
		goto L133
	} else {
		goto L149
	}
L149:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 12, 4)))
	if v812 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 52, 4)))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 48, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v922 = F__ma_log_split(m, l2, v828-v915, v844, v912, v917, v915, int32(6), v919+v828, v889, v889+v496)
	mBase = m.M
	v923 = m.ExcPending
	if v923 != 0 {
		goto L9
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 48, 4)))
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 52, 4)))
	v933 = m.G0
	v935 = v933 - int32(96)
	m.G0 = v935
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 4)))
	v939 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 55, 1))) = uint8(v939)
	v941 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v942 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 1464, 4))))
	v943 = base.I64_div_u_s(v941, v942)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 50, 4))) = uint32(v943)
	v946 = int64(base.Ui64(v943) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 54, 1))) = uint8(v946)
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 1380, 4)))
	v953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948+v949-int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 56, 1))) = uint8(v953)
	v955 = v912 - v948
	v956 = v827 - v930 - v865
	v957 = v956 + v932
	if base.Ui32(v955) < base.Ui32(v949+v957) {
		goto L158
	} else {
		goto L159
	}
L153:
	;
	if v922 != 0 {
		goto L124
	} else {
		goto L154
	}
L154:
	;
	v928 = F__ma_log_prefix(m, v451+int32(56), int32(0), v865-v827)
	mBase = m.M
	v929 = m.ExcPending
	if v929 != 0 {
		goto L9
	} else {
		goto L155
	}
L155:
	;
	if v928 != 0 {
		goto L124
	} else {
		goto L156
	}
L156:
	;
	goto L133
L157:
	;
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = v999
	v1002 = v935 + int32(48)
	v1003 = v997 - v1002
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 20, 4))) = v1003
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 16, 4))) = v1002
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 4, 4)))
	v1016 = F_translog_write_record(m, v935+int32(88), int32(12), v1011, v937, v995+v1003, v998, v935, v1002, int32(0))
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L9
	} else {
		goto L164
	}
L158:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 58, 2))) = uint16(v956)
	v961 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 57, 1))) = uint8(v961)
	v995 = int32(0)
	v997 = v935 + int32(48) | int32(12)
	v998 = int32(3)
	goto L157
L159:
	;
	goto L160
L160:
	;
	v969 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 60, 1))) = uint8(v969)
	v971 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 57, 1))) = uint8(v971)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 58, 2))) = uint16(v957)
	v974 = v955 - v957
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 61, 2))) = uint16(v974)
	if v932 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 64, 2))) = uint16(v932)
	v978 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 63, 1))) = uint8(v978)
	v986 = v935 + int32(66)
	goto L163
L162:
	;
	v986 = v935 + int32(48) | int32(15)
	goto L163
L163:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 1, 2))) = uint16(v930)
	v988 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 1))) = uint8(v988)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 28, 4))) = v930
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 24, 4))) = v912 - v957
	v995 = v930
	v997 = v986 + v988
	v998 = int32(4)
	goto L157
L164:
	;
	m.G0 = v935 + int32(96)
	if v1016 != 0 {
		goto L124
	} else {
		goto L165
	}
L165:
	;
	v1023 = F__ma_log_suffix(m, v451+int32(56), v828, v844)
	mBase = m.M
	v1024 = m.ExcPending
	if v1024 != 0 {
		goto L9
	} else {
		goto L166
	}
L166:
	;
	if v1023 != 0 {
		goto L124
	} else {
		goto L167
	}
L167:
	;
	goto L133
L168:
	;
	v1157 = v865 - v827
	v1158 = v1157 - v496
	v1159 = int32(0)
	v1160 = base.B2i32(v496 == v1159)
	if v1160 == v1159 {
		goto L192
	} else {
		goto L193
	}
L169:
	;
	goto L168
L170:
	;
	if base.Ui32(v1029) < base.Ui32(int32(16)) {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v1082 = v1076 & int32(3)
	if v1082 != 0 {
		goto L182
	} else {
		goto L183
	}
L172:
	;
	v1071 = v1026
	v1072 = v1027
	v1076 = v1029
	goto L171
L173:
	;
	goto L174
L174:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1026-v1027) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v1071 = v1026
	v1072 = v1027
	v1076 = v1029
	goto L171
L176:
	;
	goto L177
L177:
	;
	v1042 = int32(16)
	v1049 = v1029 & int32(-16)
	v1055 = v1027 - v1042
	v1056 = v1026 - v1042
	v1059 = v1049
	goto L178
L178:
	;
	v1060 = int32(0)
	base.Simd_p_fx0(m, v1055, v1056)
	v1064 = int32(16)
	v1069 = v1059 - v1064
	if v1069 != 0 {
		v1055 = v1055 - v1064
		v1056 = v1056 - v1064
		v1059 = v1069
		goto L178
	} else {
		goto L180
	}
L179:
	;
	if v1029 == v1049 {
		goto L169
	} else {
		goto L181
	}
L180:
	;
	goto L179
L181:
	;
	v1071 = v1026 - v1049
	v1072 = v1027 - v1049
	v1076 = v1029 & int32(15)
	goto L171
L182:
	;
	v1085 = v1071
	v1086 = v1072
	v1088 = v1082
	goto L185
L183:
	;
	v1101 = v1071
	v1102 = v1072
	v1106 = v1076
	goto L184
L184:
	;
	if base.Ui32(v1076-int32(1)) < base.Ui32(int32(3)) {
		goto L169
	} else {
		goto L188
	}
L185:
	;
	v1093 = int32(1)
	v1094 = v1085 - v1093
	v1096 = v1086 - v1093
	v1097 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 0, 1))) = uint8(v1097)
	v1100 = v1088 - v1093
	if v1100 != 0 {
		v1085 = v1094
		v1086 = v1096
		v1088 = v1100
		goto L185
	} else {
		goto L187
	}
L186:
	;
	v1101 = v1094
	v1102 = v1096
	v1106 = v1076 & int32(-4)
	goto L184
L187:
	;
	goto L186
L188:
	;
	v1111 = int32(4)
	v1118 = v1101 - v1111
	v1119 = v1102 - v1111
	v1120 = v1106
	goto L189
L189:
	;
	v1123 = int32(3)
	v1127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119+v1123)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118+v1123)), 0, 1))) = uint8(v1127)
	v1129 = int32(2)
	v1133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119+v1129)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118+v1129)), 0, 1))) = uint8(v1133)
	v1135 = int32(1)
	v1139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119+v1135)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118+v1135)), 0, 1))) = uint8(v1139)
	v1141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 0, 1))) = uint8(v1141)
	v1143 = int32(4)
	v1148 = v1120 - v1143
	if v1148 != 0 {
		v1118 = v1118 - v1143
		v1119 = v1119 - v1143
		v1120 = v1148
		goto L189
	} else {
		goto L191
	}
L190:
	;
	goto L169
L191:
	;
	goto L190
L192:
	;
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	base.MemoryCopy(m, v1163+v1164+v1158, v808, v496)
	goto L194
L193:
	;
	goto L194
L194:
	;
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	v1169 = v1168 + v844
	if v1160 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	base.MemoryCopy(m, v808, v1169, v496)
	goto L197
L196:
	;
	goto L197
L197:
	;
	if v1158 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	base.MemoryCopy(m, v1173+v1174, v1169+v496, v1158)
	goto L200
L199:
	;
	goto L200
L200:
	;
	v1178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1543, 1))))
	if v1178 == int32(0) {
		goto L133
	} else {
		goto L201
	}
L201:
	;
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 52, 4)))
	v1182 = v828 - v1181
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 12, 4)))
	if v812 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 48, 4)))
	v1187 = int32(0)
	v1191 = F__ma_log_split(m, l2, v1182, v844, v1183, v1186, v1181, v1187, v1187, v1187, v1187)
	mBase = m.M
	v1192 = m.ExcPending
	if v1192 != 0 {
		goto L9
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 48, 4)))
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v1206 = F__ma_log_split(m, l2, v1182, v865, v1183+v1157, v1200, v1181, int32(4), v1202+v1203, v1157, v1157+v496)
	mBase = m.M
	v1207 = m.ExcPending
	if v1207 != 0 {
		goto L9
	} else {
		goto L209
	}
L205:
	;
	if v1191 != 0 {
		goto L124
	} else {
		goto L206
	}
L206:
	;
	v1195 = F__ma_log_prefix(m, v451+int32(56), v1157, v1157)
	mBase = m.M
	v1196 = m.ExcPending
	if v1196 != 0 {
		goto L9
	} else {
		goto L207
	}
L207:
	;
	if v1195 == int32(0) {
		goto L133
	} else {
		goto L208
	}
L208:
	;
	goto L124
L209:
	;
	if v1206 != 0 {
		goto L124
	} else {
		goto L210
	}
L210:
	;
	v1210 = F__ma_log_suffix(m, v451+int32(56), v828, v844)
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		goto L9
	} else {
		goto L211
	}
L211:
	;
	if v1210 != 0 {
		goto L124
	} else {
		goto L212
	}
L212:
	;
	goto L133
L213:
	;
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 11, 2))) = uint16(v496)
	v1228 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 10, 1))) = uint8(v1228)
	v1230 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 7, 1))) = uint8(v1230)
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 152, 4))) = v808
	v1234 = v808 - v1232
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 8, 2))) = uint16(v1234)
	v1236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 8)))
	v1237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 1464, 4))))
	v1238 = base.I64_div_u_s(v1236, v1237)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 2, 4))) = uint32(v1238)
	v1241 = int64(base.Ui64(v1238) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 6, 1))) = uint8(v1241)
	v1243 = int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 148, 4))) = v1243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 156, 4))) = v496
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 144, 4))) = v451
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225)), 4, 4)))
	v1257 = F_translog_write_record(m, v451+int32(192), int32(12), v1250, v1225, v496+v1243, int32(4), v451+int32(128), v451, int32(0))
	mBase = m.M
	v1258 = m.ExcPending
	if v1258 != 0 {
		goto L9
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	v1267 = F__ma_write_keypage(m, v451+int32(56), int32(2), int32(3))
	mBase = m.M
	v1268 = m.ExcPending
	if v1268 != 0 {
		goto L9
	} else {
		goto L218
	}
L216:
	;
	if v1257 != 0 {
		goto L124
	} else {
		goto L217
	}
L217:
	;
	goto L215
L218:
	;
	if v1267 != 0 {
		goto L124
	} else {
		goto L219
	}
L219:
	;
	v1271 = F__ma_write_keypage(m, l5, int32(2), int32(3))
	mBase = m.M
	v1272 = m.ExcPending
	if v1272 != 0 {
		goto L9
	} else {
		goto L220
	}
L220:
	;
	if v1271 != 0 {
		goto L124
	} else {
		goto L221
	}
L221:
	;
	v1273 = int32(0)
	if v484 == v1273 {
		v1795 = v1273
		goto L123
	} else {
		goto L222
	}
L222:
	;
	v1820 = v1273
	goto L91
L223:
	;
	v1288 = v835
	goto L225
L224:
	;
	v1288 = int32(0)
	goto L225
L225:
	;
	v1289 = v1284 - v1288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4))) = v1289
	v1291 = v1276 + v1278
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 8, 4))) = v1291
	v1293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 4, 4))) = v52
	v1297 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293+v1294-v1297)), 0, 1))) = uint8(v1289)
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v1303 = int32(2)
	v1305 = int32(8)
	v1306 = int32(base.Ui32(v1289) >> (uint(v1305) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300+v1301-v1303)), 0, 1))) = uint8(v1306)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 4))) = v1284
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309+v1310-v1297)), 0, 1))) = uint8(v1284)
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v1321 = int32(base.Ui32(v1284) >> (uint(v1305) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1315+v1316-v1303)), 0, 1))) = uint8(v1321)
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	if v1323 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	base.MemoryFill(m, v1291, int32(0), v1323)
	goto L228
L227:
	;
	goto L228
L228:
	;
	v1328 = v829 - (v496 + v1284 + v1289)
	v1329 = v1328 + v830
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 24, 4))) = v1329
	v1332 = base.B2i32(v495 != int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 36, 4))) = v1332
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+v1334-int32(3))), 0, 1))) = uint8(v1332)
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+v1339-int32(1))), 0, 1))) = uint8(v1329)
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v1349 = int32(base.Ui32(v1329) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+v1344-int32(2))), 0, 1))) = uint8(v1349)
	v1351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v1355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 45, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+v1351-int32(4))), 0, 1))) = uint8(v1355)
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1359 = v1357 + v827 - v1328
	if v1328 != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	base.MemoryCopy(m, v1291+v1360, v1359, v1328)
	goto L231
L230:
	;
	goto L231
L231:
	;
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1464, 4)))
	v1366 = v1365 - v1329
	if v1366 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	base.MemoryFill(m, v1291+v1329, int32(0), v1366)
	goto L234
L233:
	;
	goto L234
L234:
	;
	v1370 = v1359 + (int32(0) - v496)
	v1371 = int32(0)
	v1372 = base.B2i32(v496 == v1371)
	if v1372 == v1371 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	base.MemoryCopy(m, v483, v1370, v496)
	goto L237
L236:
	;
	goto L237
L237:
	;
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1377 = v1376 + v1284
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	v1381 = v827 - (v1378 + (v496 + v1328))
	if v1381 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	v1509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4)))
	v1510 = v1509 + v1289
	v1511 = v828 - v1289
	v1512 = v1511 - v496
	if v1512 != 0 {
		goto L262
	} else {
		goto L263
	}
L239:
	;
	goto L238
L240:
	;
	if base.Ui32(v1381) < base.Ui32(int32(16)) {
		goto L242
	} else {
		goto L243
	}
L241:
	;
	v1434 = v1428 & int32(3)
	if v1434 != 0 {
		goto L252
	} else {
		goto L253
	}
L242:
	;
	v1423 = v1377
	v1424 = v1370
	v1428 = v1381
	goto L241
L243:
	;
	goto L244
L244:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1377-v1370) {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v1423 = v1377
	v1424 = v1370
	v1428 = v1381
	goto L241
L246:
	;
	goto L247
L247:
	;
	v1394 = int32(16)
	v1401 = v1381 & int32(-16)
	v1407 = v1370 - v1394
	v1408 = v1377 - v1394
	v1411 = v1401
	goto L248
L248:
	;
	v1412 = int32(0)
	base.Simd_p_fx0(m, v1407, v1408)
	v1416 = int32(16)
	v1421 = v1411 - v1416
	if v1421 != 0 {
		v1407 = v1407 - v1416
		v1408 = v1408 - v1416
		v1411 = v1421
		goto L248
	} else {
		goto L250
	}
L249:
	;
	if v1381 == v1401 {
		goto L239
	} else {
		goto L251
	}
L250:
	;
	goto L249
L251:
	;
	v1423 = v1377 - v1401
	v1424 = v1370 - v1401
	v1428 = v1381 & int32(15)
	goto L241
L252:
	;
	v1437 = v1423
	v1438 = v1424
	v1440 = v1434
	goto L255
L253:
	;
	v1453 = v1423
	v1454 = v1424
	v1458 = v1428
	goto L254
L254:
	;
	if base.Ui32(v1428-int32(1)) < base.Ui32(int32(3)) {
		goto L239
	} else {
		goto L258
	}
L255:
	;
	v1445 = int32(1)
	v1446 = v1437 - v1445
	v1448 = v1438 - v1445
	v1449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1446)), 0, 1))) = uint8(v1449)
	v1452 = v1440 - v1445
	if v1452 != 0 {
		v1437 = v1446
		v1438 = v1448
		v1440 = v1452
		goto L255
	} else {
		goto L257
	}
L256:
	;
	v1453 = v1446
	v1454 = v1448
	v1458 = v1428 & int32(-4)
	goto L254
L257:
	;
	goto L256
L258:
	;
	v1463 = int32(4)
	v1470 = v1453 - v1463
	v1471 = v1454 - v1463
	v1472 = v1458
	goto L259
L259:
	;
	v1475 = int32(3)
	v1479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471+v1475)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470+v1475)), 0, 1))) = uint8(v1479)
	v1481 = int32(2)
	v1485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471+v1481)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470+v1481)), 0, 1))) = uint8(v1485)
	v1487 = int32(1)
	v1491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471+v1487)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470+v1487)), 0, 1))) = uint8(v1491)
	v1493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 0, 1))) = uint8(v1493)
	v1495 = int32(4)
	v1500 = v1472 - v1495
	if v1500 != 0 {
		v1470 = v1470 - v1495
		v1471 = v1471 - v1495
		v1472 = v1500
		goto L259
	} else {
		goto L261
	}
L260:
	;
	goto L239
L261:
	;
	goto L260
L262:
	;
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	base.MemoryCopy(m, v1513+v1514, v1510+v496, v1512)
	goto L264
L263:
	;
	goto L264
L264:
	;
	if v1372 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1380, 4)))
	base.MemoryCopy(m, v1520+v1521+v1512, v808, v496)
	goto L267
L266:
	;
	goto L267
L267:
	;
	if v812 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	if v1372 == int32(0) {
		goto L276
	} else {
		goto L277
	}
L269:
	;
	if v496 == v1371 {
		v1533 = v808
		goto L268
	} else {
		goto L272
	}
L270:
	;
	goto L271
L271:
	;
	if v1372 == int32(0) {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	base.MemoryCopy(m, v1527, v1510, v496)
	v1533 = v808
	goto L268
L273:
	;
	base.MemoryCopy(m, v808, v1510, v496)
	goto L275
L274:
	;
	goto L275
L275:
	;
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1533 = v1532
	goto L268
L276:
	;
	base.MemoryCopy(m, v1533, v483, v496)
	goto L278
L277:
	;
	goto L278
L278:
	;
	v1540 = F__ma_new(m, l0, int32(3), v451+int32(104))
	mBase = m.M
	v1541 = m.ExcPending
	if v1541 != 0 {
		goto L9
	} else {
		goto L279
	}
L279:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 16, 8))) = v1540
	if v1540 == int64(-1) {
		goto L124
	} else {
		goto L280
	}
L280:
	;
	v1545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	F__ma_kpointer(m, l0, v1545+v496, v1540)
	mBase = m.M
	v1548 = m.ExcPending
	if v1548 != 0 {
		goto L9
	} else {
		goto L281
	}
L281:
	;
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v496 - v1550
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v1554
	if v812 != 0 {
		goto L289
	} else {
		goto L290
	}
L282:
	;
	v1761 = F__ma_write_keypage(m, v451, v1759, int32(3))
	mBase = m.M
	v1762 = m.ExcPending
	if v1762 != 0 {
		goto L9
	} else {
		goto L327
	}
L283:
	;
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 104, 4)))
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 8, 4)))
	v1744 = F__ma_write_keypage(m, v451+int32(56), v1742, int32(3))
	mBase = m.M
	v1745 = m.ExcPending
	if v1745 != 0 {
		goto L9
	} else {
		goto L325
	}
L284:
	;
	v1723 = F__ma_write_keypage(m, v451+int32(56), int32(2), int32(3))
	mBase = m.M
	v1724 = m.ExcPending
	if v1724 != 0 {
		goto L9
	} else {
		goto L323
	}
L285:
	;
	v1702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 0, 1))))
	if v1702 != 0 {
		goto L317
	} else {
		goto L318
	}
L286:
	;
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 28, 4))) = v1667
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562)), 4, 4)))
	v1680 = F_translog_write_record(m, v451+int32(232), int32(12), v1672, v1562, v1663+int32(17), v1666, v451+int32(128), v451+int32(192), int32(0))
	mBase = m.M
	v1681 = m.ExcPending
	if v1681 != 0 {
		goto L9
	} else {
		goto L311
	}
L287:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1649)), 1, 2))) = uint16(v1579)
	v1651 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1649)), 0, 1))) = uint8(v1651)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 172, 4))) = v1579
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 168, 4))) = v1567
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 160, 4))) = v1611
	v1658 = v1649 - v1611 + v1651
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 164, 4))) = v1658
	v1663 = v1511 + v1579 + v1658
	v1666 = int32(6)
	goto L286
L288:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 213, 2))) = uint16(v1580)
	v1645 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 212, 1))) = uint8(v1645)
	v1649 = v451 + int32(215)
	goto L287
L289:
	;
	v1556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1543, 1))))
	if v1556 == int32(0) {
		goto L284
	} else {
		goto L292
	}
L290:
	;
	goto L291
L291:
	;
	v1617 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 16, 8))) = v1617
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 72, 8))) = v1540
	v1620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1543, 1))))
	if v1620 == int32(0) {
		goto L283
	} else {
		goto L304
	}
L292:
	;
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 52, 4)))
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 48, 4)))
	v1561 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 16, 8)))
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 0, 4)))
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562)), 0, 4)))
	v1564 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1563)), 1464, 4))))
	v1565 = base.I64_div_u_s(v1561, v1564)
	v1566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 12, 4)))
	v1567 = v1566 + v1511
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v1569 = v1567 - v1568
	v1570 = base.B2i32(base.Ui32(v1284) <= base.Ui32(v1569))
	if v1570 == int32(0) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1573 = v1284 - v1569
	v1574 = base.B2i32(base.Ui32(v1573) < base.Ui32(v1560))
	if base.Ui32(v1573) < base.Ui32(v1560) {
		goto L296
	} else {
		goto L297
	}
L294:
	;
	v1579 = v1560
	v1580 = v1559
	v1582 = v1328
	goto L295
L295:
	;
	v1583 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 199, 1))) = uint8(v1583)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 194, 4))) = uint32(v1565)
	v1587 = int64(base.Ui64(v1565) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 198, 1))) = uint8(v1587)
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1563)), 1380, 4)))
	v1590 = v1568 + v1589
	v1593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590-int32(3))), 0, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 207, 2))) = uint16(v1511)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 205, 2))) = uint16(v1511)
	v1596 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 204, 1))) = uint8(v1596)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 202, 2))) = uint16(v1582)
	v1599 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 201, 1))) = uint8(v1599)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 200, 1))) = uint8(v1593)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 156, 4))) = v1511
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 152, 4))) = v1590
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 144, 4))) = v451 + int32(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 148, 4))) = int32(17)
	if base.Ui32(v1284) <= base.Ui32(v1569) {
		v1663 = v1511
		v1666 = v1596
		goto L286
	} else {
		goto L302
	}
L296:
	;
	v1575 = v1573
	goto L298
L297:
	;
	v1575 = v1560
	goto L298
L298:
	;
	if base.Ui32(v1573) < base.Ui32(v1560) {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	v1577 = int32(0)
	goto L301
L300:
	;
	v1577 = v1559
	goto L301
L301:
	;
	v1579 = v1575
	v1580 = v1577
	v1582 = v1577 + v1328
	goto L295
L302:
	;
	v1611 = v451 + int32(209)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 210, 2))) = uint16(v1569)
	v1613 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 209, 1))) = uint8(v1613)
	if v1580 != 0 {
		goto L288
	} else {
		goto L303
	}
L303:
	;
	v1649 = v451 + int32(212)
	goto L287
L304:
	;
	v1623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 52, 4)))
	v1625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 12, 4)))
	v1626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 48, 4)))
	v1627 = int32(0)
	v1631 = F__ma_log_split(m, l2, v828-v1623, v1289, v1625, v1626, v1623, v1627, v1627, v1627, v1627)
	mBase = m.M
	v1632 = m.ExcPending
	if v1632 != 0 {
		goto L9
	} else {
		goto L305
	}
L305:
	;
	if v1631 != 0 {
		goto L124
	} else {
		goto L306
	}
L306:
	;
	v1635 = F__ma_log_prefix(m, v451, int32(0), v1329-v827)
	mBase = m.M
	v1636 = m.ExcPending
	if v1636 != 0 {
		goto L9
	} else {
		goto L307
	}
L307:
	;
	if v1635 != 0 {
		goto L124
	} else {
		goto L308
	}
L308:
	;
	v1640 = F__ma_log_new(m, v451+int32(56), int32(0))
	mBase = m.M
	v1641 = m.ExcPending
	if v1641 != 0 {
		goto L9
	} else {
		goto L309
	}
L309:
	;
	if v1640 != 0 {
		goto L124
	} else {
		goto L310
	}
L310:
	;
	v1701 = v456 + int32(1543)
	goto L285
L311:
	;
	if v1680 != 0 {
		goto L124
	} else {
		goto L312
	}
L312:
	;
	v1682 = F__ma_log_suffix(m, v811, v828, v1289)
	mBase = m.M
	v1683 = m.ExcPending
	if v1683 != 0 {
		goto L9
	} else {
		goto L313
	}
L313:
	;
	if v1682 != 0 {
		goto L124
	} else {
		goto L314
	}
L314:
	;
	v1685 = F__ma_log_new(m, v451, int32(0))
	mBase = m.M
	v1686 = m.ExcPending
	if v1686 != 0 {
		goto L9
	} else {
		goto L315
	}
L315:
	;
	if v1685 != 0 {
		goto L124
	} else {
		goto L316
	}
L316:
	;
	v1701 = v456 + int32(1543)
	goto L285
L317:
	;
	v1703 = F__ma_log_change(m, l5, v808, v496)
	mBase = m.M
	v1704 = m.ExcPending
	if v1704 != 0 {
		goto L9
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	if v812 == int32(0) {
		goto L283
	} else {
		goto L322
	}
L320:
	;
	if v1703 != 0 {
		goto L124
	} else {
		goto L321
	}
L321:
	;
	goto L319
L322:
	;
	goto L284
L323:
	;
	if v1723 != 0 {
		goto L124
	} else {
		goto L324
	}
L324:
	;
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 104, 4)))
	v1726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1725)), 8, 4)))
	v1759 = v1726
	goto L282
L325:
	;
	if v1744 != 0 {
		goto L124
	} else {
		goto L326
	}
L326:
	;
	v1759 = int32(2)
	goto L282
L327:
	;
	if v1761 != 0 {
		goto L124
	} else {
		goto L328
	}
L328:
	;
	v1763 = int32(1)
	if v484 != 0 {
		v1820 = v1763
		goto L91
	} else {
		goto L329
	}
L329:
	;
	v1795 = v1763
	goto L123
L330:
	;
	v1795 = v1787
	goto L123
L331:
	;
	v1820 = v1795
	goto L91
L332:
	;
	v1847 = v39
	goto L334
L333:
	;
	v1847 = v1845
	goto L334
L334:
	;
	v1848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4)))
	v1849 = F__ma_split_page(m, l0, l1, l2, v1847, l3, v1848, v54, l4, v427)
	mBase = m.M
	v1850 = m.ExcPending
	if v1850 != 0 {
		goto L9
	} else {
		goto L335
	}
L335:
	;
	v1852 = v1849
	goto L1
}
func F__ma_log_new(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v2 = l1
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1464, 4))))
	v17 = base.I64_div_u_s(v13, v16)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = uint32(v17)
	v20 = int64(base.Ui64(v17) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 1))) = uint8(v20)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1110, 1))))
	if v23 == int32(2) {
		v32 = int64(0)
	} else {
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1336, 8)))
		if v27 == int64(-1) {
			v32 = int64(1099511627775)
		} else {
			v30 = base.I64_div_u_s(v27, v16)
			v32 = v30
		}
	}
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 45, 1))))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v35
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 55, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(14)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 49, 4))) = uint32(v32)
	v42 = int64(base.Ui64(v32) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 53, 1))) = uint8(v42)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 54, 1))) = uint8(v34)
	v45 = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v35 - v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v48 + v45
	v53 = v9 + int32(-22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v53
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v65 = F_translog_write_record(m, v9+int32(-8), int32(13), v58, v14, v35+v45, int32(4), v11, v53, int32(0))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		return int32(0)
	} else {
		m.G0 = v11 - int32(-64)
		return base.B2i32(v65 != int32(0))
	}
}
func F__ma_log_suffix(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	v10 = m.G0
	v12 = v10 - int32(96)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 1))) = uint8(v16)
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1464, 4))))
	v20 = base.I64_div_u_s(v18, v19)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 4))) = uint32(v20)
	v23 = int64(base.Ui64(v20) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 1))) = uint8(v23)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1380, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v26-int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 1))) = uint8(v30)
	v32 = l2 - l1
	if v32 < int32(0) {
		v35 = int32(0)
		v49 = v12 | int32(12)
		v50 = v35 - v32
		v51 = int32(3)
		v52 = int32(7)
		v53 = v35
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v32
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = l1 + v25
		v49 = v12 | int32(12)
		v50 = v32
		v51 = int32(4)
		v52 = int32(6)
		v53 = v32
	}
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v54
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 2))) = uint16(v50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 9, 1))) = uint8(v52)
	v58 = v49 - v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v12
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v69 = F_translog_write_record(m, v12+int32(88), int32(12), v64, v14, v58+v53, v51, v12+int32(32), v12, int32(0))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		return int32(0)
	} else {
		m.G0 = v12 + int32(96)
		return v69
	}
}
func F__ma_read_dynamic_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int64
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v98 int64
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v139 int64
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int64
	_ = v180
	var v181 int32
	_ = v181
	var v186 int64
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	v13 = m.G0
	v15 = v13 - int32(80)
	m.G0 = v15
	if l2 == int64(-1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(80)
	return v317
L2:
	;
	v304 = m.G1
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(368))), 0, 4)))
	goto L84
L3:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 1460, 4)))
	if v288 != 0 {
		goto L2
	} else {
		goto L82
	}
L4:
	;
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v19
	v22 = l0 + int32(808)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v25&int32(16) == v19 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
	v43 = F__ma_get_block_info(m, l0, v15+int32(8), v23, l2)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L8
	} else {
		goto L12
	}
L6:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if base.Ui64(l2+int64(20)) <= base.Ui64(v30) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v35 = F_my_b_flush_io_cache(m, v22, int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v35 != 0 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L5
L11:
	;
	if v257&int32(20) == int32(0) {
		goto L3
	} else {
		goto L80
	}
L12:
	;
	if base.Ui32(int32(3)) < base.Ui32(v43) {
		v257 = v43
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 848, 4)))
	if base.Ui32(v49) < base.Ui32(v47) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L8
	} else {
		goto L79
	}
L15:
	;
	v52 = l0 + int32(616)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 900, 4)))
	if v53 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 952, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1376, 4)))
	v61 = F__ma_alloc_buffer(m, v52, l0+int32(760), v56+v47, v58|int32(16))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L8
	} else {
		goto L19
	}
L17:
	;
	v64 = v47
	goto L18
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	if base.Ui32(v64) <= base.Ui32(v65-int32(1)) {
		goto L14
	} else {
		goto L21
	}
L19:
	;
	if v61 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	v64 = v63
	goto L18
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 8)))
	v73 = base.I32_wrap_i64(v71 - l2)
	v74 = int32(20) - v73
	if base.Ui32(v74) < base.Ui32(v65) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v118 != 0 {
		goto L40
	} else {
		goto L41
	}
L23:
	;
	v76 = v74
	goto L25
L24:
	;
	v76 = v65
	goto L25
L25:
	;
	if v76 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if v76 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v88 = v65
	v89 = v69
	v90 = v64
	goto L28
L28:
	;
	v92 = l2 + int64(20)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v93&int32(16) == int32(0) {
		v106 = v88
		goto L33
	} else {
		goto L34
	}
L29:
	;
	base.MemoryCopy(m, v69, v15+int32(8)+v73, v76)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v82 = v81 - v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v82
	v84 = v69 + v76
	v85 = v64 - v76
	if v82 == int32(0) {
		v116 = v84
		v118 = v85
		goto L22
	} else {
		goto L32
	}
L32:
	;
	v88 = v82
	v89 = v84
	v90 = v85
	goto L28
L33:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1316, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v89, v106, v92, int32(4))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L8
	} else {
		goto L38
	}
L34:
	;
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if base.Ui64(v92+base.I64_extend_i32_u(v88)) <= base.Ui64(v98) {
		v106 = v88
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v103 = F_my_b_flush_io_cache(m, v22, int32(1))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L8
	} else {
		goto L36
	}
L36:
	;
	if v103 != 0 {
		goto L3
	} else {
		goto L37
	}
L37:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v106 = v105
	goto L33
L38:
	;
	if v109 != 0 {
		goto L14
	} else {
		goto L39
	}
L39:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v116 = v89 + v111
	v118 = v90 - v111
	goto L22
L40:
	;
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 8)))
	v122 = v119
	v125 = v116
	v127 = v118
	goto L43
L41:
	;
	goto L42
L42:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v220 | int32(2)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 1460, 4)))
	if v225 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L43:
	;
	if v122 == int64(-1) {
		goto L14
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v134&int32(16) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
	v150 = F__ma_get_block_info(m, l0, v15+int32(8), v23, v122)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L8
	} else {
		goto L51
	}
L47:
	;
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if base.Ui64(v122+int64(20)) <= base.Ui64(v139) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v144 = F_my_b_flush_io_cache(m, v22, int32(1))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L8
	} else {
		goto L49
	}
L49:
	;
	if v144 != 0 {
		goto L3
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v150) {
		v257 = v150
		goto L11
	} else {
		goto L52
	}
L52:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	if base.Ui32(v127) <= base.Ui32(v154-int32(1)) {
		goto L14
	} else {
		goto L53
	}
L53:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 8)))
	v161 = base.I32_wrap_i64(v159 - v122)
	v162 = int32(20) - v161
	if base.Ui32(v162) < base.Ui32(v154) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 8)))
	if v206 != 0 {
		v122 = v207
		v125 = v204
		v127 = v206
		goto L43
	} else {
		goto L72
	}
L55:
	;
	v164 = v162
	goto L57
L56:
	;
	v164 = v154
	goto L57
L57:
	;
	if v164 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	if v164 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v176 = v154
	v177 = v125
	v178 = v127
	goto L60
L60:
	;
	v180 = v122 + int64(20)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v181&int32(16) == int32(0) {
		v194 = v176
		goto L65
	} else {
		goto L66
	}
L61:
	;
	base.MemoryCopy(m, v125, v15+int32(8)+v161, v164)
	goto L63
L62:
	;
	goto L63
L63:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v170 = v169 - v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v170
	v172 = v125 + v164
	v173 = v127 - v164
	if v170 == int32(0) {
		v204 = v172
		v206 = v173
		goto L54
	} else {
		goto L64
	}
L64:
	;
	v176 = v170
	v177 = v172
	v178 = v173
	goto L60
L65:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1316, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v177, v194, v180, int32(4))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L8
	} else {
		goto L70
	}
L66:
	;
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if base.Ui64(v180+base.I64_extend_i32_u(v176)) <= base.Ui64(v186) {
		v194 = v176
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v191 = F_my_b_flush_io_cache(m, v22, int32(1))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L8
	} else {
		goto L68
	}
L68:
	;
	if v191 != 0 {
		goto L3
	} else {
		goto L69
	}
L69:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v194 = v193
	goto L65
L70:
	;
	if v197 != 0 {
		goto L14
	} else {
		goto L71
	}
L71:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v204 = v177 + v199
	v206 = v178 - v199
	goto L54
L72:
	;
	goto L44
L73:
	;
	v229 = F__ma_writeinfo(m, l0, int32(0))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L8
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	v234 = F__ma_rec_unpack(m, l0, l1, v232, v233)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L8
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	if v234 != int32(-1) {
		v317 = int32(0)
		goto L1
	} else {
		goto L78
	}
L78:
	;
	goto L2
L79:
	;
	goto L3
L80:
	;
	v269 = m.G1
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(368))), 0, 4)))
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = int32(134)
	goto L3
L82:
	;
	v290 = F__ma_writeinfo(m, l0, int32(0))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L8
	} else {
		goto L83
	}
L83:
	;
	goto L2
L84:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v317 = v308
	goto L1
}
func F__ma_read_static_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int64
	_ = v12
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	if l2 == int64(-1) {
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1460, 4)))
		if v63 == int32(0) {
			v67 = F__ma_writeinfo(m, l0, int32(0))
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				return int32(0)
			} else {
				v69 = m.G1
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
				return v73
			}
		} else {
			v69 = m.G1
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
			return v73
		}
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
		if v7&int32(16) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 836, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1316, 4)))
			v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l1, v32, l2, int32(4))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				if v35 != 0 {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1460, 4)))
					if v63 == int32(0) {
						v67 = F__ma_writeinfo(m, l0, int32(0))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							v69 = m.G1
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							return v73
						}
					} else {
						v69 = m.G1
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						return v73
					}
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1460, 4)))
					if v38 == int32(0) {
						v42 = F__ma_writeinfo(m, l0, int32(0))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
							if v44 == int32(0) {
								v47 = m.G1
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
								v51 = int32(134)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v51
								return v51
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v55 | int32(2)
								return int32(0)
							}
						}
					} else {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
						if v44 == int32(0) {
							v47 = m.G1
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
							v51 = int32(134)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v51
							return v51
						} else {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v55 | int32(2)
							return int32(0)
						}
					}
				}
			}
		} else {
			v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 8)))
			if base.Ui64(l2) < base.Ui64(v12) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 836, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1316, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l1, v32, l2, int32(4))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v35 != 0 {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1460, 4)))
						if v63 == int32(0) {
							v67 = F__ma_writeinfo(m, l0, int32(0))
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return int32(0)
							} else {
								v69 = m.G1
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
								return v73
							}
						} else {
							v69 = m.G1
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							return v73
						}
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1460, 4)))
						if v38 == int32(0) {
							v42 = F__ma_writeinfo(m, l0, int32(0))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
								if v44 == int32(0) {
									v47 = m.G1
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
									v51 = int32(134)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v51
									return v51
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v55 | int32(2)
									return int32(0)
								}
							}
						} else {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
							if v44 == int32(0) {
								v47 = m.G1
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
								v51 = int32(134)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v51
								return v51
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v55 | int32(2)
								return int32(0)
							}
						}
					}
				}
			} else {
				v17 = F_my_b_flush_io_cache(m, l0+int32(808), int32(1))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v17 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 836, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1316, 4)))
						v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l1, v32, l2, int32(4))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							if v35 != 0 {
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1460, 4)))
								if v63 == int32(0) {
									v67 = F__ma_writeinfo(m, l0, int32(0))
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										return int32(0)
									} else {
										v69 = m.G1
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
										return v73
									}
								} else {
									v69 = m.G1
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
									return v73
								}
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1460, 4)))
								if v38 == int32(0) {
									v42 = F__ma_writeinfo(m, l0, int32(0))
									mBase = m.M
									v43 = m.ExcPending
									if v43 != 0 {
										return int32(0)
									} else {
										v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
										if v44 == int32(0) {
											v47 = m.G1
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
											v51 = int32(134)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v51
											return v51
										} else {
											v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v55 | int32(2)
											return int32(0)
										}
									}
								} else {
									v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
									if v44 == int32(0) {
										v47 = m.G1
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
										v51 = int32(134)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v51
										return v51
									} else {
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v55 | int32(2)
										return int32(0)
									}
								}
							}
						}
					} else {
						v23 = m.G1
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(368))), 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						return v27
					}
				}
			}
		}
	}
}
func F__ma_remove_not_visible_states_with_lock(m *base.Module, l0 int32, l1 int32) {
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
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int64
	_ = v152
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v177 int64
	_ = v177
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v188 int32
	_ = v188
	var v194 int64
	_ = v194
	var v197 int32
	_ = v197
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19000612, 0, 4)))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = F___pthread_mutex_lock(m, int32(19001208))
	mBase = m.M
	v14 = l0 + int32(1672)
	v15 = F___pthread_mutex_lock(m, v14)
	mBase = m.M
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 4)))
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v117 = l0 + int32(1672)
	v118 = F___pthread_mutex_lock(m, v117)
	mBase = m.M
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 4)))
	if v119 != 0 {
		goto L41
	} else {
		goto L42
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 4))) = v106
	v113 = F___pthread_mutex_unlock(m, v14)
	mBase = m.M
	v115 = F___pthread_mutex_unlock(m, int32(19001208))
	mBase = m.M
	return
L5:
	;
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v18 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v106 = int32(0)
	goto L4
L8:
	;
	v85 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v85
	if l1 == v85 {
		v106 = v16
		goto L4
	} else {
		goto L36
	}
L9:
	;
	v81 = v16
	v82 = v17
	goto L8
L10:
	;
	goto L11
L11:
	;
	v24 = v18
	v25 = v16
	v26 = v17
	goto L12
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8)))
	v32 = int32(0)
	goto L17
L13:
	;
	v81 = v75
	v82 = v76
	goto L8
L14:
	;
	if v29 != 0 {
		v24 = v29
		v25 = v75
		v26 = v76
		goto L12
	} else {
		goto L35
	}
L15:
	;
	if v63 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L17:
	;
	goto L18
L18:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19000660, 0, 4)))
	if v40 == int32(19000728) {
		v63 = v32
		goto L19
	} else {
		goto L20
	}
L19:
	;
	goto L28
L20:
	;
	v46 = v40
	goto L21
L21:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 8)))
	if base.B2i32(base.Ui64(v30) < base.Ui64(v49))&base.B2i32(base.Ui64(v49) <= base.Ui64(v26)) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v63 = int32(1)
	goto L19
L23:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	if v55 != int32(19000728) {
		v46 = v55
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	v63 = v32
	goto L19
L28:
	;
	goto L29
L29:
	;
	goto L15
L30:
	;
	F_my_free(m, v24)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v24
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8)))
	v75 = v24
	v76 = v74
	goto L14
L33:
	;
	return
L34:
	;
	v75 = v25
	v76 = v26
	goto L14
L35:
	;
	goto L13
L36:
	;
	if v16 != v81 {
		v106 = v16
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18545144, 0, 8)))
	if base.Ui64(v91) <= base.Ui64(v82) {
		v106 = v16
		goto L4
	} else {
		goto L38
	}
L38:
	;
	F_my_free(m, v16)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	goto L7
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 4))) = v209
	v216 = F___pthread_mutex_unlock(m, v117)
	mBase = m.M
	return
L41:
	;
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 8)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v121 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	v209 = int32(0)
	goto L40
L44:
	;
	v188 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4))) = v188
	if l1 == v188 {
		v209 = v119
		goto L40
	} else {
		goto L71
	}
L45:
	;
	v184 = v119
	v185 = v120
	goto L44
L46:
	;
	goto L47
L47:
	;
	v127 = v121
	v128 = v119
	v129 = v120
	goto L48
L48:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 8)))
	v135 = int32(0)
	goto L53
L49:
	;
	v184 = v178
	v185 = v179
	goto L44
L50:
	;
	if v132 != 0 {
		v127 = v132
		v128 = v178
		v129 = v179
		goto L48
	} else {
		goto L70
	}
L51:
	;
	if v166 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L53:
	;
	goto L54
L54:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19000660, 0, 4)))
	if v143 == int32(19000728) {
		v166 = v135
		goto L55
	} else {
		goto L56
	}
L55:
	;
	goto L64
L56:
	;
	v149 = v143
	goto L57
L57:
	;
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 56, 8)))
	if base.B2i32(base.Ui64(v133) < base.Ui64(v152))&base.B2i32(base.Ui64(v152) <= base.Ui64(v129)) == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v166 = int32(1)
	goto L55
L59:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 44, 4)))
	if v158 != int32(19000728) {
		v149 = v158
		goto L57
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	goto L58
L62:
	;
	v166 = v135
	goto L55
L64:
	;
	goto L65
L65:
	;
	goto L51
L66:
	;
	F_my_free(m, v127)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L33
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v127
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 8)))
	v178 = v127
	v179 = v177
	goto L50
L69:
	;
	v178 = v128
	v179 = v129
	goto L50
L70:
	;
	goto L49
L71:
	;
	if v119 != v184 {
		v209 = v119
		goto L40
	} else {
		goto L72
	}
L72:
	;
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18545144, 0, 8)))
	if base.Ui64(v194) <= base.Ui64(v185) {
		v209 = v119
		goto L40
	} else {
		goto L73
	}
L73:
	;
	F_my_free(m, v119)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L33
	} else {
		goto L74
	}
L74:
	;
	goto L43
}
func F__ma_remove_table_from_trnman(m *base.Module, l0 int32) {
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != int32(27396200) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = v5 + int32(36)
	goto L5
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v15 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1448, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1448, 4))) = v22 - int32(1)
	F_my_free(m, v15)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v18 != v8 {
		v12 = v15
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	return
L10:
	;
	goto L4
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v29 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L3
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v34 = v31
	v35 = v32
	goto L16
L15:
	;
	v34 = v28
	v35 = int32(0)
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	goto L13
}
func F__ma_reset_update_flag(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 52, 1))))
	v6 = v4 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 52, 1))) = uint8(v6)
	return int32(0)
}
func F__ma_row_pos_from_key(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v48 int64
	_ = v48
	var v57 int64
	_ = v57
	var v65 int64
	_ = v65
	var v71 int64
	_ = v71
	var v77 int64
	_ = v77
	var v87 int64
	_ = v87
	var v98 int64
	_ = v98
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v155 int64
	_ = v155
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v6 = v4 + v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1372, 4)))
	switch v9 - int32(2) {
	case 0:
		v150 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 1))))
		v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v155 = v150 | v151<<(uint(int64(8))%64)
	case 1:
		v141 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 1))))
		v142 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 1))))
		v146 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v155 = v141 | v142<<(uint(int64(8))%64) | v146<<(uint(int64(16))%64)
	case 2:
		v128 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 3, 1))))
		v129 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 1))))
		v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 1))))
		v137 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v155 = v128 | v129<<(uint(int64(8))%64) | v133<<(uint(int64(16))%64) | v137<<(uint(int64(24))%64)
	case 3:
		v110 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(1))), 0, 4)))
		v121 = int32(8)
		v155 = v110<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121))
	case 4:
		v77 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))))
		v87 = int64(8)
		v98 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(4))), 0, 2))))
		v155 = v77<<(uint(int64(40))%64)&int64(280375465082880) | v77<<(uint(int64(24))%64)&int64(1095216660480) | (v77<<(uint(v87)%64)&int64(4278190080) | int64(base.Ui64(v77)>>(uint(v87)%64))&int64(16711680) | (v98<<(uint(v87)%64)&int64(65280) | int64(base.Ui64(v98<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 5:
		v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))))
		v57 = int64(16)
		v65 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 2))))
		v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 6, 1))))
		v155 = v48<<(uint(int64(48))%64)&int64(71776119061217280) | (v48<<(uint(int64(32))%64)&int64(280375465082880) | v48<<(uint(v57)%64)&int64(1095216660480)) | (v48&int64(4278190080) | v65<<(uint(v57)%64)&int64(16711680) | (v71 | v65&int64(65280)))
	case 6:
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
		v13 = int64(56)
		v15 = int64(65280)
		v17 = int64(40)
		v20 = int64(16711680)
		v22 = int64(24)
		v24 = int64(4278190080)
		v26 = int64(8)
		v155 = v12<<(uint(v13)%64) | v12&v15<<(uint(v17)%64) | (v12&v20<<(uint(v22)%64) | v12&v24<<(uint(v26)%64)) | (int64(base.Ui64(v12)>>(uint(v26)%64))&v24 | int64(base.Ui64(v12)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v12)>>(uint(v17)%64))&v15 | int64(base.Ui64(v12)>>(uint(v13)%64))))
	default:
		v155 = int64(0)
	}
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1304, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32, int64) int64)(m, v8, v155)
	mBase = m.M
	return v158
}
func F__ma_search_pos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) float64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 float64
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v151 int32
	_ = v151
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v177 int64
	_ = v177
	var v178 int64
	_ = v178
	var v187 int64
	_ = v187
	var v195 int64
	_ = v195
	var v201 int64
	_ = v201
	var v209 int64
	_ = v209
	var v210 int64
	_ = v210
	var v220 int64
	_ = v220
	var v231 int64
	_ = v231
	var v245 int64
	_ = v245
	var v246 int64
	_ = v246
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v266 int64
	_ = v266
	var v267 int64
	_ = v267
	var v268 int64
	_ = v268
	var v272 int64
	_ = v272
	var v276 int64
	_ = v276
	var v282 int64
	_ = v282
	var v283 int64
	_ = v283
	var v284 int64
	_ = v284
	var v288 int64
	_ = v288
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int64
	_ = v307
	var v310 int64
	_ = v310
	var v311 float64
	_ = v311
	var v312 int32
	_ = v312
	var v319 int32
	_ = v319
	var v320 float64
	_ = v320
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v343 int64
	_ = v343
	var v344 int64
	_ = v344
	var v353 int64
	_ = v353
	var v361 int64
	_ = v361
	var v367 int64
	_ = v367
	var v375 int64
	_ = v375
	var v376 int64
	_ = v376
	var v386 int64
	_ = v386
	var v397 int64
	_ = v397
	var v411 int64
	_ = v411
	var v412 int64
	_ = v412
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v432 int64
	_ = v432
	var v433 int64
	_ = v433
	var v434 int64
	_ = v434
	var v438 int64
	_ = v438
	var v442 int64
	_ = v442
	var v448 int64
	_ = v448
	var v449 int64
	_ = v449
	var v450 int64
	_ = v450
	var v454 int64
	_ = v454
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int64
	_ = v473
	var v476 int64
	_ = v476
	var v477 float64
	_ = v477
	var v478 int32
	_ = v478
	var v481 float64
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v499 float64
	_ = v499
	v6 = int32(0)
	v22 = m.G0
	v24 = v22 + int32(-64)
	m.G0 = v24
	if l3 == int64(-1) {
		v499 = float64(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v24 - int32(-64)
	return v499
L2:
	;
	v28 = float64(-1)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v32 = F__ma_fetch_keypage(m, v24, l0, v29, l3, int32(0), v31)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return float64(0)
L4:
	;
	if v32 != 0 {
		v499 = v28
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = l3
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 84, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, v24, l2, v22+int32(-12), v39, v22+int32(-5))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
	v47 = v22 + int32(-4)
	v48 = m.G0
	v50 = v48 - int32(2560)
	m.G0 = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1380, 4)))
	v59 = v55 + v58
	v60 = v54 + v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 42, 1))))
	if v62&int32(40) != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	m.G0 = v50 + int32(2560)
	if v43 != 0 {
		goto L25
	} else {
		goto L26
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = v61
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4))) = v50 + int32(32)
	if base.Ui32(v59) < base.Ui32(v53) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	if v52&int32(2) != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 50, 2))))
	v70 = base.I32_div_u_s(v53-v59, v55+v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v70
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 50, 2))))
	v75 = base.I32_div_u_s(v45-v60, v55+v73)
	v151 = v75
	goto L7
L11:
	;
	v94 = v60
	v95 = v6
	v98 = v6
	goto L14
L12:
	;
	v129 = v6
	v132 = v6
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v132
	v151 = v129
	goto L7
L14:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 92, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32, int32, int32, int32) int32)(m, v50+int32(12), v52, v55, v94)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L3
	} else {
		goto L16
	}
L15:
	;
	v129 = v116
	v132 = v114
	goto L13
L16:
	;
	if v108 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v151 = int32(0)
	goto L7
L18:
	;
	goto L19
L19:
	;
	v114 = v98 + int32(1)
	if v108 == v45 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v116 = v114
	goto L22
L21:
	;
	v116 = v95
	goto L22
L22:
	;
	if base.Ui32(v108) < base.Ui32(v53+v54) {
		v94 = v108
		v95 = v116
		v98 = v114
		goto L14
	} else {
		goto L23
	}
L23:
	;
	goto L15
L24:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	v499 = base.F64_div(base.F64_add(v481, base.F64_convert_i32_u(v151)), base.F64_convert_i32_u(v486+base.B2i32(v487 != int32(0))))
	goto L1
L25:
	;
	if v43 == int32(2147483647) {
		v499 = v28
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	if v319 != 0 {
		goto L43
	} else {
		goto L44
	}
L28:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	if v166 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v481 = float64(0)
	goto L24
L30:
	;
	goto L31
L31:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
	v172 = v170 - v166
	switch v166 - int32(1) {
	case 0:
		goto L34
	case 1:
		goto L35
	case 2:
		goto L36
	case 3:
		goto L37
	case 4:
		goto L38
	case 5:
		goto L39
	case 6:
		goto L40
	default:
		v307 = int64(-1)
		goto L33
	}
L32:
	;
	v311 = F__ma_search_pos(m, l0, l1, l2, v310, l4)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L3
	} else {
		goto L41
	}
L33:
	;
	v310 = v307
	goto L32
L34:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v307 = base.I64_extend_i32_u(v303 * v304)
	goto L33
L35:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 1, 1))))
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v310 = base.I64_extend_i32_u(v294 * (v295 | v296<<(uint(int32(8))%32)))
	goto L32
L36:
	;
	v282 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v283 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 1))))
	v284 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 1, 1))))
	v288 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v310 = v282 * (v283 | v284<<(uint(int64(8))%64) | v288<<(uint(int64(16))%64))
	goto L32
L37:
	;
	v266 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v267 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 3, 1))))
	v268 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 1))))
	v272 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 1, 1))))
	v276 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v310 = v266 * (v267 | v268<<(uint(int64(8))%64) | v272<<(uint(int64(16))%64) | v276<<(uint(int64(24))%64))
	goto L32
L38:
	;
	v245 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v246 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(1))), 0, 4)))
	v257 = int32(8)
	v310 = v245 * (v246<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v251^base.I32_rotr(v251, int32(16)))&int32(-16711936))>>(uint(v257)%32))^base.I32_rotr(v251, v257)))
	goto L32
L39:
	;
	v209 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v210 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))))
	v220 = int64(8)
	v231 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(4))), 0, 2))))
	v310 = v209 * (v210<<(uint(int64(40))%64)&int64(280375465082880) | v210<<(uint(int64(24))%64)&int64(1095216660480) | (v210<<(uint(v220)%64)&int64(4278190080) | int64(base.Ui64(v210)>>(uint(v220)%64))&int64(16711680) | (v231<<(uint(v220)%64)&int64(65280) | int64(base.Ui64(v231<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L32
L40:
	;
	v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))))
	v187 = int64(16)
	v195 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 2))))
	v201 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 6, 1))))
	v310 = v177 * (v178<<(uint(int64(48))%64)&int64(71776119061217280) | (v178<<(uint(int64(32))%64)&int64(280375465082880) | v178<<(uint(v187)%64)&int64(1095216660480)) | (v178&int64(4278190080) | v195<<(uint(v187)%64)&int64(16711680) | (v201 | v195&int64(65280))))
	goto L32
L41:
	;
	if base.F64_lt(v311, float64(0)) == int32(0) {
		v481 = v311
		goto L24
	} else {
		goto L42
	}
L42:
	;
	v499 = v311
	goto L1
L43:
	;
	v320 = float64(1)
	goto L45
L44:
	;
	v320 = float64(0)
	goto L45
L45:
	;
	if l2&int32(1) == int32(0) {
		v481 = v320
		goto L24
	} else {
		goto L46
	}
L46:
	;
	if v319 == int32(0) {
		v481 = v320
		goto L24
	} else {
		goto L47
	}
L47:
	;
	if l2&int32(262530) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 42, 2))))
	if v331&int32(17) == int32(1) {
		v481 = v320
		goto L24
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
	v338 = v336 - v319
	switch v319 - int32(1) {
	case 0:
		goto L54
	case 1:
		goto L55
	case 2:
		goto L56
	case 3:
		goto L57
	case 4:
		goto L58
	case 5:
		goto L59
	case 6:
		goto L60
	default:
		v473 = int64(-1)
		goto L53
	}
L51:
	;
	goto L50
L52:
	;
	v477 = F__ma_search_pos(m, l0, l1, l2, v476, l4)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L3
	} else {
		goto L61
	}
L53:
	;
	v476 = v473
	goto L52
L54:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	v473 = base.I64_extend_i32_u(v469 * v470)
	goto L53
L55:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	v476 = base.I64_extend_i32_u(v460 * (v461 | v462<<(uint(int32(8))%32)))
	goto L52
L56:
	;
	v448 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v449 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 2, 1))))
	v450 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
	v454 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	v476 = v448 * (v449 | v450<<(uint(int64(8))%64) | v454<<(uint(int64(16))%64))
	goto L52
L57:
	;
	v432 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v433 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 3, 1))))
	v434 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 2, 1))))
	v438 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
	v442 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	v476 = v432 * (v433 | v434<<(uint(int64(8))%64) | v438<<(uint(int64(16))%64) | v442<<(uint(int64(24))%64))
	goto L52
L58:
	;
	v411 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v412 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(1))), 0, 4)))
	v423 = int32(8)
	v476 = v411 * (v412<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v417^base.I32_rotr(v417, int32(16)))&int32(-16711936))>>(uint(v423)%32))^base.I32_rotr(v417, v423)))
	goto L52
L59:
	;
	v375 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v376 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4))))
	v386 = int64(8)
	v397 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(4))), 0, 2))))
	v476 = v375 * (v376<<(uint(int64(40))%64)&int64(280375465082880) | v376<<(uint(int64(24))%64)&int64(1095216660480) | (v376<<(uint(v386)%64)&int64(4278190080) | int64(base.Ui64(v376)>>(uint(v386)%64))&int64(16711680) | (v397<<(uint(v386)%64)&int64(65280) | int64(base.Ui64(v397<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L52
L60:
	;
	v343 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v344 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4))))
	v353 = int64(16)
	v361 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 4, 2))))
	v367 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 6, 1))))
	v476 = v343 * (v344<<(uint(int64(48))%64)&int64(71776119061217280) | (v344<<(uint(int64(32))%64)&int64(280375465082880) | v344<<(uint(v353)%64)&int64(1095216660480)) | (v344&int64(4278190080) | v361<<(uint(v353)%64)&int64(16711680) | (v367 | v361&int64(65280))))
	goto L52
L61:
	;
	if base.F64_lt(v477, float64(0)) != 0 {
		v499 = v477
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v481 = v477
	goto L24
}
func F__ma_state_info_write(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	v3 = int32(0)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1358, 1))))
	if v5&int32(1) == v3 {
		v11 = l1 & int32(4)
		if v11 != 0 {
			v14 = F___pthread_mutex_lock(m, l0+int32(1672))
			mBase = m.M
		} else {
		}
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
		if v15 == int32(0) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
			if v19 != int32(1) {
			} else {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001370, 0, 1))))
				if v23 != 0 {
				} else {
					v27 = int32(27395174)
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
					v32 = v28*int32(1048800) + int32(20053408)
					v33 = F___pthread_mutex_lock(m, v32)
					mBase = m.M
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
					if v35 != v28 {
						v38 = v32
						for {
							v40 = F___pthread_mutex_unlock(m, v38)
							mBase = m.M
							v41 = int32(27395174)
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
							v46 = v42*int32(1048800) + int32(20053408)
							v47 = F___pthread_mutex_lock(m, v46)
							mBase = m.M
							v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
							if v42 != v49 {
								v38 = v46
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
					v60 = F___pthread_mutex_unlock(m, v57+int32(1048704))
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 8))) = v55
				}
			}
		}
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
		v63 = F__ma_state_info_write_sub(m, v62, l0, l1)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			return int32(0)
		} else {
			if v11 != 0 {
				v69 = F___pthread_mutex_unlock(m, l0+int32(1672))
				mBase = m.M
			} else {
			}
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1534, 1))) = uint8(base.B2i32(v70 != int32(0)))
			v74 = v63
			return v74
		}
	} else {
		v74 = v3
		return v74
	}
}
func F__ma_sync_table_files(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v6 = F_my_sync(m, v4, int32(16))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v17 = int32(1)
			return v17
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1396, 4)))
			v13 = F_my_sync(m, v11, int32(16))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v17 = base.B2i32(v13 != int32(0))
				return v17
			}
		}
	}
}
func F__ma_tmp_disable_logging_for_table(m *base.Module, l0 int32, l1 int32) {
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
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
	if v10 == int32(0) {
		if l1 != 0 {
			v18 = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v18
			v21 = v7 + int32(46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v21
			v34 = F_translog_write_record(m, v7+int32(8), int32(37), int32(27396200), l0, v18, int32(3), v7+int32(16), v21, int32(0))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				v36 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))) = uint8(v36)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 8))) = v39
				v51 = int32(136)
				v42, v42__h, v46, v46__h, v50, v50__h = base.Simd_p_fx401(m, v38, v9, v36, v51)
				v53 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v53)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9 + v51
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v58 == v36 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(27396200)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1484, 4))) = int32(1)
				F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v9)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return
				} else {
					v72 = v9 + int32(1388)
					F_pagecache_file_set_null_hooks(m, v72)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1212)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1213)
					v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
					if v79 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1214)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1215)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1285)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
						if v88&int32(2048) != 0 {
							v91 = int32(1286)
						} else {
							v91 = int32(1261)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = v91
						v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
						if v93 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1262)
						}
					}
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 956, 1))))
					if v98&int32(1) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1240)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1244)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1245)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = int32(1243)
					} else {
					}
					v110 = v9 + int32(1880)
					F_pagecache_file_set_null_hooks(m, v110)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1212)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4))) = int32(1213)
					v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
					if v117 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = int32(1214)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1215)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1216)
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
						if v126&int32(2048) != 0 {
							v129 = int32(1217)
						} else {
							v129 = int32(1218)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = v129
						v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
						if v131 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1219)
						} else {
						}
					}
					m.G0 = v7 + int32(48)
					return
				}
			}
		} else {
			v36 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))) = uint8(v36)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 8))) = v39
			v51 = int32(136)
			v42, v42__h, v46, v46__h, v50, v50__h = base.Simd_p_fx401(m, v38, v9, v36, v51)
			v53 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v53)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9 + v51
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v58 == v36 {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(27396200)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1484, 4))) = int32(1)
			F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v9)
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				return
			} else {
				v72 = v9 + int32(1388)
				F_pagecache_file_set_null_hooks(m, v72)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1212)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4))) = v9
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1213)
				v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
				if v79 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1214)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1215)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1285)
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
					if v88&int32(2048) != 0 {
						v91 = int32(1286)
					} else {
						v91 = int32(1261)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = v91
					v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
					if v93 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1262)
					}
				}
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 956, 1))))
				if v98&int32(1) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1240)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1244)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1245)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = int32(1243)
				} else {
				}
				v110 = v9 + int32(1880)
				F_pagecache_file_set_null_hooks(m, v110)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1212)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4))) = v9
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4))) = int32(1213)
				v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
				if v117 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = int32(1214)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1215)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1216)
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
					if v126&int32(2048) != 0 {
						v129 = int32(1217)
					} else {
						v129 = int32(1218)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = v129
					v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
					if v131 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1219)
					} else {
					}
				}
				m.G0 = v7 + int32(48)
				return
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1480, 4)))
		if v13 != int32(3) {
			if l1 != 0 {
				v18 = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v18
				v21 = v7 + int32(46)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v21
				v34 = F_translog_write_record(m, v7+int32(8), int32(37), int32(27396200), l0, v18, int32(3), v7+int32(16), v21, int32(0))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					v36 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))) = uint8(v36)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 8))) = v39
					v51 = int32(136)
					v42, v42__h, v46, v46__h, v50, v50__h = base.Simd_p_fx401(m, v38, v9, v36, v51)
					v53 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v53)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9 + v51
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v58 == v36 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(27396200)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1484, 4))) = int32(1)
					F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v9)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return
					} else {
						v72 = v9 + int32(1388)
						F_pagecache_file_set_null_hooks(m, v72)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1212)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1213)
						v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
						if v79 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1214)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1215)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1285)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
							if v88&int32(2048) != 0 {
								v91 = int32(1286)
							} else {
								v91 = int32(1261)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = v91
							v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
							if v93 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1262)
							}
						}
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 956, 1))))
						if v98&int32(1) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1240)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1244)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1245)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = int32(1243)
						} else {
						}
						v110 = v9 + int32(1880)
						F_pagecache_file_set_null_hooks(m, v110)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1212)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4))) = int32(1213)
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
						if v117 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = int32(1214)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1215)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1216)
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
							if v126&int32(2048) != 0 {
								v129 = int32(1217)
							} else {
								v129 = int32(1218)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = v129
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
							if v131 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1219)
							} else {
							}
						}
						m.G0 = v7 + int32(48)
						return
					}
				}
			} else {
				v36 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))) = uint8(v36)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 8))) = v39
				v51 = int32(136)
				v42, v42__h, v46, v46__h, v50, v50__h = base.Simd_p_fx401(m, v38, v9, v36, v51)
				v53 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v53)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9 + v51
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v58 == v36 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(27396200)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1484, 4))) = int32(1)
				F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v9)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return
				} else {
					v72 = v9 + int32(1388)
					F_pagecache_file_set_null_hooks(m, v72)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1212)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1213)
					v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
					if v79 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1214)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1215)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1285)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
						if v88&int32(2048) != 0 {
							v91 = int32(1286)
						} else {
							v91 = int32(1261)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = v91
						v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
						if v93 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1262)
						}
					}
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 956, 1))))
					if v98&int32(1) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1240)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1244)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1245)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = int32(1243)
					} else {
					}
					v110 = v9 + int32(1880)
					F_pagecache_file_set_null_hooks(m, v110)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1212)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4))) = int32(1213)
					v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
					if v117 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = int32(1214)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1215)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1216)
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
						if v126&int32(2048) != 0 {
							v129 = int32(1217)
						} else {
							v129 = int32(1218)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = v129
						v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
						if v131 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1219)
						} else {
						}
					}
					m.G0 = v7 + int32(48)
					return
				}
			}
		} else {
			v16 = F__ma_bitmap_flush_all(m, v9)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				if l1 != 0 {
					v18 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v18
					v21 = v7 + int32(46)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v21
					v34 = F_translog_write_record(m, v7+int32(8), int32(37), int32(27396200), l0, v18, int32(3), v7+int32(16), v21, int32(0))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						v36 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))) = uint8(v36)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 8))) = v39
						v51 = int32(136)
						v42, v42__h, v46, v46__h, v50, v50__h = base.Simd_p_fx401(m, v38, v9, v36, v51)
						v53 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v53)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9 + v51
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v58 == v36 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(27396200)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1484, 4))) = int32(1)
						F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v9)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return
						} else {
							v72 = v9 + int32(1388)
							F_pagecache_file_set_null_hooks(m, v72)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1212)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4))) = v9
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1213)
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
							if v79 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1214)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1215)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1285)
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
								if v88&int32(2048) != 0 {
									v91 = int32(1286)
								} else {
									v91 = int32(1261)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = v91
								v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
								if v93 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1262)
								}
							}
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 956, 1))))
							if v98&int32(1) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1240)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1244)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1245)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = int32(1243)
							} else {
							}
							v110 = v9 + int32(1880)
							F_pagecache_file_set_null_hooks(m, v110)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1212)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4))) = v9
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4))) = int32(1213)
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
							if v117 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = int32(1214)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1215)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1216)
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
								if v126&int32(2048) != 0 {
									v129 = int32(1217)
								} else {
									v129 = int32(1218)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = v129
								v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
								if v131 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1219)
								} else {
								}
							}
							m.G0 = v7 + int32(48)
							return
						}
					}
				} else {
					v36 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))) = uint8(v36)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 8))) = v39
					v51 = int32(136)
					v42, v42__h, v46, v46__h, v50, v50__h = base.Simd_p_fx401(m, v38, v9, v36, v51)
					v53 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v53)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9 + v51
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v58 == v36 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(27396200)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1484, 4))) = int32(1)
					F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v9)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return
					} else {
						v72 = v9 + int32(1388)
						F_pagecache_file_set_null_hooks(m, v72)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1212)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1213)
						v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
						if v79 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1214)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1215)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1285)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
							if v88&int32(2048) != 0 {
								v91 = int32(1286)
							} else {
								v91 = int32(1261)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = v91
							v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
							if v93 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(1262)
							}
						}
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 956, 1))))
						if v98&int32(1) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = int32(1240)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(1244)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(1245)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = int32(1243)
						} else {
						}
						v110 = v9 + int32(1880)
						F_pagecache_file_set_null_hooks(m, v110)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1212)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4))) = int32(1213)
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1529, 1))))
						if v117 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = int32(1214)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1215)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = int32(1216)
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1356, 4)))
							if v126&int32(2048) != 0 {
								v129 = int32(1217)
							} else {
								v129 = int32(1218)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = v129
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1543, 1))))
							if v131 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = int32(1219)
							} else {
							}
						}
						m.G0 = v7 + int32(48)
						return
					}
				}
			}
		}
	}
}
func F__ma_update_blob_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 840, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 900, 4)))
	if v17 == v5 {
		v65 = v5
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
		v25 = v22
		v28 = v5
		v31 = v17 * int32(12)
		for {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v34 = l3 + v33
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(4))), 0, 4)))
			switch v38 - int32(1) {
			case 0:
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
				v51 = v41
			case 1:
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
				v51 = v42
			case 2:
				v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(2))), 0, 1))))
				v51 = v43 | v46<<(uint(int32(16))%32)
			case 3:
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v51 = v50
			default:
				v51 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(8))), 0, 4))) = v51
			v55 = int32(12)
			v57 = v51 + v28
			v59 = v31 - v55
			if v59 != 0 {
				v25 = v25 + v55
				v28 = v57
				v31 = v59
				continue
			} else {
				break
			}
			break
		}
		v65 = v57
	}
	v70 = v65 + v16
	v72 = v70 + int32(92)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v77 = v13 + int32(12) - v76
	if base.Ui32(v77) <= base.Ui32(v70+int32(32860)) {
		v96 = F_my_malloc(m, v72, int32(65552))
		mBase = m.M
		v99 = m.ExcPending
		if v99 != 0 {
			return int32(0)
		} else {
			if v96 != 0 {
				v107 = v96
				v108 = int32(0)
				v110 = v107 + int32(24)
				v111 = F__ma_rec_pack(m, l0, v110, l3)
				mBase = m.M
				if v111 != 0 {
					v112 = F_update_dynamic_record_2(m, l0, l1, v110, v111)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						return int32(0)
					} else {
						v115 = v112
						if v108 != 0 {
							v119 = v115
							m.G0 = v13 + int32(16)
							return v119
						} else {
							F_my_free(m, v107)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								return int32(0)
							} else {
								v119 = v115
								m.G0 = v13 + int32(16)
								return v119
							}
						}
					}
				} else {
					v115 = int32(1)
					if v108 != 0 {
						v119 = v115
						m.G0 = v13 + int32(16)
						return v119
					} else {
						F_my_free(m, v107)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							v119 = v115
							m.G0 = v13 + int32(16)
							return v119
						}
					}
				}
			} else {
				v100 = m.G1
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(128)
				v119 = int32(1)
				m.G0 = v13 + int32(16)
				return v119
			}
		}
	} else {
		if base.B2i32(base.Ui32(v77) <= base.Ui32(v70+int32(65628)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v72)) != 0 {
			v96 = F_my_malloc(m, v72, int32(65552))
			mBase = m.M
			v99 = m.ExcPending
			if v99 != 0 {
				return int32(0)
			} else {
				if v96 != 0 {
					v107 = v96
					v108 = int32(0)
					v110 = v107 + int32(24)
					v111 = F__ma_rec_pack(m, l0, v110, l3)
					mBase = m.M
					if v111 != 0 {
						v112 = F_update_dynamic_record_2(m, l0, l1, v110, v111)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return int32(0)
						} else {
							v115 = v112
							if v108 != 0 {
								v119 = v115
								m.G0 = v13 + int32(16)
								return v119
							} else {
								F_my_free(m, v107)
								mBase = m.M
								v117 = m.ExcPending
								if v117 != 0 {
									return int32(0)
								} else {
									v119 = v115
									m.G0 = v13 + int32(16)
									return v119
								}
							}
						}
					} else {
						v115 = int32(1)
						if v108 != 0 {
							v119 = v115
							m.G0 = v13 + int32(16)
							return v119
						} else {
							F_my_free(m, v107)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								return int32(0)
							} else {
								v119 = v115
								m.G0 = v13 + int32(16)
								return v119
							}
						}
					}
				} else {
					v100 = m.G1
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(128)
					v119 = int32(1)
					m.G0 = v13 + int32(16)
					return v119
				}
			}
		} else {
			v91 = v13 - (v70+int32(107))&int32(-16)
			m.G0 = v91
			v107 = v91
			v108 = int32(1)
			v110 = v107 + int32(24)
			v111 = F__ma_rec_pack(m, l0, v110, l3)
			mBase = m.M
			if v111 != 0 {
				v112 = F_update_dynamic_record_2(m, l0, l1, v110, v111)
				mBase = m.M
				v113 = m.ExcPending
				if v113 != 0 {
					return int32(0)
				} else {
					v115 = v112
					if v108 != 0 {
						v119 = v115
						m.G0 = v13 + int32(16)
						return v119
					} else {
						F_my_free(m, v107)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							v119 = v115
							m.G0 = v13 + int32(16)
							return v119
						}
					}
				}
			} else {
				v115 = int32(1)
				if v108 != 0 {
					v119 = v115
					m.G0 = v13 + int32(16)
					return v119
				} else {
					F_my_free(m, v107)
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						return int32(0)
					} else {
						v119 = v115
						m.G0 = v13 + int32(16)
						return v119
					}
				}
			}
		}
	}
}
func F__ma_update_static_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 836, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1320, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l3, v8, l1, int32(4))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v11 != int32(0))
	}
}
func F__ma_write_flags_callback(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
		v7 = (v3 | int32(-33)) & l1
	} else {
		v7 = l1
	}
	return v7
}
func F_ma_checkpoint_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v2 = int32(0)
	v4 = int32(1)
	v5 = int32(18545412)
	v8 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 4, 2))) = uint16(v8)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v2
	v15 = F_pthread_mutex_init(m, v10, v2)
	mBase = m.M
	if v15 != 0 {
		v23 = v4
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 12, 4)))
		v17 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v17
		v19 = F_pthread_cond_init(m, v16)
		mBase = m.M
		v23 = base.B2i32(v19 != v17)
	}
	if v23 != 0 {
		v39 = v4
		return v39
	} else {
		if l0 != 0 {
			v24 = int32(0)
			v28 = F___wrap_pthread_create(m, int32(18545412), v24, int32(1353), l0)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v28 == int32(0) {
					v39 = v24
				} else {
					v35 = v28
					v37 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545416, 0, 1))) = uint8(v37)
					v39 = v35
				}
				return v39
			}
		} else {
			v35 = v2
			v37 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545416, 0, 1))) = uint8(v37)
			v39 = v35
			return v39
		}
	}
}
func F_ma_control_file_write_and_force(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v3 int64
	_ = v3
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	v1 = l0
	v3 = l2
	v4 = l3
	v12 = m.G0
	v14 = v12 - int32(704)
	m.G0 = v14
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001344, 0, 8)))
	v18 = int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
	if v20 < int32(0) {
		v128 = v18
		m.G0 = v14 + int32(704)
		return v128
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001352, 0, 4)))
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001360, 0, 8)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 213, 1))) = uint8(v4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 4))) = l1
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 207, 4))) = uint32(v3)
		v30 = int64(32)
		v31 = int64(base.Ui64(v3) >> (uint(v30) % 64))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 211, 2))) = uint16(v31)
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 199, 4))) = uint32(v1)
		v35 = int64(base.Ui64(v1) >> (uint(int64(48)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 198, 1))) = uint8(v35)
		v38 = int64(base.Ui64(v1) >> (uint(v30) % 64))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 2))) = uint16(v38)
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4)))
		if base.Ui32(int32(23)) <= base.Ui32(v46) {
			v50 = v46 - int32(22)
			if v50 != 0 {
				base.MemoryFill(m, v14+int32(214), int32(0), v50)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v50
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001372, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v57 + v46
			v66 = F_my_snprintf(m, v14+int32(32), int32(150), int32(8429653), v14+int32(16))
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v14 + int32(32)
				F_my_printf_error(m, int32(168), int32(8515297), int32(2048), v14)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return int32(0)
				} else {
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4)))
					v87 = v79 - int32(4)
					v88 = F_crc32_z(m, int32(0), v14+int32(192)|int32(4), v87)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4))) = v88
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4)))
					v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 19001372, 0, 4))))
					v99 = F_my_pwrite(m, v91, v14+int32(192), v95, v97, int32(18))
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						return int32(0)
					} else {
						if v99 != 0 {
							v128 = v18
							m.G0 = v14 + int32(704)
							return v128
						} else {
							v106 = int32(0)
							if base.B2i32(l1 == v24)&base.B2i32(v1 == v17)&base.B2i32(v3 == v26)&base.B2i32(v4 != v106) == v106 {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
								v114 = F_my_sync(m, v112, int32(16))
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									return int32(0)
								} else {
									if v114 != 0 {
										v128 = v18
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001352, 0, 4))) = l1
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001344, 0, 8))) = v1
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001360, 0, 8))) = v3
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001368, 0, 1))) = uint8(v4)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4))) = int32(22)
										v128 = int32(0)
									}
									m.G0 = v14 + int32(704)
									return v128
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001352, 0, 4))) = l1
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001344, 0, 8))) = v1
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001360, 0, 8))) = v3
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001368, 0, 1))) = uint8(v4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4))) = int32(22)
								v128 = int32(0)
								m.G0 = v14 + int32(704)
								return v128
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4))) = int32(22)
			v87 = int32(18)
			v88 = F_crc32_z(m, int32(0), v14+int32(192)|int32(4), v87)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4))) = v88
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4)))
			v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 19001372, 0, 4))))
			v99 = F_my_pwrite(m, v91, v14+int32(192), v95, v97, int32(18))
			mBase = m.M
			v100 = m.ExcPending
			if v100 != 0 {
				return int32(0)
			} else {
				if v99 != 0 {
					v128 = v18
					m.G0 = v14 + int32(704)
					return v128
				} else {
					v106 = int32(0)
					if base.B2i32(l1 == v24)&base.B2i32(v1 == v17)&base.B2i32(v3 == v26)&base.B2i32(v4 != v106) == v106 {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
						v114 = F_my_sync(m, v112, int32(16))
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							return int32(0)
						} else {
							if v114 != 0 {
								v128 = v18
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001352, 0, 4))) = l1
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001344, 0, 8))) = v1
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001360, 0, 8))) = v3
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001368, 0, 1))) = uint8(v4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4))) = int32(22)
								v128 = int32(0)
							}
							m.G0 = v14 + int32(704)
							return v128
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001352, 0, 4))) = l1
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001344, 0, 8))) = v1
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001360, 0, 8))) = v3
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001368, 0, 1))) = uint8(v4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001376, 0, 4))) = int32(22)
						v128 = int32(0)
						m.G0 = v14 + int32(704)
						return v128
					}
				}
			}
		}
	}
}
func F_ma_crypt_data_post_read_hook(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if l0 == int32(0) {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1464, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 1))))
		if base.Ui32(v27&int32(7)) < base.Ui32(int32(3)) {
			v32 = int32(12)
		} else {
			v32 = int32(8)
		}
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v32)), 0, 4)))
		v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(2))), 0, 1))))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 4))))
		v40 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2128, 4)))
		v43 = v42 + v32
		if v43 != 0 {
			base.MemoryCopy(m, v41, v24, v43)
		} else {
		}
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2132, 4)))
		v48 = v23 - v43 - int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v48
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 120, 4)))
		v61 = F_encryption_scheme_decrypt(m, v43+v24, v48, v43+v41, v18+int32(28), v45, v34, v54, v38, v37<<(uint(int64(48))%64)|v40<<(uint(int64(32))%64)|v39)
		mBase = m.M
		v64 = m.ExcPending
		if v64 != 0 {
			return int32(0)
		} else {
			if v61 == int32(0) {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
				if v68 == v48 {
					v92 = int32(0)
					v94 = int32(4)
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v23-v94)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v23-v94)), 0, 4))) = v99
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v32)), 0, 4))) = int32(0)
					v104 = v92
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					if v116 == int32(0) {
						if v104 == int32(0) {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
							if base.Ui32(int32(-2)) <= base.Ui32(v138) {
								if v138 != int32(-1) {
									v155 = F__my_thread_var(m)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
									v167 = int32(1)
								} else {
									v167 = int32(0)
								}
							} else {
								v144 = int32(-3)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v148 = F_crc32_z(m, v145, v132, v134-int32(4))
								mBase = m.M
								if base.Ui32(v144) <= base.Ui32(v148) {
									v151 = v144
								} else {
									v151 = v148
								}
								if v151 != v138 {
									v155 = F__my_thread_var(m)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
									v167 = int32(1)
								} else {
									v167 = int32(0)
								}
							}
						} else {
							v167 = int32(1)
						}
						m.G0 = v18 + int32(32)
						return v167
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2132, 4)))
						v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 124, 1))))
						if v124 != 0 {
							if v104 == int32(0) {
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
								if base.Ui32(int32(-2)) <= base.Ui32(v138) {
									if v138 != int32(-1) {
										v155 = F__my_thread_var(m)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
										v167 = int32(1)
									} else {
										v167 = int32(0)
									}
								} else {
									v144 = int32(-3)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v148 = F_crc32_z(m, v145, v132, v134-int32(4))
									mBase = m.M
									if base.Ui32(v144) <= base.Ui32(v148) {
										v151 = v144
									} else {
										v151 = v148
									}
									if v151 != v138 {
										v155 = F__my_thread_var(m)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
										v167 = int32(1)
									} else {
										v167 = int32(0)
									}
								}
							} else {
								v167 = int32(1)
							}
							m.G0 = v18 + int32(32)
							return v167
						} else {
							F_my_free(m, v121)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								return int32(0)
							} else {
								if v104 == int32(0) {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
									if base.Ui32(int32(-2)) <= base.Ui32(v138) {
										if v138 != int32(-1) {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									} else {
										v144 = int32(-3)
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v148 = F_crc32_z(m, v145, v132, v134-int32(4))
										mBase = m.M
										if base.Ui32(v144) <= base.Ui32(v148) {
											v151 = v144
										} else {
											v151 = v148
										}
										if v151 != v138 {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									}
								} else {
									v167 = int32(1)
								}
								m.G0 = v18 + int32(32)
								return v167
							}
						}
					}
				} else {
					if v61 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = int32(0)
					} else {
					}
					v73 = m.G1
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(192)
					v79 = int32(1)
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1548, 1))))
					if v80 != 0 {
						v92 = v79
						v94 = int32(4)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v23-v94)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v23-v94)), 0, 4))) = v99
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v32)), 0, 4))) = int32(0)
						v104 = v92
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						if v116 == int32(0) {
							if v104 == int32(0) {
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
								if base.Ui32(int32(-2)) <= base.Ui32(v138) {
									if v138 != int32(-1) {
										v155 = F__my_thread_var(m)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
										v167 = int32(1)
									} else {
										v167 = int32(0)
									}
								} else {
									v144 = int32(-3)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v148 = F_crc32_z(m, v145, v132, v134-int32(4))
									mBase = m.M
									if base.Ui32(v144) <= base.Ui32(v148) {
										v151 = v144
									} else {
										v151 = v148
									}
									if v151 != v138 {
										v155 = F__my_thread_var(m)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
										v167 = int32(1)
									} else {
										v167 = int32(0)
									}
								}
							} else {
								v167 = int32(1)
							}
							m.G0 = v18 + int32(32)
							return v167
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2132, 4)))
							v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 124, 1))))
							if v124 != 0 {
								if v104 == int32(0) {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
									if base.Ui32(int32(-2)) <= base.Ui32(v138) {
										if v138 != int32(-1) {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									} else {
										v144 = int32(-3)
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v148 = F_crc32_z(m, v145, v132, v134-int32(4))
										mBase = m.M
										if base.Ui32(v144) <= base.Ui32(v148) {
											v151 = v144
										} else {
											v151 = v148
										}
										if v151 != v138 {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									}
								} else {
									v167 = int32(1)
								}
								m.G0 = v18 + int32(32)
								return v167
							} else {
								F_my_free(m, v121)
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									return int32(0)
								} else {
									if v104 == int32(0) {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
										if base.Ui32(int32(-2)) <= base.Ui32(v138) {
											if v138 != int32(-1) {
												v155 = F__my_thread_var(m)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
												v167 = int32(1)
											} else {
												v167 = int32(0)
											}
										} else {
											v144 = int32(-3)
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											v148 = F_crc32_z(m, v145, v132, v134-int32(4))
											mBase = m.M
											if base.Ui32(v144) <= base.Ui32(v148) {
												v151 = v144
											} else {
												v151 = v148
											}
											if v151 != v138 {
												v155 = F__my_thread_var(m)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
												v167 = int32(1)
											} else {
												v167 = int32(0)
											}
										}
									} else {
										v167 = int32(1)
									}
									m.G0 = v18 + int32(32)
									return v167
								}
							}
						}
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1180, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v61
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v84
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v48
						F_my_printf_error(m, int32(192), int32(8431884), int32(4160), v18)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return int32(0)
						} else {
							v92 = v79
							v94 = int32(4)
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v23-v94)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v23-v94)), 0, 4))) = v99
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v32)), 0, 4))) = int32(0)
							v104 = v92
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							if v116 == int32(0) {
								if v104 == int32(0) {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
									if base.Ui32(int32(-2)) <= base.Ui32(v138) {
										if v138 != int32(-1) {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									} else {
										v144 = int32(-3)
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v148 = F_crc32_z(m, v145, v132, v134-int32(4))
										mBase = m.M
										if base.Ui32(v144) <= base.Ui32(v148) {
											v151 = v144
										} else {
											v151 = v148
										}
										if v151 != v138 {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									}
								} else {
									v167 = int32(1)
								}
								m.G0 = v18 + int32(32)
								return v167
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2132, 4)))
								v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 124, 1))))
								if v124 != 0 {
									if v104 == int32(0) {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
										if base.Ui32(int32(-2)) <= base.Ui32(v138) {
											if v138 != int32(-1) {
												v155 = F__my_thread_var(m)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
												v167 = int32(1)
											} else {
												v167 = int32(0)
											}
										} else {
											v144 = int32(-3)
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											v148 = F_crc32_z(m, v145, v132, v134-int32(4))
											mBase = m.M
											if base.Ui32(v144) <= base.Ui32(v148) {
												v151 = v144
											} else {
												v151 = v148
											}
											if v151 != v138 {
												v155 = F__my_thread_var(m)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
												v167 = int32(1)
											} else {
												v167 = int32(0)
											}
										}
									} else {
										v167 = int32(1)
									}
									m.G0 = v18 + int32(32)
									return v167
								} else {
									F_my_free(m, v121)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										if v104 == int32(0) {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
											if base.Ui32(int32(-2)) <= base.Ui32(v138) {
												if v138 != int32(-1) {
													v155 = F__my_thread_var(m)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
													v167 = int32(1)
												} else {
													v167 = int32(0)
												}
											} else {
												v144 = int32(-3)
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												v148 = F_crc32_z(m, v145, v132, v134-int32(4))
												mBase = m.M
												if base.Ui32(v144) <= base.Ui32(v148) {
													v151 = v144
												} else {
													v151 = v148
												}
												if v151 != v138 {
													v155 = F__my_thread_var(m)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
													v167 = int32(1)
												} else {
													v167 = int32(0)
												}
											}
										} else {
											v167 = int32(1)
										}
										m.G0 = v18 + int32(32)
										return v167
									}
								}
							}
						}
					}
				}
			} else {
				if v61 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = int32(0)
				} else {
				}
				v73 = m.G1
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(192)
				v79 = int32(1)
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1548, 1))))
				if v80 != 0 {
					v92 = v79
					v94 = int32(4)
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v23-v94)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v23-v94)), 0, 4))) = v99
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v32)), 0, 4))) = int32(0)
					v104 = v92
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					if v116 == int32(0) {
						if v104 == int32(0) {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
							if base.Ui32(int32(-2)) <= base.Ui32(v138) {
								if v138 != int32(-1) {
									v155 = F__my_thread_var(m)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
									v167 = int32(1)
								} else {
									v167 = int32(0)
								}
							} else {
								v144 = int32(-3)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v148 = F_crc32_z(m, v145, v132, v134-int32(4))
								mBase = m.M
								if base.Ui32(v144) <= base.Ui32(v148) {
									v151 = v144
								} else {
									v151 = v148
								}
								if v151 != v138 {
									v155 = F__my_thread_var(m)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
									v167 = int32(1)
								} else {
									v167 = int32(0)
								}
							}
						} else {
							v167 = int32(1)
						}
						m.G0 = v18 + int32(32)
						return v167
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2132, 4)))
						v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 124, 1))))
						if v124 != 0 {
							if v104 == int32(0) {
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
								if base.Ui32(int32(-2)) <= base.Ui32(v138) {
									if v138 != int32(-1) {
										v155 = F__my_thread_var(m)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
										v167 = int32(1)
									} else {
										v167 = int32(0)
									}
								} else {
									v144 = int32(-3)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v148 = F_crc32_z(m, v145, v132, v134-int32(4))
									mBase = m.M
									if base.Ui32(v144) <= base.Ui32(v148) {
										v151 = v144
									} else {
										v151 = v148
									}
									if v151 != v138 {
										v155 = F__my_thread_var(m)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
										v167 = int32(1)
									} else {
										v167 = int32(0)
									}
								}
							} else {
								v167 = int32(1)
							}
							m.G0 = v18 + int32(32)
							return v167
						} else {
							F_my_free(m, v121)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								return int32(0)
							} else {
								if v104 == int32(0) {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
									if base.Ui32(int32(-2)) <= base.Ui32(v138) {
										if v138 != int32(-1) {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									} else {
										v144 = int32(-3)
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v148 = F_crc32_z(m, v145, v132, v134-int32(4))
										mBase = m.M
										if base.Ui32(v144) <= base.Ui32(v148) {
											v151 = v144
										} else {
											v151 = v148
										}
										if v151 != v138 {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									}
								} else {
									v167 = int32(1)
								}
								m.G0 = v18 + int32(32)
								return v167
							}
						}
					}
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1180, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v61
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v48
					F_my_printf_error(m, int32(192), int32(8431884), int32(4160), v18)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return int32(0)
					} else {
						v92 = v79
						v94 = int32(4)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v23-v94)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v23-v94)), 0, 4))) = v99
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v32)), 0, 4))) = int32(0)
						v104 = v92
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						if v116 == int32(0) {
							if v104 == int32(0) {
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
								if base.Ui32(int32(-2)) <= base.Ui32(v138) {
									if v138 != int32(-1) {
										v155 = F__my_thread_var(m)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
										v167 = int32(1)
									} else {
										v167 = int32(0)
									}
								} else {
									v144 = int32(-3)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v148 = F_crc32_z(m, v145, v132, v134-int32(4))
									mBase = m.M
									if base.Ui32(v144) <= base.Ui32(v148) {
										v151 = v144
									} else {
										v151 = v148
									}
									if v151 != v138 {
										v155 = F__my_thread_var(m)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
										v167 = int32(1)
									} else {
										v167 = int32(0)
									}
								}
							} else {
								v167 = int32(1)
							}
							m.G0 = v18 + int32(32)
							return v167
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2132, 4)))
							v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 124, 1))))
							if v124 != 0 {
								if v104 == int32(0) {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
									if base.Ui32(int32(-2)) <= base.Ui32(v138) {
										if v138 != int32(-1) {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									} else {
										v144 = int32(-3)
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v148 = F_crc32_z(m, v145, v132, v134-int32(4))
										mBase = m.M
										if base.Ui32(v144) <= base.Ui32(v148) {
											v151 = v144
										} else {
											v151 = v148
										}
										if v151 != v138 {
											v155 = F__my_thread_var(m)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
											v167 = int32(1)
										} else {
											v167 = int32(0)
										}
									}
								} else {
									v167 = int32(1)
								}
								m.G0 = v18 + int32(32)
								return v167
							} else {
								F_my_free(m, v121)
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									return int32(0)
								} else {
									if v104 == int32(0) {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
										if base.Ui32(int32(-2)) <= base.Ui32(v138) {
											if v138 != int32(-1) {
												v155 = F__my_thread_var(m)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
												v167 = int32(1)
											} else {
												v167 = int32(0)
											}
										} else {
											v144 = int32(-3)
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											v148 = F_crc32_z(m, v145, v132, v134-int32(4))
											mBase = m.M
											if base.Ui32(v144) <= base.Ui32(v148) {
												v151 = v144
											} else {
												v151 = v148
											}
											if v151 != v138 {
												v155 = F__my_thread_var(m)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
												v167 = int32(1)
											} else {
												v167 = int32(0)
											}
										}
									} else {
										v167 = int32(1)
									}
									m.G0 = v18 + int32(32)
									return v167
								}
							}
						}
					}
				}
			}
		}
	} else {
		v104 = l0
		v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		if v116 == int32(0) {
			if v104 == int32(0) {
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
				if base.Ui32(int32(-2)) <= base.Ui32(v138) {
					if v138 != int32(-1) {
						v155 = F__my_thread_var(m)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
						v167 = int32(1)
					} else {
						v167 = int32(0)
					}
				} else {
					v144 = int32(-3)
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v148 = F_crc32_z(m, v145, v132, v134-int32(4))
					mBase = m.M
					if base.Ui32(v144) <= base.Ui32(v148) {
						v151 = v144
					} else {
						v151 = v148
					}
					if v151 != v138 {
						v155 = F__my_thread_var(m)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
						v167 = int32(1)
					} else {
						v167 = int32(0)
					}
				}
			} else {
				v167 = int32(1)
			}
			m.G0 = v18 + int32(32)
			return v167
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
			v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2132, 4)))
			v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 124, 1))))
			if v124 != 0 {
				if v104 == int32(0) {
					v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
					if base.Ui32(int32(-2)) <= base.Ui32(v138) {
						if v138 != int32(-1) {
							v155 = F__my_thread_var(m)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
							v167 = int32(1)
						} else {
							v167 = int32(0)
						}
					} else {
						v144 = int32(-3)
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v148 = F_crc32_z(m, v145, v132, v134-int32(4))
						mBase = m.M
						if base.Ui32(v144) <= base.Ui32(v148) {
							v151 = v144
						} else {
							v151 = v148
						}
						if v151 != v138 {
							v155 = F__my_thread_var(m)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
							v167 = int32(1)
						} else {
							v167 = int32(0)
						}
					}
				} else {
					v167 = int32(1)
				}
				m.G0 = v18 + int32(32)
				return v167
			} else {
				F_my_free(m, v121)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					return int32(0)
				} else {
					if v104 == int32(0) {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1464, 4)))
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v134-int32(4))), 0, 4)))
						if base.Ui32(int32(-2)) <= base.Ui32(v138) {
							if v138 != int32(-1) {
								v155 = F__my_thread_var(m)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
								v167 = int32(1)
							} else {
								v167 = int32(0)
							}
						} else {
							v144 = int32(-3)
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v148 = F_crc32_z(m, v145, v132, v134-int32(4))
							mBase = m.M
							if base.Ui32(v144) <= base.Ui32(v148) {
								v151 = v144
							} else {
								v151 = v148
							}
							if v151 != v138 {
								v155 = F__my_thread_var(m)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(176)
								v167 = int32(1)
							} else {
								v167 = int32(0)
							}
						}
					} else {
						v167 = int32(1)
					}
					m.G0 = v18 + int32(32)
					return v167
				}
			}
		}
	}
}
func F_ma_crypt_data_pre_write_hook(m *base.Module, l0 int32) int32 {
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v42 int64
	_ = v42
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1464, 4)))
	v22 = F_my_malloc(m, v20, int32(0))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
			v143 = int32(1)
			m.G0 = v17 + int32(16)
			return v143
		} else {
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 992, 1))))
			if v31 == int32(0) {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = int32(19001240)
				v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001240, 0, 8)))
				v42 = v38*int64(6364136223846793005) + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001240, 0, 8))) = v42
				v48 = int32(19001240)
				v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001240, 0, 8)))
				v54 = v50*int64(6364136223846793005) + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001240, 0, 8))) = v54
				v58 = base.I32_wrap_i64(int64(base.Ui64(v54) >> (uint(int64(33)) % 64)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 3, 4))) = v58
				v62 = base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(int64(33))%64))) + v58>>(uint(int32(31))%32)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v62)
				v65 = int32(base.Ui32(v62) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 1))) = uint8(v65)
			} else {
			}
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1464, 4)))
			v76 = v74 - int32(4)
			v78 = int32(-3)
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v80 = F_crc32_z(m, v79, v72, v76)
			mBase = m.M
			if base.Ui32(v78) <= base.Ui32(v80) {
				v83 = v78
			} else {
				v83 = v80
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v76)), 0, 4))) = v83
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v89 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(2))), 0, 1))))
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 3, 4))))
			v92 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 2))))
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2128, 4)))
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 7, 1))))
			v98 = v96 & int32(7)
			if base.Ui32(v98) < base.Ui32(int32(3)) {
				v101 = int32(12)
			} else {
				v101 = int32(8)
			}
			v102 = v93 + v101
			if v102 != 0 {
				base.MemoryCopy(m, v22, v86, v102)
			} else {
			}
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2132, 4)))
			v119 = F_ma_encrypt(m, v19, v105, v86+v102, v102+v22, v20-v102-int32(4), v90, v89<<(uint(int64(48))%64)|v92<<(uint(int64(32))%64)|v91, v17+int32(12))
			mBase = m.M
			v120 = m.ExcPending
			if v120 != 0 {
				return int32(0)
			} else {
				if v119 != 0 {
					v143 = int32(1)
				} else {
					v122 = int32(4)
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v20-v122)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v20-v122)), 0, 4))) = v127
					if base.Ui32(v98) < base.Ui32(int32(3)) {
						v133 = int32(12)
					} else {
						v133 = int32(8)
					}
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v133)), 0, 4))) = v135
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v137
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
					v143 = int32(0)
				}
				m.G0 = v17 + int32(16)
				return v143
			}
		}
	}
}
func F_ma_yield_and_check_if_killed(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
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
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545392, 0, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v5 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = int64(-1)
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1539, 1))))
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(188)
	return int32(1)
L7:
	;
	v22 = l1 * int32(116)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1120, 4)))
	v26 = v22 + v23 + int32(4)
	goto L11
L8:
	;
	goto L9
L9:
	;
	return int32(0)
L10:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1120, 4)))
	v62 = v59 + v22 + int32(4)
	v65 = F___pthread_rwlock_tryrdlock(m, v62)
	mBase = m.M
	if v65 != int32(10) {
		goto L24
	} else {
		goto L25
	}
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v38 = int32(1)
	v42 = v37 & int32(2147483647)
	if v42 != v38 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v49 != 0 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v45 = v37 - v38
	goto L15
L14:
	;
	v45 = int32(0)
	goto L15
L15:
	;
	if v42 != int32(2147483647) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v49 = v45
	goto L18
L17:
	;
	v49 = int32(0)
	goto L18
L18:
	;
	v51 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v37, v49)
	if v51 != v37 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	goto L10
L21:
	;
	v53 = int32(0)
	if base.B2i32(v36 == v53)&base.B2i32(v53 <= v37) != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	F___wasilibc_futex_wake_wasix(m, v26, v42)
	mBase = m.M
	goto L20
L23:
	;
	goto L9
L24:
	;
	goto L23
L25:
	;
	v70 = int32(-100)
	goto L26
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v72 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v85 = F___pthread_rwlock_tryrdlock(m, v62)
	mBase = m.M
	if v85 != int32(10) {
		goto L24
	} else {
		goto L34
	}
L28:
	;
	goto L27
L29:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v75 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v76 = base.AtomicFence(m)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v77 == int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v80 != 0 {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v81 = base.AtomicFence(m)
	v83 = v70 + int32(2)
	if v83 != 0 {
		v70 = v83
		goto L26
	} else {
		goto L33
	}
L33:
	;
	goto L28
L34:
	;
	goto L35
L35:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v92 = int32(2147483647)
	if v91&v92 != v92 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L24
L37:
	;
	v127 = F___pthread_rwlock_tryrdlock(m, v62)
	mBase = m.M
	if v127 == int32(10) {
		goto L35
	} else {
		goto L47
	}
L38:
	;
	goto L39
L39:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v103 = base.AtomicRmwCmpxchg32(m, v62, int32(4), v99, v99+int32(1))
	if v99 != v103 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v105 = int32(-1)
	v107 = base.AtomicRmwCmpxchg32(m, v62, int32(0), v91, v105)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	v110 = F___timedwait(m, v62, v105)
	mBase = m.M
	goto L42
L41:
	;
	goto L40
L42:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v118 = base.AtomicRmwCmpxchg32(m, v62, int32(4), v114, v114-int32(1))
	if v114 != v118 {
		goto L42
	} else {
		goto L44
	}
L43:
	;
	if v110 == int32(0) {
		goto L37
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	if v110 != int32(27) {
		goto L24
	} else {
		goto L46
	}
L46:
	;
	goto L37
L47:
	;
	goto L36
}

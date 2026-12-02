package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_contraction2_weight(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v14 != l1 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v27 = v10 + int32(60)
	if base.Ui32(v27) < base.Ui32(v6+v5*int32(60)) {
		v10 = v27
		goto L4
	} else {
		goto L10
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4))), 0, 4)))
	if v18 != l2 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4)))
	if v22 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	return v10 + int32(24)
L10:
	;
	goto L5
}
func F_my_uca_hash_sort_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v15
	v17 = int32(8)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v24<<(uint(int32(6))%32))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2 + l3
	v36 = F_my_uca_scanner_next_generic(m, v12+v17, v12)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return
L2:
	;
	return
L3:
	;
	if v36 <= int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v41 = v28 & int32(255)
	v43 = int32(base.Ui32(v28) >> (uint(int32(8)) % 32))
	v45 = v36
	goto L5
L5:
	;
	if v45 == v28 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	v57 = int32(0)
	goto L10
L8:
	;
	v129 = v45
	goto L9
L9:
	;
	v138 = int32(base.Ui32(v129) >> (uint(int32(8)) % 32))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v139 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L10:
	;
	v66 = F_my_uca_scanner_next_generic(m, v12+int32(8), v12)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L12
	}
L11:
	;
	v77 = v57 ^ int32(-1)
	goto L15
L12:
	;
	if v66 <= int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v66 == v28 {
		v57 = v57 + int32(1)
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v84 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v129 = v66
	goto L9
L17:
	;
	v127 = v77 + int32(1)
	if v127 != 0 {
		v77 = v127
		goto L15
	} else {
		goto L25
	}
L18:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110 + int32(3)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v110+v114&int32(63))*v41 + v114<<(uint(int32(8))%32) ^ v114
	goto L17
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v87 + int32(3)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v87+v91&int32(63))*v43 + v91<<(uint(int32(8))%32) ^ v91
	goto L18
L20:
	;
	goto L21
L21:
	;
	m.T0[v84].(func(*base.Module, int32, int32))(m, l0, v43)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v103 == int32(0) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	m.T0[v103].(func(*base.Module, int32, int32))(m, l0, v41)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	goto L16
L26:
	;
	v189 = F_my_uca_scanner_next_generic(m, v12+int32(8), v12)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L2
	} else {
		goto L34
	}
L27:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v168 + int32(3)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v168+v172&int32(63))*(v129&int32(255)) + v172<<(uint(int32(8))%32) ^ v172
	goto L26
L28:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v142 + int32(3)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v142+v146&int32(63))*v138 + v146<<(uint(int32(8))%32) ^ v146
	goto L27
L29:
	;
	goto L30
L30:
	;
	m.T0[v139].(func(*base.Module, int32, int32))(m, l0, v138)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v158 == int32(0) {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	m.T0[v158].(func(*base.Module, int32, int32))(m, l0, v129&int32(255))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	if int32(0) < v189 {
		v45 = v189
		goto L5
	} else {
		goto L35
	}
L35:
	;
	goto L6
}
func F_my_uca_hash_sort_nopad_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v17
	v21 = F_my_uca_scanner_next_ucs2(m, v9+int32(8), v9)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if int32(0) < v21 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v21
	goto L6
L4:
	;
	goto L5
L5:
	;
	m.G0 = v9 + int32(32)
	return
L6:
	;
	v32 = int32(base.Ui32(v27) >> (uint(int32(8)) % 32))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v33 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L5
L8:
	;
	v83 = F_my_uca_scanner_next_ucs2(m, v9+int32(8), v9)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L16
	}
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v62 + int32(3)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v62+v66&int32(63))*(v27&int32(255)) + v66<<(uint(int32(8))%32) ^ v66
	goto L8
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v36 + int32(3)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v36+v40&int32(63))*v32 + v40<<(uint(int32(8))%32) ^ v40
	goto L9
L11:
	;
	goto L12
L12:
	;
	m.T0[v33].(func(*base.Module, int32, int32))(m, l0, v32)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v52 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	m.T0[v52].(func(*base.Module, int32, int32))(m, l0, v27&int32(255))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	if int32(0) < v83 {
		v27 = v83
		goto L6
	} else {
		goto L17
	}
L17:
	;
	goto L7
}
func F_my_uca_level_booster_populate(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v102 int32
	_ = v102
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v121, v121__h uint64
	_, _ = v121, v121__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v166, v166__h uint64
	_, _ = v166, v166__h
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v179 int32
	_ = v179
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v217 int32
	_ = v217
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v383 int32
	_ = v383
	var v416 int32
	_ = v416
	var v426 int32
	_ = v426
	var v436 int32
	_ = v436
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v628 int32
	_ = v628
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v741 int32
	_ = v741
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v812 int32
	_ = v812
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v823 int32
	_ = v823
	var v830 int32
	_ = v830
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v887 int32
	_ = v887
	var v897 int32
	_ = v897
	var v905 int32
	_ = v905
	var v924, v924__h uint64
	_, _ = v924, v924__h
	var v925, v925__h uint64
	_, _ = v925, v925__h
	var v930, v930__h uint64
	_, _ = v930, v930__h
	var v931, v931__h uint64
	_, _ = v931, v931__h
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v942 int32
	_ = v942
	var v947 int32
	_ = v947
	var v952, v952__h uint64
	_, _ = v952, v952__h
	var v973, v973__h uint64
	_, _ = v973, v973__h
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1118 int32
	_ = v1118
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1131 int32
	_ = v1131
	v4 = int32(0)
	v30 = m.G0
	v32 = v30 - int32(16)
	m.G0 = v32
	v39 = l0 + int32(917506)
	v40 = v4
	goto L1
L1:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v74 = v68 + v40*v70<<(uint(int32(1))%32)
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
	if v75 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v101, v101__h = 0xfffbfffafff9fff8, 0xfffffffefffdfffc
	v102 = int32(0)
	base.Simd_p_v128_store(m, l0+int32(918000), v102, v101, v101__h)
	v106, v106__h = 0xfff3fff2fff1fff0, 0xfff7fff6fff5fff4
	base.Simd_p_v128_store(m, l0+int32(917984), v102, v106, v106__h)
	v111, v111__h = 0xffebffeaffe9ffe8, 0xffefffeeffedffec
	base.Simd_p_v128_store(m, l0+int32(917968), v102, v111, v111__h)
	v116, v116__h = 0xffe3ffe2ffe1ffe0, 0xffe7ffe6ffe5ffe4
	base.Simd_p_v128_store(m, l0+int32(917952), v102, v116, v116__h)
	v121, v121__h = 0xffdbffdaffd9ffd8, 0xffdfffdeffddffdc
	base.Simd_p_v128_store(m, l0+int32(917936), v102, v121, v121__h)
	v126, v126__h = 0xffd3ffd2ffd1ffd0, 0xffd7ffd6ffd5ffd4
	base.Simd_p_v128_store(m, l0+int32(917920), v102, v126, v126__h)
	v131, v131__h = 0xffcbffcaffc9ffc8, 0xffcfffceffcdffcc
	base.Simd_p_v128_store(m, l0+int32(917904), v102, v131, v131__h)
	v136, v136__h = 0xffc3ffc2ffc1ffc0, 0xffc7ffc6ffc5ffc4
	base.Simd_p_v128_store(m, l0+int32(917888), v102, v136, v136__h)
	v141, v141__h = 0xffbbffbaffb9ffb8, 0xffbfffbeffbdffbc
	base.Simd_p_v128_store(m, l0+int32(917872), v102, v141, v141__h)
	v146, v146__h = 0xffb3ffb2ffb1ffb0, 0xffb7ffb6ffb5ffb4
	base.Simd_p_v128_store(m, l0+int32(917856), v102, v146, v146__h)
	v151, v151__h = 0xffabffaaffa9ffa8, 0xffafffaeffadffac
	base.Simd_p_v128_store(m, l0+int32(917840), v102, v151, v151__h)
	v156, v156__h = 0xffa3ffa2ffa1ffa0, 0xffa7ffa6ffa5ffa4
	base.Simd_p_v128_store(m, l0+int32(917824), v102, v156, v156__h)
	v161, v161__h = 0xff9bff9aff99ff98, 0xff9fff9eff9dff9c
	base.Simd_p_v128_store(m, l0+int32(917808), v102, v161, v161__h)
	v166, v166__h = 0xff93ff92ff91ff90, 0xff97ff96ff95ff94
	base.Simd_p_v128_store(m, l0+int32(917792), v102, v166, v166__h)
	v171, v171__h = 0xff8bff8aff89ff88, 0xff8fff8eff8dff8c
	base.Simd_p_v128_store(m, l0+int32(917776), v102, v171, v171__h)
	v176, v176__h = 0xff83ff82ff81ff80, 0xff87ff86ff85ff84
	base.Simd_p_v128_store(m, l0+int32(917760), v102, v176, v176__h)
	v179 = int32(2)
	v200 = v4
	v202 = l0 - v179
	v203 = l0 + v179
	v204 = v4
	goto L10
L3:
	;
	v77 = v4
	goto L5
L4:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
	v77 = v76
	goto L5
L5:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39-int32(2))), 0, 2))) = uint16(v77)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v83 = int32(1)
	v88 = v80 + v82*(v40+v83)<<(uint(v83)%32)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 2))))
	if v89 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v91 = v4
	goto L8
L7:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))))
	v91 = v90
	goto L8
L8:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v91)
	v96 = v40 + int32(2)
	if v96 != int32(128) {
		v39 = v39 + int32(4)
		v40 = v96
		goto L1
	} else {
		goto L9
	}
L9:
	;
	goto L2
L10:
	;
	v217 = int32(0)
	v228 = v217
	v231 = v203
	v235 = v217
	v239 = v202
	goto L12
L11:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v646 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L12:
	;
	v250 = l0 + v200*int32(2560) + v228*int32(10)
	if int32(0) <= base.I32_extend8_s(v228|v200) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v638 = int32(2560)
	v643 = v200 + int32(1)
	if v643 != int32(256) {
		v200 = v643
		v202 = v202 + v638
		v203 = v203 + v638
		v204 = v204 + int32(2)
		goto L10
	} else {
		goto L48
	}
L14:
	;
	v628 = int32(10)
	v633 = v228 + int32(1)
	if v633 != int32(256) {
		v228 = v633
		v231 = v231 + v628
		v235 = v235 + int32(2)
		v239 = v239 + v628
		goto L12
	} else {
		goto L47
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = int32(-65536)
	goto L14
L16:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))))
	v259 = v204 * v258
	v265 = v256 + v259
	v267 = v239
	v268 = int32(-6)
	v269 = v231
	goto L19
L17:
	;
	goto L18
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 7, 1))) = uint8(v228)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))) = uint8(v200)
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 20, 4)))
	v466 = m.T0[v465].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v32+int32(8), v32+int32(6), v32+int32(8))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L36
	} else {
		goto L37
	}
L19:
	;
	v291 = int32(2)
	v296 = v267 + v291
	v297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 2))))
	if v297 != 0 {
		v265 = v265 + v291
		v267 = v296
		v268 = v268 + int32(1)
		v269 = v269 + v291
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v300 = v235 * v258
	v309 = v256 + v300
	v310 = v268
	goto L22
L21:
	;
	goto L20
L22:
	;
	v336 = v310 + int32(1)
	v337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 2))))
	if v337 != 0 {
		v309 = v309 + int32(2)
		v310 = v336
		goto L22
	} else {
		goto L24
	}
L23:
	;
	if base.Ui32(v336) <= base.Ui32(int32(-7)) {
		goto L15
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	v346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v200*v258<<(uint(int32(1))%32))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 2))) = uint16(v346)
	if v346 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v355 = int32(0)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v416 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v228*v258<<(uint(int32(1))%32))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))) = uint16(v416)
	if v416 == int32(0) {
		goto L14
	} else {
		goto L32
	}
L29:
	;
	v383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+(v256+v259+int32(2)))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v231)), 0, 2))) = uint16(v383)
	if v383 != 0 {
		v355 = v355 + int32(2)
		goto L29
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	goto L30
L32:
	;
	v426 = v300 + v256 + int32(2)
	v436 = v269
	goto L33
L33:
	;
	v452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 2))) = uint16(v452)
	v454 = int32(2)
	if v452 != 0 {
		v426 = v426 + v454
		v436 = v436 + v454
		goto L33
	} else {
		goto L35
	}
L34:
	;
	goto L14
L35:
	;
	goto L34
L36:
	;
	return
L37:
	;
	if v466 != int32(2) {
		goto L15
	} else {
		goto L38
	}
L38:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v474 = int32(base.Ui32(v472) >> (uint(int32(8)) % 32))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+v474<<(uint(int32(2))%32))), 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479+v474)), 0, 1))))
	v486 = v481 * (v472 & int32(255)) << (uint(int32(1)) % 32)
	v487 = v478 + v486
	v491 = v487
	v492 = int32(-6)
	goto L39
L39:
	;
	v518 = v492 + int32(1)
	v519 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 2))))
	if v519 != 0 {
		v491 = v491 + int32(2)
		v492 = v518
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if base.Ui32(v518) < base.Ui32(int32(-6)) {
		goto L15
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 2))) = uint16(v524)
	if v524 == int32(0) {
		goto L14
	} else {
		goto L43
	}
L43:
	;
	v534 = v478 + v486 + int32(2)
	v535 = v231
	goto L44
L44:
	;
	v560 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 2))) = uint16(v560)
	v562 = int32(2)
	if v560 != 0 {
		v534 = v534 + v562
		v535 = v535 + v562
		goto L44
	} else {
		goto L46
	}
L45:
	;
	goto L14
L46:
	;
	goto L45
L47:
	;
	goto L13
L48:
	;
	goto L11
L49:
	;
	v1077 = l0
	v1078 = int32(0)
	goto L93
L50:
	;
	v658 = int32(0)
	v661 = int32(24)
	v664 = int32(26)
	goto L51
L51:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v686 = v683 + v658*int32(60)
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v687) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v818 == int32(0) {
		goto L49
	} else {
		goto L69
	}
L53:
	;
	v812 = int32(60)
	v817 = v658 + int32(1)
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v817) < base.Ui32(v818) {
		v658 = v817
		v661 = v661 + v812
		v664 = v664 + v812
		goto L51
	} else {
		goto L68
	}
L54:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 4, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v690) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 8, 4)))
	if v693 != 0 {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 58, 1))))
	if v694 != 0 {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v700 = v661 + v683
	v702 = int32(-6)
	goto L58
L58:
	;
	v727 = v702 + int32(1)
	v728 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 2))))
	if v728 != 0 {
		v700 = v700 + int32(2)
		v702 = v727
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v732 = v687 * int32(2560)
	v735 = v690 * int32(10)
	v736 = l0 + v732 + v735
	if base.Ui32(v727) <= base.Ui32(int32(-7)) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L59
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4))) = int32(-65536)
	goto L53
L62:
	;
	goto L63
L63:
	;
	v741 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 24, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 2))) = uint16(v741)
	if v741 == int32(0) {
		goto L53
	} else {
		goto L64
	}
L64:
	;
	v751 = v664 + v683
	v753 = l0 + int32(2) + (v732 + v735)
	goto L65
L65:
	;
	v777 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 2))) = uint16(v777)
	v779 = int32(2)
	if v777 != 0 {
		v751 = v751 + v779
		v753 = v753 + v779
		goto L65
	} else {
		goto L67
	}
L66:
	;
	goto L53
L67:
	;
	goto L66
L68:
	;
	goto L52
L69:
	;
	v823 = v32 + int32(14)
	v830 = int32(0)
	goto L70
L70:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v857 = v854 + v830*int32(60)
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	v859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 58, 1))))
	if v859 != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L49
L72:
	;
	v1041 = v830 + int32(1)
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v1041) < base.Ui32(v1042) {
		v830 = v1041
		goto L70
	} else {
		goto L92
	}
L73:
	;
	if base.Ui32(int32(127)) < base.Ui32(v858) {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	if base.Ui32(v858) <= base.Ui32(int32(127)) {
		goto L82
	} else {
		goto L83
	}
L76:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 24, 4)))
	v879 = m.T0[v878].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v858, v32+int32(8), v823)
	mBase = m.M
	v880 = m.ExcPending
	if v880 != 0 {
		goto L36
	} else {
		goto L80
	}
L77:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v862) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	if v865 != 0 {
		goto L72
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v858*int32(2560)+v862*int32(10))), 0, 4))) = int32(-65536)
	goto L72
L80:
	;
	if v879 != int32(2) {
		goto L72
	} else {
		goto L81
	}
L81:
	;
	v883 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 1))))
	v887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 9, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v883*int32(2560)+v887*int32(10))), 0, 4))) = int32(-65536)
	goto L72
L82:
	;
	v897 = l0 + v858*int32(10)
	v905 = int32(256)
	v924, v924__h = 0x500000004, 0x700000006
	v925, v925__h = 0x100000000, 0x300000002
	goto L85
L83:
	;
	goto L84
L84:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 24, 4)))
	v997 = m.T0[v996].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v858, v32+int32(8), v823)
	mBase = m.M
	v998 = m.ExcPending
	if v998 != 0 {
		goto L36
	} else {
		goto L90
	}
L85:
	;
	v930, v930__h = 0xa0000000a00, 0xa0000000a00
	v931, v931__h = base.Simd_p_i32x4_mul(v925, v925__h, v930, v930__h)
	v932 = int32(0)
	v935 = int32(-65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+base.Simd_p_i32x4_extract_lane(v931, v931__h, v932))), 0, 4))) = v935
	v937 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+base.Simd_p_i32x4_extract_lane(v931, v931__h, v937))), 0, 4))) = v935
	v942 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+base.Simd_p_i32x4_extract_lane(v931, v931__h, v942))), 0, 4))) = v935
	v947 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+base.Simd_p_i32x4_extract_lane(v931, v931__h, v947))), 0, 4))) = v935
	v952, v952__h = base.Simd_p_i32x4_mul(v924, v924__h, v930, v930__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+base.Simd_p_i32x4_extract_lane(v952, v952__h, v932))), 0, 4))) = v935
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+base.Simd_p_i32x4_extract_lane(v952, v952__h, v937))), 0, 4))) = v935
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+base.Simd_p_i32x4_extract_lane(v952, v952__h, v942))), 0, 4))) = v935
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+base.Simd_p_i32x4_extract_lane(v952, v952__h, v947))), 0, 4))) = v935
	v973, v973__h = 0x800000008, 0x800000008
	v977 = v905 - int32(8)
	if v977 != 0 {
		v905 = v977
		v924, v924__h = base.Simd_p_i32x4_add(v924, v924__h, v973, v973__h)
		v925, v925__h = base.Simd_p_i32x4_add(v925, v925__h, v973, v973__h)
		goto L85
	} else {
		goto L87
	}
L86:
	;
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v978) {
		goto L72
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	if v981 == int32(0) {
		goto L72
	} else {
		goto L89
	}
L89:
	;
	v984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v984*int32(2560)+v978*int32(10))), 0, 4))) = int32(-65536)
	goto L72
L90:
	;
	if v997 != int32(2) {
		goto L72
	} else {
		goto L91
	}
L91:
	;
	v1001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 1))))
	v1005 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 9, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1001*int32(2560)+v1005*int32(10))), 0, 4))) = int32(-65536)
	goto L72
L92:
	;
	goto L71
L93:
	;
	v1103 = l0 + v1078
	v1106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 0, 2))))
	if v1106 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	m.G0 = v32 + int32(16)
	return
L95:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103+int32(655362))), 0, 2))) = uint16(v1126)
	v1131 = v1078 + int32(4)
	if v1131 != int32(262144) {
		v1077 = v1077 + int32(10)
		v1078 = v1131
		goto L93
	} else {
		goto L102
	}
L96:
	;
	v1122 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103+int32(655360))), 0, 2))) = uint16(v1122)
	v1126 = v1122
	goto L95
L97:
	;
	v1110 = v1077 + int32(2)
	v1111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 2))))
	if v1111 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v1114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077+int32(4))), 0, 2))))
	if v1114 != 0 {
		goto L96
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103+int32(655360))), 0, 2))) = uint16(v1106)
	v1118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 2))))
	v1126 = v1118
	goto L95
L101:
	;
	goto L100
L102:
	;
	goto L94
}
func F_my_uca_scanner_next_pad_trim_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v57 int64
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	if l3 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v57
	return
L2:
	;
	v61 = int32(1)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v62) < base.Ui32(v63+int32(4)) {
		v344 = v63
		v345 = v61
		v346 = v62
		goto L16
	} else {
		goto L17
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v16 + int32(2)
	v57 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	if v57 != int64(0) {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	if v17&int32(65535) != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if v17&int32(65535) == int32(0) {
		goto L2
	} else {
		goto L11
	}
L7:
	;
	v22 = int32(0)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 14, 1))))
	if v24&int32(2) == v22 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(8))), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v37<<(uint(int32(6))%32))), 0, 2))))
	v42 = v41
	goto L10
L9:
	;
	v42 = v22
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v42
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v46 + int32(1)
	return
L11:
	;
	goto L3
L12:
	;
	goto L2
L13:
	;
	return
L14:
	;
	if l4&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v367) | base.I64_extend_i32_u(v368)<<(uint(int64(32))%64)
	if base.Ui32(v368) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L86
	}
L16:
	;
	if base.Ui32(v346) <= base.Ui32(v344) {
		goto L14
	} else {
		goto L82
	}
L17:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v69 = v67 << (uint(int32(16)) % 32)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if base.Ui32(int32(1114111)) < base.Ui32(v69|v70<<(uint(int32(24))%32)) {
		v344 = v63
		v345 = v61
		v346 = v62
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 3, 1))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 2, 1))))
	v80 = v76 | v77<<(uint(int32(8))%32)
	v89 = v63
	v92 = v80 | v69
	v93 = v76
	v94 = v80
	v95 = int32(1)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v89 + int32(4)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if base.Ui32(v102) < base.Ui32(v92) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v344 = v302
	v345 = v95 + int32(1)
	v346 = v301
	goto L16
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v367 = int32(65533)
	v368 = v95
	goto L15
L22:
	;
	goto L23
L23:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4)))
	if v107 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	goto L20
L25:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 3, 1))))
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 2, 1))))
	v318 = v314 | v315<<(uint(int32(8))%32)
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 1, 1))))
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	v325 = v319<<(uint(int32(16))%32) | v322<<(uint(int32(24))%32)
	if base.Ui32(v325) < base.Ui32(int32(1114112)) {
		v89 = v302
		v92 = v318 | v325
		v93 = v314
		v94 = v318
		v95 = v95 + int32(1)
		goto L19
	} else {
		goto L81
	}
L26:
	;
	v367 = v126
	v368 = v310 + v95 - int32(1)
	goto L15
L27:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 4)))
	if v308 != 0 {
		goto L78
	} else {
		goto L79
	}
L28:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v302+int32(4)) <= base.Ui32(v301) {
		goto L25
	} else {
		goto L77
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v93
	v142 = int32(base.Ui32(v92) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v142<<(uint(int32(2))%32))), 0, 4)))
	if v149 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4)))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v94&int32(4095))), 0, 1))))
	if v114&int32(129) == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v119 = F_my_uca_context_weight_find(m, l1, l2, v92, l3)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return
L33:
	;
	if v119 == int32(0) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v119 + int32(26)
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 2))))
	if v126 == int32(0) {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	if v130 == int32(0) {
		v310 = int32(2)
		goto L26
	} else {
		goto L36
	}
L36:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4)))
	if v134 == int32(0) {
		v310 = int32(3)
		goto L26
	} else {
		goto L37
	}
L37:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4)))
	if v137 != 0 {
		goto L27
	} else {
		goto L38
	}
L38:
	;
	v310 = int32(4)
	goto L26
L39:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 24, 4)))
	switch v154 {
	case 0:
		goto L48
	case 1:
		goto L47
	case 2:
		goto L46
	default:
		goto L45
	}
L40:
	;
	goto L41
L41:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v142)), 0, 1))))
	v293 = v149 + v93*v289<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v293 + int32(2)
	v297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 2))))
	if v297 != 0 {
		v367 = v297
		v368 = v95
		goto L15
	} else {
		goto L76
	}
L42:
	;
	v367 = v286
	v368 = v95
	goto L15
L43:
	;
	v274 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v274)
	v277 = v272 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v277)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l1 + int32(12)
	v286 = v273 & int32(65535)
	goto L42
L44:
	;
	v272 = v159
	v273 = int32(base.Ui32(v159)>>(uint(int32(15))%32)) | int32(64320)
	goto L43
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v286 = int32(0)
	goto L42
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v286 = int32(2)
	goto L42
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v286 = int32(32)
	goto L42
L48:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v159 = v155 + v156<<(uint(int32(8))%32)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(56))), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v168) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176<<(uint(int32(1))%32))), 13652008, 2))))
	v272 = v256
	v273 = int32(64321)
	goto L43
L50:
	;
	if base.Ui32(v159-int32(19968)) < base.Ui32(int32(20992)) {
		goto L44
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(v159-int32(19968)) < base.Ui32(int32(20902)) {
		goto L70
	} else {
		goto L71
	}
L53:
	;
	v176 = v159 - int32(64014)
	if base.B2i32(base.Ui32(v176) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v176)%32))&int32(1)) != 0 {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v159, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if base.B2i32(v159&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v159-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v272 = v159
	v273 = int32(base.Ui32(v159)>>(uint(int32(15))%32)) + int32(64384)
	goto L43
L57:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v159-int32(183970)) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v159-int32(191457)) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	if base.Ui32(v159-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L55
	} else {
		goto L60
	}
L60:
	;
	goto L56
L61:
	;
	v272 = v159 + int32(4096)
	v273 = int32(64256)
	goto L43
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v159-int32(111360)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v272 = v159 + int32(20112)
	v273 = int32(64257)
	goto L43
L65:
	;
	goto L66
L66:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v159-int32(101632)) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v272 = v159 + int32(29952)
	v273 = int32(64258)
	goto L43
L68:
	;
	goto L69
L69:
	;
	v272 = v159
	v273 = int32(base.Ui32(v159)>>(uint(int32(15))%32)) + int32(64448)
	goto L43
L70:
	;
	v247 = int32(64320)
	goto L72
L71:
	;
	v247 = int32(64448)
	goto L72
L72:
	;
	if base.Ui32(v159-int32(13312)) < base.Ui32(int32(6582)) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v252 = int32(64384)
	goto L75
L74:
	;
	v252 = v247
	goto L75
L75:
	;
	v272 = v159
	v273 = int32(base.Ui32(v159)>>(uint(int32(15))%32)) + v252
	goto L43
L76:
	;
	goto L28
L77:
	;
	goto L24
L78:
	;
	v309 = int32(6)
	goto L80
L79:
	;
	v309 = int32(5)
	goto L80
L80:
	;
	v310 = v309
	goto L26
L81:
	;
	goto L24
L82:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 84, 4)))
	v356 = v344 + v355
	if base.Ui32(v346) < base.Ui32(v356) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v358 = v346
	goto L85
L84:
	;
	v358 = v356
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v358
	v367 = int32(65535)
	v368 = v345
	goto L15
L86:
	;
	v383 = int32(0)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 14, 1))))
	if v385&int32(2) == v383 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(8))), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(4))), 0, 4)))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+v398<<(uint(int32(6))%32))), 0, 2))))
	v403 = v402
	goto L89
L88:
	;
	v403 = v383
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v403
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v406 + int32(1)
	return
L90:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(8))), 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(4))), 0, 4)))
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 1))))
	v425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v421<<(uint(int32(6))%32))), 0, 2))))
	v427 = v425
	goto L92
L91:
	;
	v427 = int32(0)
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v427
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v345
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v430 + int32(1)
	if base.Ui32(v345) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L93
	}
L93:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 14, 1))))
	if v436&int32(2) != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L96
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	goto L13
}
func F_my_uca_strnncoll_multilevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v201 int32
	_ = v201
	v7 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if l5 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 - int32(-64)
	return v201
L2:
	;
	v201 = int32(0)
	goto L1
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	if v17 == int32(0) {
		goto L2
	} else {
		goto L25
	}
L6:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v19)
	goto L8
L7:
	;
	goto L8
L8:
	;
	if v17 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v32 = v17
	v33 = v7
	goto L10
L10:
	;
	if v32&int32(1) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L2
L12:
	;
	v104 = int32(1)
	v107 = int32(base.Ui32(v32) >> (uint(v104) % 32))
	if v107 != 0 {
		v32 = v107
		v33 = v33 + v104
		goto L10
	} else {
		goto L24
	}
L13:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v44 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v41 + v33*int32(40)
	goto L14
L14:
	;
	v71 = F_my_uca_scanner_next_utf16(m, v13+int32(-24), v13+int32(-56))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v87 = base.B2i32(v79 != v71) & base.B2i32(v79 < int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v87)
	if v87 == int32(1) {
		goto L12
	} else {
		goto L22
	}
L16:
	;
	goto L15
L17:
	;
	return int32(0)
L18:
	;
	v79 = F_my_uca_scanner_next_utf16(m, v13+int32(-48), v13+int32(-56))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if v71 <= int32(0) {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	if v79 == v71 {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	v91 = v71 - v79
	if v91 != 0 {
		v201 = v91
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L12
L24:
	;
	goto L11
L25:
	;
	v119 = v17
	v120 = v7
	goto L26
L26:
	;
	if v119&int32(1) != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L2
L28:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v129 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v126 + v120*int32(40)
	goto L31
L29:
	;
	goto L30
L30:
	;
	v180 = int32(1)
	v183 = int32(base.Ui32(v119) >> (uint(v180) % 32))
	if v183 != 0 {
		v119 = v183
		v120 = v120 + v180
		goto L26
	} else {
		goto L39
	}
L31:
	;
	v156 = F_my_uca_scanner_next_utf16(m, v13+int32(-24), v13+int32(-56))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L17
	} else {
		goto L34
	}
L32:
	;
	v167 = v156 - v162
	if v167 != 0 {
		v201 = v167
		goto L1
	} else {
		goto L38
	}
L33:
	;
	goto L32
L34:
	;
	v162 = F_my_uca_scanner_next_utf16(m, v13+int32(-48), v13+int32(-56))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L17
	} else {
		goto L35
	}
L35:
	;
	if v156 <= int32(0) {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	if v162 == v156 {
		goto L31
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	goto L30
L39:
	;
	goto L27
}
func F_my_uca_strnncollsp_multilevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v47 int32
	_ = v47
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v47
L2:
	;
	v15 = v9
	v16 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v47 = int32(0)
	goto L1
L5:
	;
	if v15&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v22 = F_my_uca_strnncollsp_onelevel_utf16(m, l0, v20+v16, l1, l2, l3, l4)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v30 = int32(base.Ui32(v15) >> (uint(int32(1)) % 32))
	if v30 != 0 {
		v15 = v30
		v16 = v16 + int32(40)
		goto L5
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v22 != 0 {
		v47 = v22
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = l3 + l4
	v28 = l5
	v32 = l5
	goto L3
L1:
	;
	return v79
L2:
	;
	m.G0 = v12 + int32(80)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	v38 = v12 + int32(12)
	v42 = v12 + int32(24)
	v44 = v12 + int32(20)
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m, v38, v12+int32(56), v42, v28, l6, v44)
	mBase = m.M
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m, v38, v12+int32(32), v42, v32, l6, v44)
	mBase = m.M
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v58 = v47 - v57
	if v58 != 0 {
		v79 = v58
		goto L2
	} else {
		goto L5
	}
L4:
	;
	v79 = int32(0)
	goto L2
L5:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v59 == int32(2) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	if l6&int32(1) == int32(0) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v28 = v28 - v46
	v32 = v32 - v75
	goto L3
L10:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v66&int32(131072) == int32(0) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32(v28) < base.Ui32(v32) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v79 = int32(-1)
	goto L2
L13:
	;
	goto L14
L14:
	;
	if base.Ui32(v28) <= base.Ui32(v32) {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v79 = int32(1)
	goto L2
}
func F_my_uca_strnncollsp_nchars_onelevel_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = l4 + l5
	v28 = l6
	v32 = l6
	goto L2
L1:
	;
	m.G0 = v12 + int32(80)
	return v79
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	v38 = v12 + int32(12)
	v42 = v12 + int32(24)
	v44 = v12 + int32(20)
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m, v38, v12+int32(56), v42, v28, l7, v44)
	mBase = m.M
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m, v38, v12+int32(32), v42, v32, l7, v44)
	mBase = m.M
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v58 = v47 - v57
	if v58 != 0 {
		v79 = v58
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v79 = int32(0)
	goto L1
L4:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v59 == int32(2) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	if l7&int32(1) == int32(0) {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v28 = v28 - v46
	v32 = v32 - v75
	goto L2
L9:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v66&int32(131072) == int32(0) {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	if base.Ui32(v28) < base.Ui32(v32) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v79 = int32(-1)
	goto L1
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v28) <= base.Ui32(v32) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v79 = int32(1)
	goto L1
}
func F_my_uca_strnncollsp_onelevel_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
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
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v176 int32
	_ = v176
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l4 + l5
	v23 = v8 + int32(-24)
	v25 = v8 + int32(-48)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v39 = v37 - v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v42 = v40 - v41
	if base.Ui32(v39) < base.Ui32(v42) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v295
L2:
	;
	if v194 != 0 {
		v295 = v194
		goto L1
	} else {
		goto L27
	}
L3:
	;
	v194 = v176
	goto L2
L4:
	;
	v44 = v39
	goto L6
L5:
	;
	v44 = v42
	goto L6
L6:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v44) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v48 = v26 + int32(655360)
	v52 = v41
	v54 = v44
	goto L10
L8:
	;
	v123 = v41
	v125 = v44
	goto L9
L9:
	;
	if v125 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L22
	}
L10:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	v68 = int32(2)
	v70 = v48 + v63<<(uint(int32(10))%32) + v67<<(uint(v68)%32)
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))))
	v73 = v71 << (uint(int32(16)) % 32)
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v68)), 0, 2))))
	v77 = v73 | v76
	if v77 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v123 = v114
	v125 = v117
	goto L9
L12:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1, 1))))
	v85 = int32(2)
	v87 = v48 + v80<<(uint(int32(10))%32) + v84<<(uint(v85)%32)
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 2))))
	v90 = v88 << (uint(int32(16)) % 32)
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v85)), 0, 2))))
	v94 = v90 | v93
	if v94 != v77 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v94 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v109 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v62 + v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v114 = v112 + v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v114
	v117 = v54 - v109
	if base.Ui32(int32(1)) < base.Ui32(v117) {
		v52 = v114
		v54 = v117
		goto L10
	} else {
		goto L21
	}
L16:
	;
	v99 = int32(0)
	if base.B2i32(v73 == v90)&base.B2i32(base.B2i32(v76 == v99) != base.B2i32(v93 == v99)) != 0 {
		v176 = v7
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v77) < base.Ui32(v94) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v108 = int32(-1)
	goto L20
L19:
	;
	v108 = int32(1)
	goto L20
L20:
	;
	v194 = v108
	goto L2
L21:
	;
	goto L11
L22:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v135-v136 != int32(1) {
		v176 = v7
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	if v140-v123 != int32(1) {
		v176 = v7
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v145 = v26 + int32(917504)
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v146<<(uint(int32(1))%32))), 0, 2))))
	if v150 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v153<<(uint(int32(1))%32))), 0, 2))))
	if v157 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v160 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v136 + v160
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v163 + v160
	v176 = v150 - v157
	goto L3
L27:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if base.Ui32(v196) <= base.Ui32(v195) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if base.Ui32(v200) <= base.Ui32(v199) {
		v295 = int32(0)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L32
L31:
	;
	goto L30
L32:
	;
	v215 = v8 + int32(-56)
	v216 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-24), v215)
	mBase = m.M
	v221 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-48), v215)
	mBase = m.M
	if v216 <= int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v216 <= int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L33
L35:
	;
	if v216 == v221 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	if int32(0) <= v216 {
		goto L46
	} else {
		goto L47
	}
L38:
	;
	if int32(0) <= v221 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
	v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v236<<(uint(int32(6))%32))), 0, 2))))
	v243 = v216
	goto L40
L40:
	;
	if v243 != v240 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v295 = v250
	goto L1
L42:
	;
	v295 = v243 - v240
	goto L1
L43:
	;
	goto L44
L44:
	;
	v250 = int32(0)
	v255 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	if v250 < v255 {
		v243 = v255
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	v295 = v216 - v221
	goto L1
L47:
	;
	if v221 <= int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+v269<<(uint(int32(6))%32))), 0, 2))))
	v278 = v221
	goto L49
L49:
	;
	if v273 != v278 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v295 = v283
	goto L1
L51:
	;
	v295 = v273 - v278
	goto L1
L52:
	;
	goto L53
L53:
	;
	v283 = int32(0)
	v288 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	if v283 < v288 {
		v278 = v288
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L50
}
func F_my_uca_strnncollsp_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l4 + l5
	goto L1
L1:
	;
	v35 = F_my_uca_scanner_next_utf32(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	if v35 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	v43 = F_my_uca_scanner_next_utf32(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v35 <= int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v35 == v43 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	m.G0 = v10 - int32(-64)
	return v118
L10:
	;
	if int32(0) <= v35 {
		goto L20
	} else {
		goto L21
	}
L11:
	;
	if int32(0) <= v43 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v59<<(uint(int32(6))%32))), 0, 2))))
	v66 = v35
	goto L13
L13:
	;
	if v66 != v63 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v118 = int32(0)
	goto L9
L15:
	;
	v118 = v66 - v63
	goto L9
L16:
	;
	goto L17
L17:
	;
	v78 = F_my_uca_scanner_next_utf32(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if int32(0) < v78 {
		v66 = v78
		goto L13
	} else {
		goto L19
	}
L19:
	;
	goto L14
L20:
	;
	v118 = v35 - v43
	goto L9
L21:
	;
	if v43 <= int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v93<<(uint(int32(6))%32))), 0, 2))))
	v102 = v43
	goto L23
L23:
	;
	if v97 != v102 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v118 = int32(0)
	goto L9
L25:
	;
	v118 = v97 - v102
	goto L9
L26:
	;
	goto L27
L27:
	;
	v112 = F_my_uca_scanner_next_utf32(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L28
	}
L28:
	;
	if int32(0) < v112 {
		v102 = v112
		goto L23
	} else {
		goto L29
	}
L29:
	;
	goto L24
}
func F_my_uca_strnxfrm_multilevel_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v128 int32
	_ = v128
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v276 int32
	_ = v276
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v339, v339__h uint64
	_, _ = v339, v339__h
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416, v416__h uint64
	_, _ = v416, v416__h
	var v418, v418__h uint64
	_, _ = v418, v418__h
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v420, v420__h uint64
	_, _ = v420, v420__h
	var v424, v424__h uint64
	_, _ = v424, v424__h
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v508, v508__h uint64
	_, _ = v508, v508__h
	var v510 int32
	_ = v510
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v561 int32
	_ = v561
	var v580 int32
	_ = v580
	var v588 int32
	_ = v588
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v658 int32
	_ = v658
	var v671 int32
	_ = v671
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v721, v721__h uint64
	_, _ = v721, v721__h
	var v722, v722__h uint64
	_, _ = v722, v722__h
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v734 int32
	_ = v734
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v756 int32
	_ = v756
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v797 int32
	_ = v797
	var v798, v798__h uint64
	_, _ = v798, v798__h
	var v800, v800__h uint64
	_, _ = v800, v800__h
	var v801, v801__h uint64
	_, _ = v801, v801__h
	var v802, v802__h uint64
	_, _ = v802, v802__h
	var v806, v806__h uint64
	_, _ = v806, v806__h
	var v809 int32
	_ = v809
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v863 int32
	_ = v863
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v900 int32
	_ = v900
	var v906 int32
	_ = v906
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v931 int32
	_ = v931
	var v954 int32
	_ = v954
	var v958 int32
	_ = v958
	v9 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(16)
	m.G0 = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v36 = l2 + l3
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	if v37 == v9 {
		v931 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l7&int32(128) == int32(0) {
		v958 = v931
		goto L153
	} else {
		goto L154
	}
L2:
	;
	v41 = l7 & int32(64)
	v53 = l2
	v59 = v36
	v65 = v9
	v66 = v37
	goto L3
L3:
	;
	if v66&int32(1) == int32(0) {
		v900 = v53
		v906 = v59
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v931 = v900
	goto L1
L5:
	;
	v918 = int32(1)
	v921 = int32(base.Ui32(v66) >> (uint(v918) % 32))
	if v921 != 0 {
		v53 = v900
		v59 = v906
		v65 = v65 + v918
		v66 = v921
		goto L3
	} else {
		goto L152
	}
L6:
	;
	if int32(base.Ui32(l7)>>(uint(v65)%32))&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v79 = int32(0)
	goto L9
L8:
	;
	v79 = l7 & int32(63)
	goto L9
L9:
	;
	if v79 != 0 {
		v900 = v53
		v906 = v59
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v83 = v80 + v65*int32(40)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	if v84&int32(2) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v876 + v877
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v880 | v881
	v884 = v53 + v863
	v888 = int32(base.Ui32(v880&int32(2)) >> (uint(int32(1)) % 32))
	if v888 != 0 {
		v931 = v884
		goto L1
	} else {
		goto L145
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = l4
	F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m, v30, l1, v83, v53, v59, v30+int32(12), l5, l6)
	mBase = m.M
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v41 == int32(0) {
		v276 = v91
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = l4
	F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m, v30, l1, v83, v53, v59, v30+int32(12), l5, l6)
	mBase = m.M
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v41 == int32(0) {
		v658 = v471
		goto L83
	} else {
		goto L84
	}
L15:
	;
	v289 = v53 + v276
	v296 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L42
	} else {
		goto L43
	}
L16:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if v94 == int32(0) {
		v276 = v91
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v97 = v53 + v91
	v100 = int32(base.Ui32(v59-v97) >> (uint(int32(1)) % 32))
	v101 = base.B2i32(base.Ui32(v100) < base.Ui32(v94))
	if base.Ui32(v100) < base.Ui32(v94) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v102 = v100
	goto L20
L19:
	;
	v102 = v94
	goto L20
L20:
	;
	if v100 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v257 = v91 + v102<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v257
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v259 | v101
	v276 = v257
	goto L15
L22:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(24))), 0, 4)))
	if v111 == int32(1) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v114 = int32(32)
	goto L25
L24:
	;
	v114 = int32(2)
	goto L25
L25:
	;
	if v111 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v116 = v114
	goto L28
L27:
	;
	v116 = int32(512)
	goto L28
L28:
	;
	v118 = int32(base.Ui32(v116) >> (uint(int32(8)) % 32))
	if base.Ui32(v102) < base.Ui32(int32(16)) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v198 = v171
	v206 = v179
	goto L37
L30:
	;
	v171 = v97
	v179 = v102
	goto L29
L31:
	;
	goto L32
L32:
	;
	v126, v126__h = base.Simd_p_fx208(m, v118, v116)
	v128 = v102 & int32(2147483632)
	v142 = v97
	v144 = v128
	goto L33
L33:
	;
	base.Simd_p_v128_store(m, v142, int32(0), v126, v126__h)
	v161 = int32(16)
	base.Simd_p_v128_store(m, v142, v161, v126, v126__h)
	v166 = v144 - v161
	if v166 != 0 {
		v142 = v142 + int32(32)
		v144 = v166
		goto L33
	} else {
		goto L35
	}
L34:
	;
	if v102 == v128 {
		goto L21
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	v171 = v97 + v128<<(uint(int32(1))%32)
	v179 = v102 & int32(15)
	goto L29
L37:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v118)
	v223 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v223)), 0, 1))) = uint8(v116)
	v229 = v206 - v223
	if v229 != 0 {
		v198 = v198 + int32(2)
		v206 = v229
		goto L37
	} else {
		goto L39
	}
L38:
	;
	goto L21
L39:
	;
	goto L38
L40:
	;
	v863 = v276
	goto L11
L41:
	;
	goto L40
L42:
	;
	if v296 != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	if v296 == int32(0) {
		goto L41
	} else {
		goto L64
	}
L45:
	;
	v300 = v289 - int32(1)
	if base.Ui32(v300) < base.Ui32(v53) {
		goto L41
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v289) <= base.Ui32(v53) {
		goto L41
	} else {
		goto L52
	}
L48:
	;
	v302 = v53
	v306 = v300
	goto L49
L49:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))))
	v312 = int32(-1)
	v313 = v311 ^ v312
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))) = uint8(v313)
	v316 = v310 ^ v312
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v316)
	v318 = int32(1)
	v319 = v302 + v318
	v321 = v306 - v318
	if base.Ui32(v319) <= base.Ui32(v321) {
		v302 = v319
		v306 = v321
		goto L49
	} else {
		goto L51
	}
L50:
	;
	goto L41
L51:
	;
	goto L50
L52:
	;
	v324 = v289 - v53
	if base.Ui32(v324) < base.Ui32(int32(16)) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v360 = v352
	goto L61
L54:
	;
	v352 = v53
	goto L53
L55:
	;
	goto L56
L56:
	;
	v328 = v324 & int32(-16)
	v330 = v53
	v332 = v328
	goto L57
L57:
	;
	v338 = int32(0)
	base.Simd_p_fx3(m, v330)
	v343 = int32(16)
	v346 = v332 - v343
	if v346 != 0 {
		v330 = v330 + v343
		v332 = v346
		goto L57
	} else {
		goto L59
	}
L58:
	;
	if v324 == v328 {
		goto L41
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	v352 = v53 + v328
	goto L53
L61:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	v366 = v364 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))) = uint8(v366)
	v369 = v360 + int32(1)
	if v369 != v289 {
		v360 = v369
		goto L61
	} else {
		goto L63
	}
L62:
	;
	goto L41
L63:
	;
	goto L62
L64:
	;
	v374 = v289 - int32(1)
	if base.Ui32(v374) <= base.Ui32(v53) {
		goto L41
	} else {
		goto L65
	}
L65:
	;
	v379 = v289 - int32(2)
	v381 = v53 + int32(1)
	if base.Ui32(v381) < base.Ui32(v379) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v443 = v435
	v446 = v438
	goto L80
L67:
	;
	v383 = v379
	goto L69
L68:
	;
	v383 = v381
	goto L69
L69:
	;
	v384 = v53 ^ int32(-1) + v383
	v386 = base.B2i32(v384 != int32(0))
	v388 = int32(1)
	v390 = int32(base.Ui32(v384-v386)>>(uint(v388)%32)) + v386
	v392 = v390 + v388
	if base.Ui32(v392) < base.Ui32(int32(32)) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v435 = v53
	v438 = v374
	goto L66
L71:
	;
	goto L72
L72:
	;
	if base.Ui32(v289) <= base.Ui32(v53) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v404 = v392 & int32(-16)
	v407 = v53
	v409 = v289 - int32(16)
	v410 = v404
	goto L76
L74:
	;
	if base.Ui32(v381+v390) <= base.Ui32(v289+(v390^int32(-1))) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v435 = v53
	v438 = v374
	goto L66
L76:
	;
	v415 = int32(0)
	v419, v419__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v409, v407, v419, v419__h)
	v427 = int32(16)
	v432 = v410 - v427
	if v432 != 0 {
		v407 = v407 + v427
		v409 = v409 - v427
		v410 = v432
		goto L76
	} else {
		goto L78
	}
L77:
	;
	if v392 == v404 {
		goto L41
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v435 = v53 + v404
	v438 = v374 - v404
	goto L66
L80:
	;
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))))
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))) = uint8(v451)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 1))) = uint8(v450)
	v454 = int32(1)
	v455 = v443 + v454
	v457 = v446 - v454
	if base.Ui32(v455) < base.Ui32(v457) {
		v443 = v455
		v446 = v457
		goto L80
	} else {
		goto L82
	}
L81:
	;
	goto L41
L82:
	;
	goto L81
L83:
	;
	v671 = v53 + v658
	v678 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L104
	} else {
		goto L105
	}
L84:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if v474 == int32(0) {
		v658 = v471
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v477 = v53 + v471
	v480 = int32(base.Ui32(v59-v477) >> (uint(int32(1)) % 32))
	v481 = base.B2i32(base.Ui32(v480) < base.Ui32(v474))
	if base.Ui32(v480) < base.Ui32(v474) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v482 = v480
	goto L88
L87:
	;
	v482 = v474
	goto L88
L88:
	;
	if v480 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v639 = v471 + v482<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v639
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v641 | v481
	v658 = v639
	goto L83
L90:
	;
	v487 = int32(8)
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v487)), 0, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(4))), 0, 4)))
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
	v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+v494<<(uint(int32(6))%32))), 0, 2))))
	v500 = int32(base.Ui32(v498) >> (uint(v487) % 32))
	if base.Ui32(v482) < base.Ui32(int32(16)) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v580 = v553
	v588 = v561
	goto L99
L92:
	;
	v553 = v477
	v561 = v482
	goto L91
L93:
	;
	goto L94
L94:
	;
	v508, v508__h = base.Simd_p_fx208(m, v500, v498)
	v510 = v482 & int32(2147483632)
	v524 = v477
	v526 = v510
	goto L95
L95:
	;
	base.Simd_p_v128_store(m, v524, int32(0), v508, v508__h)
	v543 = int32(16)
	base.Simd_p_v128_store(m, v524, v543, v508, v508__h)
	v548 = v526 - v543
	if v548 != 0 {
		v524 = v524 + int32(32)
		v526 = v548
		goto L95
	} else {
		goto L97
	}
L96:
	;
	if v482 == v510 {
		goto L89
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	v553 = v477 + v510<<(uint(int32(1))%32)
	v561 = v482 & int32(15)
	goto L91
L99:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 1))) = uint8(v500)
	v605 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580+v605)), 0, 1))) = uint8(v498)
	v611 = v588 - v605
	if v611 != 0 {
		v580 = v580 + int32(2)
		v588 = v611
		goto L99
	} else {
		goto L101
	}
L100:
	;
	goto L89
L101:
	;
	goto L100
L102:
	;
	v863 = v658
	goto L11
L103:
	;
	goto L102
L104:
	;
	if v678 != 0 {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	goto L106
L106:
	;
	if v678 == int32(0) {
		goto L103
	} else {
		goto L126
	}
L107:
	;
	v682 = v671 - int32(1)
	if base.Ui32(v682) < base.Ui32(v53) {
		goto L103
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	if base.Ui32(v671) <= base.Ui32(v53) {
		goto L103
	} else {
		goto L114
	}
L110:
	;
	v684 = v53
	v688 = v682
	goto L111
L111:
	;
	v692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 1))))
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 1))))
	v694 = int32(-1)
	v695 = v693 ^ v694
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 1))) = uint8(v695)
	v698 = v692 ^ v694
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 1))) = uint8(v698)
	v700 = int32(1)
	v701 = v684 + v700
	v703 = v688 - v700
	if base.Ui32(v701) <= base.Ui32(v703) {
		v684 = v701
		v688 = v703
		goto L111
	} else {
		goto L113
	}
L112:
	;
	goto L103
L113:
	;
	goto L112
L114:
	;
	v706 = v671 - v53
	if base.Ui32(v706) < base.Ui32(int32(16)) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v742 = v734
	goto L123
L116:
	;
	v734 = v53
	goto L115
L117:
	;
	goto L118
L118:
	;
	v710 = v706 & int32(-16)
	v712 = v53
	v714 = v710
	goto L119
L119:
	;
	v720 = int32(0)
	base.Simd_p_fx3(m, v712)
	v725 = int32(16)
	v728 = v714 - v725
	if v728 != 0 {
		v712 = v712 + v725
		v714 = v728
		goto L119
	} else {
		goto L121
	}
L120:
	;
	if v706 == v710 {
		goto L103
	} else {
		goto L122
	}
L121:
	;
	goto L120
L122:
	;
	v734 = v53 + v710
	goto L115
L123:
	;
	v746 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 1))))
	v748 = v746 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 1))) = uint8(v748)
	v751 = v742 + int32(1)
	if v751 != v671 {
		v742 = v751
		goto L123
	} else {
		goto L125
	}
L124:
	;
	goto L103
L125:
	;
	goto L124
L126:
	;
	v756 = v671 - int32(1)
	if base.Ui32(v756) <= base.Ui32(v53) {
		goto L103
	} else {
		goto L127
	}
L127:
	;
	v761 = v671 - int32(2)
	v763 = v53 + int32(1)
	if base.Ui32(v763) < base.Ui32(v761) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v825 = v817
	v828 = v820
	goto L142
L129:
	;
	v765 = v761
	goto L131
L130:
	;
	v765 = v763
	goto L131
L131:
	;
	v766 = v53 ^ int32(-1) + v765
	v768 = base.B2i32(v766 != int32(0))
	v770 = int32(1)
	v772 = int32(base.Ui32(v766-v768)>>(uint(v770)%32)) + v768
	v774 = v772 + v770
	if base.Ui32(v774) < base.Ui32(int32(32)) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v817 = v53
	v820 = v756
	goto L128
L133:
	;
	goto L134
L134:
	;
	if base.Ui32(v671) <= base.Ui32(v53) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v786 = v774 & int32(-16)
	v789 = v53
	v791 = v671 - int32(16)
	v792 = v786
	goto L138
L136:
	;
	if base.Ui32(v763+v772) <= base.Ui32(v671+(v772^int32(-1))) {
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v817 = v53
	v820 = v756
	goto L128
L138:
	;
	v797 = int32(0)
	v801, v801__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v791, v789, v801, v801__h)
	v809 = int32(16)
	v814 = v792 - v809
	if v814 != 0 {
		v789 = v789 + v809
		v791 = v791 - v809
		v792 = v814
		goto L138
	} else {
		goto L140
	}
L139:
	;
	if v774 == v786 {
		goto L103
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	v817 = v53 + v786
	v820 = v756 - v786
	goto L128
L142:
	;
	v832 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 1))))
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 1))) = uint8(v833)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 0, 1))) = uint8(v832)
	v836 = int32(1)
	v837 = v825 + v836
	v839 = v828 - v836
	if base.Ui32(v837) < base.Ui32(v839) {
		v825 = v837
		v828 = v839
		goto L142
	} else {
		goto L144
	}
L143:
	;
	goto L103
L144:
	;
	goto L143
L145:
	;
	if v888 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v889 = v59
	goto L148
L147:
	;
	v889 = v884
	goto L148
L148:
	;
	if v880 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v890 = v889
	goto L151
L150:
	;
	v890 = v59
	goto L151
L151:
	;
	v900 = v884
	v906 = v890
	goto L5
L152:
	;
	goto L4
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v958 - l2
	m.G0 = v30 + int32(16)
	return
L154:
	;
	if base.Ui32(v36) <= base.Ui32(v931) {
		v958 = v931
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v954 = v36 - v931
	if v954 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	base.MemoryFill(m, v931, int32(0), v954)
	goto L158
L157:
	;
	goto L158
L158:
	;
	v958 = v36
	goto L153
}
func F_my_uca_strnxfrm_nopad_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v116 int32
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
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v197 int32
	_ = v197
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v288 int32
	_ = v288
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357, v357__h uint64
	_, _ = v357, v357__h
	var v358, v358__h uint64
	_, _ = v358, v358__h
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_utf32(m, v20+int32(8), v20)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v149
	if l8&int32(64) == int32(0) {
		v300 = v149
		goto L25
	} else {
		goto L26
	}
L2:
	;
	if base.Ui32(v38) < base.Ui32(l4) {
		goto L22
	} else {
		goto L23
	}
L3:
	;
	return
L4:
	;
	if v31 <= int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v104 = l5
	v116 = l3
	goto L7
L6:
	;
	if l5 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v118 = v117 - l6
	v119 = v116 - l3
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v121 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v104 = v42 - int32(1)
	v116 = v38 + int32(2)
	goto L7
L9:
	;
	v38 = l3
	v42 = l5
	v44 = v31
	goto L12
L10:
	;
	v74 = l3
	goto L11
L11:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = int32(0)
	v146 = v90 - l6
	v149 = v74 - l3
	v156 = int32(2)
	goto L1
L12:
	;
	if base.Ui32(l4-int32(1)) <= base.Ui32(v38) {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v74 = v70
	goto L11
L14:
	;
	v55 = int32(8)
	v61 = v44<<(uint(v55)%32) | int32(base.Ui32(v44&int32(65280))>>(uint(v55)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v61)
	v65 = F_my_uca_scanner_next_utf32(m, v20+v55, v20)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	if v65 <= int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v70 = v38 + int32(2)
	v72 = v42 - int32(1)
	if v72 != 0 {
		v38 = v70
		v42 = v72
		v44 = v65
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v122 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v120 + v122
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v126 != 0 {
		v144 = v104
		v146 = v118
		v149 = v119
		v156 = v122
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v144 = v104
	v146 = v118
	v149 = v119
	v156 = int32(0)
	goto L1
L21:
	;
	goto L20
L22:
	;
	v130 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v130)
	v134 = v38 + int32(1)
	goto L24
L23:
	;
	v134 = v38
	goto L24
L24:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = v42
	v146 = v135 - l6
	v149 = v134 - l3
	v156 = int32(2)
	goto L1
L25:
	;
	v307 = l3 + v300
	v314 = l8 & int32(65536)
	if l8&int32(256) != 0 {
		goto L52
	} else {
		goto L53
	}
L26:
	;
	if v144 == int32(0) {
		v300 = v149
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v166 = l3 + v149
	v169 = int32(base.Ui32(l4-v166) >> (uint(int32(1)) % 32))
	v170 = base.B2i32(base.Ui32(v169) < base.Ui32(v144))
	if base.Ui32(v169) < base.Ui32(v144) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v171 = v169
	goto L30
L29:
	;
	v171 = v144
	goto L30
L30:
	;
	if v169 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156 | v170
	v288 = v149 + v171<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v288
	v300 = v288
	goto L25
L32:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 4)))
	if v180 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v183 = int32(32)
	goto L35
L34:
	;
	v183 = int32(2)
	goto L35
L35:
	;
	if v180 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v185 = v183
	goto L38
L37:
	;
	v185 = int32(512)
	goto L38
L38:
	;
	v187 = int32(base.Ui32(v185) >> (uint(int32(8)) % 32))
	if base.Ui32(v171) < base.Ui32(int32(16)) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v245 = v228
	v249 = v232
	goto L47
L40:
	;
	v228 = v166
	v232 = v171
	goto L39
L41:
	;
	goto L42
L42:
	;
	v195, v195__h = base.Simd_p_fx208(m, v187, v185)
	v197 = v171 & int32(2147483632)
	v208 = v166
	v212 = v197
	goto L43
L43:
	;
	base.Simd_p_v128_store(m, v208, int32(0), v195, v195__h)
	v220 = int32(16)
	base.Simd_p_v128_store(m, v208, v220, v195, v195__h)
	v225 = v212 - v220
	if v225 != 0 {
		v208 = v208 + int32(32)
		v212 = v225
		goto L43
	} else {
		goto L45
	}
L44:
	;
	if v171 == v197 {
		goto L31
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v228 = v166 + v197<<(uint(int32(1))%32)
	v232 = v171 & int32(15)
	goto L39
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v187)
	v262 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v262)), 0, 1))) = uint8(v185)
	v268 = v249 - v262
	if v268 != 0 {
		v245 = v245 + int32(2)
		v249 = v268
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L31
L49:
	;
	goto L48
L50:
	;
	m.G0 = v20 + int32(32)
	return
L51:
	;
	goto L50
L52:
	;
	if v314 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	if v314 == int32(0) {
		goto L51
	} else {
		goto L74
	}
L55:
	;
	v318 = v307 - int32(1)
	if base.Ui32(v318) < base.Ui32(l3) {
		goto L51
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(v307) <= base.Ui32(l3) {
		goto L51
	} else {
		goto L62
	}
L58:
	;
	v320 = l3
	v324 = v318
	goto L59
L59:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
	v330 = int32(-1)
	v331 = v329 ^ v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v331)
	v334 = v328 ^ v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))) = uint8(v334)
	v336 = int32(1)
	v337 = v320 + v336
	v339 = v324 - v336
	if base.Ui32(v337) <= base.Ui32(v339) {
		v320 = v337
		v324 = v339
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L51
L61:
	;
	goto L60
L62:
	;
	v342 = v307 - l3
	if base.Ui32(v342) < base.Ui32(int32(16)) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v378 = v370
	goto L71
L64:
	;
	v370 = l3
	goto L63
L65:
	;
	goto L66
L66:
	;
	v346 = v342 & int32(-16)
	v348 = l3
	v350 = v346
	goto L67
L67:
	;
	v356 = int32(0)
	base.Simd_p_fx3(m, v348)
	v361 = int32(16)
	v364 = v350 - v361
	if v364 != 0 {
		v348 = v348 + v361
		v350 = v364
		goto L67
	} else {
		goto L69
	}
L68:
	;
	if v342 == v346 {
		goto L51
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	v370 = l3 + v346
	goto L63
L71:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	v384 = v382 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))) = uint8(v384)
	v387 = v378 + int32(1)
	if v387 != v307 {
		v378 = v387
		goto L71
	} else {
		goto L73
	}
L72:
	;
	goto L51
L73:
	;
	goto L72
L74:
	;
	v392 = v307 - int32(1)
	if base.Ui32(v392) <= base.Ui32(l3) {
		goto L51
	} else {
		goto L75
	}
L75:
	;
	v397 = v307 - int32(2)
	v399 = l3 + int32(1)
	if base.Ui32(v399) < base.Ui32(v397) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v461 = v453
	v464 = v456
	goto L90
L77:
	;
	v401 = v397
	goto L79
L78:
	;
	v401 = v399
	goto L79
L79:
	;
	v402 = l3 ^ int32(-1) + v401
	v404 = base.B2i32(v402 != int32(0))
	v406 = int32(1)
	v408 = int32(base.Ui32(v402-v404)>>(uint(v406)%32)) + v404
	v410 = v408 + v406
	if base.Ui32(v410) < base.Ui32(int32(32)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v453 = l3
	v456 = v392
	goto L76
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(v307) <= base.Ui32(l3) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v422 = v410 & int32(-16)
	v425 = l3
	v427 = v307 - int32(16)
	v428 = v422
	goto L86
L84:
	;
	if base.Ui32(v399+v408) <= base.Ui32(v307+(v408^int32(-1))) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v453 = l3
	v456 = v392
	goto L76
L86:
	;
	v433 = int32(0)
	v437, v437__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v427, v425, v437, v437__h)
	v445 = int32(16)
	v450 = v428 - v445
	if v450 != 0 {
		v425 = v425 + v445
		v427 = v427 - v445
		v428 = v450
		goto L86
	} else {
		goto L88
	}
L87:
	;
	if v410 == v422 {
		goto L51
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	v453 = l3 + v422
	v456 = v392 - v422
	goto L76
L90:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v469)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))) = uint8(v468)
	v472 = int32(1)
	v473 = v461 + v472
	v475 = v464 - v472
	if base.Ui32(v473) < base.Ui32(v475) {
		v461 = v473
		v464 = v475
		goto L90
	} else {
		goto L92
	}
L91:
	;
	goto L51
L92:
	;
	goto L91
}
func F_my_uca_strnxfrm_nopad_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v11 = l2 + l3
	F_my_uca_strnxfrm_nopad_onelevel_ucs2(m, l0, l1, v10, l2, v11, l4, l5, l6, l7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = l2 + v14
		if l7&int32(128) == int32(0) {
			v27 = v15
		} else {
			if base.Ui32(l3) <= base.Ui32(v14) {
				v27 = v15
			} else {
				v21 = l3 - v14
				if v21 == int32(0) {
					v27 = v11
				} else {
					base.MemoryFill(m, v15, int32(0), v21)
					v27 = v11
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27 - l2
		return
	}
}
func F_my_uca_strnxfrm_nopad_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v11 = l2 + l3
	F_my_uca_strnxfrm_nopad_onelevel_utf8mb4(m, l0, l1, v10, l2, v11, l4, l5, l6, l7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = l2 + v14
		if l7&int32(128) == int32(0) {
			v27 = v15
		} else {
			if base.Ui32(l3) <= base.Ui32(v14) {
				v27 = v15
			} else {
				v21 = l3 - v14
				if v21 == int32(0) {
					v27 = v11
				} else {
					base.MemoryFill(m, v15, int32(0), v21)
					v27 = v11
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27 - l2
		return
	}
}

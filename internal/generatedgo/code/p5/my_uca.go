package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_can_be_contraction_head(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+l1&int32(4095))), 0, 1))))
	return v7 & int32(1)
}
func F_my_uca_hash_sort_nopad_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	v21 = F_my_uca_scanner_next_utf32(m, v9+int32(8), v9)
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
	v83 = F_my_uca_scanner_next_utf32(m, v9+int32(8), v9)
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
func F_my_uca_hash_sort_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	v36 = F_my_uca_scanner_next_utf16(m, v12+v17, v12)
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
	v66 = F_my_uca_scanner_next_utf16(m, v12+int32(8), v12)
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
	v189 = F_my_uca_scanner_next_utf16(m, v12+int32(8), v12)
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
func F_my_uca_info_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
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
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v336 int32
	_ = v336
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v422 int32
	_ = v422
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v472 int32
	_ = v472
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v500 int32
	_ = v500
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v545 int32
	_ = v545
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v677 int32
	_ = v677
	var v711 int32
	_ = v711
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v782 int32
	_ = v782
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v815 int32
	_ = v815
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v970 int32
	_ = v970
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1091 int32
	_ = v1091
	var v1095 int32
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1107 int32
	_ = v1107
	var v1111 int32
	_ = v1111
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1124, v1124__h uint64
	_, _ = v1124, v1124__h
	var v1127 int32
	_ = v1127
	var v1128, v1128__h uint64
	_, _ = v1128, v1128__h
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1208 int32
	_ = v1208
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1240 int32
	_ = v1240
	var v1257 int32
	_ = v1257
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1287 int32
	_ = v1287
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1303 int32
	_ = v1303
	var v1328 int32
	_ = v1328
	var v1330 int64
	_ = v1330
	var v1332 int32
	_ = v1332
	var v1333, v1333__h uint64
	_, _ = v1333, v1333__h
	var v1336 int32
	_ = v1336
	var v1337, v1337__h uint64
	_, _ = v1337, v1337__h
	var v1340 int32
	_ = v1340
	var v1341, v1341__h uint64
	_, _ = v1341, v1341__h
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1413 int32
	_ = v1413
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1434 int32
	_ = v1434
	var v1439 int32
	_ = v1439
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1457 int32
	_ = v1457
	var v1462 int32
	_ = v1462
	var v1467 int32
	_ = v1467
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1485 int32
	_ = v1485
	var v1490 int32
	_ = v1490
	var v1495 int32
	_ = v1495
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1507 int32
	_ = v1507
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1523 int32
	_ = v1523
	var v1526 int32
	_ = v1526
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1555 int32
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1578 int32
	_ = v1578
	var v1582 int32
	_ = v1582
	var v1586 int32
	_ = v1586
	var v1590 int32
	_ = v1590
	var v1594 int32
	_ = v1594
	var v1598 int32
	_ = v1598
	var v1602 int32
	_ = v1602
	var v1606 int32
	_ = v1606
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1615 int32
	_ = v1615
	var v1619 int32
	_ = v1619
	var v1623 int32
	_ = v1623
	var v1627 int32
	_ = v1627
	var v1631 int32
	_ = v1631
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1638 int32
	_ = v1638
	var v1639 int32
	_ = v1639
	var v1642 int32
	_ = v1642
	var v1643 int32
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1650 int32
	_ = v1650
	var v1655 int32
	_ = v1655
	var v1660 int32
	_ = v1660
	var v1665 int32
	_ = v1665
	var v1670 int32
	_ = v1670
	var v1675 int32
	_ = v1675
	var v1680 int32
	_ = v1680
	var v1685 int32
	_ = v1685
	var v1690 int32
	_ = v1690
	var v1707 int32
	_ = v1707
	var v1708 int32
	_ = v1708
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1733 int32
	_ = v1733
	var v1738 int32
	_ = v1738
	var v1747 int32
	_ = v1747
	var v1752 int32
	_ = v1752
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1810 int32
	_ = v1810
	var v1812 int32
	_ = v1812
	var v1816 int32
	_ = v1816
	var v1820 int32
	_ = v1820
	var v1824 int32
	_ = v1824
	var v1828 int32
	_ = v1828
	var v1832 int32
	_ = v1832
	var v1836 int32
	_ = v1836
	var v1840 int32
	_ = v1840
	var v1844 int32
	_ = v1844
	var v1850 int32
	_ = v1850
	var v1851 int32
	_ = v1851
	var v1854 int32
	_ = v1854
	var v1858 int32
	_ = v1858
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1864 int32
	_ = v1864
	var v1865 int32
	_ = v1865
	var v1868 int32
	_ = v1868
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1875 int32
	_ = v1875
	var v1890 int32
	_ = v1890
	var v1891 int32
	_ = v1891
	var v1895 int32
	_ = v1895
	var v1916 int32
	_ = v1916
	var v1919 int32
	_ = v1919
	var v1920 int32
	_ = v1920
	var v1922 int32
	_ = v1922
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1930 int32
	_ = v1930
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1938 int32
	_ = v1938
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1979 int32
	_ = v1979
	var v1983 int32
	_ = v1983
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1988 int32
	_ = v1988
	var v2022 int32
	_ = v2022
	var v2023 int32
	_ = v2023
	var v2024 int32
	_ = v2024
	var v2028 int32
	_ = v2028
	var v2031 int32
	_ = v2031
	var v2032 int32
	_ = v2032
	var v2035 int32
	_ = v2035
	var v2036 int32
	_ = v2036
	var v2039 int32
	_ = v2039
	var v2040 int32
	_ = v2040
	var v2041 int32
	_ = v2041
	var v2043 int32
	_ = v2043
	var v2044 int32
	_ = v2044
	var v2058 int32
	_ = v2058
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2088 int32
	_ = v2088
	var v2094 int32
	_ = v2094
	var v2100 int32
	_ = v2100
	var v2106 int32
	_ = v2106
	var v2109 int32
	_ = v2109
	var v2146 int32
	_ = v2146
	var v2148 int32
	_ = v2148
	var v2159 int32
	_ = v2159
	var v2160 int32
	_ = v2160
	var v2164 int32
	_ = v2164
	var v2185 int32
	_ = v2185
	var v2187 int32
	_ = v2187
	var v2192 int32
	_ = v2192
	var v2231 int32
	_ = v2231
	var v2233 int32
	_ = v2233
	var v2237 int32
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2243 int32
	_ = v2243
	var v2244 int32
	_ = v2244
	var v2245 int32
	_ = v2245
	var v2247 int32
	_ = v2247
	var v2249 int32
	_ = v2249
	var v2250 int32
	_ = v2250
	var v2251 int32
	_ = v2251
	var v2255 int32
	_ = v2255
	var v2259 int32
	_ = v2259
	var v2266 int32
	_ = v2266
	var v2268 int32
	_ = v2268
	var v2270 int32
	_ = v2270
	var v2273 int32
	_ = v2273
	var v2280 int32
	_ = v2280
	var v2281 int32
	_ = v2281
	var v2318 int32
	_ = v2318
	var v2319 int32
	_ = v2319
	var v2322 int32
	_ = v2322
	var v2323 int32
	_ = v2323
	var v2344 int32
	_ = v2344
	var v2349 int32
	_ = v2349
	var v2358 int32
	_ = v2358
	var v2363 int32
	_ = v2363
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2368 int32
	_ = v2368
	var v2419 int32
	_ = v2419
	var v2420 int32
	_ = v2420
	var v2421 int32
	_ = v2421
	var v2427 int32
	_ = v2427
	var v2428 int32
	_ = v2428
	var v2429 int32
	_ = v2429
	var v2431 int32
	_ = v2431
	var v2433 int32
	_ = v2433
	var v2434 int32
	_ = v2434
	var v2435 int32
	_ = v2435
	var v2437 int32
	_ = v2437
	var v2443 int32
	_ = v2443
	var v2444 int32
	_ = v2444
	var v2445 int32
	_ = v2445
	var v2446 int32
	_ = v2446
	var v2448 int32
	_ = v2448
	var v2452 int32
	_ = v2452
	var v2454 int32
	_ = v2454
	var v2460 int32
	_ = v2460
	var v2461 int32
	_ = v2461
	var v2467 int32
	_ = v2467
	var v2474 int32
	_ = v2474
	var v2475 int32
	_ = v2475
	var v2509 int32
	_ = v2509
	var v2511 int32
	_ = v2511
	var v2513 int32
	_ = v2513
	var v2535 int32
	_ = v2535
	var v2537 int32
	_ = v2537
	var v2538 int32
	_ = v2538
	var v2547 int32
	_ = v2547
	var v2549 int32
	_ = v2549
	var v2550 int32
	_ = v2550
	var v2553 int32
	_ = v2553
	var v2554 int32
	_ = v2554
	var v2557 int32
	_ = v2557
	var v2561 int32
	_ = v2561
	var v2565 int32
	_ = v2565
	var v2569 int32
	_ = v2569
	var v2575 int32
	_ = v2575
	var v2576 int32
	_ = v2576
	var v2580 int32
	_ = v2580
	var v2581 int32
	_ = v2581
	var v2582 int32
	_ = v2582
	var v2585 int32
	_ = v2585
	var v2586 int32
	_ = v2586
	var v2589 int32
	_ = v2589
	var v2590 int32
	_ = v2590
	var v2591 int32
	_ = v2591
	var v2594 int32
	_ = v2594
	var v2597 int32
	_ = v2597
	var v2612 int32
	_ = v2612
	var v2613 int32
	_ = v2613
	var v2615 int32
	_ = v2615
	var v2638 int32
	_ = v2638
	var v2641 int32
	_ = v2641
	var v2642 int32
	_ = v2642
	var v2644 int32
	_ = v2644
	var v2645 int32
	_ = v2645
	var v2646 int32
	_ = v2646
	var v2648 int32
	_ = v2648
	var v2649 int32
	_ = v2649
	var v2652 int32
	_ = v2652
	var v2653 int32
	_ = v2653
	var v2656 int32
	_ = v2656
	var v2660 int32
	_ = v2660
	var v2661 int32
	_ = v2661
	var v2663 int32
	_ = v2663
	var v2675 int32
	_ = v2675
	var v2676 int32
	_ = v2676
	var v2701 int32
	_ = v2701
	var v2705 int32
	_ = v2705
	var v2708 int32
	_ = v2708
	var v2709 int32
	_ = v2709
	var v2710 int32
	_ = v2710
	var v2719 int32
	_ = v2719
	var v2744 int32
	_ = v2744
	var v2745 int32
	_ = v2745
	var v2748 int32
	_ = v2748
	var v2751 int32
	_ = v2751
	var v2752 int32
	_ = v2752
	var v2755 int32
	_ = v2755
	var v2756 int32
	_ = v2756
	var v2758 int32
	_ = v2758
	var v2759 int32
	_ = v2759
	var v2761 int32
	_ = v2761
	var v2762 int32
	_ = v2762
	var v2763 int32
	_ = v2763
	var v2764 int32
	_ = v2764
	var v2765 int32
	_ = v2765
	var v2778 int32
	_ = v2778
	var v2780 int32
	_ = v2780
	var v2804 int32
	_ = v2804
	var v2805 int32
	_ = v2805
	var v2806 int32
	_ = v2806
	var v2808 int32
	_ = v2808
	var v2812 int32
	_ = v2812
	var v2814 int32
	_ = v2814
	var v2818 int32
	_ = v2818
	var v2820 int32
	_ = v2820
	var v2824 int32
	_ = v2824
	var v2829 int32
	_ = v2829
	var v2841 int32
	_ = v2841
	var v2866 int32
	_ = v2866
	var v2877 int32
	_ = v2877
	var v2878 int32
	_ = v2878
	var v2882 int32
	_ = v2882
	var v2903 int32
	_ = v2903
	var v2905 int32
	_ = v2905
	var v2910 int32
	_ = v2910
	var v3015 int32
	_ = v3015
	var v3016 int32
	_ = v3016
	var v3019 int32
	_ = v3019
	var v3021 int32
	_ = v3021
	var v3022, v3022__h uint64
	_, _ = v3022, v3022__h
	var v3025 int32
	_ = v3025
	var v3026, v3026__h uint64
	_, _ = v3026, v3026__h
	var v3029 int32
	_ = v3029
	var v3034 int32
	_ = v3034
	var v3035 int32
	_ = v3035
	var v3076 int32
	_ = v3076
	var v3077 int32
	_ = v3077
	var v3078 int32
	_ = v3078
	var v3082 int32
	_ = v3082
	var v3087 int32
	_ = v3087
	var v3108 int32
	_ = v3108
	var v3123 int32
	_ = v3123
	var v3124 int32
	_ = v3124
	var v3125 int32
	_ = v3125
	var v3127 int32
	_ = v3127
	var v3128 int32
	_ = v3128
	var v3131 int32
	_ = v3131
	var v3136 int32
	_ = v3136
	var v3139 int32
	_ = v3139
	var v3140 int32
	_ = v3140
	var v3143 int32
	_ = v3143
	var v3151 int32
	_ = v3151
	var v3177 int32
	_ = v3177
	var v3178 int32
	_ = v3178
	var v3181 int32
	_ = v3181
	var v3182 int32
	_ = v3182
	var v3189 int32
	_ = v3189
	var v3192 int32
	_ = v3192
	var v3193 int32
	_ = v3193
	var v3205 int32
	_ = v3205
	var v3230 int32
	_ = v3230
	var v3232 int64
	_ = v3232
	var v3234 int32
	_ = v3234
	var v3235, v3235__h uint64
	_, _ = v3235, v3235__h
	var v3238 int32
	_ = v3238
	var v3239, v3239__h uint64
	_, _ = v3239, v3239__h
	var v3242 int32
	_ = v3242
	var v3243, v3243__h uint64
	_, _ = v3243, v3243__h
	var v3247 int32
	_ = v3247
	var v3248 int32
	_ = v3248
	var v3282 int32
	_ = v3282
	var v3285 int32
	_ = v3285
	var v3290 int32
	_ = v3290
	var v3308 int32
	_ = v3308
	var v3310 int32
	_ = v3310
	var v3311 int32
	_ = v3311
	var v3315 int32
	_ = v3315
	var v3316 int32
	_ = v3316
	var v3317 int32
	_ = v3317
	var v3324 int32
	_ = v3324
	var v3325 int32
	_ = v3325
	var v3326 int32
	_ = v3326
	var v3333 int32
	_ = v3333
	var v3334 int32
	_ = v3334
	var v3335 int32
	_ = v3335
	var v3339 int32
	_ = v3339
	var v3340 int32
	_ = v3340
	var v3342 int32
	_ = v3342
	var v3347 int32
	_ = v3347
	var v3352 int32
	_ = v3352
	var v3365 int32
	_ = v3365
	var v3366 int32
	_ = v3366
	var v3402 int32
	_ = v3402
	var v3405 int32
	_ = v3405
	var v3406 int32
	_ = v3406
	var v3407 int32
	_ = v3407
	var v3415 int32
	_ = v3415
	var v3416 int32
	_ = v3416
	var v3421 int32
	_ = v3421
	var v3422 int32
	_ = v3422
	var v3423 int32
	_ = v3423
	var v3424 int32
	_ = v3424
	var v3425 int32
	_ = v3425
	var v3434 int32
	_ = v3434
	var v3452 int32
	_ = v3452
	var v3453 int32
	_ = v3453
	var v3456 int32
	_ = v3456
	var v3495 int32
	_ = v3495
	var v3496 int32
	_ = v3496
	var v3510 int32
	_ = v3510
	var v3526 int32
	_ = v3526
	v7 = int32(0)
	v33 = m.G0
	v35 = v33 - int32(304)
	m.G0 = v35
	base.MemoryCopy(m, l1, l4, int32(172))
	base.MemoryFill(m, l1, v7, int32(120))
	if l5 == v7 {
		v3510 = v35
		v3526 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v3510 + int32(304)
	return v3526
L2:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v46 = l0
	v47 = l1
	v48 = l2
	v49 = l3
	v50 = l4
	v51 = l5
	v59 = v35
	v76 = v7
	v77 = v45
	goto L4
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 32, 4))) = v1507
	v3495 = F_my_snprintf(m, v46, int32(128), int32(8473299), v59+int32(32))
	mBase = m.M
	v3496 = m.ExcPending
	if v3496 != 0 {
		goto L11
	} else {
		goto L522
	}
L4:
	;
	if v51&int32(1) == int32(0) {
		v3421 = v46
		v3422 = v47
		v3423 = v48
		v3424 = v49
		v3425 = v50
		v3434 = v59
		v3452 = v77
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v3510 = v3434
	v3526 = int32(0)
	goto L1
L6:
	;
	v3453 = int32(1)
	v3456 = int32(base.Ui32(v51) >> (uint(v3453) % 32))
	if v3456 != 0 {
		v46 = v3421
		v47 = v3422
		v48 = v3423
		v49 = v3424
		v50 = v3425
		v51 = v3456
		v59 = v3434
		v76 = v76 + v3453
		v77 = v3452
		goto L4
	} else {
		goto L521
	}
L7:
	;
	v83 = v76 * int32(40)
	v84 = v50 + v83
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v85 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v88 = int32(1)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v76 + v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v89
	v96 = F_my_snprintf(m, v46, int32(127), int32(8840655), v59)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v100 = v47 + v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v85
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	if v104 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	return int32(0)
L12:
	;
	v3510 = v59
	v3526 = v88
	goto L1
L13:
	;
	v204 = int32(base.Ui32(v85+int32(1)) >> (uint(int32(8)) % 32))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v206 = m.T0[v205].(func(*base.Module, int32) int32)(m, v204)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L11
	} else {
		goto L26
	}
L14:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	v114 = v107
	v115 = v104
	goto L15
L15:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(40))), 0, 4)))
	if base.Ui32(v85) < base.Ui32(v142) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 160, 4))) = v152
	v166 = F_my_snprintf(m, v46, int32(128), int32(8721398), v59+int32(160))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L11
	} else {
		goto L25
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 144, 4))) = v142
	v149 = F_my_snprintf(m, v46, int32(128), int32(8721362), v59+int32(144))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L11
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if base.Ui32(v152) <= base.Ui32(v153) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v3510 = v59
	v3526 = int32(1)
	goto L1
L21:
	;
	v158 = v115 - int32(1)
	if v158 == int32(0) {
		goto L13
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L16
L24:
	;
	v114 = v114 + int32(88)
	v115 = v158
	goto L15
L25:
	;
	v3510 = v59
	v3526 = int32(1)
	goto L1
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4))) = v206
	v209 = int32(1)
	if v206 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v213 = v204 << (uint(int32(2)) % 32)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v215 = m.T0[v214].(func(*base.Module, int32) int32)(m, v213)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L11
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))) = v215
	if v215 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L29
	}
L29:
	;
	if v204 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	base.MemoryCopy(m, v220, v221, v204)
	goto L32
L31:
	;
	goto L32
L32:
	;
	if v213 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	base.MemoryCopy(m, v223, v224, v213)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	if v226 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v204 != 0 {
		goto L55
	} else {
		goto L56
	}
L37:
	;
	v336 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v230 = int32(0)
	v239 = v230
	v240 = v230
	v244 = v226
	v252 = v230
	goto L40
L40:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	v266 = v265 + v239
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(44))), 0, 4)))
	if v269 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v336 = v311
	goto L36
L42:
	;
	v315 = v240 + int32(1)
	if base.Ui32(v315) < base.Ui32(v310) {
		v239 = v239 + int32(88)
		v240 = v315
		v244 = v310
		v252 = v311
		goto L40
	} else {
		goto L54
	}
L43:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(40))), 0, 4)))
	v276 = int32(base.Ui32(v274) >> (uint(int32(8)) % 32))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(4))), 0, 4)))
	if v279 != 0 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	goto L45
L45:
	;
	v310 = v244
	v311 = v252 + int32(1)
	goto L42
L46:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v276<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v310 = v305
	v311 = v252
	goto L42
L47:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v282 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v276)), 0, 1))) = uint8(v282)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(base.Ui32(v285)>>(uint(int32(8))%32)))), 0, 1))))
	if v289 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v291 = v289
	goto L52
L51:
	;
	v291 = int32(3)
	goto L52
L52:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v293 = v292 + v276
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	if base.Ui32(v291) <= base.Ui32(v294) {
		goto L46
	} else {
		goto L53
	}
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))) = uint8(v291)
	goto L46
L54:
	;
	goto L41
L55:
	;
	v350 = int32(0)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v362 = v350
	v369 = v350
	goto L58
L56:
	;
	goto L57
L57:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if base.Ui32(int32(4)) < base.Ui32(base.I32_rotl(v711, int32(24))-int32(8)) {
		goto L126
	} else {
		goto L127
	}
L58:
	;
	v388 = v362 << (uint(int32(2)) % 32)
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+v389)), 0, 4)))
	if v391 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	v677 = v362 + int32(1)
	if v677 != v204 {
		v362 = v677
		v369 = v369 + int32(256)
		goto L58
	} else {
		goto L121
	}
L61:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v362)), 0, 1))))
	if v394 == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+v362)), 0, 1))))
	v401 = v394 << (uint(int32(9)) % 32)
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v403 = m.T0[v402].(func(*base.Module, int32) int32)(m, v401)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L11
	} else {
		goto L63
	}
L63:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v388)), 0, 4))) = v403
	if v399 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	if v403 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if v403 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L77
	}
L67:
	;
	if v401 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411+v388)), 0, 4)))
	base.MemoryFill(m, v413, int32(0), v401)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v422 = int32(0)
	goto L71
L71:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v362)), 0, 1))))
	v452 = v450 << (uint(int32(1)) % 32)
	if v452 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L60
L73:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453+v388)), 0, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456+v362)), 0, 1))))
	v460 = int32(1)
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+v388)), 0, 4)))
	base.MemoryCopy(m, v455+v422*v458<<(uint(v460)%32), v465+v422*v450<<(uint(v460)%32), v452)
	goto L75
L74:
	;
	goto L75
L75:
	;
	v472 = v422 + int32(1)
	if v472 != int32(256) {
		v422 = v472
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	if v401 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+v388)), 0, 4)))
	base.MemoryFill(m, v480, int32(0), v401)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v484 = int32(base.Ui32(v362) >> (uint(int32(7)) % 32))
	v500 = int32(0)
	goto L81
L81:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+v388)), 0, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526+v362)), 0, 1))))
	v532 = v525 + v500*v528<<(uint(int32(1))%32)
	v533 = int32(0)
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
	switch v535 {
	case 0:
		goto L86
	case 1:
		v631 = int32(32)
		v632 = v533
		goto L83
	case 2:
		goto L85
	default:
		goto L84
	}
L82:
	;
	goto L60
L83:
	;
	v634 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 4, 2))) = uint16(v634)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 2, 2))) = uint16(v632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 2))) = uint16(v631)
	v639 = v500 + int32(1)
	if v639 != int32(256) {
		v500 = v639
		goto L81
	} else {
		goto L120
	}
L84:
	;
	v631 = int32(1)
	v632 = v533
	goto L83
L85:
	;
	v631 = int32(2)
	v632 = v533
	goto L83
L86:
	;
	v536 = v500 + v369
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v537) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	if base.Ui32(int32(20992)) <= base.Ui32(v536-int32(19968)) {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	goto L89
L89:
	;
	if base.Ui32(v536-int32(19968)) < base.Ui32(int32(20902)) {
		goto L114
	} else {
		goto L115
	}
L90:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v536, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L97
	} else {
		goto L98
	}
L91:
	;
	v545 = v536 - int32(64014)
	if base.Ui32(int32(27)) < base.Ui32(v545) {
		goto L90
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v631 = v484 - int32(1216)
	v632 = v536 | int32(-32768)
	goto L83
L94:
	;
	if int32(1)<<(uint(v545)%32)&int32(241827947) == int32(0) {
		goto L90
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	if base.B2i32(v536&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v536-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L102
	} else {
		goto L103
	}
L97:
	;
	v631 = v484 - int32(1152)
	v632 = v536 | int32(-32768)
	goto L83
L98:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v536-int32(183970)) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v536-int32(191457)) {
		goto L97
	} else {
		goto L100
	}
L100:
	;
	if base.Ui32(v536-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L96
	} else {
		goto L101
	}
L101:
	;
	goto L97
L102:
	;
	v631 = int32(64256)
	v632 = v536 + int32(4096) | int32(-32768)
	goto L83
L103:
	;
	goto L104
L104:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v536-int32(111360)) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v631 = int32(64257)
	v632 = v536 + int32(20112) | int32(-32768)
	goto L83
L106:
	;
	goto L107
L107:
	;
	v606 = base.B2i32(base.Ui32(v536-int32(101632)) < base.Ui32(int32(-512)))
	if base.Ui32(v536-int32(101632)) < base.Ui32(int32(-512)) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v607 = v484 - int32(1088)
	goto L110
L109:
	;
	v607 = int32(-1278)
	goto L110
L110:
	;
	if base.Ui32(v536-int32(101632)) < base.Ui32(int32(-512)) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v610 = v536
	goto L113
L112:
	;
	v610 = v536 + int32(29952)
	goto L113
L113:
	;
	v631 = v607
	v632 = v610 | int32(-32768)
	goto L83
L114:
	;
	v620 = int32(-1216)
	goto L116
L115:
	;
	v620 = int32(-1088)
	goto L116
L116:
	;
	if base.Ui32(v536-int32(13312)) < base.Ui32(int32(6582)) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v625 = int32(-1152)
	goto L119
L118:
	;
	v625 = v620
	goto L119
L119:
	;
	v631 = v625 + v484
	v632 = v536 | int32(-32768)
	goto L83
L120:
	;
	goto L82
L121:
	;
	goto L59
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 36, 4))) = v3416
	v3421 = v46
	v3422 = v47
	v3423 = v48
	v3424 = v49
	v3425 = v50
	v3434 = v59
	v3452 = v77
	goto L6
L123:
	;
	v3405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v3406 = m.T0[v3405].(func(*base.Module, int32) int32)(m, int32(918016))
	mBase = m.M
	v3407 = m.ExcPending
	if v3407 != 0 {
		goto L11
	} else {
		goto L516
	}
L124:
	;
	F_abort(m)
	mBase = m.M
	v3402 = m.ExcPending
	if v3402 != 0 {
		goto L11
	} else {
		goto L515
	}
L125:
	;
	v3282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 84, 4)))
	if v3282 != int32(1) {
		v3421 = v46
		v3422 = v47
		v3423 = v48
		v3424 = v49
		v3425 = v50
		v3434 = v59
		v3452 = v77
		goto L6
	} else {
		goto L495
	}
L126:
	;
	v1507 = v336 + v349
	if v1507 != 0 {
		goto L243
	} else {
		goto L244
	}
L127:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 36, 4)))
	if v718 == int32(0) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 1))))
	if v721 != 0 {
		goto L126
	} else {
		goto L129
	}
L129:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	if v722 != 0 {
		goto L126
	} else {
		goto L130
	}
L130:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v723) {
		goto L126
	} else {
		goto L131
	}
L131:
	;
	v727 = v723 * int32(40)
	if v84 != v727+int32(18183584) {
		goto L126
	} else {
		goto L132
	}
L132:
	;
	if v100 != int32(base.Ui32(v711)>>(uint(int32(8))%32))&int32(7)*int32(4472)+int32(18893440)+v727 {
		goto L126
	} else {
		goto L133
	}
L133:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v741 != int32(1114111) {
		goto L126
	} else {
		goto L134
	}
L134:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v744 != int32(939) {
		goto L126
	} else {
		goto L135
	}
L135:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v749 = m.T0[v748].(func(*base.Module, int32) int32)(m, int32(56340))
	mBase = m.M
	v750 = m.ExcPending
	if v750 != 0 {
		goto L11
	} else {
		goto L136
	}
L136:
	;
	if v749 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L137
	}
L137:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v755 = m.T0[v754].(func(*base.Module, int32) int32)(m, int32(4096))
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L11
	} else {
		goto L138
	}
L138:
	;
	if v755 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L139
	}
L139:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v761 = m.T0[v760].(func(*base.Module, int32) int32)(m, int32(245760))
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L11
	} else {
		goto L140
	}
L140:
	;
	if v761 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L141
	}
L141:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	base.MemoryCopy(m, v749, v765, int32(56340))
	v772 = int32(4096)
	base.MemoryCopy(m, v755, v723<<(uint(int32(12))%32)+int32(10148368), v772)
	v774 = int32(245760)
	base.MemoryCopy(m, v761, v723*v774+int32(10160656), v774)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = v755
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v749
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 32, 4))) = v761
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v782
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 4))) = v772
	v788 = F_getenv(m, int32(8762623))
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L11
	} else {
		goto L142
	}
L142:
	;
	if v788 == int32(0) {
		goto L125
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 176, 4))) = int32(0)
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	v796 = v794 * int32(60)
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v798 = m.T0[v797].(func(*base.Module, int32) int32)(m, v796)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L11
	} else {
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 180, 4))) = v798
	if v798 == int32(0) {
		goto L124
	} else {
		goto L145
	}
L145:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v805 = m.T0[v804].(func(*base.Module, int32) int32)(m, int32(4096))
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L11
	} else {
		goto L146
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 184, 4))) = v805
	if v805 == int32(0) {
		goto L124
	} else {
		goto L147
	}
L147:
	;
	if v796 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	base.MemoryFill(m, v798, int32(0), v796)
	goto L150
L149:
	;
	goto L150
L150:
	;
	base.MemoryFill(m, v805, int32(0), int32(4096))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v815 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v834 = int32(0)
	v839 = int32(8)
	goto L154
L152:
	;
	goto L153
L153:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 168, 8))) = int64(4096)
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v1174 = m.T0[v1173].(func(*base.Module, int32) int32)(m, int32(245760))
	mBase = m.M
	v1175 = m.ExcPending
	if v1175 != 0 {
		goto L11
	} else {
		goto L195
	}
L154:
	;
	v850 = int32(0)
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	v853 = v834 * int32(60)
	v854 = v851 + v853
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 4)))
	if v855 == v850 {
		v878 = v850
		goto L156
	} else {
		goto L157
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 176, 4))) = v1134
	goto L153
L156:
	;
	v881 = v805 + v855&int32(4095)
	v882 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 0, 1))))
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 58, 1))))
	if v885 != 0 {
		goto L165
	} else {
		goto L166
	}
L157:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 4, 4)))
	if v859 == int32(0) {
		v878 = int32(1)
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4)))
	if v863 == int32(0) {
		v878 = int32(2)
		goto L156
	} else {
		goto L159
	}
L159:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 12, 4)))
	if v867 == int32(0) {
		v878 = int32(3)
		goto L156
	} else {
		goto L160
	}
L160:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 16, 4)))
	if v871 == int32(0) {
		v878 = int32(4)
		goto L156
	} else {
		goto L161
	}
L161:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 20, 4)))
	if v876 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v877 = int32(6)
	goto L164
L163:
	;
	v877 = int32(5)
	goto L164
L164:
	;
	v878 = v877
	goto L156
L165:
	;
	v886 = int32(64)
	goto L167
L166:
	;
	v886 = int32(1)
	goto L167
L167:
	;
	v887 = v882 | v886
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 0, 1))) = uint8(v887)
	v890 = v878 - int32(1)
	if base.Ui32(int32(2)) <= base.Ui32(v890) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v893 = int32(4)
	if v878 != int32(3) {
		goto L172
	} else {
		goto L173
	}
L169:
	;
	v1072 = int32(1)
	goto L170
L170:
	;
	v1073 = int32(2)
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854+v1072<<(uint(v1073)%32))), 0, 4)))
	v1079 = v805 + v1076&int32(4095)
	v1080 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 0, 1))))
	if v885 != 0 {
		goto L179
	} else {
		goto L180
	}
L171:
	;
	v1072 = v890
	goto L170
L172:
	;
	v908 = v893
	v909 = v851 + v839
	v913 = int32(2)
	goto L175
L173:
	;
	v970 = v893
	v996 = int32(1)
	goto L174
L174:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854+v996<<(uint(int32(2))%32))), 0, 4)))
	v1003 = v805 + v1000&int32(4095)
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 1))))
	v1005 = v1004 | v970
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 1))) = uint8(v1005)
	goto L171
L175:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909-int32(4))), 0, 4)))
	v937 = int32(4095)
	v939 = v805 + v936&v937
	v940 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 0, 1))))
	v941 = v940 | v908
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 0, 1))) = uint8(v941)
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 4)))
	v946 = v805 + v943&v937
	v947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 0, 1))))
	v950 = v947 | v908<<(uint(int32(1))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 0, 1))) = uint8(v950)
	v954 = int32(2)
	v955 = v908 << (uint(v954) % 32)
	v957 = v913 + v954
	if v878&int32(6) != v957 {
		v908 = v955
		v909 = v909 + int32(8)
		v913 = v957
		goto L175
	} else {
		goto L177
	}
L176:
	;
	if v878&int32(1) == int32(0) {
		goto L171
	} else {
		goto L178
	}
L177:
	;
	goto L176
L178:
	;
	v970 = v955
	v996 = v957 - int32(1)
	goto L174
L179:
	;
	v1083 = int32(-128)
	goto L181
L180:
	;
	v1083 = v1073
	goto L181
L181:
	;
	v1084 = v1080 | v1083
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 0, 1))) = uint8(v1084)
	v1086 = v853 + v798
	if v878 != 0 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 58, 1))) = uint8(v885)
	v1121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 56, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 56, 2))) = uint16(v1121)
	v1123 = int32(40)
	v1127 = int32(24)
	base.Simd_p_fx723(m, v854, v1086)
	v1134 = v834 + int32(1)
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v1134 != v1135 {
		v834 = v1134
		v839 = v839 + int32(60)
		goto L154
	} else {
		goto L194
	}
L183:
	;
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 0, 4))) = v1087
	if v878 == int32(1) {
		goto L186
	} else {
		goto L187
	}
L184:
	;
	goto L185
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086+v878<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L182
L186:
	;
	if base.Ui32(int32(5)) < base.Ui32(v878) {
		goto L182
	} else {
		goto L193
	}
L187:
	;
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 4, 4))) = v1091
	if v878 == int32(2) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 8, 4))) = v1095
	if v878 == int32(3) {
		goto L186
	} else {
		goto L189
	}
L189:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 12, 4))) = v1099
	if v878 == int32(4) {
		goto L186
	} else {
		goto L190
	}
L190:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 16, 4))) = v1103
	if v878 == int32(5) {
		goto L186
	} else {
		goto L191
	}
L191:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 20, 4))) = v1107
	if v878 == int32(6) {
		goto L186
	} else {
		goto L192
	}
L192:
	;
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 24, 4))) = v1111
	goto L186
L193:
	;
	goto L185
L194:
	;
	goto L155
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 172, 4))) = v1174
	if v1174 == int32(0) {
		goto L124
	} else {
		goto L196
	}
L196:
	;
	v1179 = int32(0)
	base.MemoryFill(m, v1174, v1179, int32(245760))
	v1183 = v59 + int32(168)
	v1186 = v59 + int32(176)
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186)), 0, 4)))
	if v1187 != 0 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	if v1413 != 0 {
		goto L124
	} else {
		goto L211
	}
L198:
	;
	v1208 = v1179
	goto L201
L199:
	;
	goto L200
L200:
	;
	v1413 = int32(0)
	goto L197
L201:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 4, 4)))
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186)), 4, 4)))
	v1222 = int32(60)
	v1224 = v1221 + v1208*v1222
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 0, 4)))
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 4, 4)))
	v1233 = (v1225*int32(465) + v1228) << (uint(int32(2)) % 32) & int32(4092)
	v1236 = v1220 + v1233*v1222
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 4)))
	if v1237 == int32(0) {
		v1303 = v1236
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L200
L203:
	;
	v1328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 56, 4))) = v1328
	v1330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 48, 8))) = v1330
	v1332 = int32(32)
	v1336 = int32(16)
	v1340 = int32(0)
	base.Simd_p_fx38(m, v1224, v1303)
	v1345 = v1208 + int32(1)
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186)), 0, 4)))
	if base.Ui32(v1345) < base.Ui32(v1346) {
		v1208 = v1345
		goto L201
	} else {
		goto L210
	}
L204:
	;
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 0, 4)))
	v1257 = int32(0)
	goto L205
L205:
	;
	v1274 = v1257 + v1233
	v1275 = base.I32_rem_u_s(v1274, v1240)
	v1278 = v1220 + v1275*int32(60)
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 0, 4)))
	if v1279 == int32(0) {
		v1303 = v1278
		goto L203
	} else {
		goto L207
	}
L207:
	;
	if v1257 == int32(4094) {
		v1413 = int32(1)
		goto L197
	} else {
		goto L208
	}
L208:
	;
	v1287 = base.I32_rem_u_s(v1274+int32(1), v1240)
	v1290 = v1220 + v1287*int32(60)
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 0, 4)))
	if v1291 == int32(0) {
		v1303 = v1290
		goto L203
	} else {
		goto L209
	}
L209:
	;
	v1257 = v1257 + int32(2)
	goto L205
L210:
	;
	goto L202
L211:
	;
	goto L214
L212:
	;
	if v1439 != 0 {
		goto L124
	} else {
		goto L221
	}
L213:
	;
	goto L212
L214:
	;
	v1420 = v749
	v1421 = v798
	v1422 = int32(56340)
	goto L215
L215:
	;
	v1426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 0, 1))))
	v1427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1421)), 0, 1))))
	if v1426 == v1427 {
		goto L217
	} else {
		goto L218
	}
L216:
	;
	v1439 = v1426 - v1427
	goto L213
L217:
	;
	v1429 = int32(1)
	v1434 = v1422 - v1429
	if v1434 != 0 {
		v1420 = v1420 + v1429
		v1421 = v1421 + v1429
		v1422 = v1434
		goto L215
	} else {
		goto L220
	}
L218:
	;
	goto L219
L219:
	;
	goto L216
L220:
	;
	v1439 = int32(0)
	goto L213
L221:
	;
	goto L224
L222:
	;
	if v1467 != 0 {
		goto L124
	} else {
		goto L231
	}
L223:
	;
	goto L222
L224:
	;
	v1448 = v755
	v1449 = v805
	v1450 = int32(4096)
	goto L225
L225:
	;
	v1454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 1))))
	v1455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1449)), 0, 1))))
	if v1454 == v1455 {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	v1467 = v1454 - v1455
	goto L223
L227:
	;
	v1457 = int32(1)
	v1462 = v1450 - v1457
	if v1462 != 0 {
		v1448 = v1448 + v1457
		v1449 = v1449 + v1457
		v1450 = v1462
		goto L225
	} else {
		goto L230
	}
L228:
	;
	goto L229
L229:
	;
	goto L226
L230:
	;
	v1467 = int32(0)
	goto L223
L231:
	;
	goto L234
L232:
	;
	if v1495 != 0 {
		goto L124
	} else {
		goto L241
	}
L233:
	;
	goto L232
L234:
	;
	v1476 = v761
	v1477 = v1174
	v1478 = int32(245760)
	goto L235
L235:
	;
	v1482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 1))))
	v1483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1477)), 0, 1))))
	if v1482 == v1483 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	v1495 = v1482 - v1483
	goto L233
L237:
	;
	v1485 = int32(1)
	v1490 = v1478 - v1485
	if v1490 != 0 {
		v1476 = v1476 + v1485
		v1477 = v1477 + v1485
		v1478 = v1490
		goto L235
	} else {
		goto L240
	}
L238:
	;
	goto L239
L239:
	;
	goto L236
L240:
	;
	v1495 = int32(0)
	goto L233
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 132, 4))) = v723
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 128, 4))) = v711
	v1503 = F_fprintf(m, v77, int32(8945987), v59+int32(128))
	mBase = m.M
	v1504 = m.ExcPending
	if v1504 != 0 {
		goto L11
	} else {
		goto L242
	}
L242:
	;
	goto L125
L243:
	;
	v1509 = v1507 * int32(60)
	v1510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v1511 = m.T0[v1510].(func(*base.Module, int32) int32)(m, v1509)
	mBase = m.M
	v1512 = m.ExcPending
	if v1512 != 0 {
		goto L11
	} else {
		goto L246
	}
L244:
	;
	goto L245
L245:
	;
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	if v1532 != 0 {
		goto L253
	} else {
		goto L254
	}
L246:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v1511
	if v1511 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L247
	}
L247:
	;
	v1517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v1518 = m.T0[v1517].(func(*base.Module, int32) int32)(m, int32(4096))
	mBase = m.M
	v1519 = m.ExcPending
	if v1519 != 0 {
		goto L11
	} else {
		goto L248
	}
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4))) = v1518
	if v1518 == int32(0) {
		v3510 = v59
		v3526 = v209
		goto L1
	} else {
		goto L249
	}
L249:
	;
	if v1509 != 0 {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v1523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	base.MemoryFill(m, v1523, int32(0), v1509)
	goto L252
L251:
	;
	goto L252
L252:
	;
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4)))
	base.MemoryFill(m, v1526, int32(0), int32(4096))
	goto L245
L253:
	;
	v1533 = int32(0)
	v1555 = v1533
	v1557 = int32(48)
	v1558 = v1533
	v1559 = int32(40)
	goto L256
L254:
	;
	goto L255
L255:
	;
	v2509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v2509 != 0 {
		goto L426
	} else {
		goto L427
	}
L256:
	;
	v1569 = int32(0)
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	v1573 = v1570 + v1555*int32(88)
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 0, 4)))
	if v1574 == v1569 {
		v1613 = v1569
		goto L258
	} else {
		goto L259
	}
L257:
	;
	goto L255
L258:
	;
	v1614 = int32(0)
	v1615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 40, 4)))
	if v1615 == v1614 {
		v1638 = v1614
		goto L271
	} else {
		goto L272
	}
L259:
	;
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 4, 4)))
	if v1578 == int32(0) {
		v1613 = int32(1)
		goto L258
	} else {
		goto L260
	}
L260:
	;
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 8, 4)))
	if v1582 == int32(0) {
		v1613 = int32(2)
		goto L258
	} else {
		goto L261
	}
L261:
	;
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 12, 4)))
	if v1586 == int32(0) {
		v1613 = int32(3)
		goto L258
	} else {
		goto L262
	}
L262:
	;
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 16, 4)))
	if v1590 == int32(0) {
		v1613 = int32(4)
		goto L258
	} else {
		goto L263
	}
L263:
	;
	v1594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 20, 4)))
	if v1594 == int32(0) {
		v1613 = int32(5)
		goto L258
	} else {
		goto L264
	}
L264:
	;
	v1598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 24, 4)))
	if v1598 == int32(0) {
		v1613 = int32(6)
		goto L258
	} else {
		goto L265
	}
L265:
	;
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 28, 4)))
	if v1602 == int32(0) {
		v1613 = int32(7)
		goto L258
	} else {
		goto L266
	}
L266:
	;
	v1606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 32, 4)))
	if v1606 == int32(0) {
		v1613 = int32(8)
		goto L258
	} else {
		goto L267
	}
L267:
	;
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 36, 4)))
	if v1611 != 0 {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1612 = int32(10)
	goto L270
L269:
	;
	v1612 = int32(9)
	goto L270
L270:
	;
	v1613 = v1612
	goto L258
L271:
	;
	v1639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4)))
	if v1639 == int32(1) {
		goto L282
	} else {
		goto L283
	}
L272:
	;
	v1619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 44, 4)))
	if v1619 == int32(0) {
		v1638 = int32(1)
		goto L271
	} else {
		goto L273
	}
L273:
	;
	v1623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 48, 4)))
	if v1623 == int32(0) {
		v1638 = int32(2)
		goto L271
	} else {
		goto L274
	}
L274:
	;
	v1627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 52, 4)))
	if v1627 == int32(0) {
		v1638 = int32(3)
		goto L271
	} else {
		goto L275
	}
L275:
	;
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 56, 4)))
	if v1631 == int32(0) {
		v1638 = int32(4)
		goto L271
	} else {
		goto L276
	}
L276:
	;
	v1636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 60, 4)))
	if v1636 != 0 {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1637 = int32(6)
	goto L279
L278:
	;
	v1637 = int32(5)
	goto L279
L279:
	;
	v1638 = v1637
	goto L271
L280:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v1638) {
		goto L361
	} else {
		goto L362
	}
L281:
	;
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646)), 124, 4)))
	if v1574 == int32(0) {
		v1810 = v1573
		goto L287
	} else {
		goto L288
	}
L282:
	;
	v1642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 64, 4)))
	if v1642 != 0 {
		goto L281
	} else {
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	v1643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 80, 4)))
	if v1643 != int32(1) {
		v1854 = v1613
		goto L280
	} else {
		goto L286
	}
L285:
	;
	goto L284
L286:
	;
	goto L281
L287:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1810)), 0, 4))) = v1647
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 0, 4)))
	if v1812 == int32(0) {
		goto L330
	} else {
		goto L331
	}
L288:
	;
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 4, 4)))
	if v1650 == int32(0) {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1810 = v1573 + int32(4)
	goto L287
L290:
	;
	goto L291
L291:
	;
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 8, 4)))
	if v1655 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v1810 = v1573 + int32(8)
	goto L287
L293:
	;
	goto L294
L294:
	;
	v1660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 12, 4)))
	if v1660 == int32(0) {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v1810 = v1573 + int32(12)
	goto L287
L296:
	;
	goto L297
L297:
	;
	v1665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 16, 4)))
	if v1665 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1810 = v1573 + int32(16)
	goto L287
L299:
	;
	goto L300
L300:
	;
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 20, 4)))
	if v1670 == int32(0) {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1810 = v1573 + int32(20)
	goto L287
L302:
	;
	goto L303
L303:
	;
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 24, 4)))
	if v1675 == int32(0) {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1810 = v1573 + int32(24)
	goto L287
L305:
	;
	goto L306
L306:
	;
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 28, 4)))
	if v1680 == int32(0) {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v1810 = v1573 + int32(28)
	goto L287
L308:
	;
	goto L309
L309:
	;
	v1685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 32, 4)))
	if v1685 == int32(0) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v1810 = v1573 + int32(32)
	goto L287
L311:
	;
	goto L312
L312:
	;
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 36, 4)))
	if v1690 == int32(0) {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v1810 = v1573 + int32(36)
	goto L287
L314:
	;
	goto L315
L315:
	;
	if v1613 == int32(0) {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 96, 4))) = int32(8560948)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 100, 4))) = v59 + int32(176)
	v1808 = F_my_snprintf(m, v46, int32(128), int32(8908001), v59+int32(96))
	mBase = m.M
	v1809 = m.ExcPending
	if v1809 != 0 {
		goto L11
	} else {
		goto L329
	}
L317:
	;
	v1707 = int32(0)
	v1708 = v1558 + v1570
	v1711 = int32(128)
	v1712 = int32(1)
	goto L318
L318:
	;
	v1733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 112, 4))) = v1733
	v1738 = int32(8707403)
	if base.Ui32(v1733&int32(-33)-int32(65)) < base.Ui32(int32(26)) {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	goto L316
L320:
	;
	v1747 = v1738
	goto L322
L321:
	;
	v1747 = int32(8721355)
	goto L322
L322:
	;
	if base.Ui32(v1733-int32(48)) < base.Ui32(int32(10)) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1752 = v1738
	goto L325
L324:
	;
	v1752 = v1747
	goto L325
L325:
	;
	v1755 = F_my_snprintf(m, v59+int32(176)+v1707, v1711, v1752, v59+int32(112))
	mBase = m.M
	v1756 = m.ExcPending
	if v1756 != 0 {
		goto L11
	} else {
		goto L326
	}
L326:
	;
	v1757 = v1755 + v1707
	if v1757 == int32(128) {
		goto L316
	} else {
		goto L327
	}
L327:
	;
	if base.Ui32(v1712) < base.Ui32(v1613) {
		v1707 = v1757
		v1708 = v1708 + int32(4)
		v1711 = int32(128) - v1757
		v1712 = v1712 + int32(1)
		goto L318
	} else {
		goto L328
	}
L328:
	;
	goto L319
L329:
	;
	v3510 = v59
	v3526 = v209
	goto L1
L330:
	;
	v1854 = int32(0)
	goto L280
L331:
	;
	goto L332
L332:
	;
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 4, 4)))
	if v1816 == int32(0) {
		goto L333
	} else {
		goto L334
	}
L333:
	;
	v1854 = int32(1)
	goto L280
L334:
	;
	goto L335
L335:
	;
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 8, 4)))
	if v1820 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	v1854 = int32(2)
	goto L280
L337:
	;
	goto L338
L338:
	;
	v1824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 12, 4)))
	if v1824 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v1854 = int32(3)
	goto L280
L340:
	;
	goto L341
L341:
	;
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 16, 4)))
	if v1828 == int32(0) {
		goto L342
	} else {
		goto L343
	}
L342:
	;
	v1854 = int32(4)
	goto L280
L343:
	;
	goto L344
L344:
	;
	v1832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 20, 4)))
	if v1832 == int32(0) {
		goto L345
	} else {
		goto L346
	}
L345:
	;
	v1854 = int32(5)
	goto L280
L346:
	;
	goto L347
L347:
	;
	v1836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 24, 4)))
	if v1836 == int32(0) {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1854 = int32(6)
	goto L280
L349:
	;
	goto L350
L350:
	;
	v1840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 28, 4)))
	if v1840 == int32(0) {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	v1854 = int32(7)
	goto L280
L352:
	;
	goto L353
L353:
	;
	v1844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 32, 4)))
	if v1844 == int32(0) {
		goto L354
	} else {
		goto L355
	}
L354:
	;
	v1854 = int32(8)
	goto L280
L355:
	;
	goto L356
L356:
	;
	v1850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 36, 4)))
	if v1850 != 0 {
		goto L357
	} else {
		goto L358
	}
L357:
	;
	v1851 = int32(10)
	goto L359
L358:
	;
	v1851 = int32(9)
	goto L359
L359:
	;
	v1854 = v1851
	goto L280
L360:
	;
	if v2281 != 0 {
		goto L398
	} else {
		goto L399
	}
L361:
	;
	v1858 = v1573 + int32(40)
	v1860 = v100 + int32(20)
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 4)))
	v1864 = v1861 + v1615&int32(4095)
	v1865 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1864)), 0, 1))))
	v1868 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 84, 1))))
	if v1868 != 0 {
		goto L364
	} else {
		goto L365
	}
L362:
	;
	goto L363
L363:
	;
	v2243 = int32(base.Ui32(v1615) >> (uint(int32(8)) % 32))
	v2244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v2245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if base.Ui32(v2245) < base.Ui32(v1615) {
		goto L394
	} else {
		goto L395
	}
L364:
	;
	v1869 = int32(64)
	goto L366
L365:
	;
	v1869 = int32(1)
	goto L366
L366:
	;
	v1870 = v1865 | v1869
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1864)), 0, 1))) = uint8(v1870)
	if v1638 == int32(2) {
		goto L367
	} else {
		goto L368
	}
L367:
	;
	v2022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 4)))
	v2023 = int32(2)
	v2024 = v1638 << (uint(v2023) % 32)
	v2028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858+v2024-int32(4))), 0, 4)))
	v2031 = v2022 + v2028&int32(4095)
	v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2031)), 0, 1))))
	if v1868 != 0 {
		goto L376
	} else {
		goto L377
	}
L368:
	;
	v1875 = int32(4)
	if v1638 != int32(3) {
		goto L369
	} else {
		goto L370
	}
L369:
	;
	v1890 = v1875
	v1891 = v1557 + v1570
	v1895 = int32(2)
	goto L372
L370:
	;
	v1953 = v1875
	v1954 = int32(1)
	goto L371
L371:
	;
	v1979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 4)))
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858+v1954<<(uint(int32(2))%32))), 0, 4)))
	v1986 = v1979 + v1983&int32(4095)
	v1987 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1986)), 0, 1))))
	v1988 = v1987 | v1953
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1986)), 0, 1))) = uint8(v1988)
	goto L367
L372:
	;
	v1916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 4)))
	v1919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891-int32(4))), 0, 4)))
	v1920 = int32(4095)
	v1922 = v1916 + v1919&v1920
	v1923 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922)), 0, 1))))
	v1924 = v1923 | v1890
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922)), 0, 1))) = uint8(v1924)
	v1926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 4)))
	v1927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891)), 0, 4)))
	v1930 = v1926 + v1927&v1920
	v1931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1930)), 0, 1))))
	v1934 = v1931 | v1890<<(uint(int32(1))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1930)), 0, 1))) = uint8(v1934)
	v1938 = int32(2)
	v1939 = v1890 << (uint(v1938) % 32)
	v1941 = v1895 + v1938
	if v1638&int32(6) != v1941 {
		v1890 = v1939
		v1891 = v1891 + int32(8)
		v1895 = v1941
		goto L372
	} else {
		goto L374
	}
L373:
	;
	if v1638&int32(1) == int32(0) {
		goto L367
	} else {
		goto L375
	}
L374:
	;
	goto L373
L375:
	;
	v1953 = v1939
	v1954 = v1941 - int32(1)
	goto L371
L376:
	;
	v2035 = int32(-128)
	goto L378
L377:
	;
	v2035 = v2023
	goto L378
L378:
	;
	v2036 = v2032 | v2035
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2031)), 0, 1))) = uint8(v2036)
	v2039 = v1638 & int32(3)
	v2040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v2041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	v2043 = v2041 * int32(60)
	v2044 = v2040 + v2043
	if base.Ui32(v1638) < base.Ui32(int32(4)) {
		goto L380
	} else {
		goto L381
	}
L379:
	;
	if base.Ui32(v1638) <= base.Ui32(int32(5)) {
		goto L390
	} else {
		goto L391
	}
L380:
	;
	v2146 = int32(0)
	goto L382
L381:
	;
	v2058 = int32(0)
	goto L383
L382:
	;
	v2148 = v2146 << (uint(int32(2)) % 32)
	v2159 = v2040 + (v2043 + v2148)
	v2160 = v1570 + (v2148 + v1559)
	v2164 = v2039
	goto L387
L383:
	;
	v2084 = v2058 + v2044
	v2085 = v2058 + (v1558 + v1570)
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085+int32(40))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084)), 0, 4))) = v2088
	v2094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085+int32(44))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084+int32(4))), 0, 4))) = v2094
	v2100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085+int32(48))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084+int32(8))), 0, 4))) = v2100
	v2106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085+int32(52))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2084+int32(12))), 0, 4))) = v2106
	v2109 = v2058 + int32(16)
	if v2024&int32(16) != v2109 {
		v2058 = v2109
		goto L383
	} else {
		goto L385
	}
L384:
	;
	if v2039 == int32(0) {
		goto L379
	} else {
		goto L386
	}
L385:
	;
	goto L384
L386:
	;
	v2146 = int32(4)
	goto L382
L387:
	;
	v2185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2160)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2159)), 0, 4))) = v2185
	v2187 = int32(4)
	v2192 = v2164 - int32(1)
	if v2192 != 0 {
		v2159 = v2159 + v2187
		v2160 = v2160 + v2187
		v2164 = v2192
		goto L387
	} else {
		goto L389
	}
L388:
	;
	goto L379
L389:
	;
	goto L388
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2044+v2024)), 0, 4))) = int32(0)
	goto L392
L391:
	;
	goto L392
L392:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2044)), 58, 1))) = uint8(v1868)
	v2231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v2233 = v2044 + int32(24)
	v2237 = F_my_char_weight_put(m, v100, v2231, v2233, int32(17), v59+int32(168), v1573, v1854)
	mBase = m.M
	v2238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v2238 + int32(1)
	v2280 = v2233
	v2281 = v2237
	goto L360
L393:
	;
	v2270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2243+v2266)), 0, 1))))
	v2273 = F_my_char_weight_put(m, v100, v2244, v2268, v2270, v59+int32(168), v1573, v1854)
	mBase = m.M
	v2280 = v2268
	v2281 = v2273
	goto L360
L394:
	;
	v2247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v2266 = v2247
	v2268 = int32(0)
	goto L393
L395:
	;
	goto L396
L396:
	;
	v2249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v2250 = int32(0)
	v2251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v2255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2251+v2243<<(uint(int32(2))%32))), 0, 4)))
	if v2255 == v2250 {
		v2266 = v2249
		v2268 = v2250
		goto L393
	} else {
		goto L397
	}
L397:
	;
	v2259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2243+v2249)), 0, 1))))
	v2266 = v2249
	v2268 = v2255 + v2259*(v1615&int32(255))<<(uint(int32(1))%32)
	goto L393
L398:
	;
	if v1854 == int32(0) {
		goto L401
	} else {
		goto L402
	}
L399:
	;
	goto L400
L400:
	;
	v2421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
	v2427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573+v2421<<(uint(int32(2))%32)-int32(-64))), 0, 4)))
	v2428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 168, 4)))
	if v2428 != 0 {
		goto L416
	} else {
		goto L417
	}
L401:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 64, 4))) = int32(8560948)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 68, 4))) = v59 + int32(176)
	v2419 = F_my_snprintf(m, v46, int32(128), int32(8908001), v59-int32(-64))
	mBase = m.M
	v2420 = m.ExcPending
	if v2420 != 0 {
		goto L11
	} else {
		goto L414
	}
L402:
	;
	v2318 = int32(0)
	v2319 = v1558 + v1570
	v2322 = int32(128)
	v2323 = int32(1)
	goto L403
L403:
	;
	v2344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2319)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 80, 4))) = v2344
	v2349 = int32(8707403)
	if base.Ui32(v2344&int32(-33)-int32(65)) < base.Ui32(int32(26)) {
		goto L405
	} else {
		goto L406
	}
L404:
	;
	goto L401
L405:
	;
	v2358 = v2349
	goto L407
L406:
	;
	v2358 = int32(8721355)
	goto L407
L407:
	;
	if base.Ui32(v2344-int32(48)) < base.Ui32(int32(10)) {
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v2363 = v2349
	goto L410
L409:
	;
	v2363 = v2358
	goto L410
L410:
	;
	v2366 = F_my_snprintf(m, v59+int32(176)+v2318, v2322, v2363, v59+int32(80))
	mBase = m.M
	v2367 = m.ExcPending
	if v2367 != 0 {
		goto L11
	} else {
		goto L411
	}
L411:
	;
	v2368 = v2366 + v2318
	if v2368 == int32(128) {
		goto L401
	} else {
		goto L412
	}
L412:
	;
	if base.Ui32(v2323) < base.Ui32(v1854) {
		v2318 = v2368
		v2319 = v2319 + int32(4)
		v2322 = int32(128) - v2368
		v2323 = v2323 + int32(1)
		goto L403
	} else {
		goto L413
	}
L413:
	;
	goto L404
L414:
	;
	v3510 = v59
	v3526 = v209
	goto L1
L415:
	;
	v2467 = int32(88)
	v2474 = v1555 + int32(1)
	v2475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	if base.Ui32(v2474) < base.Ui32(v2475) {
		v1555 = v2474
		v1557 = v1557 + v2467
		v1558 = v1558 + v2467
		v1559 = v1559 + v2467
		goto L256
	} else {
		goto L425
	}
L416:
	;
	v2429 = int32(1)
	v2431 = v2280 + v2428<<(uint(v2429)%32)
	v2433 = v2431 - int32(2)
	v2434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2433)), 0, 2))))
	v2435 = v2434 + v2427
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2433)), 0, 2))) = uint16(v2435)
	v2437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 80, 4)))
	if v2437 != v2429 {
		goto L415
	} else {
		goto L419
	}
L417:
	;
	goto L418
L418:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2280)), 0, 2))) = uint16(v2427)
	goto L415
L419:
	;
	if v2428 != int32(1) {
		goto L420
	} else {
		goto L421
	}
L420:
	;
	v2443 = v2431 - int32(4)
	v2444 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2443)), 0, 2))))
	v2445 = int32(1)
	v2446 = v2444 - v2445
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2443)), 0, 2))) = uint16(v2446)
	v2448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4)))
	if v2448 != v2445 {
		goto L415
	} else {
		goto L423
	}
L421:
	;
	goto L422
L422:
	;
	v2454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 48, 4))) = v2454
	v2460 = F_my_snprintf(m, v46, int32(128), int32(8719949), v59+int32(48))
	mBase = m.M
	v2461 = m.ExcPending
	if v2461 != 0 {
		goto L11
	} else {
		goto L424
	}
L423:
	;
	v2452 = v2435 + int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2433)), 0, 2))) = uint16(v2452)
	goto L415
L424:
	;
	v3510 = v59
	v3526 = v209
	goto L1
L425:
	;
	goto L257
L426:
	;
	v2511 = int32(0)
	v2513 = v100 + int32(20)
	v2535 = v2511
	v2537 = v2511
	v2538 = int32(8)
	goto L429
L427:
	;
	goto L428
L428:
	;
	if v1507 == int32(0) {
		goto L125
	} else {
		goto L480
	}
L429:
	;
	v2547 = int32(1)
	v2549 = int32(0)
	v2550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	v2553 = v2550 + v2537*int32(60)
	v2554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 0, 4)))
	if v2554 == v2549 {
		v2580 = v2549
		v2581 = v2547
		goto L431
	} else {
		goto L432
	}
L430:
	;
	goto L428
L431:
	;
	v2582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 0, 4)))
	v2585 = v2582 + v2554&int32(4095)
	v2586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2585)), 0, 1))))
	v2589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 58, 1))))
	if v2589 != 0 {
		goto L448
	} else {
		goto L449
	}
L432:
	;
	v2557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 4, 4)))
	if v2557 == int32(0) {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	v2580 = int32(1)
	v2581 = v2547
	goto L431
L434:
	;
	goto L435
L435:
	;
	v2561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 8, 4)))
	if v2561 == int32(0) {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v2580 = int32(2)
	v2581 = v2547
	goto L431
L437:
	;
	goto L438
L438:
	;
	v2565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 12, 4)))
	if v2565 == int32(0) {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	v2580 = int32(3)
	v2581 = v2547
	goto L431
L440:
	;
	goto L441
L441:
	;
	v2569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 16, 4)))
	if v2569 == int32(0) {
		goto L442
	} else {
		goto L443
	}
L442:
	;
	v2580 = int32(4)
	v2581 = v2547
	goto L431
L443:
	;
	goto L444
L444:
	;
	v2575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 20, 4)))
	if v2575 != 0 {
		goto L445
	} else {
		goto L446
	}
L445:
	;
	v2576 = int32(6)
	goto L447
L446:
	;
	v2576 = int32(5)
	goto L447
L447:
	;
	v2580 = v2576
	v2581 = base.B2i32(v2575 == int32(0))
	goto L431
L448:
	;
	v2590 = int32(64)
	goto L450
L449:
	;
	v2590 = int32(1)
	goto L450
L450:
	;
	v2591 = v2586 | v2590
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2585)), 0, 1))) = uint8(v2591)
	v2594 = v2580 - int32(1)
	if base.Ui32(v2594) < base.Ui32(int32(2)) {
		v2719 = v2547
		goto L451
	} else {
		goto L452
	}
L451:
	;
	v2744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 0, 4)))
	v2745 = int32(2)
	v2748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553+v2719<<(uint(v2745)%32))), 0, 4)))
	v2751 = v2744 + v2748&int32(4095)
	v2752 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2751)), 0, 1))))
	if v2589 != 0 {
		goto L460
	} else {
		goto L461
	}
L452:
	;
	v2597 = int32(4)
	if v2580 != int32(3) {
		goto L453
	} else {
		goto L454
	}
L453:
	;
	v2612 = v2597
	v2613 = v2538 + v2550
	v2615 = int32(2)
	goto L456
L454:
	;
	v2675 = v2597
	v2676 = v2547
	goto L455
L455:
	;
	v2701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 0, 4)))
	v2705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553+v2676<<(uint(int32(2))%32))), 0, 4)))
	v2708 = v2701 + v2705&int32(4095)
	v2709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2708)), 0, 1))))
	v2710 = v2709 | v2675
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2708)), 0, 1))) = uint8(v2710)
	v2719 = v2594
	goto L451
L456:
	;
	v2638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 0, 4)))
	v2641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2613-int32(4))), 0, 4)))
	v2642 = int32(4095)
	v2644 = v2638 + v2641&v2642
	v2645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2644)), 0, 1))))
	v2646 = v2645 | v2612
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2644)), 0, 1))) = uint8(v2646)
	v2648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 0, 4)))
	v2649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2613)), 0, 4)))
	v2652 = v2648 + v2649&v2642
	v2653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2652)), 0, 1))))
	v2656 = v2653 | v2612<<(uint(int32(1))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2652)), 0, 1))) = uint8(v2656)
	v2660 = int32(2)
	v2661 = v2612 << (uint(v2660) % 32)
	v2663 = v2615 + v2660
	if v2580&int32(6) != v2663 {
		v2612 = v2661
		v2613 = v2613 + int32(8)
		v2615 = v2663
		goto L456
	} else {
		goto L458
	}
L457:
	;
	if v2580&int32(1) == int32(0) {
		v2719 = v2594
		goto L451
	} else {
		goto L459
	}
L458:
	;
	goto L457
L459:
	;
	v2675 = v2661
	v2676 = v2663 - int32(1)
	goto L455
L460:
	;
	v2755 = int32(-128)
	goto L462
L461:
	;
	v2755 = v2745
	goto L462
L462:
	;
	v2756 = v2752 | v2755
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2751)), 0, 1))) = uint8(v2756)
	v2758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v2759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	v2761 = v2759 * int32(60)
	v2762 = v2758 + v2761
	if v2554 != 0 {
		goto L464
	} else {
		goto L465
	}
L463:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2762)), 58, 1))) = uint8(v2589)
	v3015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	v3016 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v3015 + v3016
	v3019 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 56, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2762)), 56, 2))) = uint16(v3019)
	v3021 = int32(40)
	v3025 = int32(24)
	base.Simd_p_fx723(m, v2553, v2762)
	v3029 = int32(60)
	v3034 = v2537 + v3016
	v3035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v3034 != v3035 {
		v2535 = v2535 + v3029
		v2537 = v3034
		v2538 = v2538 + v3029
		goto L429
	} else {
		goto L479
	}
L464:
	;
	v2763 = int32(3)
	v2764 = v2580 & v2763
	v2765 = int32(0)
	if base.Ui32(v2763) <= base.Ui32(v2594) {
		goto L468
	} else {
		goto L469
	}
L465:
	;
	goto L466
L466:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2762+v2580<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L463
L467:
	;
	if v2581 == int32(0) {
		goto L463
	} else {
		goto L478
	}
L468:
	;
	v2778 = int32(0)
	v2780 = v2765
	goto L471
L469:
	;
	v2841 = v2765
	goto L470
L470:
	;
	v2866 = v2841 << (uint(int32(2)) % 32)
	v2877 = v2758 + (v2761 + v2866)
	v2878 = v2550 + (v2866 + v2535)
	v2882 = v2764
	goto L475
L471:
	;
	v2804 = v2778 + v2762
	v2805 = v2778 + (v2535 + v2550)
	v2806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804)), 0, 4))) = v2806
	v2808 = int32(4)
	v2812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805+v2808)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804+v2808)), 0, 4))) = v2812
	v2814 = int32(8)
	v2818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805+v2814)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804+v2814)), 0, 4))) = v2818
	v2820 = int32(12)
	v2824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2805+v2820)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2804+v2820)), 0, 4))) = v2824
	v2829 = v2780 + v2808
	if v2580&int32(4) != v2829 {
		v2778 = v2778 + int32(16)
		v2780 = v2829
		goto L471
	} else {
		goto L473
	}
L472:
	;
	if v2764 == int32(0) {
		goto L467
	} else {
		goto L474
	}
L473:
	;
	goto L472
L474:
	;
	v2841 = v2829
	goto L470
L475:
	;
	v2903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2878)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2877)), 0, 4))) = v2903
	v2905 = int32(4)
	v2910 = v2882 - int32(1)
	if v2910 != 0 {
		v2877 = v2877 + v2905
		v2878 = v2878 + v2905
		v2882 = v2910
		goto L475
	} else {
		goto L477
	}
L476:
	;
	goto L467
L477:
	;
	goto L476
L478:
	;
	goto L466
L479:
	;
	goto L430
L480:
	;
	if int32(4096) < v1507 {
		goto L3
	} else {
		goto L481
	}
L481:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 8))) = int64(0)
	v3076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v3077 = m.T0[v3076].(func(*base.Module, int32) int32)(m, int32(245760))
	mBase = m.M
	v3078 = m.ExcPending
	if v3078 != 0 {
		goto L11
	} else {
		goto L482
	}
L482:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 32, 4))) = v3077
	if v3077 == int32(0) {
		goto L3
	} else {
		goto L483
	}
L483:
	;
	v3082 = int32(0)
	base.MemoryFill(m, v3077, v3082, int32(245760))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 4))) = int32(4096)
	v3087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	if v3087 == v3082 {
		goto L125
	} else {
		goto L484
	}
L484:
	;
	v3108 = int32(0)
	goto L485
L485:
	;
	v3123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 32, 4)))
	v3124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v3125 = int32(60)
	v3127 = v3124 + v3108*v3125
	v3128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3127)), 0, 4)))
	v3131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3127)), 4, 4)))
	v3136 = (v3128*int32(465) + v3131) << (uint(int32(2)) % 32) & int32(4092)
	v3139 = v3123 + v3136*v3125
	v3140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3139)), 0, 4)))
	if v3140 == int32(0) {
		v3205 = v3139
		goto L487
	} else {
		goto L488
	}
L486:
	;
	goto L125
L487:
	;
	v3230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3127)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3205)), 56, 4))) = v3230
	v3232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3127)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3205)), 48, 8))) = v3232
	v3234 = int32(32)
	v3238 = int32(16)
	v3242 = int32(0)
	base.Simd_p_fx38(m, v3127, v3205)
	v3247 = v3108 + int32(1)
	v3248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	if base.Ui32(v3247) < base.Ui32(v3248) {
		v3108 = v3247
		goto L485
	} else {
		goto L494
	}
L488:
	;
	v3143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 4)))
	v3151 = int32(0)
	goto L489
L489:
	;
	v3177 = v3151 + v3136
	v3178 = base.I32_rem_u_s(v3177, v3143)
	v3181 = v3123 + v3178*int32(60)
	v3182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3181)), 0, 4)))
	if v3182 == int32(0) {
		v3205 = v3181
		goto L487
	} else {
		goto L491
	}
L491:
	;
	if v3151 == int32(4094) {
		goto L3
	} else {
		goto L492
	}
L492:
	;
	v3189 = base.I32_rem_u_s(v3177+int32(1), v3143)
	v3192 = v3123 + v3189*int32(60)
	v3193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 0, 4)))
	if v3193 == int32(0) {
		v3205 = v3192
		goto L487
	} else {
		goto L493
	}
L493:
	;
	v3151 = v3151 + int32(2)
	goto L489
L494:
	;
	goto L486
L495:
	;
	v3285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v3285|int32(256) != int32(2304) {
		goto L123
	} else {
		goto L496
	}
L496:
	;
	v3290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v3290) {
		goto L123
	} else {
		goto L497
	}
L497:
	;
	if v100 != int32(base.Ui32(v3285)>>(uint(int32(8))%32))&int32(7)*int32(4472)+int32(18893440)+v3290*int32(40) {
		goto L123
	} else {
		goto L498
	}
L498:
	;
	v3308 = v3290*int32(918016) + int32(10897936)
	v3310 = F_getenv(m, int32(8762688))
	mBase = m.M
	v3311 = m.ExcPending
	if v3311 != 0 {
		goto L11
	} else {
		goto L499
	}
L499:
	;
	if v3310 == int32(0) {
		v3416 = v3308
		goto L122
	} else {
		goto L500
	}
L500:
	;
	v3315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 4)))
	v3316 = m.T0[v3315].(func(*base.Module, int32) int32)(m, int32(918016))
	mBase = m.M
	v3317 = m.ExcPending
	if v3317 != 0 {
		goto L11
	} else {
		goto L501
	}
L501:
	;
	if v3316 == int32(0) {
		goto L124
	} else {
		goto L502
	}
L502:
	;
	base.MemoryFill(m, v3316, int32(0), int32(918016))
	F_my_uca_level_booster_populate(m, v3316, v100, v49)
	mBase = m.M
	v3324 = m.ExcPending
	if v3324 != 0 {
		goto L11
	} else {
		goto L503
	}
L503:
	;
	v3325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v3326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
	goto L506
L504:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4))) = base.B2i32(v3352 == int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4))) = int32(918016)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4))) = v3326
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4))) = v3325
	v3365 = F_fprintf(m, v77, int32(8937491), v59+int32(16))
	mBase = m.M
	v3366 = m.ExcPending
	if v3366 != 0 {
		goto L11
	} else {
		goto L513
	}
L505:
	;
	goto L504
L506:
	;
	v3333 = v3316
	v3334 = v3308
	v3335 = int32(918016)
	goto L507
L507:
	;
	v3339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3333)), 0, 1))))
	v3340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3334)), 0, 1))))
	if v3339 == v3340 {
		goto L509
	} else {
		goto L510
	}
L508:
	;
	v3352 = v3339 - v3340
	goto L505
L509:
	;
	v3342 = int32(1)
	v3347 = v3335 - v3342
	if v3347 != 0 {
		v3333 = v3333 + v3342
		v3334 = v3334 + v3342
		v3335 = v3347
		goto L507
	} else {
		goto L512
	}
L510:
	;
	goto L511
L511:
	;
	goto L508
L512:
	;
	v3352 = int32(0)
	goto L505
L513:
	;
	if v3352 == int32(0) {
		v3416 = v3308
		goto L122
	} else {
		goto L514
	}
L514:
	;
	goto L124
L515:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L516:
	;
	if v3406 == int32(0) {
		goto L517
	} else {
		goto L518
	}
L517:
	;
	v3416 = int32(0)
	goto L122
L518:
	;
	goto L519
L519:
	;
	base.MemoryFill(m, v3406, int32(0), int32(918016))
	F_my_uca_level_booster_populate(m, v3406, v100, v49)
	mBase = m.M
	v3415 = m.ExcPending
	if v3415 != 0 {
		goto L11
	} else {
		goto L520
	}
L520:
	;
	v3416 = v3406
	goto L122
L521:
	;
	goto L5
L522:
	;
	v3510 = v59
	v3526 = v209
	goto L1
}
func F_my_uca_scanner_next_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 84, 4)))
	v325 = v21 + v324
	if base.Ui32(v17) < base.Ui32(v325) {
		goto L73
	} else {
		goto L74
	}
L2:
	;
	return v313
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9 + int32(2)
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v14 != 0 {
		v313 = v14
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v21 = v16
	goto L7
L6:
	;
	goto L5
L7:
	;
	if v17-v21 < int32(2) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v313 = v308
	goto L2
L9:
	;
	if base.Ui32(v17) <= base.Ui32(v21) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v38 = v30 + v31*int32(2560) + v35*int32(10)
	v40 = v38 + int32(2)
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if v41 == int32(65535) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v44 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v44
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v48 = v21 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v40
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if v52 == v44 {
		v21 = v48
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v313 = v52
	goto L2
L13:
	;
	return int32(-1)
L14:
	;
	goto L15
L15:
	;
	v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v62 = v60 & int32(255)
	if int32(0) <= v60 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v62
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v66
	v68 = int32(1)
	v69 = v21 + v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v79 = v73 + v75*v62<<(uint(v68)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v79 + int32(2)
	v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 2))))
	if v83 == v66 {
		v21 = v69
		goto L7
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v60) < base.Ui32(int32(-62)) {
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v313 = v83
	goto L2
L20:
	;
	if base.Ui32(v60) <= base.Ui32(int32(-33)) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v139 = v138 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if base.Ui32(v142) < base.Ui32(v135) {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	if base.Ui32(v17) < base.Ui32(v21+int32(2)) {
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v60) {
		goto L1
	} else {
		goto L27
	}
L25:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v97 = (v93 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v97) {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v135 = v62<<(uint(int32(6))%32)&int32(1984) | v97
	v138 = int32(2)
	goto L21
L27:
	;
	if base.Ui32(v17) < base.Ui32(v21+int32(3)) {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v111 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v114 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 1))))
	if int32(-65) < v114 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	if base.B2i32(v60 == int32(-32))&base.B2i32(base.Ui32(v111) < base.Ui32(int32(-96))) != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v122 = int32(63)
	v135 = v114&v122 | (v62<<(uint(int32(12))%32)&int32(61440) | v111&v122<<(uint(int32(6))%32))
	v138 = int32(3)
	goto L21
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	return int32(65533)
L33:
	;
	goto L34
L34:
	;
	v149 = v135 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v149
	v152 = int32(base.Ui32(v135) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v152<<(uint(int32(2))%32))), 0, 4)))
	if v159 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 24, 4)))
	switch v164 {
	case 0:
		goto L44
	case 1:
		goto L43
	case 2:
		goto L42
	default:
		goto L41
	}
L36:
	;
	goto L37
L37:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v152)), 0, 1))))
	v304 = v159 + v149*v300<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v304 + int32(2)
	v308 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 2))))
	if v308 == int32(0) {
		v21 = v139
		goto L7
	} else {
		goto L72
	}
L38:
	;
	return v296
L39:
	;
	v284 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v284)
	v287 = v282 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	v296 = v283 & int32(65535)
	goto L38
L40:
	;
	v282 = v169
	v283 = int32(base.Ui32(v169)>>(uint(int32(15))%32)) | int32(64320)
	goto L39
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v296 = int32(0)
	goto L38
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v296 = int32(2)
	goto L38
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v296 = int32(32)
	goto L38
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v169 = v165 + v166<<(uint(int32(8))%32)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(56))), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v178) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186<<(uint(int32(1))%32))), 13652008, 2))))
	v282 = v266
	v283 = int32(64321)
	goto L39
L46:
	;
	if base.Ui32(v169-int32(19968)) < base.Ui32(int32(20992)) {
		goto L40
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if base.Ui32(v169-int32(19968)) < base.Ui32(int32(20902)) {
		goto L66
	} else {
		goto L67
	}
L49:
	;
	v186 = v169 - int32(64014)
	if base.B2i32(base.Ui32(v186) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v186)%32))&int32(1)) != 0 {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v169, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if base.B2i32(v169&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v169-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	v282 = v169
	v283 = int32(base.Ui32(v169)>>(uint(int32(15))%32)) + int32(64384)
	goto L39
L53:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v169-int32(183970)) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v169-int32(191457)) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	if base.Ui32(v169-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	goto L52
L57:
	;
	v282 = v169 + int32(4096)
	v283 = int32(64256)
	goto L39
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v169-int32(111360)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v282 = v169 + int32(20112)
	v283 = int32(64257)
	goto L39
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v169-int32(101632)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v282 = v169 + int32(29952)
	v283 = int32(64258)
	goto L39
L64:
	;
	goto L65
L65:
	;
	v282 = v169
	v283 = int32(base.Ui32(v169)>>(uint(int32(15))%32)) + int32(64448)
	goto L39
L66:
	;
	v257 = int32(64320)
	goto L68
L67:
	;
	v257 = int32(64448)
	goto L68
L68:
	;
	if base.Ui32(v169-int32(13312)) < base.Ui32(int32(6582)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v262 = int32(64384)
	goto L71
L70:
	;
	v262 = v257
	goto L71
L71:
	;
	v282 = v169
	v283 = int32(base.Ui32(v169)>>(uint(int32(15))%32)) + v262
	goto L39
L72:
	;
	goto L8
L73:
	;
	v327 = v17
	goto L75
L74:
	;
	v327 = v325
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v327
	return int32(65535)
}
func F_my_uca_scanner_next_pad_trim_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v54 int64
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if l3 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v54
	return
L2:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v61 = v59 + int32(2)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v61) <= base.Ui32(v62) {
		goto L16
	} else {
		goto L17
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13 + int32(2)
	v54 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if v54 != int64(0) {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	if v14&int32(65535) != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if v14&int32(65535) == int32(0) {
		goto L2
	} else {
		goto L11
	}
L7:
	;
	v19 = int32(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 14, 1))))
	if v21&int32(2) == v19 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(8))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(4))), 0, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v34<<(uint(int32(6))%32))), 0, 2))))
	v39 = v38
	goto L10
L9:
	;
	v39 = v19
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v39
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v43 + int32(1)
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
		goto L93
	} else {
		goto L94
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v373) | base.I64_extend_i32_u(v374)<<(uint(int64(32))%64)
	if base.Ui32(v374) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L89
	}
L16:
	;
	v71 = v59
	v72 = int32(0)
	v73 = v62
	v75 = v61
	goto L19
L17:
	;
	v353 = v59
	v354 = int32(1)
	v355 = v62
	goto L18
L18:
	;
	if base.Ui32(v355) <= base.Ui32(v353) {
		goto L14
	} else {
		goto L85
	}
L19:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	switch v77&int32(252) - int32(216) {
	case 0:
		goto L24
	default:
		goto L23
	case 4:
		v340 = v71
		v341 = v72
		v342 = v73
		goto L21
	}
L20:
	;
	v353 = v340
	v354 = v341 + int32(1)
	v355 = v342
	goto L18
L21:
	;
	goto L20
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v113 + v71
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	if base.Ui32(v117) < base.Ui32(v111) {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
	v111 = v106 | v77<<(uint(int32(8))%32)
	v113 = int32(2)
	goto L22
L24:
	;
	if base.Ui32(v73) < base.Ui32(v71+int32(4)) {
		v340 = v71
		v341 = v72
		v342 = v73
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if v85&int32(252) != int32(220) {
		v340 = v71
		v341 = v72
		v342 = v73
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 3, 1))))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
	v111 = v90 | (v77<<(uint(int32(18))%32)|v85<<(uint(int32(8))%32))&int32(787200) | v99<<(uint(int32(10))%32) + int32(65536)
	v113 = int32(4)
	goto L22
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v373 = int32(65533)
	v374 = v72 + int32(1)
	goto L15
L28:
	;
	goto L29
L29:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4)))
	if v124 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v334 = v72 + int32(1)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v337 = v335 + int32(2)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v337) <= base.Ui32(v338) {
		v71 = v335
		v72 = v334
		v73 = v338
		v75 = v337
		goto L19
	} else {
		goto L84
	}
L31:
	;
	v373 = v143
	v374 = v327 + v72
	goto L15
L32:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
	if v325 != 0 {
		goto L81
	} else {
		goto L82
	}
L33:
	;
	v158 = v111 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v158
	v161 = int32(base.Ui32(v111) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v161
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v161<<(uint(int32(2))%32))), 0, 4)))
	if v168 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L34:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4)))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v111&int32(4095))), 0, 1))))
	if v131&int32(129) == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v136 = F_my_uca_context_weight_find(m, l1, l2, v111, l3)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	return
L37:
	;
	if v136 == int32(0) {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v136 + int32(26)
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 2))))
	if v143 == int32(0) {
		goto L30
	} else {
		goto L39
	}
L39:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4)))
	if v147 == int32(0) {
		v327 = int32(2)
		goto L31
	} else {
		goto L40
	}
L40:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4)))
	if v151 == int32(0) {
		v327 = int32(3)
		goto L31
	} else {
		goto L41
	}
L41:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
	if v154 != 0 {
		goto L32
	} else {
		goto L42
	}
L42:
	;
	v327 = int32(4)
	goto L31
L43:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 24, 4)))
	switch v175 {
	case 0:
		goto L52
	case 1:
		goto L51
	case 2:
		goto L50
	default:
		goto L49
	}
L44:
	;
	goto L45
L45:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v161)), 0, 1))))
	v314 = v168 + v158*v310<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v314 + int32(2)
	v318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 2))))
	if v318 == int32(0) {
		goto L30
	} else {
		goto L80
	}
L46:
	;
	v373 = v307
	v374 = v72 + int32(1)
	goto L15
L47:
	;
	v295 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v295)
	v298 = v293 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v298)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l1 + int32(12)
	v307 = v294 & int32(65535)
	goto L46
L48:
	;
	v293 = v180
	v294 = int32(base.Ui32(v180)>>(uint(int32(15))%32)) | int32(64320)
	goto L47
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v307 = int32(0)
	goto L46
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v307 = int32(2)
	goto L46
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v307 = int32(32)
	goto L46
L52:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v180 = v176 + v177<<(uint(int32(8))%32)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+int32(56))), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v189) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197<<(uint(int32(1))%32))), 13652008, 2))))
	v293 = v277
	v294 = int32(64321)
	goto L47
L54:
	;
	if base.Ui32(v180-int32(19968)) < base.Ui32(int32(20992)) {
		goto L48
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if base.Ui32(v180-int32(19968)) < base.Ui32(int32(20902)) {
		goto L74
	} else {
		goto L75
	}
L57:
	;
	v197 = v180 - int32(64014)
	if base.B2i32(base.Ui32(v197) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v197)%32))&int32(1)) != 0 {
		goto L53
	} else {
		goto L58
	}
L58:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v180, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if base.B2i32(v180&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v180-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	v293 = v180
	v294 = int32(base.Ui32(v180)>>(uint(int32(15))%32)) + int32(64384)
	goto L47
L61:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v180-int32(183970)) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v180-int32(191457)) {
		goto L60
	} else {
		goto L63
	}
L63:
	;
	if base.Ui32(v180-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	goto L60
L65:
	;
	v293 = v180 + int32(4096)
	v294 = int32(64256)
	goto L47
L66:
	;
	goto L67
L67:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v180-int32(111360)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v293 = v180 + int32(20112)
	v294 = int32(64257)
	goto L47
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v180-int32(101632)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v293 = v180 + int32(29952)
	v294 = int32(64258)
	goto L47
L72:
	;
	goto L73
L73:
	;
	v293 = v180
	v294 = int32(base.Ui32(v180)>>(uint(int32(15))%32)) + int32(64448)
	goto L47
L74:
	;
	v268 = int32(64320)
	goto L76
L75:
	;
	v268 = int32(64448)
	goto L76
L76:
	;
	if base.Ui32(v180-int32(13312)) < base.Ui32(int32(6582)) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v273 = int32(64384)
	goto L79
L78:
	;
	v273 = v268
	goto L79
L79:
	;
	v293 = v180
	v294 = int32(base.Ui32(v180)>>(uint(int32(15))%32)) + v273
	goto L47
L80:
	;
	v373 = v318
	v374 = v72 + int32(1)
	goto L15
L81:
	;
	v326 = int32(6)
	goto L83
L82:
	;
	v326 = int32(5)
	goto L83
L83:
	;
	v327 = v326
	goto L31
L84:
	;
	v340 = v335
	v341 = v334
	v342 = v338
	goto L21
L85:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 84, 4)))
	v362 = v353 + v361
	if base.Ui32(v355) < base.Ui32(v362) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v364 = v355
	goto L88
L87:
	;
	v364 = v362
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v364
	v373 = int32(65535)
	v374 = v354
	goto L15
L89:
	;
	v386 = int32(0)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 14, 1))))
	if v388&int32(2) == v386 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(8))), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(4))), 0, 4)))
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	v405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+v401<<(uint(int32(6))%32))), 0, 2))))
	v406 = v405
	goto L92
L91:
	;
	v406 = v386
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v406
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v409 + int32(1)
	return
L93:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+int32(8))), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+int32(4))), 0, 4)))
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v424<<(uint(int32(6))%32))), 0, 2))))
	v430 = v428
	goto L95
L94:
	;
	v430 = int32(0)
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v430
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v354
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v433 + int32(1)
	if base.Ui32(v354) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L96
	}
L96:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 14, 1))))
	if v439&int32(2) != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L99
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	goto L13
}
func F_my_uca_scanner_next_ucs2(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v247
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(2)
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
	if v12 != 0 {
		v247 = v12
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v15+int32(2)) <= base.Ui32(v14) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	v21 = v15
	goto L9
L7:
	;
	v230 = v15
	v232 = v14
	goto L8
L8:
	;
	if base.Ui32(v232) <= base.Ui32(v230) {
		v247 = int32(-1)
		goto L1
	} else {
		goto L61
	}
L9:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v21 + int32(2)
	v32 = v25 | v26<<(uint(int32(8))%32)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if base.Ui32(v34) < base.Ui32(v32) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v230 = v224
	v232 = v223
	goto L8
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	return int32(65533)
L12:
	;
	goto L13
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	if v40 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v224+int32(2)) <= base.Ui32(v223) {
		v21 = v224
		goto L9
	} else {
		goto L60
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v26
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v26<<(uint(int32(2))%32))), 0, 4)))
	if v71 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v32&int32(4095))), 0, 1))))
	if v47&int32(129) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v53 = F_my_uca_context_weight_find(m, l0, l1, v32, int32(6))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	if v53 == int32(0) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v53 + int32(26)
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 2))))
	if v62 != 0 {
		v247 = v62
		goto L1
	} else {
		goto L21
	}
L21:
	;
	goto L14
L22:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	switch v76 {
	case 0:
		goto L31
	case 1:
		goto L30
	case 2:
		goto L29
	default:
		goto L28
	}
L23:
	;
	goto L24
L24:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+v26)), 0, 1))))
	v215 = v71 + v211*v25<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v215 + int32(2)
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 2))))
	if v219 != 0 {
		v247 = v219
		goto L1
	} else {
		goto L59
	}
L25:
	;
	v247 = v208
	goto L1
L26:
	;
	v196 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v196)
	v199 = v194 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v199)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	v208 = v195 & int32(65535)
	goto L25
L27:
	;
	v194 = v81
	v195 = int32(base.Ui32(v81)>>(uint(int32(15))%32)) | int32(64320)
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v208 = int32(0)
	goto L25
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v208 = int32(2)
	goto L25
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v208 = int32(32)
	goto L25
L31:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v81 = v77 + v78<<(uint(int32(8))%32)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(56))), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v90) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(1))%32))), 13652008, 2))))
	v194 = v178
	v195 = int32(64321)
	goto L26
L33:
	;
	if base.Ui32(v81-int32(19968)) < base.Ui32(int32(20992)) {
		goto L27
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(v81-int32(19968)) < base.Ui32(int32(20902)) {
		goto L53
	} else {
		goto L54
	}
L36:
	;
	v98 = v81 - int32(64014)
	if base.B2i32(base.Ui32(v98) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v98)%32))&int32(1)) != 0 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v81, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if base.B2i32(v81&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v81-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	v194 = v81
	v195 = int32(base.Ui32(v81)>>(uint(int32(15))%32)) + int32(64384)
	goto L26
L40:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v81-int32(183970)) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v81-int32(191457)) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(v81-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v194 = v81 + int32(4096)
	v195 = int32(64256)
	goto L26
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v81-int32(111360)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v194 = v81 + int32(20112)
	v195 = int32(64257)
	goto L26
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v81-int32(101632)) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v194 = v81 + int32(29952)
	v195 = int32(64258)
	goto L26
L51:
	;
	goto L52
L52:
	;
	v194 = v81
	v195 = int32(base.Ui32(v81)>>(uint(int32(15))%32)) + int32(64448)
	goto L26
L53:
	;
	v169 = int32(64320)
	goto L55
L54:
	;
	v169 = int32(64448)
	goto L55
L55:
	;
	if base.Ui32(v81-int32(13312)) < base.Ui32(int32(6582)) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v174 = int32(64384)
	goto L58
L57:
	;
	v174 = v169
	goto L58
L58:
	;
	v194 = v81
	v195 = int32(base.Ui32(v81)>>(uint(int32(15))%32)) + v174
	goto L26
L59:
	;
	goto L14
L60:
	;
	goto L10
L61:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 84, 4)))
	v238 = v230 + v237
	if base.Ui32(v232) < base.Ui32(v238) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v240 = v232
	goto L64
L63:
	;
	v240 = v238
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v240
	return int32(65535)
}
func F_my_uca_strnncoll_multilevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v356 int32
	_ = v356
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v380 int32
	_ = v380
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v506 int32
	_ = v506
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v660 int32
	_ = v660
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v682 int32
	_ = v682
	var v699 int32
	_ = v699
	var v704 int32
	_ = v704
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v748 int32
	_ = v748
	v7 = int32(0)
	v18 = m.G0
	v20 = v18 + int32(-64)
	m.G0 = v20
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if l5 == v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v25 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v28 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v28)
	goto L1
L4:
	;
	m.G0 = v20 - int32(-64)
	return v748
L5:
	;
	v43 = v22
	v45 = v7
	goto L8
L6:
	;
	goto L7
L7:
	;
	v748 = int32(0)
	goto L4
L8:
	;
	if v43&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v722 = int32(1)
	v725 = int32(base.Ui32(v43) >> (uint(v722) % 32))
	if v725 != 0 {
		v43 = v725
		v45 = v45 + v722
		goto L8
	} else {
		goto L149
	}
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = l1
	v56 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l0
	v65 = v53 + v45*int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v65
	goto L12
L12:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))))
	if v85 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if l5 != 0 {
		goto L144
	} else {
		goto L145
	}
L14:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v390 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 2))))
	if v390 != 0 {
		goto L80
	} else {
		goto L81
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v84 + int32(2)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))))
	if v89 != 0 {
		v380 = v89
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
	if base.Ui32(v91) < base.Ui32(v92+int32(4)) {
		v349 = v92
		v356 = v91
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L17
L19:
	;
	if base.Ui32(v356) <= base.Ui32(v349) {
		v380 = int32(-1)
		goto L14
	} else {
		goto L75
	}
L20:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 1))))
	v98 = v96 << (uint(int32(16)) % 32)
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if base.Ui32(int32(1114111)) < base.Ui32(v98|v99<<(uint(int32(24))%32)) {
		v349 = v92
		v356 = v91
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 3, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 1))))
	v109 = v105 | v106<<(uint(int32(8))%32)
	v113 = v92
	v118 = v105
	v119 = v109 | v98
	v123 = v109
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v113 + int32(4)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if base.Ui32(v131) < base.Ui32(v119) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v349 = v328
	v356 = v327
	goto L19
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = int32(13651984)
	v380 = int32(65533)
	goto L14
L25:
	;
	goto L26
L26:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	if v136 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
	if base.Ui32(v327) < base.Ui32(v328+int32(4)) {
		v349 = v328
		v356 = v327
		goto L19
	} else {
		goto L73
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = v118
	v166 = int32(base.Ui32(v119) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v166<<(uint(int32(2))%32))), 0, 4)))
	if v172 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L29:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v123&int32(4095))), 0, 1))))
	if v143&int32(129) == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v153 = F_my_uca_context_weight_find(m, v18+int32(-24), v18+int32(-56), v119, int32(6))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return int32(0)
L32:
	;
	if v153 == int32(0) {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v153 + int32(26)
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 24, 2))))
	if v162 != 0 {
		v380 = v162
		goto L14
	} else {
		goto L34
	}
L34:
	;
	goto L27
L35:
	;
	v176 = v18 + int32(-24)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(-56))), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 4)))
	switch v181 {
	case 0:
		goto L44
	case 1:
		goto L43
	case 2:
		goto L42
	default:
		goto L41
	}
L36:
	;
	goto L37
L37:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314+v166)), 0, 1))))
	v320 = v172 + v118*v316<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v320 + int32(2)
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 2))))
	if v324 != 0 {
		v380 = v324
		goto L14
	} else {
		goto L72
	}
L38:
	;
	v380 = v313
	goto L14
L39:
	;
	v301 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))) = uint16(v301)
	v304 = v299 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 2))) = uint16(v304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v18 + int32(-12)
	v313 = v300 & int32(65535)
	goto L38
L40:
	;
	v299 = v186
	v300 = int32(base.Ui32(v186)>>(uint(int32(15))%32)) | int32(64320)
	goto L39
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(13651984)
	v313 = int32(0)
	goto L38
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(13651984)
	v313 = int32(2)
	goto L38
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(13651984)
	v313 = int32(32)
	goto L38
L44:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 20, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
	v186 = v182 + v183<<(uint(int32(8))%32)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(-52))), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(56))), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v195) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203<<(uint(int32(1))%32))), 13652008, 2))))
	v299 = v283
	v300 = int32(64321)
	goto L39
L46:
	;
	if base.Ui32(v186-int32(19968)) < base.Ui32(int32(20992)) {
		goto L40
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if base.Ui32(v186-int32(19968)) < base.Ui32(int32(20902)) {
		goto L66
	} else {
		goto L67
	}
L49:
	;
	v203 = v186 - int32(64014)
	if base.B2i32(base.Ui32(v203) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v203)%32))&int32(1)) != 0 {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v186, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if base.B2i32(v186&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v186-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	v299 = v186
	v300 = int32(base.Ui32(v186)>>(uint(int32(15))%32)) + int32(64384)
	goto L39
L53:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v186-int32(183970)) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v186-int32(191457)) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	if base.Ui32(v186-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	goto L52
L57:
	;
	v299 = v186 + int32(4096)
	v300 = int32(64256)
	goto L39
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v186-int32(111360)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v299 = v186 + int32(20112)
	v300 = int32(64257)
	goto L39
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v186-int32(101632)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v299 = v186 + int32(29952)
	v300 = int32(64258)
	goto L39
L64:
	;
	goto L65
L65:
	;
	v299 = v186
	v300 = int32(base.Ui32(v186)>>(uint(int32(15))%32)) + int32(64448)
	goto L39
L66:
	;
	v274 = int32(64320)
	goto L68
L67:
	;
	v274 = int32(64448)
	goto L68
L68:
	;
	if base.Ui32(v186-int32(13312)) < base.Ui32(int32(6582)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v279 = int32(64384)
	goto L71
L70:
	;
	v279 = v274
	goto L71
L71:
	;
	v299 = v186
	v300 = int32(base.Ui32(v186)>>(uint(int32(15))%32)) + v279
	goto L39
L72:
	;
	goto L27
L73:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 3, 1))))
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 2, 1))))
	v336 = v332 | v333<<(uint(int32(8))%32)
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 1, 1))))
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	v343 = v337<<(uint(int32(16))%32) | v340<<(uint(int32(24))%32)
	if base.Ui32(v343) < base.Ui32(int32(1114112)) {
		v113 = v328
		v118 = v332
		v119 = v336 | v343
		v123 = v336
		goto L22
	} else {
		goto L74
	}
L74:
	;
	goto L23
L75:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v367 = v349 + v366
	if base.Ui32(v356) < base.Ui32(v367) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v369 = v356
	goto L78
L77:
	;
	v369 = v367
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v369
	v380 = int32(65535)
	goto L14
L79:
	;
	if base.B2i32(v682 == v380)&base.B2i32(int32(0) < v380) != 0 {
		goto L12
	} else {
		goto L143
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v389 + int32(2)
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 2))))
	if v394 != 0 {
		v682 = v394
		goto L79
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	if base.Ui32(v396) < base.Ui32(v397+int32(4)) {
		v652 = v397
		v660 = v396
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L82
L84:
	;
	if base.Ui32(v660) <= base.Ui32(v652) {
		v682 = int32(-1)
		goto L79
	} else {
		goto L139
	}
L85:
	;
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 1, 1))))
	v403 = v401 << (uint(int32(16)) % 32)
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	if base.Ui32(int32(1114111)) < base.Ui32(v403|v404<<(uint(int32(24))%32)) {
		v652 = v397
		v660 = v396
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 3, 1))))
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 2, 1))))
	v414 = v410 | v411<<(uint(int32(8))%32)
	v418 = v397
	v423 = v414 | v403
	v425 = v410
	v430 = v414
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v418 + int32(4)
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if base.Ui32(v436) < base.Ui32(v423) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v652 = v631
	v660 = v630
	goto L84
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = int32(13651984)
	v682 = int32(65533)
	goto L79
L90:
	;
	goto L91
L91:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	if v441 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	if base.Ui32(v630) < base.Ui32(v631+int32(4)) {
		v652 = v631
		v660 = v630
		goto L84
	} else {
		goto L137
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v425
	v469 = int32(base.Ui32(v423) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v469
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+v469<<(uint(int32(2))%32))), 0, 4)))
	if v475 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L94:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+v430&int32(4095))), 0, 1))))
	if v448&int32(129) == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v458 = F_my_uca_context_weight_find(m, v18+int32(-48), v18+int32(-56), v423, int32(6))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L31
	} else {
		goto L96
	}
L96:
	;
	if v458 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v458 + int32(26)
	v465 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 24, 2))))
	if v465 != 0 {
		v682 = v465
		goto L79
	} else {
		goto L98
	}
L98:
	;
	goto L92
L99:
	;
	v479 = v18 + int32(-48)
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(-56))), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 24, 4)))
	switch v484 {
	case 0:
		goto L108
	case 1:
		goto L107
	case 2:
		goto L106
	default:
		goto L105
	}
L100:
	;
	goto L101
L101:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617+v469)), 0, 1))))
	v623 = v475 + v425*v619<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v623 + int32(2)
	v627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 2))))
	if v627 != 0 {
		v682 = v627
		goto L79
	} else {
		goto L136
	}
L102:
	;
	v682 = v616
	goto L79
L103:
	;
	v604 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 14, 2))) = uint16(v604)
	v607 = v602 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 12, 2))) = uint16(v607)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v18 + int32(-36)
	v616 = v603 & int32(65535)
	goto L102
L104:
	;
	v602 = v489
	v603 = int32(base.Ui32(v489)>>(uint(int32(15))%32)) | int32(64320)
	goto L103
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = int32(13651984)
	v616 = int32(0)
	goto L102
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = int32(13651984)
	v616 = int32(2)
	goto L102
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = int32(13651984)
	v616 = int32(32)
	goto L102
L108:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 20, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 16, 4)))
	v489 = v485 + v486<<(uint(int32(8))%32)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(-52))), 0, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492+int32(56))), 0, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v498) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506<<(uint(int32(1))%32))), 13652008, 2))))
	v602 = v586
	v603 = int32(64321)
	goto L103
L110:
	;
	if base.Ui32(v489-int32(19968)) < base.Ui32(int32(20992)) {
		goto L104
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	if base.Ui32(v489-int32(19968)) < base.Ui32(int32(20902)) {
		goto L130
	} else {
		goto L131
	}
L113:
	;
	v506 = v489 - int32(64014)
	if base.B2i32(base.Ui32(v506) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v506)%32))&int32(1)) != 0 {
		goto L109
	} else {
		goto L114
	}
L114:
	;
	__sv2, __sv2__h = base.Simd_p_fx2(m, v489, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if base.B2i32(v489&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v489-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L121
	} else {
		goto L122
	}
L116:
	;
	v602 = v489
	v603 = int32(base.Ui32(v489)>>(uint(int32(15))%32)) + int32(64384)
	goto L103
L117:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v489-int32(183970)) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v489-int32(191457)) {
		goto L116
	} else {
		goto L119
	}
L119:
	;
	if base.Ui32(v489-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L115
	} else {
		goto L120
	}
L120:
	;
	goto L116
L121:
	;
	v602 = v489 + int32(4096)
	v603 = int32(64256)
	goto L103
L122:
	;
	goto L123
L123:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v489-int32(111360)) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v602 = v489 + int32(20112)
	v603 = int32(64257)
	goto L103
L125:
	;
	goto L126
L126:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v489-int32(101632)) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v602 = v489 + int32(29952)
	v603 = int32(64258)
	goto L103
L128:
	;
	goto L129
L129:
	;
	v602 = v489
	v603 = int32(base.Ui32(v489)>>(uint(int32(15))%32)) + int32(64448)
	goto L103
L130:
	;
	v577 = int32(64320)
	goto L132
L131:
	;
	v577 = int32(64448)
	goto L132
L132:
	;
	if base.Ui32(v489-int32(13312)) < base.Ui32(int32(6582)) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v582 = int32(64384)
	goto L135
L134:
	;
	v582 = v577
	goto L135
L135:
	;
	v602 = v489
	v603 = int32(base.Ui32(v489)>>(uint(int32(15))%32)) + v582
	goto L103
L136:
	;
	goto L92
L137:
	;
	v635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 3, 1))))
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 2, 1))))
	v639 = v635 | v636<<(uint(int32(8))%32)
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 1, 1))))
	v643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 1))))
	v646 = v640<<(uint(int32(16))%32) | v643<<(uint(int32(24))%32)
	if base.Ui32(v646) < base.Ui32(int32(1114112)) {
		v418 = v631
		v423 = v639 | v646
		v425 = v635
		v430 = v639
		goto L87
	} else {
		goto L138
	}
L138:
	;
	goto L88
L139:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v670 = v652 + v669
	if base.Ui32(v660) < base.Ui32(v670) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v672 = v660
	goto L142
L141:
	;
	v672 = v670
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v672
	v682 = int32(65535)
	goto L79
L143:
	;
	goto L13
L144:
	;
	v699 = base.B2i32(v682 != v380) & base.B2i32(v682 < int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v699)
	if v699 == int32(1) {
		goto L10
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v704 = v380 - v682
	if v704 != 0 {
		v748 = v704
		goto L4
	} else {
		goto L148
	}
L147:
	;
	goto L146
L148:
	;
	goto L10
L149:
	;
	goto L9
}
func F_my_uca_strnncoll_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = l3 + l4
	goto L1
L1:
	;
	v38 = F_my_uca_scanner_next_ucs2(m, v9+int32(-24), v9+int32(-56))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	if l5 != 0 {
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
	v46 = F_my_uca_scanner_next_ucs2(m, v9+int32(-48), v9+int32(-56))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v38 <= int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v38 == v46 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	m.G0 = v11 - int32(-64)
	return v60
L10:
	;
	v52 = int32(0)
	v54 = base.B2i32(v38 != v46) & base.B2i32(v46 < v52)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v54)
	if v54 != 0 {
		v60 = v52
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v60 = v38 - v46
	goto L9
L13:
	;
	goto L12
}
func F_my_uca_strnncoll_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = l3 + l4
	goto L1
L1:
	;
	v38 = F_my_uca_scanner_next_utf32(m, v9+int32(-24), v9+int32(-56))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	if l5 != 0 {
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
	v46 = F_my_uca_scanner_next_utf32(m, v9+int32(-48), v9+int32(-56))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v38 <= int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v38 == v46 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	m.G0 = v11 - int32(-64)
	return v60
L10:
	;
	v52 = int32(0)
	v54 = base.B2i32(v38 != v46) & base.B2i32(v46 < v52)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v54)
	if v54 != 0 {
		v60 = v52
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v60 = v38 - v46
	goto L9
L13:
	;
	goto L12
}
func F_my_uca_strnncollsp_multilevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v22 = F_my_uca_strnncollsp_onelevel_ucs2(m, l0, v20+v16, l1, l2, l3, l4)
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
func F_my_uca_strnncollsp_multilevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v22 = F_my_uca_strnncollsp_onelevel_utf8mb4(m, l0, v20+v16, l1, l2, l3, l4)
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
func F_my_uca_strnncollsp_nchars_multilevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v55 int32
	_ = v55
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v55
L2:
	;
	v19 = v11
	v20 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v55 = int32(0)
	goto L1
L5:
	;
	if v19&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v26 = F_my_uca_strnncollsp_nchars_onelevel_utf8mb4(m, l0, v24+v20, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v34 = int32(base.Ui32(v19) >> (uint(int32(1)) % 32))
	if v34 != 0 {
		v19 = v34
		v20 = v20 + int32(40)
		goto L5
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v26 != 0 {
		v55 = v26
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
func F_my_uca_strnncollsp_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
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
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l3 + l4
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
	v27 = F_my_uca_level_booster_simple_prefix_cmp(m, v8+int32(-24), v8+int32(-48), v26)
	mBase = m.M
	if v27 != 0 {
		v128 = v27
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v128
L2:
	;
	m.G0 = v10 - int32(-64)
	goto L1
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if base.Ui32(v29) <= base.Ui32(v28) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if base.Ui32(v33) <= base.Ui32(v32) {
		v128 = int32(0)
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L8
L7:
	;
	goto L6
L8:
	;
	v48 = v8 + int32(-56)
	v49 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-24), v48)
	mBase = m.M
	v54 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-48), v48)
	mBase = m.M
	if v49 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v49 <= int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L9
L11:
	;
	if v49 == v54 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	if int32(0) <= v49 {
		goto L22
	} else {
		goto L23
	}
L14:
	;
	if int32(0) <= v54 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(4))), 0, 4)))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v69<<(uint(int32(6))%32))), 0, 2))))
	v76 = v49
	goto L16
L16:
	;
	if v76 != v73 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v128 = v83
	goto L2
L18:
	;
	v128 = v76 - v73
	goto L2
L19:
	;
	goto L20
L20:
	;
	v83 = int32(0)
	v88 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	if v83 < v88 {
		v76 = v88
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	v128 = v49 - v54
	goto L2
L23:
	;
	if v54 <= int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(4))), 0, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v102<<(uint(int32(6))%32))), 0, 2))))
	v111 = v54
	goto L25
L25:
	;
	if v106 != v111 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v128 = v116
	goto L2
L27:
	;
	v128 = v106 - v111
	goto L2
L28:
	;
	goto L29
L29:
	;
	v116 = int32(0)
	v121 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	if v116 < v121 {
		v111 = v121
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
}
func F_my_uca_strnncollsp_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v7 = F_my_uca_strnncollsp_onelevel_utf8mb4(m, l0, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_my_uca_strnxfrm_multilevel_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4(m, v30, l1, v83, v53, v59, v30+int32(12), l5, l6)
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
	F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4(m, v30, l1, v83, v53, v59, v30+int32(12), l5, l6)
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
func F_my_uca_strnxfrm_nopad_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	F_my_uca_strnxfrm_nopad_onelevel_utf32(m, l0, l1, v10, l2, v11, l4, l5, l6, l7)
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
func F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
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
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	if l7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v243
	m.G0 = v20 + int32(32)
	return
L2:
	;
	v23 = l4 - int32(1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v37 = l3
	v38 = int32(0)
	goto L8
L3:
	;
	v219 = l3
	v228 = l6
	goto L4
L4:
	;
	v241 = v228 - l6
	v243 = v219 - l3
	v249 = int32(0)
	goto L1
L5:
	;
	v219 = v174
	v228 = l6 + v176
	goto L4
L6:
	;
	v241 = v201
	v243 = v203
	v249 = int32(2)
	goto L1
L7:
	;
	v201 = v38
	v203 = v37 - l3
	goto L6
L8:
	;
	v46 = l6 + v38
	v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if int32(0) <= v47 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	if base.Ui32(l4) <= base.Ui32(v37) {
		goto L7
	} else {
		goto L39
	}
L10:
	;
	goto L9
L11:
	;
	v176 = v38 + int32(1)
	if v176 != l7 {
		v37 = v174
		v38 = v176
		goto L8
	} else {
		goto L38
	}
L12:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v158 == int32(0) {
		goto L7
	} else {
		goto L36
	}
L13:
	;
	v53 = v27 + v47*v25<<(uint(int32(1))%32)
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))))
	if v54 == int32(0) {
		v174 = v37
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v46 + (l7 - v38)
	v72 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v20+int32(8), v20)
	mBase = m.M
	if int32(0) < v72 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2, 2))))
	if v57 == int32(0) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	if base.Ui32(v84) < base.Ui32(l4) {
		goto L33
	} else {
		goto L34
	}
L19:
	;
	v84 = v37
	v85 = v72
	v87 = v37 - l3
	goto L22
L20:
	;
	v128 = v37
	goto L21
L21:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v138 = v137 - l6
	v139 = v128 - l3
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))))
	if v141 != 0 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v93 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v128 = v114
	goto L21
L24:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v201 = v96 - l6
	v203 = v87
	goto L6
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v23) <= base.Ui32(v84) {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v99 = int32(8)
	v105 = v85<<(uint(v99)%32) | int32(base.Ui32(v85&int32(65280))>>(uint(v99)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))) = uint16(v105)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v107 - int32(1)
	v111 = int32(2)
	v114 = v84 + v111
	v117 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v20+v99, v20)
	mBase = m.M
	if int32(0) < v117 {
		v84 = v114
		v85 = v117
		v87 = v87 + v111
		goto L22
	} else {
		goto L28
	}
L28:
	;
	goto L23
L29:
	;
	v142 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v140 + v142
	v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))))
	if v146 != 0 {
		v241 = v138
		v243 = v139
		v249 = v142
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v241 = v138
	v243 = v139
	v249 = int32(0)
	goto L1
L32:
	;
	goto L31
L33:
	;
	v150 = int32(base.Ui32(v85) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v150)
	v154 = v84 + int32(1)
	goto L35
L34:
	;
	v154 = v84
	goto L35
L35:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v201 = v155 - l6
	v203 = v154 - l3
	goto L6
L36:
	;
	if base.Ui32(v23) <= base.Ui32(v37) {
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v162 = int32(8)
	v166 = v54<<(uint(v162)%32) | int32(base.Ui32(v54)>>(uint(v162)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(v166)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v168 - int32(1)
	v174 = v37 + int32(2)
	goto L11
L38:
	;
	goto L5
L39:
	;
	v180 = int32(base.Ui32(v54) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v180)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v183 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v182 - v183
	v201 = v38 + v183
	v203 = v37 - l3 + v183
	goto L6
}
func F_my_uca_strnxfrm_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v199 int32
	_ = v199
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v290 int32
	_ = v290
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v439, v439__h uint64
	_, _ = v439, v439__h
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v444, v444__h uint64
	_, _ = v444, v444__h
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_utf8mb3(m, v20+int32(8), v20)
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
		v302 = v149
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
	v65 = F_my_uca_scanner_next_utf8mb3(m, v20+v55, v20)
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
	v309 = l3 + v302
	v316 = l8 & int32(65536)
	if l8&int32(256) != 0 {
		goto L46
	} else {
		goto L47
	}
L26:
	;
	if v144 == int32(0) {
		v302 = v149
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
	v290 = v149 + v171<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v290
	v302 = v290
	goto L25
L32:
	;
	v176 = int32(8)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v176)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v183<<(uint(int32(6))%32))), 0, 2))))
	v189 = int32(base.Ui32(v187) >> (uint(v176) % 32))
	if base.Ui32(v171) < base.Ui32(int32(16)) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v247 = v230
	v251 = v234
	goto L41
L34:
	;
	v230 = v166
	v234 = v171
	goto L33
L35:
	;
	goto L36
L36:
	;
	v197, v197__h = base.Simd_p_fx208(m, v189, v187)
	v199 = v171 & int32(2147483632)
	v210 = v166
	v214 = v199
	goto L37
L37:
	;
	base.Simd_p_v128_store(m, v210, int32(0), v197, v197__h)
	v222 = int32(16)
	base.Simd_p_v128_store(m, v210, v222, v197, v197__h)
	v227 = v214 - v222
	if v227 != 0 {
		v210 = v210 + int32(32)
		v214 = v227
		goto L37
	} else {
		goto L39
	}
L38:
	;
	if v171 == v199 {
		goto L31
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v230 = v166 + v199<<(uint(int32(1))%32)
	v234 = v171 & int32(15)
	goto L33
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v189)
	v264 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v264)), 0, 1))) = uint8(v187)
	v270 = v251 - v264
	if v270 != 0 {
		v247 = v247 + int32(2)
		v251 = v270
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L31
L43:
	;
	goto L42
L44:
	;
	m.G0 = v20 + int32(32)
	return
L45:
	;
	goto L44
L46:
	;
	if v316 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	if v316 == int32(0) {
		goto L45
	} else {
		goto L68
	}
L49:
	;
	v320 = v309 - int32(1)
	if base.Ui32(v320) < base.Ui32(l3) {
		goto L45
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if base.Ui32(v309) <= base.Ui32(l3) {
		goto L45
	} else {
		goto L56
	}
L52:
	;
	v322 = l3
	v326 = v320
	goto L53
L53:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v332 = int32(-1)
	v333 = v331 ^ v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v333)
	v336 = v330 ^ v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))) = uint8(v336)
	v338 = int32(1)
	v339 = v322 + v338
	v341 = v326 - v338
	if base.Ui32(v339) <= base.Ui32(v341) {
		v322 = v339
		v326 = v341
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L45
L55:
	;
	goto L54
L56:
	;
	v344 = v309 - l3
	if base.Ui32(v344) < base.Ui32(int32(16)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v380 = v372
	goto L65
L58:
	;
	v372 = l3
	goto L57
L59:
	;
	goto L60
L60:
	;
	v348 = v344 & int32(-16)
	v350 = l3
	v352 = v348
	goto L61
L61:
	;
	v358 = int32(0)
	base.Simd_p_fx3(m, v350)
	v363 = int32(16)
	v366 = v352 - v363
	if v366 != 0 {
		v350 = v350 + v363
		v352 = v366
		goto L61
	} else {
		goto L63
	}
L62:
	;
	if v344 == v348 {
		goto L45
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	v372 = l3 + v348
	goto L57
L65:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	v386 = v384 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))) = uint8(v386)
	v389 = v380 + int32(1)
	if v389 != v309 {
		v380 = v389
		goto L65
	} else {
		goto L67
	}
L66:
	;
	goto L45
L67:
	;
	goto L66
L68:
	;
	v394 = v309 - int32(1)
	if base.Ui32(v394) <= base.Ui32(l3) {
		goto L45
	} else {
		goto L69
	}
L69:
	;
	v399 = v309 - int32(2)
	v401 = l3 + int32(1)
	if base.Ui32(v401) < base.Ui32(v399) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v463 = v455
	v466 = v458
	goto L84
L71:
	;
	v403 = v399
	goto L73
L72:
	;
	v403 = v401
	goto L73
L73:
	;
	v404 = l3 ^ int32(-1) + v403
	v406 = base.B2i32(v404 != int32(0))
	v408 = int32(1)
	v410 = int32(base.Ui32(v404-v406)>>(uint(v408)%32)) + v406
	v412 = v410 + v408
	if base.Ui32(v412) < base.Ui32(int32(32)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v455 = l3
	v458 = v394
	goto L70
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v309) <= base.Ui32(l3) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v424 = v412 & int32(-16)
	v427 = l3
	v429 = v309 - int32(16)
	v430 = v424
	goto L80
L78:
	;
	if base.Ui32(v401+v410) <= base.Ui32(v309+(v410^int32(-1))) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v455 = l3
	v458 = v394
	goto L70
L80:
	;
	v435 = int32(0)
	v439, v439__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v429, v427, v439, v439__h)
	v447 = int32(16)
	v452 = v430 - v447
	if v452 != 0 {
		v427 = v427 + v447
		v429 = v429 - v447
		v430 = v452
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v412 == v424 {
		goto L45
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	v455 = l3 + v424
	v458 = v394 - v424
	goto L70
L84:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))) = uint8(v471)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))) = uint8(v470)
	v474 = int32(1)
	v475 = v463 + v474
	v477 = v466 - v474
	if base.Ui32(v475) < base.Ui32(v477) {
		v463 = v475
		v466 = v477
		goto L84
	} else {
		goto L86
	}
L85:
	;
	goto L45
L86:
	;
	goto L85
}
func F_my_uca_strnxfrm_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	if l7&int32(64) != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l1, l5, l6)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			v16 = v14
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			v18 = l2 + l3
			F_my_uca_strnxfrm_onelevel_utf16(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v22 = l2 + v21
				if l7&int32(128) == int32(0) {
					v62 = v22
				} else {
					if base.Ui32(l3) <= base.Ui32(v21) {
						v62 = v22
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						v29 = int32(8)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
						v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
						v42 = int32(base.Ui32(v40) >> (uint(v29) % 32))
						v49 = v22
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v42)
							v54 = v49 + int32(1)
							if base.Ui32(v54) < base.Ui32(v18) {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))) = uint8(v40)
								v59 = v49 + int32(2)
							} else {
								v59 = v54
							}
							if base.Ui32(v59) < base.Ui32(v18) {
								v49 = v59
								continue
							} else {
								break
							}
							break
						}
						v62 = v59
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62 - l2
				return
			}
		}
	} else {
		v16 = l6
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v18 = l2 + l3
		F_my_uca_strnxfrm_onelevel_utf16(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = l2 + v21
			if l7&int32(128) == int32(0) {
				v62 = v22
			} else {
				if base.Ui32(l3) <= base.Ui32(v21) {
					v62 = v22
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
					v29 = int32(8)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
					v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
					v42 = int32(base.Ui32(v40) >> (uint(v29) % 32))
					v49 = v22
					for {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v42)
						v54 = v49 + int32(1)
						if base.Ui32(v54) < base.Ui32(v18) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))) = uint8(v40)
							v59 = v49 + int32(2)
						} else {
							v59 = v54
						}
						if base.Ui32(v59) < base.Ui32(v18) {
							v49 = v59
							continue
						} else {
							break
						}
						break
					}
					v62 = v59
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62 - l2
			return
		}
	}
}

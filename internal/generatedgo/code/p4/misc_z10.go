package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z10check_wordPK15charset_info_stP10st_typelibPKcS5_PS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v200 int32
	_ = v200
	v6 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v22 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v200
L2:
	;
	v200 = v6
	goto L1
L3:
	;
	goto L4
L4:
	;
	v31 = v6
	v35 = v6
	v36 = v6
	v38 = v6
	v41 = v6
	goto L6
L5:
	;
	v200 = int32(0)
	goto L1
L6:
	;
	v43 = v36 << (uint(int32(2)) % 32)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v44)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v43)), 0, 4)))
	v50 = v46 + v49
	if base.Ui32(l3) <= base.Ui32(l2) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	if v172 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L8:
	;
	v184 = v36 + int32(1)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v184) < base.Ui32(v185) {
		v31 = v172
		v35 = v176
		v36 = v184
		v38 = v179
		v41 = v182
		goto L6
	} else {
		goto L52
	}
L9:
	;
	v151 = v138 - l2
	if base.B2i32(base.Ui32(v141) < base.Ui32(v50))&base.B2i32(base.Ui32(v151) <= base.Ui32(v35)) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L10:
	;
	v138 = l2
	v141 = v46
	v149 = v41
	goto L9
L11:
	;
	goto L12
L12:
	;
	if v49 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v138 = l2
	v141 = v46
	v149 = v41
	goto L9
L14:
	;
	goto L15
L15:
	;
	v60 = l2
	v63 = v46
	v69 = int32(0)
	v71 = v41
	goto L16
L16:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v20+int32(12), v63, v50)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	switch v101 {
	case 0:
		v138 = v100
		v141 = v102
		v149 = v104
		goto L9
	case 1:
		goto L31
	default:
		goto L30
	}
L18:
	;
	return int32(0)
L19:
	;
	if v76 <= int32(0) {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v20+int32(8), v60, l3)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	if v86 <= int32(0) {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v63, v76, v60, v86, int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L18
	} else {
		goto L24
	}
L23:
	;
	goto L17
L24:
	;
	if v93 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v100 = v60
	v101 = v69
	v102 = v63
	v104 = v71
	goto L23
L26:
	;
	goto L27
L27:
	;
	v95 = v63 + v76
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 1))))
	v97 = v60 + v86
	if base.Ui32(l3) <= base.Ui32(v97) {
		v100 = v97
		v101 = v86
		v102 = v95
		v104 = v96
		goto L23
	} else {
		goto L28
	}
L28:
	;
	if base.Ui32(v95) < base.Ui32(v50) {
		v60 = v97
		v63 = v95
		v69 = v86
		v71 = v96
		goto L16
	} else {
		goto L29
	}
L29:
	;
	v100 = v97
	v101 = v86
	v102 = v95
	v104 = v96
	goto L23
L30:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v20+int32(4), v100, l3)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L18
	} else {
		goto L36
	}
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v104)), 1, 1))))
	if v107&int32(8) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v138 = v100 - int32(1)
	v141 = v102
	v149 = v104
	goto L9
L33:
	;
	goto L34
L34:
	;
	if v107&int32(7) == int32(0) {
		v138 = v100
		v141 = v102
		v149 = v104
		goto L9
	} else {
		goto L35
	}
L35:
	;
	goto L30
L36:
	;
	if int32(1) < v121 {
		v172 = v31
		v176 = v35
		v179 = v38
		v182 = v104
		goto L8
	} else {
		goto L37
	}
L37:
	;
	if v121 != int32(1) {
		v138 = v100
		v141 = v102
		v149 = v104
		goto L9
	} else {
		goto L38
	}
L38:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 1))))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v128)), 1, 1))))
	if v130&int32(7) != 0 {
		v172 = v31
		v176 = v35
		v179 = v38
		v182 = v104
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v138 = v100
	v141 = v102
	v149 = v104
	goto L9
L40:
	;
	v172 = v36 + int32(1)
	v176 = v151
	v179 = base.B2i32(base.Ui32(v50) <= base.Ui32(v141))
	v182 = v149
	goto L8
L41:
	;
	goto L42
L42:
	;
	if v35 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v172 = v31
	v176 = int32(0)
	v179 = v38
	v182 = v149
	goto L8
L44:
	;
	goto L45
L45:
	;
	if v38 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v163 = v31
	goto L48
L47:
	;
	v163 = int32(0)
	goto L48
L48:
	;
	if v151 != v35 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v165 = v31
	goto L51
L50:
	;
	v165 = v163
	goto L51
L51:
	;
	v172 = v165
	v176 = v35
	v179 = v38
	v182 = v149
	goto L8
L52:
	;
	goto L7
L53:
	;
	v200 = int32(0)
	goto L1
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l2 + v176
	v200 = v172
	goto L1
}
func F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v179 int32
	_ = v179
	var v182 int64
	_ = v182
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v488 int64
	_ = v488
	var v490 int64
	_ = v490
	var v493 int64
	_ = v493
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v597 int32
	_ = v597
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = int32(40)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v22)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(1300))), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(1304))), 0, 4)))
	if v30 != v33 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v15&int32(64) == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	return int32(0)
L4:
	;
	v41 = v30
	goto L7
L5:
	;
	goto L6
L6:
	;
	v82 = int32(0)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v84 == v82 {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v50 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v67 = v41 + int32(4)
	if v67 != v33 {
		v41 = v67
		goto L7
	} else {
		goto L13
	}
L10:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4)))
	if l0 != v53 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 56, 4)))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(16872560)+v55&int32(7)*int32(5))), 0, 1))))
	if v61 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	return int32(0)
L13:
	;
	goto L8
L14:
	;
	if l2&int32(-3) != int32(1) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v597 = v82
	goto L16
L16:
	;
	return v597
L17:
	;
	goto L44
L18:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1592, 1))))
	if v91 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1528, 4)))
	if v92 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v94 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	goto L17
L22:
	;
	F__ZN9trx_sys_t11register_rwEP5trx_t(m, v27)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	v102 = base.AtomicRmwAdd32(m, int32(0), int32(27744420), int32(1))
	v111 = v102 & int32(127)
	goto L25
L25:
	;
	v121 = (v111 + int32(1)) & int32(127)
	v123 = v111 << (uint(int32(7)) % 32)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(18637568))), 16832, 4)))
	if v126 == int32(0) {
		v111 = v121
		goto L25
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1528, 4))) = v130
	v179 = base.AtomicLoad32_8u(m, v27, int32(1384))
	if v179 != int32(1) {
		goto L21
	} else {
		goto L43
	}
L27:
	;
	v130 = v123 + int32(18654400)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	if v132 != v126 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v154 = int32(0)
	goto L36
L29:
	;
	v135 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v130, int32(56), 4)))))
	if v135&int32(1) != 0 {
		v111 = v121
		goto L25
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121<<(uint(int32(7))%32)+int32(18637568))), 16832, 4)))
	if v142 == int32(0) {
		goto L28
	} else {
		goto L33
	}
L32:
	;
	goto L28
L33:
	;
	if v126 == v142 {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619032, 0, 4)))
	if v147 != 0 {
		v111 = v121
		goto L25
	} else {
		goto L35
	}
L35:
	;
	goto L28
L36:
	;
	v166 = base.AtomicRmwCmpxchg32(m, v130, int32(56), v154, v154+int32(2))
	v167 = base.B2i32(v166 == v154)
	if v167 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v167 == int32(0) {
		v111 = v121
		goto L25
	} else {
		goto L42
	}
L38:
	;
	if v166&int32(1) == int32(0) {
		v154 = v166
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	goto L40
L42:
	;
	goto L26
L43:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1416, 8))) = v182
	goto L21
L44:
	;
	v210 = int32(27585408)
	goto L50
L45:
	;
	if v231 != 0 {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	goto L45
L48:
	;
	v231 = v229
	goto L47
L49:
	;
	v229 = int32(10)
	goto L48
L50:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	switch v217&int32(2147483647) - int32(2147483646) {
	case 0:
		v229 = int32(6)
		goto L48
	case 1:
		goto L49
	default:
		goto L52
	}
L51:
	;
	v231 = int32(0)
	goto L47
L52:
	;
	v225 = base.AtomicRmwCmpxchg32(m, v210, int32(0), v217, v217+int32(1))
	if v225 != v217 {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27585408))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L23
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if l1 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L56
L58:
	;
	goto L170
L59:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v239 != l0 {
		v548 = int32(16)
		goto L58
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	goto L63
L62:
	;
	goto L61
L63:
	;
	v243 = l0 + int32(280)
	v245 = int32(0)
	v249 = base.AtomicRmwCmpxchg32(m, v243, v245, v245, int32(2147483647))
	goto L67
L64:
	;
	if v249 != 0 {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	goto L64
L67:
	;
	goto L69
L69:
	;
	goto L66
L70:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v243)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L23
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if l2 <= int32(1) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L72
L74:
	;
	goto L86
L75:
	;
	v258 = int32(0)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if v259 == v258 {
		v296 = v258
		goto L74
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v263 = int32(0)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	if v264 == v263 {
		v296 = v263
		goto L74
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v274 = v264
	goto L80
L80:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	if v282 == v27 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v296 = v263
	goto L74
L82:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
	if v291 != 0 {
		v274 = v291
		goto L80
	} else {
		goto L85
	}
L83:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 56, 4)))
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(16872528)+v284&int32(7)*int32(5))), 0, 1))))
	if v290 != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v296 = v274
	goto L74
L85:
	;
	goto L81
L86:
	;
	v306 = v27 + int32(88)
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))))
	if v313&int32(15) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	if v454 != 0 {
		goto L136
	} else {
		goto L137
	}
L89:
	;
	goto L87
L90:
	;
	v319 = int32(10)
	v321 = base.AtomicRmwCmpxchg32(m, v306, int32(4), int32(0), v319)
	v454 = v321 & v319
	goto L89
L91:
	;
	goto L92
L92:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 4)))
	v327 = v325 & int32(1073741823)
	v328 = m.G1
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(4))), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 20, 4)))
	if v327 != v332 {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	v454 = v447
	goto L89
L94:
	;
	v447 = v441
	goto L93
L95:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 16, 4))) = v417
	v420 = v331 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 12, 4))) = v420
	v423 = v27 + int32(104)
	if v417 != v420 {
		goto L132
	} else {
		goto L133
	}
L96:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 8, 4)))
	if v404 == int32(0) {
		v414 = v401
		goto L95
	} else {
		goto L128
	}
L97:
	;
	v357 = int32(56)
	if v327 == int32(1073741822) {
		v441 = v357
		goto L94
	} else {
		goto L104
	}
L98:
	;
	if v324&int32(8) == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	if v324&int32(3) != int32(1) {
		goto L97
	} else {
		goto L102
	}
L100:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 20, 4)))
	if int32(0) <= v338 {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 20, 4))) = int32(0)
	v401 = v325 & int32(1073741824)
	goto L96
L102:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v350) {
		v441 = int32(6)
		goto L94
	} else {
		goto L103
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 20, 4))) = v350 + int32(1)
	v447 = int32(0)
	goto L93
L104:
	;
	if v327 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	if v324&int32(128) != 0 {
		goto L111
	} else {
		goto L112
	}
L106:
	;
	if v325 == int32(0) {
		goto L105
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v447 = int32(10)
	goto L93
L109:
	;
	if v324&int32(4) != 0 {
		goto L105
	} else {
		goto L110
	}
L110:
	;
	goto L108
L111:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 76, 4)))
	if v369 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v382 = v332
	goto L113
L113:
	;
	v387 = base.AtomicRmwCmpxchg32(m, v306, int32(4), v325, v382|v325&int32(1073741824))
	if v325 != v387 {
		goto L120
	} else {
		goto L121
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 76, 4))) = int32(-12)
	goto L116
L115:
	;
	goto L116
L116:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 80, 4))) = v27 + int32(104)
	if v374 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v380 = v332 | int32(-2147483648)
	goto L119
L118:
	;
	v380 = v332
	goto L119
L119:
	;
	v382 = v380
	goto L113
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 80, 4))) = int32(0)
	v391 = int32(12)
	if v324&v391 == v391 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	goto L122
L122:
	;
	if v324&int32(8) == int32(0) {
		v414 = v325
		goto L95
	} else {
		goto L127
	}
L123:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 8, 4)))
	if v395 != 0 {
		v441 = v357
		goto L94
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v447 = int32(10)
	goto L93
L126:
	;
	goto L125
L127:
	;
	v401 = v325
	goto L96
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 80, 4))) = int32(0)
	if v324&int32(4) != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v413 = int32(56)
	goto L131
L130:
	;
	v413 = int32(10)
	goto L131
L131:
	;
	v447 = v413
	goto L93
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417-int32(4))), 0, 4))) = v423
	goto L134
L133:
	;
	goto L134
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 72, 4))) = v423
	v429 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 80, 4))) = v429
	if v414 == v429 {
		v441 = v429
		goto L94
	} else {
		goto L135
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 20, 4))) = int32(0)
	v441 = int32(62)
	goto L94
L136:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v306)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L23
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	if v296 != 0 {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	goto L138
L140:
	;
	goto L151
L141:
	;
	v460 = int32(40)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v460)), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+v460)), 0, 4)))
	v467 = base.AtomicLoad32_8u(m, v465, int32(192))
	if v467 == int32(1) {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L143
L143:
	;
	v497 = int32(0)
	F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t(m, l0, l2, v27, v497)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L23
	} else {
		goto L150
	}
L144:
	;
	v470 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1496, 4))) = v470
	v501 = v470
	goto L140
L145:
	;
	goto L146
L146:
	;
	F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t(m, l0, l2|int32(256), v465, v296)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L23
	} else {
		goto L147
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 196, 4))) = l3
	v478 = int32(15)
	v480 = int32(0)
	v481 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567280), int32(0), 4)))))
	if v481&int32(128) == v480 {
		v501 = v478
		goto L140
	} else {
		goto L148
	}
L148:
	;
	v486 = int32(27549160)
	v488 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549160, 0, 8)))
	v490 = v488 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549160, 0, 8))) = v490
	v493 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549168, 0, 8)))
	if v488 < v493 {
		v501 = v478
		goto L140
	} else {
		goto L149
	}
L149:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549168, 0, 8))) = v490
	v501 = v478
	goto L140
L150:
	;
	v501 = v497
	goto L140
L151:
	;
	v505 = F___pthread_mutex_unlock(m, v306)
	mBase = m.M
	goto L152
L152:
	;
	goto L154
L154:
	;
	goto L158
L155:
	;
	v548 = v501
	goto L58
L157:
	;
	goto L155
L158:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v520 = int32(1)
	v524 = v519 & int32(2147483647)
	if v524 != v520 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	if v531 != 0 {
		goto L167
	} else {
		goto L168
	}
L160:
	;
	v527 = v519 - v520
	goto L162
L161:
	;
	v527 = int32(0)
	goto L162
L162:
	;
	if v524 != int32(2147483647) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v531 = v527
	goto L165
L164:
	;
	v531 = int32(0)
	goto L165
L165:
	;
	v533 = base.AtomicRmwCmpxchg32(m, v243, int32(0), v519, v531)
	if v533 != v519 {
		goto L158
	} else {
		goto L166
	}
L166:
	;
	goto L159
L167:
	;
	goto L157
L168:
	;
	v535 = int32(0)
	if base.B2i32(v518 == v535)&base.B2i32(v535 <= v519) != 0 {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	F___wasilibc_futex_wake_wasix(m, v243, v524)
	mBase = m.M
	goto L167
L170:
	;
	v557 = int32(27585408)
	goto L174
L171:
	;
	v597 = v548
	goto L16
L173:
	;
	goto L171
L174:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v569 = int32(1)
	v573 = v568 & int32(2147483647)
	if v573 != v569 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	if v580 != 0 {
		goto L183
	} else {
		goto L184
	}
L176:
	;
	v576 = v568 - v569
	goto L178
L177:
	;
	v576 = int32(0)
	goto L178
L178:
	;
	if v573 != int32(2147483647) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v580 = v576
	goto L181
L180:
	;
	v580 = int32(0)
	goto L181
L181:
	;
	v582 = base.AtomicRmwCmpxchg32(m, v557, int32(0), v568, v580)
	if v582 != v568 {
		goto L174
	} else {
		goto L182
	}
L182:
	;
	goto L175
L183:
	;
	goto L173
L184:
	;
	v584 = int32(0)
	if base.B2i32(v567 == v584)&base.B2i32(v584 <= v568) != 0 {
		goto L183
	} else {
		goto L185
	}
L185:
	;
	F___wasilibc_futex_wake_wasix(m, v557, v573)
	mBase = m.M
	goto L183
}
func F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v235 int64
	_ = v235
	var v236 int32
	_ = v236
	var v240 int64
	_ = v240
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int64
	_ = v540
	var v541 int64
	_ = v541
	var v548 int64
	_ = v548
	var v553 int64
	_ = v553
	var v555 int64
	_ = v555
	var v557 int64
	_ = v557
	var v561 int64
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v663 int32
	_ = v663
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v747 int32
	_ = v747
	var v748 int64
	_ = v748
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v836 int32
	_ = v836
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v884 int32
	_ = v884
	var v890 int32
	_ = v890
	var v892 int64
	_ = v892
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v896 int64
	_ = v896
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v935 int32
	_ = v935
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1030 int32
	_ = v1030
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1078 int64
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1085 int32
	_ = v1085
	var v1086 int64
	_ = v1086
	var v1089 int32
	_ = v1089
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1110 int32
	_ = v1110
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1120 int32
	_ = v1120
	var v1124 int32
	_ = v1124
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1135 int64
	_ = v1135
	var v1138 int64
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1141 int64
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1202 int32
	_ = v1202
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1233 int32
	_ = v1233
	var v1236 int64
	_ = v1236
	var v1243 int32
	_ = v1243
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1294 int32
	_ = v1294
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1344 int32
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1351 int32
	_ = v1351
	var v1354 int32
	_ = v1354
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1372 int32
	_ = v1372
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1390 int32
	_ = v1390
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1443 int32
	_ = v1443
	var v1445 int32
	_ = v1445
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1452 int32
	_ = v1452
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1475 int64
	_ = v1475
	var v1476 int64
	_ = v1476
	var v1481 int32
	_ = v1481
	var v1485 int32
	_ = v1485
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1501 int32
	_ = v1501
	var v1503 int32
	_ = v1503
	var v1505 int32
	_ = v1505
	var v1509 int32
	_ = v1509
	var v1513 int32
	_ = v1513
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1524 int32
	_ = v1524
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1551 int32
	_ = v1551
	var v1554 int32
	_ = v1554
	var v1555 int64
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1558 int32
	_ = v1558
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1571 int32
	_ = v1571
	var v1576 int32
	_ = v1576
	var v1577 int64
	_ = v1577
	var v1580 int32
	_ = v1580
	var v1584 int32
	_ = v1584
	var v1585 int64
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1592 int32
	_ = v1592
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1597 int32
	_ = v1597
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1605 int32
	_ = v1605
	var v1610 int32
	_ = v1610
	var v1611 int64
	_ = v1611
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1618 int32
	_ = v1618
	var v1619 int64
	_ = v1619
	var v1621 int32
	_ = v1621
	var v1637 int32
	_ = v1637
	var v1650 int32
	_ = v1650
	var v1655 int32
	_ = v1655
	var v1671 int32
	_ = v1671
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1684 int32
	_ = v1684
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1692 int32
	_ = v1692
	var v1695 int32
	_ = v1695
	var v1696 int32
	_ = v1696
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1709 int32
	_ = v1709
	var v1714 int32
	_ = v1714
	var v1719 int32
	_ = v1719
	var v1737 int32
	_ = v1737
	var v1768 int32
	_ = v1768
	v21 = m.G0
	v23 = v21 - int32(544)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 756, 4)))
	v27 = int32(1)
	v29 = l1 + int32(44)
	v31 = F__Z19check_stack_overrunP3THDlPh(m, l0, int32(81920))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v23 + int32(544)
	return v1768
L2:
	;
	return int32(0)
L3:
	;
	if v31 != 0 {
		v1768 = v27
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if v25&int32(32768) != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v90 = base.B2i32(v26 != int32(6)) & base.B2i32(int32(3) < v26)
	if v90 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v37 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v41 = l0 + int32(5244)
	v42 = F___pthread_mutex_lock(m, v41)
	mBase = m.M
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v44 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v61 != 0 {
		goto L22
	} else {
		goto L23
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v61 = v45
	goto L8
L10:
	;
	goto L11
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v47 - int32(4) {
	case 0, 1:
		goto L18
	default:
		goto L13
	case 4, 5:
		goto L17
	case 6:
		goto L15
	case 8, 9, 10, 11:
		v59 = int32(1927)
		goto L12
	case 12, 13:
		goto L16
	case 14, 15:
		goto L14
	}
L12:
	;
	v61 = v59
	goto L8
L13:
	;
	v59 = int32(0)
	goto L12
L14:
	;
	v61 = int32(1159)
	goto L8
L15:
	;
	v61 = int32(4052)
	goto L8
L16:
	;
	v61 = int32(1053)
	goto L8
L17:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v53 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v61 = int32(1317)
	goto L8
L19:
	;
	v54 = int32(4192)
	goto L21
L20:
	;
	v54 = int32(1969)
	goto L21
L21:
	;
	v61 = v54
	goto L8
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v62 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	v85 = F___pthread_mutex_unlock(m, v41)
	mBase = m.M
	v1768 = v27
	goto L1
L25:
	;
	F_my_message(m, v61, v80, int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L2
	} else {
		goto L29
	}
L26:
	;
	v80 = v62 + int32(4)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v66 = int32(1000)
	v69 = base.I32_div_s(v61-v66, v66)
	v70 = int32(2)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v69<<(uint(v70)%32))), 0, 4)))
	v75 = base.I32_rem_s(v61, v66)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v75<<(uint(v70)%32))), 0, 4)))
	v80 = v79
	goto L25
L29:
	;
	goto L24
L30:
	;
	v1768 = int32(1)
	goto L1
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v105 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	if v25&int32(48) != 0 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
	if v95&int32(1) == int32(0) {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v101 = int32(0)
	F_my_error(m, int32(1792), v101, v101)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	goto L30
L36:
	;
	v109 = int32(0)
	F_my_error(m, int32(1046), v109, v109)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L2
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v114 = l1 + int32(20)
	if v25&int32(64) != 0 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	v1768 = v27
	goto L1
L40:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v1719)
	mBase = m.M
	v1737 = m.ExcPending
	if v1737 != 0 {
		goto L2
	} else {
		goto L489
	}
L41:
	;
	v1714 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 580, 1))) = uint8(v1714)
	v1719 = v935
	goto L40
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = v1426
	v1443 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 576, 1))) = uint8(v1443)
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v1445 != 0 {
		goto L426
	} else {
		goto L427
	}
L43:
	;
	v319 = v25 & int32(32)
	if v319 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L44:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v117 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 2))))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4))) = v121
	if v121 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v283 = F__Z14is_locked_viewP3THDP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L2
	} else {
		goto L89
	}
L47:
	;
	v128 = v120 - int32(1)
	v134 = int32(0)
	v135 = v121
	v144 = int32(-2147483648)
	goto L49
L48:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 376, 8))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4))) = v236
	F__ZN5TABLE4initEP3THDP10TABLE_LIST(m, v236, l0, l1)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L2
	} else {
		goto L81
	}
L49:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 340, 4)))
	if v151 != v128 {
		v225 = v134
		v229 = v144
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v225 == int32(0) {
		goto L46
	} else {
		goto L80
	}
L51:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4))) = v231
	if v231 != 0 {
		v134 = v225
		v135 = v231
		v144 = v229
		goto L49
	} else {
		goto L79
	}
L52:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 336, 4)))
	v154 = int32(0)
	if v128 == v154 {
		v178 = v154
		goto L54
	} else {
		goto L55
	}
L53:
	;
	if v178 != 0 {
		v225 = v134
		v229 = v144
		goto L51
	} else {
		goto L62
	}
L54:
	;
	goto L53
L55:
	;
	v159 = v153
	v160 = l1 + int32(785)
	v161 = v128
	goto L56
L56:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	if v165 == v166 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v178 = v165 - v166
	goto L54
L58:
	;
	v168 = int32(1)
	v173 = v161 - v168
	if v173 != 0 {
		v159 = v159 + v168
		v160 = v160 + v168
		v161 = v173
		goto L56
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L57
L61:
	;
	v178 = v154
	goto L54
L62:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 168, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 172, 4)))
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 108, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v182, v183, v184, base.I32_wrap_i64(v185), base.I32_wrap_i64(int64(base.Ui64(v185)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	if v193 != 0 {
		v225 = v134
		v229 = v144
		goto L51
	} else {
		goto L64
	}
L64:
	;
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 376, 8)))
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	if v195 == v196 {
		v225 = v134
		v229 = v144
		goto L51
	} else {
		goto L65
	}
L65:
	;
	if v195 != int64(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v200 != int32(1) {
		v225 = v134
		v229 = v144
		goto L51
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 552, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4)))
	v207 = (v203 - v204) << (uint(int32(1)) % 32)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 152, 4)))
	if v208 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L68
L70:
	;
	v209 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1288, 1))))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 148, 4)))
	v215 = v207 | base.B2i32(v209 == base.B2i32(v210 == int32(0)))
	goto L72
L71:
	;
	v215 = v207
	goto L72
L72:
	;
	v216 = int32(0)
	if base.B2i32(v144 < v216)&base.B2i32(v144 < v215) == v216 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	if v215 < int32(0) {
		v225 = v134
		v229 = v144
		goto L51
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	if v215 != 0 {
		v225 = v135
		v229 = v215
		goto L51
	} else {
		goto L78
	}
L76:
	;
	if v144 <= v215 {
		v225 = v134
		v229 = v144
		goto L51
	} else {
		goto L77
	}
L77:
	;
	goto L75
L78:
	;
	v236 = v135
	v240 = v196
	goto L48
L79:
	;
	goto L50
L80:
	;
	v235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	v236 = v225
	v240 = v235
	goto L48
L81:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 660, 4)))
	if v247 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1180, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 336, 4)))
	v253 = m.T0[v252].(func(*base.Module, int32, int32) int32)(m, v249, v250)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L2
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v257 = int32(0)
	v259 = F__ZN5TABLE21vers_switch_partitionEP3THDP10TABLE_LISTP18Open_table_context(m, v236, l0, l1, l2)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L2
	} else {
		goto L87
	}
L85:
	;
	if v253 != 0 {
		v1425 = v253
		v1426 = v236
		v1427 = int32(0)
		goto L42
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	if v259 == int32(0) {
		v1425 = v257
		v1426 = v236
		v1427 = v257
		goto L42
	} else {
		goto L88
	}
L88:
	;
	goto L30
L89:
	;
	if v283 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 665, 1))))
	if v285 != int32(1) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v297 == int32(2) {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	v1768 = int32(0)
	goto L1
L94:
	;
	goto L95
L95:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v290
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v289
	F_my_error(m, int32(4089), int32(0), v23)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L2
	} else {
		goto L96
	}
L96:
	;
	v1768 = v27
	goto L1
L97:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v301
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v300
	F_my_error(m, int32(1146), int32(0), v23+int32(16))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L2
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v310
	F_my_error(m, int32(1100), int32(0), v23+int32(32))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L2
	} else {
		goto L101
	}
L100:
	;
	v1768 = v27
	goto L1
L101:
	;
	v1768 = v27
	goto L1
L102:
	;
	v437 = int32(0)
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 656, 4)))
	switch v438 - int32(1) {
	case 0:
		goto L139
	case 1:
		v1768 = v437
		goto L1
	default:
		goto L138
	}
L103:
	;
	v324 = m.G0
	v326 = v324 - int32(448)
	m.G0 = v326
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 24, 4))) = int32(-1)
	v335 = l1 + int32(776)
	if v25&int32(1536) != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	goto L105
L105:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 536, 4))) = v430
	v436 = v430
	goto L102
L106:
	;
	v339 = v326 + int32(24)
	if v25&int32(512) != 0 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	v371 = v335
	v372 = l1 + int32(756)
	goto L108
L108:
	;
	if v25&int32(256) != 0 {
		goto L119
	} else {
		goto L120
	}
L109:
	;
	v344 = int32(1)
	goto L111
L110:
	;
	v344 = int32(2)
	goto L111
L111:
	;
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	if v349 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v371 = v326 + int32(44)
	v372 = v326 + int32(24)
	goto L108
L113:
	;
	base.MemoryCopy(m, v326+int32(52), l1+int32(784), v349)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v355 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 20, 2))) = uint16(v355)
	v357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 2, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 22, 2))) = uint16(v357)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 420, 4))) = int32(1667)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 416, 4))) = int32(8704879)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 4, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 24, 4))) = v359
	goto L112
L116:
	;
	m.G0 = v326 + int32(448)
	if v424 != 0 {
		v1768 = v27
		goto L1
	} else {
		goto L136
	}
L117:
	;
	v424 = int32(1)
	goto L116
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(536))), 0, 4))) = v420
	v424 = int32(0)
	goto L116
L119:
	;
	v375 = int32(1)
	v378 = F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m, l0+int32(296), v372)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L2
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v393 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 20, 1))) = uint8(v393)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 8, 4))) = int32(16769188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 12, 4))) = v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 16, 4))) = l2
	v401 = v326 + int32(8)
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v403 != 0 {
		goto L127
	} else {
		goto L128
	}
L122:
	;
	if v378 != 0 {
		v424 = v375
		goto L116
	} else {
		goto L123
	}
L123:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 16, 4)))
	if v380 != 0 {
		v420 = v380
		goto L118
	} else {
		goto L124
	}
L124:
	;
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = v371 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4))) = v371 + v381 + int32(10)
	F_my_error(m, int32(1684), int32(0), v326)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L2
	} else {
		goto L125
	}
L125:
	;
	v424 = v375
	goto L116
L126:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v410 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l0+int32(296), v372, base.F64_convert_i32_u(v408))
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L2
	} else {
		goto L130
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 4))) = v403
	goto L129
L128:
	;
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v401
	goto L126
L130:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v413
	goto L131
L131:
	;
	if v410 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v415 == int32(0) {
		goto L117
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 16, 4)))
	v420 = v418
	goto L118
L135:
	;
	goto L134
L136:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 536, 4)))
	if v429 != 0 {
		v436 = v429
		goto L102
	} else {
		goto L137
	}
L137:
	;
	v1768 = v27
	goto L1
L138:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 736, 4)))
	if v453&int32(131072) != 0 {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	v443 = int32(0)
	v446 = F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m, l0, v114, l1+int32(28), v443, v443, v443)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L2
	} else {
		goto L140
	}
L140:
	;
	if v446 == int32(0) {
		v1768 = v437
		goto L1
	} else {
		goto L141
	}
L141:
	;
	goto L138
L142:
	;
	v456 = int32(2)
	goto L144
L143:
	;
	v456 = int32(3)
	goto L144
L144:
	;
	if v453&int32(65536) != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v459 = int32(1)
	goto L147
L146:
	;
	v459 = v456
	goto L147
L147:
	;
	if v25&int32(2) == int32(0) {
		goto L153
	} else {
		goto L154
	}
L148:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	if v952 != 0 {
		goto L297
	} else {
		goto L298
	}
L149:
	;
	v916 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 665, 1))))
	if v916 != 0 {
		v935 = v486
		goto L148
	} else {
		goto L285
	}
L150:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 304, 4)))
	if v853 != 0 {
		goto L253
	} else {
		goto L254
	}
L151:
	;
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 727, 1))))
	if v830 != int32(1) {
		v935 = v780
		goto L148
	} else {
		goto L252
	}
L152:
	;
	v802 = int32(1)
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 556, 4)))
	if v804 != int32(5) {
		v1768 = v802
		goto L1
	} else {
		goto L243
	}
L153:
	;
	goto L156
L154:
	;
	goto L155
L155:
	;
	v780 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l0, l1, v459, v23+int32(540))
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L2
	} else {
		goto L241
	}
L156:
	;
	v486 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l0, l1, v459, v23+int32(540))
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L2
	} else {
		goto L158
	}
L158:
	;
	if v486 == int32(0) {
		goto L152
	} else {
		goto L159
	}
L159:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 727, 1))))
	if v490 != 0 {
		v836 = v486
		goto L150
	} else {
		goto L160
	}
L160:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 232, 4)))
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 392, 1))))
	if v492 != int32(1) {
		goto L149
	} else {
		goto L161
	}
L161:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	if v495 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v500 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 1))) = uint8(v500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4))) = int32(16769188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 116, 4))) = v500
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 120, 4))) = l2
	v508 = v23 + int32(112)
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v510 != 0 {
		goto L169
	} else {
		goto L170
	}
L163:
	;
	F__Z16tc_release_tableP5TABLE(m, v495)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L2
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v486)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L2
	} else {
		goto L167
	}
L166:
	;
	goto L162
L167:
	;
	goto L162
L168:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 12, 4)))
	v518 = m.T0[v517].(func(*base.Module, int32) int32)(m, v436)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L2
	} else {
		goto L172
	}
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 4, 4))) = v510
	goto L171
L170:
	;
	goto L171
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v508
	goto L168
L172:
	;
	v520 = m.G0
	v522 = v520 - int32(16)
	m.G0 = v522
	v524 = F__Z14tdc_lock_shareP3THDPKcS2_(m, l0, v513, v514)
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L2
	} else {
		goto L174
	}
L173:
	;
	m.G0 = v522 + int32(16)
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v773
	goto L239
L174:
	;
	if base.Ui32(v524) < base.Ui32(int32(2)) {
		v761 = v524
		goto L173
	} else {
		goto L175
	}
L175:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 392, 1))))
	if v528 == int32(1) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v534 = m.G0
	v535 = int32(16)
	v536 = v534 - v535
	m.G0 = v536
	v539 = F___clock_gettime(m, int32(0), v536)
	mBase = m.M
	v540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 8)))
	v541 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 8, 4))))
	m.G0 = v536 + v535
	v548 = base.I64_div_u_s(v541, int64(1000))
	goto L179
L177:
	;
	goto L178
L178:
	;
	v759 = F___pthread_mutex_unlock(m, v524+int32(400))
	mBase = m.M
	v761 = int32(0)
	goto L173
L179:
	;
	v553 = int64(1000000000)
	v555 = (v540*int64(1000000)+v548)*int64(1000) + base.I64_extend_i32_u(v515)*v553
	v557 = base.I64_div_u_s(v555, v553)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 8))) = v557
	v561 = v555 - v557*v553
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 8, 4))) = uint32(v561)
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 396, 4)))
	v564 = m.G0
	v566 = v564 - int32(32)
	m.G0 = v566
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 20, 4))) = v518
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 16, 4))) = v563
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 8, 4))) = int32(16842156)
	v573 = l0 + int32(296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 12, 4))) = v573
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 232, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 24, 4))) = v576
	v579 = v575 + int32(496)
	if v576 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 20, 4))) = v566 + int32(24)
	goto L182
L181:
	;
	goto L182
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 4))) = v566 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 28, 4))) = v579
	goto L185
L183:
	;
	m.G0 = v566 + int32(32)
	v761 = v753
	goto L173
L184:
	;
	v753 = int32(1)
	goto L183
L185:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 232, 4)))
	v588 = int32(400)
	v590 = F___pthread_mutex_unlock(m, v587+v588)
	mBase = m.M
	v592 = l0 + v588
	v594 = F___pthread_mutex_lock(m, v592)
	mBase = m.M
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 72, 4)))
	if v595 != 0 {
		goto L189
	} else {
		goto L190
	}
L186:
	;
	goto L184
L187:
	;
	v747 = int32(m.ExcTag)
	v748 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v566
	{
		m.ExcTag = uint32(v747)
		m.ExcVals[0] = uint64(v748)
		m.ExcPending = 1
	}
	goto L2
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v566 + int32(8)
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 80, 1))))
	if v618 != 0 {
		goto L198
	} else {
		goto L199
	}
L189:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4))) = v596 + int32(1)
	goto L192
L190:
	;
	goto L191
L191:
	;
	v612 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 80, 1))) = uint8(v612)
	goto L188
L192:
	;
	v604 = F_pthread_cond_wait(m, l0+int32(424), v592)
	mBase = m.M
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 72, 4)))
	if v605 != 0 {
		goto L192
	} else {
		goto L194
	}
L193:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4))) = v606 - int32(1)
	goto L191
L194:
	;
	goto L193
L195:
	;
	F__ZN11MDL_context13find_deadlockEv(m, v573)
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L187
	} else {
		goto L204
	}
L196:
	;
	v635 = F___pthread_mutex_unlock(m, v592)
	mBase = m.M
	goto L195
L197:
	;
	v633 = F_pthread_cond_signal(m, l0+int32(424))
	mBase = m.M
	goto L196
L198:
	;
	v619 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 80, 1))) = uint8(v619)
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4)))
	if v621 != 0 {
		goto L197
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	v622 = F___pthread_mutex_lock(m, v592)
	mBase = m.M
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 72, 4)))
	v625 = v623 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 72, 4))) = v625
	if v625 != 0 {
		goto L196
	} else {
		goto L202
	}
L201:
	;
	goto L196
L202:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4)))
	if v627 == int32(0) {
		goto L196
	} else {
		goto L203
	}
L203:
	;
	goto L197
L204:
	;
	v642 = F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none(m, v573, l0+int32(200), v522, int32(1), int32(18547968))
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L187
	} else {
		goto L205
	}
L205:
	;
	v645 = F___pthread_mutex_lock(m, v592)
	mBase = m.M
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 72, 4)))
	if v646 != 0 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = int32(0)
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 80, 1))))
	if v668 != 0 {
		goto L216
	} else {
		goto L217
	}
L207:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4))) = v647 + int32(1)
	goto L210
L208:
	;
	goto L209
L209:
	;
	v663 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 80, 1))) = uint8(v663)
	goto L206
L210:
	;
	v655 = F_pthread_cond_wait(m, l0+int32(424), v592)
	mBase = m.M
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 72, 4)))
	if v656 != 0 {
		goto L210
	} else {
		goto L212
	}
L211:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4))) = v657 - int32(1)
	goto L209
L212:
	;
	goto L211
L213:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 232, 4)))
	v689 = F___pthread_mutex_lock(m, v686+int32(400))
	mBase = m.M
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 28, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 24, 4)))
	if v691 != 0 {
		goto L222
	} else {
		goto L223
	}
L214:
	;
	v685 = F___pthread_mutex_unlock(m, v592)
	mBase = m.M
	goto L213
L215:
	;
	v683 = F_pthread_cond_signal(m, l0+int32(424))
	mBase = m.M
	goto L214
L216:
	;
	v669 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 80, 1))) = uint8(v669)
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4)))
	if v671 != 0 {
		goto L215
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	v672 = F___pthread_mutex_lock(m, v592)
	mBase = m.M
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 72, 4)))
	v675 = v673 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 72, 4))) = v675
	if v675 != 0 {
		goto L214
	} else {
		goto L220
	}
L219:
	;
	goto L214
L220:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 76, 4)))
	if v677 == int32(0) {
		goto L214
	} else {
		goto L221
	}
L221:
	;
	goto L215
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 20, 4))) = v690
	goto L224
L223:
	;
	goto L224
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = v691
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 232, 4)))
	v696 = v694 + int32(428)
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4)))
	if v698 == int32(0) {
		goto L226
	} else {
		goto L227
	}
L225:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 232, 4)))
	v725 = F___pthread_mutex_unlock(m, v722+int32(400))
	mBase = m.M
	v726 = F___pthread_mutex_lock(m, v573)
	mBase = m.M
	v727 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 80, 4))) = v727
	v729 = F___pthread_mutex_unlock(m, v573)
	mBase = m.M
	switch v642 - int32(1) {
	case 0:
		v753 = v727
		goto L183
	case 1:
		goto L236
	case 2:
		goto L235
	default:
		goto L184
	}
L226:
	;
	v702 = F___private_cond_signal(m, v696, int32(-1))
	mBase = m.M
	goto L225
L227:
	;
	goto L228
L228:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 12, 4)))
	if v703 != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v705 = v694 + int32(436)
	goto L232
L230:
	;
	goto L231
L231:
	;
	goto L225
L232:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 4)))
	v712 = base.AtomicRmwCmpxchg32(m, v705, int32(0), v708, v708+int32(1))
	if v708 != v712 {
		goto L232
	} else {
		goto L234
	}
L233:
	;
	F___wasilibc_futex_wake_wasix(m, v705, int32(2147483647))
	mBase = m.M
	goto L231
L234:
	;
	goto L233
L235:
	;
	v739 = int32(0)
	F_my_error(m, int32(1205), v739, v739)
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L187
	} else {
		goto L238
	}
L236:
	;
	v734 = int32(0)
	F_my_error(m, int32(1213), v734, v734)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L187
	} else {
		goto L237
	}
L237:
	;
	goto L184
L238:
	;
	goto L186
L239:
	;
	if v761 == int32(0) {
		goto L156
	} else {
		goto L240
	}
L240:
	;
	v1768 = int32(1)
	goto L1
L241:
	;
	if v780 != 0 {
		goto L151
	} else {
		goto L242
	}
L242:
	;
	goto L152
L243:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 304, 4)))
	if v807 != 0 {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	F__ZN3THD11clear_errorEb(m, l0)
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L2
	} else {
		goto L247
	}
L245:
	;
	goto L246
L246:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4)))
	if v815 == int32(0) {
		v1768 = v802
		goto L1
	} else {
		goto L249
	}
L247:
	;
	v811 = int32(0)
	F_my_error(m, int32(1168), v811, v811)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L2
	} else {
		goto L248
	}
L248:
	;
	v1768 = v802
	goto L1
L249:
	;
	F__ZN3THD11clear_errorEb(m, l0)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L2
	} else {
		goto L250
	}
L250:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 380, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4))) = v821
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 4))) = v820
	F_my_error(m, int32(1356), int32(0), v23-int32(-64))
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L2
	} else {
		goto L251
	}
L251:
	;
	v1768 = v802
	goto L1
L252:
	;
	v836 = v780
	goto L150
L253:
	;
	v855 = int32(0)
	F_my_error(m, int32(1168), v855, v855)
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L2
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	v859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 665, 1))))
	if v859 == int32(1) {
		goto L257
	} else {
		goto L258
	}
L256:
	;
	v1719 = v836
	goto L40
L257:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4))) = v863
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4))) = v862
	F_my_error(m, int32(4089), int32(0), v23+int32(80))
	mBase = m.M
	v871 = m.ExcPending
	if v871 != 0 {
		goto L2
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	v872 = int32(0)
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v873 == v872 {
		v908 = v872
		goto L261
	} else {
		goto L262
	}
L260:
	;
	v1719 = v836
	goto L40
L261:
	;
	if v908 != 0 {
		v1719 = v836
		goto L40
	} else {
		goto L281
	}
L262:
	;
	v876 = F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE(m, l1, l0, v836)
	mBase = m.M
	if v876 != 0 {
		v908 = v872
		goto L261
	} else {
		goto L263
	}
L263:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v877 != 0 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v878 = int32(1)
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	F__ZN16Diagnostics_area16set_error_statusEj(m, v879, int32(1615))
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 0, 1))) = uint8(v878)
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 4, 4))) = v884 + v878
	goto L267
L265:
	;
	goto L266
L266:
	;
	v890 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 727, 1))))
	v892 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 736, 8)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 552, 4)))
	v895 = base.B2i32(v893 == int32(4))
	if v893 == int32(4) {
		goto L269
	} else {
		goto L270
	}
L267:
	;
	v908 = v878
	goto L261
L269:
	;
	v896 = int64(0)
	goto L271
L270:
	;
	v896 = v892
	goto L271
L271:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1296, 8))) = v896
	if v893 == int32(4) {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	v901 = int32(3)
	goto L274
L273:
	;
	v901 = int32(4)
	goto L274
L274:
	;
	if v893 != 0 {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v903 = v901
	goto L277
L276:
	;
	v903 = int32(2)
	goto L277
L277:
	;
	if v890 != 0 {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v904 = int32(1)
	goto L280
L279:
	;
	v904 = v903
	goto L280
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1292, 4))) = v904
	v908 = int32(0)
	goto L261
L281:
	;
	v910 = int32(0)
	v912 = F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb(m, l0, v836, l1, v910)
	mBase = m.M
	v913 = m.ExcPending
	if v913 != 0 {
		goto L2
	} else {
		goto L282
	}
L282:
	;
	if v912 != 0 {
		v1719 = v836
		goto L40
	} else {
		goto L283
	}
L283:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v836)
	mBase = m.M
	v915 = m.ExcPending
	if v915 != 0 {
		goto L2
	} else {
		goto L284
	}
L284:
	;
	v1768 = v910
	goto L1
L285:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v917 == int32(0) {
		v935 = v486
		goto L148
	} else {
		goto L286
	}
L286:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 0, 4)))
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 232, 4)))
	v922 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 392, 1))))
	if v922 != int32(1) {
		v935 = v486
		goto L148
	} else {
		goto L287
	}
L287:
	;
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	if v925 != 0 {
		goto L289
	} else {
		goto L290
	}
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(2)
	goto L30
L289:
	;
	F__Z16tc_release_tableP5TABLE(m, v925)
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L2
	} else {
		goto L292
	}
L290:
	;
	goto L291
L291:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v486)
	mBase = m.M
	v929 = m.ExcPending
	if v929 != 0 {
		goto L2
	} else {
		goto L293
	}
L292:
	;
	goto L288
L293:
	;
	goto L288
L294:
	;
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	if v319 != 0 {
		v1400 = v1311
		goto L394
	} else {
		goto L395
	}
L295:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	v1284 = F__ZN5TABLE21vers_switch_partitionEP3THDP10TABLE_LISTP18Open_table_context(m, v1283, l0, l1, l2)
	mBase = m.M
	v1285 = m.ExcPending
	if v1285 != 0 {
		goto L2
	} else {
		goto L391
	}
L296:
	;
	v1247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 4, 4)))
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1247)), 0, 4)))
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1248)), 4, 4)))
	m.T0[v1249].(func(*base.Module, int32))(m, v1247)
	mBase = m.M
	v1251 = m.ExcPending
	if v1251 != 0 {
		goto L2
	} else {
		goto L387
	}
L297:
	;
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 4, 4)))
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 0, 4)))
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 8, 4)))
	v956 = m.T0[v955].(func(*base.Module, int32) int32)(m, v953)
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L2
	} else {
		goto L300
	}
L298:
	;
	goto L299
L299:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412564, 0, 4)))
	v970 = F_my_malloc(m, int32(712), int32(16))
	mBase = m.M
	v971 = m.ExcPending
	if v971 != 0 {
		goto L2
	} else {
		goto L304
	}
L300:
	;
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	if v956 == int32(0) {
		goto L296
	} else {
		goto L301
	}
L301:
	;
	F__Z16tc_release_tableP5TABLE(m, v958)
	mBase = m.M
	v962 = m.ExcPending
	if v962 != 0 {
		goto L2
	} else {
		goto L302
	}
L302:
	;
	F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST(m, l2, int32(3), l1)
	mBase = m.M
	v965 = m.ExcPending
	if v965 != 0 {
		goto L2
	} else {
		goto L303
	}
L303:
	;
	goto L30
L304:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4))) = v970
	if v970 == int32(0) {
		v1719 = v935
		goto L40
	} else {
		goto L305
	}
L305:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10344, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1180, 4)))
	v980 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, l0, v935, v29, int32(33), int32(8), v977, v970, int32(0), v979)
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		goto L2
	} else {
		goto L306
	}
L306:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	if v980 != 0 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	F_my_free(m, v982)
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L2
	} else {
		goto L310
	}
L308:
	;
	goto L309
L309:
	;
	v998 = m.G0
	v1000 = v998 - int32(1344)
	m.G0 = v1000
	v1008 = F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb(m, l0, v935+int32(344), v935+int32(352), v982, int32(0))
	mBase = m.M
	v1009 = m.ExcPending
	if v1009 != 0 {
		goto L2
	} else {
		goto L319
	}
L310:
	;
	if v980 == int32(4) {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST(m, l2, int32(3), l1)
	mBase = m.M
	v989 = m.ExcPending
	if v989 != 0 {
		goto L2
	} else {
		goto L314
	}
L312:
	;
	goto L313
L313:
	;
	v990 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 726, 1))))
	if v990 != int32(1) {
		v1719 = v935
		goto L40
	} else {
		goto L315
	}
L314:
	;
	v1719 = v935
	goto L40
L315:
	;
	if v25&int32(65536) != 0 {
		goto L41
	} else {
		goto L316
	}
L316:
	;
	F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST(m, l2, int32(4), l1)
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L2
	} else {
		goto L317
	}
L317:
	;
	v1719 = v935
	goto L40
L318:
	;
	m.G0 = v1000 + int32(1344)
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	if v1124 != 0 {
		goto L356
	} else {
		goto L357
	}
L319:
	;
	if v1008 != 0 {
		v1124 = int32(1)
		goto L318
	} else {
		goto L320
	}
L320:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 4, 4)))
	v1011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 368, 1))))
	if v1011 != int32(1) {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1124 = int32(0)
	goto L318
L322:
	;
	v1014 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 368, 1))) = uint8(v1014)
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v1017 == int32(1) {
		goto L321
	} else {
		goto L323
	}
L323:
	;
	v1020 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 232, 4))) = v1020
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 236, 2))) = uint16(v1020)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 224, 8))) = int64(4741643894784)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 220, 4))) = v1000 + int32(238)
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 216, 4))) = v1030
	goto L324
L324:
	;
	v1036 = F__ZN6String6appendEPKcm(m, v1000+int32(216), int32(16769488), int32(15))
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L326
	} else {
		goto L327
	}
L325:
	;
	v1104 = F__ZN15Query_log_eventD2Ev(m, v1073)
	mBase = m.M
	v1105 = m.ExcPending
	if v1105 != 0 {
		goto L2
	} else {
		goto L346
	}
L326:
	;
	v1085 = int32(m.ExcTag)
	v1086 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1000
	v1089 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 236, 1))))
	if v1089 == int32(1) {
		goto L338
	} else {
		goto L339
	}
L327:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 344, 4)))
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935+int32(348))), 0, 4)))
	v1044 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v1000+int32(216), v1040, v1043)
	mBase = m.M
	v1045 = m.ExcPending
	if v1045 != 0 {
		goto L326
	} else {
		goto L328
	}
L328:
	;
	v1046 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 0, 1))) = uint8(v1046)
	v1051 = F__ZN6String6appendEPKcm(m, v1000+int32(216), v1000, int32(1))
	mBase = m.M
	v1052 = m.ExcPending
	if v1052 != 0 {
		goto L326
	} else {
		goto L329
	}
L329:
	;
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 352, 4)))
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935+int32(356))), 0, 4)))
	v1059 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v1000+int32(216), v1055, v1058)
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L326
	} else {
		goto L330
	}
L330:
	;
	v1065 = F__ZN6String6appendEPKcm(m, v1000+int32(216), int32(16769504), int32(59))
	mBase = m.M
	v1066 = m.ExcPending
	if v1066 != 0 {
		goto L326
	} else {
		goto L331
	}
L331:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 220, 4)))
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 224, 4)))
	v1069 = int32(0)
	v1070 = int32(1)
	v1073 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v1000, l0, v1067, v1068, v1069, v1070, v1070, v1069)
	mBase = m.M
	v1074 = m.ExcPending
	if v1074 != 0 {
		goto L326
	} else {
		goto L332
	}
L332:
	;
	goto L333
L333:
	;
	v1075 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v1073)
	mBase = m.M
	v1076 = m.ExcPending
	if v1076 != 0 {
		goto L335
	} else {
		goto L336
	}
L334:
	;
	goto L325
L335:
	;
	v1077 = int32(m.ExcTag)
	v1078 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1000
	v1081 = F__ZN15Query_log_eventD2Ev(m, v1073)
	mBase = m.M
	v1082 = m.ExcPending
	if v1082 != 0 {
		goto L326
	} else {
		goto L337
	}
L336:
	;
	goto L334
L337:
	;
	{
		m.ExcTag = uint32(v1077)
		m.ExcVals[0] = uint64(v1078)
		m.ExcPending = 1
	}
	goto L326
L338:
	;
	v1092 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 236, 1))) = uint8(v1092)
	goto L341
L339:
	;
	goto L340
L340:
	;
	{
		m.ExcTag = uint32(v1085)
		m.ExcVals[0] = uint64(v1086)
		m.ExcPending = 1
	}
	goto L2
L341:
	;
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 220, 4)))
	F_my_free(m, v1094)
	mBase = m.M
	v1096 = m.ExcPending
	if v1096 != 0 {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	goto L340
L343:
	;
	m.ExcPending = 0
	m.G0 = v1000
	F__ZSt9terminatev(m)
	mBase = m.M
	v1102 = m.ExcPending
	if v1102 != 0 {
		goto L2
	} else {
		goto L345
	}
L344:
	;
	goto L342
L345:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L346:
	;
	v1106 = int32(1)
	v1107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 236, 1))))
	if v1107 == v1106 {
		goto L347
	} else {
		goto L348
	}
L347:
	;
	v1110 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 236, 1))) = uint8(v1110)
	goto L350
L348:
	;
	goto L349
L349:
	;
	if v1075 != 0 {
		v1124 = v1106
		goto L318
	} else {
		goto L355
	}
L350:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 220, 4)))
	F_my_free(m, v1112)
	mBase = m.M
	v1114 = m.ExcPending
	if v1114 != 0 {
		goto L352
	} else {
		goto L353
	}
L351:
	;
	goto L349
L352:
	;
	m.ExcPending = 0
	m.G0 = v1000
	F__ZSt9terminatev(m)
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		goto L2
	} else {
		goto L354
	}
L353:
	;
	goto L351
L354:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L355:
	;
	goto L321
L356:
	;
	F__Z8closefrmP5TABLE(m, v1129)
	mBase = m.M
	v1131 = m.ExcPending
	if v1131 != 0 {
		goto L2
	} else {
		goto L359
	}
L357:
	;
	goto L358
L358:
	;
	v1135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	v1138 = base.AtomicLoad64_32u(m, int32(18768444), int32(0))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 4)))
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 232, 4)))
	v1141 = base.I64_rem_u_s(v1135, v1138)
	v1142 = base.I32_wrap_i64(v1141)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 500, 4))) = v1142
	v1145 = v1140 + int32(400)
	v1146 = F___pthread_mutex_lock(m, v1145)
	mBase = m.M
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 492, 4)))
	if v1147 != 0 {
		goto L361
	} else {
		goto L362
	}
L359:
	;
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	F_my_free(m, v1132)
	mBase = m.M
	v1134 = m.ExcPending
	if v1134 != 0 {
		goto L2
	} else {
		goto L360
	}
L360:
	;
	v1719 = v935
	goto L40
L361:
	;
	goto L364
L362:
	;
	goto L363
L363:
	;
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 16, 4))) = v1193
	v1196 = v1140 + int32(500)
	if v1193 != 0 {
		goto L368
	} else {
		goto L369
	}
L364:
	;
	v1171 = F___pthread_cond_timedwait(m, v1140+int32(428), v1145, int32(0))
	mBase = m.M
	goto L366
L365:
	;
	goto L363
L366:
	;
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 492, 4)))
	if v1172 != 0 {
		goto L364
	} else {
		goto L367
	}
L367:
	;
	goto L365
L368:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 20, 4))) = v1129 + int32(16)
	goto L370
L369:
	;
	goto L370
L370:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 0, 4))) = v1129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 20, 4))) = v1196
	v1202 = F___pthread_mutex_unlock(m, v1145)
	mBase = m.M
	v1204 = v1142 << (uint(int32(6)) % 32)
	v1205 = int32(27749732)
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
	v1208 = F___pthread_mutex_lock(m, v1204+v1206)
	mBase = m.M
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
	v1211 = v1210 + v1204
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 36, 4)))
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749724, 0, 4)))
	if v1212 == v1214 {
		goto L372
	} else {
		goto L373
	}
L371:
	;
	goto L295
L372:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 32, 4)))
	if v1216 != 0 {
		goto L376
	} else {
		goto L377
	}
L373:
	;
	goto L374
L374:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 36, 4))) = v1212 + int32(1)
	v1243 = F___pthread_mutex_unlock(m, v1211)
	mBase = m.M
	goto L371
L375:
	;
	v1236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3848, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3848, 8))) = v1236 + int64(1)
	goto L371
L376:
	;
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 28, 4)))
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 24, 4)))
	if v1218 != 0 {
		goto L380
	} else {
		goto L381
	}
L377:
	;
	goto L378
L378:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 36, 4))) = v1212 + int32(1)
	v1233 = F___pthread_mutex_unlock(m, v1211)
	mBase = m.M
	goto L375
L379:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 0, 4))) = v1218
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 12, 4)))
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 8, 4)))
	if v1223 != 0 {
		goto L383
	} else {
		goto L384
	}
L380:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 28, 4))) = v1217
	goto L379
L381:
	;
	goto L382
L382:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 28, 4))) = v1217
	goto L379
L383:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 12, 4))) = v1222
	goto L385
L384:
	;
	goto L385
L385:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 4))) = v1223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 32, 4))) = l0
	v1227 = F___pthread_mutex_unlock(m, v1211)
	mBase = m.M
	F__ZL15tc_remove_tableP5TABLE(m, v1216)
	mBase = m.M
	v1229 = m.ExcPending
	if v1229 != 0 {
		goto L2
	} else {
		goto L386
	}
L386:
	;
	goto L375
L387:
	;
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 660, 4)))
	if v1253 == int32(0) {
		goto L295
	} else {
		goto L388
	}
L388:
	;
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 4, 4)))
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1180, 4)))
	v1258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 4)))
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 336, 4)))
	v1260 = m.T0[v1259].(func(*base.Module, int32, int32) int32)(m, v1256, v1257)
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		goto L2
	} else {
		goto L389
	}
L389:
	;
	if v1260 != 0 {
		v1294 = v1260
		goto L294
	} else {
		goto L390
	}
L390:
	;
	goto L295
L391:
	;
	if v1284 == int32(0) {
		v1294 = int32(0)
		goto L294
	} else {
		goto L392
	}
L392:
	;
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	F__Z16tc_release_tableP5TABLE(m, v1288)
	mBase = m.M
	v1290 = m.ExcPending
	if v1290 != 0 {
		goto L2
	} else {
		goto L393
	}
L393:
	;
	goto L30
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1400)), 552, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1400)), 664, 4))) = v436
	F__ZN5TABLE4initEP3THDP10TABLE_LIST(m, v1400, l0, l1)
	mBase = m.M
	v1412 = m.ExcPending
	if v1412 != 0 {
		goto L2
	} else {
		goto L425
	}
L395:
	;
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 0, 4)))
	v1313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 0, 4)))
	if int32(6) < v1313 {
		v1400 = v1311
		goto L394
	} else {
		goto L396
	}
L396:
	;
	switch v1313 - int32(2) {
	case 0, 4:
		goto L398
	default:
		v1323 = int32(9)
		goto L397
	}
L397:
	;
	if v25&int32(5633)|(v90^int32(1)) != 0 {
		v1400 = v1311
		goto L394
	} else {
		goto L402
	}
L398:
	;
	v1321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 724, 1))))
	if v1321 != 0 {
		goto L399
	} else {
		goto L400
	}
L399:
	;
	v1322 = int32(8)
	goto L401
L400:
	;
	v1322 = int32(7)
	goto L401
L401:
	;
	v1323 = v1322
	goto L397
L402:
	;
	v1330 = int32(1) << (uint(v1323) % 32)
	v1331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 30, 2))))
	if v1330&v1331 != 0 {
		v1400 = v1311
		goto L394
	} else {
		goto L403
	}
L403:
	;
	v1333 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 4))) = v1333
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4))) = int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 108, 1))) = uint8(v1333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = int32(16769188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 100, 4))) = v1333
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10352, 4)))
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9940, 4)))
	v1351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	v1354 = base.B2i32(v1344 != int32(5)) | base.B2i32(v1347 != v1333) | base.B2i32(v1351 != v1333)
	if v1354 != 0 {
		goto L404
	} else {
		goto L405
	}
L404:
	;
	F__ZN3THD21give_protection_errorEv(m, l0)
	mBase = m.M
	v1356 = m.ExcPending
	if v1356 != 0 {
		goto L2
	} else {
		goto L407
	}
L405:
	;
	goto L406
L406:
	;
	if v1354 != 0 {
		goto L408
	} else {
		goto L409
	}
L407:
	;
	goto L406
L408:
	;
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	F__ZN5TABLE17vcol_cleanup_exprEP3THD(m, v1357)
	mBase = m.M
	v1359 = m.ExcPending
	if v1359 != 0 {
		goto L2
	} else {
		goto L411
	}
L409:
	;
	goto L410
L410:
	;
	v1365 = int32(0)
	v1366 = int32(8951523)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v23+int32(112), v1365, v1366, v1366, v1323, v1365, int32(8704879), int32(2417))
	mBase = m.M
	v1372 = m.ExcPending
	if v1372 != 0 {
		goto L2
	} else {
		goto L413
	}
L411:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	F__Z16tc_release_tableP5TABLE(m, v1360)
	mBase = m.M
	v1362 = m.ExcPending
	if v1362 != 0 {
		goto L2
	} else {
		goto L412
	}
L412:
	;
	goto L30
L413:
	;
	v1374 = v23 + int32(96)
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v1376 != 0 {
		goto L415
	} else {
		goto L416
	}
L414:
	;
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v1385 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l0+int32(296), v23+int32(112), base.F64_convert_i32_u(v1383))
	mBase = m.M
	v1386 = m.ExcPending
	if v1386 != 0 {
		goto L2
	} else {
		goto L418
	}
L415:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 4, 4))) = v1376
	goto L417
L416:
	;
	goto L417
L417:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1374
	goto L414
L418:
	;
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1387)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1388
	goto L419
L419:
	;
	if v1385 != 0 {
		goto L420
	} else {
		goto L421
	}
L420:
	;
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	F__ZN5TABLE17vcol_cleanup_exprEP3THD(m, v1390)
	mBase = m.M
	v1392 = m.ExcPending
	if v1392 != 0 {
		goto L2
	} else {
		goto L423
	}
L421:
	;
	goto L422
L422:
	;
	v1396 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 30, 2))))
	v1397 = v1396 | v1330
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 30, 2))) = uint16(v1397)
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	v1400 = v1399
	goto L394
L423:
	;
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	F__Z16tc_release_tableP5TABLE(m, v1393)
	mBase = m.M
	v1395 = m.ExcPending
	if v1395 != 0 {
		goto L2
	} else {
		goto L424
	}
L424:
	;
	goto L30
L425:
	;
	v1413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 8, 4))) = v1414
	v1417 = l0 + int32(5216)
	v1418 = F___pthread_mutex_lock(m, v1417)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v1413
	v1420 = F___pthread_mutex_unlock(m, v1417)
	mBase = m.M
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	v1425 = v1294
	v1426 = v1421
	v1427 = base.B2i32(v952 == int32(0))
	goto L42
L426:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1445)), 148, 4))) = v1426
	goto L428
L427:
	;
	goto L428
L428:
	;
	if v1427 == int32(0) {
		goto L429
	} else {
		goto L430
	}
L429:
	;
	v1449 = int32(0)
	v1450 = m.G0
	v1452 = v1450 + int32(-64)
	m.G0 = v1452
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 144, 4)))
	v1455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 180, 4)))
	if v1455 != 0 {
		v1637 = v1449
		goto L432
	} else {
		goto L433
	}
L430:
	;
	v1655 = v1426
	goto L431
L431:
	;
	v1671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 660, 4)))
	if v1671 != 0 {
		goto L476
	} else {
		goto L477
	}
L432:
	;
	m.G0 = v1452 - int32(-64)
	if v1637 != 0 {
		goto L30
	} else {
		goto L474
	}
L433:
	;
	v1456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 244, 4)))
	if v1456 != 0 {
		v1637 = v1449
		goto L432
	} else {
		goto L434
	}
L434:
	;
	v1457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 224, 4)))
	if v1457 != 0 {
		v1637 = v1449
		goto L432
	} else {
		goto L435
	}
L435:
	;
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 148, 4)))
	if v1458 == int32(0) {
		v1637 = v1449
		goto L432
	} else {
		goto L436
	}
L436:
	;
	v1461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 64, 4)))
	if v1461 != 0 {
		v1637 = v1449
		goto L432
	} else {
		goto L437
	}
L437:
	;
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 536, 4)))
	if v1462 == int32(18584248) {
		v1637 = v1449
		goto L432
	} else {
		goto L438
	}
L438:
	;
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 12, 4)))
	if v1466 != int32(3) {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1462)), 4, 4)))
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 12, 4)))
	v1471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 68, 1))))
	if v1471&int32(4) != 0 {
		v1637 = v1449
		goto L432
	} else {
		goto L442
	}
L440:
	;
	goto L441
L441:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 8, 4))) = v1426
	v1475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 440, 8)))
	v1476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 32, 4))) = v1465
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 4, 4))) = l0
	v1481 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 0, 1))) = uint8(v1481)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 12, 4))) = int32(16780264)
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 48, 4))) = v1485
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 56, 8))) = v1476
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 40, 8))) = v1475
	v1490 = v1450 + int32(-52)
	v1491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 144, 4)))
	v1492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 308, 4)))
	if v1492 != 0 {
		goto L443
	} else {
		goto L444
	}
L442:
	;
	goto L441
L443:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4))) = v1492
	goto L445
L444:
	;
	goto L445
L445:
	;
	goto L447
L446:
	;
	v1637 = base.B2i32(v1541 != int32(0))
	goto L432
L447:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 656, 4)))
	v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 8, 4))) = v1495
	v1497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 4, 4))) = v1497
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 12, 4))) = v1499
	v1501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1501
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v1503
	v1505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1505
	goto L450
L448:
	;
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 4, 4)))
	v1619 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1618)), 1880, 8))) = v1619
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1618)), 9964, 4))) = v1621
	goto L446
L449:
	;
	v1576 = int32(m.ExcTag)
	v1577 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1452
	v1580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 0, 1))))
	if v1580 == int32(1) {
		goto L467
	} else {
		goto L468
	}
L450:
	;
	v1509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 4, 4)))
	if v1509 != 0 {
		goto L451
	} else {
		goto L452
	}
L451:
	;
	v1513 = v1509 + int32(12)
	goto L453
L452:
	;
	v1513 = int32(0)
	goto L453
L453:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1509)), 9964, 4))) = v1513
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1515)), 440, 8))) = int64(1)
	v1518 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 0, 1))) = uint8(v1518)
	v1524 = v1426 + int32(536)
	goto L454
L454:
	;
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1524)), 0, 4)))
	v1541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 4, 4)))
	if v1541 != 0 {
		goto L456
	} else {
		goto L457
	}
L455:
	;
	v1551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 0, 1))))
	if v1551 != int32(1) {
		goto L446
	} else {
		goto L462
	}
L456:
	;
	v1542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 24, 1))))
	if v1542&int32(4) == int32(0) {
		v1524 = v1540
		goto L454
	} else {
		goto L459
	}
L457:
	;
	goto L458
L458:
	;
	goto L455
L459:
	;
	v1547 = F__ZN19Virtual_column_info8fix_exprEP3THD(m, v1541, l0)
	mBase = m.M
	v1548 = m.ExcPending
	if v1548 != 0 {
		goto L449
	} else {
		goto L460
	}
L460:
	;
	if v1547 == int32(0) {
		v1524 = v1540
		goto L454
	} else {
		goto L461
	}
L461:
	;
	goto L458
L462:
	;
	v1554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 8, 4)))
	v1555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1554)), 440, 8))) = v1555
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 4, 4)))
	v1558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557)), 7160, 4))) = v1558
	goto L463
L463:
	;
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1554)), 656, 4)))
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 8, 4))) = v1561
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 4, 4))) = v1563
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 12, 4))) = v1565
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557)), 20, 4))) = v1567
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557)), 16, 4))) = v1569
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557)), 24, 4))) = v1571
	goto L466
L464:
	;
	goto L448
L466:
	;
	goto L464
L467:
	;
	v1584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 8, 4)))
	v1585 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584)), 440, 8))) = v1585
	v1587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 4, 4)))
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1587)), 7160, 4))) = v1588
	goto L470
L468:
	;
	goto L469
L469:
	;
	{
		m.ExcTag = uint32(v1576)
		m.ExcVals[0] = uint64(v1577)
		m.ExcPending = 1
	}
	goto L2
L470:
	;
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 4, 4)))
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 8, 4)))
	v1592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1591)), 656, 4)))
	v1594 = v1450 + int32(-52)
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 8, 4))) = v1595
	v1597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 4))) = v1597
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 12, 4))) = v1599
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 20, 4))) = v1601
	v1603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 16, 4))) = v1603
	v1605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 24, 4))) = v1605
	goto L473
L471:
	;
	v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 4, 4)))
	v1611 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1610)), 1880, 8))) = v1611
	v1613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 4, 4)))
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1613)), 9964, 4))) = v1614
	goto L469
L473:
	;
	goto L471
L474:
	;
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 540, 4)))
	v1655 = v1650
	goto L431
L475:
	;
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 0, 4)))
	v1689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 665, 1))))
	if v1689 != int32(1) {
		goto L483
	} else {
		goto L484
	}
L476:
	;
	if v1425 == int32(0) {
		goto L475
	} else {
		goto L479
	}
L477:
	;
	goto L478
L478:
	;
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1180, 4)))
	if v1680 == int32(0) {
		goto L475
	} else {
		goto L481
	}
L479:
	;
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 4, 4)))
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1674)), 0, 4)))
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676)), 40, 4)))
	m.T0[v1677].(func(*base.Module, int32, int32, int32))(m, v1674, v1425, int32(0))
	mBase = m.M
	v1679 = m.ExcPending
	if v1679 != 0 {
		goto L2
	} else {
		goto L480
	}
L480:
	;
	goto L30
L481:
	;
	v1684 = int32(0)
	F_my_error(m, int32(1747), v1684, v1684)
	mBase = m.M
	v1687 = m.ExcPending
	if v1687 != 0 {
		goto L2
	} else {
		goto L482
	}
L482:
	;
	goto L30
L483:
	;
	v1705 = int32(0)
	v1706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 648, 4)))
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 644, 4)))
	if v1706 == v1707 {
		v1768 = v1705
		goto L1
	} else {
		goto L487
	}
L484:
	;
	v1692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 548, 4)))
	if v1692 == int32(2) {
		goto L483
	} else {
		goto L485
	}
L485:
	;
	v1695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v1696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))) = v1696
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v1695
	F_my_error(m, int32(4089), int32(0), v23+int32(48))
	mBase = m.M
	v1704 = m.ExcPending
	if v1704 != 0 {
		goto L2
	} else {
		goto L486
	}
L486:
	;
	goto L30
L487:
	;
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4)))
	if v1709 != int32(8) {
		v1768 = v1705
		goto L1
	} else {
		goto L488
	}
L488:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4))) = int32(10)
	v1768 = v1705
	goto L1
L489:
	;
	goto L30
}
func F__Z10rbt_createmPFiPKvS0_E(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v7 = F___wrap_calloc(m, int32(1), int32(28))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = l0
		v14 = F___wrap_calloc(m, int32(1), int32(20))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v14
			v24 = F___wrap_calloc(m, v16, int32(20))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l1
				return v7
			}
		}
	}
}

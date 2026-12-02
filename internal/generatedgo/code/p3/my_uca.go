package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_hash_sort_nopad_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v82 int32
	_ = v82
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v17
	v21 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v9+int32(8), v9)
	mBase = m.M
	if int32(0) < v21 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = v21
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v9 + int32(32)
	return
L4:
	;
	v31 = int32(base.Ui32(v26) >> (uint(int32(8)) % 32))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v32 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L3
L6:
	;
	v82 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v9+int32(8), v9)
	mBase = m.M
	if int32(0) < v82 {
		v26 = v82
		goto L4
	} else {
		goto L15
	}
L7:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v61 + int32(3)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v61+v65&int32(63))*(v26&int32(255)) + v65<<(uint(int32(8))%32) ^ v65
	goto L6
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35 + int32(3)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v35+v39&int32(63))*v31 + v39<<(uint(int32(8))%32) ^ v39
	goto L7
L9:
	;
	goto L10
L10:
	;
	m.T0[v32].(func(*base.Module, int32, int32))(m, l0, v31)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v51 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	m.T0[v51].(func(*base.Module, int32, int32))(m, l0, v26&int32(255))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L6
L15:
	;
	goto L5
}
func F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v202 int32
	_ = v202
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v331 int32
	_ = v331
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
	if l3 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v18 + int32(16)
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v61
	goto L1
L3:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v75 = int32(0)
	v76 = v65
	goto L15
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20 + int32(2)
	v61 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
	if v61 != int64(0) {
		goto L2
	} else {
		goto L13
	}
L5:
	;
	if v21&int32(65535) != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	if v21&int32(65535) == int32(0) {
		goto L3
	} else {
		goto L12
	}
L8:
	;
	v26 = int32(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 14, 1))))
	if v28&int32(2) == v26 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(8))), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(4))), 0, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v41<<(uint(int32(6))%32))), 0, 2))))
	v46 = v45
	goto L11
L10:
	;
	v46 = v26
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v46
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v50 + int32(1)
	goto L1
L12:
	;
	goto L4
L13:
	;
	goto L3
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v563) | base.I64_extend_i32_u(v564)<<(uint(int64(32))%64)
	if v563 < int32(0) {
		goto L138
	} else {
		goto L139
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(0)
	if base.Ui32(v76) < base.Ui32(v66) {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 84, 4)))
	v556 = v76 + v555
	if base.Ui32(v66) < base.Ui32(v556) {
		goto L135
	} else {
		goto L136
	}
L17:
	;
	goto L16
L18:
	;
	v75 = v75 + int32(1)
	v76 = v548
	goto L15
L19:
	;
	v370 = v369 + v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v370
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	if base.Ui32(v374) < base.Ui32(v372) {
		goto L94
	} else {
		goto L95
	}
L20:
	;
	v243 = int32(0)
	if base.Ui32(v66) <= base.Ui32(v76) {
		goto L61
	} else {
		goto L62
	}
L21:
	;
	v86 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v86 < int32(0) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v114 = int32(0)
	if base.Ui32(v66) <= base.Ui32(v76) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v86
	v90 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v90
	v92 = int32(1)
	v93 = v76 + v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v103 = v97 + v99*v86<<(uint(v92)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v103 + int32(2)
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
	if v107 == v90 {
		v548 = v93
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v563 = v107
	v564 = v75 + int32(1)
	goto L14
L26:
	;
	if int32(0) < v237 {
		v369 = v237
		goto L19
	} else {
		goto L59
	}
L27:
	;
	v237 = int32(-101)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v122 = v120 & int32(255)
	if int32(0) <= v120 {
		v222 = v122
		v224 = int32(1)
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v237 = v229
	goto L26
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(12))), 0, 4))) = v222
	v229 = v224
	goto L30
L32:
	;
	if base.Ui32(v120) < base.Ui32(int32(-62)) {
		v229 = v114
		goto L30
	} else {
		goto L33
	}
L33:
	;
	if base.Ui32(v120) <= base.Ui32(int32(-33)) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if base.Ui32(v66) < base.Ui32(v76+int32(2)) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(v120) <= base.Ui32(int32(-17)) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v237 = int32(-102)
	goto L26
L38:
	;
	goto L39
L39:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))))
	v138 = (v134 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v138) {
		v229 = v114
		goto L30
	} else {
		goto L40
	}
L40:
	;
	v222 = v122<<(uint(int32(6))%32)&int32(1984) | v138
	v224 = int32(2)
	goto L31
L41:
	;
	if base.Ui32(v66) < base.Ui32(v76+int32(3)) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v120) {
		v229 = v114
		goto L30
	} else {
		goto L50
	}
L44:
	;
	v237 = int32(-103)
	goto L26
L45:
	;
	goto L46
L46:
	;
	v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))))
	if int32(-65) < v153 {
		v229 = v114
		goto L30
	} else {
		goto L47
	}
L47:
	;
	v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 1))))
	if int32(-65) < v156 {
		v229 = v114
		goto L30
	} else {
		goto L48
	}
L48:
	;
	if base.B2i32(v120 == int32(-32))&base.B2i32(base.Ui32(v153) < base.Ui32(int32(-96))) != 0 {
		v229 = v114
		goto L30
	} else {
		goto L49
	}
L49:
	;
	v164 = int32(63)
	v222 = v156&v164 | (v122<<(uint(int32(12))%32)&int32(61440) | v153&v164<<(uint(int32(6))%32))
	v224 = int32(3)
	goto L31
L50:
	;
	if base.Ui32(v66) < base.Ui32(v76+int32(4)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v237 = int32(-104)
	goto L26
L52:
	;
	goto L53
L53:
	;
	v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))))
	if int32(-65) < v183 {
		v229 = v114
		goto L30
	} else {
		goto L54
	}
L54:
	;
	v186 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 1))))
	if int32(-65) < v186 {
		v229 = v114
		goto L30
	} else {
		goto L55
	}
L55:
	;
	v189 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3, 1))))
	if int32(-65) < v189 {
		v229 = v114
		goto L30
	} else {
		goto L56
	}
L56:
	;
	if base.B2i32(v120 == int32(-16))&base.B2i32(base.Ui32(v183) < base.Ui32(int32(-112))) != 0 {
		v229 = v114
		goto L30
	} else {
		goto L57
	}
L57:
	;
	if base.B2i32(v120 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v183)) != 0 {
		v229 = v114
		goto L30
	} else {
		goto L58
	}
L58:
	;
	v202 = int32(63)
	v222 = v189&v202 | (v122<<(uint(int32(18))%32)&int32(1835008) | v183&v202<<(uint(int32(12))%32) | v186&v202<<(uint(int32(6))%32))
	v224 = int32(4)
	goto L31
L59:
	;
	v563 = int32(-1)
	v564 = v75
	goto L14
L60:
	;
	if v366 <= int32(0) {
		goto L17
	} else {
		goto L93
	}
L61:
	;
	v366 = int32(-101)
	goto L60
L62:
	;
	goto L63
L63:
	;
	v249 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v251 = v249 & int32(255)
	if int32(0) <= v249 {
		v351 = v251
		v353 = int32(1)
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v366 = v358
	goto L60
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(12))), 0, 4))) = v351
	v358 = v353
	goto L64
L66:
	;
	if base.Ui32(v249) < base.Ui32(int32(-62)) {
		v358 = v243
		goto L64
	} else {
		goto L67
	}
L67:
	;
	if base.Ui32(v249) <= base.Ui32(int32(-33)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	if base.Ui32(v66) < base.Ui32(v76+int32(2)) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v249) <= base.Ui32(int32(-17)) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	v366 = int32(-102)
	goto L60
L72:
	;
	goto L73
L73:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))))
	v267 = (v263 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v267) {
		v358 = v243
		goto L64
	} else {
		goto L74
	}
L74:
	;
	v351 = v251<<(uint(int32(6))%32)&int32(1984) | v267
	v353 = int32(2)
	goto L65
L75:
	;
	if base.Ui32(v66) < base.Ui32(v76+int32(3)) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v249) {
		v358 = v243
		goto L64
	} else {
		goto L84
	}
L78:
	;
	v366 = int32(-103)
	goto L60
L79:
	;
	goto L80
L80:
	;
	v282 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))))
	if int32(-65) < v282 {
		v358 = v243
		goto L64
	} else {
		goto L81
	}
L81:
	;
	v285 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 1))))
	if int32(-65) < v285 {
		v358 = v243
		goto L64
	} else {
		goto L82
	}
L82:
	;
	if base.B2i32(v249 == int32(-32))&base.B2i32(base.Ui32(v282) < base.Ui32(int32(-96))) != 0 {
		v358 = v243
		goto L64
	} else {
		goto L83
	}
L83:
	;
	v293 = int32(63)
	v351 = v285&v293 | (v251<<(uint(int32(12))%32)&int32(61440) | v282&v293<<(uint(int32(6))%32))
	v353 = int32(3)
	goto L65
L84:
	;
	if base.Ui32(v66) < base.Ui32(v76+int32(4)) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v366 = int32(-104)
	goto L60
L86:
	;
	goto L87
L87:
	;
	v312 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))))
	if int32(-65) < v312 {
		v358 = v243
		goto L64
	} else {
		goto L88
	}
L88:
	;
	v315 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 1))))
	if int32(-65) < v315 {
		v358 = v243
		goto L64
	} else {
		goto L89
	}
L89:
	;
	v318 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3, 1))))
	if int32(-65) < v318 {
		v358 = v243
		goto L64
	} else {
		goto L90
	}
L90:
	;
	if base.B2i32(v249 == int32(-16))&base.B2i32(base.Ui32(v312) < base.Ui32(int32(-112))) != 0 {
		v358 = v243
		goto L64
	} else {
		goto L91
	}
L91:
	;
	if base.B2i32(v249 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v312)) != 0 {
		v358 = v243
		goto L64
	} else {
		goto L92
	}
L92:
	;
	v331 = int32(63)
	v351 = v318&v331 | (v251<<(uint(int32(18))%32)&int32(1835008) | v312&v331<<(uint(int32(12))%32) | v315&v331<<(uint(int32(6))%32))
	v353 = int32(4)
	goto L65
L93:
	;
	v369 = v366
	goto L19
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v563 = int32(65533)
	v564 = v75 + int32(1)
	goto L14
L95:
	;
	goto L96
L96:
	;
	v382 = v372 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v382
	v385 = int32(base.Ui32(v372) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v385
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+v385<<(uint(int32(2))%32))), 0, 4)))
	if v392 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 24, 4)))
	switch v399 {
	case 0:
		goto L106
	case 1:
		goto L105
	case 2:
		goto L104
	default:
		goto L103
	}
L98:
	;
	goto L99
L99:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 4, 4)))
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532+v385)), 0, 1))))
	v538 = v392 + v382*v534<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v538 + int32(2)
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 2))))
	if v542 == int32(0) {
		v548 = v370
		goto L18
	} else {
		goto L134
	}
L100:
	;
	v563 = v531
	v564 = v75 + int32(1)
	goto L14
L101:
	;
	v519 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v519)
	v522 = v517 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v522)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l1 + int32(12)
	v531 = v518 & int32(65535)
	goto L100
L102:
	;
	v517 = v404
	v518 = int32(base.Ui32(v404)>>(uint(int32(15))%32)) | int32(64320)
	goto L101
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v531 = int32(0)
	goto L100
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v531 = int32(2)
	goto L100
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v531 = int32(32)
	goto L100
L106:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v404 = v400 + v401<<(uint(int32(8))%32)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+int32(56))), 0, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v413) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v501 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421<<(uint(int32(1))%32))), 13652008, 2))))
	v517 = v501
	v518 = int32(64321)
	goto L101
L108:
	;
	if base.Ui32(v404-int32(19968)) < base.Ui32(int32(20992)) {
		goto L102
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	if base.Ui32(v404-int32(19968)) < base.Ui32(int32(20902)) {
		goto L128
	} else {
		goto L129
	}
L111:
	;
	v421 = v404 - int32(64014)
	if base.B2i32(base.Ui32(v421) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v421)%32))&int32(1)) != 0 {
		goto L107
	} else {
		goto L112
	}
L112:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v404, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	if base.B2i32(v404&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v404-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L119
	} else {
		goto L120
	}
L114:
	;
	v517 = v404
	v518 = int32(base.Ui32(v404)>>(uint(int32(15))%32)) + int32(64384)
	goto L101
L115:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v404-int32(183970)) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v404-int32(191457)) {
		goto L114
	} else {
		goto L117
	}
L117:
	;
	if base.Ui32(v404-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L113
	} else {
		goto L118
	}
L118:
	;
	goto L114
L119:
	;
	v517 = v404 + int32(4096)
	v518 = int32(64256)
	goto L101
L120:
	;
	goto L121
L121:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v404-int32(111360)) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v517 = v404 + int32(20112)
	v518 = int32(64257)
	goto L101
L123:
	;
	goto L124
L124:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v404-int32(101632)) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v517 = v404 + int32(29952)
	v518 = int32(64258)
	goto L101
L126:
	;
	goto L127
L127:
	;
	v517 = v404
	v518 = int32(base.Ui32(v404)>>(uint(int32(15))%32)) + int32(64448)
	goto L101
L128:
	;
	v492 = int32(64320)
	goto L130
L129:
	;
	v492 = int32(64448)
	goto L130
L130:
	;
	if base.Ui32(v404-int32(13312)) < base.Ui32(int32(6582)) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v497 = int32(64384)
	goto L133
L132:
	;
	v497 = v492
	goto L133
L133:
	;
	v517 = v404
	v518 = int32(base.Ui32(v404)>>(uint(int32(15))%32)) + v497
	goto L101
L134:
	;
	v563 = v542
	v564 = v75 + int32(1)
	goto L14
L135:
	;
	v558 = v66
	goto L137
L136:
	;
	v558 = v556
	goto L137
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v558
	v563 = int32(65535)
	v564 = v75 + int32(1)
	goto L14
L138:
	;
	if l4&int32(1) != 0 {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	goto L140
L140:
	;
	if base.Ui32(v564) <= base.Ui32(l3) {
		goto L1
	} else {
		goto L148
	}
L141:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580+int32(8))), 0, 4)))
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580+int32(4))), 0, 4)))
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 1))))
	v592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584+v588<<(uint(int32(6))%32))), 0, 2))))
	v594 = v592
	goto L143
L142:
	;
	v594 = int32(0)
	goto L143
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v594
	v596 = int32(1)
	v597 = v564 + v596
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v597
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v599 + v596
	if base.Ui32(v597) <= base.Ui32(l3) {
		goto L1
	} else {
		goto L144
	}
L144:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 14, 1))))
	if v605&int32(2) != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L147
L146:
	;
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	goto L1
L148:
	;
	v612 = int32(0)
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 14, 1))))
	if v614&int32(2) == v612 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+int32(8))), 0, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+int32(4))), 0, 4)))
	v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 1))))
	v631 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+v627<<(uint(int32(6))%32))), 0, 2))))
	v632 = v631
	goto L151
L150:
	;
	v632 = v612
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v632
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v635 + int32(1)
	goto L1
}
func F_my_uca_strnncoll_multilevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v446 int32
	_ = v446
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v583 int32
	_ = v583
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v604 int32
	_ = v604
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v661 int32
	_ = v661
	v7 = int32(0)
	v15 = m.G0
	v17 = v15 + int32(-64)
	m.G0 = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if l5 == v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v22 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v25)
	goto L1
L4:
	;
	m.G0 = v17 - int32(-64)
	return v661
L5:
	;
	v39 = v19
	v40 = v7
	goto L8
L6:
	;
	goto L7
L7:
	;
	v661 = int32(0)
	goto L4
L8:
	;
	if v39&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v638 = int32(1)
	v641 = int32(base.Ui32(v39) >> (uint(v638) % 32))
	if v641 != 0 {
		v39 = v641
		v40 = v40 + v638
		goto L8
	} else {
		goto L147
	}
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = l1
	v50 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = l0
	v59 = v47 + v40*int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v59
	goto L12
L12:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	if v76 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if l5 != 0 {
		goto L142
	} else {
		goto L143
	}
L14:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 2))))
	if v345 != 0 {
		goto L79
	} else {
		goto L80
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v75 + int32(2)
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	if v80 != 0 {
		v339 = v80
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
	if base.Ui32(v83+int32(2)) <= base.Ui32(v82) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L17
L19:
	;
	v89 = v83
	goto L22
L20:
	;
	v310 = v83
	v315 = v82
	goto L21
L21:
	;
	if base.Ui32(v315) <= base.Ui32(v310) {
		v339 = int32(-1)
		goto L14
	} else {
		goto L74
	}
L22:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1, 1))))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v89 + int32(2)
	v108 = v101 | v102<<(uint(int32(8))%32)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if base.Ui32(v109) < base.Ui32(v108) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v310 = v304
	v315 = v303
	goto L21
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = int32(13651984)
	v339 = int32(65533)
	goto L14
L25:
	;
	goto L26
L26:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	if v114 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
	if base.Ui32(v304+int32(2)) <= base.Ui32(v303) {
		v89 = v304
		goto L22
	} else {
		goto L73
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = v102
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v102<<(uint(int32(2))%32))), 0, 4)))
	if v148 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L29:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v108&int32(4095))), 0, 1))))
	if v121&int32(129) == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v131 = F_my_uca_context_weight_find(m, v15+int32(-24), v15+int32(-56), v108, int32(6))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return int32(0)
L32:
	;
	if v131 == int32(0) {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v131 + int32(26)
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 2))))
	if v140 != 0 {
		v339 = v140
		goto L14
	} else {
		goto L34
	}
L34:
	;
	goto L27
L35:
	;
	v152 = v15 + int32(-24)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-56))), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 24, 4)))
	switch v157 {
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
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v102)), 0, 1))))
	v296 = v148 + v292*v101<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v296 + int32(2)
	v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))))
	if v300 != 0 {
		v339 = v300
		goto L14
	} else {
		goto L72
	}
L38:
	;
	v339 = v289
	goto L14
L39:
	;
	v277 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 14, 2))) = uint16(v277)
	v280 = v275 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 2))) = uint16(v280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v15 + int32(-12)
	v289 = v276 & int32(65535)
	goto L38
L40:
	;
	v275 = v162
	v276 = int32(base.Ui32(v162)>>(uint(int32(15))%32)) | int32(64320)
	goto L39
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(13651984)
	v289 = int32(0)
	goto L38
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(13651984)
	v289 = int32(2)
	goto L38
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(13651984)
	v289 = int32(32)
	goto L38
L44:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 20, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4)))
	v162 = v158 + v159<<(uint(int32(8))%32)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-52))), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(56))), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v171) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179<<(uint(int32(1))%32))), 13652008, 2))))
	v275 = v259
	v276 = int32(64321)
	goto L39
L46:
	;
	if base.Ui32(v162-int32(19968)) < base.Ui32(int32(20992)) {
		goto L40
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if base.Ui32(v162-int32(19968)) < base.Ui32(int32(20902)) {
		goto L66
	} else {
		goto L67
	}
L49:
	;
	v179 = v162 - int32(64014)
	if base.B2i32(base.Ui32(v179) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v179)%32))&int32(1)) != 0 {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v162, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if base.B2i32(v162&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v162-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	v275 = v162
	v276 = int32(base.Ui32(v162)>>(uint(int32(15))%32)) + int32(64384)
	goto L39
L53:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v162-int32(183970)) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v162-int32(191457)) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	if base.Ui32(v162-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	goto L52
L57:
	;
	v275 = v162 + int32(4096)
	v276 = int32(64256)
	goto L39
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v162-int32(111360)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v275 = v162 + int32(20112)
	v276 = int32(64257)
	goto L39
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v162-int32(101632)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v275 = v162 + int32(29952)
	v276 = int32(64258)
	goto L39
L64:
	;
	goto L65
L65:
	;
	v275 = v162
	v276 = int32(base.Ui32(v162)>>(uint(int32(15))%32)) + int32(64448)
	goto L39
L66:
	;
	v250 = int32(64320)
	goto L68
L67:
	;
	v250 = int32(64448)
	goto L68
L68:
	;
	if base.Ui32(v162-int32(13312)) < base.Ui32(int32(6582)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v255 = int32(64384)
	goto L71
L70:
	;
	v255 = v250
	goto L71
L71:
	;
	v275 = v162
	v276 = int32(base.Ui32(v162)>>(uint(int32(15))%32)) + v255
	goto L39
L72:
	;
	goto L27
L73:
	;
	goto L23
L74:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v325 = v310 + v324
	if base.Ui32(v315) < base.Ui32(v325) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v327 = v315
	goto L77
L76:
	;
	v327 = v325
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = v327
	v339 = int32(65535)
	goto L14
L78:
	;
	if base.B2i32(v604 == v339)&base.B2i32(int32(0) < v339) != 0 {
		goto L12
	} else {
		goto L141
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v344 + int32(2)
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 2))))
	if v349 != 0 {
		v604 = v349
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if base.Ui32(v352+int32(2)) <= base.Ui32(v351) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L81
L83:
	;
	v358 = v352
	goto L86
L84:
	;
	v577 = v352
	v583 = v351
	goto L85
L85:
	;
	if base.Ui32(v583) <= base.Ui32(v577) {
		v604 = int32(-1)
		goto L78
	} else {
		goto L137
	}
L86:
	;
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 1, 1))))
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v358 + int32(2)
	v377 = v370 | v371<<(uint(int32(8))%32)
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if base.Ui32(v378) < base.Ui32(v377) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v577 = v571
	v583 = v570
	goto L85
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(13651984)
	v604 = int32(65533)
	goto L78
L89:
	;
	goto L90
L90:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	if v383 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if base.Ui32(v571+int32(2)) <= base.Ui32(v570) {
		v358 = v571
		goto L86
	} else {
		goto L136
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v371
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411+v371<<(uint(int32(2))%32))), 0, 4)))
	if v415 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L93:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+v377&int32(4095))), 0, 1))))
	if v390&int32(129) == int32(0) {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v400 = F_my_uca_context_weight_find(m, v15+int32(-48), v15+int32(-56), v377, int32(6))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L31
	} else {
		goto L95
	}
L95:
	;
	if v400 == int32(0) {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v400 + int32(26)
	v407 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 24, 2))))
	if v407 != 0 {
		v604 = v407
		goto L78
	} else {
		goto L97
	}
L97:
	;
	goto L91
L98:
	;
	v419 = v15 + int32(-48)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-56))), 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 24, 4)))
	switch v424 {
	case 0:
		goto L107
	case 1:
		goto L106
	case 2:
		goto L105
	default:
		goto L104
	}
L99:
	;
	goto L100
L100:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v371)), 0, 1))))
	v563 = v415 + v559*v370<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v563 + int32(2)
	v567 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 2))))
	if v567 != 0 {
		v604 = v567
		goto L78
	} else {
		goto L135
	}
L101:
	;
	v604 = v556
	goto L78
L102:
	;
	v544 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 14, 2))) = uint16(v544)
	v547 = v542 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 12, 2))) = uint16(v547)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = v15 + int32(-36)
	v556 = v543 & int32(65535)
	goto L101
L103:
	;
	v542 = v429
	v543 = int32(base.Ui32(v429)>>(uint(int32(15))%32)) | int32(64320)
	goto L102
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = int32(13651984)
	v556 = int32(0)
	goto L101
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = int32(13651984)
	v556 = int32(2)
	goto L101
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = int32(13651984)
	v556 = int32(32)
	goto L101
L107:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 20, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 16, 4)))
	v429 = v425 + v426<<(uint(int32(8))%32)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-52))), 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+int32(56))), 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v438) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v526 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446<<(uint(int32(1))%32))), 13652008, 2))))
	v542 = v526
	v543 = int32(64321)
	goto L102
L109:
	;
	if base.Ui32(v429-int32(19968)) < base.Ui32(int32(20992)) {
		goto L103
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	if base.Ui32(v429-int32(19968)) < base.Ui32(int32(20902)) {
		goto L129
	} else {
		goto L130
	}
L112:
	;
	v446 = v429 - int32(64014)
	if base.B2i32(base.Ui32(v446) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v446)%32))&int32(1)) != 0 {
		goto L108
	} else {
		goto L113
	}
L113:
	;
	__sv2, __sv2__h = base.Simd_p_fx2(m, v429, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if base.B2i32(v429&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v429-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	v542 = v429
	v543 = int32(base.Ui32(v429)>>(uint(int32(15))%32)) + int32(64384)
	goto L102
L116:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v429-int32(183970)) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v429-int32(191457)) {
		goto L115
	} else {
		goto L118
	}
L118:
	;
	if base.Ui32(v429-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L114
	} else {
		goto L119
	}
L119:
	;
	goto L115
L120:
	;
	v542 = v429 + int32(4096)
	v543 = int32(64256)
	goto L102
L121:
	;
	goto L122
L122:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v429-int32(111360)) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v542 = v429 + int32(20112)
	v543 = int32(64257)
	goto L102
L124:
	;
	goto L125
L125:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v429-int32(101632)) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v542 = v429 + int32(29952)
	v543 = int32(64258)
	goto L102
L127:
	;
	goto L128
L128:
	;
	v542 = v429
	v543 = int32(base.Ui32(v429)>>(uint(int32(15))%32)) + int32(64448)
	goto L102
L129:
	;
	v517 = int32(64320)
	goto L131
L130:
	;
	v517 = int32(64448)
	goto L131
L131:
	;
	if base.Ui32(v429-int32(13312)) < base.Ui32(int32(6582)) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v522 = int32(64384)
	goto L134
L133:
	;
	v522 = v517
	goto L134
L134:
	;
	v542 = v429
	v543 = int32(base.Ui32(v429)>>(uint(int32(15))%32)) + v522
	goto L102
L135:
	;
	goto L91
L136:
	;
	goto L87
L137:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v592 = v577 + v591
	if base.Ui32(v583) < base.Ui32(v592) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v594 = v583
	goto L140
L139:
	;
	v594 = v592
	goto L140
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v594
	v604 = int32(65535)
	goto L78
L141:
	;
	goto L13
L142:
	;
	v618 = base.B2i32(v604 != v339) & base.B2i32(v604 < int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v618)
	if v618 == int32(1) {
		goto L10
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v623 = v339 - v604
	if v623 != 0 {
		v661 = v623
		goto L4
	} else {
		goto L146
	}
L145:
	;
	goto L144
L146:
	;
	goto L10
L147:
	;
	goto L9
}
func F_my_uca_strnncoll_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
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
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v178 int32
	_ = v178
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = l3 + l4
	v25 = v9 + int32(-24)
	v27 = v9 + int32(-48)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v41 = v39 - v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v44 = v42 - v43
	if base.Ui32(v41) < base.Ui32(v44) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v11 - int32(-64)
	return v243
L2:
	;
	if v196 != 0 {
		v243 = v196
		goto L1
	} else {
		goto L27
	}
L3:
	;
	v196 = v178
	goto L2
L4:
	;
	v46 = v41
	goto L6
L5:
	;
	v46 = v44
	goto L6
L6:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v46) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v50 = v28 + int32(655360)
	v54 = v43
	v56 = v46
	goto L10
L8:
	;
	v125 = v43
	v127 = v46
	goto L9
L9:
	;
	if v127 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L22
	}
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1, 1))))
	v70 = int32(2)
	v72 = v50 + v65<<(uint(int32(10))%32) + v69<<(uint(v70)%32)
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))))
	v75 = v73 << (uint(int32(16)) % 32)
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v70)), 0, 2))))
	v79 = v75 | v78
	if v79 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v125 = v116
	v127 = v119
	goto L9
L12:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
	v87 = int32(2)
	v89 = v50 + v82<<(uint(int32(10))%32) + v86<<(uint(v87)%32)
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))))
	v92 = v90 << (uint(int32(16)) % 32)
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v87)), 0, 2))))
	v96 = v92 | v95
	if v96 != v79 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v96 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v111 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v64 + v111
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v116 = v114 + v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v116
	v119 = v56 - v111
	if base.Ui32(int32(1)) < base.Ui32(v119) {
		v54 = v116
		v56 = v119
		goto L10
	} else {
		goto L21
	}
L16:
	;
	v101 = int32(0)
	if base.B2i32(v75 == v92)&base.B2i32(base.B2i32(v78 == v101) != base.B2i32(v95 == v101)) != 0 {
		v178 = v7
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v79) < base.Ui32(v96) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v110 = int32(-1)
	goto L20
L19:
	;
	v110 = int32(1)
	goto L20
L20:
	;
	v196 = v110
	goto L2
L21:
	;
	goto L11
L22:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v137-v138 != int32(1) {
		v178 = v7
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v142-v125 != int32(1) {
		v178 = v7
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v147 = v28 + int32(917504)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v148<<(uint(int32(1))%32))), 0, 2))))
	if v152 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v155<<(uint(int32(1))%32))), 0, 2))))
	if v159 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v162 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v138 + v162
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v165 + v162
	v178 = v152 - v159
	goto L3
L27:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	if base.Ui32(v198) <= base.Ui32(v197) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	if base.Ui32(v202) <= base.Ui32(v201) {
		v243 = int32(0)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l0
	goto L32
L31:
	;
	goto L30
L32:
	;
	v219 = F_my_uca_scanner_next_utf8mb3(m, v9+int32(-24), v9+int32(-56))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if l5 != 0 {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	goto L33
L35:
	;
	return int32(0)
L36:
	;
	v227 = F_my_uca_scanner_next_utf8mb3(m, v9+int32(-48), v9+int32(-56))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if v219 <= int32(0) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	if v219 == v227 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	v232 = int32(0)
	v236 = base.B2i32(v219 != v227) & base.B2i32(v227 < v232)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v236)
	if v236 != 0 {
		v243 = v232
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v243 = v219 - v227
	goto L1
L43:
	;
	goto L42
}
func F_my_uca_strnncollsp_multilevel_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v22 = F_my_uca_strnncollsp_onelevel_generic(m, l0, v20+v16, l1, l2, l3, l4)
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
func F_my_uca_strnncollsp_multilevel_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
	var v171 int32
	_ = v171
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v171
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
	v171 = int32(0)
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
	v21 = v20 + v16
	v23 = m.G0
	v25 = v23 + int32(-64)
	m.G0 = v25
	v27 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4))) = l3 + l4
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	v42 = F_my_uca_level_booster_simple_prefix_cmp(m, v23+int32(-24), v23+int32(-48), v41)
	mBase = m.M
	if v42 != 0 {
		v143 = v42
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v154 = int32(base.Ui32(v15) >> (uint(int32(1)) % 32))
	if v154 != 0 {
		v15 = v154
		v16 = v16 + int32(40)
		goto L5
	} else {
		goto L41
	}
L10:
	;
	if v143 != 0 {
		v171 = v143
		goto L1
	} else {
		goto L40
	}
L11:
	;
	m.G0 = v25 - int32(-64)
	goto L10
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4)))
	if base.Ui32(v44) <= base.Ui32(v43) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	if base.Ui32(v48) <= base.Ui32(v47) {
		v143 = int32(0)
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = l0
	goto L17
L16:
	;
	goto L15
L17:
	;
	v63 = v23 + int32(-56)
	v64 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v23+int32(-24), v63)
	mBase = m.M
	v69 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v23+int32(-48), v63)
	mBase = m.M
	if v64 <= int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v64 <= int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L18
L20:
	;
	if v64 == v69 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	if int32(0) <= v64 {
		goto L31
	} else {
		goto L32
	}
L23:
	;
	if int32(0) <= v69 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(8))), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4)))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v84<<(uint(int32(6))%32))), 0, 2))))
	v91 = v64
	goto L25
L25:
	;
	if v91 != v88 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v143 = v98
	goto L11
L27:
	;
	v143 = v91 - v88
	goto L11
L28:
	;
	goto L29
L29:
	;
	v98 = int32(0)
	v103 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v23+int32(-24), v23+int32(-56))
	mBase = m.M
	if v98 < v103 {
		v91 = v103
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	v143 = v64 - v69
	goto L11
L32:
	;
	if v69 <= int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(8))), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4)))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v117<<(uint(int32(6))%32))), 0, 2))))
	v126 = v69
	goto L34
L34:
	;
	if v121 != v126 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v143 = v131
	goto L11
L36:
	;
	v143 = v121 - v126
	goto L11
L37:
	;
	goto L38
L38:
	;
	v131 = int32(0)
	v136 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v23+int32(-48), v23+int32(-56))
	mBase = m.M
	if v131 < v136 {
		v126 = v136
		goto L34
	} else {
		goto L39
	}
L39:
	;
	goto L35
L40:
	;
	goto L9
L41:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m, v38, v12+int32(56), v42, v28, l6, v44)
	mBase = m.M
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m, v38, v12+int32(32), v42, v32, l6, v44)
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
func F_my_uca_strnncollsp_nchars_onelevel_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m, v38, v12+int32(56), v42, v28, l7, v44)
	mBase = m.M
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m, v38, v12+int32(32), v42, v32, l7, v44)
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
func F_my_uca_strnncollsp_nchars_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v9 = F_my_uca_strnncollsp_nchars_onelevel_utf8mb4(m, l0, v8, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_my_uca_strnncollsp_nopad_multilevel_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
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
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v387 int32
	_ = v387
	var v398 int32
	_ = v398
	var v417 int32
	_ = v417
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = l1
	v18 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v18
	v26 = v10 + int32(-24)
	v28 = v10 + int32(-48)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v42 = v40 - v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v45 = v43 - v44
	if base.Ui32(v42) < base.Ui32(v45) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v12 - int32(-64)
	return v417
L2:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v251 = int32(base.Ui32(v249) >> (uint(int32(1)) % 32))
	if v251 != 0 {
		goto L41
	} else {
		goto L42
	}
L3:
	;
	if v197 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L4:
	;
	v197 = v179
	goto L3
L5:
	;
	v47 = v42
	goto L7
L6:
	;
	v47 = v45
	goto L7
L7:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v47) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v51 = v29 + int32(655360)
	v55 = v44
	v57 = v47
	goto L11
L9:
	;
	v126 = v44
	v128 = v47
	goto L10
L10:
	;
	if v128 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L23
	}
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
	v71 = int32(2)
	v73 = v51 + v66<<(uint(int32(10))%32) + v70<<(uint(v71)%32)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 2))))
	v76 = v74 << (uint(int32(16)) % 32)
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v71)), 0, 2))))
	v80 = v76 | v79
	if v80 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L13
	}
L12:
	;
	v126 = v117
	v128 = v120
	goto L10
L13:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))))
	v88 = int32(2)
	v90 = v51 + v83<<(uint(int32(10))%32) + v87<<(uint(v88)%32)
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	v93 = v91 << (uint(int32(16)) % 32)
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v88)), 0, 2))))
	v97 = v93 | v96
	if v97 != v80 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v97 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v112 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v65 + v112
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v117 = v115 + v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v117
	v120 = v57 - v112
	if base.Ui32(int32(1)) < base.Ui32(v120) {
		v55 = v117
		v57 = v120
		goto L11
	} else {
		goto L22
	}
L17:
	;
	v102 = int32(0)
	if base.B2i32(v76 == v93)&base.B2i32(base.B2i32(v79 == v102) != base.B2i32(v96 == v102)) != 0 {
		v179 = v6
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v80) < base.Ui32(v97) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v111 = int32(-1)
	goto L21
L20:
	;
	v111 = int32(1)
	goto L21
L21:
	;
	v197 = v111
	goto L3
L22:
	;
	goto L12
L23:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v138-v139 != int32(1) {
		v179 = v6
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if v143-v126 != int32(1) {
		v179 = v6
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v148 = v29 + int32(917504)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v149<<(uint(int32(1))%32))), 0, 2))))
	if v153 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v156<<(uint(int32(1))%32))), 0, 2))))
	if v160 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v163 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v139 + v163
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v166 + v163
	v179 = v153 - v160
	goto L4
L28:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
	if base.Ui32(v201) <= base.Ui32(v200) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v239 = v197
	goto L30
L30:
	;
	if v239 != 0 {
		v417 = v239
		goto L1
	} else {
		goto L40
	}
L31:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	if base.Ui32(v204) <= base.Ui32(v203) {
		goto L2
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l0
	goto L35
L34:
	;
	goto L33
L35:
	;
	v220 = v10 + int32(-56)
	v221 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v10+int32(-24), v220)
	mBase = m.M
	v226 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v10+int32(-48), v220)
	mBase = m.M
	if v221 <= int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v239 = v221 - v226
	goto L30
L37:
	;
	goto L36
L38:
	;
	if v221 == v226 {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	goto L2
L41:
	;
	v259 = v251
	v260 = int32(40)
	goto L44
L42:
	;
	goto L43
L43:
	;
	v417 = int32(0)
	goto L1
L44:
	;
	if v259&int32(1) != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v265 = v264 + v260
	v267 = m.G0
	v269 = v267 + int32(-64)
	m.G0 = v269
	v271 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 40, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 16, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 24, 4))) = l3 + l4
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 36, 4)))
	v286 = F_my_uca_level_booster_simple_prefix_cmp(m, v267+int32(-24), v267+int32(-48), v285)
	mBase = m.M
	if v286 != 0 {
		v387 = v286
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	v398 = int32(base.Ui32(v259) >> (uint(int32(1)) % 32))
	if v398 != 0 {
		v259 = v398
		v260 = v260 + int32(40)
		goto L44
	} else {
		goto L80
	}
L49:
	;
	if v387 != 0 {
		v417 = v387
		goto L1
	} else {
		goto L79
	}
L50:
	;
	m.G0 = v269 - int32(-64)
	goto L49
L51:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 44, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 48, 4)))
	if base.Ui32(v288) <= base.Ui32(v287) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 20, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 24, 4)))
	if base.Ui32(v292) <= base.Ui32(v291) {
		v387 = int32(0)
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 8, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 12, 4))) = l0
	goto L56
L55:
	;
	goto L54
L56:
	;
	v307 = v267 + int32(-56)
	v308 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v267+int32(-24), v307)
	mBase = m.M
	v313 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v267+int32(-48), v307)
	mBase = m.M
	if v308 <= int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v308 <= int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	goto L57
L59:
	;
	if v308 == v313 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	if int32(0) <= v308 {
		goto L70
	} else {
		goto L71
	}
L62:
	;
	if int32(0) <= v313 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(8))), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(4))), 0, 4)))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))))
	v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v328<<(uint(int32(6))%32))), 0, 2))))
	v335 = v308
	goto L64
L64:
	;
	if v335 != v332 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v387 = v342
	goto L50
L66:
	;
	v387 = v335 - v332
	goto L50
L67:
	;
	goto L68
L68:
	;
	v342 = int32(0)
	v347 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v267+int32(-24), v267+int32(-56))
	mBase = m.M
	if v342 < v347 {
		v335 = v347
		goto L64
	} else {
		goto L69
	}
L69:
	;
	goto L65
L70:
	;
	v387 = v308 - v313
	goto L50
L71:
	;
	if v313 <= int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(8))), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(4))), 0, 4)))
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v361<<(uint(int32(6))%32))), 0, 2))))
	v370 = v313
	goto L73
L73:
	;
	if v365 != v370 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v387 = v375
	goto L50
L75:
	;
	v387 = v365 - v370
	goto L50
L76:
	;
	goto L77
L77:
	;
	v375 = int32(0)
	v380 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v267+int32(-48), v267+int32(-56))
	mBase = m.M
	if v375 < v380 {
		v370 = v380
		goto L73
	} else {
		goto L78
	}
L78:
	;
	goto L74
L79:
	;
	goto L48
L80:
	;
	goto L45
}
func F_my_uca_strnncollsp_onelevel_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v216 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-24), v215)
	mBase = m.M
	v221 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-48), v215)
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
	v255 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-24), v8+int32(-56))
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
	v288 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-48), v8+int32(-56))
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
func F_my_uca_strnxfrm_multilevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	v9 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v26 = l2 + l3
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	if v27 == v9 {
		v105 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l7&int32(128) == int32(0) {
		v123 = v105
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v35 = v27
	v40 = l2
	v42 = v26
	v45 = v9
	v46 = v9
	goto L3
L3:
	;
	if v35&int32(1) == int32(0) {
		v87 = v40
		v88 = v42
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v105 = v87
	goto L1
L5:
	;
	v93 = int32(1)
	v96 = int32(base.Ui32(v35) >> (uint(v93) % 32))
	if v96 != 0 {
		v35 = v96
		v40 = v87
		v42 = v88
		v45 = v45 + int32(40)
		v46 = v46 + v93
		goto L3
	} else {
		goto L25
	}
L6:
	;
	if int32(base.Ui32(l7)>>(uint(v46)%32))&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v57 = int32(0)
	goto L9
L8:
	;
	v57 = l7 & int32(63)
	goto L9
L9:
	;
	if v57 != 0 {
		v87 = v40
		v88 = v42
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v59 = v58 + v45
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	if v60&int32(2) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71 + v72
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v75 | v76
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v80 = v40 + v79
	v84 = int32(base.Ui32(v75&int32(2)) >> (uint(int32(1)) % 32))
	if v84 != 0 {
		v105 = v80
		goto L1
	} else {
		goto L18
	}
L12:
	;
	F_my_uca_strnxfrm_nopad_onelevel_ucs2(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	F_my_uca_strnxfrm_onelevel_ucs2(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L15
	} else {
		goto L17
	}
L15:
	;
	return
L16:
	;
	goto L11
L17:
	;
	goto L11
L18:
	;
	if v84 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v85 = v42
	goto L21
L20:
	;
	v85 = v80
	goto L21
L21:
	;
	if v75 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v86 = v85
	goto L24
L23:
	;
	v86 = v42
	goto L24
L24:
	;
	v87 = v80
	v88 = v86
	goto L5
L25:
	;
	goto L4
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v123 - l2
	m.G0 = v20 + int32(16)
	return
L27:
	;
	if base.Ui32(v26) <= base.Ui32(v105) {
		v123 = v105
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v119 = v26 - v105
	if v119 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryFill(m, v105, int32(0), v119)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v123 = v26
	goto L26
}
func F_my_uca_strnxfrm_nopad_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	v31 = F_my_uca_scanner_next_utf8mb4(m, v20+int32(8), v20)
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
	v65 = F_my_uca_scanner_next_utf8mb4(m, v20+v55, v20)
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
func F_my_uca_strnxfrm_nopad_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	F_my_uca_strnxfrm_nopad_onelevel_utf16(m, l0, l1, v10, l2, v11, l4, l5, l6, l7)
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
func F_my_uca_strnxfrm_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
			F_my_uca_strnxfrm_onelevel_utf8mb3(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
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
		F_my_uca_strnxfrm_onelevel_utf8mb3(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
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

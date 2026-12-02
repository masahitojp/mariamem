package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncoll_big5_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v62 int32
	_ = v62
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
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v132 int32
	_ = v132
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v12)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v14 = l3 + l4
	v15 = l1 + l2
	v17 = l1
	v19 = l3
	goto L4
L4:
	;
	if base.Ui32(v17) < base.Ui32(v15) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	return v169
L6:
	;
	goto L5
L7:
	;
	v164 = v116 - v156
	if v164 != 0 {
		v169 = v164
		goto L6
	} else {
		goto L44
	}
L8:
	;
	v160 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v160)
	return int32(0)
L9:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v120 = base.I32_extend8_s(v119)
	if v120 < int32(0) {
		goto L33
	} else {
		goto L34
	}
L10:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v115 = v106
		v116 = v107
		goto L9
	} else {
		goto L30
	}
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v29 = base.I32_extend8_s(v28)
	if v29 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v100 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v169 = v100
		goto L6
	} else {
		goto L29
	}
L14:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(2)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v62 = v28
	goto L16
L16:
	;
	v63 = int32(1)
	v65 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v65) {
		v106 = v63
		v107 = v62
		goto L10
	} else {
		goto L24
	}
L17:
	;
	v62 = v28 | int32(65280)
	goto L16
L18:
	;
	if base.Ui32(int32(88)) < base.Ui32((v29+int32(95))&int32(255)) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v41-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if base.Ui32((v41+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L17
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v106 = int32(2)
	v107 = v28<<(uint(int32(8))%32) | v41
	goto L10
L23:
	;
	goto L22
L24:
	;
	v68 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v68) {
		v106 = v63
		v107 = v62
		goto L10
	} else {
		goto L25
	}
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v70&int32(-2139062144) != 0 {
		v106 = v63
		v107 = v62
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v73&int32(-2139062144) != 0 {
		v106 = v63
		v107 = v62
		goto L10
	} else {
		goto L27
	}
L27:
	;
	if v70 == v73 {
		v17 = v65
		v19 = v68
		goto L4
	} else {
		goto L28
	}
L28:
	;
	v77 = int32(16)
	v80 = int32(-16711936)
	v82 = int32(8)
	v86 = int32(base.Ui32((v73^base.I32_rotr(v73, v77))&v80)>>(uint(v82)%32)) ^ base.I32_rotr(v73, v82)
	v96 = int32(base.Ui32((v70^base.I32_rotr(v70, v77))&v80)>>(uint(v82)%32)) ^ base.I32_rotr(v70, v82)
	v169 = base.B2i32(base.Ui32(v96) < base.Ui32(v86)) - base.B2i32(base.Ui32(v86) < base.Ui32(v96))
	goto L6
L29:
	;
	v115 = v100
	v116 = int32(32)
	goto L9
L30:
	;
	if l5 != 0 {
		goto L8
	} else {
		goto L31
	}
L31:
	;
	return int32(1)
L32:
	;
	if v115 != 0 {
		goto L7
	} else {
		goto L43
	}
L33:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(2)) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v153 = v119
	goto L35
L35:
	;
	v156 = v153
	v157 = int32(1)
	goto L32
L36:
	;
	v153 = v119 | int32(65280)
	goto L35
L37:
	;
	if base.Ui32(int32(88)) < base.Ui32((v120+int32(95))&int32(255)) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v132-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if base.Ui32((v132+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L36
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v156 = v119<<(uint(int32(8))%32) | v132
	v157 = int32(2)
	goto L32
L42:
	;
	goto L41
L43:
	;
	return int32(-1)
L44:
	;
	v17 = v17 + v115
	v19 = v157 + v19
	goto L4
}
func F_my_strnncoll_cp932_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v57 int32
	_ = v57
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v162 int32
	_ = v162
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v12)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v14 = l3 + l4
	v15 = l1 + l2
	v17 = l1
	v19 = l3
	goto L4
L4:
	;
	if base.Ui32(v17) < base.Ui32(v15) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	return v198
L6:
	;
	goto L5
L7:
	;
	v191 = v132 - v183
	if v191 != 0 {
		v198 = v191
		goto L6
	} else {
		goto L56
	}
L8:
	;
	v187 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v187)
	return int32(0)
L9:
	;
	v133 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v135 = v133 & int32(255)
	if v133 < int32(0) {
		goto L41
	} else {
		goto L42
	}
L10:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v128 = v119
		v132 = v123
		goto L9
	} else {
		goto L36
	}
L11:
	;
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v30 = v28 & int32(255)
	if v28 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	goto L13
L13:
	;
	v114 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v198 = v114
		goto L6
	} else {
		goto L35
	}
L14:
	;
	v77 = int32(1)
	v79 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v79) {
		v119 = v77
		v123 = v76
		goto L10
	} else {
		goto L30
	}
L15:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(2)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	if base.Ui32(int32(62)) < base.Ui32((v28+int32(95))&int32(255)) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v76 = v30 << (uint(int32(8)) % 32)
	goto L14
L19:
	;
	goto L18
L20:
	;
	v76 = v30 | int32(65280)
	goto L14
L21:
	;
	if base.B2i32(v28 != int32(-128))&base.B2i32(base.Ui32(v28) < base.Ui32(int32(-96))) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if base.Ui32(int32(28)) < base.Ui32((v28+int32(32))&int32(255)) {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-3) <= v57 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L24
L26:
	;
	if base.Ui32(int32(62)) < base.Ui32((v57+int32(-64))&int32(255)) {
		goto L20
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v119 = int32(2)
	v123 = v57&int32(255) | v30<<(uint(int32(8))%32)
	goto L10
L29:
	;
	goto L28
L30:
	;
	v82 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v82) {
		v119 = v77
		v123 = v76
		goto L10
	} else {
		goto L31
	}
L31:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v84&int32(-2139062144) != 0 {
		v119 = v77
		v123 = v76
		goto L10
	} else {
		goto L32
	}
L32:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v87&int32(-2139062144) != 0 {
		v119 = v77
		v123 = v76
		goto L10
	} else {
		goto L33
	}
L33:
	;
	if v84 == v87 {
		v17 = v79
		v19 = v82
		goto L4
	} else {
		goto L34
	}
L34:
	;
	v91 = int32(16)
	v94 = int32(-16711936)
	v96 = int32(8)
	v100 = int32(base.Ui32((v87^base.I32_rotr(v87, v91))&v94)>>(uint(v96)%32)) ^ base.I32_rotr(v87, v96)
	v110 = int32(base.Ui32((v84^base.I32_rotr(v84, v91))&v94)>>(uint(v96)%32)) ^ base.I32_rotr(v84, v96)
	v198 = base.B2i32(base.Ui32(v110) < base.Ui32(v100)) - base.B2i32(base.Ui32(v100) < base.Ui32(v110))
	goto L6
L35:
	;
	v128 = v114
	v132 = int32(8192)
	goto L9
L36:
	;
	if l5 != 0 {
		goto L8
	} else {
		goto L37
	}
L37:
	;
	return int32(1)
L38:
	;
	if v128 != 0 {
		goto L7
	} else {
		goto L55
	}
L39:
	;
	v183 = v181
	v184 = int32(1)
	goto L38
L40:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(2)) {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	if base.Ui32(int32(62)) < base.Ui32((v133+int32(95))&int32(255)) {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v181 = v135 << (uint(int32(8)) % 32)
	goto L39
L44:
	;
	goto L43
L45:
	;
	v181 = v135 | int32(65280)
	goto L39
L46:
	;
	if base.B2i32(v133 != int32(-128))&base.B2i32(base.Ui32(v133) < base.Ui32(int32(-96))) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if base.Ui32(int32(28)) < base.Ui32((v133+int32(32))&int32(255)) {
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-3) <= v162 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L49
L51:
	;
	if base.Ui32(int32(62)) < base.Ui32((v162+int32(-64))&int32(255)) {
		goto L45
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v183 = v162&int32(255) | v135<<(uint(int32(8))%32)
	v184 = int32(2)
	goto L38
L54:
	;
	goto L53
L55:
	;
	return int32(-1)
L56:
	;
	v17 = v17 + v128
	v19 = v184 + v19
	goto L4
}
func F_my_strnncoll_czech(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v334 int32
	_ = v334
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v382 int32
	_ = v382
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v428 int32
	_ = v428
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v471 int32
	_ = v471
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v539 int32
	_ = v539
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v597 int32
	_ = v597
	var v605 int32
	_ = v605
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v631 int32
	_ = v631
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v734 int32
	_ = v734
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v754 int32
	_ = v754
	v7 = int32(0)
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(base.Ui32(l4) < base.Ui32(l2)))
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v29 = l2
	goto L3
L3:
	;
	v30 = int32(1)
	v34 = l3
	v42 = l1
	v45 = v7
	v46 = v7
	v48 = v7
	v49 = l1
	v52 = l3
	goto L7
L4:
	;
	v28 = l2
	goto L6
L5:
	;
	v28 = l4
	goto L6
L6:
	;
	v29 = v28
	goto L3
L7:
	;
	if v29 <= v42-l1 {
		v334 = v42
		goto L11
	} else {
		goto L12
	}
L8:
	;
	return v400 - v734
L9:
	;
	if l4 <= v34-l3 {
		v695 = v34
		goto L59
	} else {
		goto L60
	}
L10:
	;
	v391 = v366
	v394 = v369
	v397 = v372
	v400 = v382
	v403 = v49
	goto L9
L11:
	;
	if v45 == int32(3) {
		goto L52
	} else {
		goto L53
	}
L12:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45<<(uint(int32(2))%32)+int32(14060064))), 0, 4)))
	v74 = v42
	v79 = v42 + (v30 - l1)
	goto L13
L13:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v90)), 0, 1))))
	if v92 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v92 != int32(2) {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	v95 = int32(1)
	v98 = v74 + v95
	if v98-l1 < v29 {
		v74 = v98
		v79 = v79 + v95
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	v334 = v98
	goto L11
L19:
	;
	v366 = v306 + int32(1)
	v369 = v45
	v372 = v312
	v382 = v304 & int32(255)
	goto L10
L20:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281<<(uint(int32(3))%32))), 14060084, 4)))
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+v45)), 0, 1))))
	v304 = v297
	v306 = v275 - int32(1)
	v312 = v281
	goto L19
L21:
	;
	if v92 != int32(255) {
		v304 = v92
		v306 = v74
		v312 = v48
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v192 = v74 + int32(1)
	if v29 <= v192-l1 {
		goto L40
	} else {
		goto L41
	}
L24:
	;
	if v29 <= v74-l1 {
		v275 = v74
		v281 = v48
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v122 = int32(0)
	goto L26
L26:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122<<(uint(int32(3))%32))), 14060080, 4)))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	if v135 == int32(0) {
		v275 = v74
		v281 = v122
		goto L20
	} else {
		goto L28
	}
L27:
	;
	v304 = int32(255)
	v306 = v74
	v312 = v187
	goto L19
L28:
	;
	v147 = v79
	v148 = int32(0)
	v150 = v135
	goto L30
L29:
	;
	v187 = v122 + int32(1)
	if v187 != int32(40) {
		v122 = v187
		goto L26
	} else {
		goto L38
	}
L30:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v74)), 0, 1))))
	if v166 != v150&int32(255) {
		goto L29
	} else {
		goto L32
	}
L31:
	;
	if v173 != 0 {
		goto L29
	} else {
		goto L37
	}
L32:
	;
	v171 = v148 + int32(1)
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+(v134+int32(1)))), 0, 1))))
	if v173 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if v147 < v29 {
		v147 = v147 + int32(1)
		v148 = v171
		v150 = v173
		goto L30
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L31
L36:
	;
	goto L35
L37:
	;
	v275 = v74 + v171
	v281 = v122
	goto L20
L38:
	;
	goto L27
L39:
	;
	if v45 < int32(3) {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	v242 = v192
	v243 = v192
	goto L39
L41:
	;
	goto L42
L42:
	;
	v195 = l1 + v29
	v203 = int32(0)
	goto L43
L43:
	;
	v223 = v203 + v74 + int32(1)
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v224)), 0, 1))))
	if v226 != int32(2) {
		v242 = v223
		v243 = v192
		goto L39
	} else {
		goto L45
	}
L44:
	;
	v242 = v195
	v243 = v195
	goto L39
L45:
	;
	v230 = v203 + int32(1)
	if v79+v230 < v29 {
		v203 = v230
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	v259 = v242
	goto L49
L48:
	;
	v259 = v243
	goto L49
L49:
	;
	if v29 <= v259-l1 {
		v334 = v259
		goto L11
	} else {
		goto L50
	}
L50:
	;
	v262 = int32(2)
	if int32(1) < v45 {
		v366 = v259
		v369 = v45
		v372 = v48
		v382 = v262
		goto L10
	} else {
		goto L51
	}
L51:
	;
	v391 = v49
	v394 = int32(1) - v45
	v397 = v48
	v400 = v262
	v403 = v259
	goto L9
L52:
	;
	v391 = v334
	v394 = int32(3)
	v397 = v48
	v400 = int32(0)
	v403 = v49
	goto L9
L53:
	;
	goto L54
L54:
	;
	if v45 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v354 = l1
	goto L57
L56:
	;
	v354 = v49
	goto L57
L57:
	;
	v355 = int32(1)
	v366 = v354
	v369 = v45 + v355
	v372 = v48
	v382 = v355
	goto L10
L58:
	;
	if l5 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L59:
	;
	if v46 == int32(3) {
		goto L104
	} else {
		goto L105
	}
L60:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46<<(uint(int32(2))%32)+int32(14060064))), 0, 4)))
	v415 = v34
	v428 = v34 + (v30 - l3)
	goto L61
L61:
	;
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414+v439)), 0, 1))))
	if v441 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v441 != int32(2) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	v444 = int32(1)
	v447 = v415 + v444
	if v447-l3 < l4 {
		v415 = v447
		v428 = v428 + v444
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	v695 = v447
	goto L59
L67:
	;
	if v441 != int32(255) {
		v591 = v415
		v597 = v441
		v605 = v397
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	v620 = v415 + int32(1)
	if l4 <= v620-l3 {
		goto L88
	} else {
		goto L89
	}
L70:
	;
	v727 = v591 + int32(1)
	v734 = v597 & int32(255)
	v739 = v46
	v741 = v605
	v745 = v52
	goto L58
L71:
	;
	v471 = int32(0)
	goto L72
L72:
	;
	v482 = v471 << (uint(int32(3)) % 32)
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 14060080, 4)))
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))))
	if v484 == int32(0) {
		v539 = v484
		v554 = v415
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v591 = v415
	v597 = int32(255)
	v605 = v587
	goto L70
L74:
	;
	v587 = v471 + int32(1)
	if v587 != int32(40) {
		v471 = v587
		goto L72
	} else {
		goto L86
	}
L75:
	;
	if v539 != 0 {
		goto L74
	} else {
		goto L85
	}
L76:
	;
	if l4 <= v415-l3 {
		v539 = v484
		v554 = v415
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v496 = v428
	v497 = int32(0)
	v499 = v484
	goto L78
L78:
	;
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+v497)), 0, 1))))
	if v515 != v499&int32(255) {
		goto L74
	} else {
		goto L80
	}
L79:
	;
	v539 = v522
	v554 = v415 + v520
	goto L75
L80:
	;
	v520 = v497 + int32(1)
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497+(v483+int32(1)))), 0, 1))))
	if v522 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	if v496 < l4 {
		v496 = v496 + int32(1)
		v497 = v520
		v499 = v522
		goto L78
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	goto L79
L84:
	;
	goto L83
L85:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+int32(14060080))), 4, 4)))
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+v46)), 0, 1))))
	v591 = v554 - int32(1)
	v597 = v561
	v605 = v471
	goto L70
L86:
	;
	goto L73
L87:
	;
	if v46 < int32(3) {
		goto L95
	} else {
		goto L96
	}
L88:
	;
	v670 = v620
	v671 = v620
	goto L87
L89:
	;
	goto L90
L90:
	;
	v623 = l3 + l4
	v631 = int32(0)
	goto L91
L91:
	;
	v651 = v415 + v631 + int32(1)
	v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 1))))
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414+v652)), 0, 1))))
	if v654 != int32(2) {
		v670 = v651
		v671 = v620
		goto L87
	} else {
		goto L93
	}
L92:
	;
	v670 = v623
	v671 = v623
	goto L87
L93:
	;
	v658 = v631 + int32(1)
	if v428+v658 < l4 {
		v631 = v658
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v687 = v670
	goto L97
L96:
	;
	v687 = v671
	goto L97
L97:
	;
	if l4 <= v687-l3 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v695 = v687
	goto L59
L99:
	;
	goto L100
L100:
	;
	v690 = int32(2)
	if int32(1) < v46 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v727 = v687
	v734 = v690
	v739 = v46
	v741 = v397
	v745 = v52
	goto L58
L102:
	;
	goto L103
L103:
	;
	v727 = v52
	v734 = v690
	v739 = int32(1) - v46
	v741 = v397
	v745 = v687
	goto L58
L104:
	;
	v727 = v695
	v734 = int32(0)
	v739 = int32(3)
	v741 = v397
	v745 = v52
	goto L58
L105:
	;
	goto L106
L106:
	;
	if v46 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v723 = l3
	goto L109
L108:
	;
	v723 = v52
	goto L109
L109:
	;
	v724 = int32(1)
	v727 = v723
	v734 = v724
	v739 = v46 + v724
	v741 = v397
	v745 = v52
	goto L58
L110:
	;
	if v734 == v400 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	if v734 == v400 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v754 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v754)
	return v400 - v734
L113:
	;
	if v400 != 0 {
		v34 = v727
		v42 = v391
		v45 = v394
		v46 = v739
		v48 = v741
		v49 = v403
		v52 = v745
		goto L7
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	goto L8
L116:
	;
	goto L115
}
func F_my_strnncoll_gbk_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v11)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	goto L5
L4:
	;
	return v154
L5:
	;
	if base.Ui32(v16) < base.Ui32(v14) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v150 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v150)
	v154 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v89 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v91 = v89 & int32(255)
	if int32(0) <= v89 {
		goto L33
	} else {
		goto L34
	}
L9:
	;
	v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v28 = v26 & int32(255)
	if int32(0) <= v26 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L11
L11:
	;
	v83 = int32(0)
	if base.Ui32(v13) <= base.Ui32(v18) {
		v154 = v83
		goto L4
	} else {
		goto L30
	}
L12:
	;
	if base.Ui32(v18) < base.Ui32(v13) {
		v87 = v78
		v88 = v77
		goto L8
	} else {
		goto L28
	}
L13:
	;
	v77 = v74
	v78 = int32(1)
	goto L12
L14:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 18503152, 1))))
	v74 = v31
	goto L13
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v14) < base.Ui32(v16+int32(2)) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v74 = v28 | int32(65280)
	goto L13
L18:
	;
	if v28 == int32(128) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if v28 == int32(255) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	v40 = base.I32_extend8_s(v39)
	if int32(-1) <= v40 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32((v39-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L17
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v40 < int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L23
L25:
	;
	v55 = int32(-130)
	goto L27
L26:
	;
	v55 = int32(-128)
	goto L27
L27:
	;
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(int32(1))%32)+v55+v28*int32(380)+int32(15472932))), 0, 2))))
	v77 = (v62 - int32(32512)) & int32(65535)
	v78 = int32(2)
	goto L12
L28:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	return int32(1)
L30:
	;
	v87 = v83
	v88 = int32(32)
	goto L8
L31:
	;
	if v87 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L32:
	;
	v140 = v137
	v142 = int32(1)
	goto L31
L33:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 18503152, 1))))
	v137 = v94
	goto L32
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(v13) < base.Ui32(v18+int32(2)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v137 = v91 | int32(65280)
	goto L32
L37:
	;
	if v91 == int32(128) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	if v91 == int32(255) {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v103 = base.I32_extend8_s(v102)
	if int32(-1) <= v103 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if base.Ui32((v102-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L36
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	if v103 < int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L42
L44:
	;
	v118 = int32(-130)
	goto L46
L45:
	;
	v118 = int32(-128)
	goto L46
L46:
	;
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(int32(1))%32)+v118+v91*int32(380)+int32(15472932))), 0, 2))))
	v140 = (v125 - int32(32512)) & int32(65535)
	v142 = int32(2)
	goto L31
L47:
	;
	return int32(-1)
L48:
	;
	goto L49
L49:
	;
	v147 = v88 - v140
	if v147 != 0 {
		v154 = v147
		goto L4
	} else {
		goto L50
	}
L50:
	;
	v16 = v16 + v87
	v18 = v142 + v18
	goto L5
}
func F_my_strnncoll_sjis_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v54 int32
	_ = v54
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v118 int32
	_ = v118
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v10)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v12 = l3 + l4
	v13 = l1 + l2
	v15 = l1
	v17 = l3
	goto L5
L4:
	;
	return v153
L5:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v148 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v148)
	v153 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v90 = v88 & int32(255)
	if v88 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L9:
	;
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v26 = v24 & int32(255)
	if v24 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	goto L11
L11:
	;
	v82 = int32(0)
	if base.Ui32(v12) <= base.Ui32(v17) {
		v153 = v82
		goto L4
	} else {
		goto L31
	}
L12:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v85 = v77
		v87 = v76
		goto L8
	} else {
		goto L29
	}
L13:
	;
	v76 = v73
	v77 = int32(1)
	goto L12
L14:
	;
	if base.Ui32(v13) < base.Ui32(v15+int32(2)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	if base.Ui32(int32(62)) < base.Ui32((v24+int32(95))&int32(255)) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 15570624, 1))))
	v73 = v35 << (uint(int32(8)) % 32)
	goto L13
L18:
	;
	goto L17
L19:
	;
	v73 = v26 | int32(65280)
	goto L13
L20:
	;
	if base.B2i32(v24 != int32(-128))&base.B2i32(base.Ui32(v24) < base.Ui32(int32(-96))) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(int32(28)) < base.Ui32((v24+int32(32))&int32(255)) {
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if int32(-3) <= v54 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L23
L25:
	;
	if base.Ui32(int32(62)) < base.Ui32((v54+int32(-64))&int32(255)) {
		goto L19
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v76 = v54&int32(255) | v26<<(uint(int32(8))%32)
	v77 = int32(2)
	goto L12
L28:
	;
	goto L27
L29:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	return int32(1)
L31:
	;
	v85 = v82
	v87 = int32(8192)
	goto L8
L32:
	;
	if v85 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L33:
	;
	v139 = v137
	v140 = int32(1)
	goto L32
L34:
	;
	if base.Ui32(v12) < base.Ui32(v17+int32(2)) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	if base.Ui32(int32(62)) < base.Ui32((v88+int32(95))&int32(255)) {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 15570624, 1))))
	v137 = v99 << (uint(int32(8)) % 32)
	goto L33
L38:
	;
	goto L37
L39:
	;
	v137 = v90 | int32(65280)
	goto L33
L40:
	;
	if base.B2i32(v88 != int32(-128))&base.B2i32(base.Ui32(v88) < base.Ui32(int32(-96))) == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if base.Ui32(int32(28)) < base.Ui32((v88+int32(32))&int32(255)) {
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-3) <= v118 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L43
L45:
	;
	if base.Ui32(int32(62)) < base.Ui32((v118+int32(-64))&int32(255)) {
		goto L39
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v139 = v118&int32(255) | v90<<(uint(int32(8))%32)
	v140 = int32(2)
	goto L32
L48:
	;
	goto L47
L49:
	;
	return int32(-1)
L50:
	;
	goto L51
L51:
	;
	v145 = v87 - v139
	if v145 != 0 {
		v153 = v145
		goto L4
	} else {
		goto L52
	}
L52:
	;
	v15 = v15 + v85
	v17 = v140 + v17
	goto L5
}
func F_my_strnncoll_utf8mb3_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v13)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v15 = l3 + l4
	v16 = l1 + l2
	v18 = l1
	v20 = l3
	goto L4
L4:
	;
	if base.Ui32(v18) < base.Ui32(v16) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	return v223
L6:
	;
	goto L5
L7:
	;
	v218 = v145 - v208
	if v218 != 0 {
		v223 = v218
		goto L6
	} else {
		goto L50
	}
L8:
	;
	v214 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v214)
	return int32(0)
L9:
	;
	v148 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v150 = v148 & int32(255)
	v151 = int32(1)
	if int32(0) <= v148 {
		v208 = v150
		v209 = v151
		goto L36
	} else {
		goto L37
	}
L10:
	;
	if base.Ui32(v20) < base.Ui32(v15) {
		v144 = v135
		v145 = v136
		goto L9
	} else {
		goto L34
	}
L11:
	;
	v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v32 = v30 & int32(255)
	if v30 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v129 = int32(0)
	if base.Ui32(v15) <= base.Ui32(v20) {
		v223 = v129
		goto L6
	} else {
		goto L33
	}
L14:
	;
	if base.Ui32(v30) < base.Ui32(int32(-62)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v91 = v32
	goto L16
L16:
	;
	v92 = int32(1)
	v94 = v18 + int32(4)
	if base.Ui32(v16) < base.Ui32(v94) {
		v135 = v92
		v136 = v91
		goto L10
	} else {
		goto L28
	}
L17:
	;
	v91 = v32 | int32(16711680)
	goto L16
L18:
	;
	v38 = v18 + int32(2)
	if base.Ui32(v16) < base.Ui32(v38) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v30) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(3)) {
		goto L17
	} else {
		goto L23
	}
L21:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v46 = (v42 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v46) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v135 = int32(2)
	v136 = v32<<(uint(int32(6))%32)&int32(1984) | v46
	goto L10
L23:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v30) {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-65) < v61 {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if int32(-65) < v64 {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	if base.B2i32(base.Ui32(v61) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v30) <= base.Ui32(int32(-32))) != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v72 = int32(63)
	v135 = int32(3)
	v136 = v64&v72 | (v61&v72<<(uint(int32(6))%32) | v30&int32(15)<<(uint(int32(12))%32))
	goto L10
L28:
	;
	v97 = v20 + int32(4)
	if base.Ui32(v15) < base.Ui32(v97) {
		v135 = v92
		v136 = v91
		goto L10
	} else {
		goto L29
	}
L29:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v99&int32(-2139062144) != 0 {
		v135 = v92
		v136 = v91
		goto L10
	} else {
		goto L30
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v102&int32(-2139062144) != 0 {
		v135 = v92
		v136 = v91
		goto L10
	} else {
		goto L31
	}
L31:
	;
	if v99 == v102 {
		v18 = v94
		v20 = v97
		goto L4
	} else {
		goto L32
	}
L32:
	;
	v106 = int32(16)
	v109 = int32(-16711936)
	v111 = int32(8)
	v115 = int32(base.Ui32((v102^base.I32_rotr(v102, v106))&v109)>>(uint(v111)%32)) ^ base.I32_rotr(v102, v111)
	v125 = int32(base.Ui32((v99^base.I32_rotr(v99, v106))&v109)>>(uint(v111)%32)) ^ base.I32_rotr(v99, v111)
	v223 = base.B2i32(base.Ui32(v125) < base.Ui32(v115)) - base.B2i32(base.Ui32(v115) < base.Ui32(v125))
	goto L6
L33:
	;
	v144 = v129
	v145 = int32(32)
	goto L9
L34:
	;
	if l5 != 0 {
		goto L8
	} else {
		goto L35
	}
L35:
	;
	return int32(1)
L36:
	;
	if v144 != 0 {
		goto L7
	} else {
		goto L49
	}
L37:
	;
	if base.Ui32(v148) < base.Ui32(int32(-62)) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v208 = v150 | int32(16711680)
	v209 = v151
	goto L36
L39:
	;
	v157 = v20 + int32(2)
	if base.Ui32(v15) < base.Ui32(v157) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v148) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(3)) {
		goto L38
	} else {
		goto L44
	}
L42:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v165 = (v161 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v165) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v208 = v150<<(uint(int32(6))%32)&int32(1984) | v165
	v209 = int32(2)
	goto L36
L44:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v148) {
		goto L38
	} else {
		goto L45
	}
L45:
	;
	v180 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-65) < v180 {
		goto L38
	} else {
		goto L46
	}
L46:
	;
	v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	if int32(-65) < v183 {
		goto L38
	} else {
		goto L47
	}
L47:
	;
	if base.B2i32(base.Ui32(v180) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v148) <= base.Ui32(int32(-32))) != 0 {
		goto L38
	} else {
		goto L48
	}
L48:
	;
	v191 = int32(63)
	v208 = v183&v191 | (v180&v191<<(uint(int32(6))%32) | v148&int32(15)<<(uint(int32(12))%32))
	v209 = int32(3)
	goto L36
L49:
	;
	return int32(-1)
L50:
	;
	v18 = v18 + v144
	v20 = v20 + v209
	goto L4
}
func F_my_strnncoll_utf8mb4_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v453 int32
	_ = v453
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v602 int32
	_ = v602
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v697 int32
	_ = v697
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v743 int32
	_ = v743
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v773 int32
	_ = v773
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v788 int32
	_ = v788
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v813 int32
	_ = v813
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v885 int32
	_ = v885
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v895 int32
	_ = v895
	var v901 int32
	_ = v901
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v924 int32
	_ = v924
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v946 int32
	_ = v946
	var v955 int32
	_ = v955
	var v962 int32
	_ = v962
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v14)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v16 = l3 + l4
	v18 = v12 + int32(12)
	v19 = l1 + l2
	if base.Ui32(v19) <= base.Ui32(l1) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v245 = v12 + int32(8)
	if base.Ui32(v16) <= base.Ui32(l3) {
		goto L43
	} else {
		goto L44
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(32)
	v243 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v32 = v30 & int32(255)
	if int32(0) <= v30 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v227
	v243 = int32(1)
	goto L4
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v36) < base.Ui32(v32) {
		v227 = v32
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v30) < base.Ui32(int32(-62)) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v40 == int32(0) {
		v227 = v32
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v32<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v46
	v243 = int32(1)
	goto L4
L14:
	;
	v227 = v32 | int32(16711680)
	goto L8
L15:
	;
	v52 = l1 + int32(2)
	if base.Ui32(v19) < base.Ui32(v52) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v30) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v91 = l1 + int32(3)
	if base.Ui32(v19) < base.Ui32(v91) {
		goto L14
	} else {
		goto L23
	}
L18:
	;
	v56 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if int32(-65) < v56 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v64 = v30 & int32(31)
	v67 = v56&int32(255) ^ int32(128) | v64<<(uint(int32(6))%32)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v69) < base.Ui32(v67) {
		v85 = v67
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v85
	v243 = int32(2)
	goto L4
L21:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v64&int32(28))), 0, 4)))
	if v76 == int32(0) {
		v85 = v67
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v67&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v85 = v84
	goto L20
L23:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v30) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if base.Ui32(v19) < base.Ui32(l1+int32(4)) {
		goto L14
	} else {
		goto L32
	}
L25:
	;
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if int32(-65) < v95 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v98 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if int32(-65) < v98 {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	if base.B2i32(base.Ui32(v95) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v30) <= base.Ui32(int32(-32))) != 0 {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v106 = int32(255)
	v108 = int32(128)
	v116 = (v95&v106^v108)<<(uint(int32(6))%32) | v30&int32(15)<<(uint(int32(12))%32)
	v121 = v116 | (v98&v106 ^ v108)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v123) < base.Ui32(v121) {
		v142 = v121
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v142
	v243 = int32(3)
	goto L4
L30:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+int32(base.Ui32(v116)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v132 == int32(0) {
		v142 = v121
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v121&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v142 = v140
	goto L29
L32:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v30) {
		goto L14
	} else {
		goto L33
	}
L33:
	;
	v152 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if int32(-65) < v152 {
		goto L14
	} else {
		goto L34
	}
L34:
	;
	v155 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if int32(-65) < v155 {
		goto L14
	} else {
		goto L35
	}
L35:
	;
	v158 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	if int32(-65) < v158 {
		goto L14
	} else {
		goto L36
	}
L36:
	;
	if base.B2i32(base.Ui32(v152) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v30) <= base.Ui32(int32(-16))) != 0 {
		goto L14
	} else {
		goto L37
	}
L37:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v152))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v30)) != 0 {
		goto L14
	} else {
		goto L38
	}
L38:
	;
	v171 = int32(255)
	v173 = int32(128)
	v188 = (v152&v171^v173)<<(uint(int32(12))%32) | v30&int32(7)<<(uint(int32(18))%32) | (v155&v171^v173)<<(uint(int32(6))%32)
	v193 = v188 | (v158&v171 ^ v173)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v195) < base.Ui32(v193) {
		v214 = v193
		goto L39
	} else {
		goto L40
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v214
	v243 = int32(4)
	goto L4
L40:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(base.Ui32(v188)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v204 == int32(0) {
		v214 = v193
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v193&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v214 = v212
	goto L39
L42:
	;
	if v243 == int32(0) {
		v946 = v469
		goto L81
	} else {
		goto L82
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(32)
	v469 = int32(0)
	goto L42
L44:
	;
	goto L45
L45:
	;
	v256 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v258 = v256 & int32(255)
	if int32(0) <= v256 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v453
	v469 = int32(1)
	goto L42
L47:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v262) < base.Ui32(v258) {
		v453 = v258
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(v256) < base.Ui32(int32(-62)) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	if v266 == int32(0) {
		v453 = v258
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v258<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v272
	v469 = int32(1)
	goto L42
L52:
	;
	v453 = v258 | int32(16711680)
	goto L46
L53:
	;
	v278 = l3 + int32(2)
	if base.Ui32(v16) < base.Ui32(v278) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v256) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v317 = l3 + int32(3)
	if base.Ui32(v16) < base.Ui32(v317) {
		goto L52
	} else {
		goto L61
	}
L56:
	;
	v282 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if int32(-65) < v282 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v290 = v256 & int32(31)
	v293 = v282&int32(255) ^ int32(128) | v290<<(uint(int32(6))%32)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v295) < base.Ui32(v293) {
		v311 = v293
		goto L58
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v311
	v469 = int32(2)
	goto L42
L59:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v290&int32(28))), 0, 4)))
	if v302 == int32(0) {
		v311 = v293
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302+v293&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v311 = v310
	goto L58
L61:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v256) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if base.Ui32(v16) < base.Ui32(l3+int32(4)) {
		goto L52
	} else {
		goto L70
	}
L63:
	;
	v321 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if int32(-65) < v321 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v324 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	if int32(-65) < v324 {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	if base.B2i32(base.Ui32(v321) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v256) <= base.Ui32(int32(-32))) != 0 {
		goto L62
	} else {
		goto L66
	}
L66:
	;
	v332 = int32(255)
	v334 = int32(128)
	v342 = (v321&v332^v334)<<(uint(int32(6))%32) | v256&int32(15)<<(uint(int32(12))%32)
	v347 = v342 | (v324&v332 ^ v334)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v349) < base.Ui32(v347) {
		v368 = v347
		goto L67
	} else {
		goto L68
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v368
	v469 = int32(3)
	goto L42
L68:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(base.Ui32(v342)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v358 == int32(0) {
		v368 = v347
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+v347&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v368 = v366
	goto L67
L70:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v256) {
		goto L52
	} else {
		goto L71
	}
L71:
	;
	v378 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if int32(-65) < v378 {
		goto L52
	} else {
		goto L72
	}
L72:
	;
	v381 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	if int32(-65) < v381 {
		goto L52
	} else {
		goto L73
	}
L73:
	;
	v384 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	if int32(-65) < v384 {
		goto L52
	} else {
		goto L74
	}
L74:
	;
	if base.B2i32(base.Ui32(v378) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v256) <= base.Ui32(int32(-16))) != 0 {
		goto L52
	} else {
		goto L75
	}
L75:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v378))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v256)) != 0 {
		goto L52
	} else {
		goto L76
	}
L76:
	;
	v397 = int32(255)
	v399 = int32(128)
	v414 = (v378&v397^v399)<<(uint(int32(12))%32) | v256&int32(7)<<(uint(int32(18))%32) | (v381&v397^v399)<<(uint(int32(6))%32)
	v419 = v414 | (v384&v397 ^ v399)
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v421) < base.Ui32(v419) {
		v440 = v419
		goto L77
	} else {
		goto L78
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v440
	v469 = int32(4)
	goto L42
L78:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(base.Ui32(v414)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v430 == int32(0) {
		v440 = v419
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430+v419&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v440 = v438
	goto L77
L80:
	;
	m.G0 = v12 + int32(16)
	return v962
L81:
	;
	if v946 != 0 {
		goto L168
	} else {
		goto L169
	}
L82:
	;
	v473 = l1
	v474 = v469
	v475 = l3
	v476 = v243
	goto L83
L83:
	;
	if v474 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v941 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v941)
	v962 = int32(0)
	goto L80
L85:
	;
	goto L84
L86:
	;
	if l5 != 0 {
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v486 = v484 - v485
	if v486 != 0 {
		v962 = v486
		goto L80
	} else {
		goto L90
	}
L89:
	;
	v962 = int32(1)
	goto L80
L90:
	;
	v488 = v12 + int32(12)
	v489 = v473 + v476
	if base.Ui32(v19) <= base.Ui32(v489) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v715 = v12 + int32(8)
	v716 = v474 + v475
	if base.Ui32(v16) <= base.Ui32(v716) {
		goto L130
	} else {
		goto L131
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = int32(32)
	v713 = int32(0)
	goto L91
L93:
	;
	goto L94
L94:
	;
	v500 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 1))))
	v502 = v500 & int32(255)
	if int32(0) <= v500 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = v697
	v713 = int32(1)
	goto L91
L96:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v506) < base.Ui32(v502) {
		v697 = v502
		goto L95
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	if base.Ui32(v500) < base.Ui32(int32(-62)) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	if v510 == int32(0) {
		v697 = v502
		goto L95
	} else {
		goto L100
	}
L100:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+v502<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = v516
	v713 = int32(1)
	goto L91
L101:
	;
	v697 = v502 | int32(16711680)
	goto L95
L102:
	;
	v522 = v489 + int32(2)
	if base.Ui32(v19) < base.Ui32(v522) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v500) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v561 = v489 + int32(3)
	if base.Ui32(v19) < base.Ui32(v561) {
		goto L101
	} else {
		goto L110
	}
L105:
	;
	v526 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 1, 1))))
	if int32(-65) < v526 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v534 = v500 & int32(31)
	v537 = v526&int32(255) ^ int32(128) | v534<<(uint(int32(6))%32)
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v539) < base.Ui32(v537) {
		v555 = v537
		goto L107
	} else {
		goto L108
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = v555
	v713 = int32(2)
	goto L91
L108:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+v534&int32(28))), 0, 4)))
	if v546 == int32(0) {
		v555 = v537
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546+v537&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v555 = v554
	goto L107
L110:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v500) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if base.Ui32(v19) < base.Ui32(v489+int32(4)) {
		goto L101
	} else {
		goto L119
	}
L112:
	;
	v565 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 1, 1))))
	if int32(-65) < v565 {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v568 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 1))))
	if int32(-65) < v568 {
		goto L111
	} else {
		goto L114
	}
L114:
	;
	if base.B2i32(base.Ui32(v565) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v500) <= base.Ui32(int32(-32))) != 0 {
		goto L111
	} else {
		goto L115
	}
L115:
	;
	v576 = int32(255)
	v578 = int32(128)
	v586 = (v565&v576^v578)<<(uint(int32(6))%32) | v500&int32(15)<<(uint(int32(12))%32)
	v591 = v586 | (v568&v576 ^ v578)
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v593) < base.Ui32(v591) {
		v612 = v591
		goto L116
	} else {
		goto L117
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = v612
	v713 = int32(3)
	goto L91
L117:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596+int32(base.Ui32(v586)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v602 == int32(0) {
		v612 = v591
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602+v591&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v612 = v610
	goto L116
L119:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v500) {
		goto L101
	} else {
		goto L120
	}
L120:
	;
	v622 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 1, 1))))
	if int32(-65) < v622 {
		goto L101
	} else {
		goto L121
	}
L121:
	;
	v625 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 1))))
	if int32(-65) < v625 {
		goto L101
	} else {
		goto L122
	}
L122:
	;
	v628 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))))
	if int32(-65) < v628 {
		goto L101
	} else {
		goto L123
	}
L123:
	;
	if base.B2i32(base.Ui32(v622) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v500) <= base.Ui32(int32(-16))) != 0 {
		goto L101
	} else {
		goto L124
	}
L124:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v622))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v500)) != 0 {
		goto L101
	} else {
		goto L125
	}
L125:
	;
	v641 = int32(255)
	v643 = int32(128)
	v658 = (v622&v641^v643)<<(uint(int32(12))%32) | v500&int32(7)<<(uint(int32(18))%32) | (v625&v641^v643)<<(uint(int32(6))%32)
	v663 = v658 | (v628&v641 ^ v643)
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v665) < base.Ui32(v663) {
		v684 = v663
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = v684
	v713 = int32(4)
	goto L91
L127:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668+int32(base.Ui32(v658)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v674 == int32(0) {
		v684 = v663
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674+v663&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v684 = v682
	goto L126
L129:
	;
	if v713 != 0 {
		v473 = v489
		v474 = v940
		v475 = v716
		v476 = v713
		goto L83
	} else {
		goto L167
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4))) = int32(32)
	v940 = int32(0)
	goto L129
L131:
	;
	goto L132
L132:
	;
	v727 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 0, 1))))
	v729 = v727 & int32(255)
	if int32(0) <= v727 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4))) = v924
	v940 = int32(1)
	goto L129
L134:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v733) < base.Ui32(v729) {
		v924 = v729
		goto L133
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	if base.Ui32(v727) < base.Ui32(int32(-62)) {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4)))
	if v737 == int32(0) {
		v924 = v729
		goto L133
	} else {
		goto L138
	}
L138:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v729<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4))) = v743
	v940 = int32(1)
	goto L129
L139:
	;
	v924 = v729 | int32(16711680)
	goto L133
L140:
	;
	v749 = v716 + int32(2)
	if base.Ui32(v16) < base.Ui32(v749) {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v727) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v788 = v716 + int32(3)
	if base.Ui32(v16) < base.Ui32(v788) {
		goto L139
	} else {
		goto L148
	}
L143:
	;
	v753 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 1, 1))))
	if int32(-65) < v753 {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	v761 = v727 & int32(31)
	v764 = v753&int32(255) ^ int32(128) | v761<<(uint(int32(6))%32)
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v766) < base.Ui32(v764) {
		v782 = v764
		goto L145
	} else {
		goto L146
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4))) = v782
	v940 = int32(2)
	goto L129
L146:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769+v761&int32(28))), 0, 4)))
	if v773 == int32(0) {
		v782 = v764
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773+v764&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v782 = v781
	goto L145
L148:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v727) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	if base.Ui32(v16) < base.Ui32(v716+int32(4)) {
		goto L139
	} else {
		goto L157
	}
L150:
	;
	v792 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 1, 1))))
	if int32(-65) < v792 {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v795 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 1))))
	if int32(-65) < v795 {
		goto L149
	} else {
		goto L152
	}
L152:
	;
	if base.B2i32(base.Ui32(v792) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v727) <= base.Ui32(int32(-32))) != 0 {
		goto L149
	} else {
		goto L153
	}
L153:
	;
	v803 = int32(255)
	v805 = int32(128)
	v813 = (v792&v803^v805)<<(uint(int32(6))%32) | v727&int32(15)<<(uint(int32(12))%32)
	v818 = v813 | (v795&v803 ^ v805)
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v820) < base.Ui32(v818) {
		v839 = v818
		goto L154
	} else {
		goto L155
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4))) = v839
	v940 = int32(3)
	goto L129
L155:
	;
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823+int32(base.Ui32(v813)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v829 == int32(0) {
		v839 = v818
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829+v818&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v839 = v837
	goto L154
L157:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v727) {
		goto L139
	} else {
		goto L158
	}
L158:
	;
	v849 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 1, 1))))
	if int32(-65) < v849 {
		goto L139
	} else {
		goto L159
	}
L159:
	;
	v852 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 1))))
	if int32(-65) < v852 {
		goto L139
	} else {
		goto L160
	}
L160:
	;
	v855 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 1))))
	if int32(-65) < v855 {
		goto L139
	} else {
		goto L161
	}
L161:
	;
	if base.B2i32(base.Ui32(v849) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v727) <= base.Ui32(int32(-16))) != 0 {
		goto L139
	} else {
		goto L162
	}
L162:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v849))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v727)) != 0 {
		goto L139
	} else {
		goto L163
	}
L163:
	;
	v868 = int32(255)
	v870 = int32(128)
	v885 = (v849&v868^v870)<<(uint(int32(12))%32) | v727&int32(7)<<(uint(int32(18))%32) | (v852&v868^v870)<<(uint(int32(6))%32)
	v890 = v885 | (v855&v868 ^ v870)
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v892) < base.Ui32(v890) {
		v911 = v890
		goto L164
	} else {
		goto L165
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4))) = v911
	v940 = int32(4)
	goto L129
L165:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895+int32(base.Ui32(v885)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v901 == int32(0) {
		v911 = v890
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901+v890&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v911 = v909
	goto L164
L167:
	;
	v946 = v940
	goto L81
L168:
	;
	v955 = int32(-1)
	goto L170
L169:
	;
	v955 = int32(0)
	goto L170
L170:
	;
	v962 = v955
	goto L80
}

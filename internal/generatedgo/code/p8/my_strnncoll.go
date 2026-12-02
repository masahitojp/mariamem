package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncoll_ujis_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v92 int32
	_ = v92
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
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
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
	goto L4
L4:
	;
	if base.Ui32(v16) < base.Ui32(v14) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	return v193
L6:
	;
	goto L5
L7:
	;
	if v108 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L8:
	;
	v182 = v109 | int32(16711680)
	v185 = int32(1)
	goto L7
L9:
	;
	v174 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v174)
	v193 = int32(0)
	goto L6
L10:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v110 = base.I32_extend8_s(v109)
	if int32(0) <= v110 {
		goto L35
	} else {
		goto L36
	}
L11:
	;
	if base.Ui32(v18) < base.Ui32(v13) {
		v107 = v101
		v108 = v102
		goto L10
	} else {
		goto L33
	}
L12:
	;
	v101 = v26 | int32(16711680)
	v102 = int32(1)
	goto L11
L13:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v27 = base.I32_extend8_s(v26)
	if int32(0) <= v27 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v92 = int32(0)
	if base.Ui32(v13) <= base.Ui32(v18) {
		v193 = v92
		goto L6
	} else {
		goto L32
	}
L16:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 14061680, 1))))
	v101 = v30
	v102 = int32(1)
	goto L11
L17:
	;
	goto L18
L18:
	;
	v33 = v16 + int32(2)
	if base.Ui32(v14) < base.Ui32(v33) {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	if v27 == int32(-114) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	if base.Ui32(v14) < base.Ui32(v16+int32(3)) {
		goto L12
	} else {
		goto L28
	}
L21:
	;
	v101 = v57&int32(255)<<(uint(int32(8))%32) | v26<<(uint(int32(16))%32)
	v102 = int32(2)
	goto L11
L22:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v37+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v57 = v37
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32((v27+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L12
L26:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v50+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v57 = v50
	goto L21
L28:
	;
	if v27 != int32(-113) {
		goto L12
	} else {
		goto L29
	}
L29:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v71+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L12
	} else {
		goto L30
	}
L30:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if base.Ui32((v78+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L12
	} else {
		goto L31
	}
L31:
	;
	v101 = v71<<(uint(int32(8))%32) | v78 | int32(9371648)
	v102 = int32(3)
	goto L11
L32:
	;
	v107 = int32(32)
	v108 = v92
	goto L10
L33:
	;
	if l5 != 0 {
		goto L9
	} else {
		goto L34
	}
L34:
	;
	return int32(1)
L35:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 14061680, 1))))
	v182 = v113
	v185 = int32(1)
	goto L7
L36:
	;
	goto L37
L37:
	;
	v116 = v18 + int32(2)
	if base.Ui32(v13) < base.Ui32(v116) {
		goto L8
	} else {
		goto L38
	}
L38:
	;
	if v110 == int32(-114) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if base.Ui32(v13) < base.Ui32(v18+int32(3)) {
		goto L8
	} else {
		goto L47
	}
L40:
	;
	v182 = v140&int32(255)<<(uint(int32(8))%32) | v109<<(uint(int32(16))%32)
	v185 = int32(2)
	goto L7
L41:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v120+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v140 = v120
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	if base.Ui32((v110+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L39
	} else {
		goto L45
	}
L44:
	;
	goto L8
L45:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v133+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L8
	} else {
		goto L46
	}
L46:
	;
	v140 = v133
	goto L40
L47:
	;
	if v110 != int32(-113) {
		goto L8
	} else {
		goto L48
	}
L48:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v154+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L8
	} else {
		goto L49
	}
L49:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	if base.Ui32((v161+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L8
	} else {
		goto L50
	}
L50:
	;
	v182 = v154<<(uint(int32(8))%32) | v161 | int32(9371648)
	v185 = int32(3)
	goto L7
L51:
	;
	return int32(-1)
L52:
	;
	goto L53
L53:
	;
	v190 = v107 - v182
	if v190 != 0 {
		v193 = v190
		goto L6
	} else {
		goto L54
	}
L54:
	;
	v16 = v16 + v108
	v18 = v18 + v185
	goto L4
}
func F_my_strnncoll_utf32_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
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
	goto L5
L4:
	;
	return v113
L5:
	;
	if base.Ui32(v17) < base.Ui32(v15) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v109 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v109)
	v113 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if base.Ui32(v14) < base.Ui32(v19+int32(4)) {
		goto L25
	} else {
		goto L26
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if base.Ui32(v15) < base.Ui32(v17+int32(4)) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v63 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v113 = v63
		goto L4
	} else {
		goto L23
	}
L12:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v66 = v55
		v68 = v57
		goto L8
	} else {
		goto L21
	}
L13:
	;
	v55 = v28 | int32(16711680)
	v57 = int32(1)
	goto L12
L14:
	;
	if v28 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v32) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v35 = int32(4)
	if v32 != 0 {
		v55 = int32(65533)
		v57 = v35
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38<<(uint(int32(2))%32))), 18127264, 4)))
	if v41 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v55 = v38<<(uint(int32(8))%32) | v37
	v57 = v35
	goto L12
L19:
	;
	goto L20
L20:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v37<<(uint(int32(1))%32))), 0, 2))))
	v55 = v50
	v57 = v35
	goto L12
L21:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	return int32(1)
L23:
	;
	v66 = int32(32)
	v68 = v63
	goto L8
L24:
	;
	if v68 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	v98 = int32(1)
	v101 = v70 | int32(16711680)
	goto L24
L26:
	;
	if v70 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v74) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v77 = int32(4)
	if v74 != 0 {
		v98 = v77
		v101 = int32(65533)
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80<<(uint(int32(2))%32))), 18127264, 4)))
	if v83 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v98 = v77
	v101 = v80<<(uint(int32(8))%32) | v79
	goto L24
L31:
	;
	goto L32
L32:
	;
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v79<<(uint(int32(1))%32))), 0, 2))))
	v98 = v77
	v101 = v92
	goto L24
L33:
	;
	return int32(-1)
L34:
	;
	goto L35
L35:
	;
	v106 = v66 - v101
	if v106 != 0 {
		v113 = v106
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v17 = v17 + v68
	v19 = v19 + v98
	goto L5
}
func F_my_strnncoll_utf8mb4_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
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
	v17 = l1 + l2
	v19 = l1
	v21 = l3
	goto L5
L4:
	;
	return v288
L5:
	;
	if base.Ui32(v19) < base.Ui32(v17) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v284 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v284)
	v288 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v161 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v163 = v161 & int32(255)
	if int32(0) <= v161 {
		goto L41
	} else {
		goto L42
	}
L9:
	;
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v34 = v32 & int32(255)
	if int32(0) <= v32 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v152 = int32(0)
	if base.Ui32(v16) <= base.Ui32(v21) {
		v288 = v152
		goto L4
	} else {
		goto L39
	}
L12:
	;
	if base.Ui32(v21) < base.Ui32(v16) {
		v157 = v145
		v158 = v146
		goto L8
	} else {
		goto L37
	}
L13:
	;
	v37 = int32(1)
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34<<(uint(v37)%32))), 8964432, 2))))
	v145 = v37
	v146 = v40
	goto L12
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(v32) < base.Ui32(int32(-62)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v145 = int32(1)
	v146 = v34 | int32(16711680)
	goto L12
L17:
	;
	v44 = v19 + int32(2)
	if base.Ui32(v17) < base.Ui32(v44) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v32) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v68 = v19 + int32(3)
	if base.Ui32(v17) < base.Ui32(v68) {
		goto L16
	} else {
		goto L22
	}
L20:
	;
	v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v48 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32&int32(28))), 18127264, 4)))
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+(v48&int32(63)|v32<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v145 = int32(2)
	v146 = v64
	goto L12
L22:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v32) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if base.Ui32(v17) < base.Ui32(v19+int32(4)) {
		goto L16
	} else {
		goto L29
	}
L24:
	;
	v72 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v72 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if int32(-65) < v75 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	if base.B2i32(base.Ui32(v72) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v32) <= base.Ui32(int32(-32))) != 0 {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v87 = int32(63)
	v89 = int32(6)
	v91 = v34<<(uint(int32(12))%32)&int32(61440) | v72&v87<<(uint(v89)%32)
	v94 = v91 | v75&v87
	v95 = int32(3)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v91)>>(uint(v89)%32))&int32(1020))), 18127264, 4)))
	if v100 == int32(0) {
		v145 = v95
		v146 = v94
		goto L12
	} else {
		goto L28
	}
L28:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v94&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v145 = v95
	v146 = v108
	goto L12
L29:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v32) {
		goto L16
	} else {
		goto L30
	}
L30:
	;
	v116 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v116 {
		goto L16
	} else {
		goto L31
	}
L31:
	;
	v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if int32(-65) < v119 {
		goto L16
	} else {
		goto L32
	}
L32:
	;
	v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if int32(-65) < v122 {
		goto L16
	} else {
		goto L33
	}
L33:
	;
	if base.B2i32(base.Ui32(v116) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v32) <= base.Ui32(int32(-16))) != 0 {
		goto L16
	} else {
		goto L34
	}
L34:
	;
	v130 = int32(4)
	v131 = int32(65533)
	if base.Ui32(v32) < base.Ui32(int32(-12)) {
		v145 = v130
		v146 = v131
		goto L12
	} else {
		goto L35
	}
L35:
	;
	if base.Ui32(v116) < base.Ui32(int32(-112)) {
		v145 = v130
		v146 = v131
		goto L12
	} else {
		goto L36
	}
L36:
	;
	goto L16
L37:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	return int32(1)
L39:
	;
	v157 = v152
	v158 = int32(32)
	goto L8
L40:
	;
	if v157 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L41:
	;
	v166 = int32(1)
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(v166)%32))), 8964432, 2))))
	v272 = v169
	v274 = v166
	goto L40
L42:
	;
	goto L43
L43:
	;
	if base.Ui32(v161) < base.Ui32(int32(-62)) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v272 = v163 | int32(16711680)
	v274 = int32(1)
	goto L40
L45:
	;
	v173 = v21 + int32(2)
	if base.Ui32(v16) < base.Ui32(v173) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v161) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v197 = v21 + int32(3)
	if base.Ui32(v16) < base.Ui32(v197) {
		goto L44
	} else {
		goto L50
	}
L48:
	;
	v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v177 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161&int32(28))), 18127264, 4)))
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+(v177&int32(63)|v161<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v272 = v193
	v274 = int32(2)
	goto L40
L50:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v161) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	if base.Ui32(v16) < base.Ui32(v21+int32(4)) {
		goto L44
	} else {
		goto L57
	}
L52:
	;
	v201 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v201 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v204 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if int32(-65) < v204 {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	if base.B2i32(base.Ui32(v201) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v161) <= base.Ui32(int32(-32))) != 0 {
		goto L51
	} else {
		goto L55
	}
L55:
	;
	v216 = int32(63)
	v218 = int32(6)
	v220 = v163<<(uint(int32(12))%32)&int32(61440) | v201&v216<<(uint(v218)%32)
	v223 = v220 | v204&v216
	v224 = int32(3)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v220)>>(uint(v218)%32))&int32(1020))), 18127264, 4)))
	if v229 == int32(0) {
		v272 = v223
		v274 = v224
		goto L40
	} else {
		goto L56
	}
L56:
	;
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v223&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v272 = v237
	v274 = v224
	goto L40
L57:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v161) {
		goto L44
	} else {
		goto L58
	}
L58:
	;
	v245 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v245 {
		goto L44
	} else {
		goto L59
	}
L59:
	;
	v248 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if int32(-65) < v248 {
		goto L44
	} else {
		goto L60
	}
L60:
	;
	v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	if int32(-65) < v251 {
		goto L44
	} else {
		goto L61
	}
L61:
	;
	if base.B2i32(base.Ui32(v245) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v161) <= base.Ui32(int32(-16))) != 0 {
		goto L44
	} else {
		goto L62
	}
L62:
	;
	v259 = int32(4)
	v260 = int32(65533)
	if base.Ui32(v161) < base.Ui32(int32(-12)) {
		v272 = v260
		v274 = v259
		goto L40
	} else {
		goto L63
	}
L63:
	;
	if base.Ui32(v245) < base.Ui32(int32(-112)) {
		v272 = v260
		v274 = v259
		goto L40
	} else {
		goto L64
	}
L64:
	;
	goto L44
L65:
	;
	return int32(-1)
L66:
	;
	goto L67
L67:
	;
	v281 = v158 - v272
	if v281 != 0 {
		v288 = v281
		goto L4
	} else {
		goto L68
	}
L68:
	;
	v19 = v19 + v157
	v21 = v21 + v274
	goto L5
}
func F_my_strnncoll_win1250ch(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v88 int32
	_ = v88
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v221 int32
	_ = v221
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v258 int32
	_ = v258
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v315 int32
	_ = v315
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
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
	v25 = l2
	goto L3
L3:
	;
	v26 = int32(1)
	v36 = l1
	v37 = l3
	v39 = v7
	v41 = v7
	v42 = v7
	goto L8
L4:
	;
	v24 = l2
	goto L6
L5:
	;
	v24 = l4
	goto L6
L6:
	;
	v25 = v24
	goto L3
L7:
	;
	return v207 - v397
L8:
	;
	if v25 <= v36-l1 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v397 = int32(0)
	goto L7
L10:
	;
	if l4 <= v37-l3 {
		goto L39
	} else {
		goto L40
	}
L11:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v70)), 0, 1))))
	if v72 != int32(255) {
		v175 = v72
		v181 = v66
		v184 = v39
		goto L20
	} else {
		goto L21
	}
L12:
	;
	v52 = int32(0)
	if v25 <= v52 {
		v205 = v36
		v207 = v52
		v208 = v39
		v210 = v41
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if v41 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	if v41 != 0 {
		v205 = v36
		v207 = v52
		v208 = v39
		v210 = v41
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v66 = l1
	v67 = int32(5)
	v68 = int32(1)
	v69 = int32(13779216)
	goto L11
L17:
	;
	v66 = v36
	v67 = int32(4)
	v68 = int32(0)
	v69 = int32(13778960)
	goto L11
L18:
	;
	goto L19
L19:
	;
	v66 = v36
	v67 = int32(5)
	v68 = int32(1)
	v69 = int32(13779216)
	goto L11
L20:
	;
	v205 = v181 + int32(1)
	v207 = v175 & int32(255)
	v208 = v184
	v210 = v68
	goto L10
L21:
	;
	if v25 <= v66-l1 {
		v155 = v66
		v158 = v39
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158<<(uint(int32(3))%32)|v67)), 13779472, 1))))
	v175 = v174
	v181 = v155 - int32(1)
	v184 = v158
	goto L20
L23:
	;
	v88 = int32(0)
	goto L24
L24:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88<<(uint(int32(3))%32))), 13779472, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v102 == int32(0) {
		v155 = v66
		v158 = v88
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v175 = int32(255)
	v181 = v66
	v184 = v145
	goto L20
L26:
	;
	v108 = int32(0)
	v118 = v102
	goto L28
L27:
	;
	v145 = v88 + int32(1)
	if v145 != int32(40) {
		v88 = v145
		goto L24
	} else {
		goto L36
	}
L28:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v66)), 0, 1))))
	if v118 != v129 {
		goto L27
	} else {
		goto L30
	}
L29:
	;
	if v134 != 0 {
		goto L27
	} else {
		goto L35
	}
L30:
	;
	v132 = v108 + int32(1)
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+(v101+int32(1)))), 0, 1))))
	if v134 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if v108+(v66+(v26-l1)) < v25 {
		v108 = v132
		v118 = v134
		goto L28
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L29
L34:
	;
	goto L33
L35:
	;
	v155 = v66 + v132
	v158 = v88
	goto L22
L36:
	;
	goto L25
L37:
	;
	if v369 != v207 {
		goto L64
	} else {
		goto L65
	}
L38:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v240)), 0, 1))))
	if v242 != int32(255) {
		v345 = v242
		v352 = v236
		v354 = v208
		goto L47
	} else {
		goto L48
	}
L39:
	;
	v221 = int32(0)
	if l4 <= v221 {
		v369 = v221
		v376 = v37
		v378 = v208
		v381 = v42
		goto L37
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	if v42 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	if v42 != 0 {
		v369 = v221
		v376 = v37
		v378 = v208
		v381 = v42
		goto L37
	} else {
		goto L43
	}
L43:
	;
	v236 = l3
	v237 = int32(1)
	v238 = int32(5)
	v239 = int32(13779216)
	goto L38
L44:
	;
	v236 = v37
	v237 = int32(0)
	v238 = int32(4)
	v239 = int32(13778960)
	goto L38
L45:
	;
	goto L46
L46:
	;
	v236 = v37
	v237 = int32(1)
	v238 = int32(5)
	v239 = int32(13779216)
	goto L38
L47:
	;
	v369 = v345 & int32(255)
	v376 = v352 + int32(1)
	v378 = v354
	v381 = v237
	goto L37
L48:
	;
	if l4 <= v236-l3 {
		v326 = v236
		v328 = v208
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328<<(uint(int32(3))%32)|v238)), 13779472, 1))))
	v345 = v344
	v352 = v326 - int32(1)
	v354 = v328
	goto L47
L50:
	;
	v258 = int32(0)
	goto L51
L51:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258<<(uint(int32(3))%32))), 13779472, 4)))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
	if v272 == int32(0) {
		v326 = v236
		v328 = v258
		goto L49
	} else {
		goto L53
	}
L52:
	;
	v345 = int32(255)
	v352 = v236
	v354 = v315
	goto L47
L53:
	;
	v278 = int32(0)
	v288 = v272
	goto L55
L54:
	;
	v315 = v258 + int32(1)
	if v315 != int32(40) {
		v258 = v315
		goto L51
	} else {
		goto L63
	}
L55:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v236)), 0, 1))))
	if v288 != v299 {
		goto L54
	} else {
		goto L57
	}
L56:
	;
	if v304 != 0 {
		goto L54
	} else {
		goto L62
	}
L57:
	;
	v302 = v278 + int32(1)
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+(v271+int32(1)))), 0, 1))))
	if v304 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	if v278+(v236+(v26-l3)) < l4 {
		v278 = v302
		v288 = v304
		goto L55
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L56
L61:
	;
	goto L60
L62:
	;
	v326 = v236 + v302
	v328 = v258
	goto L49
L63:
	;
	goto L52
L64:
	;
	if l5 == int32(0) {
		v397 = v369
		goto L7
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if v207 != 0 {
		v36 = v205
		v37 = v376
		v39 = v378
		v41 = v210
		v42 = v381
		goto L8
	} else {
		goto L68
	}
L67:
	;
	v392 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v392)
	return v207 - v369
L68:
	;
	goto L9
}

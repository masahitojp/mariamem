package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__29__num_getIcE17__stage2_int_loopEciPcRS2_RjcRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSD_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v13 != l2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v245 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v245
	return v245
L2:
	;
	if l0 != l5 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v16 = l0 & int32(255)
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 24, 1))))
	if v16 == v17 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v23 = int32(43)
	goto L6
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 25, 1))))
	if v16 != v20 {
		goto L2
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v13 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v23)
	goto L1
L7:
	;
	v23 = int32(45)
	goto L6
L8:
	;
	return v239
L9:
	;
	v48 = int32(-1)
	v49 = int32(26)
	if l9&int32(3) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if v31 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v34 = v30
	goto L13
L12:
	;
	v34 = v31
	goto L13
L13:
	;
	if v34 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
	if int32(159) < v38-l7 {
		v239 = int32(0)
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v38 + int32(4)
	goto L1
L16:
	;
	if v196 != 0 {
		goto L50
	} else {
		goto L51
	}
L17:
	;
	v196 = int32(0)
	goto L16
L18:
	;
	v174 = v166
	v175 = v167
	goto L44
L19:
	;
	if v121 == int32(0) {
		goto L17
	} else {
		goto L35
	}
L20:
	;
	v119 = l9
	v120 = v49
	v121 = int32(1)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 1))))
	if v61 == l0&int32(255) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v166 = l9
	v167 = v49
	goto L18
L24:
	;
	goto L25
L25:
	;
	v66 = int32(25)
	v70 = l9 + int32(1)
	if v70&int32(3) == int32(0) {
		v119 = v70
		v120 = v66
		v121 = int32(1)
		goto L19
	} else {
		goto L26
	}
L26:
	;
	goto L27
L27:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v77 == l0&int32(255) {
		v166 = v70
		v167 = v66
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v82 = int32(24)
	v86 = l9 + int32(2)
	if v86&int32(3) == int32(0) {
		v119 = v86
		v120 = v82
		v121 = int32(1)
		goto L19
	} else {
		goto L29
	}
L29:
	;
	goto L30
L30:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v93 == l0&int32(255) {
		v166 = v86
		v167 = v82
		goto L18
	} else {
		goto L31
	}
L31:
	;
	v97 = int32(3)
	v98 = int32(23)
	v102 = l9 + v97
	if v102&v97 == int32(0) {
		v119 = v102
		v120 = v98
		v121 = int32(1)
		goto L19
	} else {
		goto L32
	}
L32:
	;
	goto L33
L33:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v109 == l0&int32(255) {
		v166 = v102
		v167 = v98
		goto L18
	} else {
		goto L34
	}
L34:
	;
	v119 = l9 + int32(4)
	v120 = int32(22)
	v121 = int32(1)
	goto L19
L35:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v124 == l0&int32(255) {
		v158 = v119
		v159 = v120
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if v159 == int32(0) {
		goto L17
	} else {
		goto L43
	}
L37:
	;
	if base.Ui32(v120) < base.Ui32(int32(4)) {
		v158 = v119
		v159 = v120
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v137 = v119
	v138 = v120
	goto L39
L39:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v142 = v141 ^ l0&int32(255)*int32(16843009)
	v145 = int32(-2139062144)
	if (int32(16843008)-v142|v142)&v145 != v145 {
		v166 = v137
		v167 = v138
		goto L18
	} else {
		goto L41
	}
L40:
	;
	v158 = v150
	v159 = v152
	goto L36
L41:
	;
	v149 = int32(4)
	v150 = v137 + v149
	v152 = v138 - v149
	if base.Ui32(int32(3)) < base.Ui32(v152) {
		v137 = v150
		v138 = v152
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v166 = v158
	v167 = v159
	goto L18
L44:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if l0&int32(255) == v177 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L17
L46:
	;
	v196 = v174
	goto L16
L47:
	;
	goto L48
L48:
	;
	v179 = int32(1)
	v182 = v175 - v179
	if v182 != 0 {
		v174 = v174 + v179
		v175 = v182
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	v199 = v196
	goto L52
L51:
	;
	v199 = l9 + int32(26)
	goto L52
L52:
	;
	v200 = v199 - l9
	if int32(23) < v200 {
		v239 = v48
		goto L8
	} else {
		goto L53
	}
L53:
	;
	switch l1 - int32(8) {
	case 0, 2:
		goto L55
	default:
		goto L54
	case 8:
		goto L56
	}
L54:
	;
	v226 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v13 + v226
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(16501840))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v231)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 + v226
	v239 = int32(0)
	goto L8
L55:
	;
	if l1 <= v200 {
		v239 = v48
		goto L8
	} else {
		goto L61
	}
L56:
	;
	if v200 < int32(22) {
		goto L54
	} else {
		goto L57
	}
L57:
	;
	if l2 == v13 {
		v239 = v48
		goto L8
	} else {
		goto L58
	}
L58:
	;
	if int32(2) < v13-l2 {
		v239 = v48
		goto L8
	} else {
		goto L59
	}
L59:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13-int32(1))), 0, 1))))
	if v213 != int32(48) {
		v239 = v48
		goto L8
	} else {
		goto L60
	}
L60:
	;
	v216 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v13 + int32(1)
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 16501840, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v221)
	return v216
L61:
	;
	goto L54
}

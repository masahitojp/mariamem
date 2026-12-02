package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncoll_utf16_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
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
	return v136
L5:
	;
	if base.Ui32(v17) < base.Ui32(v15) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v132 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v132)
	v136 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v84 = v19 + int32(2)
	if base.Ui32(v14) < base.Ui32(v84) {
		goto L26
	} else {
		goto L27
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v30 = v17 + int32(2)
	if base.Ui32(v15) < base.Ui32(v30) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v75 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v136 = v75
		goto L4
	} else {
		goto L24
	}
L12:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v78 = v70
		v80 = v68
		goto L8
	} else {
		goto L22
	}
L13:
	;
	v68 = int32(1)
	v70 = v28 | int32(16711680)
	goto L12
L14:
	;
	if v28&int32(248) != int32(216) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v37 = int32(2)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28<<(uint(v37)%32))), 18127264, 4)))
	if v43 == int32(0) {
		v68 = v37
		v70 = v28<<(uint(int32(8))%32) | v36
		goto L12
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(4)) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v36<<(uint(int32(1))%32))), 0, 2))))
	v68 = v37
	v70 = v49
	goto L12
L19:
	;
	if v28&int32(220) != int32(216) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v57&int32(252) != int32(220) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v68 = int32(4)
	v70 = int32(65533)
	goto L12
L22:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L23
	}
L23:
	;
	return int32(1)
L24:
	;
	v78 = int32(32)
	v80 = v75
	goto L8
L25:
	;
	if v80 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L26:
	;
	v121 = int32(1)
	v124 = v82 | int32(16711680)
	goto L25
L27:
	;
	if v82&int32(248) != int32(216) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v91 = int32(2)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82<<(uint(v91)%32))), 18127264, 4)))
	if v97 == int32(0) {
		v121 = v91
		v124 = v82<<(uint(int32(8))%32) | v90
		goto L25
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(4)) {
		goto L26
	} else {
		goto L32
	}
L31:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v90<<(uint(int32(1))%32))), 0, 2))))
	v121 = v91
	v124 = v103
	goto L25
L32:
	;
	if v82&int32(220) != int32(216) {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v111&int32(252) != int32(220) {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	v121 = int32(4)
	v124 = int32(65533)
	goto L25
L35:
	;
	return int32(-1)
L36:
	;
	goto L37
L37:
	;
	v129 = v78 - v124
	if v129 != 0 {
		v136 = v129
		goto L4
	} else {
		goto L38
	}
L38:
	;
	v17 = v17 + v80
	v19 = v19 + v121
	goto L5
}
func F_my_strnncoll_utf32_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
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
	return v91
L5:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v87 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v87)
	v91 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if base.Ui32(v12) < base.Ui32(v17+int32(4)) {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if base.Ui32(v13) < base.Ui32(v15+int32(4)) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v51 = int32(0)
	if base.Ui32(v12) <= base.Ui32(v17) {
		v91 = v51
		goto L4
	} else {
		goto L19
	}
L12:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v55 = v46
		v56 = v45
		goto L8
	} else {
		goto L17
	}
L13:
	;
	v45 = v24 | int32(16711680)
	v46 = int32(1)
	goto L12
L14:
	;
	if v24 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v28) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
	v45 = v31 | (v32<<(uint(int32(8))%32) | v28<<(uint(int32(16))%32))
	v46 = int32(4)
	goto L12
L17:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	return int32(1)
L19:
	;
	v55 = v51
	v56 = int32(32)
	goto L8
L20:
	;
	if v55 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v78 = v57 | int32(16711680)
	v79 = int32(1)
	goto L20
L22:
	;
	if v57 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v61) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))))
	v78 = v64 | (v65<<(uint(int32(8))%32) | v61<<(uint(int32(16))%32))
	v79 = int32(4)
	goto L20
L25:
	;
	return int32(-1)
L26:
	;
	goto L27
L27:
	;
	v84 = v56 - v78
	if v84 != 0 {
		v91 = v84
		goto L4
	} else {
		goto L28
	}
L28:
	;
	v15 = v15 + v55
	v17 = v79 + v17
	goto L5
}
func F_my_strnncoll_utf8mb3_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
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
	return v222
L5:
	;
	if base.Ui32(v17) < base.Ui32(v15) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v218 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v218)
	v222 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v127 = v125 & int32(255)
	if int32(0) <= v125 {
		goto L32
	} else {
		goto L33
	}
L9:
	;
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v30 = v28 & int32(255)
	if int32(0) <= v28 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v118 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v222 = v118
		goto L4
	} else {
		goto L30
	}
L12:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v123 = v112
		v124 = v113
		goto L8
	} else {
		goto L28
	}
L13:
	;
	v33 = int32(1)
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(v33)%32))), 8964432, 2))))
	v112 = v33
	v113 = v36
	goto L12
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(v28) < base.Ui32(int32(-62)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v112 = int32(1)
	v113 = v30 | int32(16711680)
	goto L12
L17:
	;
	v40 = v17 + int32(2)
	if base.Ui32(v15) < base.Ui32(v40) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v28) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(3)) {
		goto L16
	} else {
		goto L22
	}
L20:
	;
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v44 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28&int32(28))), 18127264, 4)))
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+(v44&int32(63)|v28<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v112 = int32(2)
	v113 = v60
	goto L12
L22:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v28) {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v68 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if int32(-65) < v71 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	if base.B2i32(base.Ui32(v68) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v28) <= base.Ui32(int32(-32))) != 0 {
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v83 = int32(63)
	v85 = int32(6)
	v87 = v30<<(uint(int32(12))%32)&int32(61440) | v68&v83<<(uint(v85)%32)
	v90 = v87 | v71&v83
	v91 = int32(3)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v87)>>(uint(v85)%32))&int32(1020))), 18127264, 4)))
	if v96 == int32(0) {
		v112 = v91
		v113 = v90
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v90&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v112 = v91
	v113 = v104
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
	v123 = v118
	v124 = int32(32)
	goto L8
L31:
	;
	if v123 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L32:
	;
	v130 = int32(1)
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127<<(uint(v130)%32))), 8964432, 2))))
	v208 = v133
	v209 = v130
	goto L31
L33:
	;
	goto L34
L34:
	;
	if base.Ui32(v125) < base.Ui32(int32(-62)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v208 = v127 | int32(16711680)
	v209 = int32(1)
	goto L31
L36:
	;
	v137 = v19 + int32(2)
	if base.Ui32(v14) < base.Ui32(v137) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v125) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(3)) {
		goto L35
	} else {
		goto L41
	}
L39:
	;
	v141 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v141 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125&int32(28))), 18127264, 4)))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+(v141&int32(63)|v125<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v208 = v157
	v209 = int32(2)
	goto L31
L41:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v125) {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	v165 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v165 {
		goto L35
	} else {
		goto L43
	}
L43:
	;
	v168 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if int32(-65) < v168 {
		goto L35
	} else {
		goto L44
	}
L44:
	;
	if base.B2i32(base.Ui32(v165) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v125) <= base.Ui32(int32(-32))) != 0 {
		goto L35
	} else {
		goto L45
	}
L45:
	;
	v180 = int32(63)
	v182 = int32(6)
	v184 = v127<<(uint(int32(12))%32)&int32(61440) | v165&v180<<(uint(v182)%32)
	v187 = v184 | v168&v180
	v188 = int32(3)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v184)>>(uint(v182)%32))&int32(1020))), 18127264, 4)))
	if v193 == int32(0) {
		v208 = v187
		v209 = v188
		goto L31
	} else {
		goto L46
	}
L46:
	;
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+v187&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v208 = v201
	v209 = v188
	goto L31
L47:
	;
	return int32(-1)
L48:
	;
	goto L49
L49:
	;
	v215 = v124 - v208
	if v215 != 0 {
		v222 = v215
		goto L4
	} else {
		goto L50
	}
L50:
	;
	v17 = v17 + v123
	v19 = v19 + v209
	goto L5
}

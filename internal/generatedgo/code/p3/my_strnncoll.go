package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncoll_8bit_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	v8 = base.B2i32(base.Ui32(l2) < base.Ui32(l4))
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(base.Ui32(l4) <= base.Ui32(l2)))
	return v8
L2:
	;
	if v34 == int32(0) {
		goto L1
	} else {
		goto L23
	}
L3:
	;
	v9 = l2
	goto L5
L4:
	;
	v9 = l4
	goto L5
L5:
	;
	if v9 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v10 = int32(0)
	if v9 == v10 {
		v34 = v10
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	if l5 != 0 {
		goto L1
	} else {
		goto L22
	}
L9:
	;
	if l5 != 0 {
		goto L2
	} else {
		goto L18
	}
L10:
	;
	goto L9
L11:
	;
	v15 = l1
	v16 = l3
	v17 = v9
	goto L12
L12:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v21 == v22 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v34 = v21 - v22
	goto L10
L14:
	;
	v24 = int32(1)
	v29 = v17 - v24
	if v29 != 0 {
		v15 = v15 + v24
		v16 = v16 + v24
		v17 = v29
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v34 = v10
	goto L10
L18:
	;
	if v34 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v38 = v34
	goto L21
L20:
	;
	v38 = l2 - l4
	goto L21
L21:
	;
	return v38
L22:
	;
	return l2 - l4
L23:
	;
	v44 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v44)
	return v34
}
func F_my_strnncoll_ucs2_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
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
	return v100
L5:
	;
	if base.Ui32(v17) < base.Ui32(v15) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v96 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v96)
	v100 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if base.Ui32(v19+int32(2)) <= base.Ui32(v14) {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if base.Ui32(v17+int32(2)) <= base.Ui32(v15) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v57 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v100 = v57
		goto L4
	} else {
		goto L19
	}
L12:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v60 = v52
		v62 = v50
		goto L8
	} else {
		goto L17
	}
L13:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v33 = int32(2)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28<<(uint(v33)%32))), 18129440, 4)))
	if v39 == int32(0) {
		v50 = v33
		v52 = v28<<(uint(int32(8))%32) | v32
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v50 = int32(1)
	v52 = v28 | int32(16711680)
	goto L12
L16:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v32<<(uint(int32(1))%32))), 0, 2))))
	v50 = v33
	v52 = v45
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
	v60 = int32(32)
	v62 = v57
	goto L8
L20:
	;
	if v62 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v69 = int32(2)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64<<(uint(v69)%32))), 18129440, 4)))
	if v75 == int32(0) {
		v85 = v69
		v88 = v64<<(uint(int32(8))%32) | v68
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v85 = int32(1)
	v88 = v64 | int32(16711680)
	goto L20
L24:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v68<<(uint(int32(1))%32))), 0, 2))))
	v85 = v69
	v88 = v81
	goto L20
L25:
	;
	return int32(-1)
L26:
	;
	goto L27
L27:
	;
	v93 = v60 - v88
	if v93 != 0 {
		v100 = v93
		goto L4
	} else {
		goto L28
	}
L28:
	;
	v17 = v17 + v62
	v19 = v19 + v85
	goto L5
}
func F_my_strnncoll_ucs2_general_mysql500_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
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
	return v100
L5:
	;
	if base.Ui32(v17) < base.Ui32(v15) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v96 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v96)
	v100 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if base.Ui32(v19+int32(2)) <= base.Ui32(v14) {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if base.Ui32(v17+int32(2)) <= base.Ui32(v15) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v57 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v100 = v57
		goto L4
	} else {
		goto L19
	}
L12:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v60 = v52
		v62 = v50
		goto L8
	} else {
		goto L17
	}
L13:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v33 = int32(2)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28<<(uint(v33)%32))), 18130464, 4)))
	if v39 == int32(0) {
		v50 = v33
		v52 = v28<<(uint(int32(8))%32) | v32
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v50 = int32(1)
	v52 = v28 | int32(16711680)
	goto L12
L16:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v32<<(uint(int32(1))%32))), 0, 2))))
	v50 = v33
	v52 = v45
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
	v60 = int32(32)
	v62 = v57
	goto L8
L20:
	;
	if v62 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v69 = int32(2)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64<<(uint(v69)%32))), 18130464, 4)))
	if v75 == int32(0) {
		v85 = v69
		v88 = v64<<(uint(int32(8))%32) | v68
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v85 = int32(1)
	v88 = v64 | int32(16711680)
	goto L20
L24:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v68<<(uint(int32(1))%32))), 0, 2))))
	v85 = v69
	v88 = v81
	goto L20
L25:
	;
	return int32(-1)
L26:
	;
	goto L27
L27:
	;
	v93 = v60 - v88
	if v93 != 0 {
		v100 = v93
		goto L4
	} else {
		goto L28
	}
L28:
	;
	v17 = v17 + v62
	v19 = v19 + v85
	goto L5
}
func F_my_strnncoll_utf8mb3_general_mysql500_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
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
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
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
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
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
	var v207 int32
	_ = v207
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
		v121 = v110
		v123 = v112
		goto L8
	} else {
		goto L28
	}
L13:
	;
	v33 = int32(1)
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(v33)%32))), 8973232, 2))))
	v110 = v36
	v112 = v33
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
	v110 = v30 | int32(16711680)
	v112 = int32(1)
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
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28&int32(28))), 18130464, 4)))
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+(v44&int32(63)|v28<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v110 = v60
	v112 = int32(2)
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
	v79 = int32(63)
	v81 = int32(6)
	v87 = v68&v79<<(uint(v81)%32) | v28&int32(15)<<(uint(int32(12))%32)
	v90 = v87 | v71&v79
	v91 = int32(3)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v87)>>(uint(v81)%32))&int32(1020))), 18130464, 4)))
	if v96 == int32(0) {
		v110 = v90
		v112 = v91
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v90&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v110 = v104
	v112 = v91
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
	v121 = int32(32)
	v123 = v118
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
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127<<(uint(v130)%32))), 8973232, 2))))
	v207 = v133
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
	v207 = v127 | int32(16711680)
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
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125&int32(28))), 18130464, 4)))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+(v141&int32(63)|v125<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v207 = v157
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
	v176 = int32(63)
	v178 = int32(6)
	v184 = v165&v176<<(uint(v178)%32) | v125&int32(15)<<(uint(int32(12))%32)
	v187 = v184 | v168&v176
	v188 = int32(3)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v184)>>(uint(v178)%32))&int32(1020))), 18130464, 4)))
	if v193 == int32(0) {
		v207 = v187
		v209 = v188
		goto L31
	} else {
		goto L46
	}
L46:
	;
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+v187&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v207 = v201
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
	v215 = v121 - v207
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

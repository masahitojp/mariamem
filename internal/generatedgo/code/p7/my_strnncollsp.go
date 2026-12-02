package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_8bit_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = l2
	goto L3
L2:
	;
	v7 = l4
	goto L3
L3:
	;
	if v7 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v8 = int32(0)
	if v7 == v8 {
		v32 = v8
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	return l2 - l4
L7:
	;
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L8:
	;
	goto L7
L9:
	;
	v13 = l1
	v14 = l3
	v15 = v7
	goto L10
L10:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if v19 == v20 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v32 = v19 - v20
	goto L8
L12:
	;
	v22 = int32(1)
	v27 = v15 - v22
	if v27 != 0 {
		v13 = v13 + v22
		v14 = v14 + v22
		v15 = v27
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	v32 = v8
	goto L8
L16:
	;
	v36 = v32
	goto L18
L17:
	;
	v36 = l2 - l4
	goto L18
L18:
	;
	return v36
}
func F_my_strnncollsp_nchars_gb2312_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	if l5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v15 = l3 + l4
	v16 = l1 + l2
	v18 = l1
	v20 = l3
	v22 = l5
	goto L4
L4:
	;
	v27 = int32(32)
	v30 = base.B2i32(base.Ui32(v16) <= base.Ui32(v18))
	if base.Ui32(v16) <= base.Ui32(v18) {
		v63 = v27
		v64 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v111
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v98 = v27
		v100 = int32(0)
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v32 = base.I32_extend8_s(v31)
	if int32(0) <= v32 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v63 = v60
	v64 = int32(1)
	goto L6
L9:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 15302928, 1))))
	v60 = v35
	goto L8
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v60 = v31 | int32(65280)
	goto L8
L13:
	;
	if base.Ui32(int32(86)) < base.Ui32((v32+int32(95))&int32(255)) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v45+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v63 = v31<<(uint(int32(8))%32) | v45
	v64 = int32(2)
	goto L6
L16:
	;
	v101 = v63 - v98
	if v101 != 0 {
		v111 = v101
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v68 = base.I32_extend8_s(v67)
	if int32(0) <= v68 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v98 = v96
	v100 = int32(1)
	goto L16
L19:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 15302928, 1))))
	v96 = v71
	goto L18
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v96 = v67 | int32(65280)
	goto L18
L23:
	;
	if base.Ui32(int32(86)) < base.Ui32((v68+int32(95))&int32(255)) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if base.Ui32((v81+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v98 = v67<<(uint(int32(8))%32) | v81
	v100 = int32(2)
	goto L16
L26:
	;
	goto L5
L27:
	;
	v102 = int32(0)
	if v30&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v111 = v102
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v108 = v22 - int32(1)
	if v108 != 0 {
		v18 = v64 + v18
		v20 = v20 + v100
		v22 = v108
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v111 = v102
	goto L26
}
func F_my_strnncollsp_nchars_utf32_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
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
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	if l5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v17 = l3 + l4
	v18 = l1 + l2
	v20 = l1
	v22 = l3
	v24 = l5
	goto L4
L4:
	;
	v31 = int32(0)
	v32 = int32(32)
	v35 = base.B2i32(base.Ui32(v18) <= base.Ui32(v20))
	if base.Ui32(v18) <= base.Ui32(v20) {
		v65 = v31
		v67 = v32
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v109
L6:
	;
	if base.Ui32(v17) <= base.Ui32(v22) {
		v96 = v32
		v98 = v31
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if base.Ui32(v18) < base.Ui32(v20+int32(4)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v65 = int32(1)
	v67 = v36 | int32(16711680)
	goto L6
L9:
	;
	if v36 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v40) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v43 = int32(4)
	if v40 != 0 {
		v65 = v43
		v67 = int32(65533)
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46<<(uint(int32(2))%32))), 18127264, 4)))
	if v49 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v65 = v43
	v67 = v46<<(uint(int32(8))%32) | v45
	goto L6
L14:
	;
	goto L15
L15:
	;
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v45<<(uint(int32(1))%32))), 0, 2))))
	v65 = v43
	v67 = v58
	goto L6
L16:
	;
	v100 = v67 - v96
	if v100 != 0 {
		v109 = v100
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if base.Ui32(v17) < base.Ui32(v22+int32(4)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v96 = v69 | int32(16711680)
	v98 = int32(1)
	goto L16
L19:
	;
	if v69 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v73) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v76 = int32(4)
	if v73 != 0 {
		v96 = int32(65533)
		v98 = v76
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 3, 1))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 1))))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79<<(uint(int32(2))%32))), 18127264, 4)))
	if v82 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v96 = v79<<(uint(int32(8))%32) | v78
	v98 = v76
	goto L16
L24:
	;
	goto L25
L25:
	;
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v78<<(uint(int32(1))%32))), 0, 2))))
	v96 = v91
	v98 = v76
	goto L16
L26:
	;
	goto L5
L27:
	;
	v101 = int32(0)
	if v35&base.B2i32(base.Ui32(v17) <= base.Ui32(v22)) != 0 {
		v109 = v101
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v107 = v24 - int32(1)
	if v107 != 0 {
		v20 = v20 + v65
		v22 = v22 + v98
		v24 = v107
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v109 = v101
	goto L26
}
func F_my_strnncollsp_nchars_utf8mb3_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	if l5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v20 = l3 + l4
	v21 = l1 + l2
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	v27 = l1
	v29 = l3
	v31 = l5
	goto L4
L4:
	;
	v41 = int32(32)
	v44 = base.B2i32(base.Ui32(v21) <= base.Ui32(v27))
	if base.Ui32(v21) <= base.Ui32(v27) {
		v142 = v41
		v144 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v259
L6:
	;
	if base.Ui32(v20) <= base.Ui32(v29) {
		v244 = int32(0)
		v245 = v41
		goto L28
	} else {
		goto L29
	}
L7:
	;
	v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v47 = v45 & int32(255)
	if int32(0) <= v45 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v50 = int32(1)
	if base.Ui32(v25) < base.Ui32(v47) {
		v142 = v47
		v144 = v50
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(v45) < base.Ui32(int32(-62)) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v52 == int32(0) {
		v142 = v47
		v144 = v50
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v47<<(uint(int32(3))%32))), 0, 4)))
	v142 = v58
	v144 = v50
	goto L6
L13:
	;
	v142 = v47 | int32(16711680)
	v144 = int32(1)
	goto L6
L14:
	;
	v62 = v27 + int32(2)
	if base.Ui32(v21) < base.Ui32(v62) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v45) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(v21) < base.Ui32(v27+int32(3)) {
		goto L13
	} else {
		goto L21
	}
L17:
	;
	v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))))
	if int32(-65) < v66 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v69 = int32(2)
	v73 = v45 & int32(31)
	v76 = v66&int32(63) | v73<<(uint(int32(6))%32)
	if base.Ui32(v25) < base.Ui32(v76) {
		v142 = v76
		v144 = v69
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v73&int32(28))), 0, 4)))
	if v81 == int32(0) {
		v142 = v76
		v144 = v69
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v76&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v142 = v89
	v144 = v69
	goto L6
L21:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v45) {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v96 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))))
	if int32(-65) < v96 {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if int32(-65) < v99 {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	if base.B2i32(base.Ui32(v96) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v45) <= base.Ui32(int32(-32))) != 0 {
		goto L13
	} else {
		goto L25
	}
L25:
	;
	v107 = int32(3)
	v108 = int32(63)
	v116 = v96&v108<<(uint(int32(6))%32) | v45&int32(15)<<(uint(int32(12))%32)
	v119 = v116 | v99&v108
	if base.Ui32(v25) < base.Ui32(v119) {
		v142 = v119
		v144 = v107
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(base.Ui32(v116)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v126 == int32(0) {
		v142 = v119
		v144 = v107
		goto L6
	} else {
		goto L27
	}
L27:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v119&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v142 = v134
	v144 = v107
	goto L6
L28:
	;
	v249 = v142 - v245
	if v249 != 0 {
		v259 = v249
		goto L50
	} else {
		goto L51
	}
L29:
	;
	v148 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v150 = v148 & int32(255)
	if int32(0) <= v148 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v153 = int32(1)
	if base.Ui32(v25) < base.Ui32(v150) {
		v244 = v153
		v245 = v150
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v148) < base.Ui32(int32(-62)) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v155 == int32(0) {
		v244 = v153
		v245 = v150
		goto L28
	} else {
		goto L34
	}
L34:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v150<<(uint(int32(3))%32))), 0, 4)))
	v244 = v153
	v245 = v161
	goto L28
L35:
	;
	v244 = int32(1)
	v245 = v150 | int32(16711680)
	goto L28
L36:
	;
	v165 = v29 + int32(2)
	if base.Ui32(v20) < base.Ui32(v165) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v148) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if base.Ui32(v20) < base.Ui32(v29+int32(3)) {
		goto L35
	} else {
		goto L43
	}
L39:
	;
	v169 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	if int32(-65) < v169 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v172 = int32(2)
	v176 = v148 & int32(31)
	v179 = v169&int32(63) | v176<<(uint(int32(6))%32)
	if base.Ui32(v25) < base.Ui32(v179) {
		v244 = v172
		v245 = v179
		goto L28
	} else {
		goto L41
	}
L41:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v176&int32(28))), 0, 4)))
	if v184 == int32(0) {
		v244 = v172
		v245 = v179
		goto L28
	} else {
		goto L42
	}
L42:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v179&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v244 = v172
	v245 = v192
	goto L28
L43:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v148) {
		goto L35
	} else {
		goto L44
	}
L44:
	;
	v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	if int32(-65) < v199 {
		goto L35
	} else {
		goto L45
	}
L45:
	;
	v202 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	if int32(-65) < v202 {
		goto L35
	} else {
		goto L46
	}
L46:
	;
	if base.B2i32(base.Ui32(v199) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v148) <= base.Ui32(int32(-32))) != 0 {
		goto L35
	} else {
		goto L47
	}
L47:
	;
	v210 = int32(3)
	v211 = int32(63)
	v219 = v199&v211<<(uint(int32(6))%32) | v148&int32(15)<<(uint(int32(12))%32)
	v222 = v219 | v202&v211
	if base.Ui32(v25) < base.Ui32(v222) {
		v244 = v210
		v245 = v222
		goto L28
	} else {
		goto L48
	}
L48:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(base.Ui32(v219)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v229 == int32(0) {
		v244 = v210
		v245 = v222
		goto L28
	} else {
		goto L49
	}
L49:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v222&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v244 = v210
	v245 = v237
	goto L28
L50:
	;
	goto L5
L51:
	;
	v250 = int32(0)
	if v44&base.B2i32(base.Ui32(v20) <= base.Ui32(v29)) != 0 {
		v259 = v250
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v256 = v31 - int32(1)
	if v256 != 0 {
		v27 = v27 + v144
		v29 = v244 + v29
		v31 = v256
		goto L4
	} else {
		goto L53
	}
L53:
	;
	v259 = v250
	goto L50
}
func F_my_strnncollsp_nchars_utf8mb3_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	if l5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v17 = l3 + l4
	v18 = l1 + l2
	v20 = l1
	v22 = l3
	v24 = l5
	goto L4
L4:
	;
	v31 = int32(32)
	v34 = base.B2i32(base.Ui32(v18) <= base.Ui32(v20))
	if base.Ui32(v18) <= base.Ui32(v20) {
		v118 = v31
		v120 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v219
L6:
	;
	if base.Ui32(v17) <= base.Ui32(v22) {
		v205 = int32(0)
		v206 = v31
		goto L23
	} else {
		goto L24
	}
L7:
	;
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v37 = v35 & int32(255)
	if int32(0) <= v35 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v40 = int32(1)
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(v40)%32))), 8964432, 2))))
	v118 = v43
	v120 = v40
	goto L6
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(v35) < base.Ui32(int32(-62)) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v118 = v37 | int32(16711680)
	v120 = int32(1)
	goto L6
L12:
	;
	v47 = v20 + int32(2)
	if base.Ui32(v18) < base.Ui32(v47) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v35) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if base.Ui32(v18) < base.Ui32(v20+int32(3)) {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-65) < v51 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35&int32(28))), 18127264, 4)))
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+(v51&int32(63)|v35<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v118 = v67
	v120 = int32(2)
	goto L6
L17:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v35) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-65) < v75 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if int32(-65) < v78 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	if base.B2i32(base.Ui32(v75) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-32))) != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v90 = int32(63)
	v92 = int32(6)
	v94 = v37<<(uint(int32(12))%32)&int32(61440) | v75&v90<<(uint(v92)%32)
	v97 = v94 | v78&v90
	v98 = int32(3)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v94)>>(uint(v92)%32))&int32(1020))), 18127264, 4)))
	if v103 == int32(0) {
		v118 = v97
		v120 = v98
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v97&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v118 = v111
	v120 = v98
	goto L6
L23:
	;
	v209 = v118 - v206
	if v209 != 0 {
		v219 = v209
		goto L40
	} else {
		goto L41
	}
L24:
	;
	v123 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v125 = v123 & int32(255)
	if int32(0) <= v123 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v128 = int32(1)
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125<<(uint(v128)%32))), 8964432, 2))))
	v205 = v128
	v206 = v131
	goto L23
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(v123) < base.Ui32(int32(-62)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v205 = int32(1)
	v206 = v125 | int32(16711680)
	goto L23
L29:
	;
	v135 = v22 + int32(2)
	if base.Ui32(v17) < base.Ui32(v135) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v123) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32(v17) < base.Ui32(v22+int32(3)) {
		goto L28
	} else {
		goto L34
	}
L32:
	;
	v139 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v139 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123&int32(28))), 18127264, 4)))
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+(v139&int32(63)|v123<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v205 = int32(2)
	v206 = v155
	goto L23
L34:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v123) {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v163 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v163 {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	v166 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if int32(-65) < v166 {
		goto L28
	} else {
		goto L37
	}
L37:
	;
	if base.B2i32(base.Ui32(v163) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v123) <= base.Ui32(int32(-32))) != 0 {
		goto L28
	} else {
		goto L38
	}
L38:
	;
	v178 = int32(63)
	v180 = int32(6)
	v182 = v125<<(uint(int32(12))%32)&int32(61440) | v163&v178<<(uint(v180)%32)
	v185 = v182 | v166&v178
	v186 = int32(3)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v182)>>(uint(v180)%32))&int32(1020))), 18127264, 4)))
	if v191 == int32(0) {
		v205 = v186
		v206 = v185
		goto L23
	} else {
		goto L39
	}
L39:
	;
	v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v185&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v205 = v186
	v206 = v199
	goto L23
L40:
	;
	goto L5
L41:
	;
	v210 = int32(0)
	if v34&base.B2i32(base.Ui32(v17) <= base.Ui32(v22)) != 0 {
		v219 = v210
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v216 = v24 - int32(1)
	if v216 != 0 {
		v20 = v20 + v120
		v22 = v205 + v22
		v24 = v216
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v219 = v210
	goto L40
}
func F_my_strnncollsp_nchars_utf8mb4_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v120 int32
	_ = v120
	var v153 int32
	_ = v153
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v260 int32
	_ = v260
	var v293 int32
	_ = v293
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v331 int32
	_ = v331
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v331
L2:
	;
	v14 = l3 + l4
	v15 = l1 + l2
	v17 = l1
	v19 = l3
	v21 = l5
	goto L5
L3:
	;
	goto L4
L4:
	;
	v331 = int32(0)
	goto L1
L5:
	;
	v26 = v12 + int32(12)
	if base.Ui32(v15) <= base.Ui32(v17) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	v166 = v12 + int32(8)
	if base.Ui32(v14) <= base.Ui32(v19) {
		goto L34
	} else {
		goto L35
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(32)
	v164 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v39 = v37 & int32(255)
	if v37 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if base.Ui32(v37) < base.Ui32(int32(-62)) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v153 = v39
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v153
	v164 = int32(1)
	goto L7
L14:
	;
	v153 = v39 | int32(16711680)
	goto L13
L15:
	;
	v45 = v17 + int32(2)
	if base.Ui32(v15) < base.Ui32(v45) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v37) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v65 = v17 + int32(3)
	if base.Ui32(v15) < base.Ui32(v65) {
		goto L14
	} else {
		goto L20
	}
L18:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v53 = (v49 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v53) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v39<<(uint(int32(6))%32)&int32(1984) | v53
	v164 = int32(2)
	goto L7
L20:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v37) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(4)) {
		goto L14
	} else {
		goto L26
	}
L22:
	;
	v69 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v69 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v72 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if int32(-65) < v72 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	if base.B2i32(base.Ui32(v69) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v37) <= base.Ui32(int32(-32))) != 0 {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v80 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v72&v80 | (v69&v80<<(uint(int32(6))%32) | v37&int32(15)<<(uint(int32(12))%32))
	v164 = int32(3)
	goto L7
L26:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v37) {
		goto L14
	} else {
		goto L27
	}
L27:
	;
	v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v101 {
		goto L14
	} else {
		goto L28
	}
L28:
	;
	v104 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if int32(-65) < v104 {
		goto L14
	} else {
		goto L29
	}
L29:
	;
	v107 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if int32(-65) < v107 {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	if base.B2i32(base.Ui32(v101) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v37) <= base.Ui32(int32(-16))) != 0 {
		goto L14
	} else {
		goto L31
	}
L31:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v101))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v37)) != 0 {
		goto L14
	} else {
		goto L32
	}
L32:
	;
	v120 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v107&v120 | (v101&v120<<(uint(int32(12))%32) | v37&int32(7)<<(uint(int32(18))%32) | v104&v120<<(uint(int32(6))%32))
	v164 = int32(4)
	goto L7
L33:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v307 = v305 - v306
	if v307 != 0 {
		v331 = v307
		goto L1
	} else {
		goto L59
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = int32(32)
	v304 = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v179 = v177 & int32(255)
	if v177 < int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if base.Ui32(v177) < base.Ui32(int32(-62)) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v293 = v179
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v293
	v304 = int32(1)
	goto L33
L40:
	;
	v293 = v179 | int32(16711680)
	goto L39
L41:
	;
	v185 = v19 + int32(2)
	if base.Ui32(v14) < base.Ui32(v185) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v177) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v205 = v19 + int32(3)
	if base.Ui32(v14) < base.Ui32(v205) {
		goto L40
	} else {
		goto L46
	}
L44:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v193 = (v189 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v193) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v179<<(uint(int32(6))%32)&int32(1984) | v193
	v304 = int32(2)
	goto L33
L46:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v177) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(4)) {
		goto L40
	} else {
		goto L52
	}
L48:
	;
	v209 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v209 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v212 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if int32(-65) < v212 {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	if base.B2i32(base.Ui32(v209) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v177) <= base.Ui32(int32(-32))) != 0 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v220 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v212&v220 | (v209&v220<<(uint(int32(6))%32) | v177&int32(15)<<(uint(int32(12))%32))
	v304 = int32(3)
	goto L33
L52:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v177) {
		goto L40
	} else {
		goto L53
	}
L53:
	;
	v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v241 {
		goto L40
	} else {
		goto L54
	}
L54:
	;
	v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if int32(-65) < v244 {
		goto L40
	} else {
		goto L55
	}
L55:
	;
	v247 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if int32(-65) < v247 {
		goto L40
	} else {
		goto L56
	}
L56:
	;
	if base.B2i32(base.Ui32(v241) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v177) <= base.Ui32(int32(-16))) != 0 {
		goto L40
	} else {
		goto L57
	}
L57:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v241))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v177)) != 0 {
		goto L40
	} else {
		goto L58
	}
L58:
	;
	v260 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v247&v260 | (v241&v260<<(uint(int32(12))%32) | v177&int32(7)<<(uint(int32(18))%32) | v244&v260<<(uint(int32(6))%32))
	v304 = int32(4)
	goto L33
L59:
	;
	if v304|v164 == int32(0) {
		v331 = v307
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v314 = v21 - int32(1)
	if v314 != 0 {
		v17 = v17 + v164
		v19 = v304 + v19
		v21 = v314
		goto L5
	} else {
		goto L61
	}
L61:
	;
	goto L6
}
func F_my_strnncollsp_sjis_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v58 int32
	_ = v58
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v113 int32
	_ = v113
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(0)
		v24 = int32(8192)
		v27 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v79 = v24
			v81 = v23
		} else {
			v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v30 = v28 & int32(255)
			if v28 < int32(0) {
				if base.Ui32(int32(62)) < base.Ui32((v28+int32(95))&int32(255)) {
					if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
						v77 = v30 | int32(65280)
						v79 = v77
						v81 = int32(1)
					} else {
						if base.B2i32(v28 != int32(-128))&base.B2i32(base.Ui32(v28) < base.Ui32(int32(-96))) == int32(0) {
							if base.Ui32(int32(28)) < base.Ui32((v28+int32(32))&int32(255)) {
								v77 = v30 | int32(65280)
								v79 = v77
								v81 = int32(1)
							} else {
								v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
								if int32(-3) <= v58 {
									if base.Ui32(int32(62)) < base.Ui32((v58+int32(-64))&int32(255)) {
										v77 = v30 | int32(65280)
										v79 = v77
										v81 = int32(1)
									} else {
										v79 = v58&int32(255) | v30<<(uint(int32(8))%32)
										v81 = int32(2)
									}
								} else {
									v79 = v58&int32(255) | v30<<(uint(int32(8))%32)
									v81 = int32(2)
								}
							}
						} else {
							v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
							if int32(-3) <= v58 {
								if base.Ui32(int32(62)) < base.Ui32((v58+int32(-64))&int32(255)) {
									v77 = v30 | int32(65280)
									v79 = v77
									v81 = int32(1)
								} else {
									v79 = v58&int32(255) | v30<<(uint(int32(8))%32)
									v81 = int32(2)
								}
							} else {
								v79 = v58&int32(255) | v30<<(uint(int32(8))%32)
								v81 = int32(2)
							}
						}
					}
				} else {
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 15570624, 1))))
					v77 = v39 << (uint(int32(8)) % 32)
					v79 = v77
					v81 = int32(1)
				}
			} else {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 15570624, 1))))
				v77 = v39 << (uint(int32(8)) % 32)
				v79 = v77
				v81 = int32(1)
			}
		}
		v82 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v134 = v23
			v135 = v24
		} else {
			v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v85 = v83 & int32(255)
			if v83 < int32(0) {
				if base.Ui32(int32(62)) < base.Ui32((v83+int32(95))&int32(255)) {
					if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
						v132 = v85 | int32(65280)
						v134 = int32(1)
						v135 = v132
					} else {
						if base.B2i32(v83 != int32(-128))&base.B2i32(base.Ui32(v83) < base.Ui32(int32(-96))) == int32(0) {
							if base.Ui32(int32(28)) < base.Ui32((v83+int32(32))&int32(255)) {
								v132 = v85 | int32(65280)
								v134 = int32(1)
								v135 = v132
							} else {
								v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
								if int32(-3) <= v113 {
									if base.Ui32(int32(62)) < base.Ui32((v113+int32(-64))&int32(255)) {
										v132 = v85 | int32(65280)
										v134 = int32(1)
										v135 = v132
									} else {
										v134 = int32(2)
										v135 = v113&int32(255) | v85<<(uint(int32(8))%32)
									}
								} else {
									v134 = int32(2)
									v135 = v113&int32(255) | v85<<(uint(int32(8))%32)
								}
							}
						} else {
							v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
							if int32(-3) <= v113 {
								if base.Ui32(int32(62)) < base.Ui32((v113+int32(-64))&int32(255)) {
									v132 = v85 | int32(65280)
									v134 = int32(1)
									v135 = v132
								} else {
									v134 = int32(2)
									v135 = v113&int32(255) | v85<<(uint(int32(8))%32)
								}
							} else {
								v134 = int32(2)
								v135 = v113&int32(255) | v85<<(uint(int32(8))%32)
							}
						}
					}
				} else {
					v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 15570624, 1))))
					v132 = v94 << (uint(int32(8)) % 32)
					v134 = int32(1)
					v135 = v132
				}
			} else {
				v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 15570624, 1))))
				v132 = v94 << (uint(int32(8)) % 32)
				v134 = int32(1)
				v135 = v132
			}
		}
		if v27&v82 != 0 {
			break
		} else {
			if v79 != v135 {
				break
			} else {
				v14 = v14 + v81
				v16 = v134 + v16
				continue
			}
			break
		}
		break
	}
	return v79 - v135
}
func F_my_strnncollsp_sjis_japanese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v50 int32
	_ = v50
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v113 int32
	_ = v113
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	v9 = l3 + l4
	v10 = l1 + l2
	v12 = l1
	v14 = l3
	goto L1
L1:
	;
	if base.Ui32(v12) < base.Ui32(v10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v145
L3:
	;
	goto L2
L4:
	;
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v85 = v83 & int32(255)
	if v83 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L5:
	;
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v22 = v20 & int32(255)
	if v20 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	goto L7
L7:
	;
	v77 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v145 = v77
		goto L3
	} else {
		goto L26
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v80 = v73
		v82 = v72
		goto L4
	} else {
		goto L25
	}
L9:
	;
	v72 = v69
	v73 = int32(1)
	goto L8
L10:
	;
	if base.Ui32(v10) < base.Ui32(v12+int32(2)) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	if base.Ui32(int32(62)) < base.Ui32((v20+int32(95))&int32(255)) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 15570624, 1))))
	v69 = v31 << (uint(int32(8)) % 32)
	goto L9
L14:
	;
	goto L13
L15:
	;
	v69 = v22 | int32(65280)
	goto L9
L16:
	;
	if base.B2i32(v20 != int32(-128))&base.B2i32(base.Ui32(v20) < base.Ui32(int32(-96))) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if base.Ui32(int32(28)) < base.Ui32((v20+int32(32))&int32(255)) {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v50 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if int32(-3) <= v50 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L19
L21:
	;
	if base.Ui32(int32(62)) < base.Ui32((v50+int32(-64))&int32(255)) {
		goto L15
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v72 = v50&int32(255) | v22<<(uint(int32(8))%32)
	v73 = int32(2)
	goto L8
L24:
	;
	goto L23
L25:
	;
	v145 = int32(1)
	goto L3
L26:
	;
	v80 = v77
	v82 = int32(8192)
	goto L4
L27:
	;
	if v80 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L28:
	;
	v134 = v132
	v135 = int32(1)
	goto L27
L29:
	;
	if base.Ui32(v9) < base.Ui32(v14+int32(2)) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	if base.Ui32(int32(62)) < base.Ui32((v83+int32(95))&int32(255)) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 15570624, 1))))
	v132 = v94 << (uint(int32(8)) % 32)
	goto L28
L33:
	;
	goto L32
L34:
	;
	v132 = v85 | int32(65280)
	goto L28
L35:
	;
	if base.B2i32(v83 != int32(-128))&base.B2i32(base.Ui32(v83) < base.Ui32(int32(-96))) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if base.Ui32(int32(28)) < base.Ui32((v83+int32(32))&int32(255)) {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if int32(-3) <= v113 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L38
L40:
	;
	if base.Ui32(int32(62)) < base.Ui32((v113+int32(-64))&int32(255)) {
		goto L34
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v134 = v113&int32(255) | v85<<(uint(int32(8))%32)
	v135 = int32(2)
	goto L27
L43:
	;
	goto L42
L44:
	;
	return int32(-1)
L45:
	;
	goto L46
L46:
	;
	v140 = v82 - v134
	if v140 != 0 {
		v145 = v140
		goto L3
	} else {
		goto L47
	}
L47:
	;
	v12 = v12 + v80
	v14 = v135 + v14
	goto L1
}
func F_my_strnncollsp_tis620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v250 int32
	_ = v250
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v343 int32
	_ = v343
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	v14 = m.G0
	v16 = v14 - int32(80)
	m.G0 = v16
	v20 = l2 + l4 + int32(2)
	if base.Ui32(v20) < base.Ui32(int32(81)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v31 = l2 + v29
	if l2 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v29 = v16
	v30 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = F_my_malloc(m, v20, int32(8))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v29 = v25
	v30 = v25
	goto L1
L7:
	;
	v38 = v31 + int32(1)
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v39)
	if l4 == v39 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if l2 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	base.MemoryCopy(m, v29, l1, l2)
	goto L7
L10:
	;
	v46 = l4 + v38
	v47 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v47)
	if l2 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	if l4 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	base.MemoryCopy(m, v38, l3, l4)
	goto L10
L13:
	;
	v52 = v29
	v53 = int32(248)
	v55 = l2
	goto L16
L14:
	;
	goto L15
L15:
	;
	if l4 != 0 {
		goto L35
	} else {
		goto L36
	}
L16:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v66 = base.I32_extend8_s(v65)
	if v66 < int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	goto L15
L18:
	;
	v132 = int32(1)
	v135 = v128 - v132
	if v135 != 0 {
		v52 = v131 + v132
		v53 = v127
		v55 = v135
		goto L16
	} else {
		goto L34
	}
L19:
	;
	v127 = v125
	v128 = v55
	v131 = v52
	goto L18
L20:
	;
	if base.Ui32((v66+int32(49))&int32(255)) < base.Ui32(int32(210)) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 18506352, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v121)
	v125 = v53 - int32(8)
	goto L19
L23:
	;
	v77 = v53
	goto L25
L24:
	;
	v77 = v53 - int32(8)
	goto L25
L25:
	;
	if v55 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if base.Ui32(int32(5)) < base.Ui32((v66+int32(25))&int32(255)) {
		v125 = v77
		goto L19
	} else {
		goto L30
	}
L27:
	;
	if base.Ui32(int32(4)) < base.Ui32((v66+int32(32))&int32(255)) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1, 1))))
	if base.Ui32((v86+int32(49))&int32(255)) < base.Ui32(int32(210)) {
		v125 = v77
		goto L19
	} else {
		goto L29
	}
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1, 1))) = uint8(v66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v86)
	v95 = int32(1)
	v127 = v77
	v128 = v55 - v95
	v131 = v52 + v95
	goto L18
L30:
	;
	v110 = v55 - int32(1)
	if v110 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	base.MemoryCopy(m, v52, v52+int32(1), v110)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65*int32(20)+int32(15844464))), 4, 1))))
	v117 = v77 + v114 - int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(1))), 0, 1))) = uint8(v117)
	v127 = v77
	v128 = v55
	v131 = v52 - int32(1)
	goto L18
L34:
	;
	goto L17
L35:
	;
	v152 = v38
	v153 = int32(248)
	v155 = l4
	goto L38
L36:
	;
	goto L37
L37:
	;
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L58
	} else {
		goto L59
	}
L38:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	v166 = base.I32_extend8_s(v165)
	if v166 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	goto L37
L40:
	;
	v232 = int32(1)
	v235 = v228 - v232
	if v235 != 0 {
		v152 = v231 + v232
		v153 = v227
		v155 = v235
		goto L38
	} else {
		goto L56
	}
L41:
	;
	v227 = v225
	v228 = v155
	v231 = v152
	goto L40
L42:
	;
	if base.Ui32((v166+int32(49))&int32(255)) < base.Ui32(int32(210)) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 18506352, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))) = uint8(v221)
	v225 = v153 - int32(8)
	goto L41
L45:
	;
	v177 = v153
	goto L47
L46:
	;
	v177 = v153 - int32(8)
	goto L47
L47:
	;
	if v155 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	if base.Ui32(int32(5)) < base.Ui32((v166+int32(25))&int32(255)) {
		v225 = v177
		goto L41
	} else {
		goto L52
	}
L49:
	;
	if base.Ui32(int32(4)) < base.Ui32((v166+int32(32))&int32(255)) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 1, 1))))
	if base.Ui32((v186+int32(49))&int32(255)) < base.Ui32(int32(210)) {
		v225 = v177
		goto L41
	} else {
		goto L51
	}
L51:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 1, 1))) = uint8(v166)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))) = uint8(v186)
	v195 = int32(1)
	v227 = v177
	v228 = v155 - v195
	v231 = v152 + v195
	goto L40
L52:
	;
	v210 = v155 - int32(1)
	if v210 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	base.MemoryCopy(m, v152, v152+int32(1), v210)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165*int32(20)+int32(15844464))), 4, 1))))
	v217 = v177 + v214 - int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46-int32(1))), 0, 1))) = uint8(v217)
	v227 = v177
	v228 = v155
	v231 = v152 - int32(1)
	goto L40
L56:
	;
	goto L39
L57:
	;
	if v30 != 0 {
		goto L101
	} else {
		goto L102
	}
L58:
	;
	v250 = l2
	goto L60
L59:
	;
	v250 = l4
	goto L60
L60:
	;
	if v250 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v261 = v29
	goto L65
L62:
	;
	v285 = v29
	v286 = v38
	goto L63
L63:
	;
	if l2 == l4 {
		v357 = int32(0)
		goto L57
	} else {
		goto L71
	}
L64:
	;
	v285 = v272
	v286 = l2 + v272 + int32(1)
	goto L63
L65:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(1)+v261)), 0, 1))))
	if v267 == v269 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v357 = v267 - v269
	goto L57
L67:
	;
	v272 = v261 + int32(1)
	if base.Ui32(v272) < base.Ui32(v250+v29) {
		v261 = v272
		goto L65
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	goto L66
L70:
	;
	goto L64
L71:
	;
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v295 = l4 - v250
	if v295 != 0 {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	goto L74
L74:
	;
	v320 = l2 - v250
	if v320 != 0 {
		goto L89
	} else {
		goto L90
	}
L75:
	;
	v357 = int32(0) - v318
	goto L57
L76:
	;
	v297 = v286
	v298 = v295
	goto L79
L77:
	;
	goto L78
L78:
	;
	v318 = int32(0)
	goto L75
L79:
	;
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	if base.Ui32(v300) < base.Ui32(int32(32)) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	v318 = int32(-1)
	goto L75
L82:
	;
	goto L83
L83:
	;
	if v300 != int32(32) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v318 = int32(1)
	goto L75
L85:
	;
	goto L86
L86:
	;
	v307 = int32(1)
	v310 = v298 - v307
	if v310 != 0 {
		v297 = v297 + v307
		v298 = v310
		goto L79
	} else {
		goto L87
	}
L87:
	;
	goto L80
L88:
	;
	v357 = v343
	goto L57
L89:
	;
	v322 = v285
	v323 = v320
	goto L92
L90:
	;
	goto L91
L91:
	;
	v343 = int32(0)
	goto L88
L92:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	if base.Ui32(v325) < base.Ui32(int32(32)) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L91
L94:
	;
	v343 = int32(-1)
	goto L88
L95:
	;
	goto L96
L96:
	;
	if v325 != int32(32) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v343 = int32(1)
	goto L88
L98:
	;
	goto L99
L99:
	;
	v332 = int32(1)
	v335 = v323 - v332
	if v335 != 0 {
		v322 = v322 + v332
		v323 = v335
		goto L92
	} else {
		goto L100
	}
L100:
	;
	goto L93
L101:
	;
	F_my_free(m, v30)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L5
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	m.G0 = v16 + int32(80)
	return v357
L104:
	;
	goto L103
}
func F_my_strnncollsp_ucs2_general_mysql500_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	for {
		v27 = int32(0)
		v28 = int32(32)
		v31 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
		if base.Ui32(v14) <= base.Ui32(v16) {
			v56 = v27
			v57 = v28
		} else {
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			if base.Ui32(v16+int32(2)) <= base.Ui32(v14) {
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
				v37 = int32(2)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32<<(uint(v37)%32))), 18128288, 4)))
				if v43 == int32(0) {
					v56 = v37
					v57 = v32<<(uint(int32(8))%32) | v36
				} else {
					v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v36<<(uint(int32(1))%32))), 0, 2))))
					v56 = v37
					v57 = v49
				}
			} else {
				v56 = int32(1)
				v57 = v32 | int32(16711680)
			}
		}
		v58 = base.B2i32(base.Ui32(v13) <= base.Ui32(v18))
		if base.Ui32(v13) <= base.Ui32(v18) {
			v80 = v28
			v82 = v27
		} else {
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
			if base.Ui32(v18+int32(2)) <= base.Ui32(v13) {
				v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
				v64 = int32(2)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59<<(uint(v64)%32))), 18128288, 4)))
				if v67 == int32(0) {
					v80 = v59<<(uint(int32(8))%32) | v63
					v82 = v64
				} else {
					v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v63<<(uint(int32(1))%32))), 0, 2))))
					v80 = v76
					v82 = v64
				}
			} else {
				v80 = v59 | int32(16711680)
				v82 = int32(1)
			}
		}
		if v58&v31 != 0 {
			break
		} else {
			if v57 != v80 {
				break
			} else {
				v16 = v16 + v56
				v18 = v18 + v82
				continue
			}
			break
		}
		break
	}
	return v57 - v80
}
func F_my_strnncollsp_ucs2_general_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	goto L1
L1:
	;
	if base.Ui32(v14) < base.Ui32(v12) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v92
L3:
	;
	goto L2
L4:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if base.Ui32(v16+int32(2)) <= base.Ui32(v11) {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if base.Ui32(v14+int32(2)) <= base.Ui32(v12) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v52 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v92 = v52
		goto L3
	} else {
		goto L14
	}
L8:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v55 = v48
		v57 = v46
		goto L4
	} else {
		goto L13
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	v29 = int32(2)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24<<(uint(v29)%32))), 18127264, 4)))
	if v35 == int32(0) {
		v46 = v29
		v48 = v24<<(uint(int32(8))%32) | v28
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v46 = int32(1)
	v48 = v24 | int32(16711680)
	goto L8
L12:
	;
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v28<<(uint(int32(1))%32))), 0, 2))))
	v46 = v29
	v48 = v41
	goto L8
L13:
	;
	v92 = int32(1)
	goto L3
L14:
	;
	v55 = int32(32)
	v57 = v52
	goto L4
L15:
	;
	if v57 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	v64 = int32(2)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59<<(uint(v64)%32))), 18127264, 4)))
	if v70 == int32(0) {
		v80 = v64
		v83 = v59<<(uint(int32(8))%32) | v63
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v80 = int32(1)
	v83 = v59 | int32(16711680)
	goto L15
L19:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v63<<(uint(int32(1))%32))), 0, 2))))
	v80 = v64
	v83 = v76
	goto L15
L20:
	;
	return int32(-1)
L21:
	;
	goto L22
L22:
	;
	v88 = v55 - v83
	if v88 != 0 {
		v92 = v88
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v14 = v14 + v57
	v16 = v16 + v80
	goto L1
}
func F_my_strnncollsp_utf16le_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	for {
		v27 = int32(0)
		v28 = int32(32)
		v31 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
		if base.Ui32(v14) <= base.Ui32(v16) {
			v74 = v27
			v77 = v28
		} else {
			if base.Ui32(v14) < base.Ui32(v16+int32(2)) {
				v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
				v74 = int32(1)
				v77 = v70 | int32(16711680)
			} else {
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
				if v35&int32(248) != int32(216) {
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
					v41 = int32(2)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35<<(uint(v41)%32))), 18127264, 4)))
					if v47 == int32(0) {
						v74 = v41
						v77 = v35<<(uint(int32(8))%32) | v40
					} else {
						v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v40<<(uint(int32(1))%32))), 0, 2))))
						v74 = v41
						v77 = v53
					}
				} else {
					if base.Ui32(v14) < base.Ui32(v16+int32(4)) {
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
						v74 = int32(1)
						v77 = v70 | int32(16711680)
					} else {
						if v35&int32(220) != int32(216) {
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
							v74 = int32(1)
							v77 = v70 | int32(16711680)
						} else {
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
							if v61&int32(252) != int32(220) {
								v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
								v74 = int32(1)
								v77 = v70 | int32(16711680)
							} else {
								v74 = int32(4)
								v77 = int32(65533)
							}
						}
					}
				}
			}
		}
		v78 = base.B2i32(base.Ui32(v13) <= base.Ui32(v18))
		if base.Ui32(v13) <= base.Ui32(v18) {
			v120 = v27
			v121 = v28
		} else {
			if base.Ui32(v13) < base.Ui32(v18+int32(2)) {
				v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
				v120 = int32(1)
				v121 = v116 | int32(16711680)
			} else {
				v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
				if v82&int32(248) != int32(216) {
					v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
					v88 = int32(2)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82<<(uint(v88)%32))), 18127264, 4)))
					if v91 == int32(0) {
						v120 = v88
						v121 = v82<<(uint(int32(8))%32) | v87
					} else {
						v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v87<<(uint(int32(1))%32))), 0, 2))))
						v120 = v88
						v121 = v100
					}
				} else {
					if base.Ui32(v13) < base.Ui32(v18+int32(4)) {
						v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
						v120 = int32(1)
						v121 = v116 | int32(16711680)
					} else {
						if v82&int32(220) != int32(216) {
							v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
							v120 = int32(1)
							v121 = v116 | int32(16711680)
						} else {
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
							if v108&int32(252) != int32(220) {
								v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
								v120 = int32(1)
								v121 = v116 | int32(16711680)
							} else {
								v120 = int32(4)
								v121 = int32(65533)
							}
						}
					}
				}
			}
		}
		if v78&v31 != 0 {
			break
		} else {
			if v77 != v121 {
				break
			} else {
				v16 = v16 + v74
				v18 = v120 + v18
				continue
			}
			break
		}
		break
	}
	return v77 - v121
}
func F_my_strnncollsp_utf8mb4_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v113 int32
	_ = v113
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v280 int32
	_ = v280
	var v313 int32
	_ = v313
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v333 int32
	_ = v333
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = l3 + l4
	v17 = l1 + l2
	v19 = l1
	v21 = l3
	goto L1
L1:
	;
	if base.Ui32(v17) <= base.Ui32(v19) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v19 = v344
	v21 = v343
	goto L1
L4:
	;
	v343 = v324 + v21
	v344 = v19 + v182
	goto L3
L5:
	;
	m.G0 = v14 + int32(16)
	return v333
L6:
	;
	v186 = v14 + int32(12)
	if base.Ui32(v16) <= base.Ui32(v21) {
		goto L38
	} else {
		goto L39
	}
L7:
	;
	v181 = int32(32)
	v182 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v34 = v32 & int32(255)
	if v32 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if base.Ui32(v32) < base.Ui32(int32(-62)) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v138 = v34
	goto L12
L12:
	;
	v142 = int32(1)
	v144 = v19 + int32(4)
	if base.Ui32(v17) < base.Ui32(v144) {
		v181 = v138
		v182 = v142
		goto L6
	} else {
		goto L32
	}
L13:
	;
	v138 = v34 | int32(16711680)
	goto L12
L14:
	;
	v40 = v19 + int32(2)
	if base.Ui32(v17) < base.Ui32(v40) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v32) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v59 = v19 + int32(3)
	if base.Ui32(v17) < base.Ui32(v59) {
		goto L13
	} else {
		goto L19
	}
L17:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v48 = (v44 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v48) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v181 = v34<<(uint(int32(6))%32)&int32(1984) | v48
	v182 = int32(2)
	goto L6
L19:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v32) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if base.Ui32(v17) < base.Ui32(v19+int32(4)) {
		goto L13
	} else {
		goto L25
	}
L21:
	;
	v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v63 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if int32(-65) < v66 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	if base.B2i32(base.Ui32(v63) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v32) <= base.Ui32(int32(-32))) != 0 {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v74 = int32(63)
	v181 = v66&v74 | (v63&v74<<(uint(int32(6))%32) | v32&int32(15)<<(uint(int32(12))%32))
	v182 = int32(3)
	goto L6
L25:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v32) {
		goto L13
	} else {
		goto L26
	}
L26:
	;
	v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v94 {
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if int32(-65) < v97 {
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if int32(-65) < v100 {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	if base.B2i32(base.Ui32(v94) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v32) <= base.Ui32(int32(-16))) != 0 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v94))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v32)) != 0 {
		goto L13
	} else {
		goto L31
	}
L31:
	;
	v113 = int32(63)
	v181 = v100&v113 | (v94&v113<<(uint(int32(12))%32) | v32&int32(7)<<(uint(int32(18))%32) | v97&v113<<(uint(int32(6))%32))
	v182 = int32(4)
	goto L6
L32:
	;
	v147 = v21 + int32(4)
	if base.Ui32(v16) < base.Ui32(v147) {
		v181 = v138
		v182 = v142
		goto L6
	} else {
		goto L33
	}
L33:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v149&int32(-2139062144) != 0 {
		v181 = v138
		v182 = v142
		goto L6
	} else {
		goto L34
	}
L34:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v152&int32(-2139062144) != 0 {
		v181 = v138
		v182 = v142
		goto L6
	} else {
		goto L35
	}
L35:
	;
	if v149 == v152 {
		v343 = v147
		v344 = v144
		goto L3
	} else {
		goto L36
	}
L36:
	;
	v156 = int32(16)
	v159 = int32(-16711936)
	v161 = int32(8)
	v165 = int32(base.Ui32((v152^base.I32_rotr(v152, v156))&v159)>>(uint(v161)%32)) ^ base.I32_rotr(v152, v161)
	v175 = int32(base.Ui32((v149^base.I32_rotr(v149, v156))&v159)>>(uint(v161)%32)) ^ base.I32_rotr(v149, v161)
	v333 = base.B2i32(base.Ui32(v175) < base.Ui32(v165)) - base.B2i32(base.Ui32(v165) < base.Ui32(v175))
	goto L5
L37:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v326 = v181 - v325
	if v326 != 0 {
		v333 = v326
		goto L5
	} else {
		goto L63
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = int32(32)
	v324 = int32(0)
	goto L37
L39:
	;
	goto L40
L40:
	;
	v197 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v199 = v197 & int32(255)
	if v197 < int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if base.Ui32(v197) < base.Ui32(int32(-62)) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v313 = v199
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = v313
	v324 = int32(1)
	goto L37
L44:
	;
	v313 = v199 | int32(16711680)
	goto L43
L45:
	;
	v205 = v21 + int32(2)
	if base.Ui32(v16) < base.Ui32(v205) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v197) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v225 = v21 + int32(3)
	if base.Ui32(v16) < base.Ui32(v225) {
		goto L44
	} else {
		goto L50
	}
L48:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v213 = (v209 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v213) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = v199<<(uint(int32(6))%32)&int32(1984) | v213
	v324 = int32(2)
	goto L37
L50:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v197) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	if base.Ui32(v16) < base.Ui32(v21+int32(4)) {
		goto L44
	} else {
		goto L56
	}
L52:
	;
	v229 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v229 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v232 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if int32(-65) < v232 {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	if base.B2i32(base.Ui32(v229) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v197) <= base.Ui32(int32(-32))) != 0 {
		goto L51
	} else {
		goto L55
	}
L55:
	;
	v240 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = v232&v240 | (v229&v240<<(uint(int32(6))%32) | v197&int32(15)<<(uint(int32(12))%32))
	v324 = int32(3)
	goto L37
L56:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v197) {
		goto L44
	} else {
		goto L57
	}
L57:
	;
	v261 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v261 {
		goto L44
	} else {
		goto L58
	}
L58:
	;
	v264 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if int32(-65) < v264 {
		goto L44
	} else {
		goto L59
	}
L59:
	;
	v267 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	if int32(-65) < v267 {
		goto L44
	} else {
		goto L60
	}
L60:
	;
	if base.B2i32(base.Ui32(v261) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v197) <= base.Ui32(int32(-16))) != 0 {
		goto L44
	} else {
		goto L61
	}
L61:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v261))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v197)) != 0 {
		goto L44
	} else {
		goto L62
	}
L62:
	;
	v280 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = v267&v280 | (v261&v280<<(uint(int32(12))%32) | v197&int32(7)<<(uint(int32(18))%32) | v264&v280<<(uint(int32(6))%32))
	v324 = int32(4)
	goto L37
L63:
	;
	if base.Ui32(v19) < base.Ui32(v17) {
		goto L4
	} else {
		goto L64
	}
L64:
	;
	if v324 != 0 {
		goto L4
	} else {
		goto L65
	}
L65:
	;
	v333 = int32(0)
	goto L5
}

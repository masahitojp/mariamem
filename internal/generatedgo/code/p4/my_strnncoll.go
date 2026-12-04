package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncoll_cp932_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 13782976, 1))))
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
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 13782976, 1))))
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
func F_my_strnncoll_utf16_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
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
	return v141
L5:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v137 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v137)
	v141 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v84 = v17 + int32(2)
	if base.Ui32(v12) < base.Ui32(v84) {
		goto L25
	} else {
		goto L26
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v26 = v15 + int32(2)
	if base.Ui32(v13) < base.Ui32(v26) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v76 = int32(0)
	if base.Ui32(v12) <= base.Ui32(v17) {
		v141 = v76
		goto L4
	} else {
		goto L23
	}
L12:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v80 = v71
		v81 = v70
		goto L8
	} else {
		goto L21
	}
L13:
	;
	v70 = v24 | int32(16711680)
	v71 = int32(1)
	goto L12
L14:
	;
	if v24&int32(248) != int32(216) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v70 = v32 | v24<<(uint(int32(8))%32)
	v71 = int32(2)
	goto L12
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v13) < base.Ui32(v15+int32(4)) {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	if v24&int32(220) != int32(216) {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v44&int32(252) != int32(220) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v70 = v49 | (v24<<(uint(int32(18))%32)|v44<<(uint(int32(8))%32))&int32(787200) | v58<<(uint(int32(10))%32) + int32(65536)
	v71 = int32(4)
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
	v80 = v76
	v81 = int32(32)
	goto L8
L24:
	;
	if v80 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	v128 = v82 | int32(16711680)
	v129 = int32(1)
	goto L24
L26:
	;
	if v82&int32(248) != int32(216) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v128 = v90 | v82<<(uint(int32(8))%32)
	v129 = int32(2)
	goto L24
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(v12) < base.Ui32(v17+int32(4)) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	if v82&int32(220) != int32(216) {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v102&int32(252) != int32(220) {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v128 = v107 | (v82<<(uint(int32(18))%32)|v102<<(uint(int32(8))%32))&int32(787200) | v116<<(uint(int32(10))%32) + int32(65536)
	v129 = int32(4)
	goto L24
L33:
	;
	return int32(-1)
L34:
	;
	goto L35
L35:
	;
	v134 = v81 - v128
	if v134 != 0 {
		v141 = v134
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v15 = v15 + v80
	v17 = v129 + v17
	goto L5
}
func F_my_strnncoll_utf16le_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v31 int32
	_ = v31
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
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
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
	return v141
L5:
	;
	if base.Ui32(v17) < base.Ui32(v15) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v138 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v138)
	v141 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(2)) {
		goto L26
	} else {
		goto L27
	}
L9:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(2)) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v78 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v141 = v78
		goto L4
	} else {
		goto L24
	}
L12:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v82 = v73
		v83 = v71
		goto L8
	} else {
		goto L22
	}
L13:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v71 = int32(1)
	v73 = v66 | int32(16711680)
	goto L12
L14:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if v31&int32(248) != int32(216) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v37 = int32(2)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31<<(uint(v37)%32))), 18129440, 4)))
	if v43 == int32(0) {
		v71 = v37
		v73 = v31<<(uint(int32(8))%32) | v36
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
	v71 = v37
	v73 = v49
	goto L12
L19:
	;
	if v31&int32(220) != int32(216) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))))
	if v57&int32(252) != int32(220) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v71 = int32(4)
	v73 = int32(65533)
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
	v82 = int32(32)
	v83 = v78
	goto L8
L25:
	;
	if v83 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L26:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v127 = int32(1)
	v130 = v123 | int32(16711680)
	goto L25
L27:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if v88&int32(248) != int32(216) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v94 = int32(2)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88<<(uint(v94)%32))), 18129440, 4)))
	if v100 == int32(0) {
		v127 = v94
		v130 = v88<<(uint(int32(8))%32) | v93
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
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v93<<(uint(int32(1))%32))), 0, 2))))
	v127 = v94
	v130 = v106
	goto L25
L32:
	;
	if v88&int32(220) != int32(216) {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))))
	if v114&int32(252) != int32(220) {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	v127 = int32(4)
	v130 = int32(65533)
	goto L25
L35:
	;
	return int32(-1)
L36:
	;
	goto L37
L37:
	;
	v135 = v82 - v130
	if v135 != 0 {
		v141 = v135
		goto L4
	} else {
		goto L38
	}
L38:
	;
	v17 = v17 + v83
	v19 = v19 + v127
	goto L5
}

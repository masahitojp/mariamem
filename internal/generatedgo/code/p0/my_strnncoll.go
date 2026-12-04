package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncoll_big5_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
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
	return v123
L5:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v120 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v120)
	v123 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v74 = base.I32_extend8_s(v73)
	if int32(0) <= v74 {
		goto L29
	} else {
		goto L30
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v25 = base.I32_extend8_s(v24)
	if int32(0) <= v25 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L11
L11:
	;
	v67 = int32(0)
	if base.Ui32(v12) <= base.Ui32(v17) {
		v123 = v67
		goto L4
	} else {
		goto L26
	}
L12:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v71 = v61
		v72 = v62
		goto L8
	} else {
		goto L24
	}
L13:
	;
	v61 = v59
	v62 = int32(1)
	goto L12
L14:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 13681184, 1))))
	v59 = v28
	goto L13
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v13) < base.Ui32(v15+int32(2)) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v59 = v24 | int32(65280)
	goto L13
L18:
	;
	if base.Ui32(int32(88)) < base.Ui32((v25+int32(95))&int32(255)) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if base.Ui32((v38-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if base.Ui32((v38+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L17
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v61 = v24<<(uint(int32(8))%32) | v38
	v62 = int32(2)
	goto L12
L23:
	;
	goto L22
L24:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	return int32(1)
L26:
	;
	v71 = int32(32)
	v72 = v67
	goto L8
L27:
	;
	if v72 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	v110 = v108
	v112 = int32(1)
	goto L27
L29:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 13681184, 1))))
	v108 = v77
	goto L28
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v12) < base.Ui32(v17+int32(2)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v108 = v73 | int32(65280)
	goto L28
L33:
	;
	if base.Ui32(int32(88)) < base.Ui32((v74+int32(95))&int32(255)) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v87-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.Ui32((v87+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L32
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v110 = v73<<(uint(int32(8))%32) | v87
	v112 = int32(2)
	goto L27
L38:
	;
	goto L37
L39:
	;
	return int32(-1)
L40:
	;
	goto L41
L41:
	;
	v117 = v71 - v110
	if v117 != 0 {
		v123 = v117
		goto L4
	} else {
		goto L42
	}
L42:
	;
	v15 = v15 + v72
	v17 = v17 + v112
	goto L5
}
func F_my_strnncoll_euckr_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v40 int32
	_ = v40
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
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
	return v173
L6:
	;
	goto L5
L7:
	;
	v166 = v117 - v158
	if v166 != 0 {
		v173 = v166
		goto L6
	} else {
		goto L46
	}
L8:
	;
	v162 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v162)
	return int32(0)
L9:
	;
	v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v122 = v120 & int32(255)
	if v120 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L10:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v115 = v106
		v117 = v108
		goto L9
	} else {
		goto L31
	}
L11:
	;
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v30 = v28 & int32(255)
	if v28 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v101 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v173 = v101
		goto L6
	} else {
		goto L30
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
	v63 = v30
	goto L16
L16:
	;
	v64 = int32(1)
	v66 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v66) {
		v106 = v64
		v108 = v63
		goto L10
	} else {
		goto L25
	}
L17:
	;
	v63 = v30 | int32(65280)
	goto L16
L18:
	;
	if v30 == int32(128) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if v30 == int32(255) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v40+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32((v40&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L17
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v106 = int32(2)
	v108 = v30<<(uint(int32(8))%32) | v40
	goto L10
L24:
	;
	goto L23
L25:
	;
	v69 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v69) {
		v106 = v64
		v108 = v63
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v71&int32(-2139062144) != 0 {
		v106 = v64
		v108 = v63
		goto L10
	} else {
		goto L27
	}
L27:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v74&int32(-2139062144) != 0 {
		v106 = v64
		v108 = v63
		goto L10
	} else {
		goto L28
	}
L28:
	;
	if v71 == v74 {
		v17 = v66
		v19 = v69
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v78 = int32(16)
	v81 = int32(-16711936)
	v83 = int32(8)
	v87 = int32(base.Ui32((v74^base.I32_rotr(v74, v78))&v81)>>(uint(v83)%32)) ^ base.I32_rotr(v74, v83)
	v97 = int32(base.Ui32((v71^base.I32_rotr(v71, v78))&v81)>>(uint(v83)%32)) ^ base.I32_rotr(v71, v83)
	v173 = base.B2i32(base.Ui32(v97) < base.Ui32(v87)) - base.B2i32(base.Ui32(v87) < base.Ui32(v97))
	goto L6
L30:
	;
	v115 = v101
	v117 = int32(32)
	goto L9
L31:
	;
	if l5 != 0 {
		goto L8
	} else {
		goto L32
	}
L32:
	;
	return int32(1)
L33:
	;
	if v115 != 0 {
		goto L7
	} else {
		goto L45
	}
L34:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(2)) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v155 = v122
	goto L36
L36:
	;
	v158 = v155
	v159 = int32(1)
	goto L33
L37:
	;
	v155 = v122 | int32(65280)
	goto L36
L38:
	;
	if v122 == int32(128) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if v122 == int32(255) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v132+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if base.Ui32((v132&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L37
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v158 = v122<<(uint(int32(8))%32) | v132
	v159 = int32(2)
	goto L33
L44:
	;
	goto L43
L45:
	;
	return int32(-1)
L46:
	;
	v17 = v17 + v115
	v19 = v159 + v19
	goto L4
}
func F_my_strnncoll_gb2312_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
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
	return v155
L6:
	;
	goto L5
L7:
	;
	v150 = v111 - v142
	if v150 != 0 {
		v155 = v150
		goto L6
	} else {
		goto L36
	}
L8:
	;
	v146 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v146)
	return int32(0)
L9:
	;
	v113 = int32(1)
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v115 = base.I32_extend8_s(v114)
	if int32(0) <= v115 {
		v141 = v113
		v142 = v114
		goto L29
	} else {
		goto L30
	}
L10:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v109 = v100
		v111 = v102
		goto L9
	} else {
		goto L27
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
	v94 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v155 = v94
		goto L6
	} else {
		goto L26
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
	v56 = v28
	goto L16
L16:
	;
	v57 = int32(1)
	v59 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v59) {
		v100 = v57
		v102 = v56
		goto L10
	} else {
		goto L21
	}
L17:
	;
	v56 = v28 | int32(65280)
	goto L16
L18:
	;
	if base.Ui32(int32(86)) < base.Ui32((v29+int32(95))&int32(255)) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v41+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v100 = int32(2)
	v102 = v28<<(uint(int32(8))%32) | v41
	goto L10
L21:
	;
	v62 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v62) {
		v100 = v57
		v102 = v56
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v64&int32(-2139062144) != 0 {
		v100 = v57
		v102 = v56
		goto L10
	} else {
		goto L23
	}
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v67&int32(-2139062144) != 0 {
		v100 = v57
		v102 = v56
		goto L10
	} else {
		goto L24
	}
L24:
	;
	if v64 == v67 {
		v17 = v59
		v19 = v62
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v71 = int32(16)
	v74 = int32(-16711936)
	v76 = int32(8)
	v80 = int32(base.Ui32((v67^base.I32_rotr(v67, v71))&v74)>>(uint(v76)%32)) ^ base.I32_rotr(v67, v76)
	v90 = int32(base.Ui32((v64^base.I32_rotr(v64, v71))&v74)>>(uint(v76)%32)) ^ base.I32_rotr(v64, v76)
	v155 = base.B2i32(base.Ui32(v90) < base.Ui32(v80)) - base.B2i32(base.Ui32(v80) < base.Ui32(v90))
	goto L6
L26:
	;
	v109 = v94
	v111 = int32(32)
	goto L9
L27:
	;
	if l5 != 0 {
		goto L8
	} else {
		goto L28
	}
L28:
	;
	return int32(1)
L29:
	;
	if v109 != 0 {
		goto L7
	} else {
		goto L35
	}
L30:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(2)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v141 = v113
	v142 = v114 | int32(65280)
	goto L29
L32:
	;
	if base.Ui32(int32(86)) < base.Ui32((v115+int32(95))&int32(255)) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v127+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v141 = int32(2)
	v142 = v114<<(uint(int32(8))%32) | v127
	goto L29
L35:
	;
	return int32(-1)
L36:
	;
	v17 = v17 + v109
	v19 = v141 + v19
	goto L4
}
func F_my_strnncoll_gb2312_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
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
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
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
	return v111
L5:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v108 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v108)
	v111 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v68 = base.I32_extend8_s(v67)
	if int32(0) <= v68 {
		goto L26
	} else {
		goto L27
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v25 = base.I32_extend8_s(v24)
	if int32(0) <= v25 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L11
L11:
	;
	v61 = int32(0)
	if base.Ui32(v12) <= base.Ui32(v17) {
		v111 = v61
		goto L4
	} else {
		goto L23
	}
L12:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v65 = v55
		v66 = v56
		goto L8
	} else {
		goto L21
	}
L13:
	;
	v55 = v53
	v56 = int32(1)
	goto L12
L14:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 15305056, 1))))
	v53 = v28
	goto L13
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v13) < base.Ui32(v15+int32(2)) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v53 = v24 | int32(65280)
	goto L13
L18:
	;
	if base.Ui32(int32(86)) < base.Ui32((v25+int32(95))&int32(255)) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if base.Ui32((v38+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v55 = v24<<(uint(int32(8))%32) | v38
	v56 = int32(2)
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
	v65 = int32(32)
	v66 = v61
	goto L8
L24:
	;
	if v66 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	v98 = v96
	v100 = int32(1)
	goto L24
L26:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 15305056, 1))))
	v96 = v71
	goto L25
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(v12) < base.Ui32(v17+int32(2)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v96 = v67 | int32(65280)
	goto L25
L30:
	;
	if base.Ui32(int32(86)) < base.Ui32((v68+int32(95))&int32(255)) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v81+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v98 = v67<<(uint(int32(8))%32) | v81
	v100 = int32(2)
	goto L24
L33:
	;
	return int32(-1)
L34:
	;
	goto L35
L35:
	;
	v105 = v65 - v98
	if v105 != 0 {
		v111 = v105
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v15 = v15 + v66
	v17 = v17 + v100
	goto L5
}
func F_my_strnncoll_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v9 = m.G0
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = l2
	goto L3
L2:
	;
	v13 = l4
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if l5 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v13 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v21 = l2
	v22 = v9 - int32(16) + int32(15)
	goto L4
L6:
	;
	goto L7
L7:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(base.Ui32(l4) < base.Ui32(l2)))
	v21 = v13
	v22 = l5
	goto L4
L8:
	;
	if v21 != l4 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v26 = l1
	v28 = l3
	v31 = v13
	goto L10
L10:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v33)), 0, 1))))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v36)), 0, 1))))
	if v35 == v38 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v46 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v46)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v48)), 0, 1))))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v51)), 0, 1))))
	return v50 - v53
L12:
	;
	v40 = int32(1)
	v45 = v31 - v40
	if v45 != 0 {
		v26 = v26 + v40
		v28 = v28 + v40
		v31 = v45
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
	goto L8
L16:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v66)
	if base.Ui32(l4) < base.Ui32(v21) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v72 = int32(0)
	goto L18
L18:
	;
	return v72
L19:
	;
	v71 = int32(1)
	goto L21
L20:
	;
	v71 = int32(-1)
	goto L21
L21:
	;
	v72 = v71
	goto L18
}
func F_my_strnncoll_ujis_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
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
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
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
		goto L15
	} else {
		goto L16
	}
L5:
	;
	return v242
L6:
	;
	goto L5
L7:
	;
	if v150 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L8:
	;
	v230 = v226
	v232 = int32(1)
	goto L7
L9:
	;
	v226 = v154 | int32(16711680)
	goto L8
L10:
	;
	v217 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v217)
	return int32(0)
L11:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v155 = base.I32_extend8_s(v154)
	if int32(0) <= v155 {
		v226 = v154
		goto L8
	} else {
		goto L40
	}
L12:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v150 = v141
		v152 = v143
		goto L11
	} else {
		goto L38
	}
L13:
	;
	v102 = int32(1)
	v104 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v104) {
		v141 = v102
		v143 = v101
		goto L12
	} else {
		goto L33
	}
L14:
	;
	v101 = v28 | int32(16711680)
	goto L13
L15:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v29 = base.I32_extend8_s(v28)
	if int32(0) <= v29 {
		v101 = v28
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v91 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v242 = v91
		goto L6
	} else {
		goto L32
	}
L18:
	;
	v33 = v17 + int32(2)
	if base.Ui32(v15) < base.Ui32(v33) {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	if v29 == int32(-114) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(3)) {
		goto L14
	} else {
		goto L28
	}
L21:
	;
	v141 = int32(2)
	v143 = v57&int32(255)<<(uint(int32(8))%32) | v28<<(uint(int32(16))%32)
	goto L12
L22:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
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
	if base.Ui32((v29+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L14
L26:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v50+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L14
	} else {
		goto L27
	}
L27:
	;
	v57 = v50
	goto L21
L28:
	;
	if v29 != int32(-113) {
		goto L14
	} else {
		goto L29
	}
L29:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v71+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if base.Ui32((v78+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L14
	} else {
		goto L31
	}
L31:
	;
	v141 = int32(3)
	v143 = v71<<(uint(int32(8))%32) | v78 | int32(9371648)
	goto L12
L32:
	;
	v150 = v91
	v152 = int32(32)
	goto L11
L33:
	;
	v107 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v107) {
		v141 = v102
		v143 = v101
		goto L12
	} else {
		goto L34
	}
L34:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v109&int32(-2139062144) != 0 {
		v141 = v102
		v143 = v101
		goto L12
	} else {
		goto L35
	}
L35:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v112&int32(-2139062144) != 0 {
		v141 = v102
		v143 = v101
		goto L12
	} else {
		goto L36
	}
L36:
	;
	if v109 == v112 {
		v17 = v104
		v19 = v107
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v116 = int32(16)
	v119 = int32(-16711936)
	v121 = int32(8)
	v125 = int32(base.Ui32((v112^base.I32_rotr(v112, v116))&v119)>>(uint(v121)%32)) ^ base.I32_rotr(v112, v121)
	v135 = int32(base.Ui32((v109^base.I32_rotr(v109, v116))&v119)>>(uint(v121)%32)) ^ base.I32_rotr(v109, v121)
	v242 = base.B2i32(base.Ui32(v135) < base.Ui32(v125)) - base.B2i32(base.Ui32(v125) < base.Ui32(v135))
	goto L6
L38:
	;
	if l5 != 0 {
		goto L10
	} else {
		goto L39
	}
L39:
	;
	return int32(1)
L40:
	;
	v159 = v19 + int32(2)
	if base.Ui32(v14) < base.Ui32(v159) {
		goto L9
	} else {
		goto L41
	}
L41:
	;
	if v155 == int32(-114) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(3)) {
		goto L9
	} else {
		goto L50
	}
L43:
	;
	v230 = v183&int32(255)<<(uint(int32(8))%32) | v154<<(uint(int32(16))%32)
	v232 = int32(2)
	goto L7
L44:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v163+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v183 = v163
		goto L43
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if base.Ui32((v155+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L42
	} else {
		goto L48
	}
L47:
	;
	goto L9
L48:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v176+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L49
	}
L49:
	;
	v183 = v176
	goto L43
L50:
	;
	if v155 != int32(-113) {
		goto L9
	} else {
		goto L51
	}
L51:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v197+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L52
	}
L52:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	if base.Ui32((v204+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L53
	}
L53:
	;
	v230 = v197<<(uint(int32(8))%32) | v204 | int32(9371648)
	v232 = int32(3)
	goto L7
L54:
	;
	return int32(-1)
L55:
	;
	goto L56
L56:
	;
	v237 = v152 - v230
	if v237 != 0 {
		v242 = v237
		goto L6
	} else {
		goto L57
	}
L57:
	;
	v17 = v17 + v150
	v19 = v232 + v19
	goto L4
}
func F_my_strnncoll_utf8mb3_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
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
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v15)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v17 = l3 + l4
	v18 = l1 + l2
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9102820, 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9102816, 0, 4)))
	v24 = l1
	v26 = l3
	goto L5
L4:
	;
	return v264
L5:
	;
	if base.Ui32(v24) < base.Ui32(v18) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v259 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v259)
	v264 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v151 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v153 = v151 & int32(255)
	if int32(0) <= v151 {
		goto L37
	} else {
		goto L38
	}
L9:
	;
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v40 = v38 & int32(255)
	if int32(0) <= v38 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v143 = int32(0)
	if base.Ui32(v17) <= base.Ui32(v26) {
		v264 = v143
		goto L4
	} else {
		goto L35
	}
L12:
	;
	if base.Ui32(v26) < base.Ui32(v17) {
		v147 = v135
		v149 = v137
		goto L8
	} else {
		goto L33
	}
L13:
	;
	v43 = int32(1)
	if base.Ui32(v22) < base.Ui32(v40) {
		v135 = v43
		v137 = v40
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(v38) < base.Ui32(int32(-62)) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v45 == int32(0) {
		v135 = v43
		v137 = v40
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v40<<(uint(int32(3))%32))), 0, 4)))
	v135 = v43
	v137 = v51
	goto L12
L18:
	;
	v135 = int32(1)
	v137 = v40 | int32(16711680)
	goto L12
L19:
	;
	v55 = v24 + int32(2)
	if base.Ui32(v18) < base.Ui32(v55) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v38) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(v18) < base.Ui32(v24+int32(3)) {
		goto L18
	} else {
		goto L26
	}
L22:
	;
	v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	if int32(-65) < v59 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v62 = int32(2)
	v66 = v38 & int32(31)
	v69 = v59&int32(63) | v66<<(uint(int32(6))%32)
	if base.Ui32(v22) < base.Ui32(v69) {
		v135 = v62
		v137 = v69
		goto L12
	} else {
		goto L24
	}
L24:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v66&int32(28))), 0, 4)))
	if v74 == int32(0) {
		v135 = v62
		v137 = v69
		goto L12
	} else {
		goto L25
	}
L25:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v69&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v135 = v62
	v137 = v82
	goto L12
L26:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v38) {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v89 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	if int32(-65) < v89 {
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if int32(-65) < v92 {
		goto L18
	} else {
		goto L29
	}
L29:
	;
	if base.B2i32(base.Ui32(v89) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v38) <= base.Ui32(int32(-32))) != 0 {
		goto L18
	} else {
		goto L30
	}
L30:
	;
	v100 = int32(3)
	v101 = int32(63)
	v109 = v89&v101<<(uint(int32(6))%32) | v38&int32(15)<<(uint(int32(12))%32)
	v112 = v109 | v92&v101
	if base.Ui32(v22) < base.Ui32(v112) {
		v135 = v100
		v137 = v112
		goto L12
	} else {
		goto L31
	}
L31:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(base.Ui32(v109)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v119 == int32(0) {
		v135 = v100
		v137 = v112
		goto L12
	} else {
		goto L32
	}
L32:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v112&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v135 = v100
	v137 = v127
	goto L12
L33:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L34
	}
L34:
	;
	return int32(1)
L35:
	;
	v147 = v143
	v149 = int32(32)
	goto L8
L36:
	;
	if v147 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L37:
	;
	v156 = int32(1)
	if base.Ui32(v22) < base.Ui32(v153) {
		v248 = v153
		v249 = v156
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v151) < base.Ui32(int32(-62)) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v158 == int32(0) {
		v248 = v153
		v249 = v156
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v153<<(uint(int32(3))%32))), 0, 4)))
	v248 = v164
	v249 = v156
	goto L36
L42:
	;
	v248 = v153 | int32(16711680)
	v249 = int32(1)
	goto L36
L43:
	;
	v168 = v26 + int32(2)
	if base.Ui32(v17) < base.Ui32(v168) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v151) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if base.Ui32(v17) < base.Ui32(v26+int32(3)) {
		goto L42
	} else {
		goto L50
	}
L46:
	;
	v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if int32(-65) < v172 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v175 = int32(2)
	v179 = v151 & int32(31)
	v182 = v172&int32(63) | v179<<(uint(int32(6))%32)
	if base.Ui32(v22) < base.Ui32(v182) {
		v248 = v182
		v249 = v175
		goto L36
	} else {
		goto L48
	}
L48:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v179&int32(28))), 0, 4)))
	if v187 == int32(0) {
		v248 = v182
		v249 = v175
		goto L36
	} else {
		goto L49
	}
L49:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v182&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v248 = v195
	v249 = v175
	goto L36
L50:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v151) {
		goto L42
	} else {
		goto L51
	}
L51:
	;
	v202 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if int32(-65) < v202 {
		goto L42
	} else {
		goto L52
	}
L52:
	;
	v205 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if int32(-65) < v205 {
		goto L42
	} else {
		goto L53
	}
L53:
	;
	if base.B2i32(base.Ui32(v202) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v151) <= base.Ui32(int32(-32))) != 0 {
		goto L42
	} else {
		goto L54
	}
L54:
	;
	v213 = int32(3)
	v214 = int32(63)
	v222 = v202&v214<<(uint(int32(6))%32) | v151&int32(15)<<(uint(int32(12))%32)
	v225 = v222 | v205&v214
	if base.Ui32(v22) < base.Ui32(v225) {
		v248 = v225
		v249 = v213
		goto L36
	} else {
		goto L55
	}
L55:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(base.Ui32(v222)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v232 == int32(0) {
		v248 = v225
		v249 = v213
		goto L36
	} else {
		goto L56
	}
L56:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v225&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v248 = v240
	v249 = v213
	goto L36
L57:
	;
	return int32(-1)
L58:
	;
	goto L59
L59:
	;
	v256 = v149 - v248
	if v256 != 0 {
		v264 = v256
		goto L4
	} else {
		goto L60
	}
L60:
	;
	v24 = v24 + v147
	v26 = v26 + v249
	goto L5
}

package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_big5_chinese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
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
	return v115
L3:
	;
	goto L2
L4:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v69 = base.I32_extend8_s(v68)
	if int32(0) <= v69 {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v21 = base.I32_extend8_s(v20)
	if int32(0) <= v21 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	goto L7
L7:
	;
	v62 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v115 = v62
		goto L3
	} else {
		goto L21
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v66 = v57
		v67 = v58
		goto L4
	} else {
		goto L20
	}
L9:
	;
	v57 = v55
	v58 = int32(1)
	goto L8
L10:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 13679056, 1))))
	v55 = v24
	goto L9
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v10) < base.Ui32(v12+int32(2)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v55 = v20 | int32(65280)
	goto L9
L14:
	;
	if base.Ui32(int32(88)) < base.Ui32((v21+int32(95))&int32(255)) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if base.Ui32((v34-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32((v34+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L13
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v57 = v20<<(uint(int32(8))%32) | v34
	v58 = int32(2)
	goto L8
L19:
	;
	goto L18
L20:
	;
	v115 = int32(1)
	goto L3
L21:
	;
	v66 = int32(32)
	v67 = v62
	goto L4
L22:
	;
	if v67 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L23:
	;
	v105 = v103
	v107 = int32(1)
	goto L22
L24:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 13679056, 1))))
	v103 = v72
	goto L23
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v9) < base.Ui32(v14+int32(2)) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v103 = v68 | int32(65280)
	goto L23
L28:
	;
	if base.Ui32(int32(88)) < base.Ui32((v69+int32(95))&int32(255)) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v82-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	if base.Ui32((v82+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L27
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v105 = v68<<(uint(int32(8))%32) | v82
	v107 = int32(2)
	goto L22
L33:
	;
	goto L32
L34:
	;
	return int32(-1)
L35:
	;
	goto L36
L36:
	;
	v112 = v66 - v105
	if v112 != 0 {
		v115 = v112
		goto L3
	} else {
		goto L37
	}
L37:
	;
	v12 = v12 + v67
	v14 = v14 + v107
	goto L1
}
func F_my_strnncollsp_cp932_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v63 int32
	_ = v63
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v156 int32
	_ = v156
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	v14 = l3 + l4
	v15 = l1 + l2
	v17 = l1
	v19 = l3
	goto L1
L1:
	;
	v29 = int32(8192)
	v30 = int32(0)
	v33 = base.B2i32(base.Ui32(v15) <= base.Ui32(v17))
	if base.Ui32(v15) <= base.Ui32(v17) {
		v121 = v29
		v122 = v30
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v189
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v14) <= base.Ui32(v19) {
		v177 = v29
		v178 = v30
		goto L27
	} else {
		goto L28
	}
L5:
	;
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v36 = v34 & int32(255)
	if v34 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v83 = int32(1)
	v85 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v85) {
		v121 = v82
		v122 = v83
		goto L4
	} else {
		goto L22
	}
L7:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(2)) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	if base.Ui32(int32(62)) < base.Ui32((v34+int32(95))&int32(255)) {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v82 = v36 << (uint(int32(8)) % 32)
	goto L6
L11:
	;
	goto L10
L12:
	;
	v82 = v36 | int32(65280)
	goto L6
L13:
	;
	if base.B2i32(v34 != int32(-128))&base.B2i32(base.Ui32(v34) < base.Ui32(int32(-96))) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if base.Ui32(int32(28)) < base.Ui32((v34+int32(32))&int32(255)) {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-3) <= v63 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	if base.Ui32(int32(62)) < base.Ui32((v63+int32(-64))&int32(255)) {
		goto L12
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v121 = v63&int32(255) | v36<<(uint(int32(8))%32)
	v122 = int32(2)
	goto L4
L21:
	;
	goto L20
L22:
	;
	v88 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v88) {
		v121 = v82
		v122 = v83
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v90&int32(-2139062144) != 0 {
		v121 = v82
		v122 = v83
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v93&int32(-2139062144) != 0 {
		v121 = v82
		v122 = v83
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v90 == v93 {
		v17 = v85
		v19 = v88
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v97 = int32(16)
	v100 = int32(-16711936)
	v102 = int32(8)
	v106 = int32(base.Ui32((v93^base.I32_rotr(v93, v97))&v100)>>(uint(v102)%32)) ^ base.I32_rotr(v93, v102)
	v116 = int32(base.Ui32((v90^base.I32_rotr(v90, v97))&v100)>>(uint(v102)%32)) ^ base.I32_rotr(v90, v102)
	v189 = base.B2i32(base.Ui32(v116) < base.Ui32(v106)) - base.B2i32(base.Ui32(v106) < base.Ui32(v116))
	goto L3
L27:
	;
	v179 = v121 - v177
	if v179 != 0 {
		v189 = v179
		goto L3
	} else {
		goto L45
	}
L28:
	;
	v127 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v129 = v127 & int32(255)
	if v127 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v177 = v175
	v178 = int32(1)
	goto L27
L30:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(2)) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if base.Ui32(int32(62)) < base.Ui32((v127+int32(95))&int32(255)) {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v175 = v129 << (uint(int32(8)) % 32)
	goto L29
L34:
	;
	goto L33
L35:
	;
	v175 = v129 | int32(65280)
	goto L29
L36:
	;
	if base.B2i32(v127 != int32(-128))&base.B2i32(base.Ui32(v127) < base.Ui32(int32(-96))) == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if base.Ui32(int32(28)) < base.Ui32((v127+int32(32))&int32(255)) {
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-3) <= v156 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L39
L41:
	;
	if base.Ui32(int32(62)) < base.Ui32((v156+int32(-64))&int32(255)) {
		goto L35
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v177 = v156&int32(255) | v129<<(uint(int32(8))%32)
	v178 = int32(2)
	goto L27
L44:
	;
	goto L43
L45:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v17 = v17 + v122
	v19 = v19 + v178
	goto L1
L47:
	;
	if v33 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	return int32(0)
}
func F_my_strnncollsp_gb2312_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	goto L1
L1:
	;
	if base.Ui32(v14) < base.Ui32(v12) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	return v149
L3:
	;
	goto L2
L4:
	;
	v109 = int32(1)
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v111 = base.I32_extend8_s(v110)
	if int32(0) <= v111 {
		v137 = v109
		v138 = v110
		goto L23
	} else {
		goto L24
	}
L5:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v105 = v96
		v107 = v98
		goto L4
	} else {
		goto L22
	}
L6:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v25 = base.I32_extend8_s(v24)
	if v25 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v90 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v149 = v90
		goto L3
	} else {
		goto L21
	}
L9:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v52 = v24
	goto L11
L11:
	;
	v53 = int32(1)
	v55 = v14 + int32(4)
	if base.Ui32(v12) < base.Ui32(v55) {
		v96 = v53
		v98 = v52
		goto L5
	} else {
		goto L16
	}
L12:
	;
	v52 = v24 | int32(65280)
	goto L11
L13:
	;
	if base.Ui32(int32(86)) < base.Ui32((v25+int32(95))&int32(255)) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v37+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v96 = int32(2)
	v98 = v24<<(uint(int32(8))%32) | v37
	goto L5
L16:
	;
	v58 = v16 + int32(4)
	if base.Ui32(v11) < base.Ui32(v58) {
		v96 = v53
		v98 = v52
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v60&int32(-2139062144) != 0 {
		v96 = v53
		v98 = v52
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v63&int32(-2139062144) != 0 {
		v96 = v53
		v98 = v52
		goto L5
	} else {
		goto L19
	}
L19:
	;
	if v60 == v63 {
		v14 = v55
		v16 = v58
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v67 = int32(16)
	v70 = int32(-16711936)
	v72 = int32(8)
	v76 = int32(base.Ui32((v63^base.I32_rotr(v63, v67))&v70)>>(uint(v72)%32)) ^ base.I32_rotr(v63, v72)
	v86 = int32(base.Ui32((v60^base.I32_rotr(v60, v67))&v70)>>(uint(v72)%32)) ^ base.I32_rotr(v60, v72)
	v149 = base.B2i32(base.Ui32(v86) < base.Ui32(v76)) - base.B2i32(base.Ui32(v76) < base.Ui32(v86))
	goto L3
L21:
	;
	v105 = v90
	v107 = int32(32)
	goto L4
L22:
	;
	return int32(1)
L23:
	;
	if v105 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v137 = v109
	v138 = v110 | int32(65280)
	goto L23
L26:
	;
	if base.Ui32(int32(86)) < base.Ui32((v111+int32(95))&int32(255)) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v123+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v137 = int32(2)
	v138 = v110<<(uint(int32(8))%32) | v123
	goto L23
L29:
	;
	return int32(-1)
L30:
	;
	goto L31
L31:
	;
	v144 = v107 - v138
	if v144 != 0 {
		v149 = v144
		goto L3
	} else {
		goto L32
	}
L32:
	;
	v14 = v14 + v105
	v16 = v137 + v16
	goto L1
}
func F_my_strnncollsp_gbk_chinese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	v10 = l3 + l4
	v11 = l1 + l2
	v13 = l1
	v15 = l3
	goto L1
L1:
	;
	if base.Ui32(v13) < base.Ui32(v11) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v146
L3:
	;
	goto L2
L4:
	;
	v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v86 = v84 & int32(255)
	if int32(0) <= v84 {
		goto L28
	} else {
		goto L29
	}
L5:
	;
	v22 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	v24 = v22 & int32(255)
	if int32(0) <= v22 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	goto L7
L7:
	;
	v78 = int32(0)
	if base.Ui32(v10) <= base.Ui32(v15) {
		v146 = v78
		goto L3
	} else {
		goto L25
	}
L8:
	;
	if base.Ui32(v15) < base.Ui32(v10) {
		v82 = v74
		v83 = v73
		goto L4
	} else {
		goto L24
	}
L9:
	;
	v73 = v70
	v74 = int32(1)
	goto L8
L10:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 18503152, 1))))
	v70 = v27
	goto L9
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v11) < base.Ui32(v13+int32(2)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v70 = v24 | int32(65280)
	goto L9
L14:
	;
	if v24 == int32(128) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v24 == int32(255) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	v36 = base.I32_extend8_s(v35)
	if int32(-1) <= v36 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if base.Ui32((v35-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L13
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if v36 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L19
L21:
	;
	v51 = int32(-130)
	goto L23
L22:
	;
	v51 = int32(-128)
	goto L23
L23:
	;
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35<<(uint(int32(1))%32)+v51+v24*int32(380)+int32(15472932))), 0, 2))))
	v73 = (v58 - int32(32512)) & int32(65535)
	v74 = int32(2)
	goto L8
L24:
	;
	v146 = int32(1)
	goto L3
L25:
	;
	v82 = v78
	v83 = int32(32)
	goto L4
L26:
	;
	if v82 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L27:
	;
	v135 = v132
	v137 = int32(1)
	goto L26
L28:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 18503152, 1))))
	v132 = v89
	goto L27
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v10) < base.Ui32(v15+int32(2)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v132 = v86 | int32(65280)
	goto L27
L32:
	;
	if v86 == int32(128) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	if v86 == int32(255) {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v98 = base.I32_extend8_s(v97)
	if int32(-1) <= v98 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.Ui32((v97-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L31
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	if v98 < int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L37
L39:
	;
	v113 = int32(-130)
	goto L41
L40:
	;
	v113 = int32(-128)
	goto L41
L41:
	;
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97<<(uint(int32(1))%32)+v113+v86*int32(380)+int32(15472932))), 0, 2))))
	v135 = (v120 - int32(32512)) & int32(65535)
	v137 = int32(2)
	goto L26
L42:
	;
	return int32(-1)
L43:
	;
	goto L44
L44:
	;
	v142 = v83 - v135
	if v142 != 0 {
		v146 = v142
		goto L3
	} else {
		goto L45
	}
L45:
	;
	v13 = v13 + v82
	v15 = v137 + v15
	goto L1
}
func F_my_strnncollsp_nchars_big5_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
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
		v69 = v27
		v70 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v123
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v110 = v27
		v112 = int32(0)
		goto L19
	} else {
		goto L20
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
	v69 = v66
	v70 = int32(1)
	goto L6
L9:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 13679056, 1))))
	v66 = v35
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
	v66 = v31 | int32(65280)
	goto L8
L13:
	;
	if base.Ui32(int32(88)) < base.Ui32((v32+int32(95))&int32(255)) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v45-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32((v45+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L12
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v69 = v31<<(uint(int32(8))%32) | v45
	v70 = int32(2)
	goto L6
L18:
	;
	goto L17
L19:
	;
	v113 = v69 - v110
	if v113 != 0 {
		v123 = v113
		goto L32
	} else {
		goto L33
	}
L20:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v74 = base.I32_extend8_s(v73)
	if int32(0) <= v74 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v110 = v108
	v112 = int32(1)
	goto L19
L22:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 13679056, 1))))
	v108 = v77
	goto L21
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v108 = v73 | int32(65280)
	goto L21
L26:
	;
	if base.Ui32(int32(88)) < base.Ui32((v74+int32(95))&int32(255)) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if base.Ui32((v87-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32((v87+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L25
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v110 = v73<<(uint(int32(8))%32) | v87
	v112 = int32(2)
	goto L19
L31:
	;
	goto L30
L32:
	;
	goto L5
L33:
	;
	v114 = int32(0)
	if v30&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v123 = v114
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v120 = v22 - int32(1)
	if v120 != 0 {
		v18 = v70 + v18
		v20 = v20 + v112
		v22 = v120
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v123 = v114
	goto L32
}
func F_my_strnncollsp_nchars_gb2312_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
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
	v16 = l3 + l4
	v17 = l1 + l2
	v19 = l1
	v21 = l3
	v23 = l5
	goto L4
L4:
	;
	v29 = int32(0)
	v30 = int32(32)
	v33 = base.B2i32(base.Ui32(v17) <= base.Ui32(v19))
	if base.Ui32(v17) <= base.Ui32(v19) {
		v63 = v30
		v64 = v29
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v107
L6:
	;
	if base.Ui32(v16) <= base.Ui32(v21) {
		v95 = v30
		v96 = v29
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v34 = int32(1)
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v36 = base.I32_extend8_s(v35)
	if int32(0) <= v36 {
		v63 = v35
		v64 = v34
		goto L6
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v17) < base.Ui32(v19+int32(2)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v63 = v35 | int32(65280)
	v64 = v34
	goto L6
L10:
	;
	if base.Ui32(int32(86)) < base.Ui32((v36+int32(95))&int32(255)) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v48+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v63 = v35<<(uint(int32(8))%32) | v48
	v64 = int32(2)
	goto L6
L13:
	;
	v97 = v63 - v95
	if v97 != 0 {
		v107 = v97
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v66 = int32(1)
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v68 = base.I32_extend8_s(v67)
	if int32(0) <= v68 {
		v95 = v67
		v96 = v66
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(v16) < base.Ui32(v21+int32(2)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v95 = v67 | int32(65280)
	v96 = v66
	goto L13
L17:
	;
	if base.Ui32(int32(86)) < base.Ui32((v68+int32(95))&int32(255)) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if base.Ui32((v80+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v95 = v67<<(uint(int32(8))%32) | v80
	v96 = int32(2)
	goto L13
L20:
	;
	goto L5
L21:
	;
	v98 = int32(0)
	if v33&base.B2i32(base.Ui32(v16) <= base.Ui32(v21)) != 0 {
		v107 = v98
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v104 = v23 - int32(1)
	if v104 != 0 {
		v19 = v19 + v64
		v21 = v21 + v96
		v23 = v104
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v107 = v98
	goto L20
}
func F_my_strnncollsp_nchars_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l1+l2, l5, v10+int32(8))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l3, l3+l4, l5, v10+int32(8))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, v21-l1, l3, v30-l3)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return v34
			}
		}
	}
}
func F_my_strnncollsp_nchars_utf16_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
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
	v27 = int32(0)
	v28 = int32(32)
	v31 = base.B2i32(base.Ui32(v16) <= base.Ui32(v18))
	if base.Ui32(v16) <= base.Ui32(v18) {
		v77 = v28
		v79 = v27
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v137
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v126 = v28
		v127 = v27
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v34 = v18 + int32(2)
	if base.Ui32(v16) < base.Ui32(v34) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v77 = v32 | int32(16711680)
	v79 = int32(1)
	goto L6
L9:
	;
	if v32&int32(248) != int32(216) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v77 = v40 | v32<<(uint(int32(8))%32)
	v79 = int32(2)
	goto L6
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	if v32&int32(220) != int32(216) {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v52&int32(252) != int32(220) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v77 = v57 | (v32<<(uint(int32(18))%32)|v52<<(uint(int32(8))%32))&int32(787200) | v66<<(uint(int32(10))%32) + int32(65536)
	v79 = int32(4)
	goto L6
L16:
	;
	v128 = v77 - v126
	if v128 != 0 {
		v137 = v128
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v83 = v20 + int32(2)
	if base.Ui32(v15) < base.Ui32(v83) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v126 = v81 | int32(16711680)
	v127 = int32(1)
	goto L16
L19:
	;
	if v81&int32(248) != int32(216) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v126 = v89 | v81<<(uint(int32(8))%32)
	v127 = int32(2)
	goto L16
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	if v81&int32(220) != int32(216) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v101&int32(252) != int32(220) {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v126 = v106 | (v81<<(uint(int32(18))%32)|v101<<(uint(int32(8))%32))&int32(787200) | v115<<(uint(int32(10))%32) + int32(65536)
	v127 = int32(4)
	goto L16
L26:
	;
	goto L5
L27:
	;
	v129 = int32(0)
	if v31&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v137 = v129
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v135 = v22 - int32(1)
	if v135 != 0 {
		v18 = v18 + v79
		v20 = v20 + v127
		v22 = v135
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v137 = v129
	goto L26
}
func F_my_strnncollsp_simple_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(l4) < base.Ui32(l2) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v10 = l2
	goto L4
L3:
	;
	v10 = l4
	goto L4
L4:
	;
	if v10 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v15 = l1
	v17 = l3
	v19 = v10
	goto L6
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v22)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v25)), 0, 1))))
	if v24 == v27 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return v24 - v27
L8:
	;
	v29 = int32(1)
	v34 = v19 - v29
	if v34 != 0 {
		v15 = v15 + v29
		v17 = v17 + v29
		v19 = v34
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	goto L1
L12:
	;
	v49 = int32(1)
	goto L14
L13:
	;
	v49 = int32(-1)
	goto L14
L14:
	;
	if l2 != l4 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v51 = v49
	goto L17
L16:
	;
	v51 = int32(0)
	goto L17
L17:
	;
	return v51
}
func F_my_strnncollsp_utf16_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(0)
		v24 = int32(32)
		v27 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v73 = v24
			v75 = v23
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v30 = v14 + int32(2)
			if base.Ui32(v12) < base.Ui32(v30) {
				v73 = v28 | int32(16711680)
				v75 = int32(1)
			} else {
				if v28&int32(248) != int32(216) {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
					v73 = v36 | v28<<(uint(int32(8))%32)
					v75 = int32(2)
				} else {
					if base.Ui32(v12) < base.Ui32(v14+int32(4)) {
						v73 = v28 | int32(16711680)
						v75 = int32(1)
					} else {
						if v28&int32(220) != int32(216) {
							v73 = v28 | int32(16711680)
							v75 = int32(1)
						} else {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
							if v48&int32(252) != int32(220) {
								v73 = v28 | int32(16711680)
								v75 = int32(1)
							} else {
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
								v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
								v73 = v53 | (v28<<(uint(int32(18))%32)|v48<<(uint(int32(8))%32))&int32(787200) | v62<<(uint(int32(10))%32) + int32(65536)
								v75 = int32(4)
							}
						}
					}
				}
			}
		}
		v76 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v122 = v23
			v123 = v24
		} else {
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v79 = v16 + int32(2)
			if base.Ui32(v11) < base.Ui32(v79) {
				v122 = int32(1)
				v123 = v77 | int32(16711680)
			} else {
				if v77&int32(248) != int32(216) {
					v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
					v122 = int32(2)
					v123 = v85 | v77<<(uint(int32(8))%32)
				} else {
					if base.Ui32(v11) < base.Ui32(v16+int32(4)) {
						v122 = int32(1)
						v123 = v77 | int32(16711680)
					} else {
						if v77&int32(220) != int32(216) {
							v122 = int32(1)
							v123 = v77 | int32(16711680)
						} else {
							v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
							if v97&int32(252) != int32(220) {
								v122 = int32(1)
								v123 = v77 | int32(16711680)
							} else {
								v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
								v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
								v122 = int32(4)
								v123 = v102 | (v77<<(uint(int32(18))%32)|v97<<(uint(int32(8))%32))&int32(787200) | v111<<(uint(int32(10))%32) + int32(65536)
							}
						}
					}
				}
			}
		}
		if v27&v76 != 0 {
			break
		} else {
			if v73 != v123 {
				break
			} else {
				v14 = v14 + v75
				v16 = v122 + v16
				continue
			}
			break
		}
		break
	}
	return v73 - v123
}
func F_my_strnncollsp_utf8mb3_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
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
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	for {
		v27 = int32(32)
		v30 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
		if base.Ui32(v14) <= base.Ui32(v16) {
			v114 = v27
			v115 = int32(0)
		} else {
			v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v33 = v31 & int32(255)
			if int32(0) <= v31 {
				v36 = int32(1)
				v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33<<(uint(v36)%32))), 8964432, 2))))
				v114 = v39
				v115 = v36
			} else {
				if base.Ui32(v31) < base.Ui32(int32(-62)) {
					v114 = v33 | int32(16711680)
					v115 = int32(1)
				} else {
					v43 = v16 + int32(2)
					if base.Ui32(v14) < base.Ui32(v43) {
						v114 = v33 | int32(16711680)
						v115 = int32(1)
					} else {
						if base.Ui32(int32(-33)) < base.Ui32(v31) {
							if base.Ui32(v14) < base.Ui32(v16+int32(3)) {
								v114 = v33 | int32(16711680)
								v115 = int32(1)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v31) {
									v114 = v33 | int32(16711680)
									v115 = int32(1)
								} else {
									v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
									if int32(-65) < v71 {
										v114 = v33 | int32(16711680)
										v115 = int32(1)
									} else {
										v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
										if int32(-65) < v74 {
											v114 = v33 | int32(16711680)
											v115 = int32(1)
										} else {
											if base.B2i32(base.Ui32(v71) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v31) <= base.Ui32(int32(-32))) != 0 {
												v114 = v33 | int32(16711680)
												v115 = int32(1)
											} else {
												v86 = int32(63)
												v88 = int32(6)
												v90 = v33<<(uint(int32(12))%32)&int32(61440) | v71&v86<<(uint(v88)%32)
												v93 = v90 | v74&v86
												v94 = int32(3)
												v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v90)>>(uint(v88)%32))&int32(1020))), 18127264, 4)))
												if v99 == int32(0) {
													v114 = v93
													v115 = v94
												} else {
													v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v93&int32(255)<<(uint(int32(1))%32))), 0, 2))))
													v114 = v107
													v115 = v94
												}
											}
										}
									}
								}
							}
						} else {
							v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
							if int32(-65) < v47 {
								if base.Ui32(v14) < base.Ui32(v16+int32(3)) {
									v114 = v33 | int32(16711680)
									v115 = int32(1)
								} else {
									if base.Ui32(int32(-17)) < base.Ui32(v31) {
										v114 = v33 | int32(16711680)
										v115 = int32(1)
									} else {
										v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
										if int32(-65) < v71 {
											v114 = v33 | int32(16711680)
											v115 = int32(1)
										} else {
											v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
											if int32(-65) < v74 {
												v114 = v33 | int32(16711680)
												v115 = int32(1)
											} else {
												if base.B2i32(base.Ui32(v71) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v31) <= base.Ui32(int32(-32))) != 0 {
													v114 = v33 | int32(16711680)
													v115 = int32(1)
												} else {
													v86 = int32(63)
													v88 = int32(6)
													v90 = v33<<(uint(int32(12))%32)&int32(61440) | v71&v86<<(uint(v88)%32)
													v93 = v90 | v74&v86
													v94 = int32(3)
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v90)>>(uint(v88)%32))&int32(1020))), 18127264, 4)))
													if v99 == int32(0) {
														v114 = v93
														v115 = v94
													} else {
														v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v93&int32(255)<<(uint(int32(1))%32))), 0, 2))))
														v114 = v107
														v115 = v94
													}
												}
											}
										}
									}
								}
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31&int32(28))), 18127264, 4)))
								v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+(v47&int32(63)|v31<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
								v114 = v63
								v115 = int32(2)
							}
						}
					}
				}
			}
		}
		v118 = base.B2i32(base.Ui32(v13) <= base.Ui32(v18))
		if base.Ui32(v13) <= base.Ui32(v18) {
			v201 = int32(0)
			v202 = v27
		} else {
			v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
			v121 = v119 & int32(255)
			if int32(0) <= v119 {
				v124 = int32(1)
				v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121<<(uint(v124)%32))), 8964432, 2))))
				v201 = v124
				v202 = v127
			} else {
				if base.Ui32(v119) < base.Ui32(int32(-62)) {
					v201 = int32(1)
					v202 = v121 | int32(16711680)
				} else {
					v131 = v18 + int32(2)
					if base.Ui32(v13) < base.Ui32(v131) {
						v201 = int32(1)
						v202 = v121 | int32(16711680)
					} else {
						if base.Ui32(int32(-33)) < base.Ui32(v119) {
							if base.Ui32(v13) < base.Ui32(v18+int32(3)) {
								v201 = int32(1)
								v202 = v121 | int32(16711680)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v119) {
									v201 = int32(1)
									v202 = v121 | int32(16711680)
								} else {
									v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
									if int32(-65) < v159 {
										v201 = int32(1)
										v202 = v121 | int32(16711680)
									} else {
										v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
										if int32(-65) < v162 {
											v201 = int32(1)
											v202 = v121 | int32(16711680)
										} else {
											if base.B2i32(base.Ui32(v159) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v119) <= base.Ui32(int32(-32))) != 0 {
												v201 = int32(1)
												v202 = v121 | int32(16711680)
											} else {
												v174 = int32(63)
												v176 = int32(6)
												v178 = v121<<(uint(int32(12))%32)&int32(61440) | v159&v174<<(uint(v176)%32)
												v181 = v178 | v162&v174
												v182 = int32(3)
												v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v178)>>(uint(v176)%32))&int32(1020))), 18127264, 4)))
												if v187 == int32(0) {
													v201 = v182
													v202 = v181
												} else {
													v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v181&int32(255)<<(uint(int32(1))%32))), 0, 2))))
													v201 = v182
													v202 = v195
												}
											}
										}
									}
								}
							}
						} else {
							v135 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
							if int32(-65) < v135 {
								if base.Ui32(v13) < base.Ui32(v18+int32(3)) {
									v201 = int32(1)
									v202 = v121 | int32(16711680)
								} else {
									if base.Ui32(int32(-17)) < base.Ui32(v119) {
										v201 = int32(1)
										v202 = v121 | int32(16711680)
									} else {
										v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
										if int32(-65) < v159 {
											v201 = int32(1)
											v202 = v121 | int32(16711680)
										} else {
											v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
											if int32(-65) < v162 {
												v201 = int32(1)
												v202 = v121 | int32(16711680)
											} else {
												if base.B2i32(base.Ui32(v159) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v119) <= base.Ui32(int32(-32))) != 0 {
													v201 = int32(1)
													v202 = v121 | int32(16711680)
												} else {
													v174 = int32(63)
													v176 = int32(6)
													v178 = v121<<(uint(int32(12))%32)&int32(61440) | v159&v174<<(uint(v176)%32)
													v181 = v178 | v162&v174
													v182 = int32(3)
													v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v178)>>(uint(v176)%32))&int32(1020))), 18127264, 4)))
													if v187 == int32(0) {
														v201 = v182
														v202 = v181
													} else {
														v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v181&int32(255)<<(uint(int32(1))%32))), 0, 2))))
														v201 = v182
														v202 = v195
													}
												}
											}
										}
									}
								}
							} else {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(28))), 18127264, 4)))
								v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+(v135&int32(63)|v119<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
								v201 = int32(2)
								v202 = v151
							}
						}
					}
				}
			}
		}
		if v118&v30 != 0 {
			break
		} else {
			if v114 != v202 {
				break
			} else {
				v16 = v16 + v115
				v18 = v201 + v18
				continue
			}
			break
		}
		break
	}
	return v114 - v202
}
func F_my_strnncollsp_utf8mb3_general_mysql500_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	for {
		v27 = int32(32)
		v30 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
		if base.Ui32(v14) <= base.Ui32(v16) {
			v114 = v27
			v115 = int32(0)
		} else {
			v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v33 = v31 & int32(255)
			if int32(0) <= v31 {
				v36 = int32(1)
				v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33<<(uint(v36)%32))), 8971088, 2))))
				v114 = v39
				v115 = v36
			} else {
				if base.Ui32(v31) < base.Ui32(int32(-62)) {
					v114 = v33 | int32(16711680)
					v115 = int32(1)
				} else {
					v43 = v16 + int32(2)
					if base.Ui32(v14) < base.Ui32(v43) {
						v114 = v33 | int32(16711680)
						v115 = int32(1)
					} else {
						if base.Ui32(int32(-33)) < base.Ui32(v31) {
							if base.Ui32(v14) < base.Ui32(v16+int32(3)) {
								v114 = v33 | int32(16711680)
								v115 = int32(1)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v31) {
									v114 = v33 | int32(16711680)
									v115 = int32(1)
								} else {
									v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
									if int32(-65) < v71 {
										v114 = v33 | int32(16711680)
										v115 = int32(1)
									} else {
										v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
										if int32(-65) < v74 {
											v114 = v33 | int32(16711680)
											v115 = int32(1)
										} else {
											if base.B2i32(base.Ui32(v71) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v31) <= base.Ui32(int32(-32))) != 0 {
												v114 = v33 | int32(16711680)
												v115 = int32(1)
											} else {
												v82 = int32(63)
												v84 = int32(6)
												v90 = v71&v82<<(uint(v84)%32) | v31&int32(15)<<(uint(int32(12))%32)
												v93 = v90 | v74&v82
												v94 = int32(3)
												v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v90)>>(uint(v84)%32))&int32(1020))), 18128288, 4)))
												if v99 == int32(0) {
													v114 = v93
													v115 = v94
												} else {
													v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v93&int32(255)<<(uint(int32(1))%32))), 0, 2))))
													v114 = v107
													v115 = v94
												}
											}
										}
									}
								}
							}
						} else {
							v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
							if int32(-65) < v47 {
								if base.Ui32(v14) < base.Ui32(v16+int32(3)) {
									v114 = v33 | int32(16711680)
									v115 = int32(1)
								} else {
									if base.Ui32(int32(-17)) < base.Ui32(v31) {
										v114 = v33 | int32(16711680)
										v115 = int32(1)
									} else {
										v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
										if int32(-65) < v71 {
											v114 = v33 | int32(16711680)
											v115 = int32(1)
										} else {
											v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
											if int32(-65) < v74 {
												v114 = v33 | int32(16711680)
												v115 = int32(1)
											} else {
												if base.B2i32(base.Ui32(v71) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v31) <= base.Ui32(int32(-32))) != 0 {
													v114 = v33 | int32(16711680)
													v115 = int32(1)
												} else {
													v82 = int32(63)
													v84 = int32(6)
													v90 = v71&v82<<(uint(v84)%32) | v31&int32(15)<<(uint(int32(12))%32)
													v93 = v90 | v74&v82
													v94 = int32(3)
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v90)>>(uint(v84)%32))&int32(1020))), 18128288, 4)))
													if v99 == int32(0) {
														v114 = v93
														v115 = v94
													} else {
														v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v93&int32(255)<<(uint(int32(1))%32))), 0, 2))))
														v114 = v107
														v115 = v94
													}
												}
											}
										}
									}
								}
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31&int32(28))), 18128288, 4)))
								v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+(v47&int32(63)|v31<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
								v114 = v63
								v115 = int32(2)
							}
						}
					}
				}
			}
		}
		v118 = base.B2i32(base.Ui32(v13) <= base.Ui32(v18))
		if base.Ui32(v13) <= base.Ui32(v18) {
			v201 = int32(0)
			v202 = v27
		} else {
			v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
			v121 = v119 & int32(255)
			if int32(0) <= v119 {
				v124 = int32(1)
				v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121<<(uint(v124)%32))), 8971088, 2))))
				v201 = v124
				v202 = v127
			} else {
				if base.Ui32(v119) < base.Ui32(int32(-62)) {
					v201 = int32(1)
					v202 = v121 | int32(16711680)
				} else {
					v131 = v18 + int32(2)
					if base.Ui32(v13) < base.Ui32(v131) {
						v201 = int32(1)
						v202 = v121 | int32(16711680)
					} else {
						if base.Ui32(int32(-33)) < base.Ui32(v119) {
							if base.Ui32(v13) < base.Ui32(v18+int32(3)) {
								v201 = int32(1)
								v202 = v121 | int32(16711680)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v119) {
									v201 = int32(1)
									v202 = v121 | int32(16711680)
								} else {
									v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
									if int32(-65) < v159 {
										v201 = int32(1)
										v202 = v121 | int32(16711680)
									} else {
										v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
										if int32(-65) < v162 {
											v201 = int32(1)
											v202 = v121 | int32(16711680)
										} else {
											if base.B2i32(base.Ui32(v159) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v119) <= base.Ui32(int32(-32))) != 0 {
												v201 = int32(1)
												v202 = v121 | int32(16711680)
											} else {
												v170 = int32(63)
												v172 = int32(6)
												v178 = v159&v170<<(uint(v172)%32) | v119&int32(15)<<(uint(int32(12))%32)
												v181 = v178 | v162&v170
												v182 = int32(3)
												v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v178)>>(uint(v172)%32))&int32(1020))), 18128288, 4)))
												if v187 == int32(0) {
													v201 = v182
													v202 = v181
												} else {
													v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v181&int32(255)<<(uint(int32(1))%32))), 0, 2))))
													v201 = v182
													v202 = v195
												}
											}
										}
									}
								}
							}
						} else {
							v135 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
							if int32(-65) < v135 {
								if base.Ui32(v13) < base.Ui32(v18+int32(3)) {
									v201 = int32(1)
									v202 = v121 | int32(16711680)
								} else {
									if base.Ui32(int32(-17)) < base.Ui32(v119) {
										v201 = int32(1)
										v202 = v121 | int32(16711680)
									} else {
										v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
										if int32(-65) < v159 {
											v201 = int32(1)
											v202 = v121 | int32(16711680)
										} else {
											v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
											if int32(-65) < v162 {
												v201 = int32(1)
												v202 = v121 | int32(16711680)
											} else {
												if base.B2i32(base.Ui32(v159) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v119) <= base.Ui32(int32(-32))) != 0 {
													v201 = int32(1)
													v202 = v121 | int32(16711680)
												} else {
													v170 = int32(63)
													v172 = int32(6)
													v178 = v159&v170<<(uint(v172)%32) | v119&int32(15)<<(uint(int32(12))%32)
													v181 = v178 | v162&v170
													v182 = int32(3)
													v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v178)>>(uint(v172)%32))&int32(1020))), 18128288, 4)))
													if v187 == int32(0) {
														v201 = v182
														v202 = v181
													} else {
														v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v181&int32(255)<<(uint(int32(1))%32))), 0, 2))))
														v201 = v182
														v202 = v195
													}
												}
											}
										}
									}
								}
							} else {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(28))), 18128288, 4)))
								v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+(v135&int32(63)|v119<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
								v201 = int32(2)
								v202 = v151
							}
						}
					}
				}
			}
		}
		if v118&v30 != 0 {
			break
		} else {
			if v114 != v202 {
				break
			} else {
				v16 = v16 + v115
				v18 = v201 + v18
				continue
			}
			break
		}
		break
	}
	return v114 - v202
}
func F_my_strnncollsp_utf8mb3_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	v12 = l3 + l4
	v13 = l1 + l2
	v15 = l1
	v17 = l3
	goto L1
L1:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	return v217
L3:
	;
	goto L2
L4:
	;
	v144 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v146 = v144 & int32(255)
	v147 = int32(1)
	if int32(0) <= v144 {
		v204 = v146
		v205 = v147
		goto L30
	} else {
		goto L31
	}
L5:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v140 = v131
		v141 = v132
		goto L4
	} else {
		goto L29
	}
L6:
	;
	v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v28 = v26 & int32(255)
	if v26 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v125 = int32(0)
	if base.Ui32(v12) <= base.Ui32(v17) {
		v217 = v125
		goto L3
	} else {
		goto L28
	}
L9:
	;
	if base.Ui32(v26) < base.Ui32(int32(-62)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v87 = v28
	goto L11
L11:
	;
	v88 = int32(1)
	v90 = v15 + int32(4)
	if base.Ui32(v13) < base.Ui32(v90) {
		v131 = v88
		v132 = v87
		goto L5
	} else {
		goto L23
	}
L12:
	;
	v87 = v28 | int32(16711680)
	goto L11
L13:
	;
	v34 = v15 + int32(2)
	if base.Ui32(v13) < base.Ui32(v34) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v26) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32(v13) < base.Ui32(v15+int32(3)) {
		goto L12
	} else {
		goto L18
	}
L16:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v42 = (v38 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v42) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v131 = int32(2)
	v132 = v28<<(uint(int32(6))%32)&int32(1984) | v42
	goto L5
L18:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v26) {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if int32(-65) < v57 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if int32(-65) < v60 {
		goto L12
	} else {
		goto L21
	}
L21:
	;
	if base.B2i32(base.Ui32(v57) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v26) <= base.Ui32(int32(-32))) != 0 {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v68 = int32(63)
	v131 = int32(3)
	v132 = v60&v68 | (v57&v68<<(uint(int32(6))%32) | v26&int32(15)<<(uint(int32(12))%32))
	goto L5
L23:
	;
	v93 = v17 + int32(4)
	if base.Ui32(v12) < base.Ui32(v93) {
		v131 = v88
		v132 = v87
		goto L5
	} else {
		goto L24
	}
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v95&int32(-2139062144) != 0 {
		v131 = v88
		v132 = v87
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v98&int32(-2139062144) != 0 {
		v131 = v88
		v132 = v87
		goto L5
	} else {
		goto L26
	}
L26:
	;
	if v95 == v98 {
		v15 = v90
		v17 = v93
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v102 = int32(16)
	v105 = int32(-16711936)
	v107 = int32(8)
	v111 = int32(base.Ui32((v98^base.I32_rotr(v98, v102))&v105)>>(uint(v107)%32)) ^ base.I32_rotr(v98, v107)
	v121 = int32(base.Ui32((v95^base.I32_rotr(v95, v102))&v105)>>(uint(v107)%32)) ^ base.I32_rotr(v95, v107)
	v217 = base.B2i32(base.Ui32(v121) < base.Ui32(v111)) - base.B2i32(base.Ui32(v111) < base.Ui32(v121))
	goto L3
L28:
	;
	v140 = v125
	v141 = int32(32)
	goto L4
L29:
	;
	return int32(1)
L30:
	;
	if v140 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L31:
	;
	if base.Ui32(v144) < base.Ui32(int32(-62)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v204 = v146 | int32(16711680)
	v205 = v147
	goto L30
L33:
	;
	v153 = v17 + int32(2)
	if base.Ui32(v12) < base.Ui32(v153) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v144) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.Ui32(v12) < base.Ui32(v17+int32(3)) {
		goto L32
	} else {
		goto L38
	}
L36:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v161 = (v157 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v161) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v204 = v146<<(uint(int32(6))%32)&int32(1984) | v161
	v205 = int32(2)
	goto L30
L38:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v144) {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v176 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v176 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	v179 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if int32(-65) < v179 {
		goto L32
	} else {
		goto L41
	}
L41:
	;
	if base.B2i32(base.Ui32(v176) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v144) <= base.Ui32(int32(-32))) != 0 {
		goto L32
	} else {
		goto L42
	}
L42:
	;
	v187 = int32(63)
	v204 = v179&v187 | (v176&v187<<(uint(int32(6))%32) | v144&int32(15)<<(uint(int32(12))%32))
	v205 = int32(3)
	goto L30
L43:
	;
	return int32(-1)
L44:
	;
	goto L45
L45:
	;
	v212 = v141 - v204
	if v212 != 0 {
		v217 = v212
		goto L3
	} else {
		goto L46
	}
L46:
	;
	v15 = v15 + v140
	v17 = v17 + v205
	goto L1
}
func F_my_strnncollsp_utf8mb4_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v71 int32
	_ = v71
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
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	v15 = l3 + l4
	v16 = l1 + l2
	v18 = l1
	v20 = l3
	for {
		v31 = int32(32)
		v34 = base.B2i32(base.Ui32(v16) <= base.Ui32(v18))
		if base.Ui32(v16) <= base.Ui32(v18) {
			v147 = v31
			v149 = int32(0)
		} else {
			v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
			v37 = v35 & int32(255)
			if int32(0) <= v35 {
				v40 = int32(1)
				v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(v40)%32))), 8964432, 2))))
				v147 = v43
				v149 = v40
			} else {
				if base.Ui32(v35) < base.Ui32(int32(-62)) {
					v147 = v37 | int32(16711680)
					v149 = int32(1)
				} else {
					v47 = v18 + int32(2)
					if base.Ui32(v16) < base.Ui32(v47) {
						v147 = v37 | int32(16711680)
						v149 = int32(1)
					} else {
						if base.Ui32(int32(-33)) < base.Ui32(v35) {
							v71 = v18 + int32(3)
							if base.Ui32(v16) < base.Ui32(v71) {
								v147 = v37 | int32(16711680)
								v149 = int32(1)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v35) {
									if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
										v147 = v37 | int32(16711680)
										v149 = int32(1)
									} else {
										if base.Ui32(int32(-12)) < base.Ui32(v35) {
											v147 = v37 | int32(16711680)
											v149 = int32(1)
										} else {
											v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
											if int32(-65) < v119 {
												v147 = v37 | int32(16711680)
												v149 = int32(1)
											} else {
												v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
												if int32(-65) < v122 {
													v147 = v37 | int32(16711680)
													v149 = int32(1)
												} else {
													v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
													if int32(-65) < v125 {
														v147 = v37 | int32(16711680)
														v149 = int32(1)
													} else {
														if base.B2i32(base.Ui32(v119) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-16))) != 0 {
															v147 = v37 | int32(16711680)
															v149 = int32(1)
														} else {
															v133 = int32(4)
															v134 = int32(65533)
															if base.Ui32(v35) < base.Ui32(int32(-12)) {
																v147 = v134
																v149 = v133
															} else {
																if base.Ui32(v119) < base.Ui32(int32(-112)) {
																	v147 = v134
																	v149 = v133
																} else {
																	v147 = v37 | int32(16711680)
																	v149 = int32(1)
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
									if int32(-65) < v75 {
										if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
											v147 = v37 | int32(16711680)
											v149 = int32(1)
										} else {
											if base.Ui32(int32(-12)) < base.Ui32(v35) {
												v147 = v37 | int32(16711680)
												v149 = int32(1)
											} else {
												v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
												if int32(-65) < v119 {
													v147 = v37 | int32(16711680)
													v149 = int32(1)
												} else {
													v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
													if int32(-65) < v122 {
														v147 = v37 | int32(16711680)
														v149 = int32(1)
													} else {
														v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
														if int32(-65) < v125 {
															v147 = v37 | int32(16711680)
															v149 = int32(1)
														} else {
															if base.B2i32(base.Ui32(v119) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-16))) != 0 {
																v147 = v37 | int32(16711680)
																v149 = int32(1)
															} else {
																v133 = int32(4)
																v134 = int32(65533)
																if base.Ui32(v35) < base.Ui32(int32(-12)) {
																	v147 = v134
																	v149 = v133
																} else {
																	if base.Ui32(v119) < base.Ui32(int32(-112)) {
																		v147 = v134
																		v149 = v133
																	} else {
																		v147 = v37 | int32(16711680)
																		v149 = int32(1)
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
										if int32(-65) < v78 {
											if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
												v147 = v37 | int32(16711680)
												v149 = int32(1)
											} else {
												if base.Ui32(int32(-12)) < base.Ui32(v35) {
													v147 = v37 | int32(16711680)
													v149 = int32(1)
												} else {
													v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
													if int32(-65) < v119 {
														v147 = v37 | int32(16711680)
														v149 = int32(1)
													} else {
														v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
														if int32(-65) < v122 {
															v147 = v37 | int32(16711680)
															v149 = int32(1)
														} else {
															v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
															if int32(-65) < v125 {
																v147 = v37 | int32(16711680)
																v149 = int32(1)
															} else {
																if base.B2i32(base.Ui32(v119) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-16))) != 0 {
																	v147 = v37 | int32(16711680)
																	v149 = int32(1)
																} else {
																	v133 = int32(4)
																	v134 = int32(65533)
																	if base.Ui32(v35) < base.Ui32(int32(-12)) {
																		v147 = v134
																		v149 = v133
																	} else {
																		if base.Ui32(v119) < base.Ui32(int32(-112)) {
																			v147 = v134
																			v149 = v133
																		} else {
																			v147 = v37 | int32(16711680)
																			v149 = int32(1)
																		}
																	}
																}
															}
														}
													}
												}
											}
										} else {
											if base.B2i32(base.Ui32(v75) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-32))) != 0 {
												if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
													v147 = v37 | int32(16711680)
													v149 = int32(1)
												} else {
													if base.Ui32(int32(-12)) < base.Ui32(v35) {
														v147 = v37 | int32(16711680)
														v149 = int32(1)
													} else {
														v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
														if int32(-65) < v119 {
															v147 = v37 | int32(16711680)
															v149 = int32(1)
														} else {
															v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
															if int32(-65) < v122 {
																v147 = v37 | int32(16711680)
																v149 = int32(1)
															} else {
																v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
																if int32(-65) < v125 {
																	v147 = v37 | int32(16711680)
																	v149 = int32(1)
																} else {
																	if base.B2i32(base.Ui32(v119) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-16))) != 0 {
																		v147 = v37 | int32(16711680)
																		v149 = int32(1)
																	} else {
																		v133 = int32(4)
																		v134 = int32(65533)
																		if base.Ui32(v35) < base.Ui32(int32(-12)) {
																			v147 = v134
																			v149 = v133
																		} else {
																			if base.Ui32(v119) < base.Ui32(int32(-112)) {
																				v147 = v134
																				v149 = v133
																			} else {
																				v147 = v37 | int32(16711680)
																				v149 = int32(1)
																			}
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v90 = int32(63)
												v92 = int32(6)
												v94 = v37<<(uint(int32(12))%32)&int32(61440) | v75&v90<<(uint(v92)%32)
												v97 = v94 | v78&v90
												v98 = int32(3)
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v94)>>(uint(v92)%32))&int32(1020))), 18127264, 4)))
												if v103 == int32(0) {
													v147 = v97
													v149 = v98
												} else {
													v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v97&int32(255)<<(uint(int32(1))%32))), 0, 2))))
													v147 = v111
													v149 = v98
												}
											}
										}
									}
								}
							}
						} else {
							v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
							if int32(-65) < v51 {
								v71 = v18 + int32(3)
								if base.Ui32(v16) < base.Ui32(v71) {
									v147 = v37 | int32(16711680)
									v149 = int32(1)
								} else {
									if base.Ui32(int32(-17)) < base.Ui32(v35) {
										if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
											v147 = v37 | int32(16711680)
											v149 = int32(1)
										} else {
											if base.Ui32(int32(-12)) < base.Ui32(v35) {
												v147 = v37 | int32(16711680)
												v149 = int32(1)
											} else {
												v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
												if int32(-65) < v119 {
													v147 = v37 | int32(16711680)
													v149 = int32(1)
												} else {
													v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
													if int32(-65) < v122 {
														v147 = v37 | int32(16711680)
														v149 = int32(1)
													} else {
														v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
														if int32(-65) < v125 {
															v147 = v37 | int32(16711680)
															v149 = int32(1)
														} else {
															if base.B2i32(base.Ui32(v119) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-16))) != 0 {
																v147 = v37 | int32(16711680)
																v149 = int32(1)
															} else {
																v133 = int32(4)
																v134 = int32(65533)
																if base.Ui32(v35) < base.Ui32(int32(-12)) {
																	v147 = v134
																	v149 = v133
																} else {
																	if base.Ui32(v119) < base.Ui32(int32(-112)) {
																		v147 = v134
																		v149 = v133
																	} else {
																		v147 = v37 | int32(16711680)
																		v149 = int32(1)
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
										if int32(-65) < v75 {
											if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
												v147 = v37 | int32(16711680)
												v149 = int32(1)
											} else {
												if base.Ui32(int32(-12)) < base.Ui32(v35) {
													v147 = v37 | int32(16711680)
													v149 = int32(1)
												} else {
													v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
													if int32(-65) < v119 {
														v147 = v37 | int32(16711680)
														v149 = int32(1)
													} else {
														v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
														if int32(-65) < v122 {
															v147 = v37 | int32(16711680)
															v149 = int32(1)
														} else {
															v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
															if int32(-65) < v125 {
																v147 = v37 | int32(16711680)
																v149 = int32(1)
															} else {
																if base.B2i32(base.Ui32(v119) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-16))) != 0 {
																	v147 = v37 | int32(16711680)
																	v149 = int32(1)
																} else {
																	v133 = int32(4)
																	v134 = int32(65533)
																	if base.Ui32(v35) < base.Ui32(int32(-12)) {
																		v147 = v134
																		v149 = v133
																	} else {
																		if base.Ui32(v119) < base.Ui32(int32(-112)) {
																			v147 = v134
																			v149 = v133
																		} else {
																			v147 = v37 | int32(16711680)
																			v149 = int32(1)
																		}
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
											if int32(-65) < v78 {
												if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
													v147 = v37 | int32(16711680)
													v149 = int32(1)
												} else {
													if base.Ui32(int32(-12)) < base.Ui32(v35) {
														v147 = v37 | int32(16711680)
														v149 = int32(1)
													} else {
														v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
														if int32(-65) < v119 {
															v147 = v37 | int32(16711680)
															v149 = int32(1)
														} else {
															v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
															if int32(-65) < v122 {
																v147 = v37 | int32(16711680)
																v149 = int32(1)
															} else {
																v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
																if int32(-65) < v125 {
																	v147 = v37 | int32(16711680)
																	v149 = int32(1)
																} else {
																	if base.B2i32(base.Ui32(v119) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-16))) != 0 {
																		v147 = v37 | int32(16711680)
																		v149 = int32(1)
																	} else {
																		v133 = int32(4)
																		v134 = int32(65533)
																		if base.Ui32(v35) < base.Ui32(int32(-12)) {
																			v147 = v134
																			v149 = v133
																		} else {
																			if base.Ui32(v119) < base.Ui32(int32(-112)) {
																				v147 = v134
																				v149 = v133
																			} else {
																				v147 = v37 | int32(16711680)
																				v149 = int32(1)
																			}
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												if base.B2i32(base.Ui32(v75) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-32))) != 0 {
													if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
														v147 = v37 | int32(16711680)
														v149 = int32(1)
													} else {
														if base.Ui32(int32(-12)) < base.Ui32(v35) {
															v147 = v37 | int32(16711680)
															v149 = int32(1)
														} else {
															v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
															if int32(-65) < v119 {
																v147 = v37 | int32(16711680)
																v149 = int32(1)
															} else {
																v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
																if int32(-65) < v122 {
																	v147 = v37 | int32(16711680)
																	v149 = int32(1)
																} else {
																	v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
																	if int32(-65) < v125 {
																		v147 = v37 | int32(16711680)
																		v149 = int32(1)
																	} else {
																		if base.B2i32(base.Ui32(v119) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-16))) != 0 {
																			v147 = v37 | int32(16711680)
																			v149 = int32(1)
																		} else {
																			v133 = int32(4)
																			v134 = int32(65533)
																			if base.Ui32(v35) < base.Ui32(int32(-12)) {
																				v147 = v134
																				v149 = v133
																			} else {
																				if base.Ui32(v119) < base.Ui32(int32(-112)) {
																					v147 = v134
																					v149 = v133
																				} else {
																					v147 = v37 | int32(16711680)
																					v149 = int32(1)
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v90 = int32(63)
													v92 = int32(6)
													v94 = v37<<(uint(int32(12))%32)&int32(61440) | v75&v90<<(uint(v92)%32)
													v97 = v94 | v78&v90
													v98 = int32(3)
													v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v94)>>(uint(v92)%32))&int32(1020))), 18127264, 4)))
													if v103 == int32(0) {
														v147 = v97
														v149 = v98
													} else {
														v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v97&int32(255)<<(uint(int32(1))%32))), 0, 2))))
														v147 = v111
														v149 = v98
													}
												}
											}
										}
									}
								}
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35&int32(28))), 18127264, 4)))
								v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+(v51&int32(63)|v35<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
								v147 = v67
								v149 = int32(2)
							}
						}
					}
				}
			}
		}
		v153 = base.B2i32(base.Ui32(v15) <= base.Ui32(v20))
		if base.Ui32(v15) <= base.Ui32(v20) {
			v265 = int32(0)
			v266 = v31
		} else {
			v154 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
			v156 = v154 & int32(255)
			if int32(0) <= v154 {
				v159 = int32(1)
				v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156<<(uint(v159)%32))), 8964432, 2))))
				v265 = v159
				v266 = v162
			} else {
				if base.Ui32(v154) < base.Ui32(int32(-62)) {
					v265 = int32(1)
					v266 = v156 | int32(16711680)
				} else {
					v166 = v20 + int32(2)
					if base.Ui32(v15) < base.Ui32(v166) {
						v265 = int32(1)
						v266 = v156 | int32(16711680)
					} else {
						if base.Ui32(int32(-33)) < base.Ui32(v154) {
							v190 = v20 + int32(3)
							if base.Ui32(v15) < base.Ui32(v190) {
								v265 = int32(1)
								v266 = v156 | int32(16711680)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v154) {
									if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
										v265 = int32(1)
										v266 = v156 | int32(16711680)
									} else {
										if base.Ui32(int32(-12)) < base.Ui32(v154) {
											v265 = int32(1)
											v266 = v156 | int32(16711680)
										} else {
											v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
											if int32(-65) < v238 {
												v265 = int32(1)
												v266 = v156 | int32(16711680)
											} else {
												v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
												if int32(-65) < v241 {
													v265 = int32(1)
													v266 = v156 | int32(16711680)
												} else {
													v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
													if int32(-65) < v244 {
														v265 = int32(1)
														v266 = v156 | int32(16711680)
													} else {
														if base.B2i32(base.Ui32(v238) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-16))) != 0 {
															v265 = int32(1)
															v266 = v156 | int32(16711680)
														} else {
															v252 = int32(4)
															v253 = int32(65533)
															if base.Ui32(v154) < base.Ui32(int32(-12)) {
																v265 = v252
																v266 = v253
															} else {
																if base.Ui32(v238) < base.Ui32(int32(-112)) {
																	v265 = v252
																	v266 = v253
																} else {
																	v265 = int32(1)
																	v266 = v156 | int32(16711680)
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									v194 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
									if int32(-65) < v194 {
										if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
											v265 = int32(1)
											v266 = v156 | int32(16711680)
										} else {
											if base.Ui32(int32(-12)) < base.Ui32(v154) {
												v265 = int32(1)
												v266 = v156 | int32(16711680)
											} else {
												v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
												if int32(-65) < v238 {
													v265 = int32(1)
													v266 = v156 | int32(16711680)
												} else {
													v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
													if int32(-65) < v241 {
														v265 = int32(1)
														v266 = v156 | int32(16711680)
													} else {
														v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
														if int32(-65) < v244 {
															v265 = int32(1)
															v266 = v156 | int32(16711680)
														} else {
															if base.B2i32(base.Ui32(v238) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-16))) != 0 {
																v265 = int32(1)
																v266 = v156 | int32(16711680)
															} else {
																v252 = int32(4)
																v253 = int32(65533)
																if base.Ui32(v154) < base.Ui32(int32(-12)) {
																	v265 = v252
																	v266 = v253
																} else {
																	if base.Ui32(v238) < base.Ui32(int32(-112)) {
																		v265 = v252
																		v266 = v253
																	} else {
																		v265 = int32(1)
																		v266 = v156 | int32(16711680)
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										v197 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
										if int32(-65) < v197 {
											if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
												v265 = int32(1)
												v266 = v156 | int32(16711680)
											} else {
												if base.Ui32(int32(-12)) < base.Ui32(v154) {
													v265 = int32(1)
													v266 = v156 | int32(16711680)
												} else {
													v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
													if int32(-65) < v238 {
														v265 = int32(1)
														v266 = v156 | int32(16711680)
													} else {
														v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
														if int32(-65) < v241 {
															v265 = int32(1)
															v266 = v156 | int32(16711680)
														} else {
															v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
															if int32(-65) < v244 {
																v265 = int32(1)
																v266 = v156 | int32(16711680)
															} else {
																if base.B2i32(base.Ui32(v238) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-16))) != 0 {
																	v265 = int32(1)
																	v266 = v156 | int32(16711680)
																} else {
																	v252 = int32(4)
																	v253 = int32(65533)
																	if base.Ui32(v154) < base.Ui32(int32(-12)) {
																		v265 = v252
																		v266 = v253
																	} else {
																		if base.Ui32(v238) < base.Ui32(int32(-112)) {
																			v265 = v252
																			v266 = v253
																		} else {
																			v265 = int32(1)
																			v266 = v156 | int32(16711680)
																		}
																	}
																}
															}
														}
													}
												}
											}
										} else {
											if base.B2i32(base.Ui32(v194) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-32))) != 0 {
												if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
													v265 = int32(1)
													v266 = v156 | int32(16711680)
												} else {
													if base.Ui32(int32(-12)) < base.Ui32(v154) {
														v265 = int32(1)
														v266 = v156 | int32(16711680)
													} else {
														v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
														if int32(-65) < v238 {
															v265 = int32(1)
															v266 = v156 | int32(16711680)
														} else {
															v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
															if int32(-65) < v241 {
																v265 = int32(1)
																v266 = v156 | int32(16711680)
															} else {
																v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
																if int32(-65) < v244 {
																	v265 = int32(1)
																	v266 = v156 | int32(16711680)
																} else {
																	if base.B2i32(base.Ui32(v238) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-16))) != 0 {
																		v265 = int32(1)
																		v266 = v156 | int32(16711680)
																	} else {
																		v252 = int32(4)
																		v253 = int32(65533)
																		if base.Ui32(v154) < base.Ui32(int32(-12)) {
																			v265 = v252
																			v266 = v253
																		} else {
																			if base.Ui32(v238) < base.Ui32(int32(-112)) {
																				v265 = v252
																				v266 = v253
																			} else {
																				v265 = int32(1)
																				v266 = v156 | int32(16711680)
																			}
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v209 = int32(63)
												v211 = int32(6)
												v213 = v156<<(uint(int32(12))%32)&int32(61440) | v194&v209<<(uint(v211)%32)
												v216 = v213 | v197&v209
												v217 = int32(3)
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v213)>>(uint(v211)%32))&int32(1020))), 18127264, 4)))
												if v222 == int32(0) {
													v265 = v217
													v266 = v216
												} else {
													v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+v216&int32(255)<<(uint(int32(1))%32))), 0, 2))))
													v265 = v217
													v266 = v230
												}
											}
										}
									}
								}
							}
						} else {
							v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
							if int32(-65) < v170 {
								v190 = v20 + int32(3)
								if base.Ui32(v15) < base.Ui32(v190) {
									v265 = int32(1)
									v266 = v156 | int32(16711680)
								} else {
									if base.Ui32(int32(-17)) < base.Ui32(v154) {
										if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
											v265 = int32(1)
											v266 = v156 | int32(16711680)
										} else {
											if base.Ui32(int32(-12)) < base.Ui32(v154) {
												v265 = int32(1)
												v266 = v156 | int32(16711680)
											} else {
												v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
												if int32(-65) < v238 {
													v265 = int32(1)
													v266 = v156 | int32(16711680)
												} else {
													v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
													if int32(-65) < v241 {
														v265 = int32(1)
														v266 = v156 | int32(16711680)
													} else {
														v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
														if int32(-65) < v244 {
															v265 = int32(1)
															v266 = v156 | int32(16711680)
														} else {
															if base.B2i32(base.Ui32(v238) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-16))) != 0 {
																v265 = int32(1)
																v266 = v156 | int32(16711680)
															} else {
																v252 = int32(4)
																v253 = int32(65533)
																if base.Ui32(v154) < base.Ui32(int32(-12)) {
																	v265 = v252
																	v266 = v253
																} else {
																	if base.Ui32(v238) < base.Ui32(int32(-112)) {
																		v265 = v252
																		v266 = v253
																	} else {
																		v265 = int32(1)
																		v266 = v156 | int32(16711680)
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										v194 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
										if int32(-65) < v194 {
											if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
												v265 = int32(1)
												v266 = v156 | int32(16711680)
											} else {
												if base.Ui32(int32(-12)) < base.Ui32(v154) {
													v265 = int32(1)
													v266 = v156 | int32(16711680)
												} else {
													v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
													if int32(-65) < v238 {
														v265 = int32(1)
														v266 = v156 | int32(16711680)
													} else {
														v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
														if int32(-65) < v241 {
															v265 = int32(1)
															v266 = v156 | int32(16711680)
														} else {
															v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
															if int32(-65) < v244 {
																v265 = int32(1)
																v266 = v156 | int32(16711680)
															} else {
																if base.B2i32(base.Ui32(v238) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-16))) != 0 {
																	v265 = int32(1)
																	v266 = v156 | int32(16711680)
																} else {
																	v252 = int32(4)
																	v253 = int32(65533)
																	if base.Ui32(v154) < base.Ui32(int32(-12)) {
																		v265 = v252
																		v266 = v253
																	} else {
																		if base.Ui32(v238) < base.Ui32(int32(-112)) {
																			v265 = v252
																			v266 = v253
																		} else {
																			v265 = int32(1)
																			v266 = v156 | int32(16711680)
																		}
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v197 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
											if int32(-65) < v197 {
												if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
													v265 = int32(1)
													v266 = v156 | int32(16711680)
												} else {
													if base.Ui32(int32(-12)) < base.Ui32(v154) {
														v265 = int32(1)
														v266 = v156 | int32(16711680)
													} else {
														v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
														if int32(-65) < v238 {
															v265 = int32(1)
															v266 = v156 | int32(16711680)
														} else {
															v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
															if int32(-65) < v241 {
																v265 = int32(1)
																v266 = v156 | int32(16711680)
															} else {
																v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
																if int32(-65) < v244 {
																	v265 = int32(1)
																	v266 = v156 | int32(16711680)
																} else {
																	if base.B2i32(base.Ui32(v238) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-16))) != 0 {
																		v265 = int32(1)
																		v266 = v156 | int32(16711680)
																	} else {
																		v252 = int32(4)
																		v253 = int32(65533)
																		if base.Ui32(v154) < base.Ui32(int32(-12)) {
																			v265 = v252
																			v266 = v253
																		} else {
																			if base.Ui32(v238) < base.Ui32(int32(-112)) {
																				v265 = v252
																				v266 = v253
																			} else {
																				v265 = int32(1)
																				v266 = v156 | int32(16711680)
																			}
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												if base.B2i32(base.Ui32(v194) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-32))) != 0 {
													if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
														v265 = int32(1)
														v266 = v156 | int32(16711680)
													} else {
														if base.Ui32(int32(-12)) < base.Ui32(v154) {
															v265 = int32(1)
															v266 = v156 | int32(16711680)
														} else {
															v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
															if int32(-65) < v238 {
																v265 = int32(1)
																v266 = v156 | int32(16711680)
															} else {
																v241 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
																if int32(-65) < v241 {
																	v265 = int32(1)
																	v266 = v156 | int32(16711680)
																} else {
																	v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
																	if int32(-65) < v244 {
																		v265 = int32(1)
																		v266 = v156 | int32(16711680)
																	} else {
																		if base.B2i32(base.Ui32(v238) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v154) <= base.Ui32(int32(-16))) != 0 {
																			v265 = int32(1)
																			v266 = v156 | int32(16711680)
																		} else {
																			v252 = int32(4)
																			v253 = int32(65533)
																			if base.Ui32(v154) < base.Ui32(int32(-12)) {
																				v265 = v252
																				v266 = v253
																			} else {
																				if base.Ui32(v238) < base.Ui32(int32(-112)) {
																					v265 = v252
																					v266 = v253
																				} else {
																					v265 = int32(1)
																					v266 = v156 | int32(16711680)
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v209 = int32(63)
													v211 = int32(6)
													v213 = v156<<(uint(int32(12))%32)&int32(61440) | v194&v209<<(uint(v211)%32)
													v216 = v213 | v197&v209
													v217 = int32(3)
													v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v213)>>(uint(v211)%32))&int32(1020))), 18127264, 4)))
													if v222 == int32(0) {
														v265 = v217
														v266 = v216
													} else {
														v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+v216&int32(255)<<(uint(int32(1))%32))), 0, 2))))
														v265 = v217
														v266 = v230
													}
												}
											}
										}
									}
								}
							} else {
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154&int32(28))), 18127264, 4)))
								v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+(v170&int32(63)|v154<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
								v265 = int32(2)
								v266 = v186
							}
						}
					}
				}
			}
		}
		if v153&v34 != 0 {
			break
		} else {
			if v147 != v266 {
				break
			} else {
				v18 = v18 + v149
				v20 = v265 + v20
				continue
			}
			break
		}
		break
	}
	return v147 - v266
}
func F_my_strnncollsp_utf8mb4_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v110 int32
	_ = v110
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v277 int32
	_ = v277
	var v310 int32
	_ = v310
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v352 int32
	_ = v352
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v446 int32
	_ = v446
	var v479 int32
	_ = v479
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = l3 + l4
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v494
L2:
	;
	v17 = l1 + l2
	v19 = l1
	v21 = l3
	goto L5
L3:
	;
	v341 = l3
	goto L4
L4:
	;
	v352 = v14 + int32(12)
	if base.Ui32(v16) <= base.Ui32(v341) {
		goto L68
	} else {
		goto L69
	}
L5:
	;
	v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v31 = v29 & int32(255)
	if v29 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v341 = v331
	goto L4
L7:
	;
	if base.Ui32(v336) < base.Ui32(v17) {
		v19 = v336
		v21 = v331
		goto L5
	} else {
		goto L66
	}
L8:
	;
	v183 = v14 + int32(12)
	if base.Ui32(v16) <= base.Ui32(v21) {
		goto L37
	} else {
		goto L38
	}
L9:
	;
	if base.Ui32(v29) < base.Ui32(int32(-62)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v135 = v31
	goto L11
L11:
	;
	v139 = int32(1)
	v141 = v19 + int32(4)
	if base.Ui32(v17) < base.Ui32(v141) {
		v177 = v135
		v178 = v139
		goto L8
	} else {
		goto L31
	}
L12:
	;
	v135 = v31 | int32(16711680)
	goto L11
L13:
	;
	v37 = v19 + int32(2)
	if base.Ui32(v17) < base.Ui32(v37) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v29) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v56 = v19 + int32(3)
	if base.Ui32(v17) < base.Ui32(v56) {
		goto L12
	} else {
		goto L18
	}
L16:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v45 = (v41 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v45) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v177 = v31<<(uint(int32(6))%32)&int32(1984) | v45
	v178 = int32(2)
	goto L8
L18:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v29) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(v17) < base.Ui32(v19+int32(4)) {
		goto L12
	} else {
		goto L24
	}
L20:
	;
	v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v60 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if int32(-65) < v63 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	if base.B2i32(base.Ui32(v60) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v29) <= base.Ui32(int32(-32))) != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v71 = int32(63)
	v177 = v63&v71 | (v60&v71<<(uint(int32(6))%32) | v29&int32(15)<<(uint(int32(12))%32))
	v178 = int32(3)
	goto L8
L24:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v29) {
		goto L12
	} else {
		goto L25
	}
L25:
	;
	v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v91 {
		goto L12
	} else {
		goto L26
	}
L26:
	;
	v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if int32(-65) < v94 {
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if int32(-65) < v97 {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	if base.B2i32(base.Ui32(v91) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v29) <= base.Ui32(int32(-16))) != 0 {
		goto L12
	} else {
		goto L29
	}
L29:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v91))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v29)) != 0 {
		goto L12
	} else {
		goto L30
	}
L30:
	;
	v110 = int32(63)
	v177 = v97&v110 | (v91&v110<<(uint(int32(12))%32) | v29&int32(7)<<(uint(int32(18))%32) | v94&v110<<(uint(int32(6))%32))
	v178 = int32(4)
	goto L8
L31:
	;
	v144 = v21 + int32(4)
	if base.Ui32(v16) < base.Ui32(v144) {
		v177 = v135
		v178 = v139
		goto L8
	} else {
		goto L32
	}
L32:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v146&int32(-2139062144) != 0 {
		v177 = v135
		v178 = v139
		goto L8
	} else {
		goto L33
	}
L33:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v149&int32(-2139062144) != 0 {
		v177 = v135
		v178 = v139
		goto L8
	} else {
		goto L34
	}
L34:
	;
	if v146 == v149 {
		v331 = v144
		v336 = v141
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v153 = int32(16)
	v156 = int32(-16711936)
	v158 = int32(8)
	v162 = int32(base.Ui32((v149^base.I32_rotr(v149, v153))&v156)>>(uint(v158)%32)) ^ base.I32_rotr(v149, v158)
	v172 = int32(base.Ui32((v146^base.I32_rotr(v146, v153))&v156)>>(uint(v158)%32)) ^ base.I32_rotr(v146, v158)
	v494 = base.B2i32(base.Ui32(v172) < base.Ui32(v162)) - base.B2i32(base.Ui32(v162) < base.Ui32(v172))
	goto L1
L36:
	;
	if v321 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = int32(32)
	v321 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v194 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v196 = v194 & int32(255)
	if v194 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if base.Ui32(v194) < base.Ui32(int32(-62)) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v310 = v196
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = v310
	v321 = int32(1)
	goto L36
L43:
	;
	v310 = v196 | int32(16711680)
	goto L42
L44:
	;
	v202 = v21 + int32(2)
	if base.Ui32(v16) < base.Ui32(v202) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v194) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v222 = v21 + int32(3)
	if base.Ui32(v16) < base.Ui32(v222) {
		goto L43
	} else {
		goto L49
	}
L47:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v210 = (v206 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v210) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = v196<<(uint(int32(6))%32)&int32(1984) | v210
	v321 = int32(2)
	goto L36
L49:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v194) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if base.Ui32(v16) < base.Ui32(v21+int32(4)) {
		goto L43
	} else {
		goto L55
	}
L51:
	;
	v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v226 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v229 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	if int32(-65) < v229 {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	if base.B2i32(base.Ui32(v226) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v194) <= base.Ui32(int32(-32))) != 0 {
		goto L50
	} else {
		goto L54
	}
L54:
	;
	v237 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = v229&v237 | (v226&v237<<(uint(int32(6))%32) | v194&int32(15)<<(uint(int32(12))%32))
	v321 = int32(3)
	goto L36
L55:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v194) {
		goto L43
	} else {
		goto L56
	}
L56:
	;
	v258 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v258 {
		goto L43
	} else {
		goto L57
	}
L57:
	;
	v261 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	if int32(-65) < v261 {
		goto L43
	} else {
		goto L58
	}
L58:
	;
	v264 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	if int32(-65) < v264 {
		goto L43
	} else {
		goto L59
	}
L59:
	;
	if base.B2i32(base.Ui32(v258) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v194) <= base.Ui32(int32(-16))) != 0 {
		goto L43
	} else {
		goto L60
	}
L60:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v258))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v194)) != 0 {
		goto L43
	} else {
		goto L61
	}
L61:
	;
	v277 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = v264&v277 | (v258&v277<<(uint(int32(12))%32) | v194&int32(7)<<(uint(int32(18))%32) | v261&v277<<(uint(int32(6))%32))
	v321 = int32(4)
	goto L36
L62:
	;
	v494 = int32(1)
	goto L1
L63:
	;
	goto L64
L64:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v326 = v177 - v325
	if v326 != 0 {
		v494 = v326
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v331 = v321 + v21
	v336 = v19 + v178
	goto L7
L66:
	;
	goto L6
L67:
	;
	if v490 != 0 {
		goto L93
	} else {
		goto L94
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = int32(32)
	v490 = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v363 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))))
	v365 = v363 & int32(255)
	if v363 < int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	if base.Ui32(v363) < base.Ui32(int32(-62)) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v479 = v365
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v479
	v490 = int32(1)
	goto L67
L74:
	;
	v479 = v365 | int32(16711680)
	goto L73
L75:
	;
	v371 = v341 + int32(2)
	if base.Ui32(v16) < base.Ui32(v371) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v363) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v391 = v341 + int32(3)
	if base.Ui32(v16) < base.Ui32(v391) {
		goto L74
	} else {
		goto L80
	}
L78:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 1, 1))))
	v379 = (v375 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v379) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v365<<(uint(int32(6))%32)&int32(1984) | v379
	v490 = int32(2)
	goto L67
L80:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v363) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	if base.Ui32(v16) < base.Ui32(v341+int32(4)) {
		goto L74
	} else {
		goto L86
	}
L82:
	;
	v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 1, 1))))
	if int32(-65) < v395 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v398 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if int32(-65) < v398 {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	if base.B2i32(base.Ui32(v395) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v363) <= base.Ui32(int32(-32))) != 0 {
		goto L81
	} else {
		goto L85
	}
L85:
	;
	v406 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v398&v406 | (v395&v406<<(uint(int32(6))%32) | v363&int32(15)<<(uint(int32(12))%32))
	v490 = int32(3)
	goto L67
L86:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v363) {
		goto L74
	} else {
		goto L87
	}
L87:
	;
	v427 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 1, 1))))
	if int32(-65) < v427 {
		goto L74
	} else {
		goto L88
	}
L88:
	;
	v430 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if int32(-65) < v430 {
		goto L74
	} else {
		goto L89
	}
L89:
	;
	v433 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	if int32(-65) < v433 {
		goto L74
	} else {
		goto L90
	}
L90:
	;
	if base.B2i32(base.Ui32(v427) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v363) <= base.Ui32(int32(-16))) != 0 {
		goto L74
	} else {
		goto L91
	}
L91:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v427))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v363)) != 0 {
		goto L74
	} else {
		goto L92
	}
L92:
	;
	v446 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v433&v446 | (v427&v446<<(uint(int32(12))%32) | v363&int32(7)<<(uint(int32(18))%32) | v430&v446<<(uint(int32(6))%32))
	v490 = int32(4)
	goto L67
L93:
	;
	v491 = int32(-1)
	goto L95
L94:
	;
	v491 = int32(0)
	goto L95
L95:
	;
	v494 = v491
	goto L1
}

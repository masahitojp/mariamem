package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_big5_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	goto L1
L1:
	;
	v27 = int32(32)
	v30 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
	if base.Ui32(v14) <= base.Ui32(v16) {
		v104 = v27
		v105 = int32(0)
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v162
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v13) <= base.Ui32(v18) {
		v148 = v27
		v149 = int32(0)
		goto L21
	} else {
		goto L22
	}
L5:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v32 = base.I32_extend8_s(v31)
	if v32 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if base.Ui32(v14) < base.Ui32(v16+int32(2)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v64 = v31
	goto L8
L8:
	;
	v66 = int32(1)
	v68 = v16 + int32(4)
	if base.Ui32(v14) < base.Ui32(v68) {
		v104 = v64
		v105 = v66
		goto L4
	} else {
		goto L16
	}
L9:
	;
	v64 = v31 | int32(65280)
	goto L8
L10:
	;
	if base.Ui32(int32(88)) < base.Ui32((v32+int32(95))&int32(255)) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v44-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32((v44+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v104 = v31<<(uint(int32(8))%32) | v44
	v105 = int32(2)
	goto L4
L15:
	;
	goto L14
L16:
	;
	v71 = v18 + int32(4)
	if base.Ui32(v13) < base.Ui32(v71) {
		v104 = v64
		v105 = v66
		goto L4
	} else {
		goto L17
	}
L17:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v73&int32(-2139062144) != 0 {
		v104 = v64
		v105 = v66
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v76&int32(-2139062144) != 0 {
		v104 = v64
		v105 = v66
		goto L4
	} else {
		goto L19
	}
L19:
	;
	if v73 == v76 {
		v16 = v68
		v18 = v71
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v80 = int32(16)
	v83 = int32(-16711936)
	v85 = int32(8)
	v89 = int32(base.Ui32((v76^base.I32_rotr(v76, v80))&v83)>>(uint(v85)%32)) ^ base.I32_rotr(v76, v85)
	v99 = int32(base.Ui32((v73^base.I32_rotr(v73, v80))&v83)>>(uint(v85)%32)) ^ base.I32_rotr(v73, v85)
	v162 = base.B2i32(base.Ui32(v99) < base.Ui32(v89)) - base.B2i32(base.Ui32(v89) < base.Ui32(v99))
	goto L3
L21:
	;
	v150 = v104 - v148
	if v150 != 0 {
		v162 = v150
		goto L3
	} else {
		goto L33
	}
L22:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v112 = base.I32_extend8_s(v111)
	if v112 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if base.Ui32(v13) < base.Ui32(v18+int32(2)) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v145 = v111
	goto L25
L25:
	;
	v148 = v145
	v149 = int32(1)
	goto L21
L26:
	;
	v145 = v111 | int32(65280)
	goto L25
L27:
	;
	if base.Ui32(int32(88)) < base.Ui32((v112+int32(95))&int32(255)) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v124-int32(127))&int32(255)) <= base.Ui32(int32(192)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if base.Ui32((v124+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L26
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v148 = v111<<(uint(int32(8))%32) | v124
	v149 = int32(2)
	goto L21
L32:
	;
	goto L31
L33:
	;
	if base.Ui32(v18) < base.Ui32(v13) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v16 = v16 + v105
	v18 = v149 + v18
	goto L1
L35:
	;
	if v30 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	return int32(0)
}
func F_my_strnncollsp_cp932_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v26 int32
	_ = v26
	var v53 int32
	_ = v53
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v158 int32
	_ = v158
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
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
	return v192
L3:
	;
	goto L2
L4:
	;
	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v131 = v129 & int32(255)
	if v129 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L5:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v124 = v115
		v128 = v119
		goto L4
	} else {
		goto L31
	}
L6:
	;
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v26 = v24 & int32(255)
	if v24 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L8
L8:
	;
	v110 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v192 = v110
		goto L3
	} else {
		goto L30
	}
L9:
	;
	v73 = int32(1)
	v75 = v14 + int32(4)
	if base.Ui32(v12) < base.Ui32(v75) {
		v115 = v73
		v119 = v72
		goto L5
	} else {
		goto L25
	}
L10:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	if base.Ui32(int32(62)) < base.Ui32((v24+int32(95))&int32(255)) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v72 = v26 << (uint(int32(8)) % 32)
	goto L9
L14:
	;
	goto L13
L15:
	;
	v72 = v26 | int32(65280)
	goto L9
L16:
	;
	if base.B2i32(v24 != int32(-128))&base.B2i32(base.Ui32(v24) < base.Ui32(int32(-96))) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if base.Ui32(int32(28)) < base.Ui32((v24+int32(32))&int32(255)) {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v53 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if int32(-3) <= v53 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L19
L21:
	;
	if base.Ui32(int32(62)) < base.Ui32((v53+int32(-64))&int32(255)) {
		goto L15
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v115 = int32(2)
	v119 = v53&int32(255) | v26<<(uint(int32(8))%32)
	goto L5
L24:
	;
	goto L23
L25:
	;
	v78 = v16 + int32(4)
	if base.Ui32(v11) < base.Ui32(v78) {
		v115 = v73
		v119 = v72
		goto L5
	} else {
		goto L26
	}
L26:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v80&int32(-2139062144) != 0 {
		v115 = v73
		v119 = v72
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v83&int32(-2139062144) != 0 {
		v115 = v73
		v119 = v72
		goto L5
	} else {
		goto L28
	}
L28:
	;
	if v80 == v83 {
		v14 = v75
		v16 = v78
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v87 = int32(16)
	v90 = int32(-16711936)
	v92 = int32(8)
	v96 = int32(base.Ui32((v83^base.I32_rotr(v83, v87))&v90)>>(uint(v92)%32)) ^ base.I32_rotr(v83, v92)
	v106 = int32(base.Ui32((v80^base.I32_rotr(v80, v87))&v90)>>(uint(v92)%32)) ^ base.I32_rotr(v80, v92)
	v192 = base.B2i32(base.Ui32(v106) < base.Ui32(v96)) - base.B2i32(base.Ui32(v96) < base.Ui32(v106))
	goto L3
L30:
	;
	v124 = v110
	v128 = int32(8192)
	goto L4
L31:
	;
	return int32(1)
L32:
	;
	if v124 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L33:
	;
	v179 = v177
	v180 = int32(1)
	goto L32
L34:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	if base.Ui32(int32(62)) < base.Ui32((v129+int32(95))&int32(255)) {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v177 = v131 << (uint(int32(8)) % 32)
	goto L33
L38:
	;
	goto L37
L39:
	;
	v177 = v131 | int32(65280)
	goto L33
L40:
	;
	if base.B2i32(v129 != int32(-128))&base.B2i32(base.Ui32(v129) < base.Ui32(int32(-96))) == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if base.Ui32(int32(28)) < base.Ui32((v129+int32(32))&int32(255)) {
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v158 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if int32(-3) <= v158 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L43
L45:
	;
	if base.Ui32(int32(62)) < base.Ui32((v158+int32(-64))&int32(255)) {
		goto L39
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v179 = v158&int32(255) | v131<<(uint(int32(8))%32)
	v180 = int32(2)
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
	v185 = v128 - v179
	if v185 != 0 {
		v192 = v185
		goto L3
	} else {
		goto L52
	}
L52:
	;
	v14 = v14 + v124
	v16 = v180 + v16
	goto L1
}
func F_my_strnncollsp_eucjpms_japanese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	v10 = l3 + l4
	v11 = l1 + l2
	v13 = l1
	v15 = l3
	goto L1
L1:
	;
	if base.Ui32(v13) < base.Ui32(v11) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	return v185
L3:
	;
	goto L2
L4:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v105 = base.I32_extend8_s(v104)
	if int32(0) <= v105 {
		goto L29
	} else {
		goto L30
	}
L5:
	;
	if base.Ui32(v15) < base.Ui32(v10) {
		v102 = v97
		v103 = v98
		goto L4
	} else {
		goto L27
	}
L6:
	;
	v97 = v22 | int32(16711680)
	v98 = int32(1)
	goto L5
L7:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	v23 = base.I32_extend8_s(v22)
	if int32(0) <= v23 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v88 = int32(0)
	if base.Ui32(v10) <= base.Ui32(v15) {
		v185 = v88
		goto L3
	} else {
		goto L26
	}
L10:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 14608000, 1))))
	v97 = v26
	v98 = int32(1)
	goto L5
L11:
	;
	goto L12
L12:
	;
	v29 = v13 + int32(2)
	if base.Ui32(v11) < base.Ui32(v29) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v23 == int32(-114) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if base.Ui32(v11) < base.Ui32(v13+int32(3)) {
		goto L6
	} else {
		goto L22
	}
L15:
	;
	v97 = v53&int32(255)<<(uint(int32(8))%32) | v22<<(uint(int32(16))%32)
	v98 = int32(2)
	goto L5
L16:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32((v33+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v53 = v33
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32((v23+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L6
L20:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32((v46+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	v53 = v46
	goto L15
L22:
	;
	if v23 != int32(-113) {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32((v67+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if base.Ui32((v74+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	v97 = v67<<(uint(int32(8))%32) | v74 | int32(9371648)
	v98 = int32(3)
	goto L5
L26:
	;
	v102 = int32(32)
	v103 = v88
	goto L4
L27:
	;
	v185 = int32(1)
	goto L3
L28:
	;
	if v103 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L29:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 14608000, 1))))
	v174 = v108
	v177 = int32(1)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v111 = v15 + int32(2)
	if base.Ui32(v10) < base.Ui32(v111) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v174 = v104 | int32(16711680)
	v177 = int32(1)
	goto L28
L33:
	;
	if v105 == int32(-114) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	if base.Ui32(v10) < base.Ui32(v15+int32(3)) {
		goto L32
	} else {
		goto L42
	}
L35:
	;
	v174 = v135&int32(255)<<(uint(int32(8))%32) | v104<<(uint(int32(16))%32)
	v177 = int32(2)
	goto L28
L36:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if base.Ui32((v115+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v135 = v115
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if base.Ui32((v105+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L34
	} else {
		goto L40
	}
L39:
	;
	goto L32
L40:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if base.Ui32((v128+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L32
	} else {
		goto L41
	}
L41:
	;
	v135 = v128
	goto L35
L42:
	;
	if v105 != int32(-113) {
		goto L32
	} else {
		goto L43
	}
L43:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if base.Ui32((v149+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L32
	} else {
		goto L44
	}
L44:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if base.Ui32((v156+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L32
	} else {
		goto L45
	}
L45:
	;
	v174 = v149<<(uint(int32(8))%32) | v156 | int32(9371648)
	v177 = int32(3)
	goto L28
L46:
	;
	return int32(-1)
L47:
	;
	goto L48
L48:
	;
	v182 = v102 - v174
	if v182 != 0 {
		v185 = v182
		goto L3
	} else {
		goto L49
	}
L49:
	;
	v13 = v13 + v103
	v15 = v15 + v177
	goto L1
}
func F_my_strnncollsp_gb2312_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(32)
		v26 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v59 = v23
			v60 = int32(0)
		} else {
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v28 = base.I32_extend8_s(v27)
			if int32(0) <= v28 {
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 15305056, 1))))
				v56 = v31
				v59 = v56
				v60 = int32(1)
			} else {
				if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
					v56 = v27 | int32(65280)
					v59 = v56
					v60 = int32(1)
				} else {
					if base.Ui32(int32(86)) < base.Ui32((v28+int32(95))&int32(255)) {
						v56 = v27 | int32(65280)
						v59 = v56
						v60 = int32(1)
					} else {
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
						if base.Ui32((v41+int32(1))&int32(255)) < base.Ui32(int32(162)) {
							v56 = v27 | int32(65280)
							v59 = v56
							v60 = int32(1)
						} else {
							v59 = v27<<(uint(int32(8))%32) | v41
							v60 = int32(2)
						}
					}
				}
			}
		}
		v62 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v94 = v23
			v96 = int32(0)
		} else {
			v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v64 = base.I32_extend8_s(v63)
			if int32(0) <= v64 {
				v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 15305056, 1))))
				v92 = v67
				v94 = v92
				v96 = int32(1)
			} else {
				if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
					v92 = v63 | int32(65280)
					v94 = v92
					v96 = int32(1)
				} else {
					if base.Ui32(int32(86)) < base.Ui32((v64+int32(95))&int32(255)) {
						v92 = v63 | int32(65280)
						v94 = v92
						v96 = int32(1)
					} else {
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
						if base.Ui32((v77+int32(1))&int32(255)) < base.Ui32(int32(162)) {
							v92 = v63 | int32(65280)
							v94 = v92
							v96 = int32(1)
						} else {
							v94 = v63<<(uint(int32(8))%32) | v77
							v96 = int32(2)
						}
					}
				}
			}
		}
		if v26&v62 != 0 {
			break
		} else {
			if v59 != v94 {
				break
			} else {
				v14 = v60 + v14
				v16 = v16 + v96
				continue
			}
			break
		}
		break
	}
	return v59 - v94
}
func F_my_strnncollsp_gbk_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	v12 = l3 + l4
	v13 = l1 + l2
	v15 = l1
	v17 = l3
	for {
		v25 = int32(32)
		v28 = base.B2i32(base.Ui32(v13) <= base.Ui32(v15))
		if base.Ui32(v13) <= base.Ui32(v15) {
			v80 = v25
			v82 = int32(0)
		} else {
			v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
			v31 = v29 & int32(255)
			if int32(0) <= v29 {
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 18505328, 1))))
				v77 = v34
				v80 = v77
				v82 = int32(1)
			} else {
				if base.Ui32(v13) < base.Ui32(v15+int32(2)) {
					v77 = v31 | int32(65280)
					v80 = v77
					v82 = int32(1)
				} else {
					if v31 == int32(128) {
						v77 = v31 | int32(65280)
						v80 = v77
						v82 = int32(1)
					} else {
						if v31 == int32(255) {
							v77 = v31 | int32(65280)
							v80 = v77
							v82 = int32(1)
						} else {
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
							v43 = base.I32_extend8_s(v42)
							if int32(-1) <= v43 {
								if base.Ui32((v42-int32(127))&int32(255)) < base.Ui32(int32(193)) {
									v77 = v31 | int32(65280)
									v80 = v77
									v82 = int32(1)
								} else {
									if v43 < int32(0) {
										v58 = int32(-130)
									} else {
										v58 = int32(-128)
									}
									v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42<<(uint(int32(1))%32)+v58+v31*int32(380)+int32(15475060))), 0, 2))))
									v80 = (v65 - int32(32512)) & int32(65535)
									v82 = int32(2)
								}
							} else {
								if v43 < int32(0) {
									v58 = int32(-130)
								} else {
									v58 = int32(-128)
								}
								v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42<<(uint(int32(1))%32)+v58+v31*int32(380)+int32(15475060))), 0, 2))))
								v80 = (v65 - int32(32512)) & int32(65535)
								v82 = int32(2)
							}
						}
					}
				}
			}
		}
		v84 = base.B2i32(base.Ui32(v12) <= base.Ui32(v17))
		if base.Ui32(v12) <= base.Ui32(v17) {
			v136 = v25
			v138 = int32(0)
		} else {
			v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
			v87 = v85 & int32(255)
			if int32(0) <= v85 {
				v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 18505328, 1))))
				v133 = v90
				v136 = v133
				v138 = int32(1)
			} else {
				if base.Ui32(v12) < base.Ui32(v17+int32(2)) {
					v133 = v87 | int32(65280)
					v136 = v133
					v138 = int32(1)
				} else {
					if v87 == int32(128) {
						v133 = v87 | int32(65280)
						v136 = v133
						v138 = int32(1)
					} else {
						if v87 == int32(255) {
							v133 = v87 | int32(65280)
							v136 = v133
							v138 = int32(1)
						} else {
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
							v99 = base.I32_extend8_s(v98)
							if int32(-1) <= v99 {
								if base.Ui32((v98-int32(127))&int32(255)) < base.Ui32(int32(193)) {
									v133 = v87 | int32(65280)
									v136 = v133
									v138 = int32(1)
								} else {
									if v99 < int32(0) {
										v114 = int32(-130)
									} else {
										v114 = int32(-128)
									}
									v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(1))%32)+v114+v87*int32(380)+int32(15475060))), 0, 2))))
									v136 = (v121 - int32(32512)) & int32(65535)
									v138 = int32(2)
								}
							} else {
								if v99 < int32(0) {
									v114 = int32(-130)
								} else {
									v114 = int32(-128)
								}
								v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(1))%32)+v114+v87*int32(380)+int32(15475060))), 0, 2))))
								v136 = (v121 - int32(32512)) & int32(65535)
								v138 = int32(2)
							}
						}
					}
				}
			}
		}
		if v28&v84 != 0 {
			break
		} else {
			if v80 != v136 {
				break
			} else {
				v15 = v15 + v82
				v17 = v138 + v17
				continue
			}
			break
		}
		break
	}
	return v80 - v136
}
func F_my_strnncollsp_latin1_de(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	v6 = int32(0)
	v9 = l3 + l4
	v10 = l1 + l2
	v14 = l1
	v15 = v6
	v16 = l3
	v17 = v6
	goto L5
L1:
	;
	if base.Ui32(v9) <= base.Ui32(v16) {
		goto L34
	} else {
		goto L35
	}
L2:
	;
	if base.Ui32(v10) <= base.Ui32(v14) {
		goto L1
	} else {
		goto L20
	}
L3:
	;
	if v15&int32(255) == int32(0) {
		goto L1
	} else {
		goto L19
	}
L4:
	;
	if v17&int32(255) == int32(0) {
		goto L2
	} else {
		goto L18
	}
L5:
	;
	if base.B2i32(v17&int32(255) == int32(0))&base.B2i32(base.Ui32(v10) <= base.Ui32(v14)) != 0 {
		goto L3
	} else {
		goto L7
	}
L6:
	;
	v62 = int32(255)
	return v41&v62 - v55&v62
L7:
	;
	if base.B2i32(v15&int32(255) == int32(0))&base.B2i32(base.Ui32(v9) <= base.Ui32(v16)) != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	if v17&int32(255) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v15&int32(255) != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v41 = v17
	v42 = v14
	v44 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 15916992, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 15917248, 1))))
	v41 = v37
	v42 = v14 + int32(1)
	v44 = v40
	goto L9
L13:
	;
	v57 = int32(255)
	if v41&v57 == v55&v57 {
		v14 = v42
		v15 = v56
		v16 = v54
		v17 = v44
		goto L5
	} else {
		goto L17
	}
L14:
	;
	v54 = v16
	v55 = v15
	v56 = int32(0)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 15916992, 1))))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 15917248, 1))))
	v54 = v16 + int32(1)
	v55 = v49
	v56 = v52
	goto L13
L17:
	;
	goto L6
L18:
	;
	return int32(1)
L19:
	;
	return int32(-1)
L20:
	;
	v81 = v10 - v14
	if v81 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	return v104
L22:
	;
	v83 = v14
	v84 = v81
	goto L25
L23:
	;
	goto L24
L24:
	;
	v104 = int32(0)
	goto L21
L25:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if base.Ui32(v86) < base.Ui32(int32(32)) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v104 = int32(-1)
	goto L21
L28:
	;
	goto L29
L29:
	;
	if v86 != int32(32) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v104 = int32(1)
	goto L21
L31:
	;
	goto L32
L32:
	;
	v93 = int32(1)
	v96 = v84 - v93
	if v96 != 0 {
		v83 = v83 + v93
		v84 = v96
		goto L25
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	return int32(0)
L35:
	;
	goto L36
L36:
	;
	v110 = v9 - v16
	if v110 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	return int32(0) - v133
L38:
	;
	v112 = v16
	v113 = v110
	goto L41
L39:
	;
	goto L40
L40:
	;
	v133 = int32(0)
	goto L37
L41:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if base.Ui32(v115) < base.Ui32(int32(32)) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	v133 = int32(-1)
	goto L37
L44:
	;
	goto L45
L45:
	;
	if v115 != int32(32) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v133 = int32(1)
	goto L37
L47:
	;
	goto L48
L48:
	;
	v122 = int32(1)
	v125 = v113 - v122
	if v125 != 0 {
		v112 = v112 + v122
		v113 = v125
		goto L41
	} else {
		goto L49
	}
L49:
	;
	goto L42
}
func F_my_strnncollsp_nchars_ucs2_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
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
		v45 = v27
		v46 = v28
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v71
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v60 = v28
		v61 = v27
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if base.Ui32(v18+int32(2)) <= base.Ui32(v16) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v45 = int32(2)
	v46 = v37 | v32<<(uint(int32(8))%32)
	goto L6
L9:
	;
	goto L10
L10:
	;
	v45 = int32(1)
	v46 = v32 | int32(16711680)
	goto L6
L11:
	;
	v62 = v46 - v60
	if v62 != 0 {
		v71 = v62
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if base.Ui32(v20+int32(2)) <= base.Ui32(v15) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v60 = v52 | v48<<(uint(int32(8))%32)
	v61 = int32(2)
	goto L11
L14:
	;
	goto L15
L15:
	;
	v60 = v48 | int32(16711680)
	v61 = int32(1)
	goto L11
L16:
	;
	goto L5
L17:
	;
	v63 = int32(0)
	if v31&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v71 = v63
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v69 = v22 - int32(1)
	if v69 != 0 {
		v18 = v18 + v45
		v20 = v20 + v61
		v22 = v69
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v71 = v63
	goto L16
}
func F_my_strnncollsp_ucs2_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32<<(uint(v37)%32))), 18129440, 4)))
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
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59<<(uint(v64)%32))), 18129440, 4)))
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
func F_my_strnncollsp_ujis_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v233 int32
	_ = v233
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	goto L1
L1:
	;
	v27 = int32(32)
	v30 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
	if base.Ui32(v14) <= base.Ui32(v16) {
		v139 = v27
		v140 = int32(0)
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v233
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v13) <= base.Ui32(v18) {
		v218 = v27
		v220 = int32(0)
		goto L28
	} else {
		goto L29
	}
L5:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v32 = base.I32_extend8_s(v31)
	if v32 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v36 = v16 + int32(2)
	if base.Ui32(v14) < base.Ui32(v36) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v99 = v31
	goto L8
L8:
	;
	v101 = int32(1)
	v103 = v16 + int32(4)
	if base.Ui32(v14) < base.Ui32(v103) {
		v139 = v99
		v140 = v101
		goto L4
	} else {
		goto L23
	}
L9:
	;
	v99 = v31 | int32(16711680)
	goto L8
L10:
	;
	if v32 == int32(-114) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	if base.Ui32(v14) < base.Ui32(v16+int32(3)) {
		goto L9
	} else {
		goto L19
	}
L12:
	;
	v139 = v60&int32(255)<<(uint(int32(8))%32) | v31<<(uint(int32(16))%32)
	v140 = int32(2)
	goto L4
L13:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v40+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v60 = v40
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if base.Ui32((v32+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L9
L17:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v53+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v60 = v53
	goto L12
L19:
	;
	if v32 != int32(-113) {
		goto L9
	} else {
		goto L20
	}
L20:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v74+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if base.Ui32((v81+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L9
	} else {
		goto L22
	}
L22:
	;
	v139 = v74<<(uint(int32(8))%32) | v81 | int32(9371648)
	v140 = int32(3)
	goto L4
L23:
	;
	v106 = v18 + int32(4)
	if base.Ui32(v13) < base.Ui32(v106) {
		v139 = v99
		v140 = v101
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v108&int32(-2139062144) != 0 {
		v139 = v99
		v140 = v101
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v111&int32(-2139062144) != 0 {
		v139 = v99
		v140 = v101
		goto L4
	} else {
		goto L26
	}
L26:
	;
	if v108 == v111 {
		v16 = v103
		v18 = v106
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v115 = int32(16)
	v118 = int32(-16711936)
	v120 = int32(8)
	v124 = int32(base.Ui32((v111^base.I32_rotr(v111, v115))&v118)>>(uint(v120)%32)) ^ base.I32_rotr(v111, v120)
	v134 = int32(base.Ui32((v108^base.I32_rotr(v108, v115))&v118)>>(uint(v120)%32)) ^ base.I32_rotr(v108, v120)
	v233 = base.B2i32(base.Ui32(v134) < base.Ui32(v124)) - base.B2i32(base.Ui32(v124) < base.Ui32(v134))
	goto L3
L28:
	;
	v221 = v139 - v218
	if v221 != 0 {
		v233 = v221
		goto L3
	} else {
		goto L47
	}
L29:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v147 = base.I32_extend8_s(v146)
	if v147 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v151 = v18 + int32(2)
	if base.Ui32(v13) < base.Ui32(v151) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v214 = v146
	goto L32
L32:
	;
	v218 = v214
	v220 = int32(1)
	goto L28
L33:
	;
	v214 = v146 | int32(16711680)
	goto L32
L34:
	;
	if v147 == int32(-114) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	if base.Ui32(v13) < base.Ui32(v18+int32(3)) {
		goto L33
	} else {
		goto L43
	}
L36:
	;
	v218 = v175&int32(255)<<(uint(int32(8))%32) | v146<<(uint(int32(16))%32)
	v220 = int32(2)
	goto L28
L37:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v155+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v175 = v155
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32((v147+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L35
	} else {
		goto L41
	}
L40:
	;
	goto L33
L41:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v168+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L33
	} else {
		goto L42
	}
L42:
	;
	v175 = v168
	goto L36
L43:
	;
	if v147 != int32(-113) {
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v189+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if base.Ui32((v196+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L33
	} else {
		goto L46
	}
L46:
	;
	v218 = v189<<(uint(int32(8))%32) | v196 | int32(9371648)
	v220 = int32(3)
	goto L28
L47:
	;
	if base.Ui32(v18) < base.Ui32(v13) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v16 = v16 + v140
	v18 = v220 + v18
	goto L1
L49:
	;
	if v30 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	return int32(0)
}

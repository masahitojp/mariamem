package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_nchars_cp932_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v61 int32
	_ = v61
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v115 int32
	_ = v115
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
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
	v28 = int32(8192)
	v31 = base.B2i32(base.Ui32(v16) <= base.Ui32(v18))
	if base.Ui32(v16) <= base.Ui32(v18) {
		v82 = v28
		v84 = v27
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v148
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v136 = v27
		v137 = v28
		goto L24
	} else {
		goto L25
	}
L7:
	;
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v34 = v32 & int32(255)
	if v32 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v82 = v80
	v84 = int32(1)
	goto L6
L9:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	if base.Ui32(int32(62)) < base.Ui32((v32+int32(95))&int32(255)) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v80 = v34 << (uint(int32(8)) % 32)
	goto L8
L13:
	;
	goto L12
L14:
	;
	v80 = v34 | int32(65280)
	goto L8
L15:
	;
	if base.B2i32(v32 != int32(-128))&base.B2i32(base.Ui32(v32) < base.Ui32(int32(-96))) == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(int32(28)) < base.Ui32((v32+int32(32))&int32(255)) {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-3) <= v61 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	if base.Ui32(int32(62)) < base.Ui32((v61+int32(-64))&int32(255)) {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v82 = v61&int32(255) | v34<<(uint(int32(8))%32)
	v84 = int32(2)
	goto L6
L23:
	;
	goto L22
L24:
	;
	v138 = v82 - v137
	if v138 != 0 {
		v148 = v138
		goto L42
	} else {
		goto L43
	}
L25:
	;
	v86 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v88 = v86 & int32(255)
	if v86 < int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v136 = int32(1)
	v137 = v134
	goto L24
L27:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	if base.Ui32(int32(62)) < base.Ui32((v86+int32(95))&int32(255)) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v134 = v88 << (uint(int32(8)) % 32)
	goto L26
L31:
	;
	goto L30
L32:
	;
	v134 = v88 | int32(65280)
	goto L26
L33:
	;
	if base.B2i32(v86 != int32(-128))&base.B2i32(base.Ui32(v86) < base.Ui32(int32(-96))) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if base.Ui32(int32(28)) < base.Ui32((v86+int32(32))&int32(255)) {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-3) <= v115 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	if base.Ui32(int32(62)) < base.Ui32((v115+int32(-64))&int32(255)) {
		goto L32
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v136 = int32(2)
	v137 = v115&int32(255) | v88<<(uint(int32(8))%32)
	goto L24
L41:
	;
	goto L40
L42:
	;
	goto L5
L43:
	;
	v139 = int32(0)
	if v31&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v148 = v139
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v145 = v22 - int32(1)
	if v145 != 0 {
		v18 = v18 + v84
		v20 = v136 + v20
		v22 = v145
		goto L4
	} else {
		goto L45
	}
L45:
	;
	v148 = v139
	goto L42
}
func F_my_strnncollsp_nchars_cp932_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v43 int32
	_ = v43
	var v62 int32
	_ = v62
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v117 int32
	_ = v117
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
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
	v28 = int32(8192)
	v31 = base.B2i32(base.Ui32(v16) <= base.Ui32(v18))
	if base.Ui32(v16) <= base.Ui32(v18) {
		v83 = v28
		v85 = v27
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v150
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v138 = v27
		v139 = v28
		goto L24
	} else {
		goto L25
	}
L7:
	;
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v34 = v32 & int32(255)
	if v32 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v83 = v81
	v85 = int32(1)
	goto L6
L9:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	if base.Ui32(int32(62)) < base.Ui32((v32+int32(95))&int32(255)) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 13782976, 1))))
	v81 = v43 << (uint(int32(8)) % 32)
	goto L8
L13:
	;
	goto L12
L14:
	;
	v81 = v34 | int32(65280)
	goto L8
L15:
	;
	if base.B2i32(v32 != int32(-128))&base.B2i32(base.Ui32(v32) < base.Ui32(int32(-96))) == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(int32(28)) < base.Ui32((v32+int32(32))&int32(255)) {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-3) <= v62 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	if base.Ui32(int32(62)) < base.Ui32((v62+int32(-64))&int32(255)) {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v83 = v62&int32(255) | v34<<(uint(int32(8))%32)
	v85 = int32(2)
	goto L6
L23:
	;
	goto L22
L24:
	;
	v140 = v83 - v139
	if v140 != 0 {
		v150 = v140
		goto L42
	} else {
		goto L43
	}
L25:
	;
	v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v89 = v87 & int32(255)
	if v87 < int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v138 = int32(1)
	v139 = v136
	goto L24
L27:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	if base.Ui32(int32(62)) < base.Ui32((v87+int32(95))&int32(255)) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 13782976, 1))))
	v136 = v98 << (uint(int32(8)) % 32)
	goto L26
L31:
	;
	goto L30
L32:
	;
	v136 = v89 | int32(65280)
	goto L26
L33:
	;
	if base.B2i32(v87 != int32(-128))&base.B2i32(base.Ui32(v87) < base.Ui32(int32(-96))) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if base.Ui32(int32(28)) < base.Ui32((v87+int32(32))&int32(255)) {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v117 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-3) <= v117 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	if base.Ui32(int32(62)) < base.Ui32((v117+int32(-64))&int32(255)) {
		goto L32
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v138 = int32(2)
	v139 = v117&int32(255) | v89<<(uint(int32(8))%32)
	goto L24
L41:
	;
	goto L40
L42:
	;
	goto L5
L43:
	;
	v141 = int32(0)
	if v31&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v150 = v141
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v147 = v22 - int32(1)
	if v147 != 0 {
		v18 = v18 + v85
		v20 = v138 + v20
		v22 = v147
		goto L4
	} else {
		goto L45
	}
L45:
	;
	v150 = v141
	goto L42
}
func F_my_strnncollsp_nchars_eucjpms_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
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
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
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
	v29 = int32(32)
	v32 = base.B2i32(base.Ui32(v17) <= base.Ui32(v19))
	if base.Ui32(v17) <= base.Ui32(v19) {
		v104 = v29
		v106 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v193
L6:
	;
	if base.Ui32(v16) <= base.Ui32(v21) {
		v180 = v29
		v182 = int32(0)
		goto L25
	} else {
		goto L26
	}
L7:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v34 = base.I32_extend8_s(v33)
	if int32(0) <= v34 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 14608000, 1))))
	v104 = v37
	v106 = int32(1)
	goto L6
L9:
	;
	goto L10
L10:
	;
	v40 = v19 + int32(2)
	if base.Ui32(v17) < base.Ui32(v40) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v104 = v33 | int32(16711680)
	v106 = int32(1)
	goto L6
L12:
	;
	if v34 == int32(-114) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if base.Ui32(v17) < base.Ui32(v19+int32(3)) {
		goto L11
	} else {
		goto L21
	}
L14:
	;
	v104 = v64&int32(255)<<(uint(int32(8))%32) | v33<<(uint(int32(16))%32)
	v106 = int32(2)
	goto L6
L15:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v44+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v64 = v44
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32((v34+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L11
L19:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v57+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v64 = v57
	goto L14
L21:
	;
	if v34 != int32(-113) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v78+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if base.Ui32((v85+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v104 = v78<<(uint(int32(8))%32) | v85 | int32(9371648)
	v106 = int32(3)
	goto L6
L25:
	;
	v183 = v104 - v180
	if v183 != 0 {
		v193 = v183
		goto L44
	} else {
		goto L45
	}
L26:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v110 = base.I32_extend8_s(v109)
	if int32(0) <= v110 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 14608000, 1))))
	v180 = v113
	v182 = int32(1)
	goto L25
L28:
	;
	goto L29
L29:
	;
	v116 = v21 + int32(2)
	if base.Ui32(v16) < base.Ui32(v116) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v180 = v109 | int32(16711680)
	v182 = int32(1)
	goto L25
L31:
	;
	if v110 == int32(-114) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	if base.Ui32(v16) < base.Ui32(v21+int32(3)) {
		goto L30
	} else {
		goto L40
	}
L33:
	;
	v180 = v140&int32(255)<<(uint(int32(8))%32) | v109<<(uint(int32(16))%32)
	v182 = int32(2)
	goto L25
L34:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if base.Ui32((v120+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v140 = v120
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	if base.Ui32((v110+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L32
	} else {
		goto L38
	}
L37:
	;
	goto L30
L38:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if base.Ui32((v133+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L30
	} else {
		goto L39
	}
L39:
	;
	v140 = v133
	goto L33
L40:
	;
	if v110 != int32(-113) {
		goto L30
	} else {
		goto L41
	}
L41:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if base.Ui32((v154+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L30
	} else {
		goto L42
	}
L42:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	if base.Ui32((v161+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L30
	} else {
		goto L43
	}
L43:
	;
	v180 = v154<<(uint(int32(8))%32) | v161 | int32(9371648)
	v182 = int32(3)
	goto L25
L44:
	;
	goto L5
L45:
	;
	v184 = int32(0)
	if v32&base.B2i32(base.Ui32(v16) <= base.Ui32(v21)) != 0 {
		v193 = v184
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v190 = v23 - int32(1)
	if v190 != 0 {
		v19 = v19 + v106
		v21 = v182 + v21
		v23 = v190
		goto L4
	} else {
		goto L47
	}
L47:
	;
	v193 = v184
	goto L44
}
func F_my_strnncollsp_nchars_gbk_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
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
		v65 = v27
		v66 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v115
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v102 = v27
		v104 = int32(0)
		goto L19
	} else {
		goto L20
	}
L7:
	;
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v33 = v31 & int32(255)
	if v31 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v62 = v33
	goto L10
L10:
	;
	v65 = v62
	v66 = int32(1)
	goto L6
L11:
	;
	v62 = v33 | int32(65280)
	goto L10
L12:
	;
	if v33 == int32(128) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v33 == int32(255) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-1) <= v43 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32((v43-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v65 = v43&int32(255) | v33<<(uint(int32(8))%32)
	v66 = int32(2)
	goto L6
L18:
	;
	goto L17
L19:
	;
	v105 = v65 - v102
	if v105 != 0 {
		v115 = v105
		goto L32
	} else {
		goto L33
	}
L20:
	;
	v69 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v71 = v69 & int32(255)
	if v69 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v99 = v71
	goto L23
L23:
	;
	v102 = v99
	v104 = int32(1)
	goto L19
L24:
	;
	v99 = v71 | int32(65280)
	goto L23
L25:
	;
	if v71 == int32(128) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	if v71 == int32(255) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-1) <= v81 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32((v81-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L24
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v102 = v81&int32(255) | v71<<(uint(int32(8))%32)
	v104 = int32(2)
	goto L19
L31:
	;
	goto L30
L32:
	;
	goto L5
L33:
	;
	v106 = int32(0)
	if v30&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v115 = v106
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v112 = v22 - int32(1)
	if v112 != 0 {
		v18 = v66 + v18
		v20 = v20 + v104
		v22 = v112
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v115 = v106
	goto L32
}
func F_my_strnncollsp_nchars_gbk_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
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
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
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
	v29 = int32(32)
	v32 = base.B2i32(base.Ui32(v17) <= base.Ui32(v19))
	if base.Ui32(v17) <= base.Ui32(v19) {
		v84 = v29
		v86 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v153
L6:
	;
	if base.Ui32(v16) <= base.Ui32(v21) {
		v140 = v29
		v142 = int32(0)
		goto L23
	} else {
		goto L24
	}
L7:
	;
	v33 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v35 = v33 & int32(255)
	if int32(0) <= v33 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v84 = v81
	v86 = int32(1)
	goto L6
L9:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 18505328, 1))))
	v81 = v38
	goto L8
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v17) < base.Ui32(v19+int32(2)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v81 = v35 | int32(65280)
	goto L8
L13:
	;
	if v35 == int32(128) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if v35 == int32(255) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v47 = base.I32_extend8_s(v46)
	if int32(-1) <= v47 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32((v46-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if v47 < int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	v62 = int32(-130)
	goto L22
L21:
	;
	v62 = int32(-128)
	goto L22
L22:
	;
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46<<(uint(int32(1))%32)+v62+v35*int32(380)+int32(15475060))), 0, 2))))
	v84 = (v69 - int32(32512)) & int32(65535)
	v86 = int32(2)
	goto L6
L23:
	;
	v143 = v84 - v140
	if v143 != 0 {
		v153 = v143
		goto L40
	} else {
		goto L41
	}
L24:
	;
	v89 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v91 = v89 & int32(255)
	if int32(0) <= v89 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v140 = v137
	v142 = int32(1)
	goto L23
L26:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 18505328, 1))))
	v137 = v94
	goto L25
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(v16) < base.Ui32(v21+int32(2)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v137 = v91 | int32(65280)
	goto L25
L30:
	;
	if v91 == int32(128) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if v91 == int32(255) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v103 = base.I32_extend8_s(v102)
	if int32(-1) <= v103 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if base.Ui32((v102-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L29
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if v103 < int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L35
L37:
	;
	v118 = int32(-130)
	goto L39
L38:
	;
	v118 = int32(-128)
	goto L39
L39:
	;
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(int32(1))%32)+v118+v91*int32(380)+int32(15475060))), 0, 2))))
	v140 = (v125 - int32(32512)) & int32(65535)
	v142 = int32(2)
	goto L23
L40:
	;
	goto L5
L41:
	;
	v144 = int32(0)
	if v32&base.B2i32(base.Ui32(v16) <= base.Ui32(v21)) != 0 {
		v153 = v144
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v150 = v23 - int32(1)
	if v150 != 0 {
		v19 = v19 + v86
		v21 = v142 + v21
		v23 = v150
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v153 = v144
	goto L40
}
func F_my_strnncollsp_nchars_ucs2_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
		v59 = v31
		v61 = v32
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v97
L6:
	;
	if base.Ui32(v17) <= base.Ui32(v22) {
		v84 = v32
		v86 = v31
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if base.Ui32(v20+int32(2)) <= base.Ui32(v18) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v41 = int32(2)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(v41)%32))), 18129440, 4)))
	if v47 == int32(0) {
		v59 = v41
		v61 = v36<<(uint(int32(8))%32) | v40
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v59 = int32(1)
	v61 = v36 | int32(16711680)
	goto L6
L11:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v40<<(uint(int32(1))%32))), 0, 2))))
	v59 = v41
	v61 = v53
	goto L6
L12:
	;
	v88 = v61 - v84
	if v88 != 0 {
		v97 = v88
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if base.Ui32(v22+int32(2)) <= base.Ui32(v17) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	v68 = int32(2)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63<<(uint(v68)%32))), 18129440, 4)))
	if v71 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v84 = v63 | int32(16711680)
	v86 = int32(1)
	goto L12
L17:
	;
	v84 = v63<<(uint(int32(8))%32) | v67
	v86 = v68
	goto L12
L18:
	;
	goto L19
L19:
	;
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v67<<(uint(int32(1))%32))), 0, 2))))
	v84 = v80
	v86 = v68
	goto L12
L20:
	;
	goto L5
L21:
	;
	v89 = int32(0)
	if v35&base.B2i32(base.Ui32(v17) <= base.Ui32(v22)) != 0 {
		v97 = v89
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v95 = v24 - int32(1)
	if v95 != 0 {
		v20 = v20 + v59
		v22 = v22 + v86
		v24 = v95
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v97 = v89
	goto L20
}
func F_my_strnncollsp_nchars_utf16le_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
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
		v79 = v28
		v81 = v27
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v141
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v130 = v28
		v131 = v27
		goto L16
	} else {
		goto L17
	}
L7:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v79 = v75 | int32(16711680)
	v81 = int32(1)
	goto L6
L9:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if v35&int32(248) != int32(216) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v79 = v40 | v35<<(uint(int32(8))%32)
	v81 = int32(2)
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
	if v35&int32(220) != int32(216) {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	if v52&int32(252) != int32(220) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v79 = v57 | (v35<<(uint(int32(18))%32)|v52<<(uint(int32(8))%32))&int32(787200) | v66<<(uint(int32(10))%32) + int32(65536)
	v81 = int32(4)
	goto L6
L16:
	;
	v132 = v79 - v130
	if v132 != 0 {
		v141 = v132
		goto L26
	} else {
		goto L27
	}
L17:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v130 = v126 | int32(16711680)
	v131 = int32(1)
	goto L16
L19:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if v86&int32(248) != int32(216) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v130 = v91 | v86<<(uint(int32(8))%32)
	v131 = int32(2)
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
	if v86&int32(220) != int32(216) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))))
	if v103&int32(252) != int32(220) {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v130 = v108 | (v86<<(uint(int32(18))%32)|v103<<(uint(int32(8))%32))&int32(787200) | v117<<(uint(int32(10))%32) + int32(65536)
	v131 = int32(4)
	goto L16
L26:
	;
	goto L5
L27:
	;
	v133 = int32(0)
	if v31&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v141 = v133
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v139 = v22 - int32(1)
	if v139 != 0 {
		v18 = v18 + v81
		v20 = v20 + v131
		v22 = v139
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v141 = v133
	goto L26
}
func F_my_strnncollsp_nchars_utf32_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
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
		v52 = v28
		v54 = v27
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v87
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v76 = v28
		v77 = v27
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if base.Ui32(v16) < base.Ui32(v18+int32(4)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v52 = v32 | int32(16711680)
	v54 = int32(1)
	goto L6
L9:
	;
	if v32 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v36) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v52 = v39 | (v40<<(uint(int32(8))%32) | v36<<(uint(int32(16))%32))
	v54 = int32(4)
	goto L6
L12:
	;
	v78 = v52 - v76
	if v78 != 0 {
		v87 = v78
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if base.Ui32(v15) < base.Ui32(v20+int32(4)) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v76 = v56 | int32(16711680)
	v77 = int32(1)
	goto L12
L15:
	;
	if v56 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v60) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))))
	v76 = v63 | (v64<<(uint(int32(8))%32) | v60<<(uint(int32(16))%32))
	v77 = int32(4)
	goto L12
L18:
	;
	goto L5
L19:
	;
	v79 = int32(0)
	if v31&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v87 = v79
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v85 = v22 - int32(1)
	if v85 != 0 {
		v18 = v18 + v54
		v20 = v20 + v77
		v22 = v85
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v87 = v79
	goto L18
}
func F_my_strnncollsp_nchars_utf8mb3_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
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
	v18 = l3 + l4
	v19 = l1 + l2
	v21 = l1
	v23 = l3
	v25 = l5
	goto L4
L4:
	;
	v33 = int32(0)
	v34 = int32(32)
	v37 = base.B2i32(base.Ui32(v19) <= base.Ui32(v21))
	if base.Ui32(v19) <= base.Ui32(v21) {
		v99 = v34
		v102 = v33
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v179
L6:
	;
	if base.Ui32(v18) <= base.Ui32(v23) {
		v165 = v34
		v168 = v33
		goto L20
	} else {
		goto L21
	}
L7:
	;
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v40 = v38 & int32(255)
	v41 = int32(1)
	if int32(0) <= v38 {
		v99 = v40
		v102 = v41
		goto L6
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v38) < base.Ui32(int32(-62)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v99 = v40 | int32(16711680)
	v102 = v41
	goto L6
L10:
	;
	v47 = v21 + int32(2)
	if base.Ui32(v19) < base.Ui32(v47) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v38) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32(v19) < base.Ui32(v21+int32(3)) {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v55 = (v51 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v55) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v99 = v40<<(uint(int32(6))%32)&int32(1984) | v55
	v102 = int32(2)
	goto L6
L15:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v38) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v70 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v70 {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v73 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if int32(-65) < v73 {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	if base.B2i32(base.Ui32(v70) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v38) <= base.Ui32(int32(-32))) != 0 {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	v81 = int32(63)
	v99 = v73&v81 | (v70&v81<<(uint(int32(6))%32) | v38&int32(15)<<(uint(int32(12))%32))
	v102 = int32(3)
	goto L6
L20:
	;
	v169 = v99 - v165
	if v169 != 0 {
		v179 = v169
		goto L34
	} else {
		goto L35
	}
L21:
	;
	v104 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v106 = v104 & int32(255)
	v107 = int32(1)
	if int32(0) <= v104 {
		v165 = v106
		v168 = v107
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(v104) < base.Ui32(int32(-62)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v165 = v106 | int32(16711680)
	v168 = v107
	goto L20
L24:
	;
	v113 = v23 + int32(2)
	if base.Ui32(v18) < base.Ui32(v113) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v104) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if base.Ui32(v18) < base.Ui32(v23+int32(3)) {
		goto L23
	} else {
		goto L29
	}
L27:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	v121 = (v117 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v121) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v165 = v106<<(uint(int32(6))%32)&int32(1984) | v121
	v168 = int32(2)
	goto L20
L29:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v104) {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	if int32(-65) < v136 {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	v139 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if int32(-65) < v139 {
		goto L23
	} else {
		goto L32
	}
L32:
	;
	if base.B2i32(base.Ui32(v136) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v104) <= base.Ui32(int32(-32))) != 0 {
		goto L23
	} else {
		goto L33
	}
L33:
	;
	v147 = int32(63)
	v165 = v139&v147 | (v136&v147<<(uint(int32(6))%32) | v104&int32(15)<<(uint(int32(12))%32))
	v168 = int32(3)
	goto L20
L34:
	;
	goto L5
L35:
	;
	v170 = int32(0)
	if v37&base.B2i32(base.Ui32(v18) <= base.Ui32(v23)) != 0 {
		v179 = v170
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v176 = v25 - int32(1)
	if v176 != 0 {
		v21 = v21 + v102
		v23 = v23 + v168
		v25 = v176
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v179 = v170
	goto L34
}
func F_my_strnncollsp_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v12 = base.B2i32(base.Ui32(l2) < base.Ui32(l4))
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v51 = int32(0)
	if l2 == l4 {
		v93 = v51
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v13 = l2
	goto L4
L3:
	;
	v13 = l4
	goto L4
L4:
	;
	if v13 == int32(0) {
		v42 = l1
		v44 = l3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v18 = l1
	v20 = l3
	goto L6
L6:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v27)), 0, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v30)), 0, 1))))
	if v29 == v32 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return v29 - v32
L8:
	;
	v34 = int32(1)
	v35 = v20 + v34
	v37 = v18 + v34
	if base.Ui32(v37) < base.Ui32(l1+v13) {
		v18 = v37
		v20 = v35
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
	v42 = v37
	v44 = v35
	goto L1
L12:
	;
	return v93
L13:
	;
	if base.Ui32(l4) < base.Ui32(l2) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v54 = l2
	goto L16
L15:
	;
	v54 = l4
	goto L16
L16:
	;
	v55 = v54 - v13
	if v55 <= int32(0) {
		v93 = v51
		goto L12
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v58 = v44
	goto L20
L19:
	;
	v58 = v42
	goto L20
L20:
	;
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v62 = int32(-1)
	goto L23
L22:
	;
	v62 = int32(1)
	goto L23
L23:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
	v65 = v58
	goto L24
L24:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v74)), 0, 1))))
	if v63 == v76 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if base.Ui32(v76) < base.Ui32(v63&int32(255)) {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v79 = v65 + int32(1)
	if base.Ui32(v79) < base.Ui32(v58+v55) {
		v65 = v79
		goto L24
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	v93 = v51
	goto L12
L30:
	;
	v86 = int32(0) - v62
	goto L32
L31:
	;
	v86 = v62
	goto L32
L32:
	;
	v93 = v86
	goto L12
}
func F_my_strnncollsp_ucs2_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(0)
		v24 = int32(32)
		v27 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v41 = v23
			v42 = v24
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			if base.Ui32(v14+int32(2)) <= base.Ui32(v12) {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
				v41 = int32(2)
				v42 = v33 | v28<<(uint(int32(8))%32)
			} else {
				v41 = int32(1)
				v42 = v28 | int32(16711680)
			}
		}
		v43 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v56 = v23
			v57 = v24
		} else {
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			if base.Ui32(v16+int32(2)) <= base.Ui32(v11) {
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
				v56 = int32(2)
				v57 = v48 | v44<<(uint(int32(8))%32)
			} else {
				v56 = int32(1)
				v57 = v44 | int32(16711680)
			}
		}
		if v27&v43 != 0 {
			break
		} else {
			if v42 != v57 {
				break
			} else {
				v14 = v14 + v41
				v16 = v56 + v16
				continue
			}
			break
		}
		break
	}
	return v42 - v57
}
func F_my_strnncollsp_ucs2_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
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
	return v64
L3:
	;
	goto L2
L4:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if base.Ui32(v14+int32(2)) <= base.Ui32(v9) {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if base.Ui32(v12+int32(2)) <= base.Ui32(v10) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v37 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v64 = v37
		goto L3
	} else {
		goto L13
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v41 = v32
		v42 = v33
		goto L4
	} else {
		goto L12
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	v32 = v24 | v20<<(uint(int32(8))%32)
	v33 = int32(2)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v32 = v20 | int32(16711680)
	v33 = int32(1)
	goto L8
L12:
	;
	v64 = int32(1)
	goto L3
L13:
	;
	v41 = int32(32)
	v42 = v37
	goto L4
L14:
	;
	if v42 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	v55 = int32(2)
	v56 = v48 | v43<<(uint(int32(8))%32)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v55 = int32(1)
	v56 = v43 | int32(16711680)
	goto L14
L18:
	;
	return int32(-1)
L19:
	;
	goto L20
L20:
	;
	v61 = v41 - v56
	if v61 != 0 {
		v64 = v61
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v12 = v12 + v42
	v14 = v14 + v55
	goto L1
}
func F_my_strnncollsp_ujis_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	goto L1
L1:
	;
	if base.Ui32(v14) < base.Ui32(v12) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	return v234
L3:
	;
	goto L2
L4:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v151 = base.I32_extend8_s(v150)
	if v151 < int32(0) {
		goto L33
	} else {
		goto L34
	}
L5:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v146 = v137
		v148 = v139
		goto L4
	} else {
		goto L31
	}
L6:
	;
	v98 = int32(1)
	v100 = v14 + int32(4)
	if base.Ui32(v12) < base.Ui32(v100) {
		v137 = v98
		v139 = v97
		goto L5
	} else {
		goto L26
	}
L7:
	;
	v97 = v24 | int32(16711680)
	goto L6
L8:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v25 = base.I32_extend8_s(v24)
	if int32(0) <= v25 {
		v97 = v24
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v87 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v234 = v87
		goto L3
	} else {
		goto L25
	}
L11:
	;
	v29 = v14 + int32(2)
	if base.Ui32(v12) < base.Ui32(v29) {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	if v25 == int32(-114) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(3)) {
		goto L7
	} else {
		goto L21
	}
L14:
	;
	v137 = int32(2)
	v139 = v53&int32(255)<<(uint(int32(8))%32) | v24<<(uint(int32(16))%32)
	goto L5
L15:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v33+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v53 = v33
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32((v25+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L7
L19:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v46+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v53 = v46
	goto L14
L21:
	;
	if v25 != int32(-113) {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v67+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L7
	} else {
		goto L23
	}
L23:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if base.Ui32((v74+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v137 = int32(3)
	v139 = v67<<(uint(int32(8))%32) | v74 | int32(9371648)
	goto L5
L25:
	;
	v146 = v87
	v148 = int32(32)
	goto L4
L26:
	;
	v103 = v16 + int32(4)
	if base.Ui32(v11) < base.Ui32(v103) {
		v137 = v98
		v139 = v97
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v105&int32(-2139062144) != 0 {
		v137 = v98
		v139 = v97
		goto L5
	} else {
		goto L28
	}
L28:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v108&int32(-2139062144) != 0 {
		v137 = v98
		v139 = v97
		goto L5
	} else {
		goto L29
	}
L29:
	;
	if v105 == v108 {
		v14 = v100
		v16 = v103
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v112 = int32(16)
	v115 = int32(-16711936)
	v117 = int32(8)
	v121 = int32(base.Ui32((v108^base.I32_rotr(v108, v112))&v115)>>(uint(v117)%32)) ^ base.I32_rotr(v108, v117)
	v131 = int32(base.Ui32((v105^base.I32_rotr(v105, v112))&v115)>>(uint(v117)%32)) ^ base.I32_rotr(v105, v117)
	v234 = base.B2i32(base.Ui32(v131) < base.Ui32(v121)) - base.B2i32(base.Ui32(v121) < base.Ui32(v131))
	goto L3
L31:
	;
	return int32(1)
L32:
	;
	if v146 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L33:
	;
	v155 = v16 + int32(2)
	if base.Ui32(v11) < base.Ui32(v155) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v218 = v150
	goto L35
L35:
	;
	v222 = v218
	v224 = int32(1)
	goto L32
L36:
	;
	v218 = v150 | int32(16711680)
	goto L35
L37:
	;
	if v151 == int32(-114) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(3)) {
		goto L36
	} else {
		goto L46
	}
L39:
	;
	v222 = v179&int32(255)<<(uint(int32(8))%32) | v150<<(uint(int32(16))%32)
	v224 = int32(2)
	goto L32
L40:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v159+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v179 = v159
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	if base.Ui32((v151+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L38
	} else {
		goto L44
	}
L43:
	;
	goto L36
L44:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v172+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L36
	} else {
		goto L45
	}
L45:
	;
	v179 = v172
	goto L39
L46:
	;
	if v151 != int32(-113) {
		goto L36
	} else {
		goto L47
	}
L47:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v193+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L36
	} else {
		goto L48
	}
L48:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if base.Ui32((v200+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L36
	} else {
		goto L49
	}
L49:
	;
	v222 = v193<<(uint(int32(8))%32) | v200 | int32(9371648)
	v224 = int32(3)
	goto L32
L50:
	;
	return int32(-1)
L51:
	;
	goto L52
L52:
	;
	v229 = v148 - v222
	if v229 != 0 {
		v234 = v229
		goto L3
	} else {
		goto L53
	}
L53:
	;
	v14 = v14 + v146
	v16 = v224 + v16
	goto L1
}

package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncoll_eucjpms_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 14605872, 1))))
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
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 14605872, 1))))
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
func F_my_strnncoll_gbk_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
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
	return v165
L6:
	;
	goto L5
L7:
	;
	v158 = v113 - v150
	if v158 != 0 {
		v165 = v158
		goto L6
	} else {
		goto L46
	}
L8:
	;
	v154 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v154)
	return int32(0)
L9:
	;
	v116 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v118 = v116 & int32(255)
	if v116 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L10:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		v111 = v102
		v113 = v104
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
	v97 = int32(0)
	if base.Ui32(v14) <= base.Ui32(v19) {
		v165 = v97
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
	v59 = v30
	goto L16
L16:
	;
	v60 = int32(1)
	v62 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v62) {
		v102 = v60
		v104 = v59
		goto L10
	} else {
		goto L25
	}
L17:
	;
	v59 = v30 | int32(65280)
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
	v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-1) <= v40 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32((v40-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L17
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v102 = int32(2)
	v104 = v40&int32(255) | v30<<(uint(int32(8))%32)
	goto L10
L24:
	;
	goto L23
L25:
	;
	v65 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v65) {
		v102 = v60
		v104 = v59
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v67&int32(-2139062144) != 0 {
		v102 = v60
		v104 = v59
		goto L10
	} else {
		goto L27
	}
L27:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v70&int32(-2139062144) != 0 {
		v102 = v60
		v104 = v59
		goto L10
	} else {
		goto L28
	}
L28:
	;
	if v67 == v70 {
		v17 = v62
		v19 = v65
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v74 = int32(16)
	v77 = int32(-16711936)
	v79 = int32(8)
	v83 = int32(base.Ui32((v70^base.I32_rotr(v70, v74))&v77)>>(uint(v79)%32)) ^ base.I32_rotr(v70, v79)
	v93 = int32(base.Ui32((v67^base.I32_rotr(v67, v74))&v77)>>(uint(v79)%32)) ^ base.I32_rotr(v67, v79)
	v165 = base.B2i32(base.Ui32(v93) < base.Ui32(v83)) - base.B2i32(base.Ui32(v83) < base.Ui32(v93))
	goto L6
L30:
	;
	v111 = v97
	v113 = int32(32)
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
	if v111 != 0 {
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
	v147 = v118
	goto L36
L36:
	;
	v150 = v147
	v151 = int32(1)
	goto L33
L37:
	;
	v147 = v118 | int32(65280)
	goto L36
L38:
	;
	if v118 == int32(128) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if v118 == int32(255) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-1) <= v128 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if base.Ui32((v128-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L37
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v150 = v128&int32(255) | v118<<(uint(int32(8))%32)
	v151 = int32(2)
	goto L33
L44:
	;
	goto L43
L45:
	;
	return int32(-1)
L46:
	;
	v17 = v17 + v111
	v19 = v151 + v19
	goto L4
}
func F_my_strnncoll_ucs2_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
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
	return v72
L5:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v69 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v69)
	v72 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if base.Ui32(v17+int32(2)) <= base.Ui32(v12) {
		goto L20
	} else {
		goto L21
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if base.Ui32(v15+int32(2)) <= base.Ui32(v13) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v42 = int32(0)
	if base.Ui32(v12) <= base.Ui32(v17) {
		v72 = v42
		goto L4
	} else {
		goto L18
	}
L12:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v46 = v36
		v47 = v37
		goto L8
	} else {
		goto L16
	}
L13:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v36 = v28 | v24<<(uint(int32(8))%32)
	v37 = int32(2)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v36 = v24 | int32(16711680)
	v37 = int32(1)
	goto L12
L16:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	return int32(1)
L18:
	;
	v46 = int32(32)
	v47 = v42
	goto L8
L19:
	;
	if v47 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v60 = int32(2)
	v61 = v53 | v48<<(uint(int32(8))%32)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v60 = int32(1)
	v61 = v48 | int32(16711680)
	goto L19
L23:
	;
	return int32(-1)
L24:
	;
	goto L25
L25:
	;
	v66 = v46 - v61
	if v66 != 0 {
		v72 = v66
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v15 = v15 + v47
	v17 = v17 + v60
	goto L5
}
func F_my_strnncoll_utf16le_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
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
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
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
	return v144
L5:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v141 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v141)
	v144 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	if base.Ui32(v12) < base.Ui32(v17+int32(2)) {
		goto L25
	} else {
		goto L26
	}
L9:
	;
	if base.Ui32(v13) < base.Ui32(v15+int32(2)) {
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
	if base.Ui32(v12) <= base.Ui32(v17) {
		v144 = v78
		goto L4
	} else {
		goto L23
	}
L12:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v82 = v71
		v83 = v73
		goto L8
	} else {
		goto L21
	}
L13:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v71 = v67 | int32(16711680)
	v73 = int32(1)
	goto L12
L14:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if v27&int32(248) != int32(216) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v71 = v32 | v27<<(uint(int32(8))%32)
	v73 = int32(2)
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
	if v27&int32(220) != int32(216) {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
	if v44&int32(252) != int32(220) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v71 = v49 | (v27<<(uint(int32(18))%32)|v44<<(uint(int32(8))%32))&int32(787200) | v58<<(uint(int32(10))%32) + int32(65536)
	v73 = int32(4)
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
	v82 = int32(32)
	v83 = v78
	goto L8
L24:
	;
	if v83 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v131 = v127 | int32(16711680)
	v133 = int32(1)
	goto L24
L26:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if v87&int32(248) != int32(216) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v131 = v92 | v87<<(uint(int32(8))%32)
	v133 = int32(2)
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
	if v87&int32(220) != int32(216) {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))))
	if v104&int32(252) != int32(220) {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v131 = v109 | (v87<<(uint(int32(18))%32)|v104<<(uint(int32(8))%32))&int32(787200) | v118<<(uint(int32(10))%32) + int32(65536)
	v133 = int32(4)
	goto L24
L33:
	;
	return int32(-1)
L34:
	;
	goto L35
L35:
	;
	v138 = v82 - v131
	if v138 != 0 {
		v144 = v138
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v15 = v15 + v83
	v17 = v17 + v133
	goto L5
}

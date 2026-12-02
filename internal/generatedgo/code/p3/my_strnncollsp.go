package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_8bit_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l2 == l4 {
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
		v33 = l1
		v35 = l3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v15 = l1
	v17 = l3
	goto L6
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v22 == v23 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return v22 - v23
L8:
	;
	v25 = int32(1)
	v26 = v17 + v25
	v28 = v15 + v25
	if base.Ui32(v28) < base.Ui32(l1+v10) {
		v15 = v28
		v17 = v26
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
	v33 = v28
	v35 = v26
	goto L1
L12:
	;
	return int32(0)
L13:
	;
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if l4 == v10 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if l2 == v10 {
		goto L12
	} else {
		goto L27
	}
L17:
	;
	v44 = v10 - l4
	v47 = v35
	goto L18
L18:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if base.Ui32(v52) < base.Ui32(int32(32)) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L12
L20:
	;
	return int32(1)
L21:
	;
	goto L22
L22:
	;
	if v52 != int32(32) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(-1)
L24:
	;
	goto L25
L25:
	;
	v61 = int32(1)
	v64 = v44 + v61
	if v64 != 0 {
		v44 = v64
		v47 = v47 + v61
		goto L18
	} else {
		goto L26
	}
L26:
	;
	goto L19
L27:
	;
	v67 = v10 - l2
	v68 = v33
	goto L28
L28:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if base.Ui32(v75) < base.Ui32(int32(32)) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L12
L30:
	;
	return int32(-1)
L31:
	;
	goto L32
L32:
	;
	if v75 != int32(32) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	return int32(1)
L34:
	;
	goto L35
L35:
	;
	v84 = int32(1)
	v87 = v67 + v84
	if v87 != 0 {
		v67 = v87
		v68 = v68 + v84
		goto L28
	} else {
		goto L36
	}
L36:
	;
	goto L29
}
func F_my_strnncollsp_euckr_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v36 int32
	_ = v36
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
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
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
	return v167
L3:
	;
	goto L2
L4:
	;
	v116 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v118 = v116 & int32(255)
	if v116 < int32(0) {
		goto L28
	} else {
		goto L29
	}
L5:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v111 = v102
		v113 = v104
		goto L4
	} else {
		goto L26
	}
L6:
	;
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v26 = v24 & int32(255)
	if v24 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v97 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v167 = v97
		goto L3
	} else {
		goto L25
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
	v59 = v26
	goto L11
L11:
	;
	v60 = int32(1)
	v62 = v14 + int32(4)
	if base.Ui32(v12) < base.Ui32(v62) {
		v102 = v60
		v104 = v59
		goto L5
	} else {
		goto L20
	}
L12:
	;
	v59 = v26 | int32(65280)
	goto L11
L13:
	;
	if v26 == int32(128) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if v26 == int32(255) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v36+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32((v36&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v102 = int32(2)
	v104 = v26<<(uint(int32(8))%32) | v36
	goto L5
L19:
	;
	goto L18
L20:
	;
	v65 = v16 + int32(4)
	if base.Ui32(v11) < base.Ui32(v65) {
		v102 = v60
		v104 = v59
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v67&int32(-2139062144) != 0 {
		v102 = v60
		v104 = v59
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v70&int32(-2139062144) != 0 {
		v102 = v60
		v104 = v59
		goto L5
	} else {
		goto L23
	}
L23:
	;
	if v67 == v70 {
		v14 = v62
		v16 = v65
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v74 = int32(16)
	v77 = int32(-16711936)
	v79 = int32(8)
	v83 = int32(base.Ui32((v70^base.I32_rotr(v70, v74))&v77)>>(uint(v79)%32)) ^ base.I32_rotr(v70, v79)
	v93 = int32(base.Ui32((v67^base.I32_rotr(v67, v74))&v77)>>(uint(v79)%32)) ^ base.I32_rotr(v67, v79)
	v167 = base.B2i32(base.Ui32(v93) < base.Ui32(v83)) - base.B2i32(base.Ui32(v83) < base.Ui32(v93))
	goto L3
L25:
	;
	v111 = v97
	v113 = int32(32)
	goto L4
L26:
	;
	return int32(1)
L27:
	;
	if v111 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v151 = v118
	goto L30
L30:
	;
	v154 = v151
	v155 = int32(1)
	goto L27
L31:
	;
	v151 = v118 | int32(65280)
	goto L30
L32:
	;
	if v118 == int32(128) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	if v118 == int32(255) {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v128+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.Ui32((v128&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L31
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v154 = v118<<(uint(int32(8))%32) | v128
	v155 = int32(2)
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
	v160 = v113 - v154
	if v160 != 0 {
		v167 = v160
		goto L3
	} else {
		goto L42
	}
L42:
	;
	v14 = v14 + v111
	v16 = v155 + v16
	goto L1
}
func F_my_strnncollsp_nchars_binary(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	if base.Ui32(l2) < base.Ui32(l5) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = l2
	goto L3
L2:
	;
	v9 = l5
	goto L3
L3:
	;
	if base.Ui32(l4) < base.Ui32(l5) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v11 = l4
	goto L6
L5:
	;
	v11 = l5
	goto L6
L6:
	;
	if base.Ui32(v9) < base.Ui32(v11) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v13 = v9
	goto L9
L8:
	;
	v13 = v11
	goto L9
L9:
	;
	if v13 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v14 = int32(0)
	if v13 == v14 {
		v38 = v14
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L12
L12:
	;
	return v9 - v11
L13:
	;
	if v38 != 0 {
		goto L22
	} else {
		goto L23
	}
L14:
	;
	goto L13
L15:
	;
	v19 = l1
	v20 = l3
	v21 = v13
	goto L16
L16:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == v26 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v38 = v25 - v26
	goto L14
L18:
	;
	v28 = int32(1)
	v33 = v21 - v28
	if v33 != 0 {
		v19 = v19 + v28
		v20 = v20 + v28
		v21 = v33
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v38 = v14
	goto L14
L22:
	;
	v42 = v38
	goto L24
L23:
	;
	v42 = v9 - v11
	goto L24
L24:
	;
	return v42
}
func F_my_strnncollsp_nchars_generic_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	if base.Ui32(l2) < base.Ui32(l5) {
		v9 = l2
	} else {
		v9 = l5
	}
	if base.Ui32(l4) < base.Ui32(l5) {
		v11 = l4
	} else {
		v11 = l5
	}
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, v9, l3, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		return v14
	}
}
func F_my_strnncollsp_nchars_ujis_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 14061680, 1))))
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
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 14061680, 1))))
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
func F_my_strnncollsp_padspace_bin(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = l0
	v5 = l1
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if base.Ui32(v7) < base.Ui32(int32(32)) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return int32(-1)
L7:
	;
	goto L8
L8:
	;
	if v7 != int32(32) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(1)
L10:
	;
	goto L11
L11:
	;
	v16 = int32(1)
	v19 = v5 - v16
	if v19 != 0 {
		v4 = v4 + v16
		v5 = v19
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
}
func F_my_strnncollsp_ujis_japanese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 14061680, 1))))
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
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 14061680, 1))))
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
func F_my_strnncollsp_utf16le_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(0)
		v24 = int32(32)
		v27 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v75 = v24
			v77 = v23
		} else {
			if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
				v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
				v75 = v71 | int32(16711680)
				v77 = int32(1)
			} else {
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
				if v31&int32(248) != int32(216) {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
					v75 = v36 | v31<<(uint(int32(8))%32)
					v77 = int32(2)
				} else {
					if base.Ui32(v12) < base.Ui32(v14+int32(4)) {
						v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
						v75 = v71 | int32(16711680)
						v77 = int32(1)
					} else {
						if v31&int32(220) != int32(216) {
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
							v75 = v71 | int32(16711680)
							v77 = int32(1)
						} else {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
							if v48&int32(252) != int32(220) {
								v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
								v75 = v71 | int32(16711680)
								v77 = int32(1)
							} else {
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 1))))
								v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
								v75 = v53 | (v31<<(uint(int32(18))%32)|v48<<(uint(int32(8))%32))&int32(787200) | v62<<(uint(int32(10))%32) + int32(65536)
								v77 = int32(4)
							}
						}
					}
				}
			}
		}
		v78 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v126 = v23
			v127 = v24
		} else {
			if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
				v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
				v126 = int32(1)
				v127 = v122 | int32(16711680)
			} else {
				v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
				if v82&int32(248) != int32(216) {
					v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
					v126 = int32(2)
					v127 = v87 | v82<<(uint(int32(8))%32)
				} else {
					if base.Ui32(v11) < base.Ui32(v16+int32(4)) {
						v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
						v126 = int32(1)
						v127 = v122 | int32(16711680)
					} else {
						if v82&int32(220) != int32(216) {
							v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
							v126 = int32(1)
							v127 = v122 | int32(16711680)
						} else {
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
							if v99&int32(252) != int32(220) {
								v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
								v126 = int32(1)
								v127 = v122 | int32(16711680)
							} else {
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 1))))
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
								v126 = int32(4)
								v127 = v104 | (v82<<(uint(int32(18))%32)|v99<<(uint(int32(8))%32))&int32(787200) | v113<<(uint(int32(10))%32) + int32(65536)
							}
						}
					}
				}
			}
		}
		if v27&v78 != 0 {
			break
		} else {
			if v75 != v127 {
				break
			} else {
				v14 = v14 + v77
				v16 = v126 + v16
				continue
			}
			break
		}
		break
	}
	return v75 - v127
}
func F_my_strnncollsp_utf32_general_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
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
	return v105
L3:
	;
	goto L2
L4:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if base.Ui32(v11) < base.Ui32(v16+int32(4)) {
		goto L20
	} else {
		goto L21
	}
L5:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if base.Ui32(v12) < base.Ui32(v14+int32(4)) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v58 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v105 = v58
		goto L3
	} else {
		goto L18
	}
L8:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v61 = v51
		v63 = v53
		goto L4
	} else {
		goto L17
	}
L9:
	;
	v51 = v24 | int32(16711680)
	v53 = int32(1)
	goto L8
L10:
	;
	if v24 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v28) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v31 = int32(4)
	if v28 != 0 {
		v51 = int32(65533)
		v53 = v31
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 1))))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34<<(uint(int32(2))%32))), 18127264, 4)))
	if v37 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v51 = v34<<(uint(int32(8))%32) | v33
	v53 = v31
	goto L8
L15:
	;
	goto L16
L16:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v33<<(uint(int32(1))%32))), 0, 2))))
	v51 = v46
	v53 = v31
	goto L8
L17:
	;
	v105 = int32(1)
	goto L3
L18:
	;
	v61 = int32(32)
	v63 = v58
	goto L4
L19:
	;
	if v63 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	v93 = int32(1)
	v96 = v65 | int32(16711680)
	goto L19
L21:
	;
	if v65 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v69) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v72 = int32(4)
	if v69 != 0 {
		v93 = v72
		v96 = int32(65533)
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 1))))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(2))%32))), 18127264, 4)))
	if v78 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v93 = v72
	v96 = v75<<(uint(int32(8))%32) | v74
	goto L19
L26:
	;
	goto L27
L27:
	;
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v74<<(uint(int32(1))%32))), 0, 2))))
	v93 = v72
	v96 = v87
	goto L19
L28:
	;
	return int32(-1)
L29:
	;
	goto L30
L30:
	;
	v101 = v61 - v96
	if v101 != 0 {
		v105 = v101
		goto L3
	} else {
		goto L31
	}
L31:
	;
	v14 = v14 + v63
	v16 = v16 + v93
	goto L1
}
func F_my_strnncollsp_utf32_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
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
	return v83
L3:
	;
	goto L2
L4:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if base.Ui32(v9) < base.Ui32(v14+int32(4)) {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if base.Ui32(v10) < base.Ui32(v12+int32(4)) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v46 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v83 = v46
		goto L3
	} else {
		goto L14
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v50 = v42
		v51 = v41
		goto L4
	} else {
		goto L13
	}
L9:
	;
	v41 = v20 | int32(16711680)
	v42 = int32(1)
	goto L8
L10:
	;
	if v20 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v24) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))))
	v41 = v27 | (v28<<(uint(int32(8))%32) | v24<<(uint(int32(16))%32))
	v42 = int32(4)
	goto L8
L13:
	;
	v83 = int32(1)
	goto L3
L14:
	;
	v50 = v46
	v51 = int32(32)
	goto L4
L15:
	;
	if v50 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v73 = v52 | int32(16711680)
	v74 = int32(1)
	goto L15
L17:
	;
	if v52 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32(int32(16)) < base.Ui32(v56) {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 1))))
	v73 = v59 | (v60<<(uint(int32(8))%32) | v56<<(uint(int32(16))%32))
	v74 = int32(4)
	goto L15
L20:
	;
	return int32(-1)
L21:
	;
	goto L22
L22:
	;
	v79 = v51 - v73
	if v79 != 0 {
		v83 = v79
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v12 = v12 + v50
	v14 = v74 + v14
	goto L1
}

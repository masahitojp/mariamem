package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_json_norm_value_raw_string_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(3)
	v7 = l2 - l1
	v9 = v7 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
	v12 = F_my_malloc(m, v9, int32(65552))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v12
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	return int32(1)
L4:
	;
	goto L5
L5:
	;
	if (v12^l1)&int32(3) != 0 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v7)), 0, 1))) = uint8(v200)
	return v200
L7:
	;
	if v189 != 0 {
		goto L52
	} else {
		goto L53
	}
L8:
	;
	v189 = int32(0)
	v191 = v182
	goto L7
L9:
	;
	v163 = v155
	v164 = v156
	v165 = v157
	goto L46
L10:
	;
	if v145 == int32(0) {
		v182 = v146
		goto L8
	} else {
		goto L45
	}
L11:
	;
	v145 = v7
	v146 = v12
	v147 = l1
	goto L10
L12:
	;
	goto L13
L13:
	;
	v31 = int32(0)
	v32 = base.B2i32(v7 != v31)
	if l1&int32(3) == v31 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v109 == int32(0) {
		v182 = v107
		goto L8
	} else {
		goto L36
	}
L15:
	;
	v106 = v7
	v107 = v12
	v108 = l1
	v109 = v32
	goto L14
L16:
	;
	goto L17
L17:
	;
	if v7 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v106 = v7
	v107 = v12
	v108 = l1
	v109 = v32
	goto L14
L19:
	;
	goto L20
L20:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v39)
	if v39 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v189 = v7
	v191 = v12
	goto L7
L22:
	;
	goto L23
L23:
	;
	v43 = int32(1)
	v44 = v12 + v43
	v46 = v7 - v43
	v47 = int32(0)
	v50 = l1 + v43
	if v50&int32(3) == v47 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v106 = v46
	v107 = v44
	v108 = v50
	v109 = base.B2i32(v46 != v47)
	goto L14
L25:
	;
	if v46 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v57)
	if v57 == int32(0) {
		v189 = v46
		v191 = v44
		goto L7
	} else {
		goto L27
	}
L27:
	;
	v61 = int32(2)
	v62 = v12 + v61
	v64 = v7 - v61
	v65 = int32(0)
	v68 = l1 + v61
	if v68&int32(3) == v65 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v106 = v64
	v107 = v62
	v108 = v68
	v109 = base.B2i32(v64 != v65)
	goto L14
L29:
	;
	if v64 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v75)
	if v75 == int32(0) {
		v189 = v64
		v191 = v62
		goto L7
	} else {
		goto L31
	}
L31:
	;
	v79 = int32(3)
	v80 = v12 + v79
	v82 = v7 - v79
	v83 = int32(0)
	v86 = l1 + v79
	if v86&v79 == v83 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v106 = v82
	v107 = v80
	v108 = v86
	v109 = base.B2i32(v82 != v83)
	goto L14
L33:
	;
	if v82 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v93)
	if v93 == int32(0) {
		v189 = v82
		v191 = v80
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v97 = int32(4)
	v102 = v7 - v97
	v106 = v102
	v107 = v12 + v97
	v108 = l1 + v97
	v109 = base.B2i32(v102 != int32(0))
	goto L14
L36:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	if v113 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v189 = v106
	v191 = v107
	goto L7
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v106) < base.Ui32(int32(4)) {
		v145 = v106
		v146 = v107
		v147 = v108
		goto L10
	} else {
		goto L40
	}
L40:
	;
	v120 = v106
	v121 = v107
	v122 = v108
	goto L41
L41:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v130 = int32(-2139062144)
	if (int32(16843008)-v127|v127)&v130 != v130 {
		v155 = v120
		v156 = v121
		v157 = v122
		goto L9
	} else {
		goto L43
	}
L42:
	;
	v145 = v140
	v146 = v136
	v147 = v138
	goto L10
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v127
	v135 = int32(4)
	v136 = v121 + v135
	v138 = v122 + v135
	v140 = v120 - v135
	if base.Ui32(int32(3)) < base.Ui32(v140) {
		v120 = v140
		v121 = v136
		v122 = v138
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v155 = v145
	v156 = v146
	v157 = v147
	goto L9
L46:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v169)
	if v169 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v182 = v174
	goto L8
L48:
	;
	v189 = v163
	v191 = v164
	goto L7
L49:
	;
	goto L50
L50:
	;
	v173 = int32(1)
	v174 = v164 + v173
	v178 = v163 - v173
	if v178 != 0 {
		v163 = v178
		v164 = v174
		v165 = v165 + v173
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	base.MemoryFill(m, v191, int32(0), v189)
	goto L54
L53:
	;
	goto L54
L54:
	;
	goto L6
}
func F_json_scan_next(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	v6 = l0 + int32(8)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = v7
	goto L1
L1:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, v12, v6, v9, v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v46 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v15
	if v15 <= int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v25) < base.Ui32(v26) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v29) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v28 = int32(14)
	goto L11
L10:
	;
	v28 = int32(0)
	goto L11
L11:
	;
	v45 = v28
	goto L3
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32 + v15
	v45 = int32(12)
	goto L3
L13:
	;
	goto L14
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v37 = v36 + v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v37
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29<<(uint(int32(2))%32))), 15989504, 4)))
	if v41 == int32(16) {
		v9 = v37
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v45 = v41
	goto L3
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56*int32(60)+v45<<(uint(int32(2))%32)+int32(15990016))), 0, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v49 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-8)
	return int32(1)
L19:
	;
	return v65
}
func F_json_skip_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v8 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v33 = l0 + int32(8)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v37 = v34
	goto L9
L2:
	;
	goto L3
L3:
	;
	v16 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v22 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	if v16 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	return int32(1)
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32) int32)(m, v40, v33, v37, v41)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v69 - v43
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70<<(uint(int32(2))%32)+int32(15990556))), 0, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L23
	}
L11:
	;
	goto L10
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v43
	if v43 <= int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v50) < base.Ui32(v51) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v54) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v53 = int32(14)
	goto L18
L17:
	;
	v53 = int32(0)
	goto L18
L18:
	;
	v69 = v50
	v70 = v53
	goto L11
L19:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = v57 + v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v58
	v69 = v58
	v70 = int32(12)
	goto L11
L20:
	;
	goto L21
L21:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v62 = v61 + v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54<<(uint(int32(2))%32))), 15989504, 4)))
	if v66 == int32(16) {
		v37 = v62
		goto L9
	} else {
		goto L22
	}
L22:
	;
	v69 = v62
	v70 = v66
	goto L11
L23:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v80
	if v78 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v84) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	return int32(1)
L27:
	;
	return int32(0)
L28:
	;
	goto L29
L29:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	goto L30
L30:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v95 < v89 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L26
L32:
	;
	return int32(0)
L33:
	;
	goto L34
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v101 = v99
	goto L35
L35:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32, int32, int32, int32) int32)(m, v105, v33, v101, v106)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L5
	} else {
		goto L38
	}
L36:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v137 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L37:
	;
	goto L36
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v108
	if v108 <= int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v116) < base.Ui32(v117) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v120) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v119 = int32(14)
	goto L44
L43:
	;
	v119 = int32(0)
	goto L44
L44:
	;
	v136 = v119
	goto L37
L45:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v123 + v108
	v136 = int32(12)
	goto L37
L46:
	;
	goto L47
L47:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v128 = v127 + v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v128
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120<<(uint(int32(2))%32))), 15989504, 4)))
	if v132 == int32(16) {
		v101 = v128
		goto L35
	} else {
		goto L48
	}
L48:
	;
	v136 = v132
	goto L37
L49:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147*int32(60)+v136<<(uint(int32(2))%32)+int32(15990016))), 0, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L52
	}
L50:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	if v140 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-8)
	return int32(1)
L52:
	;
	if v156 == int32(0) {
		goto L30
	} else {
		goto L53
	}
L53:
	;
	goto L31
}
func F_json_string_set_str(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	return
}
func F_json_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	F_init_alloc_root(m, v5, v8+int32(4), int32(4096), v5, v5)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = int32(4)
		v22 = int32(0)
		F_mem_root_dynamic_array_init(m, v8+v20, v22, v8+int32(104), v20, v22)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4))) = int32(18484592)
			v31 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = l0
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484696, 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 4))) = v37
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4))) = int32(15988984)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 4))) = v31
			v50 = F_smart_read_value(m, v8+int32(40), l2, l3)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				F_free_root(m, v8+int32(4), int32(0))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					m.G0 = v8 + int32(144)
					return v50
				}
			}
		}
	}
}

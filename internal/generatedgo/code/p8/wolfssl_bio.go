package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BIO_ctrl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = int32(0)
	switch l1 - int32(1) {
	case 0:
		goto L8
	default:
		v163 = v20
		goto L7
	case 2:
		goto L10
	case 9, 12:
		goto L11
	case 10:
		goto L9
	}
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 276, 4)))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = m.T0[v11].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	return v14
L7:
	;
	return v163
L8:
	;
	v159 = F_wolfSSL_BIO_reset(m, l0)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L5
	} else {
		goto L62
	}
L9:
	;
	if l0 == int32(0) {
		v163 = v20
		goto L7
	} else {
		goto L52
	}
L10:
	;
	if l0 == int32(0) {
		v163 = int32(-1)
		goto L7
	} else {
		goto L35
	}
L11:
	;
	if l0 == int32(0) {
		v163 = v20
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v25 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if base.Ui32(int32(1)) < base.Ui32((v42-int32(7))&int32(255)) {
		v65 = l0
		v68 = v42
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 276, 4)))
	if v28 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v32 = int32(0)
	v34 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(10), v32, v32)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v36 = int32(0)
	if v36 < v34 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v39 = v34
	goto L19
L18:
	;
	v39 = v36
	goto L19
L19:
	;
	return v39
L20:
	;
	switch v68&int32(255) - int32(3) {
	case 0:
		goto L29
	case 1:
		goto L28
	case 2:
		goto L27
	default:
		v163 = v20
		goto L7
	}
L21:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v49 == int32(0) {
		v65 = l0
		v68 = v42
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v53 = v49
	goto L23
L23:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 80, 1))))
	if base.Ui32((v57-int32(7))&int32(255)) <= base.Ui32(int32(1)) {
		v65 = v53
		v68 = v57
		goto L20
	} else {
		goto L25
	}
L24:
	;
	v65 = v53
	v68 = v57
	goto L20
L25:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	if v64 != 0 {
		v53 = v64
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	if v83 == int32(0) {
		v163 = v20
		goto L7
	} else {
		goto L31
	}
L28:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 60, 4)))
	return v79 - v80
L29:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
	if v74 == int32(0) {
		v163 = v20
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 316, 4)))
	return v77
L31:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 60, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 56, 4)))
	if v87 <= int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return v87 - v86
L33:
	;
	if v86 < v87 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 48, 4)))
	return v91 + (v87 - v86)
L35:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v100 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v112 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 276, 4)))
	if v103 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v108 = m.T0[v103].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(3), int32(0), l3)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L5
	} else {
		goto L39
	}
L39:
	;
	return v108
L40:
	;
	v113 = l0
	v114 = v112
	goto L43
L41:
	;
	v123 = l0
	goto L42
L42:
	;
	if l3 != 0 {
		goto L49
	} else {
		goto L50
	}
L43:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 80, 1))))
	if v118 == int32(4) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v123 = v121
	goto L42
L45:
	;
	v121 = v114
	goto L47
L46:
	;
	v121 = v113
	goto L47
L47:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
	if v122 != 0 {
		v113 = v121
		v114 = v122
		goto L43
	} else {
		goto L48
	}
L48:
	;
	goto L44
L49:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v128 + v129
	goto L51
L50:
	;
	goto L51
L51:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 48, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 60, 4)))
	return v132 - v133
L52:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v138 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v151 == int32(6) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 276, 4)))
	if v141 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v145 = int32(0)
	v147 = m.T0[v141].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(11), v145, v145)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	return v147
L57:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v155 = F_fflush(m, v154)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L5
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	return int32(1)
L60:
	;
	if v155 != 0 {
		v163 = v20
		goto L7
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v163 = v159
	goto L7
}
func F_wolfSSL_BIO_ctrl_reset_read_request(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v2 = int32(0)
	if l0 == v2 {
		v11 = v2
	} else {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		if v5 == int32(4) {
			v11 = v2
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
			v11 = int32(1)
		}
	}
	return v11
}
func F_wolfSSL_BIO_meth_new(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	v1 = l0
	v5 = F_wolfSSL_Malloc(m, int32(292))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v5 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	base.MemoryFill(m, v5, int32(0), int32(292))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))) = uint8(v1)
	v14 = v5 + int32(1)
	v15 = int32(255)
	if (v14^l1)&int32(3) != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L5
L5:
	;
	return v5
L6:
	;
	goto L5
L7:
	;
	if v182 != 0 {
		goto L52
	} else {
		goto L53
	}
L8:
	;
	v182 = int32(0)
	v184 = v175
	goto L7
L9:
	;
	v156 = v148
	v157 = v149
	v158 = v150
	goto L46
L10:
	;
	if v138 == int32(0) {
		v175 = v139
		goto L8
	} else {
		goto L45
	}
L11:
	;
	v138 = v15
	v139 = v14
	v140 = l1
	goto L10
L12:
	;
	goto L13
L13:
	;
	if l1&int32(3) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v102 == int32(0) {
		v175 = v100
		goto L8
	} else {
		goto L36
	}
L15:
	;
	v99 = v15
	v100 = v14
	v101 = l1
	v102 = int32(1)
	goto L14
L16:
	;
	goto L17
L17:
	;
	goto L19
L19:
	;
	goto L20
L20:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v32)
	if v32 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v182 = v15
	v184 = v14
	goto L7
L22:
	;
	goto L23
L23:
	;
	v37 = v5 + int32(2)
	v39 = int32(254)
	v43 = l1 + int32(1)
	if v43&int32(3) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v99 = v39
	v100 = v37
	v101 = v43
	v102 = int32(1)
	goto L14
L25:
	;
	goto L26
L26:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v50)
	if v50 == int32(0) {
		v182 = v39
		v184 = v37
		goto L7
	} else {
		goto L27
	}
L27:
	;
	v193 = int32(3)
	v55 = v5 + v193
	v57 = int32(253)
	v61 = l1 + int32(2)
	if v61&v193 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v99 = v57
	v100 = v55
	v101 = v61
	v102 = int32(1)
	goto L14
L29:
	;
	goto L30
L30:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v68)
	if v68 == int32(0) {
		v182 = v57
		v184 = v55
		goto L7
	} else {
		goto L31
	}
L31:
	;
	v72 = int32(3)
	v73 = v5 + int32(4)
	v75 = int32(252)
	v79 = l1 + v72
	if v79&v72 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v99 = v75
	v100 = v73
	v101 = v79
	v102 = int32(1)
	goto L14
L33:
	;
	goto L34
L34:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v86)
	if v86 == int32(0) {
		v182 = v75
		v184 = v73
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v99 = int32(251)
	v100 = v5 + int32(5)
	v101 = l1 + int32(4)
	v102 = int32(1)
	goto L14
L36:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v106 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v182 = v99
	v184 = v100
	goto L7
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v99) < base.Ui32(int32(4)) {
		v138 = v99
		v139 = v100
		v140 = v101
		goto L10
	} else {
		goto L40
	}
L40:
	;
	v113 = v99
	v114 = v100
	v115 = v101
	goto L41
L41:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v123 = int32(-2139062144)
	if (int32(16843008)-v120|v120)&v123 != v123 {
		v148 = v113
		v149 = v114
		v150 = v115
		goto L9
	} else {
		goto L43
	}
L42:
	;
	v138 = v133
	v139 = v129
	v140 = v131
	goto L10
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v120
	v128 = int32(4)
	v129 = v114 + v128
	v131 = v115 + v128
	v133 = v113 - v128
	if base.Ui32(int32(3)) < base.Ui32(v133) {
		v113 = v133
		v114 = v129
		v115 = v131
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v148 = v138
	v149 = v139
	v150 = v140
	goto L9
L46:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v162)
	if v162 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v175 = v167
	goto L8
L48:
	;
	v182 = v156
	v184 = v157
	goto L7
L49:
	;
	goto L50
L50:
	;
	v166 = int32(1)
	v167 = v157 + v166
	v171 = v156 - v166
	if v171 != 0 {
		v156 = v171
		v157 = v167
		v158 = v158 + v166
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	base.MemoryFill(m, v184, int32(0), v182)
	goto L54
L53:
	;
	goto L54
L54:
	;
	goto L6
}
func F_wolfSSL_BIO_meth_set_create(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_BIO_meth_set_puts(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_BIO_meth_set_write(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_BIO_new_accept(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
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
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	v2 = int32(0)
	if l0 == v2 {
		v79 = v2
		return v79
	} else {
		v7 = F_wolfSSL_BIO_new(m, int32(18531464))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				v79 = v2
			} else {
				v17 = l0
				for {
					v22 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
					v26 = v17 + int32(1)
					v28 = v22 & int32(255)
					if v28 == int32(32) {
						v17 = v26
						continue
					} else {
					}
					if base.Ui32(int32(-6)) < base.Ui32(v22-int32(14)) {
						v17 = v26
						continue
					} else {
						break
					}
					break
				}
				v33 = int32(1)
				switch v28 - int32(43) {
				case 0:
					v39 = v33
					v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
					v41 = v26
					v42 = v40
					v43 = v39
				default:
					v41 = v26 - int32(1)
					v42 = v22
					v43 = v33
				case 2:
					v39 = int32(0)
					v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
					v41 = v26
					v42 = v40
					v43 = v39
				}
				v44 = int32(0)
				v46 = v42 - int32(48)
				if base.Ui32(v46) <= base.Ui32(int32(9)) {
					v51 = v41 + int32(1)
					v52 = v46
					v53 = v44
					for {
						v56 = int32(10)
						v58 = v53*v56 - v52
						v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
						v63 = v59 - int32(48)
						if base.Ui32(v63) < base.Ui32(v56) {
							v51 = v51 + int32(1)
							v52 = v63
							v53 = v58
							continue
						} else {
							break
						}
						break
					}
					v68 = v58
				} else {
					v68 = v44
				}
				if v43 != 0 {
					v73 = int32(0) - v68
				} else {
					v73 = v68
				}
				v74 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 1))) = uint8(v74)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 2))) = uint16(v73)
				v79 = v7
			}
			return v79
		}
	}
}
func F_wolfSSL_BIO_s_socket(m *base.Module) int32 {
	return int32(18531464)
}
func F_wolfSSL_BIO_set_callback_arg(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_BIO_set_conn_hostname(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	v3 = int32(0)
	if l1 == v3 {
		v50 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v50
L2:
	;
	if l0 == int32(0) {
		v50 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = l0
	goto L4
L4:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 1))))
	if v15 != int32(2) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v19 = F_strlen(m, l1)
	mBase = m.M
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
	if v20 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v18 != 0 {
		v10 = v18
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v50 = v3
	goto L1
L10:
	;
	if v19 != 0 {
		goto L20
	} else {
		goto L21
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v35
	if v35 == int32(0) {
		v50 = v3
		goto L1
	} else {
		goto L19
	}
L12:
	;
	v25 = F_wolfSSL_Malloc(m, v19+int32(1))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v29 = F_strlen(m, v20)
	mBase = m.M
	if v29 == v19 {
		v39 = v20
		goto L10
	} else {
		goto L17
	}
L15:
	;
	return int32(0)
L16:
	;
	v35 = v25
	goto L11
L17:
	;
	v33 = F_wolfSSL_Realloc(m, v20, v19+int32(1))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v35 = v33
	goto L11
L19:
	;
	v39 = v35
	goto L10
L20:
	;
	base.MemoryCopy(m, v39, l1, v19)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v19)), 0, 1))) = uint8(v43)
	v50 = int32(1)
	goto L1
}
func F_wolfSSL_BIO_set_flags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v3 | l1
	} else {
	}
	return
}
func F_wolfSSL_BIO_wpending(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v2 = int32(0)
	if l0 == v2 {
		v15 = v2
		return v15
	} else {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		switch v5 - int32(4) {
		case 0:
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			return v8
		case 1:
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v10 == int32(0) {
				v15 = v2
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
				v15 = v13
			}
			return v15
		default:
			v15 = v2
			return v15
		}
	}
}

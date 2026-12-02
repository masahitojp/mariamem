package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_az_allocator(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893424, 0, 4)))
	v9 = F_my_malloc(m, l1*l2, int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_my_az_free(m *base.Module, l0 int32, l1 int32) {
	var v4 int32
	_ = v4
	F_my_free(m, l1)
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F_my_base64_decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v214 int32
	_ = v214
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v243 int32
	_ = v243
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	v6 = int32(0)
	v17 = l0 + l1
	if l1 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(v17) <= base.Ui32(v225) {
		v267 = v225
		v272 = v230
		goto L57
	} else {
		goto L58
	}
L2:
	;
	v225 = l0
	v227 = l2
	v230 = v6
	goto L1
L3:
	;
	goto L4
L4:
	;
	v26 = l0
	v28 = l2
	goto L8
L5:
	;
	v225 = v17
	v227 = v28
	v230 = v214
	goto L1
L6:
	;
	v225 = v191 + int32(1)
	v227 = v28
	v230 = v46
	goto L1
L7:
	;
	v225 = v183
	v227 = v184
	v230 = int32(0)
	goto L1
L8:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16004896, 1))))
	if v39 == int32(-2) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v183 = v129 + int32(1)
	v184 = v179
	goto L7
L10:
	;
	v43 = v26 + int32(1)
	if v43 != v17 {
		v26 = v43
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v46 = int32(1)
	if v39 < int32(0) {
		v225 = v26
		v227 = v28
		v230 = v46
		goto L1
	} else {
		goto L14
	}
L13:
	;
	v214 = int32(0)
	goto L5
L14:
	;
	v50 = v26 + int32(1)
	if base.Ui32(v17) <= base.Ui32(v50) {
		v191 = v26
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v57 = v50
	goto L16
L16:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v69 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16004896, 1))))
	if v69 == int32(-2) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v69 < int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v73 = v57 + int32(1)
	if v17 != v73 {
		v57 = v73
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
	v214 = v46
	goto L5
L22:
	;
	v225 = v57
	v227 = v28
	v230 = v46
	goto L1
L23:
	;
	goto L24
L24:
	;
	v78 = v57 + int32(1)
	if base.Ui32(v17) <= base.Ui32(v78) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v225 = v57 + int32(1)
	v227 = v28
	v230 = v46
	goto L1
L26:
	;
	goto L27
L27:
	;
	v86 = v78
	goto L28
L28:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16004896, 1))))
	if v99 == int32(-2) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v109 = v69<<(uint(int32(6))%32) + v39<<(uint(int32(12))%32)
	v110 = int32(0)
	v111 = base.B2i32(v99 < v110)
	if v111 == v110 {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v103 = v86 + int32(1)
	if v17 != v103 {
		v86 = v103
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v214 = v46
	goto L5
L34:
	;
	v122 = v86 + int32(1)
	if base.Ui32(v17) <= base.Ui32(v122) {
		v191 = v86
		goto L6
	} else {
		goto L39
	}
L35:
	;
	v119 = v99 + v109
	v120 = int32(-1)
	goto L34
L36:
	;
	goto L37
L37:
	;
	if v98 != int32(61) {
		v225 = v86
		v227 = v28
		v230 = v46
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v119 = v109
	v120 = int32(-2)
	goto L34
L39:
	;
	v129 = v122
	goto L40
L40:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v141 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16004896, 1))))
	if v141 == int32(-2) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v148 = v129 + int32(1)
	v150 = v119 << (uint(int32(6)) % 32)
	if int32(0) <= v141 {
		goto L48
	} else {
		goto L49
	}
L42:
	;
	v145 = v129 + int32(1)
	if v17 != v145 {
		v129 = v145
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	goto L41
L45:
	;
	v214 = v46
	goto L5
L46:
	;
	if base.Ui32(v148) < base.Ui32(v17) {
		v26 = v148
		v28 = v179
		goto L8
	} else {
		goto L56
	}
L47:
	;
	v167 = v141 + v150
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2, 1))) = uint8(v167)
	v170 = int32(base.Ui32(v167) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))) = uint8(v170)
	v173 = int32(base.Ui32(v167) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v173)
	v179 = v28 + int32(3)
	goto L46
L48:
	;
	if v111 == int32(0) {
		goto L47
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	if v140 != int32(61) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v225 = v129
	v227 = v28
	v230 = v46
	goto L1
L52:
	;
	v225 = v129
	v227 = v28
	v230 = v46
	goto L1
L53:
	;
	goto L54
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2, 1))) = uint8(v150)
	v159 = int32(base.Ui32(v119) >> (uint(int32(2)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))) = uint8(v159)
	v162 = int32(base.Ui32(v119) >> (uint(int32(10)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v162)
	v166 = v28 + v120 + int32(3)
	if l4&int32(1) != 0 {
		v179 = v166
		goto L46
	} else {
		goto L55
	}
L55:
	;
	v183 = v148
	v184 = v166
	goto L7
L56:
	;
	goto L9
L57:
	;
	if l3 != 0 {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v243 = v225
	goto L59
L59:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16004896, 1))))
	if v256 != int32(254) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v267 = l0 + l1
	v272 = v230
	goto L57
L61:
	;
	v267 = v243
	v272 = int32(1)
	goto L57
L62:
	;
	goto L63
L63:
	;
	v261 = v243 + int32(1)
	if v261 != v17 {
		v243 = v261
		goto L59
	} else {
		goto L64
	}
L64:
	;
	goto L60
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v267
	goto L67
L66:
	;
	goto L67
L67:
	;
	if v272 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v282 = int32(-1)
	goto L70
L69:
	;
	v282 = v227 - l2
	goto L70
L70:
	;
	return v282
}
func F_my_casefold_ujis(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = l1 + l2
	if l5 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v132 = l3
	goto L3
L3:
	;
	return v132 - l3
L4:
	;
	v14 = int32(0)
	goto L6
L5:
	;
	v14 = int32(4)
	goto L6
L6:
	;
	v16 = l0 + int32(68)
	v18 = l1
	v23 = l3
	goto L7
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, l0, v18, v11)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L8:
	;
	v132 = v122
	goto L3
L9:
	;
	if base.Ui32(v124) < base.Ui32(v11) {
		v18 = v124
		v23 = v122
		goto L7
	} else {
		goto L31
	}
L10:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v113)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v115)
	v117 = int32(1)
	v122 = v23 + v117
	v124 = v18 + v117
	goto L9
L11:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v105)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1, 1))) = uint8(v107)
	v109 = int32(2)
	v122 = v103 + v109
	v124 = v102 + v109
	goto L9
L12:
	;
	if v36 != int32(3) {
		v102 = v18
		v103 = v23
		goto L11
	} else {
		goto L30
	}
L13:
	;
	if v68 == int32(0) {
		goto L12
	} else {
		goto L23
	}
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(4))), 0, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v56<<(uint(int32(2))%32))), 1024, 4)))
	if v60 == int32(0) {
		goto L12
	} else {
		goto L22
	}
L15:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(4))), 0, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v41<<(uint(int32(2))%32))), 0, 4)))
	if v45 == int32(0) {
		v102 = v18
		v103 = v23
		goto L11
	} else {
		goto L21
	}
L16:
	;
	return int32(0)
L17:
	;
	if int32(1) < v29 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v36 = v29
	goto L20
L19:
	;
	v36 = int32(0)
	goto L20
L20:
	;
	switch v36 {
	case 0:
		goto L10
	default:
		goto L14
	case 2:
		goto L15
	}
L21:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v68 = v45 + v48<<(uint(int32(3))%32)
	goto L13
L22:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v68 = v60 + v63<<(uint(int32(3))%32)
	goto L13
L23:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v14)), 0, 4)))
	if int32(65536) <= v72 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v72)
	v122 = v88 + int32(1)
	v124 = v18 + v36
	goto L9
L25:
	;
	v84 = int32(base.Ui32(v72) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v84)
	v88 = v82 + int32(1)
	goto L24
L26:
	;
	v76 = int32(base.Ui32(v72) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v76)
	v82 = v23 + int32(1)
	goto L25
L27:
	;
	goto L28
L28:
	;
	if v72 < int32(256) {
		v88 = v23
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v82 = v23
	goto L25
L30:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v96)
	v98 = int32(1)
	v102 = v18 + v98
	v103 = v23 + v98
	goto L11
L31:
	;
	goto L8
}
func F_my_charpos_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l3
}
func F_my_charpos_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v5 = l2 - l1
	v9 = l3 << (uint(int32(2)) % 32)
	if base.Ui32(v5) < base.Ui32(v9) {
		v11 = v5 + int32(4)
	} else {
		v11 = v9
	}
	return v11
}
func F_my_charset_get_contractions(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v2 == int32(0) {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 12, 4)))
		if v10 != 0 {
			v11 = v2 + int32(12)
		} else {
			v11 = int32(0)
		}
		return v11
	}
}
func F_my_checksum(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	v4 = F_crc32_z(m, l0, l1, l2)
	return v4
}
func F_my_coll_lexem_next(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v14) <= base.Ui32(v13) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v200
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v205
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v198
	m.G0 = v11 + int32(16)
	return
L2:
	;
	v198 = v13
	v200 = v2
	goto L1
L3:
	;
	goto L4
L4:
	;
	v17 = v13
	goto L6
L5:
	;
	v198 = v17 + int32(1)
	v200 = int32(9)
	goto L1
L6:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	switch v24 - int32(9) {
	case 0, 1, 4, 23:
		goto L9
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81:
		goto L12
	case 29:
		goto L18
	case 38:
		goto L16
	case 51:
		goto L15
	case 52:
		goto L17
	case 82:
		goto L19
	case 83:
		goto L14
	default:
		goto L13
	}
L7:
	;
	v198 = v14
	v200 = v189
	goto L1
L8:
	;
	goto L7
L9:
	;
	v183 = v17 + int32(1)
	if v183 != v14 {
		v17 = v183
		goto L6
	} else {
		goto L60
	}
L10:
	;
	v165 = int32(6)
	if int32(0) <= v153 {
		goto L52
	} else {
		goto L53
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v24
	v198 = v17 + int32(1)
	v200 = int32(5)
	goto L1
L12:
	;
	v153 = base.I32_extend8_s(v24)
	if base.Ui32((v153-int32(127))&int32(255)) < base.Ui32(int32(162)) {
		goto L10
	} else {
		goto L51
	}
L13:
	;
	if v24 == int32(124) {
		goto L5
	} else {
		goto L50
	}
L14:
	;
	v97 = v17 + int32(2)
	if base.Ui32(v14) <= base.Ui32(v97) {
		goto L11
	} else {
		goto L37
	}
L15:
	;
	v65 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v65
	v69 = v17 + v65
	if base.Ui32(v14) <= base.Ui32(v69) {
		v198 = v69
		v200 = v65
		goto L1
	} else {
		goto L28
	}
L16:
	;
	v198 = v17 + int32(1)
	v200 = int32(8)
	goto L1
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	v59 = int32(1)
	v198 = v17 + v59
	v200 = v59
	goto L1
L18:
	;
	v198 = v17 + int32(1)
	v200 = int32(4)
	goto L1
L19:
	;
	v27 = int32(6)
	v29 = v17 + int32(1)
	if base.Ui32(v14) <= base.Ui32(v29) {
		v198 = v29
		v200 = v27
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v33 = int32(1)
	v34 = v29
	goto L21
L21:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	switch v40 - int32(91) {
	case 0:
		goto L24
	default:
		v50 = v33
		goto L23
	case 2:
		goto L25
	}
L22:
	;
	v189 = v27
	goto L8
L23:
	;
	v52 = v34 + int32(1)
	if base.Ui32(v52) < base.Ui32(v14) {
		v33 = v50
		v34 = v52
		goto L21
	} else {
		goto L27
	}
L24:
	;
	v50 = v33 + int32(1)
	goto L23
L25:
	;
	v44 = v33 - int32(1)
	if v44 != 0 {
		v50 = v44
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v198 = v34 + int32(1)
	v200 = int32(7)
	goto L1
L27:
	;
	goto L22
L28:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v71 != int32(60) {
		v198 = v69
		v200 = v65
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v74 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v74
	v77 = v17 + v74
	if base.Ui32(v14) <= base.Ui32(v77) {
		v189 = v65
		goto L8
	} else {
		goto L30
	}
L30:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v79 != int32(60) {
		v198 = v77
		v200 = v65
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v82 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v82
	v85 = v17 + v82
	if base.Ui32(v14) <= base.Ui32(v85) {
		v189 = v65
		goto L8
	} else {
		goto L32
	}
L32:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v87 != int32(60) {
		v198 = v85
		v200 = v65
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v90 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v90
	v93 = v17 + v90
	if base.Ui32(v93) < base.Ui32(v14) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v95 = v93
	goto L36
L35:
	;
	v95 = v14
	goto L36
L36:
	;
	v198 = v95
	v200 = v65
	goto L1
L37:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(1))), 0, 1))))
	if v101 != int32(117) {
		goto L11
	} else {
		goto L38
	}
L38:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18482952, 0, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 1, 1))))
	if int32(0) <= v108 {
		goto L11
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v115 = v97
	v120 = v2
	goto L40
L40:
	;
	v121 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v123 = v121 - int32(48)
	if base.Ui32(v123) < base.Ui32(int32(10)) {
		v142 = v123
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v198 = v149
	v200 = int32(5)
	goto L1
L42:
	;
	v145 = v120<<(uint(int32(4))%32) + v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v145
	v149 = v115 + int32(1)
	if base.Ui32(v149) < base.Ui32(v14) {
		v115 = v149
		v120 = v145
		goto L40
	} else {
		goto L49
	}
L43:
	;
	if base.Ui32(v121-int32(97)) <= base.Ui32(int32(5)) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v142 = v121 - int32(87)
	goto L42
L45:
	;
	goto L46
L46:
	;
	v132 = int32(5)
	if v121 < int32(55) {
		v198 = v115
		v200 = v132
		goto L1
	} else {
		goto L47
	}
L47:
	;
	if base.Ui32(int32(5)) < base.Ui32(v121-int32(65)) {
		v198 = v115
		v200 = v132
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v142 = v121 - int32(55)
	goto L42
L49:
	;
	goto L41
L50:
	;
	goto L12
L51:
	;
	goto L11
L52:
	;
	v198 = v17
	v200 = v165
	goto L1
L53:
	;
	goto L54
L54:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 20, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(18482912), v11+int32(12), v17, v14)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	return
L56:
	;
	if int32(0) < v174 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
	v198 = v17 + v174
	v200 = int32(5)
	goto L1
L58:
	;
	goto L59
L59:
	;
	v198 = v17
	v200 = v165
	goto L1
L60:
	;
	v189 = v2
	goto L8
}
func F_my_cset_init_8bit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v326 int64
	_ = v326
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v334 int64
	_ = v334
	var v336 int32
	_ = v336
	var v342 int64
	_ = v342
	var v344 int32
	_ = v344
	var v348 int64
	_ = v348
	var v353 int32
	_ = v353
	var v364 int32
	_ = v364
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v388 int64
	_ = v388
	var v395 int32
	_ = v395
	var v407 int32
	_ = v407
	var v419 int32
	_ = v419
	var v428 int32
	_ = v428
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(3072)
	m.G0 = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(60))), 0, 4)))
	if v18 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v110 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v110)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v112 | v104
	v115 = int32(1)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v116 == int32(0) {
		v428 = v115
		goto L21
	} else {
		goto L22
	}
L2:
	;
	v104 = v3
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = v3
	goto L6
L5:
	;
	v61 = int32(0)
	v62 = v18
	goto L13
L6:
	;
	v32 = v23 + v18
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
	if base.Ui32(int32(128)) <= base.Ui32(v33) {
		v57 = v3
		goto L5
	} else {
		goto L8
	}
L7:
	;
	v57 = int32(4096)
	goto L5
L8:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(2))), 0, 2))))
	if base.Ui32(int32(127)) < base.Ui32(v38) {
		v57 = v3
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(4))), 0, 2))))
	if base.Ui32(int32(127)) < base.Ui32(v43) {
		v57 = v3
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(6))), 0, 2))))
	if base.Ui32(int32(127)) < base.Ui32(v48) {
		v57 = v3
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v52 = v23 + int32(8)
	if v52 != int32(512) {
		v23 = v52
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	if v61 != v70 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v104 = v57 | int32(8192)
	goto L1
L15:
	;
	goto L14
L16:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(2))), 0, 2))))
	if v61+int32(1) != v76 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(4))), 0, 2))))
	if v61+int32(2) != v82 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(6))), 0, 2))))
	if v61+int32(3) != v88 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v93 = v61 + int32(4)
	if v93 != int32(128) {
		v61 = v93
		v62 = v62 + int32(8)
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v104 = v57
	goto L1
L21:
	;
	m.G0 = v14 + int32(3072)
	return v428
L22:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v119 == int32(0) {
		v428 = v115
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v18 == int32(0) {
		v428 = v115
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v124 == int32(0) {
		v428 = v115
		goto L21
	} else {
		goto L25
	}
L25:
	;
	base.MemoryFill(m, v14, int32(0), int32(3072))
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))))
	v135 = v14 + int32(base.Ui32(v130)>>(uint(int32(8))%32))*int32(12)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v136 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v136 + int32(1)
	v157 = int32(2)
	goto L36
L27:
	;
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 2))))
	if base.Ui32(v130) < base.Ui32(v137) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 6, 2))) = uint16(v130)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 2))) = uint16(v130)
	goto L26
L30:
	;
	v139 = v130
	goto L32
L31:
	;
	v139 = v137
	goto L32
L32:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 2))) = uint16(v139)
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 6, 2))))
	if base.Ui32(v141) < base.Ui32(v130) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v143 = v130
	goto L35
L34:
	;
	v143 = v141
	goto L35
L35:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 6, 2))) = uint16(v143)
	goto L26
L36:
	;
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v157)), 0, 2))))
	if v164 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	F_qsort(m, v14, int32(256), int32(12), int32(132))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L52
	} else {
		goto L53
	}
L38:
	;
	v169 = v14 + int32(base.Ui32(v164)>>(uint(int32(8))%32))*int32(12)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	if v170 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	goto L40
L40:
	;
	v191 = v157 + int32(2)
	if v191 != int32(512) {
		v157 = v191
		goto L36
	} else {
		goto L51
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v170 + int32(1)
	goto L40
L42:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 6, 2))) = uint16(v164)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 2))) = uint16(v164)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 2))))
	if base.Ui32(v164) < base.Ui32(v175) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v177 = v164
	goto L47
L46:
	;
	v177 = v175
	goto L47
L47:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 2))) = uint16(v177)
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 6, 2))))
	if base.Ui32(v179) < base.Ui32(v164) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v181 = v164
	goto L50
L49:
	;
	v181 = v179
	goto L50
L50:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 6, 2))) = uint16(v181)
	goto L41
L51:
	;
	goto L37
L52:
	;
	return int32(0)
L53:
	;
	v212 = v3
	goto L54
L54:
	;
	v216 = v14 + v212*int32(12)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	if v217 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	v291 = m.T0[v290].(func(*base.Module, int32) int32)(m, v279<<(uint(int32(3))%32)+int32(8))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L52
	} else {
		goto L73
	}
L56:
	;
	goto L55
L57:
	;
	v279 = v212
	goto L56
L58:
	;
	goto L59
L59:
	;
	v220 = int32(1)
	v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 6, 2))))
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 2))))
	v225 = v221 - v222 + v220
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	v227 = m.T0[v226].(func(*base.Module, int32) int32)(m, v225)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L52
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 8, 4))) = v227
	if v227 == int32(0) {
		v428 = v220
		goto L21
	} else {
		goto L61
	}
L61:
	;
	if v225 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	base.MemoryFill(m, v227, int32(0), v225)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v237 = v220
	v238 = int32(2)
	goto L65
L65:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(60))), 0, 4)))
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v238)), 0, 2))))
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 2))))
	if base.Ui32(v248) < base.Ui32(v249) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v270 = int32(256)
	v272 = v212 + int32(1)
	if v272 != v270 {
		v212 = v272
		goto L54
	} else {
		goto L72
	}
L67:
	;
	v267 = v237 + int32(1)
	if v267 != int32(256) {
		v237 = v267
		v238 = v238 + int32(2)
		goto L65
	} else {
		goto L71
	}
L68:
	;
	v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 6, 2))))
	if base.Ui32(v251) <= base.Ui32((v248-int32(1))&int32(65535)) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v258 = v227 + (v248 - v249)
	v259 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	if int32(0) < v259 {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))) = uint8(v237)
	goto L67
L71:
	;
	goto L66
L72:
	;
	v279 = v270
	goto L56
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v291
	if v291 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v428 = int32(1)
	goto L21
L75:
	;
	goto L76
L76:
	;
	if v279 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v298 = v279 & int32(3)
	if base.Ui32(int32(4)) <= base.Ui32(v279) {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	v419 = v291
	goto L79
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+v279<<(uint(int32(3))%32))), 0, 8))) = int64(0)
	v428 = int32(0)
	goto L21
L80:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v419 = v407
	goto L79
L81:
	;
	v313 = int32(0)
	v314 = v14 + int32(40)
	goto L84
L82:
	;
	v364 = int32(0)
	goto L83
L83:
	;
	v377 = v364*int32(12) + v14 + int32(4)
	v378 = v364 << (uint(int32(3)) % 32)
	v380 = v298
	goto L88
L84:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314-int32(36))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v313)), 0, 8))) = v326
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v332 = int32(24)
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314-v332)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+v313+int32(8))), 0, 8))) = v334
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314-int32(12))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336+v313+int32(16))), 0, 8))) = v342
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+v313+v332)), 0, 8))) = v348
	v353 = v313 + int32(32)
	if v279<<(uint(int32(3))%32)&int32(-32) != v353 {
		v313 = v353
		v314 = v314 + int32(48)
		goto L84
	} else {
		goto L86
	}
L85:
	;
	if v298 == int32(0) {
		goto L80
	} else {
		goto L87
	}
L86:
	;
	goto L85
L87:
	;
	v364 = v279 & int32(-4)
	goto L83
L88:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v388 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+v378)), 0, 8))) = v388
	v395 = v380 - int32(1)
	if v395 != 0 {
		v377 = v377 + int32(12)
		v378 = v378 + int32(8)
		v380 = v395
		goto L88
	} else {
		goto L90
	}
L89:
	;
	goto L80
L90:
	;
	goto L89
}
func F_my_getopt_init_one_value(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v7 int32
	_ = v7
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	v3 = l2
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	switch v7&int32(63) - int32(2) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v3)
		return
	case 1:
		v15 = F_getopt_ll_limit_value(m, base.I64_extend32_s(v3), l0, int32(0))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v15)
			return
		}
	case 2:
		v22 = F_getopt_ull_limit_value(m, v3&int64(4294967295), l0, int32(0))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v22)
			return
		}
	case 3:
		v27 = F_getopt_ll_limit_value(m, base.I64_extend32_s(v3), l0, int32(0))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v27)
			return
		}
	case 4:
		v33 = F_getopt_ull_limit_value(m, v3&int64(4294967295), l0, int32(0))
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return
		} else {
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v33)
			return
		}
	case 5:
		v37 = F_getopt_ll_limit_value(m, v3, l0, int32(0))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v37
			return
		}
	case 6:
		v41 = F_getopt_ull_limit_value(m, v3, l0, int32(0))
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v41
			return
		}
	case 7:
		v68 = base.I32_wrap_i64(v3)
		if v68 == int32(0) {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v68
			return
		}
	case 8:
		v72 = base.I32_wrap_i64(v3)
		if v72 == int32(0) {
			return
		} else {
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			F_my_free(m, v75)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return
			} else {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893408, 0, 4)))
				v81 = F_my_strdup(m, v72, int32(16))
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v81
					return
				}
			}
		}
	default:
		return
	case 10:
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v3)
		return
	case 11, 13:
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v3
		return
	case 12:
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v3
		return
	case 14:
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v47 = v45 >> (uint(int32(31)) % 32)
		v50 = base.I64_extend_i32_u(v45 ^ v47 - v47)
		if v45 < int32(0) {
			v56 = base.I64_extend_i32_u(base.B2i32(v3 == int64(0)))
		} else {
			v56 = v3
		}
		if v56 != int64(0) {
			v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v59 | v50
			return
		} else {
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v62 & (v50 ^ int64(-1))
			return
		}
	}
}
func F_my_handler_delete_with_symlink(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(512)
	m.G0 = v7
	v9 = F_my_is_symlink(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			v27 = v3
			v28 = F_my_delete(m, l0, l1)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(512)
				return v27 | base.B2i32(v28 != int32(0))
			}
		} else {
			v15 = F_my_realpath(m, v7, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v15 != 0 {
					v27 = v3
					v28 = F_my_delete(m, l0, l1)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						m.G0 = v7 + int32(512)
						return v27 | base.B2i32(v28 != int32(0))
					}
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18492044, 0, 4)))
					v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v7)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						if v19 != 0 {
							v27 = v3
							v28 = F_my_delete(m, l0, l1)
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return int32(0)
							} else {
								m.G0 = v7 + int32(512)
								return v27 | base.B2i32(v28 != int32(0))
							}
						} else {
							v23 = F_my_delete(m, v7, l1|int32(512))
							mBase = m.M
							v24 = m.ExcPending
							if v24 != 0 {
								return int32(0)
							} else {
								v27 = base.B2i32(v23 != int32(0))
								v28 = F_my_delete(m, l0, l1)
								mBase = m.M
								v29 = m.ExcPending
								if v29 != 0 {
									return int32(0)
								} else {
									m.G0 = v7 + int32(512)
									return v27 | base.B2i32(v28 != int32(0))
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_my_lengthsp_mb2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	if l2 < int32(2) {
		v26 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v26
L2:
	;
	v8 = l2
	goto L3
L3:
	;
	v9 = l1 + v8
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9-int32(1))), 0, 1))))
	if v12 != int32(32) {
		v26 = v8
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v26 = v21
	goto L1
L5:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9-int32(2))), 0, 1))))
	if v17 != 0 {
		v26 = v8
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v21 = v8 - int32(2)
	if base.B2i32(v8 < int32(4)) == int32(0) {
		v8 = v21
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L4
}
func F_my_load_path(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	v7 = m.G0
	v9 = v7 - int32(544)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v11 == int32(126) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	goto L62
L2:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v14 == int32(47) {
		v179 = l1
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v17 = int32(0)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891752, 0, 4)))
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	goto L4
L6:
	;
	if v47 != 0 {
		v179 = l1
		goto L1
	} else {
		goto L19
	}
L7:
	;
	goto L6
L8:
	;
	v47 = base.B2i32(v43 == int32(47))
	goto L7
L9:
	;
	if v20 != int32(126) {
		v43 = v20
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v20 != int32(126) {
		v43 = v20
		goto L8
	} else {
		goto L17
	}
L12:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v26 != int32(47) {
		v43 = int32(126)
		goto L8
	} else {
		goto L13
	}
L13:
	;
	if l1 == v22 {
		v47 = v17
		goto L7
	} else {
		goto L14
	}
L14:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v30 != int32(126) {
		v43 = v30
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if v34 != int32(47) {
		v43 = int32(126)
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v47 = v17
	goto L7
L17:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v40 == int32(47) {
		v47 = v17
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v43 = int32(126)
	goto L8
L19:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v48 == int32(46) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v131 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
	v134 = int32(16)
	v135 = v9 + v134
	v138 = m.G0
	v140 = v138 - v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4))) = v9
	if l2 == v131 {
		v170 = v135
		goto L47
	} else {
		goto L48
	}
L21:
	;
	v91 = F_strlen(m, l1)
	mBase = m.M
	v93 = F_my_getwd(m, v9+int32(16), v85|int32(512)-v91)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L34
	} else {
		goto L35
	}
L22:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v52 == int32(47) {
		v85 = int32(2)
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v56 = int32(0)
	v62 = l1
	v63 = int32(8859819)
	goto L28
L25:
	;
	goto L24
L26:
	;
	if l2 == int32(0) {
		v85 = v56
		goto L21
	} else {
		goto L32
	}
L27:
	;
	goto L26
L28:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v67 == int32(0) {
		v79 = int32(1)
		goto L27
	} else {
		goto L30
	}
L29:
	;
	v79 = int32(0)
	goto L27
L30:
	;
	v70 = int32(1)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if v67 == v72 {
		v62 = v62 + v70
		v63 = v63 + v70
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	if v79 == int32(0) {
		goto L20
	} else {
		goto L33
	}
L33:
	;
	v85 = v56
	goto L21
L34:
	;
	return
L35:
	;
	if v93 != 0 {
		v179 = l1
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v96 = v9 + int32(16)
	v97 = F_strlen(m, v96)
	mBase = m.M
	v100 = v97 + v96
	v103 = int32(512) - v97
	if v103 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v179 = v9 + int32(16)
	goto L1
L38:
	;
	goto L37
L39:
	;
	v105 = v100
	v106 = l1 + v85
	v107 = v103
	goto L42
L40:
	;
	v119 = v100
	goto L41
L41:
	;
	v123 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v123)
	goto L38
L42:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v109)
	if v109 == int32(0) {
		goto L38
	} else {
		goto L44
	}
L43:
	;
	v119 = v114
	goto L41
L44:
	;
	v113 = int32(1)
	v114 = v105 + v113
	v118 = v107 - v113
	if v118 != 0 {
		v105 = v114
		v106 = v106 + v113
		v107 = v118
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v179 = v9 + int32(16)
	goto L1
L47:
	;
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v175)
	goto L46
L48:
	;
	v144 = v9 + int32(528)
	v145 = v135
	v147 = l2
	goto L49
L49:
	;
	if v145 == v144 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v170 = v151
	goto L47
L51:
	;
	v170 = v144
	goto L47
L52:
	;
	goto L53
L53:
	;
	v151 = v145
	v153 = v147
	goto L55
L54:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4))) = v165 + int32(4)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	if v169 != 0 {
		v145 = v151
		v147 = v169
		goto L49
	} else {
		goto L59
	}
L55:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v156)
	if v156 == int32(0) {
		goto L54
	} else {
		goto L57
	}
L56:
	;
	v170 = v144
	goto L47
L57:
	;
	v160 = int32(1)
	v163 = v151 + v160
	if v163 != v144 {
		v151 = v163
		v153 = v153 + v160
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	goto L50
L60:
	;
	m.G0 = v9 + int32(544)
	return
L61:
	;
	goto L60
L62:
	;
	v185 = l0
	v186 = v179
	v187 = int32(511)
	goto L65
L64:
	;
	v203 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))) = uint8(v203)
	goto L61
L65:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))) = uint8(v189)
	if v189 == int32(0) {
		goto L61
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	v193 = int32(1)
	v194 = v185 + v193
	v198 = v187 - v193
	if v198 != 0 {
		v185 = v194
		v186 = v186 + v193
		v187 = v198
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
}
func F_my_md5_init(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	v2 = F_wc_InitMd5(m, l0)
	return
}
func F_my_md5_input(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v4 int32
	_ = v4
	v4 = F_wc_Md5Update(m, l0, l1, l2)
	return
}
func F_my_net_read_packet(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = F_my_net_read_packet_reallen(m, l0, l1, v6+int32(12))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return v10
	}
}
func F_my_numcells_eucjp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v4 = int32(0)
	if base.Ui32(l1) < base.Ui32(l2) {
		v9 = v4
		v10 = l1
		for {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
			switch v17 - int32(142) {
			case 0:
				v28 = int32(1)
				v29 = int32(2)
			case 1:
				v28 = int32(2)
				v29 = int32(3)
			default:
				if int32(0) <= base.I32_extend8_s(v17) {
					v27 = int32(1)
				} else {
					v27 = int32(2)
				}
				v28 = v27
				v29 = v27
			}
			v30 = v9 + v28
			v31 = v10 + v29
			if base.Ui32(v31) < base.Ui32(l2) {
				v9 = v30
				v10 = v31
				continue
			} else {
				break
			}
			break
		}
		v33 = v30
	} else {
		v33 = v4
	}
	return v33
}
func F_my_rnd(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 float64
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = base.I32_rem_u_s(v5+v6*int32(3), v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v11
	v16 = base.I32_rem_u_s(v11+v5+int32(33), v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
	v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	return base.F64_div(base.F64_convert_i32_u(v11), v19)
}
func F_my_sha256(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v91 int32
	_ = v91
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	var v128, v128__h uint64
	_, _ = v128, v128__h
	var v131 int32
	_ = v131
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138, v138__h uint64
	_, _ = v138, v138__h
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	if v7 == int32(0) {
	} else {
		v12, v12__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, v7, int32(16), v12, v12__h)
		v15, v15__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		base.Simd_p_v128_store(m, v7, int32(0), v15, v15__h)
		v18, v18__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v7, int32(96), v18, v18__h)
	}
	v23 = F_wc_Sha256Update(m, v7, l1, l2)
	mBase = m.M
	if v7 == int32(0) {
	} else {
		if l0 == int32(0) {
		} else {
			v30 = F_Sha256Final(m, v7)
			mBase = m.M
			if v30 != 0 {
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				v32 = int32(16)
				v35 = int32(-16711936)
				v37 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(base.Ui32((v31^base.I32_rotr(v31, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v31, v37)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(base.Ui32((v43^base.I32_rotr(v43, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v43, v37)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = int32(base.Ui32((v55^base.I32_rotr(v55, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v55, v37)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = int32(base.Ui32((v67^base.I32_rotr(v67, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v67, v37)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(base.Ui32((v79^base.I32_rotr(v79, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v79, v37)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(base.Ui32((v91^base.I32_rotr(v91, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v91, v37)
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(base.Ui32((v103^base.I32_rotr(v103, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v103, v37)
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(base.Ui32((v115^base.I32_rotr(v115, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v115, v37)
				v131 = int32(0)
				v135, v135__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
				v138, v138__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
				base.Simd_p_fx59(m, v7, l0, v135, v135__h, v138, v138__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4))) = v131
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 8))) = int64(0)
			}
		}
	}
	m.G0 = v7 + int32(112)
	return
}
func F_my_sha256_result(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110 int32
	_ = v110
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			v9 = F_Sha256Final(m, l0)
			mBase = m.M
			if v9 != 0 {
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v11 = int32(16)
				v14 = int32(-16711936)
				v16 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v10, v16)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v22^base.I32_rotr(v22, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v22, v16)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v34^base.I32_rotr(v34, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v34, v16)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v46^base.I32_rotr(v46, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v46, v16)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v58, v16)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v70^base.I32_rotr(v70, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v70, v16)
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v82^base.I32_rotr(v82, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v82, v16)
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v94^base.I32_rotr(v94, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v94, v16)
				v110 = int32(0)
				v114, v114__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
				v117, v117__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
				base.Simd_p_fx59(m, l0, l1, v114, v114__h, v117, v117__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v110
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
			}
		}
	}
	return
}
func F_my_sha512_init(m *base.Module, l0 int32) {
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	if l0 == int32(0) {
	} else {
		v7 = int32(0)
		base.MemoryFill(m, l0-int32(-64), v7, int32(160))
		v10, v10__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, l0, int32(48), v10, v10__h)
		v13, v13__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, l0, int32(32), v13, v13__h)
		v16, v16__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, l0, int32(16), v16, v16__h)
		v19, v19__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, l0, v7, v19, v19__h)
		v22, v22__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v22, v22__h)
	}
	return
}
func F_my_snprintf_mb2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v81 int32
	_ = v81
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
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v142 int32
	_ = v142
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v461 int32
	_ = v461
	var v476 int32
	_ = v476
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
	v23 = l1 + l2 - int32(1)
	v24 = l1
	v27 = l3
	v28 = l4
	goto L2
L1:
	;
	v476 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v476)
	m.G0 = v18 + int32(32)
	return v461 - l1
L2:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v39 != int32(37) {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v461 = v23
	goto L1
L4:
	;
	goto L3
L5:
	;
	v338 = v328 & int32(3)
	if v338 != 0 {
		goto L63
	} else {
		goto L64
	}
L6:
	;
	v322 = v24
	v325 = v92
	v328 = v102
	goto L5
L7:
	;
	v24 = v303
	v27 = v306 + int32(1)
	v28 = v307
	goto L2
L8:
	;
	v303 = v24 + int32(2)
	v306 = v289
	v307 = v28
	goto L7
L9:
	;
	if v39 == int32(0) {
		v461 = v24
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v54 = v27 + int32(2)
	goto L14
L12:
	;
	if v24 == v23 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v45)
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))) = uint8(v47)
	v289 = v27
	goto L8
L14:
	;
	v67 = v54 - int32(1)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	if base.Ui32((v68-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v54 = v54 + int32(1)
	goto L14
L17:
	;
	if base.Ui32(v68-int32(45)) < base.Ui32(int32(2)) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	if v68 == int32(108) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v85 = v82 & int32(255)
	switch v85 - int32(100) {
	case 0, 17:
		goto L24
	default:
		goto L23
	case 15:
		goto L25
	}
L20:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v82 = v81
	v83 = v54
	goto L19
L21:
	;
	goto L22
L22:
	;
	v82 = v68
	v83 = v67
	goto L19
L23:
	;
	if v24 == v23 {
		goto L4
	} else {
		goto L62
	}
L24:
	;
	if base.Ui32(v23-v24) <= base.Ui32(int32(31)) {
		v461 = v24
		goto L1
	} else {
		goto L39
	}
L25:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v90 = v28 + int32(4)
	if v88 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v92 = v88
	goto L28
L27:
	;
	v92 = int32(8875817)
	goto L28
L28:
	;
	v93 = F_strlen(m, v92)
	mBase = m.M
	v94 = v23 - v24
	v95 = int32(1)
	if base.Ui32(v93<<(uint(v95)%32)) < base.Ui32(v94) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v102 = v93
	goto L31
L30:
	;
	v102 = int32(base.Ui32(v94)>>(uint(v95)%32)) - v95
	goto L31
L31:
	;
	if v102 == int32(0) {
		v303 = v24
		v306 = v83
		v307 = v90
		goto L7
	} else {
		goto L32
	}
L32:
	;
	if base.Ui32(v102) < base.Ui32(int32(16)) {
		goto L6
	} else {
		goto L33
	}
L33:
	;
	if base.B2i32(base.Ui32(v92) < base.Ui32(v24+v102<<(uint(int32(1))%32)))&base.B2i32(base.Ui32(v24) < base.Ui32(v92+v102)) != 0 {
		goto L6
	} else {
		goto L34
	}
L34:
	;
	v117 = v102 & int32(-16)
	v121 = v24 + v117<<(uint(int32(1))%32)
	v122 = v24
	v128 = v92
	v134 = v117
	goto L35
L35:
	;
	v138 = int32(0)
	v142 = int32(16)
	base.Simd_p_fx525(m, v128, v122, 0x0, 0x0, 0x0, 0x0)
	v153 = v134 - v142
	if v153 != 0 {
		v122 = v122 + int32(32)
		v128 = v128 + v142
		v134 = v153
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if v102 != v117 {
		v322 = v121
		v325 = v92 + v117
		v328 = v102 & int32(15)
		goto L5
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	v24 = v121
	v27 = v83 + int32(1)
	v28 = v90
	goto L2
L39:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v162 = v18 + int32(16)
	if v85 == int32(100) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v167 = int32(-10)
	goto L42
L41:
	;
	v167 = int32(10)
	goto L42
L42:
	;
	v170 = m.G0
	v172 = v170 - int32(80)
	if v160&v167 < int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 1))))
	if v233 != 0 {
		goto L56
	} else {
		goto L57
	}
L44:
	;
	v176 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v176)
	v182 = int32(0) - v160
	v183 = v18 + int32(17)
	goto L46
L45:
	;
	v182 = v160
	v183 = v162
	goto L46
L46:
	;
	v184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 64, 1))) = uint8(v184)
	v186 = int32(10)
	v187 = base.I32_div_u_s(v182, v186)
	v192 = v187*int32(246) + v182 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 63, 1))) = uint8(v192)
	v195 = v172 + int32(63)
	if base.Ui32(v186) <= base.Ui32(v182) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v200 = v187
	v201 = v195
	goto L50
L48:
	;
	v218 = v195
	goto L49
L49:
	;
	v224 = v183 - int32(1)
	v225 = v218
	goto L53
L50:
	;
	v204 = v201 - int32(1)
	v206 = base.I32_div_u_s(v200, int32(10))
	v211 = v206*int32(246) + v200 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))) = uint8(v211)
	if base.Ui32(int32(9)) < base.Ui32(v200) {
		v200 = v206
		v201 = v204
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v218 = v204
	goto L49
L52:
	;
	goto L51
L53:
	;
	v227 = int32(1)
	v228 = v224 + v227
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v229)
	if v229 != 0 {
		v224 = v228
		v225 = v225 + v227
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L43
L55:
	;
	goto L54
L56:
	;
	v236 = v24
	v238 = v18 + int32(16)
	goto L59
L57:
	;
	v262 = v24
	goto L58
L58:
	;
	v24 = v262
	v27 = v83 + int32(1)
	v28 = v28 + int32(4)
	goto L2
L59:
	;
	v251 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v251)
	v253 = int32(1)
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v253)), 0, 1))) = uint8(v255)
	v258 = v236 + int32(2)
	v260 = v238 + v253
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	if v261 != 0 {
		v236 = v258
		v238 = v260
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v262 = v258
	goto L58
L61:
	;
	goto L60
L62:
	;
	v282 = int32(9472)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v282)
	v289 = v83
	goto L8
L63:
	;
	v341 = v338
	v343 = v322
	v346 = v325
	goto L66
L64:
	;
	v370 = v322
	v373 = v325
	v376 = v328
	goto L65
L65:
	;
	if base.Ui32(v328-int32(1)) < base.Ui32(int32(3)) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v356 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))) = uint8(v356)
	v358 = int32(1)
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v358)), 0, 1))) = uint8(v360)
	v363 = v346 + v358
	v365 = v343 + int32(2)
	v367 = v341 - v358
	if v367 != 0 {
		v341 = v367
		v343 = v365
		v346 = v363
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v370 = v365
	v373 = v363
	v376 = v328 & int32(-4)
	goto L65
L68:
	;
	goto L67
L69:
	;
	v24 = v370
	v27 = v83 + int32(1)
	v28 = v90
	goto L2
L70:
	;
	v389 = v370
	v392 = v373
	v395 = v376
	goto L72
L72:
	;
	v402 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v402)
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 1))))
	v405 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v405)), 0, 1))) = uint8(v402)
	v409 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v409)), 0, 1))) = uint8(v404)
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v409)), 0, 1))))
	v415 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v415)), 0, 1))) = uint8(v402)
	v419 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v419)), 0, 1))) = uint8(v414)
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v405)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+int32(6))), 0, 1))) = uint8(v402)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+int32(5))), 0, 1))) = uint8(v424)
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v419)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+int32(7))), 0, 1))) = uint8(v436)
	v441 = v389 + int32(8)
	v443 = v395 - v415
	if v443 != 0 {
		v389 = v441
		v392 = v392 + v415
		v395 = v443
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v24 = v441
	v27 = v83 + int32(1)
	v28 = v90
	goto L2
L74:
	;
	goto L73
}
func F_my_strntod_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v80 float64
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	v13 = m.G0
	v15 = v13 - int32(272)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v23 = int32(255)
	if base.Ui32(v23) <= base.Ui32(l2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v67
	v80 = F_my_strtod(m, v15+int32(16), l3, l4)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L15
	}
L2:
	;
	v26 = v23
	goto L4
L3:
	;
	v26 = l2
	goto L4
L4:
	;
	v27 = l1 + v26
	v28 = m.T0[v18].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v15+int32(12), l1, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return float64(0)
L6:
	;
	if v28 <= int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v67 = v15 + int32(16)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v40 = v15 + int32(16)
	v45 = v28
	v46 = l1
	goto L10
L10:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if base.Ui32(int32(100)) < base.Ui32(v50-int32(1)) {
		v67 = v40
		goto L1
	} else {
		goto L12
	}
L11:
	;
	v67 = v57
	goto L1
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v50)
	v57 = v40 + int32(1)
	v60 = v45 + v46
	v61 = m.T0[v18].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v15+int32(12), v60, v27)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	if int32(0) < v61 {
		v40 = v57
		v45 = v61
		v46 = v60
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = l1 + v82*(v83-(v15+int32(16)))
	m.G0 = v15 + int32(272)
	return v80
}
func F_my_strntoll_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int64
	_ = v146
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int64
	_ = v200
	var v213 int32
	_ = v213
	var v219 int64
	_ = v219
	var v223 int32
	_ = v223
	var v240 int64
	_ = v240
	var v243 int64
	_ = v243
	var v249 int64
	_ = v249
	var v255 int64
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v277 int32
	_ = v277
	var v288 int64
	_ = v288
	v7 = int32(0)
	v9 = int64(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v29 = l1 + l2
	v30 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v21+int32(12), l1, v29)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return v288
L2:
	;
	if l4 != 0 {
		goto L80
	} else {
		goto L81
	}
L3:
	;
	return int64(0)
L4:
	;
	if v30 <= int32(0) {
		v257 = l1
		v258 = v30
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v37 = l1
	v38 = v30
	v51 = v7
	goto L6
L6:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	switch v54 - int32(9) {
	case 0, 23, 34:
		v59 = v51
		goto L9
	default:
		goto L8
	case 36:
		goto L10
	}
L7:
	;
	v68 = base.I64_extend_i32_u(l3)
	v69 = base.I64_div_u_s(int64(-1), v68)
	v72 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v21+int32(12), v37, v29)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L3
	} else {
		goto L17
	}
L8:
	;
	goto L7
L9:
	;
	v62 = v37 + v38
	v63 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v21+int32(12), v62, v29)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	v59 = base.B2i32(v51 == int32(0))
	goto L9
L11:
	;
	if int32(0) < v63 {
		v37 = v62
		v38 = v63
		v51 = v59
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v257 = v62
	v258 = v63
	goto L2
L13:
	;
	if v51 != 0 {
		goto L69
	} else {
		goto L70
	}
L14:
	;
	if l4 != 0 {
		goto L63
	} else {
		goto L64
	}
L15:
	;
	if l4 != 0 {
		goto L59
	} else {
		goto L60
	}
L16:
	;
	if v197 == int32(0) {
		goto L14
	} else {
		goto L58
	}
L17:
	;
	if v72 <= int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v193 = v37
	v197 = v72
	v198 = v7
	v200 = v9
	goto L16
L19:
	;
	goto L20
L20:
	;
	v79 = base.I32_wrap_i64(v68*v69) ^ int32(-1)
	v80 = base.I64_extend_i32_s(l3)
	if l3 <= int32(36) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v85 = v37
	v89 = v72
	v90 = v7
	v92 = v9
	goto L24
L22:
	;
	goto L23
L23:
	;
	v139 = v37
	v143 = v72
	v144 = v7
	v146 = v9
	goto L41
L24:
	;
	v101 = v85 + v89
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v104 = v102 - int32(48)
	if base.Ui32(v104) < base.Ui32(int32(10)) {
		v119 = v104
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v193 = v101
	v197 = v133
	v198 = v129
	v200 = v130
	goto L16
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v119
	if l3 <= v119 {
		v213 = v101
		v219 = v92
		v223 = v90
		goto L15
	} else {
		goto L32
	}
L27:
	;
	if base.Ui32(v102-int32(65)) <= base.Ui32(int32(25)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v119 = v102 - int32(55)
	goto L26
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(int32(25)) < base.Ui32(v102-int32(97)) {
		v213 = v101
		v219 = v92
		v223 = v90
		goto L15
	} else {
		goto L31
	}
L31:
	;
	v119 = v102 - int32(87)
	goto L26
L32:
	;
	v122 = int32(1)
	if base.Ui64(v69) < base.Ui64(v92) {
		v129 = v122
		v130 = v92
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v133 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v21+int32(12), v101, v29)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L3
	} else {
		goto L39
	}
L34:
	;
	if v92 == v69 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.Ui32(v79) < base.Ui32(v119) {
		v129 = v122
		v130 = v69
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v129 = v90
	v130 = base.I64_extend_i32_u(v119) + v92*v80
	goto L33
L38:
	;
	goto L37
L39:
	;
	if int32(0) < v133 {
		v85 = v101
		v89 = v133
		v90 = v129
		v92 = v130
		goto L24
	} else {
		goto L40
	}
L40:
	;
	goto L25
L41:
	;
	v155 = v139 + v143
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v158 = v156 - int32(48)
	if base.Ui32(v158) < base.Ui32(int32(10)) {
		v173 = v158
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v193 = v155
	v197 = v187
	v198 = v183
	v200 = v184
	goto L16
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v173
	if base.Ui32(l3) <= base.Ui32(v173) {
		v213 = v155
		v219 = v146
		v223 = v144
		goto L15
	} else {
		goto L49
	}
L44:
	;
	if base.Ui32(int32(26)) <= base.Ui32(v156-int32(65)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if base.Ui32(int32(25)) < base.Ui32(v156-int32(97)) {
		v213 = v155
		v219 = v146
		v223 = v144
		goto L15
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v173 = v156 - int32(55)
	goto L43
L48:
	;
	v173 = v156 - int32(61)
	goto L43
L49:
	;
	v176 = int32(1)
	if base.Ui64(v69) < base.Ui64(v146) {
		v183 = v176
		v184 = v146
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v187 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v21+int32(12), v155, v29)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L3
	} else {
		goto L56
	}
L51:
	;
	if v146 == v69 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if base.Ui32(v79) < base.Ui32(v173) {
		v183 = v176
		v184 = v69
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v183 = v144
	v184 = base.I64_extend_i32_u(v173) + v146*v80
	goto L50
L55:
	;
	goto L54
L56:
	;
	if int32(0) < v187 {
		v139 = v155
		v143 = v187
		v144 = v183
		v146 = v184
		goto L41
	} else {
		goto L57
	}
L57:
	;
	goto L42
L58:
	;
	v213 = v193
	v219 = v200
	v223 = v198
	goto L15
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v213
	goto L61
L60:
	;
	goto L61
L61:
	;
	if v37 != v213 {
		goto L13
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(18)
	v288 = int64(0)
	goto L1
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
	goto L65
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(25)
	v288 = int64(0)
	goto L1
L66:
	;
	if v51 != 0 {
		goto L77
	} else {
		goto L78
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(68)
	v288 = v249
	goto L1
L68:
	;
	if v223 == int32(0) {
		goto L66
	} else {
		goto L76
	}
L69:
	;
	if int64(0) <= v219 {
		goto L68
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v243 = int64(9223372036854775807)
	if v219 < int64(0) {
		v249 = v243
		goto L67
	} else {
		goto L74
	}
L72:
	;
	v240 = int64(-9223372036854775807 - 1)
	if v219 != v240 {
		v249 = v240
		goto L67
	} else {
		goto L73
	}
L73:
	;
	v288 = v240
	goto L1
L74:
	;
	if v223 != 0 {
		v249 = v243
		goto L67
	} else {
		goto L75
	}
L75:
	;
	goto L66
L76:
	;
	v249 = int64(-9223372036854775807 - 1)
	goto L67
L77:
	;
	v255 = int64(0) - v219
	goto L79
L78:
	;
	v255 = v219
	goto L79
L79:
	;
	v288 = v255
	goto L1
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v257
	goto L82
L81:
	;
	goto L82
L82:
	;
	if v258 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v277 = int32(18)
	goto L85
L84:
	;
	v277 = int32(25)
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v277
	v288 = v9
	goto L1
}
func F_my_strnxfrmlen_any_uca(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v6 = int32(1)
	v8 = base.I32_div_u_s(l1+v4-v6, v4)
	return v3 * v8 << (uint(v6) % 32)
}
func F_my_strtoll10(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v192 int32
	_ = v192
	var v203 int32
	_ = v203
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v325 int64
	_ = v325
	var v328 int64
	_ = v328
	var v334 int64
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v369 int32
	_ = v369
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v412 int64
	_ = v412
	var v421 int64
	_ = v421
	var v427 int64
	_ = v427
	var v441 int64
	_ = v441
	var v450 int64
	_ = v450
	var v463 int64
	_ = v463
	var v466 int32
	_ = v466
	v16 = m.G0
	v18 = v16 - int32(16)
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = l0
	return int64(0)
L2:
	;
	if v120&int32(255) == int32(45) {
		goto L21
	} else {
		goto L22
	}
L3:
	;
	v113 = v18 + int32(12)
	v115 = v35
	v117 = v37
	v120 = v40
	v127 = v35 + int32(65535)
	goto L2
L4:
	;
	v22 = v18 + int32(12)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v23 == int32(0) {
		v466 = v22
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v60) <= base.Ui32(l0) {
		v94 = l0
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v35 = l0
	v37 = l0 + int32(65535)
	v40 = v23
	goto L8
L8:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(1)+v40&int32(255))), 0, 1))))
	if v50&int32(8) == int32(0) {
		goto L3
	} else {
		goto L10
	}
L9:
	;
	v466 = v22
	goto L1
L10:
	;
	v55 = int32(1)
	v58 = v35 + v55
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v59 != 0 {
		v35 = v58
		v37 = v37 + v55
		v40 = v59
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	if v94 == v60 {
		v466 = l1
		goto L1
	} else {
		goto L18
	}
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v69 = l0
	goto L14
L14:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(1)+v81)), 0, 1))))
	if v83&int32(8) == int32(0) {
		v94 = v69
		goto L12
	} else {
		goto L16
	}
L15:
	;
	v94 = v60
	goto L12
L16:
	;
	v89 = v69 + int32(1)
	if v89 != v60 {
		v69 = v89
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v113 = l1
	v115 = v94
	v117 = v60
	v120 = v107
	v127 = v60
	goto L2
L19:
	;
	if v161&int32(255) == int32(48) {
		goto L34
	} else {
		goto L35
	}
L20:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v160 = v154
	v161 = v159
	v162 = v156
	v163 = v158
	v164 = v157
	goto L19
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(-1)
	v135 = v115 + int32(1)
	if v135 == v127 {
		v466 = v113
		goto L1
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	if v142 != int32(43) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v154 = v135
	v156 = int32(368547758)
	v157 = int32(8)
	v158 = int32(92233720)
	goto L20
L25:
	;
	v160 = v115
	v161 = v142
	v162 = int32(737095516)
	v163 = int32(184467440)
	v164 = int32(15)
	goto L19
L26:
	;
	goto L27
L27:
	;
	v149 = v115 + int32(1)
	if v149 == v127 {
		v466 = v113
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v154 = v149
	v156 = int32(737095516)
	v157 = int32(15)
	v158 = int32(184467440)
	goto L20
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(34)
	if v120&int32(255) == int32(45) {
		goto L95
	} else {
		goto L96
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v345
	v441 = base.I64_extend_i32_u(v308)*int64(10) + base.I64_extend_i32_u(v265)*int64(10000000000) + base.I64_extend_i32_u(v338)&int64(255)
	if v120&int32(255) == int32(45) {
		goto L91
	} else {
		goto L92
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v311
	v421 = base.I64_extend_i32_u(v308) + base.I64_extend_i32_u(v265)*int64(1000000000)
	if v120&int32(255) == int32(45) {
		goto L88
	} else {
		goto L89
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v393
	if v120&int32(255) == int32(45) {
		goto L85
	} else {
		goto L86
	}
L33:
	;
	if base.Ui32(v127) < base.Ui32(v214) {
		goto L45
	} else {
		goto L46
	}
L34:
	;
	v169 = int32(0)
	if v160+int32(1) == v127 {
		v392 = v169
		v393 = v117
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v203 = v161 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v203&int32(255)) {
		v466 = v113
		goto L1
	} else {
		goto L44
	}
L37:
	;
	v175 = v160 + int32(10)
	goto L38
L38:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(9))), 0, 1))))
	if v192 == int32(48) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v214 = v175
	v218 = v169
	v229 = v175 - int32(9)
	goto L33
L40:
	;
	if v175-int32(8) != v127 {
		v175 = v175 + int32(1)
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	v392 = v169
	v393 = v117
	goto L32
L44:
	;
	v214 = v160 + int32(9)
	v218 = v203 & int32(255)
	v229 = v160 + int32(1)
	goto L33
L45:
	;
	v231 = v127
	goto L47
L46:
	;
	v231 = v214
	goto L47
L47:
	;
	if v229 != v231 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v237 = v218
	v238 = v229
	goto L51
L49:
	;
	v265 = v218
	v266 = v229
	goto L50
L50:
	;
	if v266 == v127 {
		v392 = v265
		v393 = v266
		goto L32
	} else {
		goto L55
	}
L51:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	v252 = (v248 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v252) {
		v392 = v237
		v393 = v238
		goto L32
	} else {
		goto L53
	}
L52:
	;
	v265 = v257
	v266 = v259
	goto L50
L53:
	;
	v257 = v237*int32(10) + v252
	v259 = v238 + int32(1)
	if v259 != v231 {
		v237 = v257
		v238 = v259
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v278 = v266 + int32(9)
	if base.Ui32(v127) < base.Ui32(v278) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v280 = v127
	goto L58
L57:
	;
	v280 = v278
	goto L58
L58:
	;
	v281 = int32(0)
	v286 = v281
	v290 = v281
	goto L61
L59:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
	v338 = v336 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v338&int32(255)) {
		goto L31
	} else {
		goto L70
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v316
	v325 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v316-v266)<<(uint(int32(2))%32))), 8963936, 4))))
	v328 = base.I64_extend_i32_u(v318) + v325*base.I64_extend_i32_u(v265)
	if v120&int32(255) == int32(45) {
		goto L67
	} else {
		goto L68
	}
L61:
	;
	v298 = v286 + v266
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	v303 = (v299 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v303) {
		v316 = v298
		v318 = v290
		goto L60
	} else {
		goto L63
	}
L62:
	;
	if v127 != v280 {
		goto L59
	} else {
		goto L65
	}
L63:
	;
	v308 = v290*int32(10) + v303
	v310 = v286 + int32(1)
	v311 = v266 + v310
	if v311 != v280 {
		v286 = v310
		v290 = v308
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	if v310 == int32(9) {
		goto L31
	} else {
		goto L66
	}
L66:
	;
	v316 = v311
	v318 = v308
	goto L60
L67:
	;
	v334 = int64(0) - v328
	goto L69
L68:
	;
	v334 = v328
	goto L69
L69:
	;
	return v334
L70:
	;
	v343 = v310 + v266
	v345 = v343 + int32(1)
	if v345 == v127 {
		goto L30
	} else {
		goto L71
	}
L71:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	v349 = v347 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v349&int32(255)) {
		goto L30
	} else {
		goto L72
	}
L72:
	;
	v355 = v343 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v355
	if v355 != v127 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v369 = v349 + v338*int32(10)
	if v265 != v163 {
		goto L80
	} else {
		goto L81
	}
L74:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
	if base.Ui32((v358-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L29
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v163) < base.Ui32(v265) {
		goto L29
	} else {
		goto L79
	}
L77:
	;
	if base.Ui32(v265) <= base.Ui32(v163) {
		goto L73
	} else {
		goto L78
	}
L78:
	;
	goto L29
L79:
	;
	goto L73
L80:
	;
	return base.I64_extend_i32_u(v308)*int64(100) + base.I64_extend_i32_u(v265)*int64(100000000000) + base.I64_extend_i32_u(v369)&int64(255)
L81:
	;
	if base.Ui32(v162) < base.Ui32(v308) {
		goto L29
	} else {
		goto L82
	}
L82:
	;
	if v308 != v162 {
		goto L80
	} else {
		goto L83
	}
L83:
	;
	if base.Ui32(v164) < base.Ui32(v369&int32(255)) {
		goto L29
	} else {
		goto L84
	}
L84:
	;
	goto L80
L85:
	;
	v412 = base.I64_extend_i32_s(int32(0) - v392)
	goto L87
L86:
	;
	v412 = base.I64_extend_i32_u(v392)
	goto L87
L87:
	;
	return v412
L88:
	;
	v427 = int64(0) - v421
	goto L90
L89:
	;
	v427 = v421
	goto L90
L90:
	;
	return v427
L91:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v441) {
		goto L29
	} else {
		goto L94
	}
L92:
	;
	v450 = v441
	goto L93
L93:
	;
	return v450
L94:
	;
	v450 = int64(0) - v441
	goto L93
L95:
	;
	v463 = int64(-9223372036854775807 - 1)
	goto L97
L96:
	;
	v463 = int64(-1)
	goto L97
L97:
	;
	return v463
}
func F_my_thread_dbug_id(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v10 int64
	_ = v10
	v2 = m.G1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(368))), 0, 4)))
	if v5 == int32(0) {
		return int64(0)
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 8)))
		return v10
	}
}
func F_my_time_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v76 int64
	_ = v76
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int64
	_ = v163
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 != 0 {
		v11 = v4
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v7 != 0 {
			v11 = v4
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v11 = v8 * int32(24)
		}
	}
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v13 = v12 + v11
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v14 != 0 {
		v15 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v15)
		v19 = l1 + int32(1)
	} else {
		v19 = l1
	}
	if base.Ui32(int32(100)) <= base.Ui32(v13) {
		v22 = base.I64_extend_i32_u(v13)
		v28 = m.G0
		v30 = v28 - int32(80)
		if int64(0) <= v22 {
		} else {
		}
		if v22 != int64(0) {
			v49 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 1))) = uint8(v49)
			v52 = v30 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v22) {
				v55 = v22
				v58 = v52
				for {
					v63 = v58 - int32(1)
					v65 = base.I64_div_u_s(v55, int64(10))
					v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v55+v65*int64(4294967286)))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v70)
					if base.Ui64(int64(21474836479)) < base.Ui64(v55) {
						v55 = v65
						v58 = v63
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v55) < base.Ui64(int64(10)) {
					v107 = v63
				} else {
					v76 = v65
					v79 = v63
					v86 = base.I32_wrap_i64(v76)
					v87 = v79
					for {
						v92 = v87 - int32(1)
						v94 = base.I32_div_u_s(v86, int32(10))
						v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v94*int32(246)+v86)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v100)
						if base.Ui32(int32(9)) < base.Ui32(v86) {
							v86 = v94
							v87 = v92
							continue
						} else {
							break
						}
						break
					}
					v107 = v92
				}
			} else {
				v76 = v22
				v79 = v52
				v86 = base.I32_wrap_i64(v76)
				v87 = v79
				for {
					v92 = v87 - int32(1)
					v94 = base.I32_div_u_s(v86, int32(10))
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v94*int32(246)+v86)&int32(255))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v100)
					if base.Ui32(int32(9)) < base.Ui32(v86) {
						v86 = v94
						v87 = v92
						continue
					} else {
						break
					}
					break
				}
				v107 = v92
			}
			v115 = v19 - int32(1)
			v116 = v107
			for {
				v120 = int32(1)
				v121 = v115 + v120
				v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v122)
				if v122 != 0 {
					v115 = v121
					v116 = v116 + v120
					continue
				} else {
					break
				}
				break
			}
			v128 = v121
		} else {
			v43 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v43)
			v128 = v19 + int32(1)
		}
		v139 = v128
	} else {
		v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13<<(uint(int32(1))%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v135)
		v139 = v19 + int32(2)
	}
	v140 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v140)
	if l2 == int32(39) {
		v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v146 != 0 {
			v147 = int32(6)
		} else {
			v147 = int32(0)
		}
		v148 = v147
	} else {
		v148 = l2
	}
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	v150 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 3, 1))) = uint8(v150)
	v152 = int32(1)
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149<<(uint(v152)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1, 2))) = uint16(v154)
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156<<(uint(v152)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 2))) = uint16(v159)
	if v148 != 0 {
		v161 = int32(46)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 6, 1))) = uint8(v161)
		v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
		v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v148)<<(uint(int32(3))%32))), 18548192, 8)))
		v169 = base.I64_div_s(v163, v168)
		v170 = base.I32_wrap_i64(v169)
		v172 = v139 + int32(7)
		switch v148 - int32(1) {
		case 0:
			v176 = base.I32_rem_u_s(v170, int32(10))
			v178 = v176 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v178)
			v289 = v139 + int32(8)
		case 1:
			v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170&int32(255)<<(uint(int32(1))%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))) = uint16(v186)
			v289 = v139 + int32(9)
		case 2:
			v190 = int32(100)
			v191 = base.I32_div_u_s(v170, v190)
			v192 = int32(10)
			v193 = base.I32_rem_u_s(v191, v192)
			v195 = v193 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v195)
			v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v170-v191*v190)<<(uint(int32(1))%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 1, 2))) = uint16(v202)
			v289 = v139 + v192
		case 3:
			v206 = int32(65535)
			v208 = int32(100)
			v209 = base.I32_div_u_s(v170&v206, v208)
			v212 = int32(1)
			v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209&int32(255)<<(uint(v212)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))) = uint16(v214)
			v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v170-v209*v208)&v206<<(uint(v212)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 2))) = uint16(v223)
			v289 = v139 + int32(11)
		case 4:
			v227 = int32(10000)
			v228 = base.I32_div_u_s(v170, v227)
			v230 = base.I32_rem_u_s(v228, int32(10))
			v232 = v230 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v232)
			v235 = base.I32_rem_u_s(v170, v227)
			v236 = int32(100)
			v237 = base.I32_div_u_s(v235, v236)
			v238 = int32(1)
			v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237<<(uint(v238)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 1, 2))) = uint16(v240)
			v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v235-v237*v236)&int32(65535)<<(uint(v238)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 3, 2))) = uint16(v249)
			v289 = v139 + int32(12)
		case 5:
			v253 = int32(10000)
			v254 = base.I32_div_u_s(v170, v253)
			v257 = int32(1)
			v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254&int32(255)<<(uint(v257)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))) = uint16(v259)
			v263 = v170 - v254*v253
			v264 = int32(65535)
			v266 = int32(100)
			v267 = base.I32_div_u_s(v263&v264, v266)
			v270 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267<<(uint(v257)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 2))) = uint16(v270)
			v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v263-v267*v266)&v264<<(uint(v257)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 2))) = uint16(v279)
			v284 = v139 + int32(13)
			v289 = v284
		default:
			v284 = v172
			v289 = v284
		}
		v292 = v289
	} else {
		v292 = v139 + int32(6)
	}
	v293 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v293)
	return v292 - l1
}

package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL21bkah_skip_index_tuplePvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 368, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3580, 4)))
	v9 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3580, 4))) = v8 + v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v13 - v9 {
	case 0:
		goto L4
	case 1:
		goto L3
	default:
		v19 = int32(0)
		goto L1
	case 3:
		goto L2
	}
L1:
	;
	v20 = v12 + v19
	v24 = v20
	goto L5
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = v18
	goto L1
L3:
	;
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v19 = v17
	goto L1
L4:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v19 = v16
	goto L1
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v27 - int32(1) {
	case 0:
		goto L10
	case 1:
		goto L9
	default:
		v33 = int32(0)
		goto L7
	case 3:
		goto L8
	}
L6:
	;
	if v48 != 0 {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v35 = v34 + v33
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4)))
	m.T0[v39].(func(*base.Module, int32, int32))(m, l0, v35+v36)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v33 = v32
	goto L7
L9:
	;
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	v33 = v31
	goto L7
L10:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v33 = v30
	goto L7
L11:
	;
	return int32(0)
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 652, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 172, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v45)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if base.B2i32(v48 == int32(0))&base.B2i32(v20 != v35) != 0 {
		v24 = v35
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L6
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3584, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3584, 4))) = v54 + int32(1)
	goto L17
L16:
	;
	goto L17
L17:
	;
	return v48 ^ int32(1)
}
func F__ZL21buf_buddy_add_to_freeP16buf_buddy_free_tm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 4))) = int32(-251658241)
	v8 = l1 << (uint(int32(4)) % 32)
	v10 = v8 + int32(18739840)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 888, 4)))
	v12 = l0 + v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 880, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v15
	v18 = v8 + int32(18740716)
	if v15 != 0 {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v19)), 0, 4))) = l0
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = l0
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v23 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = l0
	} else {
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v27 + int32(1)
	return
}
func F__ZL21check_range_constantsP3THDP14partition_info(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int64
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int64
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v180 int64
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int64
	_ = v197
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v216 int64
	_ = v216
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v243 int32
	_ = v243
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	v3 = int32(0)
	v18 = int32(1)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 1))))
	if v19 == v18 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v269 = int32(0)
	F_my_error(m, int32(1493), v269, v269)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L6
	} else {
		goto L62
	}
L2:
	;
	return v243
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v25 = v23 * int32(20)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	v27 = v25 * v26
	v28 = F_alloc_root(m, v22, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v159 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 10, 1))))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	v164 = F_alloc_root(m, v160, v161<<(uint(int32(3))%32))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L6
	} else {
		goto L39
	}
L6:
	;
	return int32(0)
L7:
	;
	if v28 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = int32(0)
	return int32(1)
L9:
	;
	goto L10
L10:
	;
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	base.MemoryFill(m, v28, int32(0), v27)
	goto L13
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = v28
	v50 = int32(1)
	v52 = v28
	v57 = v3
	v58 = v3
	v60 = l1 + int32(16)
	goto L14
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	v68 = F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj(m, l1, l0, v66, v57)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L6
	} else {
		goto L16
	}
L15:
	;
	v243 = v68
	goto L2
L16:
	;
	if v68 != 0 {
		v243 = v68
		goto L2
	} else {
		goto L17
	}
L17:
	;
	if v25 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	base.MemoryCopy(m, v52, v67, v25)
	goto L20
L19:
	;
	goto L20
L20:
	;
	if v50&int32(1) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v155 = v57 + int32(1)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v155) < base.Ui32(v156) {
		v50 = int32(0)
		v52 = v52 + v23*int32(20)
		v57 = v155
		v58 = v67
		v60 = v63
		goto L14
	} else {
		goto L38
	}
L22:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 88, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v75 == int32(0) {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v82 = v67
	v83 = v58
	v84 = v75
	v85 = v74 + int32(4)
	goto L24
L24:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(16))), 0, 1))))
	if v99 != 0 {
		goto L1
	} else {
		goto L26
	}
L25:
	;
	goto L1
L26:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(16))), 0, 1))))
	if v102 != 0 {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	v103 = int32(17)
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v103)), 0, 1))))
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v103)), 0, 1))))
	if v108 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v128 = int32(20)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v132 != 0 {
		v82 = v82 + v128
		v83 = v83 + v128
		v84 = v132
		v85 = v85 + int32(4)
		goto L24
	} else {
		goto L37
	}
L29:
	;
	if v105&int32(1) != 0 {
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if v105&int32(1) == int32(0) {
		goto L21
	} else {
		goto L36
	}
L32:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 268, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32, int32, int32) int32)(m, v84, v113, v114)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L33
	}
L33:
	;
	if v117 == int32(0) {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	if int32(0) <= v117 {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	goto L21
L36:
	;
	goto L28
L37:
	;
	goto L25
L38:
	;
	goto L15
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = v164
	if v164 == int32(0) {
		v243 = v18
		goto L2
	} else {
		goto L40
	}
L40:
	;
	v170 = v159 << (uint(int64(63)) % 64)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if v173 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8))) = v180
	v182 = int32(0)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v183) < base.Ui32(int32(2)) {
		v243 = v182
		goto L2
	} else {
		goto L46
	}
L42:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 377, 1))))
	if v177 != 0 {
		v180 = int64(9223372036854775807)
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 48, 8)))
	v180 = v178 ^ v170
	goto L41
L45:
	;
	goto L44
L46:
	;
	v190 = int32(8)
	v191 = int32(1)
	v192 = v171
	v193 = v183
	v197 = v180
	goto L47
L47:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
	v209 = base.B2i32(v191 != v193-int32(1))
	if v209 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v243 = v182
	goto L2
L49:
	;
	if v216 < v197 {
		goto L1
	} else {
		goto L54
	}
L50:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 377, 1))))
	if v213 != 0 {
		v216 = int64(9223372036854775807)
		goto L49
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 48, 8)))
	v216 = v214 ^ v170
	goto L49
L53:
	;
	goto L52
L54:
	;
	if v216 == v197 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	if v191 != v193-int32(1) {
		goto L1
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v190)), 0, 8))) = v216
	v230 = v191 + int32(1)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v230) < base.Ui32(v231) {
		v190 = v190 + int32(8)
		v191 = v230
		v192 = v205
		v193 = v231
		v197 = v216
		goto L47
	} else {
		goto L61
	}
L58:
	;
	if v197 != int64(9223372036854775807) {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 377, 1))))
	if v221 != int32(1) {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	goto L57
L61:
	;
	goto L48
L62:
	;
	return int32(1)
}
func F__ZL21dict_foreign_eval_sqlP11pars_info_tPKcS2_S2_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616824, 0, 4)))
	v14 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, l0, l1, l4)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			if v14 == int32(17) {
				v21 = F___pthread_mutex_lock(m, int32(27616828))
				mBase = m.M
				F_rewind(m, v13)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					F__Z18ut_print_timestampP8_IO_FILE(m, v13)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v29 = F_fwrite(m, int32(8922271), int32(52), int32(1), v13)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v13, l4, l2)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								v36 = F_fwrite(m, int32(8921733), int32(35), int32(1), v13)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v13, l4, l3)
									mBase = m.M
									v39 = m.ExcPending
									if v39 != 0 {
										return int32(0)
									} else {
										v43 = F_fwrite(m, int32(8946733), int32(449), int32(1), v13)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return int32(0)
										} else {
											v68 = F___pthread_mutex_unlock(m, int32(27616828))
											mBase = m.M
											m.G0 = v10 + int32(16)
											return v14
										}
									}
								}
							}
						}
					}
				}
			} else {
				v45 = F__Z9ut_strerr7dberr_t(m, v14)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v45
					F__Z15sql_print_errorPKcz(m, int32(8516716), v10)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						v52 = F___pthread_mutex_lock(m, int32(27616828))
						mBase = m.M
						F__Z18ut_print_timestampP8_IO_FILE(m, v13)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							v58 = F_fwrite(m, int32(8922209), int32(61), int32(1), v13)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v13, l4, l2)
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									v65 = F_fwrite(m, int32(8947645), int32(64), int32(1), v13)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										v68 = F___pthread_mutex_unlock(m, int32(27616828))
										mBase = m.M
										m.G0 = v10 + int32(16)
										return v14
									}
								}
							}
						}
					}
				}
			}
		} else {
			m.G0 = v10 + int32(16)
			return v14
		}
	}
}
func F__ZL21dict_load_virtual_lowP12dict_table_tbPP10dict_col_tPyPmS5_PKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v50 int64
	_ = v50
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v79 int64
	_ = v79
	var v82 int64
	_ = v82
	var v84 int64
	_ = v84
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v200 int64
	_ = v200
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v245 int32
	_ = v245
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(4))), 0, 2))))
	if v18&int32(65031) != int32(2560) {
		v245 = int32(8661682)
		m.G0 = v14 + int32(16)
		return v245
	} else {
		v27 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(0), v14+int32(12))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = int32(8762309)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			if v32 != int32(8) {
				v245 = v31
				m.G0 = v14 + int32(16)
				return v245
			} else {
				v35 = l6 + v27
				if l3 != 0 {
					v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
					v37 = int64(56)
					v39 = int64(65280)
					v41 = int64(40)
					v44 = int64(16711680)
					v46 = int64(24)
					v48 = int64(4278190080)
					v50 = int64(8)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v36<<(uint(v37)%64) | v36&v39<<(uint(v41)%64) | (v36&v44<<(uint(v46)%64) | v36&v48<<(uint(v50)%64)) | (int64(base.Ui64(v36)>>(uint(v50)%64))&v48 | int64(base.Ui64(v36)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v36)>>(uint(v41)%64))&v39 | int64(base.Ui64(v36)>>(uint(v37)%64))))
					v116 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(1), v14+int32(12))
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						return int32(0)
					} else {
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						if v118 != int32(4) {
							v245 = v31
							m.G0 = v14 + int32(16)
							return v245
						} else {
							if l4 != 0 {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+l6)), 0, 4)))
								v128 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(base.Ui32((v122^base.I32_rotr(v122, int32(16)))&int32(-16711936))>>(uint(v128)%32)) ^ base.I32_rotr(v122, v128)
							} else {
							}
							v138 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(2), v14+int32(12))
							mBase = m.M
							v139 = m.ExcPending
							if v139 != 0 {
								return int32(0)
							} else {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
								if v140 != int32(4) {
									v245 = v31
									m.G0 = v14 + int32(16)
									return v245
								} else {
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+l6)), 0, 4)))
									v150 = int32(8)
									v154 = int32(base.Ui32((v144^base.I32_rotr(v144, int32(16)))&int32(-16711936))>>(uint(v150)%32)) ^ base.I32_rotr(v144, v150)
									if l5 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v154
									} else {
									}
									v159 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(3), v14+int32(12))
									mBase = m.M
									v160 = m.ExcPending
									if v160 != 0 {
										return int32(0)
									} else {
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
										switch v161 + int32(1) {
										case 0, 7:
											v167 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(4), v14+int32(12))
											mBase = m.M
											v168 = m.ExcPending
											if v168 != 0 {
												return int32(0)
											} else {
												v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
												switch v169 + int32(1) {
												case 0, 8:
													if l2 == int32(0) {
														v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
														v225 = v223 & int32(32)
														if int32(base.Ui32(v225)>>(uint(int32(5))%32)) != 0 {
															v228 = int32(8762348)
														} else {
															v228 = int32(0)
														}
														if l2 == int32(0) {
															v245 = v228
														} else {
															if v225 != 0 {
																v245 = v228
															} else {
																v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																v245 = int32(0)
															}
														}
														m.G0 = v14 + int32(16)
														return v245
													} else {
														if l1 != 0 {
															v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
															v225 = v223 & int32(32)
															if int32(base.Ui32(v225)>>(uint(int32(5))%32)) != 0 {
																v228 = int32(8762348)
															} else {
																v228 = int32(0)
															}
															if l2 == int32(0) {
																v245 = v228
															} else {
																if v225 != 0 {
																	v245 = v228
																} else {
																	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																	v245 = int32(0)
																}
															}
															m.G0 = v14 + int32(16)
															return v245
														} else {
															v174 = v159 + l6
															v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 2))))
															v176 = int32(8)
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(2))), 0, 4)))
															v200 = base.I64_extend_i32_u(v175<<(uint(v176)%32)|int32(base.Ui32(v175)>>(uint(v176)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v188^base.I32_rotr(v188, int32(16)))&int32(-16711936))>>(uint(v176)%32))^base.I32_rotr(v188, v176))
															if v200 == int64(0) {
																v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
																v225 = v223 & int32(32)
																if int32(base.Ui32(v225)>>(uint(int32(5))%32)) != 0 {
																	v228 = int32(8762348)
																} else {
																	v228 = int32(0)
																}
																if l2 == int32(0) {
																	v245 = v228
																} else {
																	if v225 != 0 {
																		v245 = v228
																	} else {
																		v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																		v245 = int32(0)
																	}
																}
																m.G0 = v14 + int32(16)
																return v245
															} else {
																v204 = int32(0)
																v206 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18670784), v204, v200, v204)
																mBase = m.M
																v207 = m.ExcPending
																if v207 != 0 {
																	return int32(0)
																} else {
																	if v206 == int32(0) {
																		v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
																		v225 = v223 & int32(32)
																		if int32(base.Ui32(v225)>>(uint(int32(5))%32)) != 0 {
																			v228 = int32(8762348)
																		} else {
																			v228 = int32(0)
																		}
																		if l2 == int32(0) {
																			v245 = v228
																		} else {
																			if v225 != 0 {
																				v245 = v228
																			} else {
																				v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																				v245 = int32(0)
																			}
																		}
																	} else {
																		v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
																		if v212&int32(32) != 0 {
																			v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																			v245 = int32(0)
																		} else {
																			v245 = int32(8662729)
																		}
																	}
																	m.G0 = v14 + int32(16)
																	return v245
																}
															}
														}
													}
												default:
													v245 = v31
													m.G0 = v14 + int32(16)
													return v245
												}
											}
										default:
											v245 = v31
											m.G0 = v14 + int32(16)
											return v245
										}
									}
								}
							}
						}
					}
				} else {
					v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
					v75 = int64(56)
					v77 = int64(65280)
					v79 = int64(40)
					v82 = int64(16711680)
					v84 = int64(24)
					v86 = int64(4278190080)
					v88 = int64(8)
					if v73 == v74<<(uint(v75)%64)|v74&v77<<(uint(v79)%64)|(v74&v82<<(uint(v84)%64)|v74&v86<<(uint(v88)%64))|(int64(base.Ui64(v74)>>(uint(v88)%64))&v86|int64(base.Ui64(v74)>>(uint(v84)%64))&v82|(int64(base.Ui64(v74)>>(uint(v79)%64))&v77|int64(base.Ui64(v74)>>(uint(v75)%64)))) {
						v116 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(1), v14+int32(12))
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							if v118 != int32(4) {
								v245 = v31
								m.G0 = v14 + int32(16)
								return v245
							} else {
								if l4 != 0 {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+l6)), 0, 4)))
									v128 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(base.Ui32((v122^base.I32_rotr(v122, int32(16)))&int32(-16711936))>>(uint(v128)%32)) ^ base.I32_rotr(v122, v128)
								} else {
								}
								v138 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(2), v14+int32(12))
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
									return int32(0)
								} else {
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v140 != int32(4) {
										v245 = v31
										m.G0 = v14 + int32(16)
										return v245
									} else {
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+l6)), 0, 4)))
										v150 = int32(8)
										v154 = int32(base.Ui32((v144^base.I32_rotr(v144, int32(16)))&int32(-16711936))>>(uint(v150)%32)) ^ base.I32_rotr(v144, v150)
										if l5 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v154
										} else {
										}
										v159 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(3), v14+int32(12))
										mBase = m.M
										v160 = m.ExcPending
										if v160 != 0 {
											return int32(0)
										} else {
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
											switch v161 + int32(1) {
											case 0, 7:
												v167 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(4), v14+int32(12))
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
													switch v169 + int32(1) {
													case 0, 8:
														if l2 == int32(0) {
															v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
															v225 = v223 & int32(32)
															if int32(base.Ui32(v225)>>(uint(int32(5))%32)) != 0 {
																v228 = int32(8762348)
															} else {
																v228 = int32(0)
															}
															if l2 == int32(0) {
																v245 = v228
															} else {
																if v225 != 0 {
																	v245 = v228
																} else {
																	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																	v245 = int32(0)
																}
															}
															m.G0 = v14 + int32(16)
															return v245
														} else {
															if l1 != 0 {
																v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
																v225 = v223 & int32(32)
																if int32(base.Ui32(v225)>>(uint(int32(5))%32)) != 0 {
																	v228 = int32(8762348)
																} else {
																	v228 = int32(0)
																}
																if l2 == int32(0) {
																	v245 = v228
																} else {
																	if v225 != 0 {
																		v245 = v228
																	} else {
																		v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																		v245 = int32(0)
																	}
																}
																m.G0 = v14 + int32(16)
																return v245
															} else {
																v174 = v159 + l6
																v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 2))))
																v176 = int32(8)
																v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(2))), 0, 4)))
																v200 = base.I64_extend_i32_u(v175<<(uint(v176)%32)|int32(base.Ui32(v175)>>(uint(v176)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v188^base.I32_rotr(v188, int32(16)))&int32(-16711936))>>(uint(v176)%32))^base.I32_rotr(v188, v176))
																if v200 == int64(0) {
																	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
																	v225 = v223 & int32(32)
																	if int32(base.Ui32(v225)>>(uint(int32(5))%32)) != 0 {
																		v228 = int32(8762348)
																	} else {
																		v228 = int32(0)
																	}
																	if l2 == int32(0) {
																		v245 = v228
																	} else {
																		if v225 != 0 {
																			v245 = v228
																		} else {
																			v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																			v245 = int32(0)
																		}
																	}
																	m.G0 = v14 + int32(16)
																	return v245
																} else {
																	v204 = int32(0)
																	v206 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18670784), v204, v200, v204)
																	mBase = m.M
																	v207 = m.ExcPending
																	if v207 != 0 {
																		return int32(0)
																	} else {
																		if v206 == int32(0) {
																			v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
																			v225 = v223 & int32(32)
																			if int32(base.Ui32(v225)>>(uint(int32(5))%32)) != 0 {
																				v228 = int32(8762348)
																			} else {
																				v228 = int32(0)
																			}
																			if l2 == int32(0) {
																				v245 = v228
																			} else {
																				if v225 != 0 {
																					v245 = v228
																				} else {
																					v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																					v245 = int32(0)
																				}
																			}
																		} else {
																			v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(6))), 0, 1))))
																			if v212&int32(32) != 0 {
																				v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v235 + v154*int32(20)
																				v245 = int32(0)
																			} else {
																				v245 = int32(8662729)
																			}
																		}
																		m.G0 = v14 + int32(16)
																		return v245
																	}
																}
															}
														}
													default:
														v245 = v31
														m.G0 = v14 + int32(16)
														return v245
													}
												}
											default:
												v245 = v31
												m.G0 = v14 + int32(16)
												return v245
											}
										}
									}
								}
							}
						}
					} else {
						v245 = int32(8662729)
						m.G0 = v14 + int32(16)
						return v245
					}
				}
			}
		}
	}
}
func F__ZL21my_xpath_parse_OrExprP11my_xpath_st(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v97 int32
	_ = v97
	v2 = int32(0)
	v10 = m.G0
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	goto L2
L1:
	;
	return v97
L2:
	;
	v16 = F__Z19check_stack_overrunP3THDlPh(m, v14, int32(16000))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v16 != 0 {
		v97 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v20 = F__ZL22my_xpath_parse_AndExprP11my_xpath_st(m, l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v20 == int32(0) {
		v97 = v2
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v24 != int32(68) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v97 = int32(1)
	goto L1
L9:
	;
	v28 = l0 + int32(20)
	v30 = l0 + int32(32)
	goto L10
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v42 != 0 {
		goto L8
	} else {
		goto L12
	}
L11:
	;
	goto L8
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v43
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v28, v47, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v52 = F__ZL22my_xpath_parse_AndExprP11my_xpath_st(m, l0)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	if v52 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
	return int32(0)
L16:
	;
	goto L17
L17:
	;
	goto L18
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	v63 = F_alloc_root(m, v61, int32(152))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v63 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v72 = F__ZL12nodeset2boolP11my_xpath_stP4Item(m, l0, v51)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L3
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v63
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v83 == int32(68) {
		goto L10
	} else {
		goto L29
	}
L26:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v75 = F__ZL12nodeset2boolP11my_xpath_stP4Item(m, l0, v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L3
	} else {
		goto L27
	}
L27:
	;
	v77 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v63, v71, v72, v75)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L3
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 128, 4))) = int32(16251328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = int32(16250428)
	goto L25
L29:
	;
	goto L11
}
func F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return
L2:
	;
	v20 = v12
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 304, 4)))
	if v26 != l1 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v20
	goto L1
L5:
	;
	goto L4
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v28
	if v28 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m, l0, v20, l2)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L12
	} else {
		goto L16
	}
L8:
	;
	v32 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 523, 1))) = uint8(v32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 552, 4)))
	if v35 == v32 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__Z18close_thread_tableP3THDPP5TABLE(m, l0, v10+int32(12))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m, l0, v28)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L15
	}
L12:
	;
	return
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 772, 4)))
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, l0+int32(296), v42)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	goto L7
L15:
	;
	goto L7
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v49 != 0 {
		v20 = v49
		goto L3
	} else {
		goto L17
	}
L17:
	;
	goto L1
}
func F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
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
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	v6 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	if v14&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L6
	} else {
		goto L48
	}
L2:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v98 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L3:
	;
	v18 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, v12, l1, int32(0))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if v22 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	return int32(0)
L7:
	;
	v97 = v18
	goto L2
L8:
	;
	v97 = v76 + v22<<(uint(base.B2i32(base.Ui32(int32(127)) < base.Ui32(v76)))%32) + int32(6)
	goto L2
L9:
	;
	v76 = v6
	goto L8
L10:
	;
	goto L11
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v33 = v25 + int32(16)
	v35 = v6
	v36 = v22
	goto L12
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-int32(8))), 0, 4)))
	if v41 != int32(-1) {
		v62 = v41
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v76 = v66
	goto L8
L14:
	;
	v66 = v62 + v35
	v68 = v36 - int32(1)
	if v68 != 0 {
		v33 = v33 + int32(20)
		v35 = v66
		v36 = v68
		goto L12
	} else {
		goto L21
	}
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v46 = v44 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v46) {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v50 = int32(1) << (uint(v46) % 32)
	if v50&int32(10060) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v62 = int32(base.Ui32(v44)>>(uint(int32(8))%32)) & int32(65535)
	goto L14
L18:
	;
	goto L19
L19:
	;
	if v50&int32(22578) == int32(0) {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v62 = int32(0)
	goto L14
L21:
	;
	goto L13
L22:
	;
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v107 = v97 + v102<<(uint(int32(1))%32) + int32(12)
	if v107 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v122 = v98
	goto L24
L24:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(24))), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(36))), 0, 4)))
	v133 = (v97 + int32(7)) & int32(-8)
	v134 = v129 + v133
	if base.Ui32(v126) < base.Ui32(v134) {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	v109 = v107
	goto L27
L26:
	;
	v109 = int32(64)
	goto L27
L27:
	;
	v111 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v109, int32(0))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	if v111 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = v111
	goto L31
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v111
	v122 = v111
	goto L24
L32:
	;
	v156 = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v159 = F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm(m, v155, v157, l1, v156)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L6
	} else {
		goto L38
	}
L33:
	;
	v137 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v122, v97)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L6
	} else {
		goto L36
	}
L34:
	;
	v145 = v123
	v146 = v129
	v147 = v134
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(36))), 0, 4))) = v147
	v155 = v145 + v146
	goto L32
L36:
	;
	if v137 == int32(0) {
		v155 = int32(0)
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(36))), 0, 4)))
	v145 = v137
	v146 = v143
	v147 = v143 + v133
	goto L35
L38:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 168, 4)))
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 64, 2))))
	if v165 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v171 = v156
	goto L41
L40:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 32, 4)))
	v171 = int32(base.Ui32(v166)>>(uint(int32(20))%32)) & int32(1023)
	goto L41
L41:
	;
	v173 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v159, v161, v162, v171, int32(-1), l3)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v173
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 172, 4)))
	if v177 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v178 = F__Z23page_cur_insert_rec_zipP10page_cur_tPKhPtP5mtr_t(m, l0, v159, v173, l4)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L6
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v181 = F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m, l0, v159, v173, l4)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L6
	} else {
		goto L47
	}
L46:
	;
	return v178
L47:
	;
	return v181
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL21page_dir_balance_slotRK11buf_block_tm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(38))), 0, 2))))
	v15 = int32(8)
	v21 = (v14<<(uint(v15)%32) | int32(base.Ui32(v14)>>(uint(v15)%32))) & int32(65535)
	if v21 == l1+int32(1) {
		return
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		v30 = v11 + v26 - l1<<(uint(int32(1))%32)
		v32 = v30 - int32(10)
		v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
		v34 = int32(8)
		v39 = int32(65535)
		v41 = v11 + (v33<<(uint(v34)%32)|int32(base.Ui32(v33)>>(uint(v34)%32)))&v39
		v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(12))), 0, 2))))
		v52 = v11 + (v44<<(uint(v34)%32)|int32(base.Ui32(v44)>>(uint(v34)%32)))&v39
		v53 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 42, 1))))
		if v53 < int32(0) {
			v57 = int32(5)
			v58 = v52 - v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
			v61 = v59 & int32(15)
			if base.Ui32(v61) < base.Ui32(v57) {
				v123 = int32(-5)
				v125 = v61
				v127 = v41 + v123
				v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
				v129 = int32(240)
				v130 = v128 & v129
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v130)
				v132 = v52 + v123
				v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
				v138 = v125 | v133&v129 + int32(3)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v138)
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
				v144 = int32(1)
				v145 = v21 - v144
				v148 = v140 + v142 - v145<<(uint(v144)%32)
				v150 = v148 - int32(10)
				v151 = v32 - v150
				if v151 != 0 {
					base.MemoryCopy(m, v148-int32(8), v150, v151)
				} else {
				}
				v155 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))) = uint16(v155)
				v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				v158 = int32(8)
				v164 = v145<<(uint(v158)%32) | int32(base.Ui32(v145&int32(65280))>>(uint(v158)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 38, 2))) = uint16(v164)
				return
			} else {
				v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(2))), 0, 2))))
				if v66 == int32(0) {
				} else {
					v71 = int32(8)
					v79 = (v26 - int32(1)) & (v41 + (v66<<(uint(v71)%32)|int32(base.Ui32(v66)>>(uint(v71)%32)))&int32(65535))
					if base.Ui32(v79) < base.Ui32(int32(112)) {
					} else {
						v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(40))), 0, 2))))
						v85 = int32(8)
						if base.Ui32((v84<<(uint(v85)%32)|int32(base.Ui32(v84)>>(uint(v85)%32)))&int32(65535)) < base.Ui32(v79) {
						} else {
							v93 = int32(5)
							v94 = v41 - v93
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
							v96 = int32(240)
							v97 = v95 & v96
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))) = uint8(v97)
							v99 = v79 + v11
							v101 = v99 - v93
							v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
							v106 = v102&v96 | int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v106)
							v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
							v113 = v61 - int32(1) | v110&v96
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v113)
							v215 = v99
							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							v222 = v215 - v221
							v223 = int32(8)
							v229 = v222<<(uint(v223)%32) | int32(base.Ui32(v222&int32(65280))>>(uint(v223)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))) = uint16(v229)
						}
					}
				}
				return
			}
		} else {
			v117 = v52 - int32(6)
			v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
			v120 = v118 & int32(15)
			if base.Ui32(int32(4)) < base.Ui32(v120) {
				v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(2))), 0, 2))))
				v169 = int32(8)
				v173 = v168<<(uint(v169)%32) | int32(base.Ui32(v168)>>(uint(v169)%32))
				v175 = v173 & int32(65535)
				if base.Ui32(v175) < base.Ui32(int32(116)) {
				} else {
					v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(40))), 0, 2))))
					v181 = int32(8)
					if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32)))&int32(65535)) < base.Ui32(v175) {
					} else {
						v189 = int32(6)
						v190 = v41 - v189
						v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
						v192 = int32(240)
						v193 = v191 & v192
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v193)
						v197 = v11 + v173&int32(65535)
						v199 = v197 - v189
						v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
						v204 = v200&v192 | int32(4)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v204)
						v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
						v211 = v120 - int32(1) | v208&v192
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v211)
						v215 = v197
						v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						v222 = v215 - v221
						v223 = int32(8)
						v229 = v222<<(uint(v223)%32) | int32(base.Ui32(v222&int32(65280))>>(uint(v223)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))) = uint16(v229)
					}
				}
				return
			} else {
				v123 = int32(-6)
				v125 = v120
				v127 = v41 + v123
				v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
				v129 = int32(240)
				v130 = v128 & v129
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v130)
				v132 = v52 + v123
				v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
				v138 = v125 | v133&v129 + int32(3)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v138)
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
				v144 = int32(1)
				v145 = v21 - v144
				v148 = v140 + v142 - v145<<(uint(v144)%32)
				v150 = v148 - int32(10)
				v151 = v32 - v150
				if v151 != 0 {
					base.MemoryCopy(m, v148-int32(8), v150, v151)
				} else {
				}
				v155 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))) = uint16(v155)
				v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				v158 = int32(8)
				v164 = v145<<(uint(v158)%32) | int32(base.Ui32(v145&int32(65280))>>(uint(v158)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 38, 2))) = uint16(v164)
				return
			}
		}
	}
}
func F__ZL21purge_worker_callbackPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = F__ZL11acquire_thdPPv(m, v6+int32(12))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v12 = F__Z10trx_createv(m)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1464, 4))) = v10
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
			F_thd_set_ha_data(m, v10, v16, v12)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				F_srv_purge_worker_task_low(m)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
					F__ZL11release_thdP5trx_tPv(m, v12, v21)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return
					} else {
						m.G0 = v6 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v91 int32
	_ = v91
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v239 int32
	_ = v239
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v382 int32
	_ = v382
	var v383 int64
	_ = v383
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v503 int32
	_ = v503
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v541 int32
	_ = v541
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v634 int32
	_ = v634
	v8 = int32(0)
	v30 = m.G0
	v31 = int32(32)
	v32 = v30 - v31
	m.G0 = v32
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 25, 1))))
	if v34&v31 == v8 {
		v56 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v58, v58__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v32, int32(8), v58, v58__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4))) = v56
	v62 = int32(4)
	v64 = int32(6)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4)))
	v76 = v32 + int32(24)
	v91 = v8
	goto L6
L2:
	;
	v39 = int32(0)
	v42 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v39, int32(256), v39)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v42 == int32(0) {
		v56 = v8
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v42
	v56 = v42
	goto L1
L6:
	;
	v107 = v91 & int32(65535)
	if base.Ui32(v72&int32(1023)) <= base.Ui32(v107) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L79
L8:
	;
	goto L7
L9:
	;
	v503 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	if v107 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v62+v107<<(uint(int32(1))%32))), 0, 2))))
	v119 = v115 & int32(16383)
	goto L14
L13:
	;
	v119 = int32(0)
	goto L14
L14:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4)))
	v121 = v120 + v107*int32(12)
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v64+v107<<(uint(int32(1))%32))), 0, 2))))
	v128 = v126 & int32(49152)
	if v128 == int32(32768) {
		v137 = int32(-1)
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v138 = l4 + v119
	goto L23
L16:
	;
	if v128 == int32(49152) {
		v137 = int32(-2)
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v137 = v126&int32(16383) - v119
	goto L15
L18:
	;
	v91 = v91 + int32(1)
	goto L6
L19:
	;
	if v351 == int32(0) {
		v503 = v293
		goto L8
	} else {
		goto L78
	}
L20:
	;
	v503 = int32(9)
	goto L8
L21:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 4, 1))))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	v426 = F__Z8cmp_datammbPKhmS0_m(m, v423, v424, int32(0), v401, v399, v138, v137)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L3
	} else {
		goto L76
	}
L22:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
	v399 = v392
	v401 = v391
	goto L21
L23:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	if v140&int32(8192) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v382 = int32(m.ExcTag)
	v383 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v32
	F__ZN11ib_vcol_rowD2Ev(m, v32+int32(8))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L3
	} else {
		goto L75
	}
L26:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	if v143 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v178 = int32(-1)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v183 = int32(base.Ui32(v179)>>(uint(int32(20))%32)) & int32(1023)
	if v183 == int32(0) {
		v239 = v178
		goto L40
	} else {
		goto L41
	}
L29:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 1464, 4)))
	v150 = F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m, v147, l2, v76, l0+int32(252), v32+int32(8))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L25
	} else {
		goto L32
	}
L30:
	;
	v156 = v143
	v157 = v139
	goto L31
L31:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
	v163 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(2), l2, l1, l3, int32(0), v32+int32(4), v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L25
	} else {
		goto L36
	}
L32:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	if v150 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v155 = v153
	goto L35
L34:
	;
	v155 = int32(0)
	goto L35
L35:
	;
	v156 = v155
	v157 = v152
	goto L31
L36:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 1464, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v168 = int32(0)
	v173 = F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m, v163, v157, l2, v76, v168, v168, v167, v156, v168, v168, v168)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L25
	} else {
		goto L37
	}
L37:
	;
	if v173 != 0 {
		goto L22
	} else {
		goto L38
	}
L38:
	;
	F__Z37innobase_report_computed_value_failedP8dtuple_t(m, v163)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L25
	} else {
		goto L39
	}
L39:
	;
	v503 = int32(103)
	goto L8
L40:
	;
	v259 = v239 << (uint(int32(1)) % 32)
	v260 = l3 + v64 + v259
	v261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))))
	if base.Ui32(v261) <= base.Ui32(int32(49151)) {
		goto L51
	} else {
		goto L52
	}
L41:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v194 = v186
	v196 = int32(0)
	goto L42
L42:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(8))), 0, 2))))
	if v219&int32(4095) != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v239 = v178
	goto L40
L44:
	;
	v227 = v196 + int32(1)
	if v183 != v227 {
		v194 = v194 + int32(12)
		v196 = v227
		goto L42
	} else {
		goto L47
	}
L45:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v222 != v139 {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v239 = v196
	goto L40
L47:
	;
	goto L43
L48:
	;
	v293 = int32(9)
	if v137 == int32(-1) {
		v503 = v293
		goto L8
	} else {
		goto L60
	}
L49:
	;
	if v137 == int32(-1) {
		goto L18
	} else {
		goto L59
	}
L50:
	;
	if v286 != int32(-1) {
		goto L48
	} else {
		goto L58
	}
L51:
	;
	if v239 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v239*int32(12))), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 16, 4)))
	v285 = v282
	v286 = v283
	goto L50
L54:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+(l3+v62))), 0, 2))))
	v269 = v265 & int32(16383)
	goto L56
L55:
	;
	v269 = int32(0)
	goto L56
L56:
	;
	if base.I32_extend16_s(v261) < int32(-16384) {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	v285 = l1 + v269
	v286 = v261&int32(16383) - v269
	goto L50
L58:
	;
	goto L49
L59:
	;
	goto L20
L60:
	;
	if v261&int32(49152) == int32(16384) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	v341 = int32(7)
	v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 2))))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v351 = F__ZL27row_sel_sec_rec_is_for_blobmmmmPKhmS0_mmP12dict_table_t(m, v336&int32(255), v334, int32(base.Ui32(v336)>>(uint(int32(24))%32))&v341, int32(base.Ui32(v336)>>(uint(int32(27))%32))&v341, v285, v331, v138, v137, v347&int32(4095), v350)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L25
	} else {
		goto L74
	}
L62:
	;
	if v286 == int32(20) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v305 = v286
	goto L64
L64:
	;
	v306 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 2))))
	v308 = v306 & int32(4095)
	if v308 != 0 {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v331 = int32(20)
	v333 = v139
	v334 = v140
	goto L61
L66:
	;
	goto L67
L67:
	;
	v305 = v286 - int32(20)
	goto L64
L68:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	v312 = int32(7)
	v318 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v140, int32(base.Ui32(v309)>>(uint(int32(24))%32))&v312, int32(base.Ui32(v309)>>(uint(int32(27))%32))&v312, v308, v305, v285)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L25
	} else {
		goto L71
	}
L69:
	;
	v322 = v305
	v324 = v261
	goto L70
L70:
	;
	if v324&int32(49152) != int32(16384) {
		v399 = v322
		v401 = v285
		goto L21
	} else {
		goto L73
	}
L71:
	;
	if base.Ui32(v137) <= base.Ui32(v318) {
		v399 = v318
		v401 = v285
		goto L21
	} else {
		goto L72
	}
L72:
	;
	v321 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))))
	v322 = v318
	v324 = v321
	goto L70
L73:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	v331 = v322
	v333 = v329
	v334 = v330
	goto L61
L74:
	;
	goto L19
L75:
	;
	{
		m.ExcTag = uint32(v382)
		m.ExcVals[0] = uint64(v383)
		m.ExcPending = 1
	}
	goto L3
L76:
	;
	if v426 == int32(0) {
		goto L18
	} else {
		goto L77
	}
L77:
	;
	goto L20
L78:
	;
	goto L18
L79:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
	if v522 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L3
	} else {
		goto L93
	}
L82:
	;
	m.G0 = v32 + int32(32)
	return v503
L83:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	if v525 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m, v32+int32(8))
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L81
	} else {
		goto L87
	}
L85:
	;
	v531 = v522
	goto L86
L86:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 8, 4)))
	if v532 == int32(0) {
		goto L82
	} else {
		goto L88
	}
L87:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
	v531 = v530
	goto L86
L88:
	;
	v541 = v532
	goto L89
L89:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v531, v541)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L81
	} else {
		goto L91
	}
L90:
	;
	goto L82
L91:
	;
	if v564 != 0 {
		v541 = v564
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	v5 = int32(0)
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 2))))
	v18 = v14&int32(1023) + int32(3)
	v24 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v5, v18<<(uint(int32(2))%32)|int32(196608), v5)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		if v24 == int32(0) {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
			v40 = v31
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v24
			v40 = v24
		}
		v42 = v18 << (uint(int32(1)) % 32)
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(36))), 0, 4)))
		v47 = v45 + int32(196608)
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(24))), 0, 4)))
		if base.Ui32(v50) < base.Ui32(v47) {
			v54 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v24, int32(196608))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				if v54 == int32(0) {
					v73 = int32(0)
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(36))), 0, 4)))
					v63 = v54
					v64 = v60 + int32(196608)
					v65 = v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4))) = v64
					v73 = v63 + v65
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v73
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(24))), 0, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(36))), 0, 4)))
				v85 = (v42 + int32(6)) & int32(8184)
				v86 = v81 + v85
				if base.Ui32(v78) < base.Ui32(v86) {
					v89 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v24, v42)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return int32(0)
					} else {
						if v89 == int32(0) {
							v107 = int32(0)
						} else {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(36))), 0, 4)))
							v97 = v95 + v85
							v98 = v89
							v99 = v95
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4))) = v97
							v107 = v98 + v99
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v107
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(24))), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(36))), 0, 4)))
						v116 = v115 + v85
						if base.Ui32(v112) < base.Ui32(v116) {
							v119 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v24, v42)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								return int32(0)
							} else {
								if v119 == int32(0) {
									v137 = int32(0)
								} else {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(36))), 0, 4)))
									v127 = v125 + v85
									v128 = v119
									v129 = v125
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4))) = v127
									v137 = v128 + v129
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v137
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v18)
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v18)
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v145 = l0 + int32(32)
								v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
								v147 = int32(1023)
								v148 = v146 & v147
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v148)
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
								v153 = v151 & v147
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v153)
								return v24
							}
						} else {
							v127 = v116
							v128 = v109
							v129 = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4))) = v127
							v137 = v128 + v129
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v137
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v18)
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v18)
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v145 = l0 + int32(32)
							v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
							v147 = int32(1023)
							v148 = v146 & v147
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v148)
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
							v153 = v151 & v147
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v153)
							return v24
						}
					}
				} else {
					v97 = v86
					v98 = v75
					v99 = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4))) = v97
					v107 = v98 + v99
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v107
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(24))), 0, 4)))
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(36))), 0, 4)))
					v116 = v115 + v85
					if base.Ui32(v112) < base.Ui32(v116) {
						v119 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v24, v42)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							if v119 == int32(0) {
								v137 = int32(0)
							} else {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(36))), 0, 4)))
								v127 = v125 + v85
								v128 = v119
								v129 = v125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4))) = v127
								v137 = v128 + v129
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v137
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v18)
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v18)
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v145 = l0 + int32(32)
							v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
							v147 = int32(1023)
							v148 = v146 & v147
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v148)
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
							v153 = v151 & v147
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v153)
							return v24
						}
					} else {
						v127 = v116
						v128 = v109
						v129 = v115
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4))) = v127
						v137 = v128 + v129
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v137
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v18)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v18)
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v145 = l0 + int32(32)
						v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
						v147 = int32(1023)
						v148 = v146 & v147
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v148)
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
						v153 = v151 & v147
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v153)
						return v24
					}
				}
			}
		} else {
			v63 = v40
			v64 = v47
			v65 = v45
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4))) = v64
			v73 = v63 + v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v73
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(24))), 0, 4)))
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(36))), 0, 4)))
			v85 = (v42 + int32(6)) & int32(8184)
			v86 = v81 + v85
			if base.Ui32(v78) < base.Ui32(v86) {
				v89 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v24, v42)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					return int32(0)
				} else {
					if v89 == int32(0) {
						v107 = int32(0)
					} else {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(36))), 0, 4)))
						v97 = v95 + v85
						v98 = v89
						v99 = v95
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4))) = v97
						v107 = v98 + v99
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v107
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(24))), 0, 4)))
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(36))), 0, 4)))
					v116 = v115 + v85
					if base.Ui32(v112) < base.Ui32(v116) {
						v119 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v24, v42)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							if v119 == int32(0) {
								v137 = int32(0)
							} else {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(36))), 0, 4)))
								v127 = v125 + v85
								v128 = v119
								v129 = v125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4))) = v127
								v137 = v128 + v129
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v137
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v18)
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v18)
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v145 = l0 + int32(32)
							v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
							v147 = int32(1023)
							v148 = v146 & v147
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v148)
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
							v153 = v151 & v147
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v153)
							return v24
						}
					} else {
						v127 = v116
						v128 = v109
						v129 = v115
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4))) = v127
						v137 = v128 + v129
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v137
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v18)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v18)
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v145 = l0 + int32(32)
						v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
						v147 = int32(1023)
						v148 = v146 & v147
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v148)
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
						v153 = v151 & v147
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v153)
						return v24
					}
				}
			} else {
				v97 = v86
				v98 = v75
				v99 = v81
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4))) = v97
				v107 = v98 + v99
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v107
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(24))), 0, 4)))
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(36))), 0, 4)))
				v116 = v115 + v85
				if base.Ui32(v112) < base.Ui32(v116) {
					v119 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v24, v42)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						return int32(0)
					} else {
						if v119 == int32(0) {
							v137 = int32(0)
						} else {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(36))), 0, 4)))
							v127 = v125 + v85
							v128 = v119
							v129 = v125
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4))) = v127
							v137 = v128 + v129
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v137
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v18)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v18)
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v145 = l0 + int32(32)
						v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
						v147 = int32(1023)
						v148 = v146 & v147
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v148)
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
						v153 = v151 & v147
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v153)
						return v24
					}
				} else {
					v127 = v116
					v128 = v109
					v129 = v115
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4))) = v127
					v137 = v128 + v129
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v137
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v18)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v18)
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v145 = l0 + int32(32)
					v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
					v147 = int32(1023)
					v148 = v146 & v147
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v148)
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
					v153 = v151 & v147
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v153)
					return v24
				}
			}
		}
	}
}
func F__ZL21row_sel_fetch_columnsP12dict_index_tPKhPKtP10sym_node_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v182 int32
	_ = v182
	var v202 int32
	_ = v202
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	if l3 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8710552), int32(8704111), int32(605))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L15
	} else {
		goto L55
	}
L2:
	;
	v19 = int32(6)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v33 = l3
	goto L5
L3:
	;
	goto L4
L4:
	;
	m.G0 = v15 + int32(16)
	return
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(base.Ui32(v21^int32(-1))>>(uint(v19)%32))&int32(1)<<(uint(int32(2))%32))), 56, 4)))
	if v43 == int32(-1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 4)))
	if v182 != 0 {
		v33 = v182
		goto L5
	} else {
		goto L54
	}
L8:
	;
	v47 = v43 << (uint(int32(1)) % 32)
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v19+v47)), 0, 2))))
	if v49&int32(49152) == int32(16384) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4))) = v164
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 1))))
	v168 = v166 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 1))) = uint8(v168)
	goto L7
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v116
	v164 = v113
	goto L9
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4))) = v124
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 1))))
	v131 = v129 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 1))) = uint8(v131)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	if v133 != 0 {
		goto L40
	} else {
		goto L41
	}
L12:
	;
	v55 = F__ZL20mem_heap_create_funcmm(m, int32(1))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if base.Ui32(v49) <= base.Ui32(int32(49151)) {
		goto L28
	} else {
		goto L29
	}
L15:
	;
	return
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 192, 4)))
	if v60&int32(16) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v72 = int32(0)
	goto L19
L18:
	;
	v67 = int32(base.Ui32(v60)>>(uint(int32(1))%32)) & int32(7)
	if v67 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v75 = F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m, l1, l2, v72, v43, v15+int32(12), v55)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L15
	} else {
		goto L23
	}
L20:
	;
	v70 = int32(512) << (uint(v67) % 32)
	goto L22
L21:
	;
	v70 = int32(0)
	goto L22
L22:
	;
	v72 = v70
	goto L19
L23:
	;
	if v75 == int32(0) {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v79 != int32(-1) {
		v124 = v79
		v126 = v75
		v127 = v55
		goto L11
	} else {
		goto L25
	}
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759065), int32(8704111), int32(606))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L15
	} else {
		goto L26
	}
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 52, 4)))
	if v117 == int32(0) {
		goto L10
	} else {
		goto L37
	}
L28:
	;
	if v43 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v43*int32(12))), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v113 = v110
	v116 = v112
	goto L27
L31:
	;
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+(l2+int32(4)))), 0, 2))))
	v97 = v93 & int32(16383)
	goto L33
L32:
	;
	v97 = int32(0)
	goto L33
L33:
	;
	if base.I32_extend16_s(v49) < int32(-16384) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v102 = int32(-1)
	goto L36
L35:
	;
	v102 = v49&int32(16383) - v97
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v102
	v113 = v102
	v116 = l1 + v97
	goto L27
L37:
	;
	v121 = int32(-1)
	if v113 == v121 {
		v164 = v121
		goto L9
	} else {
		goto L38
	}
L38:
	;
	v124 = v113
	v126 = v116
	v127 = int32(0)
	goto L11
L39:
	;
	if v124 != 0 {
		goto L45
	} else {
		goto L46
	}
L40:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(32))), 0, 4)))
	if base.Ui32(v124) <= base.Ui32(v136) {
		v140 = v133
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v138 = F__Z23eval_node_alloc_val_bufPvm(m, v33, v124)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L15
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v140 = v138
	goto L39
L45:
	;
	base.MemoryCopy(m, v140, v126, v124)
	goto L47
L46:
	;
	goto L47
L47:
	;
	if v127 == int32(0) {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	if v144 == int32(0) {
		goto L7
	} else {
		goto L49
	}
L49:
	;
	v151 = v144
	goto L50
L50:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v127, v151)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L15
	} else {
		goto L52
	}
L51:
	;
	goto L7
L52:
	;
	if v159 != 0 {
		v151 = v159
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	goto L6
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL21rr_unpack_from_bufferILb0ELb1EEiP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v96 int64
	_ = v96
	var v109 int32
	_ = v109
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 8)))
	if v10 != v12 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 208, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v109 = int32(-1)
	goto L3
L3:
	;
	return v109
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+base.I32_wrap_i64(v10)<<(uint(int32(2))%32))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v25 = v21 + v22 + int32(4)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v31 = v28
	goto L7
L5:
	;
	v96 = v10
	goto L6
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v96 + int64(1)
	v109 = int32(0)
	goto L3
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(16))), 0, 1))))
	if v40 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v96 = v87
	goto L6
L9:
	;
	v78 = int32(20)
	v79 = v31 + v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 208, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	if v79 != v81+v82*v78 {
		v31 = v79
		goto L7
	} else {
		goto L19
	}
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	if v58 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(8))), 0, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v45)), 0, 1))))
	if v47&v40 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	if v51 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 102, 1))))
	v56 = v54 | v55
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v56)
	goto L9
L14:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 102, 1))))
	v63 = v59 & (v60 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v63)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 412, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v37, v65, v25+v68, v25+v26, int32(0))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	goto L9
L19:
	;
	goto L8
}
func F__ZL21rr_unpack_from_bufferILb1ELb1EEiP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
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
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int64
	_ = v88
	var v98 int64
	_ = v98
	var v112 int32
	_ = v112
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 8)))
	if v11 != v13 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v112 = int32(-1)
	goto L3
L3:
	;
	return v112
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+base.I32_wrap_i64(v11)<<(uint(int32(2))%32))), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = v22 + v23 + int32(4)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v34 = v29
	v39 = v26 + v30
	goto L7
L5:
	;
	v98 = v11
	goto L6
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v98 + int64(1)
	v112 = int32(0)
	goto L3
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(16))), 0, 1))))
	if v44 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v98 = v88
	goto L6
L9:
	;
	v79 = int32(20)
	v80 = v34 + v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	if v80 != v82+v83*v79 {
		v34 = v80
		v39 = v78
		goto L7
	} else {
		goto L19
	}
L10:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v62 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(8))), 0, 4)))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v49)), 0, 1))))
	if v51&v44 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v55 == int32(0) {
		v78 = v39
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 102, 1))))
	v60 = v58 | v59
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v60)
	v78 = v39
	goto L9
L14:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 102, 1))))
	v67 = v63 & (v64 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v67)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 412, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v41, v69, v39, v26+v27, int32(0))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	v78 = v73
	goto L9
L19:
	;
	goto L8
}
func F__ZL21show_default_keycacheP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2 + int32(80)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539812, 0, 4)))
	F_get_key_cache_statistics(m, v12, int32(0), l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = int32(8688764)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4))) = int32(8675751)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4))) = l2 + int32(32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4))) = int32(8675893)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4))) = l2 + int32(24)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 124, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4))) = int32(8571316)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4))) = l2 + int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4))) = int32(8461244)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 4))) = l2 + int32(40)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = int32(8501500)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4))) = l2 + int32(48)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 152, 4))) = int32(8461199)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4))) = l2 + int32(56)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 8))) = int64(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 164, 4))) = int32(8485392)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 156, 4))) = l2 - int32(-64)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = l2 + int32(72)
		return int32(0)
	}
}
func F__ZL21update_last_insert_idP3THDP7set_var(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v9 == int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v13
		F_my_error(m, int32(1230), int32(0), v7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v9 == int32(0))
		}
	} else {
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9992, 8))) = v21
		m.G0 = v7 + int32(16)
		return base.B2i32(v9 == int32(0))
	}
}
func F__ZL21vers_get_partition_idP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int64
	_ = v60
	var v67 int64
	_ = v67
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v89 int64
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v15, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(0) {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
			if v25 != 0 {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 102, 1))))
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
				v31 = v26 & v27
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 506, 1))))
				v31 = v30
			}
			if v31&int32(255) == int32(0) {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
				if v42 == int32(0) {
					v98 = v41
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v98
					m.G0 = v11 + int32(16)
					return int32(0)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
					v47 = v45 - int32(2)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 204, 4)))
					v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v15, v48, v11+int32(12))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						if v41 != 0 {
							v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v41<<(uint(int32(3))%32)-int32(8))), 0, 8)))
							if base.I64_extend_i32_s(v53) < v60 {
								if v47 == int32(0) {
									v98 = int32(0)
								} else {
									v77 = v47
									v78 = int32(0)
									for {
										v85 = int32(base.Ui32(v77+v78) >> (uint(int32(1)) % 32))
										v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v85<<(uint(int32(3))%32))), 0, 8)))
										v90 = base.B2i32(base.I64_extend_i32_s(v53) < v89)
										if base.I64_extend_i32_s(v53) < v89 {
											v91 = v85
										} else {
											v91 = v77
										}
										if base.I64_extend_i32_s(v53) < v89 {
											v94 = v78
										} else {
											v94 = v85 + int32(1)
										}
										if base.Ui32(v94) < base.Ui32(v91) {
											v77 = v91
											v78 = v94
											continue
										} else {
											break
										}
										break
									}
									v98 = v91
								}
							} else {
								if v47 == v41 {
									v98 = v47
								} else {
									v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v41<<(uint(int32(3))%32))), 0, 8)))
									if base.I64_extend_i32_s(v53) < v67 {
										v98 = v41
									} else {
										if v47 == int32(0) {
											v98 = int32(0)
										} else {
											v77 = v47
											v78 = int32(0)
											for {
												v85 = int32(base.Ui32(v77+v78) >> (uint(int32(1)) % 32))
												v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v85<<(uint(int32(3))%32))), 0, 8)))
												v90 = base.B2i32(base.I64_extend_i32_s(v53) < v89)
												if base.I64_extend_i32_s(v53) < v89 {
													v91 = v85
												} else {
													v91 = v77
												}
												if base.I64_extend_i32_s(v53) < v89 {
													v94 = v78
												} else {
													v94 = v85 + int32(1)
												}
												if base.Ui32(v94) < base.Ui32(v91) {
													v77 = v91
													v78 = v94
													continue
												} else {
													break
												}
												break
											}
											v98 = v91
										}
									}
								}
							}
						} else {
							if v47 == v41 {
								v98 = v47
							} else {
								v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v41<<(uint(int32(3))%32))), 0, 8)))
								if base.I64_extend_i32_s(v53) < v67 {
									v98 = v41
								} else {
									if v47 == int32(0) {
										v98 = int32(0)
									} else {
										v77 = v47
										v78 = int32(0)
										for {
											v85 = int32(base.Ui32(v77+v78) >> (uint(int32(1)) % 32))
											v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v85<<(uint(int32(3))%32))), 0, 8)))
											v90 = base.B2i32(base.I64_extend_i32_s(v53) < v89)
											if base.I64_extend_i32_s(v53) < v89 {
												v91 = v85
											} else {
												v91 = v77
											}
											if base.I64_extend_i32_s(v53) < v89 {
												v94 = v78
											} else {
												v94 = v85 + int32(1)
											}
											if base.Ui32(v94) < base.Ui32(v91) {
												v77 = v91
												v78 = v94
												continue
											} else {
												break
											}
											break
										}
										v98 = v91
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v98
						m.G0 = v11 + int32(16)
						return int32(0)
					}
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v38
				m.G0 = v11 + int32(16)
				return int32(0)
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v38
			m.G0 = v11 + int32(16)
			return int32(0)
		}
	}
}
func F__ZL21wrong_precision_errorjP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1056)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(4398046511104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(30)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v22 == int32(0) {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 296, 4)))
		m.T0[v29].(func(*base.Module, int32, int32, int32))(m, l1, v8+int32(8), int32(0))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v58 = int32(m.ExcTag)
			v59 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
			if v62 == int32(1) {
				v65 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F_my_free(m, v67)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v58)
						m.ExcVals[0] = uint64(v59)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v58)
					m.ExcVals[0] = uint64(v59)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			if v33 != 0 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
				if base.Ui32(v32) < base.Ui32(v34) {
					v43 = v33
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v43)), 0, 1))) = uint8(v45)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v50 = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v50
					F_my_error(m, l0, int32(0), v8)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						v58 = int32(m.ExcTag)
						v59 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v62 == int32(1) {
							v65 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v67)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v58)
									m.ExcVals[0] = uint64(v59)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v58)
								m.ExcVals[0] = uint64(v59)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v77 == int32(1) {
							v80 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v80)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v82)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 + int32(1056)
								return
							}
						} else {
							m.G0 = v8 + int32(1056)
							return
						}
					}
				} else {
					v40 = F__ZN13Binary_string11realloc_rawEm(m, v8+int32(12), v32+int32(1))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						v58 = int32(m.ExcTag)
						v59 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v62 == int32(1) {
							v65 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v67)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v58)
									m.ExcVals[0] = uint64(v59)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v58)
								m.ExcVals[0] = uint64(v59)
								m.ExcPending = 1
							}
							return
						}
					} else {
						if v40 != 0 {
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v43 = v42
							v45 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v43)), 0, 1))) = uint8(v45)
						}
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v50 = v48
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v50
						F_my_error(m, l0, int32(0), v8)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							v58 = int32(m.ExcTag)
							v59 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
							if v62 == int32(1) {
								v65 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F_my_free(m, v67)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v58)
										m.ExcVals[0] = uint64(v59)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v58)
									m.ExcVals[0] = uint64(v59)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
							if v77 == int32(1) {
								v80 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v80)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F_my_free(m, v82)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 + int32(1056)
									return
								}
							} else {
								m.G0 = v8 + int32(1056)
								return
							}
						}
					}
				}
			} else {
				v40 = F__ZN13Binary_string11realloc_rawEm(m, v8+int32(12), v32+int32(1))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					v58 = int32(m.ExcTag)
					v59 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v62 == int32(1) {
						v65 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v67)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v58)
								m.ExcVals[0] = uint64(v59)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v58)
							m.ExcVals[0] = uint64(v59)
							m.ExcPending = 1
						}
						return
					}
				} else {
					if v40 != 0 {
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v43 = v42
						v45 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v43)), 0, 1))) = uint8(v45)
					}
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v50 = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v50
					F_my_error(m, l0, int32(0), v8)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						v58 = int32(m.ExcTag)
						v59 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v62 == int32(1) {
							v65 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v67)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v58)
									m.ExcVals[0] = uint64(v59)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v58)
								m.ExcVals[0] = uint64(v59)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v77 == int32(1) {
							v80 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v80)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v82)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 + int32(1056)
								return
							}
						} else {
							m.G0 = v8 + int32(1056)
							return
						}
					}
				}
			}
		}
	} else {
		v50 = v22
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v50
		F_my_error(m, l0, int32(0), v8)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			v58 = int32(m.ExcTag)
			v59 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
			if v62 == int32(1) {
				v65 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F_my_free(m, v67)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v58)
						m.ExcVals[0] = uint64(v59)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v58)
					m.ExcVals[0] = uint64(v59)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
			if v77 == int32(1) {
				v80 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v80)
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F_my_free(m, v82)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v8 + int32(1056)
					return
				}
			} else {
				m.G0 = v8 + int32(1056)
				return
			}
		}
	}
}

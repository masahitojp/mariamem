package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11sp_pcontext12find_handlerERK22Sql_condition_identity(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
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
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	v10 = l0
	goto L2
L1:
	;
	return v185
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 176, 4)))
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v185 = int32(0)
	goto L1
L4:
	;
	v20 = int32(0)
	v25 = v19
	v26 = v20
	v28 = v20
	v29 = v20
	goto L7
L5:
	;
	goto L6
L6:
	;
	v166 = v10
	goto L58
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v29<<(uint(int32(2))%32))), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v150 != 0 {
		v185 = v150
		goto L1
	} else {
		goto L56
	}
L9:
	;
	v42 = v26
	v43 = v38
	v44 = v28
	v46 = v37
	goto L12
L10:
	;
	v147 = v25
	v148 = v26
	v150 = v28
	goto L11
L11:
	;
	v155 = v29 + int32(1)
	if base.Ui32(v155) < base.Ui32(v147) {
		v25 = v147
		v26 = v148
		v28 = v150
		v29 = v155
		goto L7
	} else {
		goto L55
	}
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v52 = base.B2i32(v48 == int32(0)) | base.B2i32(v48 == v43)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	switch v53 {
	case 0:
		goto L20
	case 1:
		goto L19
	case 2:
		goto L18
	case 3:
		goto L17
	case 4:
		goto L16
	default:
		v140 = v42
		v141 = v44
		goto L14
	}
L13:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 176, 4)))
	v147 = v144
	v148 = v140
	v150 = v141
	goto L11
L14:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v143 != 0 {
		v42 = v140
		v43 = v143
		v44 = v141
		v46 = v142
		goto L12
	} else {
		goto L54
	}
L15:
	;
	v140 = v43
	v141 = v36
	goto L14
L16:
	;
	v122 = m.G1
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(372))), 0, 4)))
	goto L43
L17:
	;
	if v52 == int32(0) {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L40
	}
L18:
	;
	if v52 == int32(0) {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L37
	}
L19:
	;
	if v52 == int32(0) {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L25
	}
L20:
	;
	if v52 == int32(0) {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	if v56 != v57 {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L22
	}
L22:
	;
	if v42 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if int32(0) < v61 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v140 = v42
	v141 = v44
	goto L14
L25:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v69 == int32(0) {
		v92 = v68
		v93 = v69
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v93-v92 != 0 {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L34
	}
L27:
	;
	goto L26
L28:
	;
	if v68 != v69 {
		v92 = v68
		v93 = v69
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v73 = int32(1)
	v77 = v43 + v73
	v78 = l1 + v73
	goto L30
L30:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v82 == int32(0) {
		v92 = v81
		v93 = v82
		goto L27
	} else {
		goto L32
	}
L31:
	;
	v92 = v81
	v93 = v82
	goto L27
L32:
	;
	v85 = int32(1)
	if v81 == v82 {
		v77 = v77 + v85
		v78 = v78 + v85
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	if v42 == int32(0) {
		goto L15
	} else {
		goto L35
	}
L35:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if int32(1) < v97 {
		goto L15
	} else {
		goto L36
	}
L36:
	;
	v140 = v42
	v141 = v44
	goto L14
L37:
	;
	if v42 != 0 {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L38
	}
L38:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.B2i32(v102 == int32(48))&base.B2i32(v105 == int32(49))|base.B2i32(v109 == int32(1)) != 0 {
		goto L15
	} else {
		goto L39
	}
L39:
	;
	v140 = v42
	v141 = v44
	goto L14
L40:
	;
	if v42 != 0 {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L41
	}
L41:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if base.B2i32(v115 == int32(48))&base.B2i32(v118 == int32(50)) != 0 {
		goto L15
	} else {
		goto L42
	}
L42:
	;
	v140 = v42
	v141 = v44
	goto L14
L43:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 1881, 1))))
	if v126&int32(2) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v131 == int32(48) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	if v42 != 0 {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L53
	}
L47:
	;
	v134 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v134 < int32(51) {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v42 != 0 {
		v140 = v42
		v141 = v44
		goto L14
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v137 == int32(2) {
		goto L15
	} else {
		goto L52
	}
L52:
	;
	v140 = v42
	v141 = v44
	goto L14
L53:
	;
	goto L15
L54:
	;
	goto L13
L55:
	;
	goto L8
L56:
	;
	goto L6
L57:
	;
	goto L3
L58:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 252, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 36, 4)))
	if v175 != int32(1) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v176 != 0 {
		v10 = v176
		goto L2
	} else {
		goto L63
	}
L60:
	;
	goto L59
L61:
	;
	if v176 != 0 {
		v166 = v176
		goto L58
	} else {
		goto L62
	}
L62:
	;
	goto L57
L63:
	;
	goto L57
}
func F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	v8 = l0
	v10 = l2
	goto L2
L1:
	;
	return v77
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v77 = int32(0)
	goto L1
L4:
	;
	v16 = int32(0)
	v21 = v16
	v23 = v16
	goto L7
L5:
	;
	goto L6
L6:
	;
	if v10&int32(1) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v21)), 0, 4)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 8)))
	v31 = int64(32)
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v29), base.I32_wrap_i64(int64(base.Ui64(v29)>>(uint(v31)%64))), base.I32_wrap_i64(v34), base.I32_wrap_i64(int64(base.Ui64(v34)>>(uint(v31)%64))), int32(0))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	if v43 == int32(0) {
		v77 = v28
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v52 = v23 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if base.Ui32(v52) < base.Ui32(v53) {
		v21 = v21 + int32(4)
		v23 = v52
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	if v67 != 0 {
		v8 = v67
		v10 = int32(0)
		goto L2
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	goto L3
L16:
	;
	goto L15
}

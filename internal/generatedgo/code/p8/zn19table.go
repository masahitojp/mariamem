package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v50 int64
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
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
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(208)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414760, 0, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v14, l1+int32(560), int32(8192), v6, v6)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v24 = int32(1)
	v26 = F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb(m, l0, l2, l3, l1, v24)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 713, 1))) = uint8(v176)
	m.G0 = v11 + int32(208)
	return v176
L4:
	;
	if v26 != 0 {
		v176 = v24
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v28 = int32(0)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v29 == v28 {
		v176 = v28
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v32 = int32(1)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 1))))
	if v33 == v32 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	F_my_message(m, int32(1064), v29+int32(53), int32(0))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v42 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v47 = int64(32)
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 108, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v44, base.I32_wrap_i64(v45), base.I32_wrap_i64(int64(base.Ui64(v45)>>(uint(v47)%64))), base.I32_wrap_i64(v50), base.I32_wrap_i64(int64(base.Ui64(v50)>>(uint(v47)%64))), v42)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L11
	}
L10:
	;
	v176 = v32
	goto L3
L11:
	;
	if v58 == int32(0) {
		v176 = v42
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v62 = int32(0)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v64 != int32(35) {
		v147 = v62
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v147 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L14:
	;
	v67 = int32(8913733)
	goto L17
L15:
	;
	if v108-v110 != 0 {
		v147 = v62
		goto L13
	} else {
		goto L30
	}
L17:
	;
	goto L18
L18:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v74 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	goto L15
L20:
	;
	v106 = v67
	v108 = int32(0)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v82 = v63 + int32(1)
	v83 = v67
	v84 = int32(8)
	v85 = v74
	goto L24
L23:
	;
	v106 = v102
	v108 = v104
	goto L19
L24:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v85 != v87 {
		v102 = v83
		v104 = v85
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v102 = v96
	v104 = int32(0)
	goto L23
L26:
	;
	if v87 == int32(0) {
		v102 = v83
		v104 = v85
		goto L23
	} else {
		goto L27
	}
L27:
	;
	if v84 == int32(0) {
		v102 = v83
		v104 = v85
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v93 = int32(1)
	v96 = v83 + v93
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v97 != 0 {
		v82 = v82 + v93
		v83 = v96
		v84 = v84 - v93
		v85 = v97
		goto L24
	} else {
		goto L29
	}
L29:
	;
	goto L25
L30:
	;
	goto L33
L31:
	;
	v147 = v142 - v11
	goto L13
L32:
	;
	goto L31
L33:
	;
	v122 = v11
	v123 = v63 + int32(9)
	v124 = int32(201)
	goto L36
L35:
	;
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))) = uint8(v140)
	v142 = v131
	goto L32
L36:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v126)
	if v126 == int32(0) {
		v142 = v122
		goto L32
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	v130 = int32(1)
	v131 = v122 + v130
	v135 = v124 - v130
	if v135 != 0 {
		v122 = v131
		v123 = v123 + v130
		v124 = v135
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v168 = int32(0)
	F_my_error(m, int32(1435), v168, v168)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L1
	} else {
		goto L44
	}
L41:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v157 = F_strlen(m, v11)
	mBase = m.M
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 108, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v161 = m.T0[v160].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v151, base.I32_wrap_i64(v152), base.I32_wrap_i64(int64(base.Ui64(v152)>>(uint(int64(32))%64))), v11, v157, int32(0))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	if v161 != 0 {
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v163 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 712, 1))) = uint8(v163)
	v176 = v42
	goto L3
L44:
	;
	v176 = int32(1)
	goto L3
}

package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Explain_query12send_explainEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v61 int32
	_ = v61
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
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	v11 = m.G0
	v13 = v11 - int32(1056)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	goto L1
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v18 = F_alloc_root(m, v16, int32(32))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v28 = int32(1)
	if v18 == int32(0) {
		v197 = v28
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	m.G0 = v13 + int32(1056)
	return v197
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = l1
	v34 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 1))) = uint8(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16780312)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4160, 1))))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
	v44 = F__ZN3THD19send_explain_fieldsEP13select_resulthb(m, l1, v18, v38, int32(base.Ui32(v39&int32(8))>>(uint(int32(3))%32)))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v44 != 0 {
		v197 = v28
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4058, 4)))
	if v47&int32(16) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 36, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L5
	} else {
		goto L64
	}
L12:
	;
	v55 = F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby(m, l0, v18, int32(base.Ui32(v47&int32(8))>>(uint(int32(3))%32)), int64(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v58 = v47 & int32(8)
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4160, 1))))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v60 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L11
L16:
	;
	if l2 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L17:
	;
	v61 = int32(0)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v60, l0, v18, v59, base.B2i32(v58 != v61))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L5
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v68 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v98 = v61
	goto L16
L21:
	;
	v69 = int32(0)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v68, l0, v18, v59, base.B2i32(v58 != v69))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v76) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v98 = v69
	goto L16
L25:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v91, l0, v18, v59, base.B2i32(v58 != int32(0)))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L32
	}
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v80 != 0 {
		v91 = v80
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v82 = int32(1)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v83) < base.Ui32(int32(2)) {
		v98 = v82
		goto L16
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v87 == int32(0) {
		v98 = v82
		goto L16
	} else {
		goto L31
	}
L31:
	;
	v91 = v87
	goto L25
L32:
	;
	v98 = v96
	goto L16
L33:
	;
	if v98 == int32(0) {
		goto L11
	} else {
		goto L62
	}
L34:
	;
	v102 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v102
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v105
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 2))) = uint16(v102)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(4398046511104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v13 + int32(32)
	goto L35
L35:
	;
	F__ZN18st_select_lex_unit5printEP6String15enum_query_type(m, v15+int32(120), v13+int32(8), int32(1025))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v163 != int32(1) {
		goto L33
	} else {
		goto L56
	}
L37:
	;
	v144 = int32(m.ExcTag)
	v145 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v148 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L38:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v122 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(0), int32(1003), v139)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L37
	} else {
		goto L47
	}
L40:
	;
	v134 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v121)), 0, 1))) = uint8(v134)
	goto L39
L41:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	if base.Ui32(v121) < base.Ui32(v123) {
		v132 = v122
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v129 = F__ZN13Binary_string11realloc_rawEm(m, v13+int32(12), v121+int32(1))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L37
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	if v129 != 0 {
		goto L39
	} else {
		goto L46
	}
L46:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v132 = v131
	goto L40
L47:
	;
	goto L36
L48:
	;
	v151 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v151)
	goto L51
L49:
	;
	goto L50
L50:
	;
	{
		m.ExcTag = uint32(v144)
		m.ExcVals[0] = uint64(v145)
		m.ExcPending = 1
	}
	goto L5
L51:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v153)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L50
L53:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L5
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v166)
	goto L57
L57:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L33
L59:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L5
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 44, 4)))
	m.T0[v182].(func(*base.Module, int32))(m, v18)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	v197 = v98
	goto L7
L64:
	;
	v197 = int32(0)
	goto L7
}
func F__ZN13Explain_unionD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	v2 = int32(0)
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(16948780)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16949156)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v12 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(16783576)
	goto L12
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = v15
	v21 = v2
	v22 = v2
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v21)), 0, 4)))
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	F__ZN20Explain_table_accessD2Ev(m, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v32 = v20
	goto L8
L8:
	;
	v36 = v22 + int32(1)
	if base.Ui32(v36) < base.Ui32(v32) {
		v20 = v32
		v21 = v21 + int32(4)
		v22 = v36
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v32 = v31
	goto L8
L11:
	;
	goto L5
L12:
	;
	F_delete_dynamic(m, l0+int32(104))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L17
L14:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L9
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	F_delete_dynamic(m, l0+int32(48))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16783576)
	goto L22
L19:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L9
	} else {
		goto L21
	}
L20:
	;
	goto L18
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	F_delete_dynamic(m, l0+int32(16))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	return l0
L24:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L9
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

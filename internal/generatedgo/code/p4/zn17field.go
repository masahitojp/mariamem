package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Field_assoc_arrayD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	v2 = int32(0)
	v7 = m.G0
	goto L1
L1:
	;
	v11 = F_delete_tree(m, l0+int32(148), int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	if v21 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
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
	return l0
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v24 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 588, 4)))
	if v25 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 1))))
	if v73 != int32(1) {
		goto L7
	} else {
		goto L27
	}
L12:
	;
	v29 = v2
	v31 = v2
	goto L15
L13:
	;
	v60 = v24
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 588, 4))) = int32(0)
	goto L11
L15:
	;
	goto L17
L16:
	;
	v60 = v56
	goto L14
L17:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v29)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 372, 4)))
	m.T0[v36].(func(*base.Module, int32))(m, v34)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v29)), 0, 4)))
	if v47 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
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
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	m.T0[v49].(func(*base.Module, int32))(m, v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v55 = v31 + int32(1)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 588, 4)))
	if base.Ui32(v55) < base.Ui32(v57) {
		v29 = v29 + int32(4)
		v31 = v55
		goto L15
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	goto L16
L27:
	;
	v76 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 1))) = uint8(v76)
	goto L28
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
	F_my_free(m, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L7
L30:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN17Field_bit_as_char5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int64
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if l2 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v41 = v13 & int32(7)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v43 = v42 - v34
	if int32(0) <= v43 {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v33 = l1
	v34 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v19 = l1
	v20 = l2
	goto L5
L5:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v26 != 0 {
		v33 = v19
		v34 = v20
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v33 = l1 + l2
	v34 = int32(0)
	goto L1
L7:
	;
	v27 = int32(1)
	v30 = v20 - v27
	if v30 != 0 {
		v19 = v19 + v27
		v20 = v30
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	m.G0 = v11 + int32(32)
	return v175
L10:
	;
	v163 = int32(0)
	if v43 != 0 {
		goto L56
	} else {
		goto L57
	}
L11:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v81 != 0 {
		goto L28
	} else {
		goto L29
	}
L12:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	v73 = int32(-1)
	v77 = v72 & (v73<<(uint(v69)%32) ^ v73)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))) = uint8(v77)
	goto L11
L13:
	;
	if v34 != v42 {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v42 != 0 {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	if v41 == int32(0) {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v51 = v13 & int32(7)
	if int32(base.Ui32(v49)>>(uint(v51)%32)) == int32(0) {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	if v34 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryFill(m, v55, int32(255), v34)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v69 = v51
	v70 = l0 + int32(4)
	goto L12
L22:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryFill(m, v60, int32(255), v42)
	goto L24
L23:
	;
	goto L24
L24:
	;
	if v41 == int32(0) {
		goto L11
	} else {
		goto L25
	}
L25:
	;
	v69 = v13 & int32(7)
	v70 = l0 + int32(4)
	goto L12
L26:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v133 != 0 {
		goto L48
	} else {
		goto L49
	}
L27:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10460, 1))))
	if v88 != int32(1) {
		goto L26
	} else {
		goto L32
	}
L28:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
	v87 = v82
	goto L27
L29:
	;
	goto L30
L30:
	;
	v83 = m.G1
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(372))), 0, 4)))
	goto L31
L31:
	;
	v87 = v86
	goto L27
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 9936, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 28, 1))))
	if v92 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 1882, 1))))
	if v95&int32(64) == int32(0) {
		goto L26
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v100 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L35
L37:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 10364, 4)))
	if v107 < int32(2) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 32, 4)))
	v106 = v101
	goto L37
L39:
	;
	goto L40
L40:
	;
	v102 = m.G1
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(372))), 0, 4)))
	goto L41
L41:
	;
	v106 = v105
	goto L37
L42:
	;
	v175 = int32(1)
	goto L9
L43:
	;
	goto L44
L44:
	;
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 10072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 10072, 8))) = v111 + int64(1)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2516, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1624, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16248, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 688, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v118
	v124 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v106, v124, int32(1406), v117, v11+int32(16))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	return int32(0)
L46:
	;
	v175 = v124
	goto L9
L47:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 10364, 4)))
	if v140 < int32(2) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 32, 4)))
	v139 = v134
	goto L47
L49:
	;
	goto L50
L50:
	;
	v135 = m.G1
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(372))), 0, 4)))
	goto L51
L51:
	;
	v139 = v138
	goto L47
L52:
	;
	v175 = int32(1)
	goto L9
L53:
	;
	goto L54
L54:
	;
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 10072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 10072, 8))) = v144 + int64(1)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 2516, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 1056, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16248, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 688, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v151
	v157 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v139, v157, int32(1264), v150, v11)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L45
	} else {
		goto L55
	}
L55:
	;
	v175 = v157
	goto L9
L56:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryFill(m, v164, int32(0), v43)
	goto L58
L57:
	;
	goto L58
L58:
	;
	if v34 == int32(0) {
		v175 = v163
		goto L9
	} else {
		goto L59
	}
L59:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryCopy(m, v169+v43, v33, v34)
	v175 = v163
	goto L9
}
func F__ZN17Field_new_decimal6unpackEPhPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v469 int32
	_ = v469
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532, v532__h uint64
	_, _ = v532, v532__h
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v563 int32
	_ = v563
	var v564, v564__h uint64
	_, _ = v564, v564__h
	var v565, v565__h uint64
	_, _ = v565, v565__h
	var v568 int32
	_ = v568
	var v573, v573__h uint64
	_, _ = v573, v573__h
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v605, v605__h uint64
	_, _ = v605, v605__h
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v778 int32
	_ = v778
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v833 int32
	_ = v833
	var v848 int32
	_ = v848
	var v877 int32
	_ = v877
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v906 int32
	_ = v906
	var v910, v910__h uint64
	_, _ = v910, v910__h
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v965 int32
	_ = v965
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v1011 int32
	_ = v1011
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1060 int32
	_ = v1060
	v11 = m.G0
	v13 = v11 - int32(304)
	m.G0 = v13
	if l4 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(304)
	return v1060
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v32 = int32(255)
	v33 = int32(base.Ui32(l4)>>(uint(int32(8))%32)) & v32
	v35 = l4 & v32
	v37 = v33 - v35
	v38 = int32(9)
	v39 = base.I32_div_s(v37, v38)
	v40 = int32(-36)
	v42 = int32(2)
	v45 = int32(16037232)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39*v40+v37<<(uint(v42)%32)+v45)), 0, 4)))
	v49 = base.I32_div_u_s(v35, v38)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49*v40+v35<<(uint(v42)%32)+v45)), 0, 4)))
	v62 = v47 + (v39+v49)<<(uint(v42)%32) + v61
	goto L11
L5:
	;
	return int32(0)
L6:
	;
	v23 = l2 + v19
	if base.Ui32(l3) < base.Ui32(v23) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v1060 = int32(0)
	goto L1
L8:
	;
	goto L9
L9:
	;
	if v19 == int32(0) {
		v1060 = v23
		goto L1
	} else {
		goto L10
	}
L10:
	;
	base.MemoryCopy(m, l1, l2, v19)
	v1060 = v23
	goto L1
L11:
	;
	v63 = base.B2i32(base.Ui32(v62) < base.Ui32(v29))
	if base.Ui32(v62) < base.Ui32(v29) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v64 = v62
	goto L14
L13:
	;
	v64 = v29
	goto L14
L14:
	;
	if base.Ui32(v62) < base.Ui32(v29) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v1060 = l2 + v64
	goto L1
L16:
	;
	if base.Ui32(l3) < base.Ui32(l2+v64) {
		goto L144
	} else {
		goto L145
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v13 + int32(32)
	v77 = F_bin2decimal(m, l2, v13+int32(12), v33, v35)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L24
	}
L18:
	;
	v66 = v62
	goto L20
L19:
	;
	v66 = int32(0)
	goto L20
L20:
	;
	if v66 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	if base.Ui32(v33) < base.Ui32(v67) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	if base.Ui32(v69) <= base.Ui32(v35) {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	goto L17
L24:
	;
	v80 = v13 + int32(12)
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v109 = m.G0
	v111 = v109 - int32(16)
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 1))))
	if v114 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L15
L26:
	;
	v115 = int32(-1)
	goto L28
L27:
	;
	v115 = int32(0)
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4))) = v115
	v117 = int32(9)
	v118 = base.I32_div_u_s(v82, v117)
	v119 = int32(-9)
	v121 = v118*v119 + v82
	v122 = int32(2)
	v124 = int32(16037232)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121<<(uint(v122)%32)+v124)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v129 = base.I32_div_s(v127, v117)
	v132 = v129*v119 + v127
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132<<(uint(v122)%32)+v124)), 0, 4)))
	v139 = v129 << (uint(v122) % 32)
	v140 = v137 + v139
	v141 = v81 - v82
	v143 = base.I32_div_s(v141, v117)
	v146 = v143*v119 + v141
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146<<(uint(v122)%32)+v124)), 0, 4)))
	v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))))
	v156 = base.I32_rem_s(v152-int32(1), v117)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(28))), 0, 4)))
	if v152 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v361 = v332 & int32(65535)
	if int32(0)-v361 == v140 {
		goto L54
	} else {
		goto L55
	}
L30:
	;
	v331 = v159
	v332 = int32(0)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v163 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v254 = base.I32_rem_u_s((v222-int32(1))&int32(65535), int32(9))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254<<(uint(int32(2))%32))), 16037152, 4)))
	if v223 < v257 {
		goto L48
	} else {
		goto L49
	}
L34:
	;
	v222 = v152
	v223 = v163
	v224 = v159
	goto L33
L35:
	;
	goto L36
L36:
	;
	v165 = v159 + int32(4)
	v168 = v152 + (v156 ^ int32(-1))
	v170 = v168 & int32(65535)
	if v170 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v331 = v165
	v332 = int32(0)
	goto L29
L38:
	;
	goto L39
L39:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	if v174 != 0 {
		v222 = v168
		v223 = v174
		v224 = v165
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v177 = v170
	v179 = v159 + int32(8)
	goto L42
L41:
	;
	v222 = v208
	v223 = v211
	v224 = v213 - int32(4)
	goto L33
L42:
	;
	v208 = v177 - int32(9)
	v210 = v208 & int32(65535)
	if v210 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v331 = v179
	v332 = int32(0)
	goto L29
L44:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v213 = v179 + int32(4)
	if v211 == int32(0) {
		v177 = v210
		v179 = v213
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	goto L41
L48:
	;
	v259 = v254
	v262 = v222
	goto L51
L49:
	;
	v302 = v222
	goto L50
L50:
	;
	v331 = v224
	v332 = v302
	goto L29
L51:
	;
	v289 = int32(1)
	v290 = v262 - v289
	v292 = v259 - v289
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v223 < v297 {
		v259 = v292
		v262 = v290
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v302 = v290
	goto L50
L53:
	;
	goto L52
L54:
	;
	v364 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4))) = v364
	v370 = v111 + int32(12)
	v371 = int32(1)
	v372 = v364
	goto L56
L55:
	;
	v370 = v331
	v371 = v141
	v372 = v115
	goto L56
L56:
	;
	v373 = int32(2)
	v374 = v118 << (uint(v373) % 32)
	v375 = v374 + v126
	v377 = v143 << (uint(v373) % 32)
	v378 = v377 + v151
	v381 = base.I32_div_u_s(v361, int32(9))
	v384 = v381*int32(-9) + v361
	if v371 < v361 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v140 <= v375 {
		goto L71
	} else {
		goto L72
	}
L58:
	;
	v391 = int32(0)
	if v391 < v384 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	v403 = int32(2)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384<<(uint(v403)%32)+int32(16037232))), 0, 4)))
	v410 = v407 + v381<<(uint(v403)%32)
	if v378 <= v410 {
		v416 = v370
		v417 = v384
		v418 = v381
		v420 = l1
		goto L57
	} else {
		goto L67
	}
L61:
	;
	v394 = int32(4)
	goto L63
L62:
	;
	v394 = v391
	goto L63
L63:
	;
	v397 = int32(0)
	if v397 < v146 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v400 = int32(-4)
	goto L66
L65:
	;
	v400 = v397
	goto L66
L66:
	;
	v416 = v370 + (v381-v143)<<(uint(int32(2))%32) + v394 + v400
	v417 = v146
	v418 = v143
	v420 = l1
	goto L57
L67:
	;
	v412 = v378 - v410
	if v412 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	base.MemoryFill(m, l1, v372, v412)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v416 = v370
	v417 = v384
	v418 = v381
	v420 = v412 + l1
	goto L57
L71:
	;
	if v132 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v433 = v121
	v434 = v118
	v435 = v375
	goto L73
L73:
	;
	if v417 != 0 {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	v433 = v430
	v434 = v431
	v435 = v432
	goto L73
L75:
	;
	v430 = v132
	v431 = v129
	v432 = v375
	goto L74
L76:
	;
	if v375 <= v140 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	if v129 == v118 {
		v430 = v121
		v431 = v118
		v432 = v140
		goto L74
	} else {
		goto L78
	}
L78:
	;
	v430 = int32(0)
	v431 = v129 + int32(1)
	v432 = v375
	goto L74
L79:
	;
	v438 = int32(8)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	v441 = v417 << (uint(int32(2)) % 32)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+int32(16037152))), 0, 4)))
	v445 = base.I32_rem_s(v439, v444)
	v446 = v372 ^ v445
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+int32(16037232))), 0, 4)))
	switch v449 - int32(1) {
	case 0:
		v469 = v446
		goto L83
	case 1:
		v462 = v438
		v463 = v446
		goto L84
	case 2:
		v457 = v438
		v458 = int32(16)
		v459 = v446
		goto L85
	case 3:
		goto L86
	default:
		goto L82
	}
L80:
	;
	v483 = v416
	v485 = v420
	goto L81
L81:
	;
	v490 = v418 + v434
	if v490 <= int32(0) {
		goto L88
	} else {
		goto L89
	}
L82:
	;
	v483 = v416 + int32(4)
	v485 = v420 + v449
	goto L81
L83:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 1))) = uint8(v469)
	goto L82
L84:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 1, 1))) = uint8(v463)
	v469 = int32(base.Ui32(v446) >> (uint(v462) % 32))
	goto L83
L85:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 2, 1))) = uint8(v459)
	v462 = v458
	v463 = int32(base.Ui32(v446) >> (uint(v457) % 32))
	goto L84
L86:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 3, 1))) = uint8(v446)
	v457 = int32(16)
	v458 = int32(24)
	v459 = int32(base.Ui32(v446) >> (uint(int32(8)) % 32))
	goto L85
L87:
	;
	if v433 != 0 {
		goto L106
	} else {
		goto L107
	}
L88:
	;
	v696 = v483
	v699 = v485
	goto L87
L89:
	;
	goto L90
L90:
	;
	v497 = v483 + v490<<(uint(int32(2))%32)
	v499 = v483 + int32(4)
	if base.Ui32(v499) < base.Ui32(v497) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	v647 = v617
	v650 = v620
	goto L103
L92:
	;
	v617 = v483
	v620 = v485
	goto L91
L93:
	;
	v501 = v497
	goto L95
L94:
	;
	v501 = v499
	goto L95
L95:
	;
	v502 = v483 ^ int32(-1) + v501
	if base.Ui32(v502) < base.Ui32(int32(60)) {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	v511 = v502&int32(-4) + int32(4)
	v512 = v485 + v511
	if base.B2i32(base.Ui32(v485) < base.Ui32(v111+int32(16)))&base.B2i32(base.Ui32(v111+int32(12)) < base.Ui32(v512)) != 0 {
		goto L92
	} else {
		goto L97
	}
L97:
	;
	if base.B2i32(base.Ui32(v483) < base.Ui32(v512))&base.B2i32(base.Ui32(v485) < base.Ui32(v511+v483)) != 0 {
		goto L92
	} else {
		goto L98
	}
L98:
	;
	v521 = int32(2)
	v524 = int32(base.Ui32(v502)>>(uint(v521)%32)) + int32(1)
	v526 = v524 & int32(2147483644)
	v528 = v526 << (uint(v521) % 32)
	v529 = v483 + v528
	v530 = v528 + v485
	v532, v532__h = base.Simd_p_v128_load32_splat(m, v111, int32(12))
	v535 = v483
	v537 = v485
	v540 = v526
	goto L99
L99:
	;
	v563 = int32(0)
	v568 = int32(16)
	v565, v565__h, v573, v573__h = base.Simd_p_fx110(m, v535, v532, v532__h)
	v576 = int32(2)
	v580 = int32(3)
	v582 = int32(1)
	__sv8, __sv8__h = base.Simd_p_fx111(m, v565, v565__h)
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v576, base.Simd_p_i32x4_extract_lane(v573, v573__h, v563))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, v580, base.Simd_p_i32x4_extract_lane(v565, v565__h, v563))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(6), base.Simd_p_i32x4_extract_lane(v573, v573__h, v582))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(7), base.Simd_p_i32x4_extract_lane(v565, v565__h, v582))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(10), base.Simd_p_i32x4_extract_lane(v573, v573__h, v576))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(11), base.Simd_p_i32x4_extract_lane(v565, v565__h, v576))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(14), base.Simd_p_i32x4_extract_lane(v573, v573__h, v580))
	v605, v605__h = base.Simd_p_i8x16_replace_lane(__sv1, __sv1__h, int32(15), base.Simd_p_i32x4_extract_lane(v565, v565__h, v580))
	base.Simd_p_v128_store(m, v537, v563, v605, v605__h)
	v613 = v540 - int32(4)
	if v613 != 0 {
		v535 = v535 + v568
		v537 = v537 + v568
		v540 = v613
		goto L99
	} else {
		goto L101
	}
L100:
	;
	if v526 == v524 {
		v696 = v529
		v699 = v530
		goto L87
	} else {
		goto L102
	}
L101:
	;
	goto L100
L102:
	;
	v617 = v529
	v620 = v530
	goto L91
L103:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 0, 4)))
	v679 = v677 ^ v678
	v685 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = int32(base.Ui32((v679^base.I32_rotr(v679, int32(16)))&int32(-16711936))>>(uint(v685)%32)) ^ base.I32_rotr(v679, v685)
	v691 = int32(4)
	v692 = v650 + v691
	v694 = v647 + v691
	if base.Ui32(v694) < base.Ui32(v497) {
		v647 = v694
		v650 = v692
		goto L103
	} else {
		goto L105
	}
L104:
	;
	v696 = v694
	v699 = v692
	goto L87
L105:
	;
	goto L104
L106:
	;
	v729 = v433<<(uint(int32(2))%32) + int32(16037232)
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	if v434 < v118 {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	v848 = v699
	goto L108
L108:
	;
	if v435 <= v140 {
		goto L123
	} else {
		goto L124
	}
L109:
	;
	v803 = int32(8)
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v778)<<(uint(int32(2))%32)+int32(16037188))), 0, 4)))
	v813 = base.I32_div_s(v805, v812)
	v814 = v804 ^ v813
	switch v730 - int32(1) {
	case 0:
		v833 = v814
		goto L119
	case 1:
		v827 = v803
		v828 = v814
		goto L120
	case 2:
		v822 = v803
		v823 = v814
		v824 = int32(16)
		goto L121
	case 3:
		goto L122
	default:
		goto L118
	}
L110:
	;
	v733 = int32(9)
	goto L112
L111:
	;
	v733 = v121
	goto L112
L112:
	;
	if v733 <= v433 {
		v778 = v433
		goto L109
	} else {
		goto L113
	}
L113:
	;
	v737 = v729
	v741 = v433
	goto L114
L114:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4)))
	if v765 != v730 {
		v778 = v741
		goto L109
	} else {
		goto L116
	}
L115:
	;
	v778 = v733
	goto L109
L116:
	;
	v770 = v741 + int32(1)
	if v733 != v770 {
		v737 = v737 + int32(4)
		v741 = v770
		goto L114
	} else {
		goto L117
	}
L117:
	;
	goto L115
L118:
	;
	v848 = v699 + v730
	goto L108
L119:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))) = uint8(v833)
	goto L118
L120:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 1, 1))) = uint8(v828)
	v833 = int32(base.Ui32(v814) >> (uint(v827) % 32))
	goto L119
L121:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 2, 1))) = uint8(v823)
	v827 = v824
	v828 = int32(base.Ui32(v814) >> (uint(v822) % 32))
	goto L120
L122:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 3, 1))) = uint8(v814)
	v822 = int32(16)
	v823 = int32(base.Ui32(v814) >> (uint(int32(8)) % 32))
	v824 = int32(24)
	goto L121
L123:
	;
	v1049 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v1051 = v1049 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v1051)
	goto L25
L124:
	;
	v877 = l1 + v375 + v378
	if base.Ui32(v877) <= base.Ui32(v848) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v883 = int32(-1)
	v885 = v126 + v151 + l1 + v377 + v374 + (v848 ^ v883)
	v889 = v435 + (v137 ^ v883) - v139
	if base.Ui32(v885) < base.Ui32(v889) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v981 = v949
	v984 = v965 - int32(1)
	goto L140
L127:
	;
	v891 = v885
	goto L129
L128:
	;
	v891 = v889
	goto L129
L129:
	;
	v893 = v891 + int32(1)
	if base.Ui32(v893) < base.Ui32(int32(20)) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v949 = v848
	v965 = v435
	goto L126
L131:
	;
	goto L132
L132:
	;
	if base.Ui32(v111+int32(16)) <= base.Ui32(v848) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v906 = v893 & int32(-4)
	v910, v910__h = base.Simd_p_v128_load8_splat(m, v111, int32(12))
	v914 = v848
	v915 = v906
	goto L136
L134:
	;
	if base.Ui32(v891+v848+int32(1)) <= base.Ui32(v111+int32(12)) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v949 = v848
	v965 = v435
	goto L126
L136:
	;
	v941 = int32(0)
	base.Simd_p_v128_store32_lane(m, v914, v941, v941, v910, v910__h)
	v944 = int32(4)
	v947 = v915 - v944
	if v947 != 0 {
		v914 = v914 + v944
		v915 = v947
		goto L136
	} else {
		goto L138
	}
L137:
	;
	if v893 == v906 {
		goto L123
	} else {
		goto L139
	}
L138:
	;
	goto L137
L139:
	;
	v949 = v848 + v906
	v965 = v435 - v906
	goto L126
L140:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 0, 1))) = uint8(v1011)
	if v984 <= v140 {
		goto L123
	} else {
		goto L142
	}
L141:
	;
	goto L123
L142:
	;
	v1014 = int32(1)
	v1017 = v981 + v1014
	if base.Ui32(v1017) < base.Ui32(v877) {
		v981 = v1017
		v984 = v984 - v1014
		goto L140
	} else {
		goto L143
	}
L143:
	;
	goto L141
L144:
	;
	v1060 = int32(0)
	goto L1
L145:
	;
	goto L146
L146:
	;
	if v64 == int32(0) {
		goto L15
	} else {
		goto L147
	}
L147:
	;
	base.MemoryCopy(m, l1, l2, v64)
	goto L15
}

package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11MDL_context11find_ticketEP11MDL_requestP17enum_mdl_duration(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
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
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	v11 = l1 + int32(28)
	v13 = l0 + int32(84)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v16 = base.I32_rem_s(v14, int32(3))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v16<<(uint(int32(2))%32))), 0, 4)))
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v273
	return v266
L2:
	;
	v25 = v20
	goto L5
L3:
	;
	v89 = v14
	goto L4
L4:
	;
	v101 = base.I32_rem_s(v89+int32(1), int32(3))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v101<<(uint(int32(2))%32))), 0, 4)))
	if v105 != 0 {
		goto L23
	} else {
		goto L24
	}
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 2))))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
	if v31 != v33 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v89 = v88
	goto L4
L7:
	;
	if v30 != 0 {
		v25 = v30
		goto L5
	} else {
		goto L22
	}
L8:
	;
	v37 = int32(0)
	if v31 == v37 {
		v61 = v37
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v61 != 0 {
		goto L7
	} else {
		goto L18
	}
L10:
	;
	goto L9
L11:
	;
	v42 = v11
	v43 = v32 + int32(8)
	v44 = v31
	goto L12
L12:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v48 == v49 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v61 = v48 - v49
	goto L10
L14:
	;
	v51 = int32(1)
	v56 = v44 - v51
	if v56 != 0 {
		v42 = v42 + v51
		v43 = v43 + v51
		v44 = v56
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v61 = v37
	goto L10
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 632, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(0)
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	v73 = int32(1)
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v72<<(uint(v73)%32))), 0, 2))))
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v64<<(uint(v73)%32))), 0, 2))))
	if (v76^int32(-1))&v82 == int32(0) {
		v266 = v25
		v273 = v16
		goto L1
	} else {
		goto L21
	}
L21:
	;
	goto L7
L22:
	;
	goto L6
L23:
	;
	v110 = v105
	goto L26
L24:
	;
	v181 = v89
	goto L25
L25:
	;
	v182 = int32(2)
	v185 = base.I32_rem_s(v181+v182, int32(3))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v185<<(uint(v182)%32))), 0, 4)))
	if v189 != 0 {
		goto L43
	} else {
		goto L44
	}
L26:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 2))))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 44, 4)))
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 2))))
	if v116 != v118 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v181 = v171
	goto L25
L28:
	;
	if v115 != 0 {
		v110 = v115
		goto L26
	} else {
		goto L42
	}
L29:
	;
	v122 = int32(0)
	if v116 == v122 {
		v146 = v122
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v146 != 0 {
		goto L28
	} else {
		goto L39
	}
L31:
	;
	goto L30
L32:
	;
	v127 = v11
	v128 = v117 + int32(8)
	v129 = v116
	goto L33
L33:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	if v133 == v134 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v146 = v133 - v134
	goto L31
L35:
	;
	v136 = int32(1)
	v141 = v129 - v136
	if v141 != 0 {
		v127 = v127 + v136
		v128 = v128 + v136
		v129 = v141
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	v146 = v122
	goto L31
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 632, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32) int32)(m, v150)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L19
	} else {
		goto L40
	}
L40:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 36, 4)))
	v156 = int32(1)
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v155<<(uint(v156)%32))), 0, 2))))
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v149<<(uint(v156)%32))), 0, 2))))
	if (v159^int32(-1))&v165 == int32(0) {
		v266 = v110
		v273 = v101
		goto L1
	} else {
		goto L41
	}
L41:
	;
	goto L28
L42:
	;
	goto L27
L43:
	;
	v194 = v189
	goto L46
L44:
	;
	goto L45
L45:
	;
	return int32(0)
L46:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 4)))
	v200 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 2))))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 44, 4)))
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 2))))
	if v200 != v202 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L45
L48:
	;
	if v199 != 0 {
		v194 = v199
		goto L46
	} else {
		goto L62
	}
L49:
	;
	v206 = int32(0)
	if v200 == v206 {
		v230 = v206
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v230 != 0 {
		goto L48
	} else {
		goto L59
	}
L51:
	;
	goto L50
L52:
	;
	v211 = v11
	v212 = v201 + int32(8)
	v213 = v200
	goto L53
L53:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	if v217 == v218 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v230 = v217 - v218
	goto L51
L55:
	;
	v220 = int32(1)
	v225 = v213 - v220
	if v225 != 0 {
		v211 = v211 + v220
		v212 = v212 + v220
		v213 = v225
		goto L53
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	goto L54
L58:
	;
	v230 = v206
	goto L51
L59:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 632, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v237 = m.T0[v236].(func(*base.Module, int32) int32)(m, v234)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L19
	} else {
		goto L60
	}
L60:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 36, 4)))
	v240 = int32(1)
	v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v239<<(uint(v240)%32))), 0, 2))))
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v233<<(uint(v240)%32))), 0, 2))))
	if (v243^int32(-1))&v249 == int32(0) {
		v266 = v194
		v273 = v185
		goto L1
	} else {
		goto L61
	}
L61:
	;
	goto L48
L62:
	;
	goto L47
}
func F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v12 == int32(0) {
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
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v21 = v12 << (uint(int32(2)) % 32)
	v23 = F_my_malloc(m, v21, int32(16))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v23 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(1)
L7:
	;
	goto L8
L8:
	;
	if int32(0) < v12 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = v23 + v21
	v35 = v19
	v38 = v23
	goto L12
L10:
	;
	goto L11
L11:
	;
	F_my_qsort(m, v23, v12, int32(4), int32(14949))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L4
	} else {
		goto L35
	}
L12:
	;
	if v35 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	F_my_qsort(m, v23, v12, int32(4), int32(14949))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L4
	} else {
		goto L18
	}
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v47 = v45
	goto L16
L15:
	;
	v47 = int32(0)
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v35
	v50 = v38 + int32(4)
	if base.Ui32(v50) < base.Ui32(v33) {
		v35 = v47
		v38 = v50
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v57 = v23
	goto L20
L19:
	;
	F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket(m, l0, int32(0), v18)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L4
	} else {
		goto L26
	}
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v68 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l0, v67, l2)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L22
	}
L21:
	;
	F_my_free(m, v23)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L4
	} else {
		goto L25
	}
L22:
	;
	if v68 != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v71 = v57 + int32(4)
	if base.Ui32(v71) < base.Ui32(v33) {
		v57 = v71
		goto L20
	} else {
		goto L24
	}
L24:
	;
	goto L21
L25:
	;
	return int32(0)
L26:
	;
	F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket(m, l0, int32(1), v17)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(v23) < base.Ui32(v57) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v88 = v23
	goto L31
L29:
	;
	goto L30
L30:
	;
	F_my_free(m, v23)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L34
	}
L31:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4))) = int32(0)
	v99 = v88 + int32(4)
	if base.Ui32(v99) < base.Ui32(v57) {
		v88 = v99
		goto L31
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	goto L32
L34:
	;
	return int32(1)
L35:
	;
	F_my_free(m, v23)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	return int32(0)
}
func F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN11MDL_context21try_acquire_lock_implEP11MDL_requestPP10MDL_ticket(m, l0, l1, int32(0))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}

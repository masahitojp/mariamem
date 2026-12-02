package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = int32(31536000)
	v23 = int32(1)
	if v15 == v23 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v28 = int32(34923)
	goto L3
L2:
	;
	v28 = int32(2155)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v32
	if v30|v32 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
	v40 = base.B2i32(v37 != int32(0))
	goto L6
L5:
	;
	v40 = v23
	goto L6
L6:
	;
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v41
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 42, 2))) = uint16(v41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 1))) = uint8(v40)
	if l2 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	m.G0 = v12 + int32(48)
	return v265
L8:
	;
	F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m, l0, l1, int32(0), v200)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L34
	} else {
		goto L62
	}
L9:
	;
	v265 = int32(0)
	goto L7
L10:
	;
	if v180 == int32(0) {
		goto L9
	} else {
		goto L46
	}
L11:
	;
	v46 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v46)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v49 == v46 {
		v265 = v46
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v150 == int32(0) {
		goto L9
	} else {
		goto L39
	}
L14:
	;
	v53 = l1 + int32(208)
	v59 = v49
	v60 = int32(0)
	goto L15
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 148, 4)))
	if v64 == int32(0) {
		v145 = v60
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v180 = v145
	goto L10
L17:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if v149 != 0 {
		v59 = v149
		v60 = v145
		goto L15
	} else {
		goto L38
	}
L18:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 476, 4)))
	if v67 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 527, 1))))
	if v68&int32(1) == int32(0) {
		v145 = v60
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v73 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L21
L23:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v60<<(uint(int32(2))%32))), 0, 4))) = v59
	v145 = v60 + int32(1)
	goto L17
L24:
	;
	if v64 != v73 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v80 = v73
	goto L28
L26:
	;
	v95 = v73
	v99 = v53
	goto L27
L27:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	switch v101 - int32(1) {
	case 0, 2:
		goto L33
	default:
		v109 = v95
		goto L32
	}
L28:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	if v86 == int32(0) {
		goto L23
	} else {
		goto L30
	}
L29:
	;
	v95 = v86
	v99 = v80 + int32(8)
	goto L27
L30:
	;
	if v64 != v86 {
		v80 = v86
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v111 = F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m, l1, v110, v109)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v104 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 148, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 148, 4))) = v104
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v109 = v108
	goto L32
L34:
	;
	return int32(0)
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 340, 4)))
	v120 = m.T0[v119].(func(*base.Module, int32, int32) int32)(m, v116, int32(48))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	F__Z18close_thread_tableP3THDPP5TABLE(m, l1, v99)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L23
L38:
	;
	goto L16
L39:
	;
	v157 = v150
	v159 = int32(0)
	goto L40
L40:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 148, 4)))
	if v163 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v180 = v173
	goto L10
L42:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v159<<(uint(int32(2))%32))), 0, 4))) = v157
	v173 = v159 + int32(1)
	goto L44
L43:
	;
	v173 = v159
	goto L44
L44:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4)))
	if v174 != 0 {
		v157 = v174
		v159 = v173
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	v192 = v12 - (v180<<(uint(int32(2))%32)+int32(15))&int32(-16)
	m.G0 = v192
	v194 = int32(0)
	v198 = v194
	v200 = v194
	goto L47
L47:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v198)), 0, 4)))
	v210 = F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m, l1, v207, v12+int32(12))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L34
	} else {
		goto L49
	}
L48:
	;
	v224 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10452, 1))) = uint8(v224)
	v229 = F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m, l1, v192, v180, int32(18539))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L34
	} else {
		goto L52
	}
L49:
	;
	if v210 != 0 {
		goto L8
	} else {
		goto L50
	}
L50:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v192)), 0, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 148, 4))) = v207
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 148, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 552, 4))) = v217
	v222 = v200 + int32(1)
	if v180 != v222 {
		v198 = v198 + int32(4)
		v200 = v222
		goto L47
	} else {
		goto L51
	}
L51:
	;
	goto L48
L52:
	;
	v231 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10452, 1))) = uint8(v231)
	if v229 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = v235
	goto L9
L54:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v235 = F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m, v233, v229, int32(0))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L34
	} else {
		goto L57
	}
L55:
	;
	v238 = int32(0)
	goto L56
L56:
	;
	F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m, l0, l1, v238, v180)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L34
	} else {
		goto L59
	}
L57:
	;
	if v235 != 0 {
		goto L53
	} else {
		goto L58
	}
L58:
	;
	v238 = v229
	goto L56
L59:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v241 != 0 {
		v265 = v224
		goto L7
	} else {
		goto L60
	}
L60:
	;
	v243 = int32(0)
	F_my_error(m, int32(1213), v243, v243)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L34
	} else {
		goto L61
	}
L61:
	;
	v265 = v224
	goto L7
L62:
	;
	v265 = int32(1)
	goto L7
}
func F__ZN18Locked_tables_list19unlock_locked_tableEP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v5 != int32(1) {
		return
	} else {
		if l2 != 0 {
			F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket(m, l1+int32(296), l2)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
				if v13 != 0 {
					return
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
					if v14 != int32(1) {
						return
					} else {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						if v17 != 0 {
							v21 = v17
							for {
								v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
								if v22 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4))) = int32(0)
								} else {
								}
								v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
								if v25 != 0 {
									v21 = v25
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
						if v37 != int32(1) {
						} else {
							v41 = l1 + int32(296)
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 92, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 92, 4))) = v43
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4))) = v42
							v47 = l1 + int32(388)
							v49 = l1 + int32(384)
							if v42 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v49
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v52 = v51
							} else {
								v52 = v43
							}
							if v52 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = v47
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								if v56 == int32(0) {
								} else {
									v60 = v56
									for {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
										if v66 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4))) = v65
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v66
										v70 = v60 + int32(12)
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v71
										if v71 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v70
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v60
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = v49
										if v66 != 0 {
											v60 = v66
											continue
										} else {
											break
										}
										break
									}
								}
							}
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(9940))), 4, 4)))
							if v84 != 0 {
								F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v84)
								mBase = m.M
							} else {
							}
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
							if v88 != 0 {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
								if v90 != 0 {
									v98 = int32(0)
									for {
										v101 = F_my_hash_element(m, l1+int32(7204), v98)
										mBase = m.M
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
										if v102 == int32(0) {
										} else {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 664, 4)))
											if v105 == int32(0) {
											} else {
												F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v105)
												mBase = m.M
											}
										}
										v111 = v98 + int32(1)
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
										if base.Ui32(v111) < base.Ui32(v112) {
											v98 = v111
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
							} else {
							}
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
							if v126 == int32(0) {
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
								if v130 != 0 {
									v138 = int32(0)
									for {
										v141 = F_my_hash_element(m, l1+int32(7268), v138)
										mBase = m.M
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
										F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v142)
										mBase = m.M
										v145 = v138 + int32(1)
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
										if base.Ui32(v145) < base.Ui32(v146) {
											v138 = v145
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4))) = int32(0)
						v162 = F__Z19close_thread_tablesP3THD(m, l1)
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
							return
						} else {
							F_free_root(m, l0, int32(0))
							mBase = m.M
							v166 = m.ExcPending
							if v166 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l0 + int32(36)
								v170 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v170
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v170)
								return
							}
						}
					}
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
			if v13 != 0 {
				return
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
				if v14 != int32(1) {
					return
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if v17 != 0 {
						v21 = v17
						for {
							v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
							if v22 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4))) = int32(0)
							} else {
							}
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
							if v25 != 0 {
								v21 = v25
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
					if v37 != int32(1) {
					} else {
						v41 = l1 + int32(296)
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 92, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 92, 4))) = v43
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4))) = v42
						v47 = l1 + int32(388)
						v49 = l1 + int32(384)
						if v42 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v49
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v52 = v51
						} else {
							v52 = v43
						}
						if v52 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = v47
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							if v56 == int32(0) {
							} else {
								v60 = v56
								for {
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
									if v66 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4))) = v65
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v66
									v70 = v60 + int32(12)
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v71
									if v71 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v70
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v60
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = v49
									if v66 != 0 {
										v60 = v66
										continue
									} else {
										break
									}
									break
								}
							}
						}
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(9940))), 4, 4)))
						if v84 != 0 {
							F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v84)
							mBase = m.M
						} else {
						}
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
						if v88 != 0 {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
							if v90 != 0 {
								v98 = int32(0)
								for {
									v101 = F_my_hash_element(m, l1+int32(7204), v98)
									mBase = m.M
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
									if v102 == int32(0) {
									} else {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 664, 4)))
										if v105 == int32(0) {
										} else {
											F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v105)
											mBase = m.M
										}
									}
									v111 = v98 + int32(1)
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
									if base.Ui32(v111) < base.Ui32(v112) {
										v98 = v111
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
						} else {
						}
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
						if v126 == int32(0) {
						} else {
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
							if v130 != 0 {
								v138 = int32(0)
								for {
									v141 = F_my_hash_element(m, l1+int32(7268), v138)
									mBase = m.M
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
									F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v142)
									mBase = m.M
									v145 = v138 + int32(1)
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
									if base.Ui32(v145) < base.Ui32(v146) {
										v138 = v145
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4))) = int32(0)
					v162 = F__Z19close_thread_tablesP3THD(m, l1)
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
						return
					} else {
						F_free_root(m, l0, int32(0))
						mBase = m.M
						v166 = m.ExcPending
						if v166 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l0 + int32(36)
							v170 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v170
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v170)
							return
						}
					}
				}
			}
		}
	}
}

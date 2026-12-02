package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v10 = v6
		for {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
			if v13 == int32(0) {
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				if v16 != v7 {
				} else {
					v18 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 527, 1))) = uint8(v18)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v18)
				}
			}
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			if v22 != 0 {
				v10 = v22
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v28 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 527, 1))) = uint8(v28)
	return
}
func F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m, l1, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	if l3 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	v13 = l3
	goto L9
L7:
	;
	goto L8
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v31 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4)))
	v17 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4))) = v17
	F__Z18close_thread_tableP3THDPP5TABLE(m, l1, l1+int32(208))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v25 = v13 - int32(1)
	if v25 != 0 {
		v13 = v25
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v35 = v31
	goto L16
L14:
	;
	goto L15
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if v60 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
	if v37 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v41 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L20
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v54 != 0 {
		v35 = v54
		goto L16
	} else {
		goto L25
	}
L21:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v48 - int32(1)
	goto L20
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v43
	goto L21
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v43
	goto L21
L25:
	;
	goto L17
L26:
	;
	return
L27:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v63 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v65 = F__Z17ha_rollback_transP3THDb(m, l1, int32(0))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v68 = F__Z17ha_rollback_transP3THDb(m, l1, int32(1))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v70 != int32(1) {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v74 = l0 + int32(36)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v75 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v79 = v75
	goto L35
L33:
	;
	goto L34
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v95 != int32(1) {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 148, 4)))
	if v81 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 148, 4))) = int32(0)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v84 != 0 {
		v79 = v84
		goto L35
	} else {
		goto L40
	}
L40:
	;
	goto L36
L41:
	;
	v220 = F__Z19close_thread_tablesP3THD(m, l1)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L4
	} else {
		goto L81
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4))) = int32(0)
	goto L41
L43:
	;
	v99 = l1 + int32(296)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 92, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 92, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 88, 4))) = v100
	v105 = l1 + int32(388)
	v107 = l1 + int32(384)
	if v100 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4))) = v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v110 = v109
	goto L46
L45:
	;
	v110 = v101
	goto L46
L46:
	;
	if v110 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(9940))), 4, 4)))
	if v142 != 0 {
		goto L59
	} else {
		goto L60
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4))) = v105
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v114 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v118 = v114
	goto L50
L50:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
	if v124 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L47
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 4))) = v123
	goto L54
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v124
	v128 = v118 + int32(12)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v129
	if v129 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v128
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = v107
	if v124 != 0 {
		v118 = v124
		goto L50
	} else {
		goto L58
	}
L58:
	;
	goto L51
L59:
	;
	F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v142)
	mBase = m.M
	goto L61
L60:
	;
	goto L61
L61:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
	if v146 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
	if v148 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
	if v184 == int32(0) {
		goto L42
	} else {
		goto L74
	}
L65:
	;
	v156 = int32(0)
	goto L68
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v159 = F_my_hash_element(m, l1+int32(7204), v156)
	mBase = m.M
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v160 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	v169 = v156 + int32(1)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
	if base.Ui32(v169) < base.Ui32(v170) {
		v156 = v169
		goto L68
	} else {
		goto L73
	}
L71:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 664, 4)))
	if v163 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v163)
	mBase = m.M
	goto L70
L73:
	;
	goto L69
L74:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
	if v188 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v196 = int32(0)
	goto L78
L76:
	;
	goto L77
L77:
	;
	goto L42
L78:
	;
	v199 = F_my_hash_element(m, l1+int32(7268), v196)
	mBase = m.M
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v200)
	mBase = m.M
	v203 = v196 + int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
	if base.Ui32(v203) < base.Ui32(v204) {
		v196 = v203
		goto L78
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	goto L79
L81:
	;
	F_free_root(m, l0, int32(0))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L4
	} else {
		goto L82
	}
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v74
	v228 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v228
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v228)
	goto L26
}

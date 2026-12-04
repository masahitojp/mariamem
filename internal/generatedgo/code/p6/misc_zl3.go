package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL30fix_prepare_info_in_table_listP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = l1
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
	if v15 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 481, 1))))
	if v41&int32(4) != 0 {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
	if v18 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v20 = v10 + int32(56)
	v22 = v10 + int32(112)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v24 != int32(3) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN16Item_change_list35check_and_register_item_tree_changeEPP4ItemS2_P11st_mem_root(m, l0+int32(184), v22, v20, v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v31 = v15
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 392, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, v31, l0)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L12
	} else {
		goto L14
	}
L12:
	;
	return
L13:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v31 = v30
	goto L11
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v35
	goto L6
L15:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 244, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 180, 4)))
	if v45 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v58 != 0 {
		v10 = v58
		goto L4
	} else {
		goto L26
	}
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 324, 4)))
	F__ZL30fix_prepare_info_in_table_listP3THDP10TABLE_LIST(m, l0, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L12
	} else {
		goto L25
	}
L19:
	;
	v49 = v45 + int32(120)
	goto L21
L20:
	;
	v49 = v48
	goto L21
L21:
	;
	if v49 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v54 = int32(0)
	goto L18
L23:
	;
	goto L24
L24:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
	v54 = v53
	goto L18
L25:
	;
	goto L17
L26:
	;
	goto L5
}
func F__ZL30i_s_sys_tablespaces_fill_tableP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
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
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v13 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v215
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v16
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682909), v9)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v26 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v27 = int32(18741652)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4))) = v29 + int32(1)
	v34 = int32(18741656)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741656, 0, 4)))
	if v35 != v34 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	return int32(0)
L6:
	;
	v215 = v4
	goto L1
L7:
	;
	v201 = int32(18741652)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4))) = v203 - int32(1)
	v208 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v209 = F_thd_kill_level(m, l0)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L5
	} else {
		goto L65
	}
L8:
	;
	v40 = v35
	goto L11
L9:
	;
	v192 = v29
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4))) = v192
	v195 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v199 = F__ZL24i_s_sys_tablespaces_fillP3THDRK11fil_space_tP5TABLE(m, l0, v197, v198)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L5
	} else {
		goto L64
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	if v44 == int32(-2) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4)))
	v192 = v183 - int32(1)
	goto L10
L13:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v179 != int32(18741656) {
		v40 = v179
		goto L11
	} else {
		goto L63
	}
L14:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 122, 1))))
	if v47 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v49 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v40, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v49) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v54 = base.AtomicRmwAdd32(m, v40, int32(76), int32(1))
	v56 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L17
L17:
	;
	v58 = v40 + int32(80)
	v61 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v61 != int32(10) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v135 = F__ZL24i_s_sys_tablespaces_fillP3THDRK11fil_space_tP5TABLE(m, l0, v40-int32(16), v134)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L5
	} else {
		goto L45
	}
L20:
	;
	goto L18
L21:
	;
	goto L20
L22:
	;
	v66 = int32(-100)
	goto L23
L23:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v68 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v81 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v81 != int32(10) {
		goto L21
	} else {
		goto L31
	}
L25:
	;
	goto L24
L26:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v71 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v72 = base.AtomicFence(m)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v73 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v76 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v77 = base.AtomicFence(m)
	v79 = v66 + int32(2)
	if v79 != 0 {
		v66 = v79
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	goto L32
L32:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v88 = int32(2147483647)
	if v87&v88 != v88 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L21
L34:
	;
	v123 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v123 == int32(10) {
		goto L32
	} else {
		goto L44
	}
L35:
	;
	goto L36
L36:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v99 = base.AtomicRmwCmpxchg32(m, v58, int32(4), v95, v95+int32(1))
	if v95 != v99 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v101 = int32(-1)
	v103 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v87, v101)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	v106 = F___timedwait(m, v58, v101)
	mBase = m.M
	goto L39
L38:
	;
	goto L37
L39:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v114 = base.AtomicRmwCmpxchg32(m, v58, int32(4), v110, v110-int32(1))
	if v110 != v114 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if v106 == int32(0) {
		goto L34
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	if v106 != int32(27) {
		goto L21
	} else {
		goto L43
	}
L43:
	;
	goto L34
L44:
	;
	goto L33
L45:
	;
	goto L46
L46:
	;
	goto L50
L47:
	;
	v173 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v176 = base.AtomicRmwSub32(m, v40, int32(76), int32(1))
	if v135 != 0 {
		goto L7
	} else {
		goto L62
	}
L49:
	;
	goto L47
L50:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v148 = int32(1)
	v152 = v147 & int32(2147483647)
	if v152 != v148 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v159 != 0 {
		goto L59
	} else {
		goto L60
	}
L52:
	;
	v155 = v147 - v148
	goto L54
L53:
	;
	v155 = int32(0)
	goto L54
L54:
	;
	if v152 != int32(2147483647) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v159 = v155
	goto L57
L56:
	;
	v159 = int32(0)
	goto L57
L57:
	;
	v161 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v147, v159)
	if v161 != v147 {
		goto L50
	} else {
		goto L58
	}
L58:
	;
	goto L51
L59:
	;
	goto L49
L60:
	;
	v163 = int32(0)
	if base.B2i32(v146 == v163)&base.B2i32(v163 <= v147) != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	F___wasilibc_futex_wake_wasix(m, v58, v152)
	mBase = m.M
	goto L59
L62:
	;
	goto L13
L63:
	;
	goto L12
L64:
	;
	v215 = v199
	goto L1
L65:
	;
	v215 = base.B2i32(v209 == int32(0))
	goto L1
}
func F__ZL30innodb_encrypt_tables_validateP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746672, 0, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v31 = int32(1)
			return v31
		} else {
			v13 = int32(0)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if v14 == v13 {
				v31 = v13
				return v31
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
				v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, int32(1))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v20 != int32(-1) {
						v31 = v13
						return v31
					} else {
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(138), int32(8648120), int32(0))
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v31 = int32(1)
							return v31
						}
					}
				}
			}
		}
	}
}
func F__ZL30lock_rec_other_has_conflictingjRK11hash_cell_t9page_id_tmPK5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int64
	_ = v182
	var v185 int32
	_ = v185
	var v198 int32
	_ = v198
	var v202 int64
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	v7 = int32(0)
	if l4 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v219
	return
L2:
	;
	v98 = l1 & int32(512)
	v100 = l1 & int32(2048)
	if v100 != 0 {
		goto L26
	} else {
		goto L27
	}
L3:
	;
	if l2 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	if l2 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	v218 = v7
	v219 = v7
	goto L1
L7:
	;
	goto L8
L8:
	;
	v22 = l2
	goto L9
L9:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8)))
	if v35 != l3 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v218 = v7
	v219 = v7
	goto L1
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	if v45 != 0 {
		v22 = v45
		goto L9
	} else {
		goto L15
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
	if base.Ui32(v37) < base.Ui32(int32(2)) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 1))))
	if v40&int32(2) == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v84 = v22
	v91 = v7
	goto L2
L15:
	;
	goto L10
L16:
	;
	v218 = v7
	v219 = v7
	goto L1
L17:
	;
	goto L18
L18:
	;
	v50 = int32(3)
	v60 = l2
	goto L19
L19:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 40, 8)))
	if v73 != l3 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v218 = int32(0)
	v219 = v7
	goto L1
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v80 != 0 {
		v60 = v80
		goto L19
	} else {
		goto L25
	}
L22:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 48, 4)))
	if base.Ui32(v75) <= base.Ui32(l4) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(base.Ui32(l4)>>(uint(v50)%32)))), 64, 1))))
	if int32(1)<<(uint(l4&int32(7))%32)&v78 != 0 {
		v84 = v60
		v91 = base.B2i32(l1&int32(519) == v50)
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L21
L25:
	;
	goto L20
L26:
	;
	v112 = int32(7)
	v121 = int32(0)
	v124 = v121
	v125 = v84
	v129 = v121
	v135 = v7
	goto L29
L27:
	;
	if int32(base.Ui32(v98)>>(uint(int32(9))%32))|base.B2i32(l4 == int32(1)) == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v218 = int32(0)
	v219 = v7
	goto L1
L29:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v139 = base.B2i32(v138 == l5)
	if v91&v139 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v218 = int32(0)
	v219 = v125
	goto L1
L31:
	;
	goto L30
L32:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 40, 8)))
	v185 = v125
	goto L57
L33:
	;
	v178 = v174
	v179 = v175
	v181 = int32(1)
	goto L32
L34:
	;
	if v138 == l5 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 56, 4)))
	if v143&int32(774) != int32(2) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v174 = v125
	v175 = v129
	goto L33
L37:
	;
	v178 = v125
	v179 = v129
	v181 = v135
	goto L32
L38:
	;
	goto L39
L39:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 56, 4)))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v112*int32(5)+int32(16874704)+v148&int32(7))), 0, 1))))
	if v152 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v178 = v125
	v179 = v129
	v181 = v135
	goto L32
L41:
	;
	goto L42
L42:
	;
	if v100 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if v148&int32(2048) != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	if v148&int32(512) == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v178 = v125
	v179 = v129
	v181 = v135
	goto L32
L46:
	;
	v178 = v125
	v179 = v129
	v181 = v135
	goto L32
L47:
	;
	goto L48
L48:
	;
	if int32(base.Ui32(v148&int32(1024))>>(uint(int32(10))%32))&base.B2i32(v98 != int32(0)) != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v178 = v125
	v179 = v129
	v181 = v135
	goto L32
L50:
	;
	goto L51
L51:
	;
	if v91&v135 == int32(0) {
		goto L31
	} else {
		goto L52
	}
L52:
	;
	if v148&int32(25344) != int32(256) {
		goto L31
	} else {
		goto L53
	}
L53:
	;
	if v129 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v173 = v129
	goto L56
L55:
	;
	v173 = v124
	goto L56
L56:
	;
	v174 = v124
	v175 = v173
	goto L33
L57:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
	if v198 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v124 = v178
	v125 = v198
	v129 = v179
	v135 = v181
	goto L29
L59:
	;
	v218 = v179
	v219 = int32(0)
	goto L1
L60:
	;
	goto L61
L61:
	;
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 40, 8)))
	if v202 != v182 {
		v185 = v198
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 48, 4)))
	if base.Ui32(v204) <= base.Ui32(l4) {
		v185 = v198
		goto L57
	} else {
		goto L63
	}
L63:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(base.Ui32(l4)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l4&v112)%32)&v207 == int32(0) {
		v185 = v198
		goto L57
	} else {
		goto L64
	}
L64:
	;
	goto L58
}
func F__ZL30mach_u64_write_much_compressedPhy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v7 int64
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	v2 = l1
	v7 = int64(base.Ui64(v2) >> (uint(int64(32)) % 64))
	if v7 == int64(0) {
		if base.Ui64(v2) <= base.Ui64(int64(127)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v2)
			return int32(1)
		} else {
			v15 = base.I32_wrap_i64(v2)
			if base.Ui64(v2) <= base.Ui64(int64(16383)) {
				v18 = int32(8)
				v26 = v15<<(uint(v18)%32) | int32(base.Ui32((v15|int32(32768))&int32(65280))>>(uint(v18)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v26)
				return int32(2)
			} else {
				if base.Ui64(v2) <= base.Ui64(int64(2097151)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v2)
					v33 = int32(65280)
					v35 = int32(8)
					v43 = v15&v33 | int32(base.Ui32((int32(base.Ui32(v15)>>(uint(v35)%32))|int32(49152))&v33)>>(uint(v35)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v43)
					return int32(3)
				} else {
					if base.Ui64(v2) <= base.Ui64(int64(268435455)) {
						v50 = v15 | int32(-536870912)
						v56 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v50^base.I32_rotr(v50, int32(16)))&int32(-16711936))>>(uint(v56)%32)) ^ base.I32_rotr(v50, v56)
						return int32(4)
					} else {
						v64 = int32(240)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v64)
						v71 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 4))) = int32(base.Ui32((v15^base.I32_rotr(v15, int32(16)))&int32(-16711936))>>(uint(v71)%32)) ^ base.I32_rotr(v15, v71)
						return int32(5)
					}
				}
			}
		}
	} else {
		v79 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v79)
		if base.Ui64(v2) <= base.Ui64(int64(549755813887)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v7)
			v147 = int32(2)
		} else {
			v85 = base.I32_wrap_i64(v7)
			if base.Ui64(v2) <= base.Ui64(int64(70368744177663)) {
				v88 = int32(8)
				v96 = v85<<(uint(v88)%32) | int32(base.Ui32((v85|int32(32768))&int32(65280))>>(uint(v88)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v96)
				v147 = int32(3)
			} else {
				if base.Ui64(v2) <= base.Ui64(int64(9007199254740991)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v7)
					v104 = base.I32_wrap_i64(int64(base.Ui64(v2) >> (uint(int64(40)) % 64)))
					v105 = int32(8)
					v113 = v104<<(uint(v105)%32) | int32(base.Ui32((v104|int32(49152))&int32(65280))>>(uint(v105)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v113)
					v147 = int32(4)
				} else {
					if base.Ui64(v2) <= base.Ui64(int64(1152921504606846975)) {
						v119 = v85 | int32(-536870912)
						v125 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 4))) = int32(base.Ui32((v119^base.I32_rotr(v119, int32(16)))&int32(-16711936))>>(uint(v125)%32)) ^ base.I32_rotr(v119, v125)
						v147 = int32(5)
					} else {
						v132 = int32(240)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v132)
						v139 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 4))) = int32(base.Ui32((v85^base.I32_rotr(v85, int32(16)))&int32(-16711936))>>(uint(v139)%32)) ^ base.I32_rotr(v85, v139)
						v147 = int32(6)
					}
				}
			}
		}
		v148 = v147 + l0
		v149 = base.I32_wrap_i64(v2)
		if base.Ui32(v149) <= base.Ui32(int32(127)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v2)
			return v147 + int32(1)
		} else {
			if base.Ui32(v149) <= base.Ui32(int32(16383)) {
				v158 = int32(8)
				v166 = v149<<(uint(v158)%32) | int32(base.Ui32((v149|int32(32768))&int32(65280))>>(uint(v158)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))) = uint16(v166)
				return v147 + int32(2)
			} else {
				if base.Ui32(v149) <= base.Ui32(int32(2097151)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2, 1))) = uint8(v2)
					v174 = int32(65280)
					v176 = int32(8)
					v184 = v149&v174 | int32(base.Ui32((int32(base.Ui32(v149)>>(uint(v176)%32))|int32(49152))&v174)>>(uint(v176)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))) = uint16(v184)
					return v147 + int32(3)
				} else {
					if base.Ui32(v149) <= base.Ui32(int32(268435455)) {
						v192 = v149 | int32(-536870912)
						v198 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(base.Ui32((v192^base.I32_rotr(v192, int32(16)))&int32(-16711936))>>(uint(v198)%32)) ^ base.I32_rotr(v192, v198)
						return v147 + int32(4)
					} else {
						v207 = int32(240)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v207)
						v214 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 4))) = int32(base.Ui32((v149^base.I32_rotr(v149, int32(16)))&int32(-16711936))>>(uint(v214)%32)) ^ base.I32_rotr(v149, v214)
						return v147 + int32(5)
					}
				}
			}
		}
	}
}
func F__ZL30rec_init_offsets_comp_ordinaryILb0ELb1EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h uint64
	_, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v102 int32
	_ = v102
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v229, v229__h uint64
	_, _ = v229, v229__h
	var v232, v232__h uint64
	_, _ = v232, v232__h
	var v235, v235__h uint64
	_, _ = v235, v235__h
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v246 int32
	_ = v246
	var v249, v249__h uint64
	_, _ = v249, v249__h
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v331 int32
	_ = v331
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417, v417__h uint64
	_, _ = v417, v417__h
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v445, v445__h uint64
	_, _ = v445, v445__h
	var v448, v448__h uint64
	_, _ = v448, v448__h
	var v451, v451__h uint64
	_, _ = v451, v451__h
	var v458, v458__h uint64
	_, _ = v458, v458__h
	var v462 int32
	_ = v462
	var v465, v465__h uint64
	_, _ = v465, v465__h
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v543 int32
	_ = v543
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v718 int32
	_ = v718
	var v725 int32
	_ = v725
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v801 int32
	_ = v801
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v27 = int32(base.Ui32(v25) >> (uint(int32(20)) % 32))
	if l3 != v27&int32(1023) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l5&int32(1) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v40 = int32(1023)
	v41 = int32(base.Ui32(v37)>>(uint(int32(10))%32)) & v40
	v43 = v37 & v40
	if base.Ui32(l3) < base.Ui32(v43) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	if (v25^v27)&int32(1023) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L5:
	;
	v331 = v146
	goto L1
L6:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v46 = v43 - l3
	if base.Ui32(int32(5)) <= base.Ui32(v46) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v146 = v41
	goto L8
L8:
	;
	goto L5
L9:
	;
	v56 = v46 & int32(3)
	if v56 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v112 = l3
	v113 = v41
	goto L11
L11:
	;
	v123 = v45 + v112*int32(12)
	v125 = v113
	v126 = v43 - v112
	goto L18
L12:
	;
	v58 = v56
	goto L14
L13:
	;
	v58 = int32(4)
	goto L14
L14:
	;
	v63 = v45 + l3*int32(12)
	v65 = v58 + l3 - v43
	v67, v67__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v41)
	goto L15
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(24))), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(12))), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v81 = int32(0)
	v98, v98__h = base.Simd_p_fx181(m, v80, v79, v76, v73, v67, v67__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v102 = v65 + int32(4)
	if v102 != 0 {
		v63 = v63 + int32(48)
		v65 = v102
		v67, v67__h = v98, v98__h
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v105, v105__h = base.Simd_p_fx96(m, v98, v98__h)
	v112 = l3 + (v46 - v58)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v105, v105__h)
	v113 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	goto L11
L17:
	;
	goto L16
L18:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v135 = int32(1)
	v139 = v125 + int32(base.Ui32(v132)>>(uint(int32(8))%32))&v135 - v135
	v143 = v126 - v135
	if v143 != 0 {
		v123 = v123 + int32(12)
		v125 = v139
		v126 = v143
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v146 = v139
	goto L8
L20:
	;
	goto L19
L21:
	;
	v331 = int32(base.Ui32(v25)>>(uint(int32(10))%32)) & int32(1023)
	goto L1
L22:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v157&int32(64) == int32(0) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v168 = int32(1023)
	v169 = int32(base.Ui32(v25)>>(uint(int32(10))%32)) & v168
	v171 = v25 & v168
	if base.Ui32(v171) <= base.Ui32(l3) {
		v331 = v169
		goto L1
	} else {
		goto L27
	}
L25:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 64, 4)))
	if v163 == int32(0) {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v174 = v171 - l3
	if base.Ui32(v174) < base.Ui32(int32(5)) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v289 = v173 + v264*int32(12)
	v290 = v262
	v291 = v171 - v264
	goto L38
L29:
	;
	v262 = v169
	v264 = l3
	goto L28
L30:
	;
	goto L31
L31:
	;
	v184 = v174 & int32(3)
	if v184 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v186 = v184
	goto L34
L33:
	;
	v186 = int32(4)
	goto L34
L34:
	;
	v197 = v186 + l3 - v171
	v198 = v173 + l3*int32(12)
	v201, v201__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v169)
	goto L35
L35:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(36))), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(24))), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(12))), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v225 = int32(0)
	v242, v242__h = base.Simd_p_fx181(m, v224, v223, v220, v217, v201, v201__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v246 = v197 + int32(4)
	if v246 != 0 {
		v197 = v246
		v198 = v198 + int32(48)
		v201, v201__h = v242, v242__h
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v249, v249__h = base.Simd_p_fx96(m, v242, v242__h)
	__sv2, __sv2__h = base.Simd_p_fx97(m, v249, v249__h)
	v262 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
	v264 = l3 + (v174 - v186)
	goto L28
L37:
	;
	goto L36
L38:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v311 = int32(1)
	v315 = v290 + int32(base.Ui32(v308)>>(uint(int32(8))%32))&v311 - v311
	v319 = v291 - v311
	if v319 != 0 {
		v289 = v289 + int32(12)
		v290 = v315
		v291 = v319
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v331 = v315
	goto L1
L40:
	;
	goto L39
L41:
	;
	v586 = int32(1)
	v587 = v585 - v586
	v590 = int32(3)
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v601 = int32(0)
	v608 = l4 - l3<<(uint(v590)%32)
	v611 = v601
	v612 = l2 + int32(6)
	v613 = v601
	v614 = v601
	v616 = v587 - int32(base.Ui32(v568+int32(7))>>(uint(v590)%32))
	v619 = v586
	v620 = int32(0)
	v622 = v587
	goto L64
L42:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 36, 4)))
	v566 = v353 ^ int32(1)
	v568 = v331
	v574 = l3
	v585 = l0
	goto L41
L43:
	;
	goto L44
L44:
	;
	v359 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(1))), 0, 1))))
	v361 = v359 & int32(255)
	if v359 < int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(2))), 0, 1))))
	v373 = v361&int32(127) | v369<<(uint(int32(7))%32)
	v374 = int32(-2)
	goto L47
L46:
	;
	v373 = v361
	v374 = int32(-1)
	goto L47
L47:
	;
	v375 = int32(1)
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v379 = int32(1023)
	v380 = int32(base.Ui32(v376)>>(uint(int32(10))%32)) & v379
	v381 = l3 + v373
	v383 = v381 + v375
	v385 = v376 & v379
	if base.Ui32(v383) < base.Ui32(v385) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v390 = v385 + (v381 ^ int32(-1))
	if base.Ui32(v390) < base.Ui32(int32(5)) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v543 = v380
	goto L50
L50:
	;
	v566 = v375
	v568 = v543
	v574 = v383
	v585 = l0 + v374
	goto L41
L51:
	;
	v505 = v387 + v482*int32(12)
	v506 = v478
	v507 = v385 - v482
	goto L61
L52:
	;
	v478 = v380
	v482 = v383
	goto L51
L53:
	;
	goto L54
L54:
	;
	v402 = v390 & int32(3)
	if v402 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v404 = v402
	goto L57
L56:
	;
	v404 = int32(4)
	goto L57
L57:
	;
	v405 = v390 - v404
	v413 = v405
	v414 = v381*int32(12) + v387 + int32(48)
	v417, v417__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v380)
	goto L58
L58:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414-int32(12))), 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414-int32(24))), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414-int32(36))), 0, 4)))
	v441 = int32(0)
	v458, v458__h = base.Simd_p_fx181(m, v440, v437, v434, v431, v417, v417__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v462 = v413 - int32(4)
	if v462 != 0 {
		v413 = v462
		v414 = v414 + int32(48)
		v417, v417__h = v458, v458__h
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v465, v465__h = base.Simd_p_fx96(m, v458, v458__h)
	__sv3, __sv3__h = base.Simd_p_fx97(m, v465, v465__h)
	v478 = base.Simd_p_i32x4_extract_lane(__sv3, __sv3__h, int32(0))
	v482 = v383 + v405
	goto L51
L60:
	;
	goto L59
L61:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 4)))
	v527 = int32(1)
	v531 = v506 + int32(base.Ui32(v524)>>(uint(int32(8))%32))&v527 - v527
	v535 = v507 - v527
	if v535 != 0 {
		v505 = v505 + int32(12)
		v506 = v531
		v507 = v535
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v543 = v531
	goto L50
L63:
	;
	goto L62
L64:
	;
	if base.Ui32(v574) <= base.Ui32(v611) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	v801 = v778 | (v775 ^ int32(-1) + l0) | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v801)
	return
L66:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 2))) = uint16(v773)
	v793 = v611 + int32(1)
	v794 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v793) < base.Ui32(v794) {
		v608 = v608 + int32(8)
		v611 = v793
		v612 = v612 + int32(2)
		v613 = v613 + int32(12)
		v614 = v774
		v616 = v775
		v619 = v777
		v620 = v778
		v622 = v780
		goto L64
	} else {
		goto L104
	}
L67:
	;
	if l4 != 0 {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L69
L69:
	;
	v647 = v613 + v598
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 0, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 4)))
	if v649&int32(256) != 0 {
		v670 = v619
		v671 = v622
		goto L76
	} else {
		goto L77
	}
L70:
	;
	v773 = v614 | int32(-16384)
	v774 = v614
	v775 = v616
	v777 = v619
	v778 = v620 | int32(8192)
	v780 = v622
	goto L66
L71:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4)))
	if v630 != 0 {
		goto L70
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+v613)), 0, 4)))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 12, 4)))
	if v638 != 0 {
		goto L70
	} else {
		goto L75
	}
L74:
	;
	v773 = v614&int32(16383) | int32(-32768)
	v774 = v614
	v775 = v616
	v777 = v619
	v778 = v620
	v780 = v622
	goto L66
L75:
	;
	v773 = v614&int32(16383) | int32(-32768)
	v774 = v614
	v775 = v616
	v777 = v619
	v778 = v620
	v780 = v622
	goto L66
L76:
	;
	v674 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647+int32(8))), 0, 2))))
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647+int32(10))), 0, 1))))
	v680 = v674 | v677<<(uint(int32(16))%32)
	if v680&int32(4190208) == int32(0) {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	if v619&int32(255) != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v657 = v622
	v658 = v619
	goto L80
L79:
	;
	v654 = int32(1)
	v657 = v622 - v654
	v658 = v654
	goto L80
L80:
	;
	v660 = v658 << (uint(int32(1)) % 32)
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
	if v658&v661 == int32(0) {
		v670 = v660
		v671 = v657
		goto L76
	} else {
		goto L81
	}
L81:
	;
	v773 = v614&int32(16383) | int32(-32768)
	v774 = v614
	v775 = v616
	v777 = v660
	v778 = v620
	v780 = v657
	goto L66
L82:
	;
	v772 = v614 + v766
	v773 = v772
	v774 = v772
	v775 = v765
	v777 = v670
	v778 = v620
	v780 = v671
	goto L66
L83:
	;
	v765 = v616
	v766 = int32(base.Ui32(v680)>>(uint(int32(12))%32)) & int32(1023)
	goto L82
L84:
	;
	v731 = v616 - int32(1)
	v732 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 1))))
	v734 = v732 & int32(255)
	if int32(0) <= v732 {
		v765 = v731
		v766 = v734
		goto L82
	} else {
		goto L101
	}
L85:
	;
	if v566&v586 == int32(0) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648+int32(4))), 0, 4)))
	v691 = v689 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v691) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v697 != 0 {
		goto L83
	} else {
		goto L100
	}
L88:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L98
	} else {
		goto L99
	}
L89:
	;
	v697 = int32(base.Ui32(v689)>>(uint(int32(8))%32)) & int32(65535)
	v699 = int32(1) << (uint(v691) % 32)
	if v699&int32(1868) != 0 {
		goto L87
	} else {
		goto L90
	}
L90:
	;
	if v699&int32(22578) != 0 {
		goto L84
	} else {
		goto L91
	}
L91:
	;
	if v691 != int32(13) {
		goto L88
	} else {
		goto L92
	}
L92:
	;
	if v697 == int32(0) {
		goto L84
	} else {
		goto L93
	}
L93:
	;
	if v649&int32(1024) != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v718 = int32(0)
	goto L96
L95:
	;
	v718 = (int32(base.Ui32(v689)>>(uint(int32(24))%32)) ^ int32(base.Ui32(v689)>>(uint(int32(27))%32))) & int32(7)
	goto L96
L96:
	;
	if v718 != 0 {
		goto L84
	} else {
		goto L97
	}
L97:
	;
	goto L83
L98:
	;
	return
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L100:
	;
	goto L84
L101:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 4, 4)))
	if v737&int32(16711680) != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v744 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 1))))
	v746 = v734 << (uint(int32(8)) % 32)
	v750 = v744 | v746&int32(16128) + v614
	v752 = v746 & int32(16384)
	v773 = v750 | v752
	v774 = v750
	v775 = v616 - int32(2)
	v777 = v670
	v778 = v752 | v620
	v780 = v671
	goto L66
L103:
	;
	switch v737&int32(255) - int32(5) {
	case 0, 9:
		goto L102
	default:
		v765 = v731
		v766 = v734
		goto L82
	}
L104:
	;
	goto L65
}
func F__ZL30sel_restore_position_for_mysqlPb14btr_latch_modeP10btr_pcur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	v10 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, l1, int32(1), l3)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(base.B2i32(v10 == int32(0)))
		v17 = int32(1)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		switch v18 - v17 {
		case 0:
			v21 = int32(0)
			v22 = base.B2i32(v10 != v21)
			if l2 == v21 {
				v269 = v22
				return v269
			} else {
				if v22 == int32(0) {
					v269 = v22
					return v269
				} else {
					v27 = int32(1)
					if v10 == v27 {
						v269 = v27
						return v269
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
						v96 = v27
						v97 = v36
						v98 = v31 + int32(65535)
						v99 = v31
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
						if v97&v98&int32(65531) == int32(112) {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 168, 4)))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
							if v110 == int32(-1) {
								v269 = int32(1)
								return v269
							} else {
								v114 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l1, l3, int32(0))
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									return int32(0)
								} else {
									if v114 == int32(0) {
										v172 = int32(1)
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
										v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v178&v172-int32(6))), 0, 1))))
										if v184&int32(16) == int32(0) {
											v269 = v172
											return v269
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
											v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
											if v175&(v192-int32(1))&int32(65531) == int32(112) {
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 168, 4)))
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
												if v202 == int32(-1) {
													v269 = v172
													return v269
												} else {
													v206 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l1, l3, int32(0))
													mBase = m.M
													v207 = m.ExcPending
													if v207 != 0 {
														return int32(0)
													} else {
														return int32(1)
													}
												}
											} else {
												v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(2))), 0, 2))))
												v213 = int32(8)
												v219 = (v212<<(uint(v213)%32) | int32(base.Ui32(v212)>>(uint(v213)%32))) & int32(65535)
												v223 = int32(0)
												v225 = (v223 - v192) & v175
												v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 42, 1))))
												if v226 < v223 {
													v229 = int32(0)
													if v212 == v229 {
														v258 = v229
													} else {
														v237 = (v192 - int32(1)) & (v219 + v175)
														v238 = int32(112)
														if base.Ui32(v237) < base.Ui32(v238) {
															v258 = int32(0)
														} else {
															v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
															v246 = int32(8)
															if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																v254 = v237 + v225
															} else {
																v254 = int32(0)
															}
															v258 = v254
														}
													}
												} else {
													v237 = v219
													v238 = int32(116)
													if base.Ui32(v237) < base.Ui32(v238) {
														v258 = int32(0)
													} else {
														v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
														v246 = int32(8)
														if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
															v254 = v237 + v225
														} else {
															v254 = int32(0)
														}
														v258 = v254
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v258
												return int32(1)
											}
										}
									} else {
										v269 = v96
										return v269
									}
								}
							}
						} else {
							v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(2))), 0, 2))))
							v121 = int32(8)
							v127 = (v120<<(uint(v121)%32) | int32(base.Ui32(v120)>>(uint(v121)%32))) & int32(65535)
							v129 = int32(0)
							v131 = v97 & (v129 - v99)
							v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 42, 1))))
							if v132 < v129 {
								if v120 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
									v269 = int32(1)
									return v269
								} else {
									v142 = (v99 - int32(1)) & (v127 + v97)
									v143 = int32(112)
									if base.Ui32(v142) < base.Ui32(v143) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
										v269 = int32(1)
										return v269
									} else {
										v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(40))), 0, 2))))
										v148 = int32(8)
										if base.Ui32(v142) <= base.Ui32((v147<<(uint(v148)%32)|int32(base.Ui32(v147)>>(uint(v148)%32)))&int32(65535)) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v142 + v131
											v172 = int32(1)
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
											v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v178&v172-int32(6))), 0, 1))))
											if v184&int32(16) == int32(0) {
												v269 = v172
												return v269
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
												v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
												if v175&(v192-int32(1))&int32(65531) == int32(112) {
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
													v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 168, 4)))
													v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
													if v202 == int32(-1) {
														v269 = v172
														return v269
													} else {
														v206 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l1, l3, int32(0))
														mBase = m.M
														v207 = m.ExcPending
														if v207 != 0 {
															return int32(0)
														} else {
															return int32(1)
														}
													}
												} else {
													v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(2))), 0, 2))))
													v213 = int32(8)
													v219 = (v212<<(uint(v213)%32) | int32(base.Ui32(v212)>>(uint(v213)%32))) & int32(65535)
													v223 = int32(0)
													v225 = (v223 - v192) & v175
													v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 42, 1))))
													if v226 < v223 {
														v229 = int32(0)
														if v212 == v229 {
															v258 = v229
														} else {
															v237 = (v192 - int32(1)) & (v219 + v175)
															v238 = int32(112)
															if base.Ui32(v237) < base.Ui32(v238) {
																v258 = int32(0)
															} else {
																v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
																v246 = int32(8)
																if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																	v254 = v237 + v225
																} else {
																	v254 = int32(0)
																}
																v258 = v254
															}
														}
													} else {
														v237 = v219
														v238 = int32(116)
														if base.Ui32(v237) < base.Ui32(v238) {
															v258 = int32(0)
														} else {
															v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
															v246 = int32(8)
															if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																v254 = v237 + v225
															} else {
																v254 = int32(0)
															}
															v258 = v254
														}
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v258
													return int32(1)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
											v269 = int32(1)
											return v269
										}
									}
								}
							} else {
								v142 = v127
								v143 = int32(116)
								if base.Ui32(v142) < base.Ui32(v143) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
									v269 = int32(1)
									return v269
								} else {
									v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(40))), 0, 2))))
									v148 = int32(8)
									if base.Ui32(v142) <= base.Ui32((v147<<(uint(v148)%32)|int32(base.Ui32(v147)>>(uint(v148)%32)))&int32(65535)) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v142 + v131
										v172 = int32(1)
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
										v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v178&v172-int32(6))), 0, 1))))
										if v184&int32(16) == int32(0) {
											v269 = v172
											return v269
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
											v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
											if v175&(v192-int32(1))&int32(65531) == int32(112) {
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 168, 4)))
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
												if v202 == int32(-1) {
													v269 = v172
													return v269
												} else {
													v206 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l1, l3, int32(0))
													mBase = m.M
													v207 = m.ExcPending
													if v207 != 0 {
														return int32(0)
													} else {
														return int32(1)
													}
												}
											} else {
												v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(2))), 0, 2))))
												v213 = int32(8)
												v219 = (v212<<(uint(v213)%32) | int32(base.Ui32(v212)>>(uint(v213)%32))) & int32(65535)
												v223 = int32(0)
												v225 = (v223 - v192) & v175
												v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 42, 1))))
												if v226 < v223 {
													v229 = int32(0)
													if v212 == v229 {
														v258 = v229
													} else {
														v237 = (v192 - int32(1)) & (v219 + v175)
														v238 = int32(112)
														if base.Ui32(v237) < base.Ui32(v238) {
															v258 = int32(0)
														} else {
															v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
															v246 = int32(8)
															if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																v254 = v237 + v225
															} else {
																v254 = int32(0)
															}
															v258 = v254
														}
													}
												} else {
													v237 = v219
													v238 = int32(116)
													if base.Ui32(v237) < base.Ui32(v238) {
														v258 = int32(0)
													} else {
														v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
														v246 = int32(8)
														if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
															v254 = v237 + v225
														} else {
															v254 = int32(0)
														}
														v258 = v254
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v258
												return int32(1)
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
										v269 = int32(1)
										return v269
									}
								}
							}
						}
					}
				}
			}
		case 1:
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
			switch v39 - int32(2) {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = int32(3)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				if v44 == int32(2) {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					v70 = int32(65535)
					v72 = v67 & (v69 + v70)
					switch v72&v70 - int32(99) {
					case 0, 2:
						v269 = v17
						return v269
					default:
						if l2 != 0 {
							v269 = int32(1)
							return v269
						} else {
							if v72&int32(65531) == int32(112) {
								v269 = v17
								return v269
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 36, 4)))
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v83&int32(1)-int32(6))), 0, 1))))
								if v89&int32(16) != 0 {
									v269 = v17
									return v269
								} else {
									v92 = F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t(m, l1, l3)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return int32(0)
									} else {
										return int32(1)
									}
								}
							}
						}
					}
				} else {
					v269 = int32(1)
					return v269
				}
			case 1:
				if l2 == int32(0) {
					v269 = int32(1)
					return v269
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					v51 = int32(65535)
					v52 = v50 + v51
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
					v56 = v52 & v55
					switch v56&v51 - int32(99) {
					case 0, 2:
						v269 = v17
						return v269
					default:
						if v56&int32(65531) != int32(112) {
							v96 = v17
							v97 = v55
							v98 = v52
							v99 = v50
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
							if v97&v98&int32(65531) == int32(112) {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 168, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
								if v110 == int32(-1) {
									v269 = int32(1)
									return v269
								} else {
									v114 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l1, l3, int32(0))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
										return int32(0)
									} else {
										if v114 == int32(0) {
											v172 = int32(1)
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
											v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v178&v172-int32(6))), 0, 1))))
											if v184&int32(16) == int32(0) {
												v269 = v172
												return v269
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
												v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
												if v175&(v192-int32(1))&int32(65531) == int32(112) {
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
													v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 168, 4)))
													v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
													if v202 == int32(-1) {
														v269 = v172
														return v269
													} else {
														v206 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l1, l3, int32(0))
														mBase = m.M
														v207 = m.ExcPending
														if v207 != 0 {
															return int32(0)
														} else {
															return int32(1)
														}
													}
												} else {
													v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(2))), 0, 2))))
													v213 = int32(8)
													v219 = (v212<<(uint(v213)%32) | int32(base.Ui32(v212)>>(uint(v213)%32))) & int32(65535)
													v223 = int32(0)
													v225 = (v223 - v192) & v175
													v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 42, 1))))
													if v226 < v223 {
														v229 = int32(0)
														if v212 == v229 {
															v258 = v229
														} else {
															v237 = (v192 - int32(1)) & (v219 + v175)
															v238 = int32(112)
															if base.Ui32(v237) < base.Ui32(v238) {
																v258 = int32(0)
															} else {
																v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
																v246 = int32(8)
																if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																	v254 = v237 + v225
																} else {
																	v254 = int32(0)
																}
																v258 = v254
															}
														}
													} else {
														v237 = v219
														v238 = int32(116)
														if base.Ui32(v237) < base.Ui32(v238) {
															v258 = int32(0)
														} else {
															v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
															v246 = int32(8)
															if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																v254 = v237 + v225
															} else {
																v254 = int32(0)
															}
															v258 = v254
														}
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v258
													return int32(1)
												}
											}
										} else {
											v269 = v96
											return v269
										}
									}
								}
							} else {
								v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(2))), 0, 2))))
								v121 = int32(8)
								v127 = (v120<<(uint(v121)%32) | int32(base.Ui32(v120)>>(uint(v121)%32))) & int32(65535)
								v129 = int32(0)
								v131 = v97 & (v129 - v99)
								v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 42, 1))))
								if v132 < v129 {
									if v120 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
										v269 = int32(1)
										return v269
									} else {
										v142 = (v99 - int32(1)) & (v127 + v97)
										v143 = int32(112)
										if base.Ui32(v142) < base.Ui32(v143) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
											v269 = int32(1)
											return v269
										} else {
											v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(40))), 0, 2))))
											v148 = int32(8)
											if base.Ui32(v142) <= base.Ui32((v147<<(uint(v148)%32)|int32(base.Ui32(v147)>>(uint(v148)%32)))&int32(65535)) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v142 + v131
												v172 = int32(1)
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
												v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v178&v172-int32(6))), 0, 1))))
												if v184&int32(16) == int32(0) {
													v269 = v172
													return v269
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
													v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
													if v175&(v192-int32(1))&int32(65531) == int32(112) {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
														v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 168, 4)))
														v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
														if v202 == int32(-1) {
															v269 = v172
															return v269
														} else {
															v206 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l1, l3, int32(0))
															mBase = m.M
															v207 = m.ExcPending
															if v207 != 0 {
																return int32(0)
															} else {
																return int32(1)
															}
														}
													} else {
														v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(2))), 0, 2))))
														v213 = int32(8)
														v219 = (v212<<(uint(v213)%32) | int32(base.Ui32(v212)>>(uint(v213)%32))) & int32(65535)
														v223 = int32(0)
														v225 = (v223 - v192) & v175
														v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 42, 1))))
														if v226 < v223 {
															v229 = int32(0)
															if v212 == v229 {
																v258 = v229
															} else {
																v237 = (v192 - int32(1)) & (v219 + v175)
																v238 = int32(112)
																if base.Ui32(v237) < base.Ui32(v238) {
																	v258 = int32(0)
																} else {
																	v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
																	v246 = int32(8)
																	if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																		v254 = v237 + v225
																	} else {
																		v254 = int32(0)
																	}
																	v258 = v254
																}
															}
														} else {
															v237 = v219
															v238 = int32(116)
															if base.Ui32(v237) < base.Ui32(v238) {
																v258 = int32(0)
															} else {
																v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
																v246 = int32(8)
																if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																	v254 = v237 + v225
																} else {
																	v254 = int32(0)
																}
																v258 = v254
															}
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v258
														return int32(1)
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
												v269 = int32(1)
												return v269
											}
										}
									}
								} else {
									v142 = v127
									v143 = int32(116)
									if base.Ui32(v142) < base.Ui32(v143) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
										v269 = int32(1)
										return v269
									} else {
										v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(40))), 0, 2))))
										v148 = int32(8)
										if base.Ui32(v142) <= base.Ui32((v147<<(uint(v148)%32)|int32(base.Ui32(v147)>>(uint(v148)%32)))&int32(65535)) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v142 + v131
											v172 = int32(1)
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 36, 4)))
											v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v178&v172-int32(6))), 0, 1))))
											if v184&int32(16) == int32(0) {
												v269 = v172
												return v269
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
												v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
												if v175&(v192-int32(1))&int32(65531) == int32(112) {
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
													v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 168, 4)))
													v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
													if v202 == int32(-1) {
														v269 = v172
														return v269
													} else {
														v206 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l1, l3, int32(0))
														mBase = m.M
														v207 = m.ExcPending
														if v207 != 0 {
															return int32(0)
														} else {
															return int32(1)
														}
													}
												} else {
													v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(2))), 0, 2))))
													v213 = int32(8)
													v219 = (v212<<(uint(v213)%32) | int32(base.Ui32(v212)>>(uint(v213)%32))) & int32(65535)
													v223 = int32(0)
													v225 = (v223 - v192) & v175
													v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 42, 1))))
													if v226 < v223 {
														v229 = int32(0)
														if v212 == v229 {
															v258 = v229
														} else {
															v237 = (v192 - int32(1)) & (v219 + v175)
															v238 = int32(112)
															if base.Ui32(v237) < base.Ui32(v238) {
																v258 = int32(0)
															} else {
																v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
																v246 = int32(8)
																if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																	v254 = v237 + v225
																} else {
																	v254 = int32(0)
																}
																v258 = v254
															}
														}
													} else {
														v237 = v219
														v238 = int32(116)
														if base.Ui32(v237) < base.Ui32(v238) {
															v258 = int32(0)
														} else {
															v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(40))), 0, 2))))
															v246 = int32(8)
															if base.Ui32(v237) <= base.Ui32((v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535)) {
																v254 = v237 + v225
															} else {
																v254 = int32(0)
															}
															v258 = v254
														}
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = v258
													return int32(1)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4))) = int32(0)
											v269 = int32(1)
											return v269
										}
									}
								}
							}
						} else {
							v269 = int32(1)
							return v269
						}
					}
				}
			default:
				v269 = v17
				return v269
			}
		case 2:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = int32(3)
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			v70 = int32(65535)
			v72 = v67 & (v69 + v70)
			switch v72&v70 - int32(99) {
			case 0, 2:
				v269 = v17
				return v269
			default:
				if l2 != 0 {
					v269 = int32(1)
					return v269
				} else {
					if v72&int32(65531) == int32(112) {
						v269 = v17
						return v269
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 36, 4)))
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v83&int32(1)-int32(6))), 0, 1))))
						if v89&int32(16) != 0 {
							v269 = v17
							return v269
						} else {
							v92 = F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t(m, l1, l3)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int32(0)
							} else {
								return int32(1)
							}
						}
					}
				}
			}
		default:
			v269 = v17
			return v269
		}
	}
}
func F__ZL30trx_recover_for_mysql_callbackP21rw_trx_hash_element_tP34trx_recover_for_mysql_callback_arg(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	v8 = m.G0
	v10 = v8 - int32(144)
	m.G0 = v10
	v13 = l0 + int32(12)
	v14 = F___pthread_mutex_lock(m, v13)
	mBase = m.M
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v18 == int32(0) {
		v134 = F___pthread_mutex_unlock(m, v13)
		mBase = m.M
		m.G0 = v10 + int32(144)
		return int32(0)
	} else {
		v22 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(112), 4)))))
		if v22 != int32(3) {
			v134 = F___pthread_mutex_unlock(m, v13)
			mBase = m.M
			m.G0 = v10 + int32(144)
			return int32(0)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v25 == int32(0) {
				base.MemoryFill(m, v10, int32(0), int32(140))
				v31 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8861327)
					v39 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v31, v10+int32(140))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						v41 = int32(m.ExcTag)
						v42 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						F__ZN2ib4infoD2Ev(m, v31)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
						} else {
							{
								m.ExcTag = uint32(v41)
								m.ExcVals[0] = uint64(v42)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						F__ZN2ib4infoD2Ev(m, v31)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v51 = v50
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v51 + int32(1)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							if base.Ui32(v55) <= base.Ui32(v51) {
								v134 = F___pthread_mutex_unlock(m, v13)
								mBase = m.M
								m.G0 = v10 + int32(144)
								return int32(0)
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v58 = int32(4)
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(112), 4))), uint32(v58))
								base.MemoryFill(m, v10, int32(0), int32(140))
								v64 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8921025)
									v70 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v64, v10+int32(140))
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										v83 = int32(m.ExcTag)
										v84 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F__ZN2ib4infoD2Ev(m, v64)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
										} else {
											{
												m.ExcTag = uint32(v83)
												m.ExcVals[0] = uint64(v84)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v74 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v70, v18+int32(72))
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											v83 = int32(m.ExcTag)
											v84 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F__ZN2ib4infoD2Ev(m, v64)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
											} else {
												{
													m.ExcTag = uint32(v83)
													m.ExcVals[0] = uint64(v84)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8410433)
											v80 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v74, v10+int32(140))
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
												v83 = int32(m.ExcTag)
												v84 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F__ZN2ib4infoD2Ev(m, v64)
												mBase = m.M
												v88 = m.ExcPending
												if v88 != 0 {
												} else {
													{
														m.ExcTag = uint32(v83)
														m.ExcVals[0] = uint64(v84)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												F__ZN2ib4infoD2Ev(m, v64)
												mBase = m.M
												v91 = m.ExcPending
												if v91 != 0 {
													return int32(0)
												} else {
													base.MemoryFill(m, v10, int32(0), int32(140))
													v95 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
													mBase = m.M
													v96 = m.ExcPending
													if v96 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8920899)
														v101 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v95, v10+int32(140))
														mBase = m.M
														v102 = m.ExcPending
														if v102 != 0 {
															v114 = int32(m.ExcTag)
															v115 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F__ZN2ib4infoD2Ev(m, v95)
															mBase = m.M
															v119 = m.ExcPending
															if v119 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v114)
																	m.ExcVals[0] = uint64(v115)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v105 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v101, v18+int32(1512))
															mBase = m.M
															v106 = m.ExcPending
															if v106 != 0 {
																v114 = int32(m.ExcTag)
																v115 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																F__ZN2ib4infoD2Ev(m, v95)
																mBase = m.M
																v119 = m.ExcPending
																if v119 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v114)
																		m.ExcVals[0] = uint64(v115)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8458824)
																v111 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v105, v10+int32(140))
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	v114 = int32(m.ExcTag)
																	v115 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZN2ib4infoD2Ev(m, v95)
																	mBase = m.M
																	v119 = m.ExcPending
																	if v119 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v114)
																			m.ExcVals[0] = uint64(v115)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	F__ZN2ib4infoD2Ev(m, v95)
																	mBase = m.M
																	v122 = m.ExcPending
																	if v122 != 0 {
																		return int32(0)
																	} else {
																		v123 = int32(140)
																		base.MemoryCopy(m, v57+v51*v123, v18+int32(1612), v123)
																		v134 = F___pthread_mutex_unlock(m, v13)
																		mBase = m.M
																		m.G0 = v10 + int32(144)
																		return int32(0)
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v51 = v25
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v51 + int32(1)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if base.Ui32(v55) <= base.Ui32(v51) {
					v134 = F___pthread_mutex_unlock(m, v13)
					mBase = m.M
					m.G0 = v10 + int32(144)
					return int32(0)
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v58 = int32(4)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(112), 4))), uint32(v58))
					base.MemoryFill(m, v10, int32(0), int32(140))
					v64 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8921025)
						v70 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v64, v10+int32(140))
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							v83 = int32(m.ExcTag)
							v84 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F__ZN2ib4infoD2Ev(m, v64)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
							} else {
								{
									m.ExcTag = uint32(v83)
									m.ExcVals[0] = uint64(v84)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v74 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v70, v18+int32(72))
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								v83 = int32(m.ExcTag)
								v84 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F__ZN2ib4infoD2Ev(m, v64)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
								} else {
									{
										m.ExcTag = uint32(v83)
										m.ExcVals[0] = uint64(v84)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8410433)
								v80 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v74, v10+int32(140))
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									v83 = int32(m.ExcTag)
									v84 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									F__ZN2ib4infoD2Ev(m, v64)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
									} else {
										{
											m.ExcTag = uint32(v83)
											m.ExcVals[0] = uint64(v84)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									F__ZN2ib4infoD2Ev(m, v64)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return int32(0)
									} else {
										base.MemoryFill(m, v10, int32(0), int32(140))
										v95 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8920899)
											v101 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v95, v10+int32(140))
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												v114 = int32(m.ExcTag)
												v115 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F__ZN2ib4infoD2Ev(m, v95)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
												} else {
													{
														m.ExcTag = uint32(v114)
														m.ExcVals[0] = uint64(v115)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v105 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v101, v18+int32(1512))
												mBase = m.M
												v106 = m.ExcPending
												if v106 != 0 {
													v114 = int32(m.ExcTag)
													v115 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F__ZN2ib4infoD2Ev(m, v95)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
													} else {
														{
															m.ExcTag = uint32(v114)
															m.ExcVals[0] = uint64(v115)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = int32(8458824)
													v111 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v105, v10+int32(140))
													mBase = m.M
													v112 = m.ExcPending
													if v112 != 0 {
														v114 = int32(m.ExcTag)
														v115 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														F__ZN2ib4infoD2Ev(m, v95)
														mBase = m.M
														v119 = m.ExcPending
														if v119 != 0 {
														} else {
															{
																m.ExcTag = uint32(v114)
																m.ExcVals[0] = uint64(v115)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														F__ZN2ib4infoD2Ev(m, v95)
														mBase = m.M
														v122 = m.ExcPending
														if v122 != 0 {
															return int32(0)
														} else {
															v123 = int32(140)
															base.MemoryCopy(m, v57+v51*v123, v18+int32(1612), v123)
															v134 = F___pthread_mutex_unlock(m, v13)
															mBase = m.M
															m.G0 = v10 + int32(144)
															return int32(0)
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL30write_log_add_change_partitionP18st_lock_param_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1072)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v2
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v22 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v8+int32(16), int32(512), v18, v19, int32(8953159), v2)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m, v8+int32(544), l0, int32(0))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v32 = F___pthread_mutex_lock(m, int32(27500920))
			mBase = m.M
			if v13 != 0 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v33
			} else {
			}
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			v40 = int32(0)
			v43 = F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum(m, v35, v8+int32(12), v8+int32(16), v40, v40, v40)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				if v43 != 0 {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					if v56 != 0 {
						v57 = v56
						for {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
							v66 = int32(27500952)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v57
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
							if v71 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v65
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v65
							}
							if v65 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v71
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = int32(1)
							if v62 != 0 {
								v57 = v62
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v84 = F___pthread_mutex_unlock(m, int32(27500920))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v13
					v87 = int32(0)
					F_my_error(m, int32(1565), v87, v87)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return int32(0)
					} else {
						v92 = int32(1)
						m.G0 = v8 + int32(1072)
						return v92
					}
				} else {
					v45 = int32(0)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v51 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v47, v45, v10+int32(4))
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						if v51 != 0 {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							if v56 != 0 {
								v57 = v56
								for {
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
									v66 = int32(27500952)
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v67
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v57
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
									if v71 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v65
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v65
									}
									if v65 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v71
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = int32(1)
									if v62 != 0 {
										v57 = v62
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v84 = F___pthread_mutex_unlock(m, int32(27500920))
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v13
							v87 = int32(0)
							F_my_error(m, int32(1565), v87, v87)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return int32(0)
							} else {
								v92 = int32(1)
								m.G0 = v8 + int32(1072)
								return v92
							}
						} else {
							v54 = F___pthread_mutex_unlock(m, int32(27500920))
							mBase = m.M
							v92 = v45
							m.G0 = v8 + int32(1072)
							return v92
						}
					}
				}
			}
		}
	}
}
func F__ZL31btr_cur_need_opposite_intentionRK10buf_page_tb15btr_intention_tmmPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v339 int32
	_ = v339
	v7 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v16 != 0 {
		v19 = l0 + int32(172)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 2))))
		v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(42))), 0, 2))))
		v25 = int32(6)
		v26 = base.AtomicLoad32_16u(m, v19, v25)
		v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 2))))
		v29 = base.AtomicLoad32_16u(m, v19, v25)
		v31 = v29 & int32(7)
		if v31 != 0 {
			v33 = int32(8)
			v40 = int32(2)
			if l1 != 0 {
				v45 = int32(15)
			} else {
				v45 = v40
			}
			if v21 != 0 {
				v46 = int32(6)
			} else {
				v46 = v45
			}
			v60 = base.B2i32(base.Ui32(l3+v27+(((v24<<(uint(v33)%32)|int32(base.Ui32(v24)>>(uint(v33)%32)))&int32(32767)-v40)*v46+int32(base.Ui32(v26)>>(uint(int32(6))%32))*int32(20))-int32(1)) < base.Ui32(int32(512)<<(uint(v31)%32)))
		} else {
			v60 = int32(0)
		}
		if v60 == int32(0) {
			v339 = int32(1)
			return v339
		} else {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			if l2 != int32(2) {
				v72 = int32(1)
				v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 8)))
				if v73 == int64(-1) {
					v339 = v72
					return v339
				} else {
					v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
					if int32(0) <= v78 {
						v81 = int32(101)
					} else {
						v81 = int32(99)
					}
					v82 = v69 + v81
					v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82-int32(2))), 0, 2))))
					v86 = int32(8)
					v92 = (v85<<(uint(v86)%32) | int32(base.Ui32(v85)>>(uint(v86)%32))) & int32(65535)
					v94 = int32(0)
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					v97 = v94 - v96
					v98 = v82 & v97
					v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 42, 1))))
					if v99 < v94 {
						if v85 == int32(0) {
							v127 = v7
						} else {
							v109 = (v96 - int32(1)) & (v92 + v82)
							v110 = int32(112)
							if base.Ui32(v109) < base.Ui32(v110) {
								v127 = v7
							} else {
								v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(40))), 0, 2))))
								v117 = int32(8)
								if base.Ui32(v109) <= base.Ui32((v116<<(uint(v117)%32)|int32(base.Ui32(v116)>>(uint(v117)%32)))&int32(65535)) {
									v125 = v109 + v98
								} else {
									v125 = int32(0)
								}
								v127 = v125
							}
						}
					} else {
						v109 = v92
						v110 = int32(116)
						if base.Ui32(v109) < base.Ui32(v110) {
							v127 = v7
						} else {
							v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(40))), 0, 2))))
							v117 = int32(8)
							if base.Ui32(v109) <= base.Ui32((v116<<(uint(v117)%32)|int32(base.Ui32(v116)>>(uint(v117)%32)))&int32(65535)) {
								v125 = v109 + v98
							} else {
								v125 = int32(0)
							}
							v127 = v125
						}
					}
					if l5 == v127 {
						v339 = v72
						return v339
					} else {
						v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5-int32(2))), 0, 2))))
						v133 = int32(8)
						v139 = (v132<<(uint(v133)%32) | int32(base.Ui32(v132)>>(uint(v133)%32))) & int32(65535)
						v141 = l5 & v97
						v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 42, 1))))
						if v142 < int32(0) {
							if v132 == int32(0) {
								v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
								v181 = int32(8)
								if int32(0) <= v78 {
									v190 = int32(-125)
								} else {
									v190 = int32(-120)
								}
								v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
								v195 = int32(8)
								if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
									v339 = v72
									return v339
								} else {
									if l2 != 0 {
										v260 = v96
										v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
										v277 = base.B2i32(int32(0) <= v275)
										if int32(0) <= v275 {
											v278 = int32(-137)
										} else {
											v278 = int32(-132)
										}
										v279 = v260 + v278
										v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
										v283 = int32(8)
										if int32(0) <= v275 {
											v298 = int32(-125)
										} else {
											v298 = int32(-120)
										}
										v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
										v302 = int32(8)
										v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
										v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
										if base.Ui32(v320) <= base.Ui32(v279) {
											v323 = v320
										} else {
											v323 = int32(0)
										}
										v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
										return v339
									} else {
										return int32(0)
									}
								}
							} else {
								v152 = (v96 - int32(1)) & (l5 + v139)
								v153 = int32(112)
								if base.Ui32(v152) < base.Ui32(v153) {
									v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v181 = int32(8)
									if int32(0) <= v78 {
										v190 = int32(-125)
									} else {
										v190 = int32(-120)
									}
									v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v195 = int32(8)
									if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
										v339 = v72
										return v339
									} else {
										if l2 != 0 {
											v260 = v96
											v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
											v277 = base.B2i32(int32(0) <= v275)
											if int32(0) <= v275 {
												v278 = int32(-137)
											} else {
												v278 = int32(-132)
											}
											v279 = v260 + v278
											v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
											v283 = int32(8)
											if int32(0) <= v275 {
												v298 = int32(-125)
											} else {
												v298 = int32(-120)
											}
											v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
											v302 = int32(8)
											v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
											v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
											if base.Ui32(v320) <= base.Ui32(v279) {
												v323 = v320
											} else {
												v323 = int32(0)
											}
											v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
											return v339
										} else {
											return int32(0)
										}
									}
								} else {
									v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(40))), 0, 2))))
									v158 = int32(8)
									if base.Ui32((v157<<(uint(v158)%32)|int32(base.Ui32(v157)>>(uint(v158)%32)))&int32(65535)) < base.Ui32(v152) {
										v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
										v181 = int32(8)
										if int32(0) <= v78 {
											v190 = int32(-125)
										} else {
											v190 = int32(-120)
										}
										v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
										v195 = int32(8)
										if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
											v339 = v72
											return v339
										} else {
											if l2 != 0 {
												v260 = v96
												v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
												v277 = base.B2i32(int32(0) <= v275)
												if int32(0) <= v275 {
													v278 = int32(-137)
												} else {
													v278 = int32(-132)
												}
												v279 = v260 + v278
												v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
												v283 = int32(8)
												if int32(0) <= v275 {
													v298 = int32(-125)
												} else {
													v298 = int32(-120)
												}
												v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
												v302 = int32(8)
												v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
												v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
												if base.Ui32(v320) <= base.Ui32(v279) {
													v323 = v320
												} else {
													v323 = int32(0)
												}
												v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
												return v339
											} else {
												return int32(0)
											}
										}
									} else {
										if int32(0) <= v78 {
											v171 = int32(116)
										} else {
											v171 = int32(112)
										}
										if v152+v141 == v69+v171 {
											v339 = v72
											return v339
										} else {
											v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
											v181 = int32(8)
											if int32(0) <= v78 {
												v190 = int32(-125)
											} else {
												v190 = int32(-120)
											}
											v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
											v195 = int32(8)
											if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
												v339 = v72
												return v339
											} else {
												if l2 != 0 {
													v260 = v96
													v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
													v277 = base.B2i32(int32(0) <= v275)
													if int32(0) <= v275 {
														v278 = int32(-137)
													} else {
														v278 = int32(-132)
													}
													v279 = v260 + v278
													v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
													v283 = int32(8)
													if int32(0) <= v275 {
														v298 = int32(-125)
													} else {
														v298 = int32(-120)
													}
													v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
													v302 = int32(8)
													v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
													v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
													if base.Ui32(v320) <= base.Ui32(v279) {
														v323 = v320
													} else {
														v323 = int32(0)
													}
													v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
													return v339
												} else {
													return int32(0)
												}
											}
										}
									}
								}
							}
						} else {
							v152 = v139
							v153 = int32(116)
							if base.Ui32(v152) < base.Ui32(v153) {
								v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
								v181 = int32(8)
								if int32(0) <= v78 {
									v190 = int32(-125)
								} else {
									v190 = int32(-120)
								}
								v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
								v195 = int32(8)
								if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
									v339 = v72
									return v339
								} else {
									if l2 != 0 {
										v260 = v96
										v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
										v277 = base.B2i32(int32(0) <= v275)
										if int32(0) <= v275 {
											v278 = int32(-137)
										} else {
											v278 = int32(-132)
										}
										v279 = v260 + v278
										v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
										v283 = int32(8)
										if int32(0) <= v275 {
											v298 = int32(-125)
										} else {
											v298 = int32(-120)
										}
										v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
										v302 = int32(8)
										v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
										v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
										if base.Ui32(v320) <= base.Ui32(v279) {
											v323 = v320
										} else {
											v323 = int32(0)
										}
										v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
										return v339
									} else {
										return int32(0)
									}
								}
							} else {
								v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(40))), 0, 2))))
								v158 = int32(8)
								if base.Ui32((v157<<(uint(v158)%32)|int32(base.Ui32(v157)>>(uint(v158)%32)))&int32(65535)) < base.Ui32(v152) {
									v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v181 = int32(8)
									if int32(0) <= v78 {
										v190 = int32(-125)
									} else {
										v190 = int32(-120)
									}
									v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v195 = int32(8)
									if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
										v339 = v72
										return v339
									} else {
										if l2 != 0 {
											v260 = v96
											v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
											v277 = base.B2i32(int32(0) <= v275)
											if int32(0) <= v275 {
												v278 = int32(-137)
											} else {
												v278 = int32(-132)
											}
											v279 = v260 + v278
											v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
											v283 = int32(8)
											if int32(0) <= v275 {
												v298 = int32(-125)
											} else {
												v298 = int32(-120)
											}
											v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
											v302 = int32(8)
											v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
											v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
											if base.Ui32(v320) <= base.Ui32(v279) {
												v323 = v320
											} else {
												v323 = int32(0)
											}
											v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
											return v339
										} else {
											return int32(0)
										}
									}
								} else {
									if int32(0) <= v78 {
										v171 = int32(116)
									} else {
										v171 = int32(112)
									}
									if v152+v141 == v69+v171 {
										v339 = v72
										return v339
									} else {
										v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
										v181 = int32(8)
										if int32(0) <= v78 {
											v190 = int32(-125)
										} else {
											v190 = int32(-120)
										}
										v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
										v195 = int32(8)
										if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
											v339 = v72
											return v339
										} else {
											if l2 != 0 {
												v260 = v96
												v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
												v277 = base.B2i32(int32(0) <= v275)
												if int32(0) <= v275 {
													v278 = int32(-137)
												} else {
													v278 = int32(-132)
												}
												v279 = v260 + v278
												v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
												v283 = int32(8)
												if int32(0) <= v275 {
													v298 = int32(-125)
												} else {
													v298 = int32(-120)
												}
												v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
												v302 = int32(8)
												v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
												v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
												if base.Ui32(v320) <= base.Ui32(v279) {
													v323 = v320
												} else {
													v323 = int32(0)
												}
												v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
												return v339
											} else {
												return int32(0)
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
				v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
				if v208 == int32(-1) {
					v260 = v207
					v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
					v277 = base.B2i32(int32(0) <= v275)
					if int32(0) <= v275 {
						v278 = int32(-137)
					} else {
						v278 = int32(-132)
					}
					v279 = v260 + v278
					v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
					v283 = int32(8)
					if int32(0) <= v275 {
						v298 = int32(-125)
					} else {
						v298 = int32(-120)
					}
					v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
					v302 = int32(8)
					v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
					v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
					if base.Ui32(v320) <= base.Ui32(v279) {
						v323 = v320
					} else {
						v323 = int32(0)
					}
					v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
					return v339
				} else {
					v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5-int32(2))), 0, 2))))
					v214 = int32(8)
					v220 = (v213<<(uint(v214)%32) | int32(base.Ui32(v213)>>(uint(v214)%32))) & int32(65535)
					v222 = int32(0)
					v224 = (v222 - v207) & l5
					v225 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 42, 1))))
					if v225 < v222 {
						if v213 == int32(0) {
							v260 = v207
							v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
							v277 = base.B2i32(int32(0) <= v275)
							if int32(0) <= v275 {
								v278 = int32(-137)
							} else {
								v278 = int32(-132)
							}
							v279 = v260 + v278
							v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
							v283 = int32(8)
							if int32(0) <= v275 {
								v298 = int32(-125)
							} else {
								v298 = int32(-120)
							}
							v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
							v302 = int32(8)
							v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
							v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
							if base.Ui32(v320) <= base.Ui32(v279) {
								v323 = v320
							} else {
								v323 = int32(0)
							}
							v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
							return v339
						} else {
							v235 = (v207 - int32(1)) & (v220 + l5)
							v236 = int32(112)
							if base.Ui32(v235) < base.Ui32(v236) {
								v260 = v207
								v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
								v277 = base.B2i32(int32(0) <= v275)
								if int32(0) <= v275 {
									v278 = int32(-137)
								} else {
									v278 = int32(-132)
								}
								v279 = v260 + v278
								v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
								v283 = int32(8)
								if int32(0) <= v275 {
									v298 = int32(-125)
								} else {
									v298 = int32(-120)
								}
								v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
								v302 = int32(8)
								v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
								v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
								if base.Ui32(v320) <= base.Ui32(v279) {
									v323 = v320
								} else {
									v323 = int32(0)
								}
								v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
								return v339
							} else {
								v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(40))), 0, 2))))
								v241 = int32(8)
								if base.Ui32((v240<<(uint(v241)%32)|int32(base.Ui32(v240)>>(uint(v241)%32)))&int32(65535)) < base.Ui32(v235) {
									v260 = v207
									v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
									v277 = base.B2i32(int32(0) <= v275)
									if int32(0) <= v275 {
										v278 = int32(-137)
									} else {
										v278 = int32(-132)
									}
									v279 = v260 + v278
									v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
									v283 = int32(8)
									if int32(0) <= v275 {
										v298 = int32(-125)
									} else {
										v298 = int32(-120)
									}
									v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v302 = int32(8)
									v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
									if base.Ui32(v320) <= base.Ui32(v279) {
										v323 = v320
									} else {
										v323 = int32(0)
									}
									v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
									return v339
								} else {
									v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
									if int32(0) <= v252 {
										v255 = int32(116)
									} else {
										v255 = int32(112)
									}
									if v235+v224 != v69+v255 {
										v260 = v207
										v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
										v277 = base.B2i32(int32(0) <= v275)
										if int32(0) <= v275 {
											v278 = int32(-137)
										} else {
											v278 = int32(-132)
										}
										v279 = v260 + v278
										v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
										v283 = int32(8)
										if int32(0) <= v275 {
											v298 = int32(-125)
										} else {
											v298 = int32(-120)
										}
										v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
										v302 = int32(8)
										v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
										v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
										if base.Ui32(v320) <= base.Ui32(v279) {
											v323 = v320
										} else {
											v323 = int32(0)
										}
										v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
										return v339
									} else {
										return int32(1)
									}
								}
							}
						}
					} else {
						v235 = v220
						v236 = int32(116)
						if base.Ui32(v235) < base.Ui32(v236) {
							v260 = v207
							v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
							v277 = base.B2i32(int32(0) <= v275)
							if int32(0) <= v275 {
								v278 = int32(-137)
							} else {
								v278 = int32(-132)
							}
							v279 = v260 + v278
							v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
							v283 = int32(8)
							if int32(0) <= v275 {
								v298 = int32(-125)
							} else {
								v298 = int32(-120)
							}
							v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
							v302 = int32(8)
							v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
							v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
							if base.Ui32(v320) <= base.Ui32(v279) {
								v323 = v320
							} else {
								v323 = int32(0)
							}
							v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
							return v339
						} else {
							v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(40))), 0, 2))))
							v241 = int32(8)
							if base.Ui32((v240<<(uint(v241)%32)|int32(base.Ui32(v240)>>(uint(v241)%32)))&int32(65535)) < base.Ui32(v235) {
								v260 = v207
								v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
								v277 = base.B2i32(int32(0) <= v275)
								if int32(0) <= v275 {
									v278 = int32(-137)
								} else {
									v278 = int32(-132)
								}
								v279 = v260 + v278
								v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
								v283 = int32(8)
								if int32(0) <= v275 {
									v298 = int32(-125)
								} else {
									v298 = int32(-120)
								}
								v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
								v302 = int32(8)
								v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
								v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
								if base.Ui32(v320) <= base.Ui32(v279) {
									v323 = v320
								} else {
									v323 = int32(0)
								}
								v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
								return v339
							} else {
								v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
								if int32(0) <= v252 {
									v255 = int32(116)
								} else {
									v255 = int32(112)
								}
								if v235+v224 != v69+v255 {
									v260 = v207
									v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
									v277 = base.B2i32(int32(0) <= v275)
									if int32(0) <= v275 {
										v278 = int32(-137)
									} else {
										v278 = int32(-132)
									}
									v279 = v260 + v278
									v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
									v283 = int32(8)
									if int32(0) <= v275 {
										v298 = int32(-125)
									} else {
										v298 = int32(-120)
									}
									v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v302 = int32(8)
									v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
									if base.Ui32(v320) <= base.Ui32(v279) {
										v323 = v320
									} else {
										v323 = int32(0)
									}
									v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
									return v339
								} else {
									return int32(1)
								}
							}
						}
					}
				}
			}
		}
	} else {
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		if l2 != int32(2) {
			v72 = int32(1)
			v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 8)))
			if v73 == int64(-1) {
				v339 = v72
				return v339
			} else {
				v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
				if int32(0) <= v78 {
					v81 = int32(101)
				} else {
					v81 = int32(99)
				}
				v82 = v69 + v81
				v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82-int32(2))), 0, 2))))
				v86 = int32(8)
				v92 = (v85<<(uint(v86)%32) | int32(base.Ui32(v85)>>(uint(v86)%32))) & int32(65535)
				v94 = int32(0)
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
				v97 = v94 - v96
				v98 = v82 & v97
				v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 42, 1))))
				if v99 < v94 {
					if v85 == int32(0) {
						v127 = v7
					} else {
						v109 = (v96 - int32(1)) & (v92 + v82)
						v110 = int32(112)
						if base.Ui32(v109) < base.Ui32(v110) {
							v127 = v7
						} else {
							v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(40))), 0, 2))))
							v117 = int32(8)
							if base.Ui32(v109) <= base.Ui32((v116<<(uint(v117)%32)|int32(base.Ui32(v116)>>(uint(v117)%32)))&int32(65535)) {
								v125 = v109 + v98
							} else {
								v125 = int32(0)
							}
							v127 = v125
						}
					}
				} else {
					v109 = v92
					v110 = int32(116)
					if base.Ui32(v109) < base.Ui32(v110) {
						v127 = v7
					} else {
						v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(40))), 0, 2))))
						v117 = int32(8)
						if base.Ui32(v109) <= base.Ui32((v116<<(uint(v117)%32)|int32(base.Ui32(v116)>>(uint(v117)%32)))&int32(65535)) {
							v125 = v109 + v98
						} else {
							v125 = int32(0)
						}
						v127 = v125
					}
				}
				if l5 == v127 {
					v339 = v72
					return v339
				} else {
					v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5-int32(2))), 0, 2))))
					v133 = int32(8)
					v139 = (v132<<(uint(v133)%32) | int32(base.Ui32(v132)>>(uint(v133)%32))) & int32(65535)
					v141 = l5 & v97
					v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 42, 1))))
					if v142 < int32(0) {
						if v132 == int32(0) {
							v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
							v181 = int32(8)
							if int32(0) <= v78 {
								v190 = int32(-125)
							} else {
								v190 = int32(-120)
							}
							v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
							v195 = int32(8)
							if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
								v339 = v72
								return v339
							} else {
								if l2 != 0 {
									v260 = v96
									v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
									v277 = base.B2i32(int32(0) <= v275)
									if int32(0) <= v275 {
										v278 = int32(-137)
									} else {
										v278 = int32(-132)
									}
									v279 = v260 + v278
									v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
									v283 = int32(8)
									if int32(0) <= v275 {
										v298 = int32(-125)
									} else {
										v298 = int32(-120)
									}
									v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v302 = int32(8)
									v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
									if base.Ui32(v320) <= base.Ui32(v279) {
										v323 = v320
									} else {
										v323 = int32(0)
									}
									v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
									return v339
								} else {
									return int32(0)
								}
							}
						} else {
							v152 = (v96 - int32(1)) & (l5 + v139)
							v153 = int32(112)
							if base.Ui32(v152) < base.Ui32(v153) {
								v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
								v181 = int32(8)
								if int32(0) <= v78 {
									v190 = int32(-125)
								} else {
									v190 = int32(-120)
								}
								v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
								v195 = int32(8)
								if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
									v339 = v72
									return v339
								} else {
									if l2 != 0 {
										v260 = v96
										v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
										v277 = base.B2i32(int32(0) <= v275)
										if int32(0) <= v275 {
											v278 = int32(-137)
										} else {
											v278 = int32(-132)
										}
										v279 = v260 + v278
										v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
										v283 = int32(8)
										if int32(0) <= v275 {
											v298 = int32(-125)
										} else {
											v298 = int32(-120)
										}
										v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
										v302 = int32(8)
										v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
										v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
										if base.Ui32(v320) <= base.Ui32(v279) {
											v323 = v320
										} else {
											v323 = int32(0)
										}
										v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
										return v339
									} else {
										return int32(0)
									}
								}
							} else {
								v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(40))), 0, 2))))
								v158 = int32(8)
								if base.Ui32((v157<<(uint(v158)%32)|int32(base.Ui32(v157)>>(uint(v158)%32)))&int32(65535)) < base.Ui32(v152) {
									v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v181 = int32(8)
									if int32(0) <= v78 {
										v190 = int32(-125)
									} else {
										v190 = int32(-120)
									}
									v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v195 = int32(8)
									if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
										v339 = v72
										return v339
									} else {
										if l2 != 0 {
											v260 = v96
											v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
											v277 = base.B2i32(int32(0) <= v275)
											if int32(0) <= v275 {
												v278 = int32(-137)
											} else {
												v278 = int32(-132)
											}
											v279 = v260 + v278
											v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
											v283 = int32(8)
											if int32(0) <= v275 {
												v298 = int32(-125)
											} else {
												v298 = int32(-120)
											}
											v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
											v302 = int32(8)
											v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
											v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
											if base.Ui32(v320) <= base.Ui32(v279) {
												v323 = v320
											} else {
												v323 = int32(0)
											}
											v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
											return v339
										} else {
											return int32(0)
										}
									}
								} else {
									if int32(0) <= v78 {
										v171 = int32(116)
									} else {
										v171 = int32(112)
									}
									if v152+v141 == v69+v171 {
										v339 = v72
										return v339
									} else {
										v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
										v181 = int32(8)
										if int32(0) <= v78 {
											v190 = int32(-125)
										} else {
											v190 = int32(-120)
										}
										v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
										v195 = int32(8)
										if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
											v339 = v72
											return v339
										} else {
											if l2 != 0 {
												v260 = v96
												v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
												v277 = base.B2i32(int32(0) <= v275)
												if int32(0) <= v275 {
													v278 = int32(-137)
												} else {
													v278 = int32(-132)
												}
												v279 = v260 + v278
												v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
												v283 = int32(8)
												if int32(0) <= v275 {
													v298 = int32(-125)
												} else {
													v298 = int32(-120)
												}
												v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
												v302 = int32(8)
												v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
												v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
												if base.Ui32(v320) <= base.Ui32(v279) {
													v323 = v320
												} else {
													v323 = int32(0)
												}
												v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
												return v339
											} else {
												return int32(0)
											}
										}
									}
								}
							}
						}
					} else {
						v152 = v139
						v153 = int32(116)
						if base.Ui32(v152) < base.Ui32(v153) {
							v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
							v181 = int32(8)
							if int32(0) <= v78 {
								v190 = int32(-125)
							} else {
								v190 = int32(-120)
							}
							v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
							v195 = int32(8)
							if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
								v339 = v72
								return v339
							} else {
								if l2 != 0 {
									v260 = v96
									v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
									v277 = base.B2i32(int32(0) <= v275)
									if int32(0) <= v275 {
										v278 = int32(-137)
									} else {
										v278 = int32(-132)
									}
									v279 = v260 + v278
									v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
									v283 = int32(8)
									if int32(0) <= v275 {
										v298 = int32(-125)
									} else {
										v298 = int32(-120)
									}
									v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v302 = int32(8)
									v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
									if base.Ui32(v320) <= base.Ui32(v279) {
										v323 = v320
									} else {
										v323 = int32(0)
									}
									v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
									return v339
								} else {
									return int32(0)
								}
							}
						} else {
							v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(40))), 0, 2))))
							v158 = int32(8)
							if base.Ui32((v157<<(uint(v158)%32)|int32(base.Ui32(v157)>>(uint(v158)%32)))&int32(65535)) < base.Ui32(v152) {
								v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
								v181 = int32(8)
								if int32(0) <= v78 {
									v190 = int32(-125)
								} else {
									v190 = int32(-120)
								}
								v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
								v195 = int32(8)
								if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
									v339 = v72
									return v339
								} else {
									if l2 != 0 {
										v260 = v96
										v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
										v277 = base.B2i32(int32(0) <= v275)
										if int32(0) <= v275 {
											v278 = int32(-137)
										} else {
											v278 = int32(-132)
										}
										v279 = v260 + v278
										v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
										v283 = int32(8)
										if int32(0) <= v275 {
											v298 = int32(-125)
										} else {
											v298 = int32(-120)
										}
										v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
										v302 = int32(8)
										v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
										v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
										if base.Ui32(v320) <= base.Ui32(v279) {
											v323 = v320
										} else {
											v323 = int32(0)
										}
										v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
										return v339
									} else {
										return int32(0)
									}
								}
							} else {
								if int32(0) <= v78 {
									v171 = int32(116)
								} else {
									v171 = int32(112)
								}
								if v152+v141 == v69+v171 {
									v339 = v72
									return v339
								} else {
									v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v181 = int32(8)
									if int32(0) <= v78 {
										v190 = int32(-125)
									} else {
										v190 = int32(-120)
									}
									v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v195 = int32(8)
									if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32))+v190-(v194<<(uint(v195)%32)|int32(base.Ui32(v194)>>(uint(v195)%32))))&int32(65535)) < base.Ui32(l3+l4) {
										v339 = v72
										return v339
									} else {
										if l2 != 0 {
											v260 = v96
											v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
											v277 = base.B2i32(int32(0) <= v275)
											if int32(0) <= v275 {
												v278 = int32(-137)
											} else {
												v278 = int32(-132)
											}
											v279 = v260 + v278
											v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
											v283 = int32(8)
											if int32(0) <= v275 {
												v298 = int32(-125)
											} else {
												v298 = int32(-120)
											}
											v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
											v302 = int32(8)
											v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
											v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
											if base.Ui32(v320) <= base.Ui32(v279) {
												v323 = v320
											} else {
												v323 = int32(0)
											}
											v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
											return v339
										} else {
											return int32(0)
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
			if v208 == int32(-1) {
				v260 = v207
				v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
				v277 = base.B2i32(int32(0) <= v275)
				if int32(0) <= v275 {
					v278 = int32(-137)
				} else {
					v278 = int32(-132)
				}
				v279 = v260 + v278
				v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
				v283 = int32(8)
				if int32(0) <= v275 {
					v298 = int32(-125)
				} else {
					v298 = int32(-120)
				}
				v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
				v302 = int32(8)
				v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
				v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
				if base.Ui32(v320) <= base.Ui32(v279) {
					v323 = v320
				} else {
					v323 = int32(0)
				}
				v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
				return v339
			} else {
				v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5-int32(2))), 0, 2))))
				v214 = int32(8)
				v220 = (v213<<(uint(v214)%32) | int32(base.Ui32(v213)>>(uint(v214)%32))) & int32(65535)
				v222 = int32(0)
				v224 = (v222 - v207) & l5
				v225 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 42, 1))))
				if v225 < v222 {
					if v213 == int32(0) {
						v260 = v207
						v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
						v277 = base.B2i32(int32(0) <= v275)
						if int32(0) <= v275 {
							v278 = int32(-137)
						} else {
							v278 = int32(-132)
						}
						v279 = v260 + v278
						v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
						v283 = int32(8)
						if int32(0) <= v275 {
							v298 = int32(-125)
						} else {
							v298 = int32(-120)
						}
						v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
						v302 = int32(8)
						v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
						v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
						if base.Ui32(v320) <= base.Ui32(v279) {
							v323 = v320
						} else {
							v323 = int32(0)
						}
						v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
						return v339
					} else {
						v235 = (v207 - int32(1)) & (v220 + l5)
						v236 = int32(112)
						if base.Ui32(v235) < base.Ui32(v236) {
							v260 = v207
							v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
							v277 = base.B2i32(int32(0) <= v275)
							if int32(0) <= v275 {
								v278 = int32(-137)
							} else {
								v278 = int32(-132)
							}
							v279 = v260 + v278
							v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
							v283 = int32(8)
							if int32(0) <= v275 {
								v298 = int32(-125)
							} else {
								v298 = int32(-120)
							}
							v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
							v302 = int32(8)
							v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
							v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
							if base.Ui32(v320) <= base.Ui32(v279) {
								v323 = v320
							} else {
								v323 = int32(0)
							}
							v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
							return v339
						} else {
							v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(40))), 0, 2))))
							v241 = int32(8)
							if base.Ui32((v240<<(uint(v241)%32)|int32(base.Ui32(v240)>>(uint(v241)%32)))&int32(65535)) < base.Ui32(v235) {
								v260 = v207
								v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
								v277 = base.B2i32(int32(0) <= v275)
								if int32(0) <= v275 {
									v278 = int32(-137)
								} else {
									v278 = int32(-132)
								}
								v279 = v260 + v278
								v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
								v283 = int32(8)
								if int32(0) <= v275 {
									v298 = int32(-125)
								} else {
									v298 = int32(-120)
								}
								v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
								v302 = int32(8)
								v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
								v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
								if base.Ui32(v320) <= base.Ui32(v279) {
									v323 = v320
								} else {
									v323 = int32(0)
								}
								v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
								return v339
							} else {
								v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
								if int32(0) <= v252 {
									v255 = int32(116)
								} else {
									v255 = int32(112)
								}
								if v235+v224 != v69+v255 {
									v260 = v207
									v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
									v277 = base.B2i32(int32(0) <= v275)
									if int32(0) <= v275 {
										v278 = int32(-137)
									} else {
										v278 = int32(-132)
									}
									v279 = v260 + v278
									v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
									v283 = int32(8)
									if int32(0) <= v275 {
										v298 = int32(-125)
									} else {
										v298 = int32(-120)
									}
									v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
									v302 = int32(8)
									v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
									v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
									if base.Ui32(v320) <= base.Ui32(v279) {
										v323 = v320
									} else {
										v323 = int32(0)
									}
									v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
									return v339
								} else {
									return int32(1)
								}
							}
						}
					}
				} else {
					v235 = v220
					v236 = int32(116)
					if base.Ui32(v235) < base.Ui32(v236) {
						v260 = v207
						v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
						v277 = base.B2i32(int32(0) <= v275)
						if int32(0) <= v275 {
							v278 = int32(-137)
						} else {
							v278 = int32(-132)
						}
						v279 = v260 + v278
						v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
						v283 = int32(8)
						if int32(0) <= v275 {
							v298 = int32(-125)
						} else {
							v298 = int32(-120)
						}
						v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
						v302 = int32(8)
						v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
						v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
						if base.Ui32(v320) <= base.Ui32(v279) {
							v323 = v320
						} else {
							v323 = int32(0)
						}
						v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
						return v339
					} else {
						v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(40))), 0, 2))))
						v241 = int32(8)
						if base.Ui32((v240<<(uint(v241)%32)|int32(base.Ui32(v240)>>(uint(v241)%32)))&int32(65535)) < base.Ui32(v235) {
							v260 = v207
							v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
							v277 = base.B2i32(int32(0) <= v275)
							if int32(0) <= v275 {
								v278 = int32(-137)
							} else {
								v278 = int32(-132)
							}
							v279 = v260 + v278
							v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
							v283 = int32(8)
							if int32(0) <= v275 {
								v298 = int32(-125)
							} else {
								v298 = int32(-120)
							}
							v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
							v302 = int32(8)
							v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
							v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
							if base.Ui32(v320) <= base.Ui32(v279) {
								v323 = v320
							} else {
								v323 = int32(0)
							}
							v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
							return v339
						} else {
							v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
							if int32(0) <= v252 {
								v255 = int32(116)
							} else {
								v255 = int32(112)
							}
							if v235+v224 != v69+v255 {
								v260 = v207
								v275 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 42, 1))))
								v277 = base.B2i32(int32(0) <= v275)
								if int32(0) <= v275 {
									v278 = int32(-137)
								} else {
									v278 = int32(-132)
								}
								v279 = v260 + v278
								v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(54))), 0, 2))))
								v283 = int32(8)
								if int32(0) <= v275 {
									v298 = int32(-125)
								} else {
									v298 = int32(-120)
								}
								v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(40))), 0, 2))))
								v302 = int32(8)
								v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(46))), 0, 2))))
								v320 = v279 - (int32(base.Ui32((v282<<(uint(v283)%32)|int32(base.Ui32(v282)>>(uint(v283)%32)))&int32(65535)<<(uint(int32(1))%32)+int32(6))>>(uint(int32(2))%32)) + (v298+(v301<<(uint(v302)%32)|int32(base.Ui32(v301)>>(uint(v302)%32)))-(v310<<(uint(v302)%32)|int32(base.Ui32(v310)>>(uint(v302)%32))))&int32(65535))
								if base.Ui32(v320) <= base.Ui32(v279) {
									v323 = v320
								} else {
									v323 = int32(0)
								}
								v339 = base.B2i32(base.Ui32(v323) < base.Ui32(int32(base.Ui32(v260)>>(uint(int32(5))%32))+l3)) | base.B2i32(base.Ui32(v323) < base.Ui32(l3<<(uint(int32(1))%32)))
								return v339
							} else {
								return int32(1)
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL31i_s_innodb_buffer_page_lru_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12606)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18750544)
	return int32(0)
}
func F__ZL31innodb_reset_all_monitor_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var v7 int32
	_ = v7
	F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t(m, l0, l2, l3, int32(4))
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZL31run_fill_optimizer_costs_tablesPK25st_mysql_const_lex_stringP15OPTIMIZER_COSTSP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 float64
	_ = v29
	var v31 float64
	_ = v31
	var v34 float64
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 float64
	_ = v42
	var v44 float64
	_ = v44
	var v47 float64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 float64
	_ = v55
	var v57 float64
	_ = v57
	var v60 float64
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 float64
	_ = v68
	var v70 float64
	_ = v70
	var v73 float64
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
	var v79 int32
	_ = v79
	var v81 float64
	_ = v81
	var v83 float64
	_ = v83
	var v86 float64
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 float64
	_ = v94
	var v96 float64
	_ = v96
	var v99 float64
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 float64
	_ = v107
	var v110 float64
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 float64
	_ = v118
	var v120 float64
	_ = v120
	var v123 float64
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 float64
	_ = v131
	var v133 float64
	_ = v133
	var v136 float64
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 float64
	_ = v144
	var v146 float64
	_ = v146
	var v149 float64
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
	var v157 float64
	_ = v157
	var v159 float64
	_ = v159
	var v162 float64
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
	var v170 float64
	_ = v170
	var v172 float64
	_ = v172
	var v175 float64
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 288, 4)))
		base.MemoryCopy(m, v11, v12, v10)
	} else {
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32) int32)(m, v15, v16, v17, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
		v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v31 = base.F64_mul(v29, float64(1000))
		if base.F64_lt(v31, float64(0)) != 0 {
			v34 = float64(-1)
		} else {
			v34 = v31
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 4)))
		v37 = m.T0[v36].(func(*base.Module, int32, float64) int32)(m, v27, v34)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
			v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			v44 = base.F64_mul(v42, float64(1000))
			if base.F64_lt(v44, float64(0)) != 0 {
				v47 = float64(-1)
			} else {
				v47 = v44
			}
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 4)))
			v50 = m.T0[v49].(func(*base.Module, int32, float64) int32)(m, v40, v47)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
				v55 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				v57 = base.F64_mul(v55, float64(1000))
				if base.F64_lt(v57, float64(0)) != 0 {
					v60 = float64(-1)
				} else {
					v60 = v57
				}
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 4)))
				v63 = m.T0[v62].(func(*base.Module, int32, float64) int32)(m, v53, v60)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
					v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
					v70 = base.F64_mul(v68, float64(1000))
					if base.F64_lt(v70, float64(0)) != 0 {
						v73 = float64(-1)
					} else {
						v73 = v70
					}
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 68, 4)))
					v76 = m.T0[v75].(func(*base.Module, int32, float64) int32)(m, v66, v73)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int32(0)
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4)))
						v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
						v83 = base.F64_mul(v81, float64(1000))
						if base.F64_lt(v83, float64(0)) != 0 {
							v86 = float64(-1)
						} else {
							v86 = v83
						}
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 68, 4)))
						v89 = m.T0[v88].(func(*base.Module, int32, float64) int32)(m, v79, v86)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							return int32(0)
						} else {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 24, 4)))
							v94 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
							v96 = base.F64_mul(v94, float64(1000))
							if base.F64_lt(v96, float64(0)) != 0 {
								v99 = float64(-1)
							} else {
								v99 = v96
							}
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 68, 4)))
							v102 = m.T0[v101].(func(*base.Module, int32, float64) int32)(m, v92, v99)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4)))
								v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
								if base.F64_lt(v107, float64(0)) != 0 {
									v110 = float64(-1)
								} else {
									v110 = v107
								}
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 4)))
								v113 = m.T0[v112].(func(*base.Module, int32, float64) int32)(m, v105, v110)
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									return int32(0)
								} else {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 32, 4)))
									v118 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
									v120 = base.F64_mul(v118, float64(1000))
									if base.F64_lt(v120, float64(0)) != 0 {
										v123 = float64(-1)
									} else {
										v123 = v120
									}
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 68, 4)))
									v126 = m.T0[v125].(func(*base.Module, int32, float64) int32)(m, v116, v123)
									mBase = m.M
									v127 = m.ExcPending
									if v127 != 0 {
										return int32(0)
									} else {
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 36, 4)))
										v131 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
										v133 = base.F64_mul(v131, float64(1000))
										if base.F64_lt(v133, float64(0)) != 0 {
											v136 = float64(-1)
										} else {
											v136 = v133
										}
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 68, 4)))
										v139 = m.T0[v138].(func(*base.Module, int32, float64) int32)(m, v129, v136)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											return int32(0)
										} else {
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 40, 4)))
											v144 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
											v146 = base.F64_mul(v144, float64(1000))
											if base.F64_lt(v146, float64(0)) != 0 {
												v149 = float64(-1)
											} else {
												v149 = v146
											}
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 68, 4)))
											v152 = m.T0[v151].(func(*base.Module, int32, float64) int32)(m, v142, v149)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 4)))
												v157 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8)))
												v159 = base.F64_mul(v157, float64(1000))
												if base.F64_lt(v159, float64(0)) != 0 {
													v162 = float64(-1)
												} else {
													v162 = v159
												}
												v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 68, 4)))
												v165 = m.T0[v164].(func(*base.Module, int32, float64) int32)(m, v155, v162)
												mBase = m.M
												v166 = m.ExcPending
												if v166 != 0 {
													return int32(0)
												} else {
													v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
													v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 48, 4)))
													v170 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
													v172 = base.F64_mul(v170, float64(1000))
													if base.F64_lt(v172, float64(0)) != 0 {
														v175 = float64(-1)
													} else {
														v175 = v172
													}
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 68, 4)))
													v178 = m.T0[v177].(func(*base.Module, int32, float64) int32)(m, v168, v175)
													mBase = m.M
													v179 = m.ExcPending
													if v179 != 0 {
														return int32(0)
													} else {
														v180 = F__Z25schema_table_store_recordP3THDP5TABLE(m, v8, l2)
														mBase = m.M
														v181 = m.ExcPending
														if v181 != 0 {
															return int32(0)
														} else {
															return v180
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL32innobase_check_foreign_key_indexP18Alter_inplace_infoP12dict_index_tP12dict_table_tPPKcP5trx_tPP14dict_foreign_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	v15 = l2 + int32(196)
	if v13 != v15 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1500, 4))) = l1
	return int32(1)
L2:
	;
	v24 = v13
	goto L5
L3:
	;
	goto L4
L4:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	v111 = l2 + int32(184)
	if v109 != v111 {
		goto L25
	} else {
		goto L26
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
	if v30 != l1 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v55 != 0 {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4)))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 2))))
	v36 = int32(0)
	v40 = F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_(m, l2, l3, v32, v33&int32(1023), l1, v36, v36, v36, v36)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v40 != 0 {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4)))
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 2))))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v51 = F__ZL25innobase_find_equiv_indexPKPKcjPK6st_keyN3st_4spanIjEE(m, v44, v45&int32(1023), v48, v49, v50)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	if v51 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	goto L7
L14:
	;
	if v91 != v15 {
		v24 = v91
		goto L5
	} else {
		goto L24
	}
L15:
	;
	v64 = v55
	goto L18
L16:
	;
	goto L17
L17:
	;
	v76 = v24
	goto L21
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v68 != 0 {
		v64 = v68
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v91 = v64
	goto L14
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v76 != v82 {
		v76 = v81
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v91 = v81
	goto L14
L23:
	;
	goto L22
L24:
	;
	goto L6
L25:
	;
	v120 = v109
	goto L28
L26:
	;
	goto L27
L27:
	;
	return int32(0)
L28:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 44, 4)))
	if v126 != l1 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	if v191 != 0 {
		goto L44
	} else {
		goto L45
	}
L31:
	;
	if l6 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v136 = l5
	v138 = l6
	goto L35
L33:
	;
	goto L34
L34:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 2))))
	v162 = int32(0)
	v166 = F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_(m, l2, l3, v158, v159&int32(1023), l1, v162, v162, v162, v162)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L9
	} else {
		goto L39
	}
L35:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	if v140 == v125 {
		goto L30
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	v145 = v138 - int32(1)
	if v145 != 0 {
		v136 = v136 + int32(4)
		v138 = v145
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	if v166 != 0 {
		goto L30
	} else {
		goto L40
	}
L40:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 2))))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v175 = F__ZL25innobase_find_equiv_indexPKPKcjPK6st_keyN3st_4spanIjEE(m, v168, v169&int32(1023), v172, v173, v174)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L9
	} else {
		goto L41
	}
L41:
	;
	if v175 == int32(0) {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	goto L30
L43:
	;
	if v227 != v111 {
		v120 = v227
		goto L28
	} else {
		goto L53
	}
L44:
	;
	v200 = v191
	goto L47
L45:
	;
	goto L46
L46:
	;
	v212 = v120
	goto L50
L47:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	if v204 != 0 {
		v200 = v204
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v227 = v200
	goto L43
L50:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	if v212 != v218 {
		v212 = v217
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v227 = v217
	goto L43
L52:
	;
	goto L51
L53:
	;
	goto L29
}
func F__ZL32prepare_record_for_error_messageiP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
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
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v229 int64
	_ = v229
	var v230 int64
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v252 int32
	_ = v252
	var v255 int64
	_ = v255
	var v260 int64
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v349 int64
	_ = v349
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	v8 = m.G0
	v10 = v8 - int32(544)
	m.G0 = v10
	if l0 != int32(121) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(544)
	return
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 1))))
	if v15&int32(2) == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = F__ZN7handler11get_dup_keyEi(m, v14, int32(121))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	if base.Ui32(int32(63)) < base.Ui32(v21) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 588, 4)))
	v29 = F_my_bitmap_init(m, v10+int32(520), v10, v28)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	F__ZN5TABLE18mark_index_columnsEjP9st_bitmap(m, l1, v21, v10+int32(520))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v36 = v10 + int32(520)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if base.Ui32(v40) <= base.Ui32(v41) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v64 = v10 + int32(520)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if base.Ui32(v68) <= base.Ui32(v69) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v44 = v43
	v46 = v40
	goto L13
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v48 & (v49 ^ int64(-1))
	v54 = int32(8)
	v57 = v46 + v54
	if base.Ui32(v57) <= base.Ui32(v41) {
		v44 = v44 + v54
		v46 = v57
		goto L13
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	goto L14
L16:
	;
	v92 = v10 + int32(520)
	v95 = int32(1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	if base.Ui32(v97) < base.Ui32(v96) {
		v111 = v95
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v72 = v71
	v74 = v68
	goto L20
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v76 & (v77 ^ int64(-1))
	v82 = int32(8)
	v85 = v74 + v82
	if base.Ui32(v85) <= base.Ui32(v69) {
		v72 = v72 + v82
		v74 = v85
		goto L20
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	goto L21
L23:
	;
	if v111 != 0 {
		goto L1
	} else {
		goto L32
	}
L24:
	;
	goto L23
L25:
	;
	v100 = v96
	goto L26
L26:
	;
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	if v102 == int64(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v111 = int32(0)
	goto L24
L28:
	;
	v106 = v100 + int32(8)
	if base.Ui32(v106) <= base.Ui32(v97) {
		v100 = v106
		goto L26
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	goto L27
L31:
	;
	v111 = v95
	goto L24
L32:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 316, 4)))
	m.T0[v115].(func(*base.Module, int32, int32))(m, v112, v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
	v120 = v10 + int32(520)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4)))
	v132 = int32(63)
	v134 = int32(6)
	v135 = int32(base.Ui32(v131+v132) >> (uint(v134) % 32))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4)))
	v140 = int32(base.Ui32(v136+v132) >> (uint(v134) % 32))
	if base.Ui32(v135) < base.Ui32(v140) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 120, 4)))
	m.T0[v267].(func(*base.Module, int32, int32))(m, v264, int32(0))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L4
	} else {
		goto L65
	}
L35:
	;
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 8)))
	v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 8)))
	if base.Ui32(v131) < base.Ui32(v136) {
		goto L59
	} else {
		goto L60
	}
L36:
	;
	v142 = v135
	goto L38
L37:
	;
	v142 = v140
	goto L38
L38:
	;
	if base.Ui32(v142) < base.Ui32(int32(2)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v238 = v130
	v239 = v129
	goto L35
L40:
	;
	goto L41
L41:
	;
	v146 = v129 ^ int32(-1)
	v149 = v129 + v142<<(uint(int32(3))%32)
	v150 = int32(8)
	v151 = v149 - v150
	v153 = v129 + v150
	if base.Ui32(v153) < base.Ui32(v151) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v219 = v209
	v220 = v210
	goto L56
L43:
	;
	v209 = v130
	v210 = v129
	goto L42
L44:
	;
	v155 = v151
	goto L46
L45:
	;
	v155 = v153
	goto L46
L46:
	;
	v156 = v146 + v155
	if base.Ui32(v156) < base.Ui32(int32(152)) {
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v160 = v149 - int32(8)
	if base.Ui32(v153) < base.Ui32(v160) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v162 = v160
	goto L50
L49:
	;
	v162 = v153
	goto L50
L50:
	;
	v167 = (v162+v146)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v129) < base.Ui32(v130+v167))&base.B2i32(base.Ui32(v130) < base.Ui32(v167+v129)) != 0 {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v173 = int32(3)
	v176 = int32(base.Ui32(v156)>>(uint(v173)%32)) + int32(1)
	v178 = v176 & int32(1073741822)
	v180 = v178 << (uint(v173) % 32)
	v181 = v130 + v180
	v182 = v180 + v129
	v185 = v129
	v186 = v130
	v187 = v178
	goto L52
L52:
	;
	v193 = int32(0)
	base.Simd_p_fx108(m, v185, v186)
	v200 = int32(16)
	v205 = v187 - int32(2)
	if v205 != 0 {
		v185 = v185 + v200
		v186 = v186 + v200
		v187 = v205
		goto L52
	} else {
		goto L54
	}
L53:
	;
	if v178 == v176 {
		v238 = v181
		v239 = v182
		goto L35
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	v209 = v181
	v210 = v182
	goto L42
L56:
	;
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8))) = v229 | v230
	v233 = int32(8)
	v234 = v219 + v233
	v236 = v220 + v233
	if base.Ui32(v236) < base.Ui32(v151) {
		v219 = v234
		v220 = v236
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v238 = v234
	v239 = v236
	goto L35
L58:
	;
	goto L57
L59:
	;
	v252 = v131
	goto L61
L60:
	;
	v252 = v136
	goto L61
L61:
	;
	v255 = int64(-1)
	if v252&int32(63) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v260 = int64(-1)<<(uint(base.I64_extend_i32_u(v252))%64) ^ v255
	goto L64
L63:
	;
	v260 = v255
	goto L64
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 8))) = v248 | v249&v260
	goto L34
L65:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 404, 4)))
	switch v271 - int32(1) {
	case 0:
		goto L71
	case 1:
		goto L70
	default:
		v295 = v270
		goto L68
	}
L66:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 424, 4)))
	if v319 != 0 {
		goto L80
	} else {
		goto L81
	}
L67:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 40, 4)))
	m.T0[v315].(func(*base.Module, int32, int32, int32))(m, v312, v311, int32(0))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L4
	} else {
		goto L79
	}
L68:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 640, 4)))
	v300 = m.T0[v299].(func(*base.Module, int32, int32) int32)(m, v295, int32(0))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L4
	} else {
		goto L74
	}
L69:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v288)), 0, 4)))
	v292 = m.T0[v291].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L4
	} else {
		goto L72
	}
L70:
	;
	v283 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 352, 4))) = v283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 404, 4))) = v283
	v288 = int32(644)
	goto L69
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 388, 4))) = int32(64)
	v276 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 404, 4))) = v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 352, 4))) = v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 332, 4))) = v276
	v288 = int32(636)
	goto L69
L72:
	;
	if v292 != 0 {
		v311 = v292
		goto L67
	} else {
		goto L73
	}
L73:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v295 = v294
	goto L68
L74:
	;
	v302 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 352, 4))) = v302
	if v300 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v306 = v302
	goto L77
L76:
	;
	v306 = int32(2)
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 404, 4))) = v306
	if v300 == int32(0) {
		goto L66
	} else {
		goto L78
	}
L78:
	;
	v311 = v300
	goto L67
L79:
	;
	goto L1
L80:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	base.MemoryCopy(m, v320, v321, v319)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 124, 4)))
	v326 = F__ZN7handler10ha_rnd_posEPhS0_(m, v323, v324, v325)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L4
	} else {
		goto L83
	}
L83:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	if v329 == int32(0) {
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v334 = v329
	v336 = v328 + int32(4)
	goto L85
L85:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 100, 2))))
	v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v343)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v349)>>(uint(base.I64_extend_i32_u(v343))%64))&int64(1)) != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L1
L87:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 640, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 152, 4)))
	v360 = m.T0[v359].(func(*base.Module, int32) int32)(m, v334)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L4
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	if v377 != 0 {
		v334 = v377
		v336 = v336 + int32(4)
		goto L85
	} else {
		goto L97
	}
L90:
	;
	if v360 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	base.MemoryCopy(m, v357, v357+v356, v360)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 8, 4)))
	if v364 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 102, 1))))
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v356)), 0, 1))))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))))
	v371 = v365&(v367^v368) ^ v368
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v371)
	goto L96
L95:
	;
	goto L96
L96:
	;
	goto L89
L97:
	;
	goto L86
}
func F__ZL32sp_get_assoc_array_next_or_priorP3THDP4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int64
	_ = v110
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	if l1 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v11 == int32(1) {
			F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m, v9+int32(16), l0, l1)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if l2 != 0 {
					v36 = F_alloc_root(m, v34, int32(176))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v36 == int32(0) {
							v143 = v36
							v145 = int32(1)
						} else {
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
							v103 = F__ZN4ItemC2EP3THD(m, v36, l0)
							mBase = m.M
							v104 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 96, 4))) = v104
							v106 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 80, 4))) = v106
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 112, 1))) = uint8(v104)
							v110 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 104, 8))) = v110
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 88, 4))) = v102
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 120, 8))) = v110
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(16362360)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 84, 4))) = v103 + int32(88)
							v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 68, 2))))
							v122 = v120 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 68, 2))) = uint16(v122)
							v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 136, 8))) = v110
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 128, 4))) = v106
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 70, 2))) = uint16(v124)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 144, 1))) = uint8(v106)
							v132, v132__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v103, int32(152), v132, v132__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 168, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 148, 4))) = int32(16891880)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 132, 4))) = int32(16891860)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(16890960)
							v143 = v103
							v145 = v106
						}
						if v145 != 0 {
							v149 = int32(0)
						} else {
							v149 = v143 + int32(148)
						}
						v151 = v149
						m.G0 = v9 + int32(32)
						return v151
					}
				} else {
					v45 = F_alloc_root(m, v34, int32(176))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v45 == int32(0) {
							v143 = v45
							v145 = int32(1)
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
							v58 = F__ZN4ItemC2EP3THD(m, v45, l0)
							mBase = m.M
							v59 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 96, 4))) = v59
							v61 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 80, 4))) = v61
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 112, 1))) = uint8(v59)
							v65 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 104, 8))) = v65
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 88, 4))) = v57
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 120, 8))) = v65
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(16362360)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 84, 4))) = v58 + int32(88)
							v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 68, 2))))
							v77 = v75 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 68, 2))) = uint16(v77)
							v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 136, 8))) = v65
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 128, 4))) = v61
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 70, 2))) = uint16(v79)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 144, 1))) = uint8(v61)
							v87, v87__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v58, int32(152), v87, v87__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 168, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 148, 4))) = int32(16892864)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 132, 4))) = int32(16892844)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(16891944)
							v143 = v58
							v145 = v61
						}
						if v145 != 0 {
							v149 = int32(0)
						} else {
							v149 = v143 + int32(148)
						}
						v151 = v149
						m.G0 = v9 + int32(32)
						return v151
					}
				}
			}
		} else {
			v14 = v11
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8953159)
			if l2 != 0 {
				v22 = int32(8722917)
			} else {
				v22 = int32(8742399)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v22
			F_my_error(m, int32(1318), int32(0), v9)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v151 = v4
				m.G0 = v9 + int32(32)
				return v151
			}
		}
	} else {
		v14 = v4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8953159)
		if l2 != 0 {
			v22 = int32(8722917)
		} else {
			v22 = int32(8742399)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v22
		F_my_error(m, int32(1318), int32(0), v9)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v151 = v4
			m.G0 = v9 + int32(32)
			return v151
		}
	}
}
func F__ZL33fts_optimize_collation_fetch_nodePvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 116, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
	v9 = F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st(m, v5, l1, v7, v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZL33row_ins_check_foreign_constraintsP12dict_table_tP12dict_index_tbP8dtuple_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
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
	var v283 int32
	_ = v283
	var v285 int64
	_ = v285
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321, v321__h uint64
	_, _ = v321, v321__h
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v344 int32
	_ = v344
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v414 int32
	_ = v414
	var v421 int32
	_ = v421
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v25 = v24
	v35 = int32(0)
	goto L3
L1:
	;
	return v560
L2:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 8, 4)))
	if v528 == int32(0) {
		v560 = v512
		goto L1
	} else {
		goto L91
	}
L3:
	;
	if v25 == l0+int32(184) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if v494 == int32(0) {
		v560 = v489
		goto L1
	} else {
		goto L90
	}
L5:
	;
	goto L4
L6:
	;
	v489 = int32(0)
	v494 = v35
	goto L5
L7:
	;
	goto L8
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4)))
	if l1 != v49 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v414 != 0 {
		goto L80
	} else {
		goto L81
	}
L10:
	;
	v51 = int32(0)
	if l2&base.B2i32(v49 == v51) == v51 {
		v398 = v51
		v403 = v35
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if v49 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L12
L14:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4)))
	if v376 != 0 {
		goto L72
	} else {
		goto L73
	}
L15:
	;
	v361 = l3
	v365 = v35
	goto L14
L16:
	;
	goto L17
L17:
	;
	if v35 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(24))), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(36))), 0, 4)))
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
	v77 = v75 & int32(1023)
	v78 = int32(20)
	v79 = v77 * v78
	v83 = (v79 + v78) & int32(65528)
	v84 = v74 + v83
	if base.Ui32(v71) < base.Ui32(v84) {
		goto L25
	} else {
		goto L26
	}
L19:
	;
	v61 = F__ZL20mem_heap_create_funcmm(m, int32(1000))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	F__ZL14mem_heap_emptyP16mem_block_info_t(m, v35)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L22
	} else {
		goto L24
	}
L22:
	;
	return int32(0)
L23:
	;
	v67 = v61
	goto L18
L24:
	;
	v67 = v35
	goto L18
L25:
	;
	v88 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v67, v79+int32(16))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L22
	} else {
		goto L28
	}
L26:
	;
	v94 = v68
	v95 = v74
	v96 = v84
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(36))), 0, 4))) = v96
	v100 = v94 + v95
	v101 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 6, 2))) = uint16(v101)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 2))) = uint16(v77)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v101)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v101
	v108 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))) = v100 + v108
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 2))) = uint16(v77)
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
	v113 = int32(1023)
	v114 = v112 & v113
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 2))) = uint16(v114)
	v117 = m.G0
	v119 = v117 - v108
	m.G0 = v119
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
	if v121&v113 == v101 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(36))), 0, 4)))
	v94 = v88
	v95 = v92
	v96 = v92 + v83
	goto L27
L29:
	;
	m.G0 = v119 + int32(16)
	if v344 != 0 {
		v361 = v100
		v365 = v67
		goto L14
	} else {
		goto L71
	}
L30:
	;
	v344 = int32(1)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v141 = v101
	goto L33
L33:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v152 = v150 & int32(1023)
	v153 = int32(0)
	v154 = base.B2i32(v152 != v153)
	if v152 == v153 {
		v344 = v154
		goto L29
	} else {
		goto L35
	}
L34:
	;
	v344 = v154
	goto L29
L35:
	;
	v157 = int32(0)
	v169 = v150
	v170 = v157
	v173 = v157
	v178 = v157
	goto L37
L36:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v315 = v312 + v141*int32(20)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v317 = v316 + v173
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 16, 4))) = v318
	v320 = int32(0)
	base.Simd_p_fx0(m, v317, v315)
	v325 = v141 + int32(1)
	v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
	if base.Ui32(v325) < base.Ui32(v326&int32(1023)) {
		v141 = v325
		goto L33
	} else {
		goto L70
	}
L37:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v170)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
	v187 = int32(1023)
	v188 = v186 & v187
	if v188 != v187 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v344 = int32(0)
	goto L29
L39:
	;
	v192 = v119 + int32(8)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 52, 4)))
	v197 = v194 + v188*int32(20)
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 1, 1))))
	if v202&int32(32) != 0 {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v299 = v169
	goto L41
L41:
	;
	v307 = v178 + int32(1)
	if base.Ui32(v307) < base.Ui32(v299&int32(1023)) {
		v169 = v299
		v170 = v170 + int32(12)
		v173 = v173 + int32(20)
		v178 = v307
		goto L37
	} else {
		goto L69
	}
L42:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v141<<(uint(int32(2))%32))), 0, 4)))
	if v280 != 0 {
		goto L64
	} else {
		goto L65
	}
L43:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 72, 4)))
	if v205 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 52, 4)))
	v241 = base.I32_div_s(v197-v238, int32(20))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 68, 4)))
	if v242 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8))) = int64(0)
	goto L42
L47:
	;
	goto L48
L48:
	;
	v210 = F_strlen(m, v205)
	mBase = m.M
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 56, 4)))
	if v211 != v197 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v219 = v205
	v220 = v210
	v221 = (v197 - v211) >> (uint(int32(5)) % 32)
	goto L52
L50:
	;
	v232 = v205
	v233 = v210
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v233
	goto L42
L52:
	;
	v224 = int32(1)
	v225 = v219 + v220 + v224
	v226 = F_strlen(m, v225)
	mBase = m.M
	v228 = v221 - v224
	if v228 != 0 {
		v219 = v225
		v220 = v226
		v221 = v228
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v232 = v225
	v233 = v226
	goto L51
L54:
	;
	goto L53
L55:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8))) = int64(0)
	goto L42
L56:
	;
	goto L57
L57:
	;
	v247 = F_strlen(m, v242)
	mBase = m.M
	if v197 != v238 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v252 = v242
	v253 = v247
	v254 = v241
	goto L61
L59:
	;
	v265 = v242
	v266 = v247
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v266
	goto L42
L61:
	;
	v257 = int32(1)
	v258 = v252 + v253 + v257
	v259 = F_strlen(m, v258)
	mBase = m.M
	v261 = v254 - v257
	if v261 != 0 {
		v252 = v258
		v253 = v259
		v254 = v261
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v265 = v258
	v266 = v259
	goto L60
L63:
	;
	goto L62
L64:
	;
	v281 = F_strlen(m, v280)
	mBase = m.M
	v283 = v281
	goto L66
L65:
	;
	v283 = int32(0)
	goto L66
L66:
	;
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 8)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4)))
	v294 = m.T0[v293].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v285), base.I32_wrap_i64(int64(base.Ui64(v285)>>(uint(int64(32))%64))), v280, v283, int32(0))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L22
	} else {
		goto L67
	}
L67:
	;
	if v294 == int32(0) {
		goto L36
	} else {
		goto L68
	}
L68:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v299 = v298
	goto L41
L69:
	;
	goto L38
L70:
	;
	goto L34
L71:
	;
	v512 = int32(34)
	v517 = v67
	goto L2
L72:
	;
	v378 = F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t(m, int32(1), v48, v361, l4)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L22
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 4)))
	v381 = int32(0)
	v383 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v380, v381, v381)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L22
	} else {
		goto L76
	}
L75:
	;
	v398 = v378
	v403 = v365
	goto L9
L76:
	;
	v386 = F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t(m, int32(1), v48, v361, l4)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L22
	} else {
		goto L77
	}
L77:
	;
	if v383 == int32(0) {
		v398 = v386
		v403 = v365
		goto L9
	} else {
		goto L78
	}
L78:
	;
	v392 = base.AtomicRmwSub32(m, v383, int32(352), int32(1))
	v398 = v386
	v403 = v365
	goto L9
L79:
	;
	if v398 == int32(0) {
		v25 = v461
		v35 = v403
		goto L3
	} else {
		goto L89
	}
L80:
	;
	v421 = v414
	goto L83
L81:
	;
	goto L82
L82:
	;
	v437 = v25
	goto L86
L83:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	if v436 != 0 {
		v421 = v436
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v461 = v421
	goto L79
L86:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 8, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	if v437 != v459 {
		v437 = v458
		goto L86
	} else {
		goto L88
	}
L87:
	;
	v461 = v458
	goto L79
L88:
	;
	goto L87
L89:
	;
	v489 = v398
	v494 = v403
	goto L5
L90:
	;
	v512 = v489
	v517 = v494
	goto L2
L91:
	;
	v531 = v528
	goto L92
L92:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v517, v531)
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L22
	} else {
		goto L94
	}
L93:
	;
	v560 = v512
	goto L1
L94:
	;
	if v552 != 0 {
		v531 = v552
		goto L92
	} else {
		goto L95
	}
L95:
	;
	goto L93
}
func F__ZL34get_partition_id_linear_hash_nosubP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = F__ZL23get_part_id_linear_hashP14partition_infojP4ItemPjPx(m, l0, v4, v5, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZL34get_schema_key_period_usage_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v70 int32
	_ = v70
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v118 int32
	_ = v118
	v7 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 808, 4)))
	if v13 == v7 {
		v118 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v118
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 644, 4)))
	if v16 == int32(0) {
		v118 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 260, 4)))
	v24 = v19 + int32(60)
	v31 = int32(1)
	goto L4
L4:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(27))), 0, 1))))
	if v36 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v118 = v104
	goto L1
L6:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, v40, int32(8609852), int32(3), v44)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v104 = int32(0)
	goto L8
L8:
	;
	if v104 != 0 {
		v118 = v104
		goto L1
	} else {
		goto L18
	}
L9:
	;
	return int32(0)
L10:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 48, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32) int32)(m, v52, v53, v54, v44)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(4))), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32, int32, int32, int32) int32)(m, v60, v63, v64, v44)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 48, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32, int32, int32) int32)(m, v70, int32(8609852), int32(3), v44)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32) int32)(m, v78, v79, v80, v44)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 20, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 48, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32) int32)(m, v86, v87, v88, v44)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 808, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 812, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32, int32, int32) int32)(m, v94, v95, v96, v44)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v101 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v104 = v101
	goto L8
L18:
	;
	if base.B2i32(base.Ui32(v16) <= base.Ui32(v31)) == int32(0) {
		v24 = v24 + int32(120)
		v31 = v31 + int32(1)
		goto L4
	} else {
		goto L19
	}
L19:
	;
	goto L5
}
func F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v217 int32
	_ = v217
	var v226 int64
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v275 int64
	_ = v275
	var v277 int32
	_ = v277
	var v286 int32
	_ = v286
	var v289 int64
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v320 int64
	_ = v320
	var v322 int32
	_ = v322
	var v331 int32
	_ = v331
	var v334 int64
	_ = v334
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int64
	_ = v376
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(42))), 0, 1))))
	if int32(0) <= v19 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v13 + int32(16)
	return l0
L4:
	;
	v22 = int32(-5)
	goto L6
L5:
	;
	v22 = int32(-4)
	goto L6
L6:
	;
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v22)), 0, 2))))
	v28 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v13+int32(12), int32(27587688), l1)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	v33 = l0 + int32(88)
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v40&int32(15) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	if v181 != 0 {
		goto L59
	} else {
		goto L60
	}
L12:
	;
	goto L10
L13:
	;
	v46 = int32(10)
	v48 = base.AtomicRmwCmpxchg32(m, v33, int32(4), int32(0), v46)
	v181 = v48 & v46
	goto L12
L14:
	;
	goto L15
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v54 = v52 & int32(1073741823)
	v55 = m.G1
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(4))), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 20, 4)))
	if v54 != v59 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v181 = v174
	goto L12
L17:
	;
	v174 = v168
	goto L16
L18:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4))) = v144
	v147 = v58 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v147
	v150 = l0 + int32(104)
	if v144 != v147 {
		goto L55
	} else {
		goto L56
	}
L19:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v131 == int32(0) {
		v141 = v128
		goto L18
	} else {
		goto L51
	}
L20:
	;
	v84 = int32(56)
	if v54 == int32(1073741822) {
		v168 = v84
		goto L17
	} else {
		goto L27
	}
L21:
	;
	if v51&int32(8) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v51&int32(3) != int32(1) {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	if int32(0) <= v65 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4))) = int32(0)
	v128 = v52 & int32(1073741824)
	goto L19
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v77) {
		v168 = int32(6)
		goto L17
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4))) = v77 + int32(1)
	v174 = int32(0)
	goto L16
L27:
	;
	if v54 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v51&int32(128) != 0 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	if v52 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v174 = int32(10)
	goto L16
L32:
	;
	if v51&int32(4) != 0 {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 76, 4)))
	if v96 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v109 = v59
	goto L36
L36:
	;
	v114 = base.AtomicRmwCmpxchg32(m, v33, int32(4), v52, v109|v52&int32(1073741824))
	if v52 != v114 {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 76, 4))) = int32(-12)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 80, 4))) = l0 + int32(104)
	if v101 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v107 = v59 | int32(-2147483648)
	goto L42
L41:
	;
	v107 = v59
	goto L42
L42:
	;
	v109 = v107
	goto L36
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 80, 4))) = int32(0)
	v118 = int32(12)
	if v51&v118 == v118 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if v51&int32(8) == int32(0) {
		v141 = v52
		goto L18
	} else {
		goto L50
	}
L46:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v122 != 0 {
		v168 = v84
		goto L17
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v174 = int32(10)
	goto L16
L49:
	;
	goto L48
L50:
	;
	v128 = v52
	goto L19
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 80, 4))) = int32(0)
	if v51&int32(4) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v140 = int32(56)
	goto L54
L53:
	;
	v140 = int32(10)
	goto L54
L54:
	;
	v174 = v140
	goto L16
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144-int32(4))), 0, 4))) = v150
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 72, 4))) = v150
	v156 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 80, 4))) = v156
	if v141 == v156 {
		v168 = v156
		goto L17
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4))) = int32(0)
	v168 = int32(62)
	goto L17
L59:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v33)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L7
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v188 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v188 == int32(5) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L61
L63:
	;
	goto L114
L64:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v194 = int32(8)
	v202 = int32(base.Ui32((v24<<(uint(v194)%32)|int32(base.Ui32(v24)>>(uint(v194)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	v203 = int32(0)
	if v193 == v203 {
		v363 = v203
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v363 != 0 {
		goto L63
	} else {
		goto L108
	}
L66:
	;
	goto L65
L67:
	;
	v217 = v193
	goto L68
L68:
	;
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 40, 8)))
	if v226 != l1 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v235 = int32(base.Ui32(v202) >> (uint(int32(3)) % 32))
	v239 = int32(16874739)
	if v202 != int32(1) {
		goto L77
	} else {
		goto L78
	}
L70:
	;
	goto L69
L71:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 16, 4)))
	if v233 != 0 {
		v217 = v233
		goto L68
	} else {
		goto L75
	}
L72:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 48, 4)))
	if base.Ui32(v228) <= base.Ui32(v202) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+int32(base.Ui32(v202)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(v202&int32(7))%32)&v231 != 0 {
		goto L70
	} else {
		goto L74
	}
L74:
	;
	goto L71
L75:
	;
	v363 = v203
	goto L66
L76:
	;
	v363 = v346
	goto L66
L77:
	;
	v249 = v217
	goto L80
L78:
	;
	goto L79
L79:
	;
	v299 = v217
	goto L96
L80:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	if v258 != l0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 40, 8)))
	v277 = v249
	goto L90
L83:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 56, 4)))
	if v260&int32(2304) != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	if int32(1024)&v260 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v267 = int32(0)
	goto L87
L86:
	;
	v267 = v260 & int32(1536)
	goto L87
L87:
	;
	if v267 != 0 {
		goto L82
	} else {
		goto L88
	}
L88:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v260&int32(7)*int32(5))), 0, 1))))
	if v273 != 0 {
		v346 = v249
		goto L76
	} else {
		goto L89
	}
L89:
	;
	goto L82
L90:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 16, 4)))
	if v286 == int32(0) {
		v363 = v203
		goto L66
	} else {
		goto L92
	}
L91:
	;
	v249 = v286
	goto L80
L92:
	;
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 40, 8)))
	if v289 != v275 {
		v277 = v286
		goto L90
	} else {
		goto L93
	}
L93:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 48, 4)))
	if base.Ui32(v291) <= base.Ui32(v202) {
		v277 = v286
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+v235)), 64, 1))))
	if int32(1)<<(uint(v202&int32(7))%32)&v294 == int32(0) {
		v277 = v286
		goto L90
	} else {
		goto L95
	}
L95:
	;
	goto L91
L96:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	if v308 != l0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 40, 8)))
	v322 = v299
	goto L102
L99:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 56, 4)))
	if v310&int32(2304) != 0 {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v310&int32(7)*int32(5))), 0, 1))))
	if v318 != 0 {
		v346 = v299
		goto L76
	} else {
		goto L101
	}
L101:
	;
	goto L98
L102:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16, 4)))
	if v331 == int32(0) {
		v363 = v203
		goto L66
	} else {
		goto L104
	}
L103:
	;
	v299 = v331
	goto L96
L104:
	;
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 40, 8)))
	if v334 != v320 {
		v322 = v331
		goto L102
	} else {
		goto L105
	}
L105:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 48, 4)))
	if base.Ui32(v336) < base.Ui32(int32(2)) {
		v322 = v331
		goto L102
	} else {
		goto L106
	}
L106:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331+v235)), 64, 1))))
	if v340&int32(2) == int32(0) {
		v322 = v331
		goto L102
	} else {
		goto L107
	}
L107:
	;
	goto L103
L108:
	;
	goto L109
L109:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m, int32(16874696), int32(1027), v193, l1, (int32(0)-v369)&l3, v202, l4, l0, int32(1))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L63
L111:
	;
	v375 = int32(m.ExcTag)
	v376 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN9LockGuardD2Ev(m, v28)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L7
	} else {
		goto L113
	}
L112:
	;
	goto L110
L113:
	;
	{
		m.ExcTag = uint32(v375)
		m.ExcVals[0] = uint64(v376)
		m.ExcPending = 1
	}
	goto L7
L114:
	;
	v385 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v389 = int32(0)
	v390 = base.AtomicRmwSub32(m, v189&int32(-64), v389, int32(-2147483648))
	v391 = int32(27587640)
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
	if v393 == v389 {
		goto L118
	} else {
		goto L119
	}
L115:
	;
	goto L127
L117:
	;
	v418 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L115
L118:
	;
	v397 = F___private_cond_signal(m, v391, int32(1))
	mBase = m.M
	goto L117
L119:
	;
	goto L120
L120:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
	if v398 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v400 = int32(27587648)
	goto L124
L122:
	;
	goto L123
L123:
	;
	goto L117
L124:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
	v407 = base.AtomicRmwCmpxchg32(m, v400, int32(0), v403, v403+int32(1))
	if v403 != v407 {
		goto L124
	} else {
		goto L126
	}
L125:
	;
	F___wasilibc_futex_wake_wasix(m, v400, int32(1))
	mBase = m.M
	goto L123
L126:
	;
	goto L125
L127:
	;
	v422 = int32(27587584)
	goto L131
L128:
	;
	v460 = base.AtomicRmwSub32(m, l0, int32(64), int32(1))
	goto L143
L130:
	;
	goto L128
L131:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v434 = int32(1)
	v438 = v433 & int32(2147483647)
	if v438 != v434 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if v445 != 0 {
		goto L140
	} else {
		goto L141
	}
L133:
	;
	v441 = v433 - v434
	goto L135
L134:
	;
	v441 = int32(0)
	goto L135
L135:
	;
	if v438 != int32(2147483647) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v445 = v441
	goto L138
L137:
	;
	v445 = int32(0)
	goto L138
L138:
	;
	v447 = base.AtomicRmwCmpxchg32(m, v422, int32(0), v433, v445)
	if v447 != v433 {
		goto L131
	} else {
		goto L139
	}
L139:
	;
	goto L132
L140:
	;
	goto L130
L141:
	;
	v449 = int32(0)
	if base.B2i32(v432 == v449)&base.B2i32(v449 <= v433) != 0 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	F___wasilibc_futex_wake_wasix(m, v422, v438)
	mBase = m.M
	goto L140
L143:
	;
	v461 = F___pthread_mutex_unlock(m, v33)
	mBase = m.M
	goto L144
L144:
	;
	goto L3
}
func F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if base.Ui32(v10-int32(329)) < base.Ui32(int32(4)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8885775), int32(8702402), int32(169))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L23
	} else {
		goto L39
	}
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+l4*int32(336))), 0, 4)))
	if l0 == int32(1) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	if base.Ui32(v10-int32(60)) < base.Ui32(int32(3)) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v10-int32(266)) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L2
L6:
	;
	return v109
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v50 != int32(16) {
		v69 = v49
		goto L18
	} else {
		goto L19
	}
L8:
	;
	if base.Ui32(v10-int32(329)) < base.Ui32(int32(2)) {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v37 = int32(0)
	switch v10 - int32(60) {
	case 0, 2:
		goto L7
	case 1:
		v109 = v37
		goto L6
	default:
		goto L13
	}
L11:
	;
	if v10 == int32(61) {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v109 = int32(0)
	goto L6
L13:
	;
	if base.Ui32(v10-int32(330)) < base.Ui32(int32(2)) {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(int32(1)) < base.Ui32(v10-int32(266)) {
		v109 = v37
		goto L6
	} else {
		goto L15
	}
L15:
	;
	goto L7
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v106
	v109 = v104
	goto L6
L17:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v104 = v62
	v106 = v103
	goto L16
L18:
	;
	v70 = int32(0)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(8))), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v74 != int32(16) {
		v109 = v70
		goto L6
	} else {
		goto L26
	}
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 4)))
	if v53 != int32(96) {
		v69 = v49
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 80, 4)))
	if v56 != v27 {
		v69 = v49
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 84, 4)))
	if v58 != l1 {
		v69 = v49
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(8))), 0, 4)))
	v63 = F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m, v62, l3, l4)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	if v63 != 0 {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v69 = v67
	goto L18
L26:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 4)))
	if v77 != int32(96) {
		v109 = v70
		goto L6
	} else {
		goto L27
	}
L27:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 80, 4)))
	if v80 != v27 {
		v109 = v70
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 84, 4)))
	if v82 != l1 {
		v109 = v70
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v84 = F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m, v69, l3, l4)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	if v84 == int32(0) {
		v109 = v70
		goto L6
	} else {
		goto L31
	}
L31:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	switch v89 - int32(60) {
	case 0:
		v104 = v69
		v106 = int32(62)
		goto L16
	case 1:
		goto L35
	case 2:
		goto L36
	default:
		goto L37
	}
L32:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702402), int32(68))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L23
	} else {
		goto L38
	}
L33:
	;
	v104 = v69
	v106 = int32(267)
	goto L16
L34:
	;
	v104 = v69
	v106 = int32(266)
	goto L16
L35:
	;
	v104 = v69
	v106 = int32(61)
	goto L16
L36:
	;
	v104 = v69
	v106 = int32(60)
	goto L16
L37:
	;
	switch v89 - int32(266) {
	case 0:
		goto L33
	case 1:
		goto L34
	default:
		goto L32
	}
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL37partition_multi_range_key_skip_recordPvS_Ph(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1784, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1788, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32) int32)(m, v5, v6, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZL38test_if_equality_guarantees_uniquenessP4ItemS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 284, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
			v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v22)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
					v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4)))
						v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v30)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							if v26 == v34 {
								v60 = v26
							} else {
								v38 = int32(3)
								if v26 == v38 {
									v58 = v38
								} else {
									if v34 == int32(3) {
										v58 = v38
									} else {
										v43 = int32(5)
										if v26 == v43 {
											v58 = v43
										} else {
											if v34 == int32(5) {
												v58 = v43
											} else {
												switch v26 - int32(2) {
												case 0, 2:
													if (v34-int32(2))&int32(-3) != 0 {
														v57 = int32(1)
													} else {
														v57 = int32(4)
													}
													v58 = v57
												default:
													v58 = int32(1)
												}
											}
										}
									}
								}
								v60 = v58
							}
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 92, 4)))
							v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
								v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v63)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									if v60 != v67 {
										return int32(0)
									} else {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 92, 4)))
										v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 56, 4)))
											v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, v74)
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int32(0)
											} else {
												if v78 != 0 {
													return int32(1)
												} else {
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
													return base.B2i32(v82 == v83)
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
			v12 = m.T0[v11].(func(*base.Module, int32) int64)(m, l1)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v12&int64(-4611686018427387905) == int64(0) {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
					v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
						v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v22)
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							return int32(0)
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
							v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4)))
								v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v30)
								mBase = m.M
								v35 = m.ExcPending
								if v35 != 0 {
									return int32(0)
								} else {
									if v26 == v34 {
										v60 = v26
									} else {
										v38 = int32(3)
										if v26 == v38 {
											v58 = v38
										} else {
											if v34 == int32(3) {
												v58 = v38
											} else {
												v43 = int32(5)
												if v26 == v43 {
													v58 = v43
												} else {
													if v34 == int32(5) {
														v58 = v43
													} else {
														switch v26 - int32(2) {
														case 0, 2:
															if (v34-int32(2))&int32(-3) != 0 {
																v57 = int32(1)
															} else {
																v57 = int32(4)
															}
															v58 = v57
														default:
															v58 = int32(1)
														}
													}
												}
											}
										}
										v60 = v58
									}
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 92, 4)))
									v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
										v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v63)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											if v60 != v67 {
												return int32(0)
											} else {
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 92, 4)))
												v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return int32(0)
												} else {
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
													v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 56, 4)))
													v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, v74)
													mBase = m.M
													v79 = m.ExcPending
													if v79 != 0 {
														return int32(0)
													} else {
														if v78 != 0 {
															return int32(1)
														} else {
															v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
															return base.B2i32(v82 == v83)
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F__ZL39innobase_start_trx_and_assign_read_viewP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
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
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v177 int32
	_ = v177
	v7 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m, v7, int32(0))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
			if v15 == int32(1) {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))))
				v20 = v18 & int32(252)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))) = uint8(v20)
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(138), int32(8843759), int32(0))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4)))
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 8)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					v64 = v50 + int32(20)
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v70 = l0 + v67<<(uint(int32(5))%32)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(0))), 7560, 4)))
					if v74 != 0 {
					} else {
						v76 = v70 + int32(7556)
						v77 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 1))) = uint8(v77)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v45
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v80
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v76
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
						v87 = v83 | base.B2i32(v84 == v77)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v87)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 4)))
						if v90 == int32(-1) {
							v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 68, 8))) = v93
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 4))) = v96
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 56, 8))) = int64(7235411361152596301)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 52, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 8))) = int64(85899345921)
						} else {
						}
						if v45 == int32(27471048) {
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4)))
							if v106 != 0 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
							}
						}
					}
					v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1433, 1))))
					if v110 != 0 {
					} else {
						v111 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1433, 1))) = uint8(v111)
						v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
						if v113&int32(24) == int32(0) {
						} else {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
							v123 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v122 | v123
							v127 = v121 + int32(4)
							v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
							if v128 != v123 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v122 | int32(8193)
							}
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							v141 = l0 + v138<<(uint(int32(5))%32)
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(12))), 7560, 4)))
							if v145 != 0 {
							} else {
								v147 = v141 + int32(7568)
								v148 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 1))) = uint8(v148)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v45
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v151
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4))) = v147
								v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
								v158 = v154 | base.B2i32(v155 == v148)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v158)
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 44, 4)))
								if v161 == int32(-1) {
									v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 68, 8))) = v164
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 64, 4))) = v167
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 56, 8))) = int64(7235411361152596301)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 52, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 44, 8))) = int64(85899345921)
								} else {
								}
								if v45 == int32(27471048) {
								} else {
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4)))
									if v177 != 0 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
									}
								}
							}
						}
					}
					return int32(0)
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10356, 4)))
				v24 = v22 & int32(3)
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))))
				v28 = v24 | v25&int32(252)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))) = uint8(v28)
				if v24 == int32(0) {
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(138), int32(8843759), int32(0))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4)))
						v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 8)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
						v64 = v50 + int32(20)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						v70 = l0 + v67<<(uint(int32(5))%32)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(0))), 7560, 4)))
						if v74 != 0 {
						} else {
							v76 = v70 + int32(7556)
							v77 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 1))) = uint8(v77)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v45
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v76
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
							v87 = v83 | base.B2i32(v84 == v77)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v87)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 4)))
							if v90 == int32(-1) {
								v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 68, 8))) = v93
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 4))) = v96
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 56, 8))) = int64(7235411361152596301)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 52, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 8))) = int64(85899345921)
							} else {
							}
							if v45 == int32(27471048) {
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4)))
								if v106 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
								}
							}
						}
						v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1433, 1))))
						if v110 != 0 {
						} else {
							v111 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1433, 1))) = uint8(v111)
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
							if v113&int32(24) == int32(0) {
							} else {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
								v123 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v122 | v123
								v127 = v121 + int32(4)
								v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
								if v128 != v123 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v122 | int32(8193)
								}
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
								v141 = l0 + v138<<(uint(int32(5))%32)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(12))), 7560, 4)))
								if v145 != 0 {
								} else {
									v147 = v141 + int32(7568)
									v148 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 1))) = uint8(v148)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v45
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v151
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4))) = v147
									v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
									v158 = v154 | base.B2i32(v155 == v148)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v158)
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 44, 4)))
									if v161 == int32(-1) {
										v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 68, 8))) = v164
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 64, 4))) = v167
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 56, 8))) = int64(7235411361152596301)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 52, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 44, 8))) = int64(85899345921)
									} else {
									}
									if v45 == int32(27471048) {
									} else {
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4)))
										if v177 != 0 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
										}
									}
								}
							}
						}
						return int32(0)
					}
				} else {
					F__ZN8ReadView4openEP5trx_t(m, v7+int32(1344), v7)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4)))
						v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 8)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
						v64 = v50 + int32(20)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						v70 = l0 + v67<<(uint(int32(5))%32)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(0))), 7560, 4)))
						if v74 != 0 {
						} else {
							v76 = v70 + int32(7556)
							v77 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 1))) = uint8(v77)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v45
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v76
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
							v87 = v83 | base.B2i32(v84 == v77)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v87)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 4)))
							if v90 == int32(-1) {
								v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 68, 8))) = v93
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 64, 4))) = v96
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 56, 8))) = int64(7235411361152596301)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 52, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 8))) = int64(85899345921)
							} else {
							}
							if v45 == int32(27471048) {
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4)))
								if v106 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
								}
							}
						}
						v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1433, 1))))
						if v110 != 0 {
						} else {
							v111 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1433, 1))) = uint8(v111)
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
							if v113&int32(24) == int32(0) {
							} else {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
								v123 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v122 | v123
								v127 = v121 + int32(4)
								v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
								if v128 != v123 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v122 | int32(8193)
								}
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
								v141 = l0 + v138<<(uint(int32(5))%32)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(12))), 7560, 4)))
								if v145 != 0 {
								} else {
									v147 = v141 + int32(7568)
									v148 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 1))) = uint8(v148)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v45
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v151
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4))) = v147
									v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
									v158 = v154 | base.B2i32(v155 == v148)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v158)
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 44, 4)))
									if v161 == int32(-1) {
										v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 68, 8))) = v164
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 64, 4))) = v167
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 56, 8))) = int64(7235411361152596301)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 52, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 44, 8))) = int64(85899345921)
									} else {
									}
									if v45 == int32(27471048) {
									} else {
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4)))
										if v177 != 0 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
										}
									}
								}
							}
						}
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZL39innodb_default_encryption_key_id_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v9 == int32(1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v9
		m.G0 = v7 + int32(16)
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			if v14 != int32(-1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v9
				m.G0 = v7 + int32(16)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v9
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8648070), v7)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v9
					m.G0 = v7 + int32(16)
					return
				}
			}
		}
	}
}
func F__ZL3cmpPK25st_mysql_const_lex_stringS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v4 != v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	if v4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = int32(0)
	if v4 == v15 {
		v39 = v15
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return base.B2i32(v39 != int32(0))
L8:
	;
	goto L7
L9:
	;
	v20 = v13
	v21 = v14
	v22 = v4
	goto L10
L10:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v26 == v27 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v39 = v26 - v27
	goto L8
L12:
	;
	v29 = int32(1)
	v34 = v22 - v29
	if v34 != 0 {
		v20 = v20 + v29
		v21 = v21 + v29
		v22 = v34
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	v39 = v15
	goto L8
}

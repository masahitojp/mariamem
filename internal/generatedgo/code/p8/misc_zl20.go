package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL20buf_LRU_remove_blockP10buf_page_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	v6 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740664, 0, 4)))
	if v8 == l0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740664, 0, 4))) = v11
	goto L3
L2:
	;
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740672, 0, 4)))
	if v14 == l0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740672, 0, 4))) = v17
	goto L6
L5:
	;
	goto L6
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if v20 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L8:
	;
	goto L11
L9:
	;
	goto L10
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740688, 0, 4)))
	v37 = l0 + v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v38 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L7
L15:
	;
	return
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	if v45 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v36)), 0, 4))) = v40
	v45 = v40
	goto L17
L19:
	;
	goto L20
L20:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740684, 0, 4))) = v43
	v45 = v43
	goto L17
L21:
	;
	v48 = v45 + v36
	goto L23
L22:
	;
	v48 = int32(18740676)
	goto L23
L23:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v49
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = int64(0)
	v53 = int32(18740676)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4))) = v55 - int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4)))
	if v60 == l0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	return
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664667), int32(8701654), int32(451))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L15
	} else {
		goto L73
	}
L26:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L15
	} else {
		goto L72
	}
L27:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8653984), int32(8701654), int32(572))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L15
	} else {
		goto L71
	}
L28:
	;
	if v34 == int32(0) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v76 = base.AtomicLoad32_16u(m, l0, int32(178))
	v77 = int32(18739916)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739916, 0, 4)))
	v82 = v76 & int32(7)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v82 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4))) = v34
	v68 = base.AtomicRmwOr32_16u(m, v34, int32(178), int32(32))
	v69 = int32(18740696)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v71 + int32(1)
	goto L30
L32:
	;
	v86 = int32(512) << (uint(v82) % 32)
	goto L34
L33:
	;
	v86 = v85
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739916, 0, 4))) = v79 - v86
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v89 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(v127) <= base.Ui32(int32(511)) {
		goto L46
	} else {
		goto L47
	}
L36:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v92 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4)))
	if v96 == int32(0) {
		goto L26
	} else {
		goto L38
	}
L38:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740712, 0, 4)))
	v101 = l0 + v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	if v102 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v109 != 0 {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v100)), 0, 4))) = v104
	v109 = v104
	goto L39
L41:
	;
	goto L42
L42:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740708, 0, 4))) = v107
	v109 = v107
	goto L39
L43:
	;
	v112 = v109 + v100
	goto L45
L44:
	;
	v112 = int32(18740700)
	goto L45
L45:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = v113
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8))) = int64(0)
	v117 = int32(18740700)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4))) = v119 - int32(1)
	goto L35
L46:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4)))
	if v131 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v150 = base.AtomicLoad32_16u(m, l0, int32(178))
	if v150&int32(32) != 0 {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	v132 = v131
	goto L52
L50:
	;
	goto L51
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 8))) = int64(0)
	goto L24
L52:
	;
	v139 = base.AtomicRmwAnd32_16u(m, v132, int32(178), int32(-33))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 196, 4)))
	if v140 != 0 {
		v132 = v140
		goto L52
	} else {
		goto L54
	}
L53:
	;
	goto L51
L54:
	;
	goto L53
L55:
	;
	v153 = int32(18740696)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v155 - int32(1)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4)))
	if v160 == int32(0) {
		goto L25
	} else {
		goto L58
	}
L58:
	;
	v164 = v127 - int32(25)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739964, 0, 4)))
	v169 = int32(base.Ui32(v166*v127) >> (uint(int32(10)) % 32))
	if base.Ui32(v164) < base.Ui32(v169) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v171 = v164
	goto L61
L60:
	;
	v171 = v169
	goto L61
L61:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	v176 = v175
	v177 = v160
	goto L62
L62:
	;
	if base.Ui32(v176+int32(20)) < base.Ui32(v171) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664676), int32(8701654), int32(480))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L15
	} else {
		goto L70
	}
L64:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4)))
	if v212 != 0 {
		v176 = v209
		v177 = v212
		goto L62
	} else {
		goto L69
	}
L65:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4))) = v185
	v187 = int32(18740696)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	v191 = v189 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v191
	v195 = base.AtomicRmwOr32_16u(m, v185, int32(178), int32(32))
	v209 = v191
	goto L64
L66:
	;
	goto L67
L67:
	;
	if base.Ui32(v176) <= base.Ui32(v171+int32(20)) {
		goto L24
	} else {
		goto L68
	}
L68:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4))) = v198
	v200 = int32(18740696)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	v204 = v202 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v204
	v208 = base.AtomicRmwAnd32_16u(m, v177, int32(178), int32(-33))
	v209 = v204
	goto L64
L69:
	;
	goto L63
L70:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL20buffer_pool_load_nowP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v5 == int32(0) {
		return
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
		if v9 != 0 {
			return
		} else {
			v11 = F___pthread_mutex_unlock(m, int32(27404240))
			mBase = m.M
			v13 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617157, 0, 1))) = uint8(v13)
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617388, 0, 1))))
			if v16 == int32(0) {
				v32 = F___pthread_mutex_lock(m, int32(27404240))
				mBase = m.M
				return
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617376, 0, 4)))
				if int32(0) < v20 {
					v32 = F___pthread_mutex_lock(m, int32(27404240))
					mBase = m.M
					return
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
					m.T0[v27].(func(*base.Module, int32, int32))(m, v24, int32(27617288))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v32 = F___pthread_mutex_lock(m, int32(27404240))
						mBase = m.M
						return
					}
				}
			}
		}
	}
}
func F__ZL20fix_table_open_cacheP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v5 = F___pthread_mutex_unlock(m, int32(27404240))
	F__Z8tc_purgev(m)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v11 = F___pthread_mutex_lock(m, int32(27404240))
		return int32(0)
	}
}
func F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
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
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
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
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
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
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v276 int32
	_ = v276
	var v277 int64
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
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
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v397 int32
	_ = v397
	var v398 int64
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v444 int64
	_ = v444
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v468 int32
	_ = v468
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v498 int32
	_ = v498
	v7 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(800)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v21 != 0 {
		v498 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v19 + int32(800)
	return v498
L2:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v22<<(uint(int32(2))%32))), 64, 4)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	if v27 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 368, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, l2, v26, v30)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 236, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L10
	}
L6:
	;
	return int32(0)
L7:
	;
	if v33 == int32(0) {
		v498 = v7
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v78
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 2))) = uint16(v78)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v19 + int32(34)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v87
	goto L21
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 52, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if v45 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 444, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 888, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	if v49 == v53 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 57, 1))))
	if v56&int32(2) == int32(0) {
		v498 = v7
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 860, 4)))
	m.T0[v66].(func(*base.Module, int32, int32))(m, v19+int32(12), l0)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 888, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L18
	}
L18:
	;
	F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m, l2, v62, v26, v61, v19+int32(12), v73, l5, int32(2))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v498 = v7
	goto L1
L20:
	;
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 1))))
	if v478 != int32(1) {
		v498 = v468
		goto L1
	} else {
		goto L136
	}
L21:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 148, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, l5, v19+int32(12))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v379 != 0 {
		v468 = v361
		goto L20
	} else {
		goto L125
	}
L23:
	;
	v397 = int32(m.ExcTag)
	v398 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 1))))
	if v401 == int32(1) {
		goto L117
	} else {
		goto L118
	}
L24:
	;
	if v93 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v468 = int32(18558896)
	goto L20
L26:
	;
	goto L27
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 236, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L23
	} else {
		goto L30
	}
L28:
	;
	if v19+int32(12) != v93 {
		goto L41
	} else {
		goto L42
	}
L29:
	;
	v118 = int32(0)
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 57, 1))))
	if v119&int32(2) == v118 {
		v468 = v118
		goto L20
	} else {
		goto L37
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 56, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	if v104 != 0 {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 236, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L23
	} else {
		goto L33
	}
L33:
	;
	if v108 == int32(18767840) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 236, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L23
	} else {
		goto L35
	}
L35:
	;
	if v114 != int32(18767852) {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	goto L29
L37:
	;
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 860, 4)))
	m.T0[v129].(func(*base.Module, int32, int32))(m, v19+int32(4), l0)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L23
	} else {
		goto L38
	}
L38:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 888, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L23
	} else {
		goto L39
	}
L39:
	;
	F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m, l2, v125, v26, v124, v19+int32(4), v136, l5, int32(1))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L23
	} else {
		goto L40
	}
L40:
	;
	v468 = v118
	goto L20
L41:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v144
	v152 = F__ZN13Binary_string4copyERKS_(m, v19+int32(16), v93+int32(4))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L23
	} else {
		goto L44
	}
L42:
	;
	v155 = v93
	goto L43
L43:
	;
	if l4 != int32(9) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v155 = v19 + int32(12)
	goto L43
L45:
	;
	v158 = m.G0
	v160 = v158 - int32(800)
	m.G0 = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v163 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 28, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 16, 4))) = v160 + int32(34)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 32, 2))) = uint16(v163)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 20, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 12, 4))) = v162
	goto L49
L46:
	;
	goto L47
L47:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 152, 4)))
	v322 = m.T0[v321].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L23
	} else {
		goto L89
	}
L48:
	;
	m.G0 = v160 + int32(800)
	if v245 != 0 {
		goto L85
	} else {
		goto L86
	}
L49:
	;
	v176 = v155 + int32(4)
	v177 = F__ZN13Binary_string4copyERKS_(m, v160+int32(16), v176)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L48
L51:
	;
	v276 = int32(m.ExcTag)
	v277 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v160
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 32, 1))))
	if v280 == int32(1) {
		goto L77
	} else {
		goto L78
	}
L52:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 16, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 20, 4)))
	v181 = v179 + v180
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v184 = v182 + int32(766)
	v193 = v182
	v197 = v179
	goto L54
L53:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 32, 1))))
	if v246 != int32(1) {
		goto L48
	} else {
		goto L71
	}
L54:
	;
	if base.Ui32(v181) <= base.Ui32(v197) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4))) = v193 - v238
	v245 = int32(0)
	goto L53
L56:
	;
	goto L55
L57:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 104, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 20, 4)))
	v206 = m.T0[v205].(func(*base.Module, int32, int32, int32, int32) int32)(m, v162, v160+int32(8), v197, v181)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L51
	} else {
		goto L58
	}
L58:
	;
	if v206 <= int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if v206 != 0 {
		goto L56
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	switch v211 - int32(92) {
	case 0, 3:
		goto L64
	case 1, 2:
		v226 = v193
		v227 = v211
		goto L63
	default:
		goto L65
	}
L62:
	;
	v245 = int32(1)
	goto L53
L63:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 104, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
	v231 = m.T0[v230].(func(*base.Module, int32, int32, int32, int32) int32)(m, v162, v227, v226, v184)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L51
	} else {
		goto L69
	}
L64:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 104, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 24, 4)))
	v220 = m.T0[v219].(func(*base.Module, int32, int32, int32, int32) int32)(m, v162, int32(92), v193, v184)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L51
	} else {
		goto L67
	}
L65:
	;
	if v211 != int32(37) {
		v226 = v193
		v227 = v211
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	if v220 <= int32(0) {
		v245 = int32(1)
		goto L53
	} else {
		goto L68
	}
L68:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	v226 = v193 + v220
	v227 = v225
	goto L63
L69:
	;
	if v231 <= int32(0) {
		v245 = int32(1)
		goto L53
	} else {
		goto L70
	}
L70:
	;
	v193 = v226 + v231
	v197 = v197 + v206
	goto L54
L71:
	;
	v249 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 32, 1))) = uint8(v249)
	goto L72
L72:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 16, 4)))
	F_my_free(m, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L50
L74:
	;
	m.ExcPending = 0
	m.G0 = v160
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L51
	} else {
		goto L76
	}
L75:
	;
	goto L73
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L77:
	;
	v283 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 32, 1))) = uint8(v283)
	goto L80
L78:
	;
	goto L79
L79:
	;
	{
		m.ExcTag = uint32(v276)
		m.ExcVals[0] = uint64(v277)
		m.ExcPending = 1
	}
	goto L23
L80:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 16, 4)))
	F_my_free(m, v285)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L79
L82:
	;
	m.ExcPending = 0
	m.G0 = v160
	F__ZSt9terminatev(m)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L23
	} else {
		goto L84
	}
L83:
	;
	goto L81
L84:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L85:
	;
	v468 = int32(0)
	goto L20
L86:
	;
	goto L87
L87:
	;
	v301 = F__ZN6String6appendEPKcm(m, v155, int32(8911810), int32(1))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L23
	} else {
		goto L88
	}
L88:
	;
	goto L47
L89:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v326 = base.B2i32(v319 != int32(0))
	v327 = v322 + v326
	v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))))
	if base.Ui32(v328) < base.Ui32(v327) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v330 = v327
	goto L92
L91:
	;
	v330 = v328
	goto L92
L92:
	;
	v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 2))))
	v333 = base.B2i32(v328 == v331+v326)
	if v328 == v331+v326 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v334 = v330
	goto L95
L94:
	;
	v334 = v328
	goto L95
L95:
	;
	if v319 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v337 = int32(3)
	goto L98
L97:
	;
	v337 = int32(2)
	goto L98
L98:
	;
	if v328 == v331+v326 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v338 = v326
	goto L101
L100:
	;
	v338 = v337
	goto L101
L101:
	;
	v339 = v334 + v338
	v342 = F_alloc_root(m, v324, v339<<(uint(int32(1))%32))
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L23
	} else {
		goto L102
	}
L102:
	;
	if v342 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v468 = int32(0)
	goto L20
L104:
	;
	goto L105
L105:
	;
	v347 = v342 + v339
	if v319 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v348 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))) = uint8(v348)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))) = uint8(v348)
	goto L108
L107:
	;
	goto L108
L108:
	;
	if l4 == int32(9) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v356 = v355
	goto L111
L110:
	;
	v356 = int32(92)
	goto L111
L111:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 444, 4)))
	v359 = m.T0[v358].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L23
	} else {
		goto L112
	}
L112:
	;
	v361 = int32(0)
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v366 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549393, 0, 1))))
	v368 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549392, 0, 1))))
	if v328 == v331+v326 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v371 = v330
	goto L115
L114:
	;
	v371 = v328 - int32(2)
	goto L115
L115:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 108, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 4)))
	v379 = m.T0[v378].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v359, v362, v363, base.I32_extend8_s(v356), v366, v368, v371-v326, v342+v338, v347+v338, v19+int32(4), v19)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L23
	} else {
		goto L116
	}
L116:
	;
	goto L22
L117:
	;
	v404 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 1))) = uint8(v404)
	goto L120
L118:
	;
	goto L119
L119:
	;
	{
		m.ExcTag = uint32(v397)
		m.ExcVals[0] = uint64(v398)
		m.ExcPending = 1
	}
	goto L6
L120:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	F_my_free(m, v406)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L6
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	if v333 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+v326)), 0, 2))) = uint16(v419)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+v347)), 0, 2))) = uint16(v422)
	goto L128
L127:
	;
	goto L128
L128:
	;
	goto L129
L129:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v426 = F_alloc_root(m, v424, int32(64))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v426 == int32(0) {
		v468 = v361
		goto L20
	} else {
		goto L134
	}
L131:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L6
	} else {
		goto L133
	}
L132:
	;
	goto L130
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	v436 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 2, 1))) = uint8(v436)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 2))) = uint16(v436)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 56, 8))) = int64(4294967299)
	v444 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 48, 8))) = v444
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 36, 8))) = v444
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4))) = v347
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 20, 4))) = v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 16, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 8, 8))) = int64(4294967297)
	v453 = int32(18558896)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 32, 4))) = v453
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 28, 4))) = v453
	v457 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 6, 2))) = uint16(v457)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 4, 1))) = uint8(base.B2i32(v441 != v436))
	goto L135
L135:
	;
	v468 = v426
	goto L20
L136:
	;
	v481 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 1))) = uint8(v481)
	goto L137
L137:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	F_my_free(m, v483)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	v498 = v468
	goto L1
L139:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L6
	} else {
		goto L141
	}
L140:
	;
	goto L138
L141:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL20i_s_fts_deleted_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12595)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18745296)
	return int32(0)
}
func F__ZL20innodb_drop_databaseP10handlertonPc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v100 int64
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int64
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int64
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v311 int32
	_ = v311
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v370, v370__h uint64
	_, _ = v370, v370__h
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v524 int32
	_ = v524
	var v525 int64
	_ = v525
	var v527 int64
	_ = v527
	var v531 int32
	_ = v531
	var v532 int64
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int64
	_ = v550
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int64
	_ = v609
	var v611, v611__h uint64
	_, _ = v611, v611__h
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v713 int32
	_ = v713
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v907 int32
	_ = v907
	var v914 int32
	_ = v914
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v945 int32
	_ = v945
	var v950 int32
	_ = v950
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v975 int32
	_ = v975
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1055 int32
	_ = v1055
	var v1060 int32
	_ = v1060
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1075 int64
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1108 int32
	_ = v1108
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1126 int32
	_ = v1126
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1147 int32
	_ = v1147
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1190 int32
	_ = v1190
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1203 int32
	_ = v1203
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1238 int32
	_ = v1238
	var v1250 int64
	_ = v1250
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1263 int32
	_ = v1263
	var v1267 int32
	_ = v1267
	var v1271 int32
	_ = v1271
	var v1274 int64
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1295 int32
	_ = v1295
	var v1296 int64
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1303 int64
	_ = v1303
	var v1306 int32
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1316 int32
	_ = v1316
	var v1319 int64
	_ = v1319
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	v3 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(1136)
	m.G0 = v17
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(1136)
	return
L2:
	;
	v21 = F_strlen(m, l1)
	mBase = m.M
	goto L4
L3:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 104, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 112, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v24 = v21 + l1 - int32(2)
	if base.Ui32(v24) < base.Ui32(l1) {
		v51 = v24
		v52 = v3
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v29 = v24
	v30 = v3
	goto L6
L6:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v40 == int32(47) {
		v51 = v29
		v52 = v30
		goto L3
	} else {
		goto L8
	}
L7:
	;
	v51 = v46
	v52 = v44
	goto L3
L8:
	;
	v43 = int32(1)
	v44 = v30 + v43
	v46 = v29 - v43
	if base.Ui32(l1) <= base.Ui32(v46) {
		v29 = v46
		v30 = v44
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	v72 = F_my_malloc(m, v66*v52+int32(2), int32(0))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v72 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v52 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	base.MemoryCopy(m, v72, v51+int32(1), v52)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v79 = v52 + v72
	v80 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 2))) = uint16(v80)
	v82 = m.G1
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(372))), 0, 4)))
	goto L17
L17:
	;
	v86 = F__Z10trx_createv(m)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1464, 4))) = v85
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753548, 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753568, 0, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v85, v90)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1432, 1))))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1904, 8)))
	if v100&int64(67108864) == int64(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v105 = int32(8)
	goto L22
L21:
	;
	v105 = int32(0)
	goto L22
L22:
	;
	v106 = v95&int32(-9) | v105
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1432, 1))) = uint8(v106)
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1904, 8)))
	if v112&int64(134217728) == int64(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v117 = int32(16)
	goto L25
L24:
	;
	v117 = int32(0)
	goto L25
L25:
	;
	v118 = v106&int32(239) | v117
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1432, 1))) = uint8(v118)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754388, 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754396, 0, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32) int32)(m, v85, v121)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1432, 1))))
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v134 = v126&int32(251) | v129<<(uint(int32(2))%32)&int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1432, 1))) = uint8(v134)
	goto L27
L27:
	;
	v138 = int32(0)
	v142 = base.AtomicRmwCmpxchg32(m, int32(18739648), v138, v138, int32(2147483647))
	goto L31
L28:
	;
	if v142 != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	goto L28
L31:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L10
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v150 = v52 + int32(1)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739688, 0, 4)))
	if v152 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	v159 = v152
	v160 = v3
	goto L41
L39:
	;
	v325 = v3
	goto L40
L40:
	;
	goto L90
L41:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739692, 0, 4)))
	v170 = v159 - int32(1)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v170<<(uint(int32(2))%32))), 0, 4)))
	if v174 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v325 = v311
	goto L40
L43:
	;
	v178 = v174
	v182 = v160
	goto L46
L44:
	;
	v311 = v160
	goto L45
L45:
	;
	if v170 != 0 {
		v159 = v170
		v160 = v311
		goto L41
	} else {
		goto L89
	}
L46:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 12, 4)))
	if v150 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v311 = v303
	goto L45
L48:
	;
	if v189 != 0 {
		v178 = v189
		v182 = v303
		goto L46
	} else {
		goto L88
	}
L49:
	;
	if v239 != 0 {
		v303 = v182
		goto L48
	} else {
		goto L64
	}
L50:
	;
	v239 = int32(0)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v196 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	v239 = v230 - v232
	goto L49
L54:
	;
	v228 = v72
	v230 = int32(0)
	goto L53
L55:
	;
	goto L56
L56:
	;
	v200 = int32(1)
	v204 = v190 + v200
	v205 = v72
	v206 = v150 - v200
	v207 = v196
	goto L58
L57:
	;
	v228 = v224
	v230 = v226
	goto L53
L58:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if v207 != v209 {
		v224 = v205
		v226 = v207
		goto L57
	} else {
		goto L60
	}
L59:
	;
	v224 = v218
	v226 = int32(0)
	goto L57
L60:
	;
	if v209 == int32(0) {
		v224 = v205
		v226 = v207
		goto L57
	} else {
		goto L61
	}
L61:
	;
	if v206 == int32(0) {
		v224 = v205
		v226 = v207
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v215 = int32(1)
	v218 = v205 + v215
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
	if v219 != 0 {
		v204 = v204 + v215
		v205 = v218
		v206 = v206 - v215
		v207 = v219
		goto L58
	} else {
		goto L63
	}
L63:
	;
	goto L59
L64:
	;
	v241 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v178, int32(352), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 760, 4))) = v241
	if v241 != 0 {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	F__ZN2ib5errorD2Ev(m, v250)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L10
	} else {
		goto L87
	}
L66:
	;
	v293 = int32(0)
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v178, v293, v293)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L10
	} else {
		goto L86
	}
L67:
	;
	v250 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v17+int32(24))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L10
	} else {
		goto L72
	}
L68:
	;
	v243 = F__Z20lock_table_has_locksP12dict_table_t(m, v178)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L10
	} else {
		goto L69
	}
L69:
	;
	if v243 != 0 {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 760, 4)))
	if v245 == int32(0) {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	goto L67
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 912, 4))) = int32(8926175)
	goto L73
L73:
	;
	v256 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v250, v17+int32(912))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v286 = int32(m.ExcTag)
	v287 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	F__ZN2ib5errorD2Ev(m, v250)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L10
	} else {
		goto L85
	}
L76:
	;
	v260 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v256, v178+int32(12))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 760, 4)))
	if v262 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 912, 4))) = int32(8919344)
	v267 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v250, v17+int32(912))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L75
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 912, 4))) = int32(8479343)
	v283 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v250, v17+int32(912))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L75
	} else {
		goto L84
	}
L81:
	;
	v271 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v267, v17+int32(760))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L75
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 912, 4))) = int32(8490583)
	v277 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v271, v17+int32(912))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L75
	} else {
		goto L83
	}
L83:
	;
	goto L65
L84:
	;
	goto L65
L85:
	;
	{
		m.ExcTag = uint32(v286)
		m.ExcVals[0] = uint64(v287)
		m.ExcPending = 1
	}
	goto L10
L86:
	;
	v303 = v182
	goto L48
L87:
	;
	v303 = int32(11)
	goto L48
L88:
	;
	goto L47
L89:
	;
	goto L42
L90:
	;
	v332 = int32(18739648)
	goto L94
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1128, 4))) = int32(0)
	v370, v370__h = 0x0, 0x0
	v371 = int32(1112)
	base.Simd_p_v128_store(m, v17, v371, v370, v370__h)
	v375 = F__ZN10dict_stats4openEP3THD(m, v17+v371, v85)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L10
	} else {
		goto L106
	}
L93:
	;
	goto L91
L94:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v344 = int32(1)
	v348 = v343 & int32(2147483647)
	if v348 != v344 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v355 != 0 {
		goto L103
	} else {
		goto L104
	}
L96:
	;
	v351 = v343 - v344
	goto L98
L97:
	;
	v351 = int32(0)
	goto L98
L98:
	;
	if v348 != int32(2147483647) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v355 = v351
	goto L101
L100:
	;
	v355 = int32(0)
	goto L101
L101:
	;
	v357 = base.AtomicRmwCmpxchg32(m, v332, int32(0), v343, v355)
	if v357 != v343 {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	goto L95
L103:
	;
	goto L93
L104:
	;
	v359 = int32(0)
	if base.B2i32(v342 == v359)&base.B2i32(v359 <= v343) != 0 {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	F___wasilibc_futex_wake_wasix(m, v332, v348)
	mBase = m.M
	goto L103
L106:
	;
	F__Z21trx_start_for_ddl_lowP5trx_t(m, v86)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L10
	} else {
		goto L107
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1108, 4))) = int32(0)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v389 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, int32(18483584), v72, v52, v383, v17+int32(912), int32(193), v17+int32(1108))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L10
	} else {
		goto L108
	}
L108:
	;
	if v375 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	if v325 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L110:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1108, 4)))
	if v391 != 0 {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1124, 4)))
	v395 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v392, v86, int32(3), int32(0))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L10
	} else {
		goto L112
	}
L112:
	;
	if v395 != 0 {
		goto L109
	} else {
		goto L113
	}
L113:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1128, 4)))
	v400 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v397, v86, int32(3), int32(0))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L10
	} else {
		goto L114
	}
L114:
	;
	if v400 != 0 {
		goto L109
	} else {
		goto L115
	}
L115:
	;
	goto L116
L116:
	;
	v404 = int32(0)
	v408 = base.AtomicRmwCmpxchg32(m, int32(18739648), v404, v404, int32(2147483647))
	goto L120
L117:
	;
	if v408 != 0 {
		goto L123
	} else {
		goto L124
	}
L119:
	;
	goto L117
L120:
	;
	goto L122
L122:
	;
	goto L119
L123:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L10
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v415 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1439, 1))) = uint8(v415)
	v419 = F__Z16pars_info_createv(m)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L10
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v419, int32(8708477), v17+int32(912))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L10
	} else {
		goto L128
	}
L128:
	;
	v425 = F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m, v419, int32(16871888), v86)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L10
	} else {
		goto L129
	}
L129:
	;
	if v425 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v428 = F__ZN5trx_t8rollbackEPKy(m, v86, int32(0))
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L10
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v432 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1439, 1))) = uint8(v432)
	goto L135
L133:
	;
	F__Z21trx_start_for_ddl_lowP5trx_t(m, v86)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L10
	} else {
		goto L134
	}
L134:
	;
	goto L132
L135:
	;
	v434 = int32(18739648)
	goto L139
L136:
	;
	goto L109
L138:
	;
	goto L136
L139:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v446 = int32(1)
	v450 = v445 & int32(2147483647)
	if v450 != v446 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	if v457 != 0 {
		goto L148
	} else {
		goto L149
	}
L141:
	;
	v453 = v445 - v446
	goto L143
L142:
	;
	v453 = int32(0)
	goto L143
L143:
	;
	if v450 != int32(2147483647) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v457 = v453
	goto L146
L145:
	;
	v457 = int32(0)
	goto L146
L146:
	;
	v459 = base.AtomicRmwCmpxchg32(m, v434, int32(0), v445, v457)
	if v459 != v445 {
		goto L139
	} else {
		goto L147
	}
L147:
	;
	goto L140
L148:
	;
	goto L138
L149:
	;
	v461 = int32(0)
	if base.B2i32(v444 == v461)&base.B2i32(v461 <= v445) != 0 {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	F___wasilibc_futex_wake_wasix(m, v434, v450)
	mBase = m.M
	goto L148
L151:
	;
	v474 = F__Z15lock_sys_tablesP5trx_t(m, v86)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L10
	} else {
		goto L154
	}
L152:
	;
	v476 = v325
	goto L153
L153:
	;
	goto L155
L154:
	;
	v476 = v474
	goto L153
L155:
	;
	v479 = int32(0)
	v483 = base.AtomicRmwCmpxchg32(m, int32(18739648), v479, v479, int32(2147483647))
	goto L159
L156:
	;
	if v483 != 0 {
		goto L162
	} else {
		goto L163
	}
L158:
	;
	goto L156
L159:
	;
	goto L161
L161:
	;
	goto L158
L162:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L10
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v490 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1439, 1))) = uint8(v490)
	v492 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 908, 1))) = uint8(v492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 904, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 900, 4))) = v72
	if v476 == v492 {
		goto L170
	} else {
		goto L171
	}
L165:
	;
	goto L164
L166:
	;
	v551 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1439, 1))) = uint8(v551)
	goto L187
L167:
	;
	F__ZN5trx_t6commitEv(m, v86)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L10
	} else {
		goto L186
	}
L168:
	;
	v533 = int32(0)
	v535 = F__ZN5trx_t8rollbackEPKy(m, v86, v533)
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L10
	} else {
		goto L183
	}
L169:
	;
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 72, 8)))
	if v515 == int32(0) {
		goto L167
	} else {
		goto L182
	}
L170:
	;
	v498 = F__Z16pars_info_createv(m)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L10
	} else {
		goto L173
	}
L171:
	;
	v524 = v476
	goto L172
L172:
	;
	v525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 72, 8)))
	v531 = v524
	v532 = v525
	goto L168
L173:
	;
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1432, 1))))
	if v503&int32(8) != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v506 = int32(12697)
	goto L176
L175:
	;
	v506 = int32(12698)
	goto L176
L176:
	;
	F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v498, int32(8441716), v506, v17+int32(900))
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L10
	} else {
		goto L177
	}
L177:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v498, int32(8708477), v72)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L10
	} else {
		goto L178
	}
L178:
	;
	v515 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v498, int32(16878176), v86)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L10
	} else {
		goto L179
	}
L179:
	;
	if v515 != 0 {
		goto L169
	} else {
		goto L180
	}
L180:
	;
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 908, 1))))
	if v518&int32(1) == int32(0) {
		goto L169
	} else {
		goto L181
	}
L181:
	;
	v524 = int32(38)
	goto L172
L182:
	;
	v531 = v515
	v532 = v527
	goto L168
L183:
	;
	v537 = F__Z9ut_strerr7dberr_t(m, v531)
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L10
	} else {
		goto L184
	}
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v537
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v52
	F__Z15sql_print_errorPKcz(m, int32(8513475), v17)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L10
	} else {
		goto L185
	}
L185:
	;
	v548 = v533
	v550 = v532
	goto L166
L186:
	;
	v548 = int32(1)
	v550 = v527
	goto L166
L187:
	;
	v553 = int32(18739648)
	goto L191
L188:
	;
	if v375 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L190:
	;
	goto L188
L191:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v565 = int32(1)
	v569 = v564 & int32(2147483647)
	if v569 != v565 {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	if v576 != 0 {
		goto L200
	} else {
		goto L201
	}
L193:
	;
	v572 = v564 - v565
	goto L195
L194:
	;
	v572 = int32(0)
	goto L195
L195:
	;
	if v569 != int32(2147483647) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v576 = v572
	goto L198
L197:
	;
	v576 = int32(0)
	goto L198
L198:
	;
	v578 = base.AtomicRmwCmpxchg32(m, v553, int32(0), v564, v576)
	if v578 != v564 {
		goto L191
	} else {
		goto L199
	}
L199:
	;
	goto L192
L200:
	;
	goto L190
L201:
	;
	v580 = int32(0)
	if base.B2i32(v563 == v580)&base.B2i32(v580 <= v564) != 0 {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	F___wasilibc_futex_wake_wasix(m, v553, v569)
	mBase = m.M
	goto L200
L203:
	;
	F__ZN10dict_stats5closeEv(m, v17+int32(1112))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L10
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	if v548 != 0 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	goto L205
L207:
	;
	v595 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 876, 4))) = v595
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 870, 2))) = uint16(v595)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 866, 4))) = int32(65537)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 864, 1))) = uint8(v595)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 872, 4))) = v17 + int32(880)
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739696, 0, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 92, 4)))
	v609 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 792, 8))) = v609
	v611, v611__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(776), v611, v611__h)
	base.Simd_p_v128_store(m, v17, int32(760), v611, v611__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 808, 8))) = v609
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 800, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 816, 4))) = v595
	base.Simd_p_v128_store(m, v17, int32(824), v611, v611__h)
	base.Simd_p_v128_store(m, v17, int32(840), v611, v611__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 856, 4))) = v595
	v631 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v631)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 880, 4))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 888, 4))) = v150
	v635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 884, 1))))
	v637 = v635 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 884, 1))) = uint8(v637)
	goto L211
L208:
	;
	goto L209
L209:
	;
	F__ZN5trx_t4freeEv(m, v86)
	mBase = m.M
	v1337 = m.ExcPending
	if v1337 != 0 {
		goto L10
	} else {
		goto L346
	}
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 756, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 748, 8))) = int64(0)
	goto L221
L211:
	;
	v653 = int32(1)
	v657 = v595
	v658 = int32(16)
	goto L214
L213:
	;
	goto L210
L214:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(864))), 8, 4)))
	v663 = v662 + v658
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 40, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v657)), 0, 4)))
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 4, 1))))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4)))
	v671 = v667 | v668&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4))) = v671
	v674 = v663 - int32(4)
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4))) = v675
	v679 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 5, 2))))
	v682 = v671&int32(-16776961) | v679<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4))) = v682
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 4, 4)))
	v689 = v682&int32(-117440513) | v686&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4))) = v689
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4))) = v689&int32(-939524097) | v693&int32(939524096)
	v698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 25, 1))))
	if v698&int32(16) == int32(0) {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	goto L213
L216:
	;
	v713 = v653 - int32(1)
	if v713 != 0 {
		v653 = v713
		v657 = v657 + int32(12)
		v658 = v658 + int32(20)
		goto L214
	} else {
		goto L219
	}
L217:
	;
	if v667 != int32(14) {
		goto L216
	} else {
		goto L218
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4))) = v675 | int32(2048)
	goto L216
L219:
	;
	goto L215
L220:
	;
	goto L209
L221:
	;
	v730 = v17 + int32(24)
	v731 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 688, 4))) = v731
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 160, 4))) = v731
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 12, 4))) = v86
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 20, 4))) = v17 + int32(56)
	v745 = v17 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 176, 4))) = v745
	v748 = v17 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 168, 4))) = v748
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 164, 4))) = v748
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 172, 4))) = v745
	goto L224
L223:
	;
	v1302 = int32(m.ExcTag)
	v1303 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 748, 4)))
	if v1306 != 0 {
		goto L339
	} else {
		goto L340
	}
L224:
	;
	goto L225
L225:
	;
	v752 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 688, 4))) = v752
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 160, 4))) = v752
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 4, 2))) = uint16(v752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 4))) = v752
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 16, 4))) = v752
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 712, 4))) = v752
	v769 = v17 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 176, 4))) = v769
	v772 = v17 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 168, 4))) = v772
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 164, 4))) = v772
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 172, 4))) = v769
	v776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 6, 1))))
	v778 = v776 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 6, 1))) = uint8(v778)
	goto L228
L227:
	;
	v1295 = int32(m.ExcTag)
	v1296 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	F__ZN5mtr_tD2Ev(m, v730)
	mBase = m.M
	v1300 = m.ExcPending
	if v1300 != 0 {
		goto L223
	} else {
		goto L338
	}
L228:
	;
	v780 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 804, 4))) = v780
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 760, 4))) = v608
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 848, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 840, 8))) = int64(8589934595)
	v793 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v17+int32(760), v17+int32(864), int32(2), v780, v730)
	mBase = m.M
	v794 = m.ExcPending
	if v794 != 0 {
		goto L227
	} else {
		goto L230
	}
L229:
	;
	F__ZN5mtr_t6commitEv(m, v730)
	mBase = m.M
	v1232 = m.ExcPending
	if v1232 != 0 {
		goto L227
	} else {
		goto L321
	}
L230:
	;
	if v793 != 0 {
		goto L229
	} else {
		goto L231
	}
L231:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v795&(v797-int32(1))&int32(65531) != int32(112) {
		v862 = v795
		v863 = v797
		goto L233
	} else {
		goto L234
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4))) = int32(0)
	goto L229
L233:
	;
	v869 = v862
	v870 = v863
	goto L244
L234:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 772, 4)))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 168, 4)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 12, 4)))
	if v807 == int32(-1) {
		v862 = v795
		v863 = v797
		goto L233
	} else {
		goto L235
	}
L235:
	;
	v813 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v17+int32(760), v730, int32(0))
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L227
	} else {
		goto L236
	}
L236:
	;
	if v813 != 0 {
		goto L229
	} else {
		goto L237
	}
L237:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4)))
	v816 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 808, 4))) = v816
	v820 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815-int32(2))), 0, 2))))
	v821 = int32(8)
	v827 = (v820<<(uint(v821)%32) | int32(base.Ui32(v820)>>(uint(v821)%32))) & int32(65535)
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v833 = v815 & (v816 - v831)
	v834 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 42, 1))))
	if v834 < v816 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	if v820 == int32(0) {
		goto L232
	} else {
		goto L241
	}
L239:
	;
	v844 = v827
	v845 = int32(116)
	goto L240
L240:
	;
	if base.Ui32(v844) < base.Ui32(v845) {
		goto L232
	} else {
		goto L242
	}
L241:
	;
	v844 = (v831 - int32(1)) & (v815 + v827)
	v845 = int32(112)
	goto L240
L242:
	;
	v849 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833+int32(40))), 0, 2))))
	v850 = int32(8)
	if base.Ui32((v849<<(uint(v850)%32)|int32(base.Ui32(v849)>>(uint(v850)%32)))&int32(65535)) < base.Ui32(v844) {
		goto L232
	} else {
		goto L243
	}
L243:
	;
	v858 = v833 + v844
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4))) = v858
	v862 = v858
	v863 = v831
	goto L233
L244:
	;
	v880 = v870
	v883 = v869
	v884 = v870
	goto L246
L246:
	;
	v894 = int32(65535)
	v896 = (v880 + v894) & v883
	switch v896&v894 - int32(99) {
	case 0, 2:
		goto L229
	default:
		goto L248
	}
L248:
	;
	if v896&int32(65531) == int32(112) {
		goto L229
	} else {
		goto L249
	}
L249:
	;
	v907 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883-int32(4))), 0, 2))))
	if v907&int32(65031) != int32(5120) {
		goto L229
	} else {
		goto L250
	}
L250:
	;
	v914 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883-int32(6))), 0, 1))))
	if v914&int32(32) != 0 {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v920 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v883, int32(0), v17+int32(20))
	mBase = m.M
	v921 = m.ExcPending
	if v921 != 0 {
		goto L227
	} else {
		goto L254
	}
L252:
	;
	v1102 = v883
	v1103 = v884
	v1108 = v880
	goto L253
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 808, 4))) = int32(0)
	v1114 = v1102
	v1115 = v1103
	v1117 = v1108
	goto L302
L254:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if v922 == int32(-1) {
		goto L229
	} else {
		goto L255
	}
L255:
	;
	if base.Ui32(v922) <= base.Ui32(v150) {
		goto L229
	} else {
		goto L256
	}
L256:
	;
	v926 = int32(0)
	if v150 == v926 {
		v950 = v926
		goto L258
	} else {
		goto L259
	}
L257:
	;
	if v950 != 0 {
		goto L229
	} else {
		goto L266
	}
L258:
	;
	goto L257
L259:
	;
	v931 = v883
	v932 = v72
	v933 = v150
	goto L260
L260:
	;
	v937 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931)), 0, 1))))
	v938 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 0, 1))))
	if v937 == v938 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	v950 = v937 - v938
	goto L258
L262:
	;
	v940 = int32(1)
	v945 = v933 - v940
	if v945 != 0 {
		v931 = v931 + v940
		v932 = v932 + v940
		v933 = v945
		goto L260
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	goto L261
L265:
	;
	v950 = v926
	goto L258
L266:
	;
	v956 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v883, int32(1), v17+int32(20))
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L227
	} else {
		goto L267
	}
L267:
	;
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if v958 != int32(6) {
		goto L229
	} else {
		goto L268
	}
L268:
	;
	v961 = v956 + v883
	v962 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 0, 2))))
	v963 = int32(8)
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961+int32(2))), 0, 4)))
	if base.I64_extend_i32_u(v962<<(uint(v963)%32)|int32(base.Ui32(v962)>>(uint(v963)%32)))&int64(65535)<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v975^base.I32_rotr(v975, int32(16)))&int32(-16711936))>>(uint(v963)%32))^base.I32_rotr(v975, v963)) != v550 {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1102 = v1097
	v1103 = v1099
	v1108 = v1099
	goto L253
L270:
	;
	v992 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v883, int32(9), v17+int32(20))
	mBase = m.M
	v993 = m.ExcPending
	if v993 != 0 {
		goto L227
	} else {
		goto L271
	}
L271:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if v994 != int32(4) {
		goto L269
	} else {
		goto L272
	}
L272:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992+v883)), 0, 4)))
	if v998 == int32(0) {
		goto L269
	} else {
		goto L273
	}
L273:
	;
	v1006 = int32(8)
	v1011 = F__Z21fil_delete_tablespacej(m, int32(base.Ui32((v998^base.I32_rotr(v998, int32(16)))&int32(-16711936))>>(uint(v1006)%32))^base.I32_rotr(v998, v1006))
	mBase = m.M
	v1012 = m.ExcPending
	if v1012 != 0 {
		goto L227
	} else {
		goto L274
	}
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v1011
	if v1011 == int32(-1) {
		goto L269
	} else {
		goto L275
	}
L275:
	;
	v1017 = v17 + int32(16)
	v1019 = v17 + int32(748)
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 4, 4)))
	v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 8, 4)))
	if base.Ui32(v1020) < base.Ui32(v1021) {
		goto L280
	} else {
		goto L281
	}
L276:
	;
	goto L269
L277:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v1088 = m.ExcPending
	if v1088 != 0 {
		goto L227
	} else {
		goto L301
	}
L278:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v1086 = m.ExcPending
	if v1086 != 0 {
		goto L227
	} else {
		goto L300
	}
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 4, 4))) = v1077
	goto L276
L280:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 0, 4))) = v1023
	v1077 = v1020 + int32(4)
	goto L279
L281:
	;
	goto L282
L282:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 4)))
	v1028 = v1020 - v1027
	v1030 = v1028 >> (uint(int32(2)) % 32)
	v1032 = v1030 + int32(1)
	if base.Ui32(int32(1073741824)) <= base.Ui32(v1032) {
		goto L278
	} else {
		goto L283
	}
L283:
	;
	v1036 = v1021 - v1027
	v1038 = v1036 >> (uint(int32(1)) % 32)
	if base.Ui32(v1032) < base.Ui32(v1038) {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1040 = v1038
	goto L286
L285:
	;
	v1040 = v1032
	goto L286
L286:
	;
	if base.Ui32(int32(2147483644)) <= base.Ui32(v1036) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1043 = int32(1073741823)
	goto L289
L288:
	;
	v1043 = v1040
	goto L289
L289:
	;
	if base.Ui32(int32(1073741824)) <= base.Ui32(v1043) {
		goto L277
	} else {
		goto L290
	}
L290:
	;
	v1047 = v1043 << (uint(int32(2)) % 32)
	v1048 = F__Znwm(m, v1047)
	mBase = m.M
	v1049 = m.ExcPending
	if v1049 != 0 {
		goto L227
	} else {
		goto L291
	}
L291:
	;
	v1050 = v1048 + v1028
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 4))) = v1051
	v1055 = v1050 - v1030<<(uint(int32(2))%32)
	if v1028 != 0 {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	base.MemoryCopy(m, v1055, v1027, v1028)
	goto L294
L293:
	;
	goto L294
L294:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 8, 4))) = v1047 + v1048
	v1060 = v1050 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 4, 4))) = v1060
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 4))) = v1055
	if v1027 == int32(0) {
		v1077 = v1060
		goto L279
	} else {
		goto L295
	}
L295:
	;
	if v1027 == int32(0) {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	v1077 = v1060
	goto L279
L297:
	;
	F_dlfree(m, v1027)
	mBase = m.M
	goto L296
L298:
	;
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1068 == int32(0) {
		goto L297
	} else {
		goto L299
	}
L299:
	;
	v1072 = F_malloc_usable_size(m, v1027)
	mBase = m.M
	v1075 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1072))
	goto L297
L300:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L301:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L302:
	;
	v1126 = v1117 + int32(65535)
	if v1126&v1114&int32(65531) == int32(112) {
		goto L305
	} else {
		goto L306
	}
L303:
	;
	v880 = v1198
	v883 = v1197
	v884 = v1198
	goto L246
L304:
	;
	v1203 = v1196 & v1197
	switch v1203&int32(65535) - int32(99) {
	case 0, 2:
		v1114 = v1197
		v1115 = v1198
		v1117 = v1199
		goto L302
	default:
		goto L319
	}
L305:
	;
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 772, 4)))
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 168, 4)))
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 12, 4)))
	if v1134 == int32(-1) {
		v880 = v1115
		v883 = v1114
		v884 = v1115
		goto L246
	} else {
		goto L308
	}
L306:
	;
	goto L307
L307:
	;
	v1147 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 808, 4))) = v1147
	v1151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114-int32(2))), 0, 2))))
	v1152 = int32(8)
	v1158 = (v1151<<(uint(v1152)%32) | int32(base.Ui32(v1151)>>(uint(v1152)%32))) & int32(65535)
	v1162 = v1114 & (v1147 - v1117)
	v1163 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 42, 1))))
	if v1163 < v1147 {
		goto L313
	} else {
		goto L314
	}
L308:
	;
	v1140 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v17+int32(760), v730, int32(0))
	mBase = m.M
	v1141 = m.ExcPending
	if v1141 != 0 {
		goto L227
	} else {
		goto L309
	}
L309:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4)))
	if v1140 != 0 {
		v869 = v1144
		v870 = v1143
		goto L244
	} else {
		goto L310
	}
L310:
	;
	v1196 = v1143 + int32(65535)
	v1197 = v1144
	v1198 = v1143
	v1199 = v1143
	goto L304
L311:
	;
	v1193 = v1173 + v1162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4))) = v1193
	v1196 = v1126
	v1197 = v1193
	v1198 = v1115
	v1199 = v1117
	goto L304
L312:
	;
	v1190 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4))) = v1190
	v880 = v1117
	v883 = v1190
	v884 = v1115
	goto L246
L313:
	;
	if v1151 == int32(0) {
		goto L312
	} else {
		goto L316
	}
L314:
	;
	v1173 = v1158
	v1174 = int32(116)
	goto L315
L315:
	;
	if base.Ui32(v1173) < base.Ui32(v1174) {
		goto L312
	} else {
		goto L317
	}
L316:
	;
	v1173 = (v1117 - int32(1)) & (v1158 + v1114)
	v1174 = int32(112)
	goto L315
L317:
	;
	v1178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162+int32(40))), 0, 2))))
	v1179 = int32(8)
	if base.Ui32(v1173) <= base.Ui32((v1178<<(uint(v1179)%32)|int32(base.Ui32(v1178)>>(uint(v1179)%32)))&int32(65535)) {
		goto L311
	} else {
		goto L318
	}
L318:
	;
	goto L312
L319:
	;
	if v1203&int32(65531) == int32(112) {
		v1114 = v1197
		v1115 = v1198
		v1117 = v1199
		goto L302
	} else {
		goto L320
	}
L320:
	;
	goto L303
L321:
	;
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 752, 4)))
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 748, 4)))
	v1238 = v1234
	goto L322
L322:
	;
	if v1233 == v1238 {
		goto L324
	} else {
		goto L325
	}
L324:
	;
	v1250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 696, 8)))
	if v1250 != int64(0) {
		goto L327
	} else {
		goto L328
	}
L325:
	;
	goto L326
L326:
	;
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 0, 4)))
	v1277 = F__Z18os_file_close_funci(m, v1276)
	mBase = m.M
	v1278 = m.ExcPending
	if v1278 != 0 {
		goto L227
	} else {
		goto L337
	}
L327:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v1250, int32(1), int32(0))
	mBase = m.M
	v1256 = m.ExcPending
	if v1256 != 0 {
		goto L227
	} else {
		goto L330
	}
L328:
	;
	goto L329
L329:
	;
	F__ZN5mtr_tD2Ev(m, v730)
	mBase = m.M
	v1258 = m.ExcPending
	if v1258 != 0 {
		goto L227
	} else {
		goto L331
	}
L330:
	;
	goto L329
L331:
	;
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 748, 4)))
	if v1259 == int32(0) {
		goto L220
	} else {
		goto L332
	}
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 752, 4))) = v1259
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 756, 4)))
	if v1259 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L333:
	;
	goto L220
L334:
	;
	F_dlfree(m, v1259)
	mBase = m.M
	goto L333
L335:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1267 == int32(0) {
		goto L334
	} else {
		goto L336
	}
L336:
	;
	v1271 = F_malloc_usable_size(m, v1259)
	mBase = m.M
	v1274 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1271))
	goto L334
L337:
	;
	v1238 = v1238 + int32(4)
	goto L322
L338:
	;
	{
		m.ExcTag = uint32(v1295)
		m.ExcVals[0] = uint64(v1296)
		m.ExcPending = 1
	}
	goto L223
L339:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 752, 4))) = v1306
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 756, 4)))
	if v1306 == int32(0) {
		goto L343
	} else {
		goto L344
	}
L340:
	;
	goto L341
L341:
	;
	{
		m.ExcTag = uint32(v1302)
		m.ExcVals[0] = uint64(v1303)
		m.ExcPending = 1
	}
	goto L10
L342:
	;
	goto L341
L343:
	;
	F_dlfree(m, v1306)
	mBase = m.M
	goto L342
L344:
	;
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1312 == int32(0) {
		goto L343
	} else {
		goto L345
	}
L345:
	;
	v1316 = F_malloc_usable_size(m, v1306)
	mBase = m.M
	v1319 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1316))
	goto L343
L346:
	;
	F_my_free(m, v72)
	mBase = m.M
	v1339 = m.ExcPending
	if v1339 != 0 {
		goto L10
	} else {
		goto L347
	}
L347:
	;
	goto L1
}
func F__ZL20lf_alloc_constructorPh(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v76 int64
	_ = v76
	var v80 int64
	_ = v80
	var v84 int64
	_ = v84
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	var v96 int64
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v122, v122__h uint64
	_, _ = v122, v122__h
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16001360, 0, 4)))
	v6 = l0 + v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 424, 4))) = v2
	v15 = m.G0
	v17 = v15 - int32(32)
	v19 = v17 + int32(16)
	v20 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v20
	v23 = v17 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v20
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(400))), 0, 8))) = v28
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(408))), 0, 8))) = v32
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(416))), 0, 8))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 476, 4))) = int32(0)
	v51 = m.G0
	v53 = v51 - int32(48)
	v55 = v53 + int32(8)
	v56 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v56
	v59 = v53 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8))) = v56
	v63 = v53 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8))) = v56
	v67 = v53 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8))) = v56
	v71 = v53 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 8))) = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = v56
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(428))), 0, 8))) = v76
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(436))), 0, 8))) = v80
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(444))), 0, 8))) = v84
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(452))), 0, 8))) = v88
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(460))), 0, 8))) = v92
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(468))), 0, 8))) = v96
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 496, 8))) = int64(0)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749728, 0, 4)))
	if v102 != 0 {
		v105 = v6 + int32(568)
		v107 = v2
		for {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(0)
			v113 = v107 + int32(1)
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749728, 0, 4)))
			if base.Ui32(v113) < base.Ui32(v115) {
				v105 = v105 + int32(68)
				v107 = v113
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 396, 4))) = int32(0)
	v122, v122__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v6, int32(480), v122, v122__h)
	return
}
func F__ZL20log_record_corruptedv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v11 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v9
		F__Z17sql_print_warningPKcz(m, int32(8426764), v6+int32(16))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v34 = int32(0)
			m.G0 = v6 + int32(32)
			return v34
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v9
		F__Z15sql_print_errorPKcz(m, int32(8846522), v6)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v31 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737180, 0, 1))) = uint8(v31)
			v34 = int32(2)
			m.G0 = v6 + int32(32)
			return v34
		}
	}
}
func F__ZL20tdc_hash_initializerP10st_lf_hashPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		base.MemoryCopy(m, l1, v5, v4)
	} else {
	}
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4))) = v7
	return
}
func F__ZL20test_if_quick_selectP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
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
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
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
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v185 int64
	_ = v185
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v217 int64
	_ = v217
	var v223 int32
	_ = v223
	var v224 int64
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	m.T0[v17].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v23 = v14
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 404, 4)))
	switch v28 - int32(1) {
	case 0:
		goto L9
	case 1:
		goto L8
	default:
		goto L6
	}
L4:
	;
	return int32(0)
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v23 = v22
	goto L3
L6:
	;
	goto L12
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v45)), 0, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v27)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	v40 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 352, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 404, 4))) = v40
	v45 = int32(644)
	goto L7
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 388, 4))) = int32(64)
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 404, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 352, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 332, 4))) = v33
	v45 = int32(636)
	goto L7
L10:
	;
	goto L6
L11:
	;
	if v182 != 0 {
		goto L80
	} else {
		goto L81
	}
L12:
	;
	goto L15
L13:
	;
	goto L11
L14:
	;
	v253 = int32(m.ExcTag)
	v254 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v259 = F__ZN18Json_writer_objectD2Ev(m, v12+int32(32))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L4
	} else {
		goto L79
	}
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 368, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 10300, 4)))
	if v54 != 0 {
		goto L24
	} else {
		goto L25
	}
L16:
	;
	goto L13
L17:
	;
	v237 = int32(m.ExcTag)
	v238 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v243 = F__ZN18Json_writer_objectD2Ev(m, v12+int32(16))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L14
	} else {
		goto L78
	}
L18:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 368, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 10300, 4)))
	if v152 != 0 {
		goto L57
	} else {
		goto L58
	}
L19:
	;
	v106 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v106)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16257352)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v110
	if v110 == v106 {
		goto L35
	} else {
		goto L36
	}
L20:
	;
	v98 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v98)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16257352)
	v146 = v98
	v147 = v95
	v148 = v96
	v149 = int32(1)
	goto L18
L21:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 36, 4)))
	if v91 == int32(0) {
		goto L19
	} else {
		goto L34
	}
L22:
	;
	if v80 == int32(0) {
		v95 = v81
		v96 = v84
		goto L20
	} else {
		goto L33
	}
L23:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v65)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(16257352)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v70
	if v70 == v65 {
		v87 = v54
		v88 = v52
		v89 = v65
		goto L21
	} else {
		goto L28
	}
L24:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 36, 4)))
	if v55 == int32(0) {
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v58)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(16257352)
	v80 = v54
	v81 = v52
	v84 = v58
	goto L22
L27:
	;
	goto L26
L28:
	;
	goto L29
L29:
	;
	F__ZN11Json_writer12start_objectEv(m, v70)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 368, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 10300, 4)))
	v80 = v79
	v81 = v77
	v84 = v70
	goto L22
L31:
	;
	goto L17
L32:
	;
	goto L30
L33:
	;
	v87 = v80
	v88 = v81
	v89 = v84
	goto L21
L34:
	;
	v95 = v88
	v96 = v89
	goto L20
L35:
	;
	v146 = int32(0)
	v147 = v88
	v148 = v89
	v149 = int32(1)
	goto L18
L36:
	;
	goto L37
L37:
	;
	goto L38
L38:
	;
	v118 = F__ZN11Json_writer10add_memberEPKc(m, v110, int32(8660823))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L42
L40:
	;
	goto L14
L41:
	;
	goto L39
L42:
	;
	F__ZN11Json_writer12start_objectEv(m, v110)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 568, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 588, 4)))
	v126 = F__ZN11Json_writer10add_memberEPKc(m, v110, int32(8666938))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L17
	} else {
		goto L46
	}
L44:
	;
	goto L14
L45:
	;
	goto L43
L46:
	;
	if v124 == int32(-1) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 888, 4)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 104, 8)))
	v140 = F__ZN11Json_writer10add_memberEPKc(m, v110, int32(8539091))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L17
	} else {
		goto L53
	}
L48:
	;
	F__ZN11Json_writer7add_strEPKc(m, v110, int32(8649255))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L17
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	F__ZN11Json_writer6add_llEx(m, v110, base.I64_extend_i32_u(v124))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L17
	} else {
		goto L52
	}
L51:
	;
	goto L47
L52:
	;
	goto L47
L53:
	;
	F__ZN11Json_writer7add_ullEy(m, v110, v138)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L17
	} else {
		goto L54
	}
L54:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v146 = v110
	v147 = v144
	v148 = v89
	v149 = int32(0)
	goto L18
L55:
	;
	goto L64
L56:
	;
	v163 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v163)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16762568)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v167
	if v167 == v163 {
		v181 = v151
		v182 = v163
		goto L55
	} else {
		goto L61
	}
L57:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 36, 4)))
	if v153 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v156 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v156)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16762568)
	v181 = v151
	v182 = v156
	goto L55
L60:
	;
	goto L59
L61:
	;
	v174 = F__ZN11Json_writer10add_memberEPKc(m, v167, int32(8556594))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L17
	} else {
		goto L62
	}
L62:
	;
	F__ZN11Json_writer11start_arrayEv(m, v167)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L17
	} else {
		goto L63
	}
L63:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 368, 4)))
	v181 = v179
	v182 = v167
	goto L55
L64:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
	v185 = int64(0)
	v187 = int32(0)
	v192 = F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE(m, v183, v181, v184, v185, int64(-1), v187, v187, v187, v187, v185)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L16
L66:
	;
	v223 = int32(m.ExcTag)
	v224 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v227 = F__ZN17Json_writer_arrayD2Ev(m, v12)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L17
	} else {
		goto L77
	}
L67:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4)))
	if v194 == int32(0) {
		goto L11
	} else {
		goto L68
	}
L68:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 400, 4)))
	if v197 == int32(0) {
		goto L11
	} else {
		goto L69
	}
L69:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	if v201 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L65
L71:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 28, 4)))
	if v202 == int32(64) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 24, 8))) = v217 + int64(1)
	goto L70
L74:
	;
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 32, 8))) = v205 + int64(1)
	goto L70
L75:
	;
	goto L76
L76:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 40, 4)))
	v212 = v209 + v202<<(uint(int32(3))%32)
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v213 + int64(1)
	goto L70
L77:
	;
	{
		m.ExcTag = uint32(v223)
		m.ExcVals[0] = uint64(v224)
		m.ExcPending = 1
	}
	goto L17
L78:
	;
	{
		m.ExcTag = uint32(v237)
		m.ExcVals[0] = uint64(v238)
		m.ExcPending = 1
	}
	goto L14
L79:
	;
	{
		m.ExcTag = uint32(v253)
		m.ExcVals[0] = uint64(v254)
		m.ExcPending = 1
	}
	goto L4
L80:
	;
	goto L83
L81:
	;
	goto L82
L82:
	;
	if v149 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L83:
	;
	F__ZN11Json_writer9end_arrayEv(m, v182)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L4
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	goto L91
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(16257352)
	if v148 != 0 {
		goto L96
	} else {
		goto L97
	}
L91:
	;
	F__ZN11Json_writer10end_objectEv(m, v146)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	goto L90
L93:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L4
	} else {
		goto L95
	}
L94:
	;
	goto L92
L95:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L96:
	;
	goto L99
L97:
	;
	goto L98
L98:
	;
	m.G0 = v12 + int32(48)
	return v192
L99:
	;
	F__ZN11Json_writer10end_objectEv(m, v148)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L98
L101:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L4
	} else {
		goto L103
	}
L102:
	;
	goto L100
L103:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

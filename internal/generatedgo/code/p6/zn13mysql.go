package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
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
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int64
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int64
	_ = v221
	var v227 int64
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v271 int32
	_ = v271
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(1024)
	m.G0 = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 512, 1))) = uint8(v4)
	v23 = F___pthread_mutex_lock(m, l0+int32(1140))
	mBase = m.M
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v271 = F___pthread_mutex_unlock(m, l0+int32(1140))
	mBase = m.M
	m.G0 = v15 + int32(1024)
	return v262
L2:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	v27 = F__Z21normalize_binlog_namePcPKcb(m, v15+int32(512), l2, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v35 = v4
	goto L4
L4:
	;
	v37 = l0 + int32(1368)
	v41 = F_reinit_io_cache(m, v37, int32(1), int64(0), int32(0))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	if v27 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v262 = int32(-1)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v34 = F_strlen(m, v15+int32(512))
	mBase = m.M
	v35 = v34
	goto L4
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4)))
	if v45 == int32(2) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v48 = int32(40)
	goto L13
L12:
	;
	v48 = int32(16)
	goto L13
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v48)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 8)))
	v54 = F_my_b_gets(m, v37, v15, int32(512))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L15
	}
L14:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4)))
	if v255 != 0 {
		goto L67
	} else {
		goto L68
	}
L15:
	;
	if base.Ui32(v54) < base.Ui32(int32(2)) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v59 = l1 + int32(8)
	if l2 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 8))) = v221 + base.I64_extend_i32_s(v219-v220)
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 8)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4)))
	if v230 == int32(2) {
		goto L64
	} else {
		goto L65
	}
L18:
	;
	v64 = v54
	v68 = v50
	v69 = v51
	v70 = v52
	goto L21
L19:
	;
	goto L20
L20:
	;
	v157 = v15 + v54 - int32(1)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	if v158 != int32(10) {
		goto L51
	} else {
		goto L52
	}
L21:
	;
	v74 = v15 + v64 - int32(1)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v75 != int32(10) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4)))
	if v141 == int32(2) {
		goto L46
	} else {
		goto L47
	}
L24:
	;
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v78)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	v81 = F__Z21normalize_binlog_namePcPKcb(m, v59, v15, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	if v81 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v262 = int32(-1)
	goto L1
L27:
	;
	goto L28
L28:
	;
	v84 = F_strlen(m, v59)
	mBase = m.M
	if v84 != v35 {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	v87 = v15 + int32(512)
	if v35 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v136 == int32(0) {
		v219 = v68
		v220 = v69
		v221 = v70
		goto L17
	} else {
		goto L45
	}
L31:
	;
	v136 = int32(0)
	goto L30
L32:
	;
	goto L33
L33:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v93 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v136 = v127 - v129
	goto L30
L35:
	;
	v125 = v87
	v127 = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v101 = l1 + int32(9)
	v102 = v87
	v103 = v35 - int32(1)
	v104 = v93
	goto L39
L38:
	;
	v125 = v121
	v127 = v123
	goto L34
L39:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v104 != v106 {
		v121 = v102
		v123 = v104
		goto L38
	} else {
		goto L41
	}
L40:
	;
	v121 = v115
	v123 = int32(0)
	goto L38
L41:
	;
	if v106 == int32(0) {
		v121 = v102
		v123 = v104
		goto L38
	} else {
		goto L42
	}
L42:
	;
	if v103 == int32(0) {
		v121 = v102
		v123 = v104
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v112 = int32(1)
	v115 = v102 + v112
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v116 != 0 {
		v101 = v101 + v112
		v102 = v115
		v103 = v103 - v112
		v104 = v116
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L40
L45:
	;
	goto L23
L46:
	;
	v144 = int32(40)
	goto L48
L47:
	;
	v144 = int32(16)
	goto L48
L48:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v144)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 8)))
	v150 = F_my_b_gets(m, v37, v15, int32(512))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v150) {
		v64 = v150
		v68 = v146
		v69 = v147
		v70 = v148
		goto L21
	} else {
		goto L50
	}
L50:
	;
	goto L14
L51:
	;
	goto L54
L52:
	;
	v198 = v157
	v202 = v50
	v203 = v51
	v204 = v52
	goto L53
L53:
	;
	v206 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v206)
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	v209 = F__Z21normalize_binlog_namePcPKcb(m, v59, v15, v208)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L5
	} else {
		goto L62
	}
L54:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4)))
	if v175 == int32(2) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v198 = v190
	v202 = v180
	v203 = v181
	v204 = v182
	goto L53
L56:
	;
	v178 = int32(40)
	goto L58
L57:
	;
	v178 = int32(16)
	goto L58
L58:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v178)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 8)))
	v184 = F_my_b_gets(m, v37, v15, int32(512))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	if base.Ui32(v184) <= base.Ui32(int32(1)) {
		goto L14
	} else {
		goto L60
	}
L60:
	;
	v190 = v15 + v184 - int32(1)
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v191 != int32(10) {
		goto L54
	} else {
		goto L61
	}
L61:
	;
	goto L55
L62:
	;
	if v209 != 0 {
		v262 = int32(-1)
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v219 = v202
	v220 = v203
	v221 = v204
	goto L17
L64:
	;
	v233 = int32(40)
	goto L66
L65:
	;
	v233 = int32(16)
	goto L66
L66:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v233)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8))) = v227 + base.I64_extend_i32_s(v235-v236)
	v262 = v41
	goto L1
L67:
	;
	v256 = int32(-2)
	goto L69
L68:
	;
	v256 = int32(-1)
	goto L69
L69:
	;
	v262 = v256
	goto L1
}
func F__ZN13MYSQL_BIN_LOG17stop_union_eventsEP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 1))) = uint8(v2)
	return
}
func F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v5 = F___pthread_mutex_lock(m, int32(27465680))
	mBase = m.M
	v8 = int32(27467360)
	for {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
		if v13 != l0 {
			v8 = v10 + int32(8)
			continue
		} else {
			break
		}
		break
	}
	v16 = F___pthread_mutex_unlock(m, int32(27465680))
	mBase = m.M
	F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v10, int32(9371))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return
	} else {
		F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), l0, int32(1))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN13MYSQL_BIN_LOG20xid_count_per_binlogD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16750416)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F_my_free(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v19 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v18
		} else {
		}
		if v18 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v21
		} else {
		}
		return l0
	}
}
func F__ZN13MYSQL_BIN_LOG44write_binlog_checkpoint_event_already_lockedEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v15 = F__ZN27Binlog_checkpoint_log_eventC2EPKcj(m, v11, l1, l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		v115 = l2
		v120 = int32(m.ExcTag)
		v121 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
		mBase = m.M
		v125 = m.ExcPending
		if v125 != 0 {
		} else {
			{
				m.ExcTag = uint32(v120)
				m.ExcVals[0] = uint64(v121)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
		if v20 == int32(3) {
			v23 = v18
		} else {
			v23 = int32(0)
		}
		v26 = l0 + int32(776)
		v27 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, l0+int32(8), v15, v23, int32(0), v26)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			v115 = v15
			v120 = int32(m.ExcTag)
			v121 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
			mBase = m.M
			v125 = m.ExcPending
			if v125 != 0 {
			} else {
				{
					m.ExcTag = uint32(v120)
					m.ExcVals[0] = uint64(v121)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v29 = int32(1)
			if v27 != 0 {
				v54 = v29
				v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 8)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
				if v60 == int32(2) {
					v63 = int32(40)
				} else {
					v63 = int32(16)
				}
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v63)), 0, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v69 = v57 + base.I64_extend_i32_s(v65-v66)
				if v54 == int32(0) {
					v73 = l0 + int32(1008)
					v74 = F___pthread_mutex_lock(m, v73)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3560, 8))) = v69
					v77 = l0 + int32(1300)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
					if v79 == int32(0) {
						v83 = F___private_cond_signal(m, v77, int32(-1))
						mBase = m.M
					} else {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
						if v84 != 0 {
							v86 = l0 + int32(1308)
							for {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
								v93 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v89, v89+int32(1))
								if v89 != v93 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v86, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
					v103 = F___pthread_mutex_unlock(m, v73)
					mBase = m.M
					v109 = int32(27468704)
					v110 = F___pthread_mutex_lock(m, v109)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
					v113 = F___pthread_mutex_unlock(m, v109)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
					F_my_free(m, v129)
					mBase = m.M
					v131 = m.ExcPending
					if v131 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
						if v140 == int32(0) {
							m.G0 = v11 - int32(-64)
							return
						} else {
							v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
							if v143&int32(1) == int32(0) {
								m.G0 = v11 - int32(-64)
								return
							} else {
								F_my_free(m, v140)
								mBase = m.M
								v149 = m.ExcPending
								if v149 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v155 = m.ExcPending
									if v155 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 - int32(-64)
									return
								}
							}
						}
					}
				} else {
					F__Z15sql_print_errorPKcz(m, int32(8596852), int32(0))
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						v115 = v15
						v120 = int32(m.ExcTag)
						v121 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
						mBase = m.M
						v125 = m.ExcPending
						if v125 != 0 {
						} else {
							{
								m.ExcTag = uint32(v120)
								m.ExcVals[0] = uint64(v121)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v109 = int32(27468704)
						v110 = F___pthread_mutex_lock(m, v109)
						mBase = m.M
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
						v113 = F___pthread_mutex_unlock(m, v109)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
						F_my_free(m, v129)
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
							if v140 == int32(0) {
								m.G0 = v11 - int32(-64)
								return
							} else {
								v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
								if v143&int32(1) == int32(0) {
									m.G0 = v11 - int32(-64)
									return
								} else {
									F_my_free(m, v140)
									mBase = m.M
									v149 = m.ExcPending
									if v149 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v155 = m.ExcPending
										if v155 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v11 - int32(-64)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
				v32 = F_my_b_flush_io_cache(m, v26, int32(1))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					v115 = v15
					v120 = int32(m.ExcTag)
					v121 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
					mBase = m.M
					v125 = m.ExcPending
					if v125 != 0 {
					} else {
						{
							m.ExcTag = uint32(v120)
							m.ExcVals[0] = uint64(v121)
							m.ExcPending = 1
						}
					}
					return
				} else {
					if v32 != 0 {
						v54 = v29
						v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 8)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
						if v60 == int32(2) {
							v63 = int32(40)
						} else {
							v63 = int32(16)
						}
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v63)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						v69 = v57 + base.I64_extend_i32_s(v65-v66)
						if v54 == int32(0) {
							v73 = l0 + int32(1008)
							v74 = F___pthread_mutex_lock(m, v73)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3560, 8))) = v69
							v77 = l0 + int32(1300)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							if v79 == int32(0) {
								v83 = F___private_cond_signal(m, v77, int32(-1))
								mBase = m.M
							} else {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
								if v84 != 0 {
									v86 = l0 + int32(1308)
									for {
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
										v93 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v89, v89+int32(1))
										if v89 != v93 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v86, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
							v103 = F___pthread_mutex_unlock(m, v73)
							mBase = m.M
							v109 = int32(27468704)
							v110 = F___pthread_mutex_lock(m, v109)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
							v113 = F___pthread_mutex_unlock(m, v109)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
							F_my_free(m, v129)
							mBase = m.M
							v131 = m.ExcPending
							if v131 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
								if v140 == int32(0) {
									m.G0 = v11 - int32(-64)
									return
								} else {
									v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
									if v143&int32(1) == int32(0) {
										m.G0 = v11 - int32(-64)
										return
									} else {
										F_my_free(m, v140)
										mBase = m.M
										v149 = m.ExcPending
										if v149 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v155 = m.ExcPending
											if v155 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v11 - int32(-64)
											return
										}
									}
								}
							}
						} else {
							F__Z15sql_print_errorPKcz(m, int32(8596852), int32(0))
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								v115 = v15
								v120 = int32(m.ExcTag)
								v121 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
								} else {
									{
										m.ExcTag = uint32(v120)
										m.ExcVals[0] = uint64(v121)
										m.ExcPending = 1
									}
								}
								return
							} else {
								v109 = int32(27468704)
								v110 = F___pthread_mutex_lock(m, v109)
								mBase = m.M
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
								v113 = F___pthread_mutex_unlock(m, v109)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
								F_my_free(m, v129)
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
									if v140 == int32(0) {
										m.G0 = v11 - int32(-64)
										return
									} else {
										v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
										if v143&int32(1) == int32(0) {
											m.G0 = v11 - int32(-64)
											return
										} else {
											F_my_free(m, v140)
											mBase = m.M
											v149 = m.ExcPending
											if v149 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v11 - int32(-64)
												return
											}
										}
									}
								}
							}
						}
					} else {
						v34 = int32(0)
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2836, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						if v36 == v34 {
							v51 = v34
							v54 = base.B2i32(v51 != int32(0))
							v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 8)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
							if v60 == int32(2) {
								v63 = int32(40)
							} else {
								v63 = int32(16)
							}
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v63)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v69 = v57 + base.I64_extend_i32_s(v65-v66)
							if v54 == int32(0) {
								v73 = l0 + int32(1008)
								v74 = F___pthread_mutex_lock(m, v73)
								mBase = m.M
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3560, 8))) = v69
								v77 = l0 + int32(1300)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								if v79 == int32(0) {
									v83 = F___private_cond_signal(m, v77, int32(-1))
									mBase = m.M
								} else {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
									if v84 != 0 {
										v86 = l0 + int32(1308)
										for {
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
											v93 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v89, v89+int32(1))
											if v89 != v93 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v86, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
								v103 = F___pthread_mutex_unlock(m, v73)
								mBase = m.M
								v109 = int32(27468704)
								v110 = F___pthread_mutex_lock(m, v109)
								mBase = m.M
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
								v113 = F___pthread_mutex_unlock(m, v109)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
								F_my_free(m, v129)
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
									if v140 == int32(0) {
										m.G0 = v11 - int32(-64)
										return
									} else {
										v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
										if v143&int32(1) == int32(0) {
											m.G0 = v11 - int32(-64)
											return
										} else {
											F_my_free(m, v140)
											mBase = m.M
											v149 = m.ExcPending
											if v149 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v11 - int32(-64)
												return
											}
										}
									}
								}
							} else {
								F__Z15sql_print_errorPKcz(m, int32(8596852), int32(0))
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									v115 = v15
									v120 = int32(m.ExcTag)
									v121 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
									} else {
										{
											m.ExcTag = uint32(v120)
											m.ExcVals[0] = uint64(v121)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v109 = int32(27468704)
									v110 = F___pthread_mutex_lock(m, v109)
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
									v113 = F___pthread_mutex_unlock(m, v109)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
									F_my_free(m, v129)
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
										if v140 == int32(0) {
											m.G0 = v11 - int32(-64)
											return
										} else {
											v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
											if v143&int32(1) == int32(0) {
												m.G0 = v11 - int32(-64)
												return
											} else {
												F_my_free(m, v140)
												mBase = m.M
												v149 = m.ExcPending
												if v149 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v155 = m.ExcPending
													if v155 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v11 - int32(-64)
													return
												}
											}
										}
									}
								}
							}
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 4)))
							v41 = v39 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 4))) = v41
							if base.Ui32(v41) < base.Ui32(v36) {
								v51 = int32(0)
								v54 = base.B2i32(v51 != int32(0))
								v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 8)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
								if v60 == int32(2) {
									v63 = int32(40)
								} else {
									v63 = int32(16)
								}
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v63)), 0, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								v69 = v57 + base.I64_extend_i32_s(v65-v66)
								if v54 == int32(0) {
									v73 = l0 + int32(1008)
									v74 = F___pthread_mutex_lock(m, v73)
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3560, 8))) = v69
									v77 = l0 + int32(1300)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
									if v79 == int32(0) {
										v83 = F___private_cond_signal(m, v77, int32(-1))
										mBase = m.M
									} else {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
										if v84 != 0 {
											v86 = l0 + int32(1308)
											for {
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
												v93 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v89, v89+int32(1))
												if v89 != v93 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v86, int32(2147483647))
											mBase = m.M
										} else {
										}
									}
									v103 = F___pthread_mutex_unlock(m, v73)
									mBase = m.M
									v109 = int32(27468704)
									v110 = F___pthread_mutex_lock(m, v109)
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
									v113 = F___pthread_mutex_unlock(m, v109)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
									F_my_free(m, v129)
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
										if v140 == int32(0) {
											m.G0 = v11 - int32(-64)
											return
										} else {
											v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
											if v143&int32(1) == int32(0) {
												m.G0 = v11 - int32(-64)
												return
											} else {
												F_my_free(m, v140)
												mBase = m.M
												v149 = m.ExcPending
												if v149 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v155 = m.ExcPending
													if v155 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v11 - int32(-64)
													return
												}
											}
										}
									}
								} else {
									F__Z15sql_print_errorPKcz(m, int32(8596852), int32(0))
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										v115 = v15
										v120 = int32(m.ExcTag)
										v121 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
										mBase = m.M
										v125 = m.ExcPending
										if v125 != 0 {
										} else {
											{
												m.ExcTag = uint32(v120)
												m.ExcVals[0] = uint64(v121)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v109 = int32(27468704)
										v110 = F___pthread_mutex_lock(m, v109)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
										v113 = F___pthread_mutex_unlock(m, v109)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
										F_my_free(m, v129)
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
											if v140 == int32(0) {
												m.G0 = v11 - int32(-64)
												return
											} else {
												v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
												if v143&int32(1) == int32(0) {
													m.G0 = v11 - int32(-64)
													return
												} else {
													F_my_free(m, v140)
													mBase = m.M
													v149 = m.ExcPending
													if v149 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v11 - int32(-64)
														return
													}
												}
											}
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 4))) = int32(0)
								v48 = F_my_sync(m, v30, int32(16))
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									v115 = v15
									v120 = int32(m.ExcTag)
									v121 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
									} else {
										{
											m.ExcTag = uint32(v120)
											m.ExcVals[0] = uint64(v121)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v51 = v48
									v54 = base.B2i32(v51 != int32(0))
									v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 8)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
									if v60 == int32(2) {
										v63 = int32(40)
									} else {
										v63 = int32(16)
									}
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v63)), 0, 4)))
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									v69 = v57 + base.I64_extend_i32_s(v65-v66)
									if v54 == int32(0) {
										v73 = l0 + int32(1008)
										v74 = F___pthread_mutex_lock(m, v73)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3560, 8))) = v69
										v77 = l0 + int32(1300)
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
										if v79 == int32(0) {
											v83 = F___private_cond_signal(m, v77, int32(-1))
											mBase = m.M
										} else {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
											if v84 != 0 {
												v86 = l0 + int32(1308)
												for {
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
													v93 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v89, v89+int32(1))
													if v89 != v93 {
														continue
													} else {
														break
													}
													break
												}
												F___wasilibc_futex_wake_wasix(m, v86, int32(2147483647))
												mBase = m.M
											} else {
											}
										}
										v103 = F___pthread_mutex_unlock(m, v73)
										mBase = m.M
										v109 = int32(27468704)
										v110 = F___pthread_mutex_lock(m, v109)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
										v113 = F___pthread_mutex_unlock(m, v109)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
										F_my_free(m, v129)
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
											if v140 == int32(0) {
												m.G0 = v11 - int32(-64)
												return
											} else {
												v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
												if v143&int32(1) == int32(0) {
													m.G0 = v11 - int32(-64)
													return
												} else {
													F_my_free(m, v140)
													mBase = m.M
													v149 = m.ExcPending
													if v149 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v11 - int32(-64)
														return
													}
												}
											}
										}
									} else {
										F__Z15sql_print_errorPKcz(m, int32(8596852), int32(0))
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											v115 = v15
											v120 = int32(m.ExcTag)
											v121 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											v124 = F__ZN27Binlog_checkpoint_log_eventD2Ev(m, v115)
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
											} else {
												{
													m.ExcTag = uint32(v120)
													m.ExcVals[0] = uint64(v121)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v109 = int32(27468704)
											v110 = F___pthread_mutex_lock(m, v109)
											mBase = m.M
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v69
											v113 = F___pthread_mutex_unlock(m, v109)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16752328)
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
											F_my_free(m, v129)
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16749940)
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
												if v140 == int32(0) {
													m.G0 = v11 - int32(-64)
													return
												} else {
													v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
													if v143&int32(1) == int32(0) {
														m.G0 = v11 - int32(-64)
														return
													} else {
														F_my_free(m, v140)
														mBase = m.M
														v149 = m.ExcPending
														if v149 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															m.G0 = v11 - int32(-64)
															return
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

package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ft_boolean_get_relevance(m *base.Module, l0 int32) float32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 float32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v3 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 36, 4)))
	return v3
}
func F_ft_boolean_reinit_search(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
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
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v261 int32
	_ = v261
	var v275 int32
	_ = v275
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v13 == int32(-1) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = int32(2)
	v19 = l0 + int32(60)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if int32(0) < v20 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v24 = l0 + int32(96)
	v26 = v20
	goto L7
L5:
	;
	goto L6
L6:
	;
	F_queue_fix(m, v19)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L31
	} else {
		goto L81
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v26<<(uint(int32(2))%32))), 0, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))))
	if v39&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	v261 = int32(1)
	if v261 < v26 {
		v26 = v26 - v261
		goto L7
	} else {
		goto L80
	}
L10:
	;
	v131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 1))) = uint8(v131)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 644, 1))))
	if v135 != 0 {
		goto L34
	} else {
		goto L35
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v44 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v108 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L13:
	;
	v48 = v44
	v50 = v38
	goto L14
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v56&int32(1) != 0 {
		goto L12
	} else {
		goto L16
	}
L15:
	;
	goto L12
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v59&int32(4) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v56 | int32(1)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v98 != 0 {
		v48 = v98
		v50 = v97
		goto L14
	} else {
		goto L27
	}
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 56, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
	v67 = int32(1)
	if base.Ui32(v64-v65) <= base.Ui32(int32(base.Ui32(v59)>>(uint(v67)%32))&v67) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8))) = int64(-1)
	if v48 == v38 {
		goto L9
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	v77 = v38
	goto L23
L23:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))))
	if v84&int32(4) != 0 {
		goto L9
	} else {
		goto L25
	}
L24:
	;
	goto L9
L25:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 60, 4))) = v88 + int32(1)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v92 != v48 {
		v77 = v92
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L15
L28:
	;
	v111 = int32(0)
	F_init_tree(m, v24, v111, v111, int32(8), int32(825), v111, v111, v111)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	F_reset_tree(m, v24)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L31
	} else {
		goto L33
	}
L31:
	;
	return
L32:
	;
	goto L10
L33:
	;
	goto L10
L34:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 792, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v140 = v136 + v137*int32(36)
	v143 = F___pthread_rwlock_tryrdlock(m, v140)
	mBase = m.M
	if v143 != int32(10) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	v212 = F__ft2_search_no_lock_1(m, l0, v38, int32(1))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L31
	} else {
		goto L62
	}
L37:
	;
	goto L36
L38:
	;
	goto L37
L39:
	;
	v148 = int32(-100)
	goto L40
L40:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	if v150 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v163 = F___pthread_rwlock_tryrdlock(m, v140)
	mBase = m.M
	if v163 != int32(10) {
		goto L38
	} else {
		goto L48
	}
L42:
	;
	goto L41
L43:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	if v153 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v154 = base.AtomicFence(m)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	if v155 == int32(0) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	if v158 != 0 {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v159 = base.AtomicFence(m)
	v161 = v148 + int32(2)
	if v161 != 0 {
		v148 = v161
		goto L40
	} else {
		goto L47
	}
L47:
	;
	goto L42
L48:
	;
	goto L49
L49:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v170 = int32(2147483647)
	if v169&v170 != v170 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L38
L51:
	;
	v205 = F___pthread_rwlock_tryrdlock(m, v140)
	mBase = m.M
	if v205 == int32(10) {
		goto L49
	} else {
		goto L61
	}
L52:
	;
	goto L53
L53:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	v181 = base.AtomicRmwCmpxchg32(m, v140, int32(4), v177, v177+int32(1))
	if v177 != v181 {
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v183 = int32(-1)
	v185 = base.AtomicRmwCmpxchg32(m, v140, int32(0), v169, v183)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4)))
	v188 = F___timedwait(m, v140, v183)
	mBase = m.M
	goto L56
L55:
	;
	goto L54
L56:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	v196 = base.AtomicRmwCmpxchg32(m, v140, int32(4), v192, v192-int32(1))
	if v192 != v196 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	if v188 == int32(0) {
		goto L51
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	if v188 != int32(27) {
		goto L38
	} else {
		goto L60
	}
L60:
	;
	goto L51
L61:
	;
	goto L50
L62:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 644, 1))))
	if v214 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 792, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v219 = v215 + v216*int32(36)
	goto L67
L64:
	;
	goto L65
L65:
	;
	if v212 != 0 {
		goto L1
	} else {
		goto L79
	}
L66:
	;
	goto L65
L67:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v231 = int32(1)
	v235 = v230 & int32(2147483647)
	if v235 != v231 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v242 != 0 {
		goto L76
	} else {
		goto L77
	}
L69:
	;
	v238 = v230 - v231
	goto L71
L70:
	;
	v238 = int32(0)
	goto L71
L71:
	;
	if v235 != int32(2147483647) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v242 = v238
	goto L74
L73:
	;
	v242 = int32(0)
	goto L74
L74:
	;
	v244 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v230, v242)
	if v244 != v230 {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	goto L68
L76:
	;
	goto L66
L77:
	;
	v246 = int32(0)
	if base.B2i32(v229 == v246)&base.B2i32(v246 <= v230) != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	F___wasilibc_futex_wake_wasix(m, v219, v235)
	mBase = m.M
	goto L76
L79:
	;
	goto L9
L80:
	;
	goto L8
L81:
	;
	goto L1
}
func F_ft_simple_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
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
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v151 int32
	_ = v151
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = v16
	goto L2
L1:
	;
	m.G0 = v14 + int32(16)
	return v151
L2:
	;
	if base.Ui32(v22) < base.Ui32(l2) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v151 = int32(0)
	goto L1
L4:
	;
	v34 = v22
	goto L7
L5:
	;
	goto L6
L6:
	;
	goto L3
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v14+int32(12), v34, l2)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v34
	v65 = int32(0)
	if base.Ui32(l2) <= base.Ui32(v34) {
		goto L22
	} else {
		goto L23
	}
L9:
	;
	goto L8
L10:
	;
	return int32(0)
L11:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v48&int32(7) != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v51 == int32(95) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v54 = int32(0)
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = v54 - v44
	goto L16
L15:
	;
	v58 = int32(1)
	goto L16
L16:
	;
	if int32(0) < v44 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v61 = v44
	goto L19
L18:
	;
	v61 = v58
	goto L19
L19:
	;
	v62 = v34 + v61
	if base.Ui32(v62) < base.Ui32(l2) {
		v34 = v62
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v151 = v54
	goto L1
L21:
	;
	v120 = v113 - v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v120
	if l4 != 0 {
		goto L40
	} else {
		goto L41
	}
L22:
	;
	v113 = v34
	v115 = v65
	v117 = int32(0)
	v119 = v34
	goto L21
L23:
	;
	goto L24
L24:
	;
	v73 = v34
	v75 = v65
	goto L25
L25:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 28, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v14+int32(12), v73, l2)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L10
	} else {
		goto L28
	}
L26:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v113 = v104
	v115 = v105
	v117 = v106
	v119 = v107
	goto L21
L27:
	;
	goto L26
L28:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v85&int32(7) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v92 = int32(0)
	v93 = int32(1)
	v94 = v75 + v93
	if v83 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v88 == int32(95) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v104 = v73
	v105 = v75
	v106 = int32(1)
	goto L27
L32:
	;
	v98 = v92 - v83
	goto L34
L33:
	;
	v98 = v93
	goto L34
L34:
	;
	if int32(0) < v83 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v101 = v83
	goto L37
L36:
	;
	v101 = v98
	goto L37
L37:
	;
	v102 = v73 + v101
	if base.Ui32(v102) < base.Ui32(l2) {
		v73 = v102
		v75 = v94
		goto L25
	} else {
		goto L38
	}
L38:
	;
	v104 = v102
	v105 = v94
	v106 = v92
	goto L27
L39:
	;
	if v117 != 0 {
		v22 = v113
		goto L2
	} else {
		goto L47
	}
L40:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542072, 0, 4)))
	if base.Ui32(v115) < base.Ui32(v123) {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v113
	v151 = int32(1)
	goto L1
L43:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542076, 0, 4)))
	if base.Ui32(v126) <= base.Ui32(v115) {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v128 = F_is_stopword(m, v119, v120)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L10
	} else {
		goto L45
	}
L45:
	;
	if v128 != 0 {
		goto L39
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	goto L6
}

package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FT_STOPWORD_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997456, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 108, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v5, v6, v7, v8, v9)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		return v12
	}
}
func F_ft_boolean_read_next(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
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
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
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
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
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
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v224 int64
	_ = v224
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v232 float32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int64
	_ = v253
	var v254 int64
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v273 float32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	if v15&int32(-2) != int32(2) {
		v326 = int32(-1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v326
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v22 = F__mi_check_index(m, v20, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v22 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = m.G1
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(368))), 0, 4)))
	goto L8
L6:
	;
	goto L7
L7:
	;
	v35 = F__mi_readinfo(m, v20, int32(0), int32(1))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L9
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v326 = v32
	goto L1
L9:
	;
	if v35 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v37 = m.G1
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(368))), 0, 4)))
	goto L13
L11:
	;
	goto L12
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v42 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v326 = v41
	goto L1
L14:
	;
	v46 = m.G1
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
	goto L17
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v12 + int32(8)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	if v55 != int32(2) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(137)
	v326 = int32(137)
	goto L1
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
	v319 = m.G1
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+int32(368))), 0, 4)))
	goto L100
L19:
	;
	v303 = m.G1
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+int32(368))), 0, 4)))
	goto L99
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = int32(3)
	v296 = int32(137)
	goto L19
L21:
	;
	v59 = l0 + int32(60)
	v61 = l0 + int32(96)
	goto L22
L22:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v73
	if v73 == int64(-1) {
		goto L20
	} else {
		goto L24
	}
L23:
	;
	goto L20
L24:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 8)))
	if v78 == v73 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v87 = v77
	goto L28
L26:
	;
	v224 = v73
	goto L27
L27:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 8)))
	if v230 != v224 {
		goto L81
	} else {
		goto L82
	}
L28:
	;
	v90 = F__ftb_climb_the_tree_1(m, l0, v87, int32(0))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L3
	} else {
		goto L30
	}
L29:
	;
	v224 = v215
	goto L27
L30:
	;
	if v90 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v296 = int32(128)
	goto L19
L32:
	;
	goto L33
L33:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 644, 1))))
	if v95 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 792, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v100 = v96 + v97*int32(36)
	v103 = F___pthread_rwlock_tryrdlock(m, v100)
	mBase = m.M
	if v103 != int32(10) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	v172 = F__ft2_search_no_lock_1(m, l0, v87, int32(0))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L3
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
	v108 = int32(-100)
	goto L40
L40:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if v110 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v123 = F___pthread_rwlock_tryrdlock(m, v100)
	mBase = m.M
	if v123 != int32(10) {
		goto L38
	} else {
		goto L48
	}
L42:
	;
	goto L41
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	if v113 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v114 = base.AtomicFence(m)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if v115 == int32(0) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	if v118 != 0 {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v119 = base.AtomicFence(m)
	v121 = v108 + int32(2)
	if v121 != 0 {
		v108 = v121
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
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v130 = int32(2147483647)
	if v129&v130 != v130 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L38
L51:
	;
	v165 = F___pthread_rwlock_tryrdlock(m, v100)
	mBase = m.M
	if v165 == int32(10) {
		goto L49
	} else {
		goto L61
	}
L52:
	;
	goto L53
L53:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v141 = base.AtomicRmwCmpxchg32(m, v100, int32(4), v137, v137+int32(1))
	if v137 != v141 {
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v143 = int32(-1)
	v145 = base.AtomicRmwCmpxchg32(m, v100, int32(0), v129, v143)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v148 = F___timedwait(m, v100, v143)
	mBase = m.M
	goto L56
L55:
	;
	goto L54
L56:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v156 = base.AtomicRmwCmpxchg32(m, v100, int32(4), v152, v152-int32(1))
	if v152 != v156 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	if v148 == int32(0) {
		goto L51
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	if v148 != int32(27) {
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
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 644, 1))))
	if v174 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 792, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v179 = v175 + v176*int32(36)
	goto L67
L64:
	;
	goto L65
L65:
	;
	F__downheap(m, v59, int32(1))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L3
	} else {
		goto L79
	}
L66:
	;
	goto L65
L67:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v191 = int32(1)
	v195 = v190 & int32(2147483647)
	if v195 != v191 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v202 != 0 {
		goto L76
	} else {
		goto L77
	}
L69:
	;
	v198 = v190 - v191
	goto L71
L70:
	;
	v198 = int32(0)
	goto L71
L71:
	;
	if v195 != int32(2147483647) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v202 = v198
	goto L74
L73:
	;
	v202 = int32(0)
	goto L74
L74:
	;
	v204 = base.AtomicRmwCmpxchg32(m, v179, int32(0), v190, v202)
	if v204 != v190 {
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
	v206 = int32(0)
	if base.B2i32(v189 == v206)&base.B2i32(v206 <= v190) != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	F___wasilibc_futex_wake_wasix(m, v179, v195)
	mBase = m.M
	goto L76
L79:
	;
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 8)))
	if v215 == v218 {
		v87 = v217
		goto L28
	} else {
		goto L80
	}
L80:
	;
	goto L29
L81:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	if v279 == int32(2) {
		goto L22
	} else {
		goto L98
	}
L82:
	;
	v232 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 36, 4)))
	if base.F32_gt(v232, float32(0)) == int32(0) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 48, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 56, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 60, 4)))
	if base.Ui32(v237) < base.Ui32(v238-v239) {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 52, 4)))
	if v242 != 0 {
		goto L81
	} else {
		goto L85
	}
L85:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v243 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v248 = F_tree_insert(m, v61, v12+int32(8), int32(0), v247)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L3
	} else {
		goto L89
	}
L87:
	;
	v254 = v224
	goto L88
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 8))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 308, 4))) = v256 & int32(1025)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 200, 4)))
	v261 = m.T0[v260].(func(*base.Module, int32, int64, int32) int32)(m, v20, v254, l1)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L3
	} else {
		goto L91
	}
L89:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	if v250&int32(2147483646) != 0 {
		goto L81
	} else {
		goto L90
	}
L90:
	;
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	v254 = v253
	goto L88
L91:
	;
	if v261 != 0 {
		goto L18
	} else {
		goto L92
	}
L92:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 308, 4))) = v263 | int32(2)
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
	if v267 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v296 = int32(0)
	goto L19
L94:
	;
	goto L95
L95:
	;
	v271 = int32(0)
	v273 = F_ft_boolean_find_relevance(m, l0, l1, v271)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L3
	} else {
		goto L96
	}
L96:
	;
	if base.F32_ne(v273, float32(0)) != 0 {
		v296 = v271
		goto L19
	} else {
		goto L97
	}
L97:
	;
	goto L81
L98:
	;
	goto L23
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4))) = v296
	goto L18
L100:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v326 = v323
	goto L1
}
func F_ft_default_parser_parse(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32, int32) int32)(m, l0, v2, v3)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_ft_free_stopwords(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997452, 0, 4)))
	if v3 != 0 {
		v5 = F_delete_tree(m, v3, int32(0))
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997452, 0, 4)))
			F_my_free(m, v8)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997452, 0, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997448, 0, 4))) = int32(0)
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997448, 0, 4))) = int32(0)
		return
	}
}
func F_ft_nlq_get_relevance(m *base.Module, l0 int32) float32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 float64
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2<<(uint(int32(4))%32)+int32(24))), 0, 8)))
	return base.F32_demote_f64(v8)
}
func F_ft_parse_init(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 == int32(0) {
		v6 = int32(0)
		F_init_tree(m, l0, v6, v6, int32(24), int32(840), v6, l1, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}

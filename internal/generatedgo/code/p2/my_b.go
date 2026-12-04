package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__my_b_cache_read_r(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int64
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int64
	_ = v221
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	if l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v22
	return int32(1)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 156, 4))) = v267
	v270 = v266 + int32(28)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	if v272 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v15 = l1
	v16 = l2
	v22 = int32(0)
	goto L6
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v31 = v26 + base.I64_extend_i32_s(v27-v28)
	v33 = int32(4095)
	v34 = base.I32_wrap_i64(v31) & v33
	v40 = (v16+v34+v33)&int32(-4096) - v34
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if base.Ui32(v40) <= base.Ui32(v41) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v54 != int32(4) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v53 = (v41-v40)&int32(-4096) + v40
	goto L8
L10:
	;
	goto L11
L11:
	;
	v53 = v40 - (v40-v41+int32(4095))&int32(-4096)
	goto L8
L12:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v58 = v57 - v31
	v59 = base.I64_extend_i32_u(v53)
	if base.Ui64(v58) < base.Ui64(v59) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v63 = v53
	goto L14
L14:
	;
	if v63 == int32(0) {
		goto L1
	} else {
		goto L18
	}
L15:
	;
	v61 = v58
	goto L17
L16:
	;
	v61 = v59
	goto L17
L17:
	;
	v63 = base.I32_wrap_i64(v61)
	goto L14
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v72 = F___pthread_mutex_lock(m, v71)
	mBase = m.M
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 156, 4)))
	v75 = v73 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 156, 4))) = v75
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 144, 4)))
	if v77 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v231
	v237 = int32(1)
	if base.Ui32(v230+v237) <= base.Ui32(v237) {
		goto L1
	} else {
		goto L88
	}
L20:
	;
	if v145 != 0 {
		goto L56
	} else {
		goto L57
	}
L21:
	;
	goto L20
L22:
	;
	v140 = F___pthread_mutex_unlock(m, v71)
	mBase = m.M
	v145 = int32(0)
	goto L21
L23:
	;
	if l0 == v77 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v115 = int32(1)
	if v75 == int32(0) {
		v145 = v115
		goto L21
	} else {
		goto L46
	}
L26:
	;
	v79 = int32(1)
	if v75 == int32(0) {
		v145 = v79
		goto L21
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if v75 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	goto L30
L30:
	;
	v89 = F_pthread_cond_wait(m, v71+int32(80), v71)
	mBase = m.M
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 156, 4)))
	if v90 != 0 {
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v145 = v79
	goto L21
L32:
	;
	goto L31
L33:
	;
	v95 = F_pthread_cond_signal(m, v71+int32(80))
	mBase = m.M
	goto L35
L34:
	;
	goto L35
L35:
	;
	goto L36
L36:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 152, 4)))
	if v103 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v114 = F_pthread_cond_wait(m, v71+int32(28), v71)
	mBase = m.M
	goto L36
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 164, 4))) = int32(0)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 152, 4))) = v112
	goto L22
L40:
	;
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 136, 8)))
	if base.Ui64(v31) <= base.Ui64(v104) {
		goto L22
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 144, 4)))
	if v109 != 0 {
		goto L38
	} else {
		goto L45
	}
L43:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 144, 4)))
	if v106 == int32(0) {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L38
L45:
	;
	goto L39
L46:
	;
	goto L47
L47:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 152, 4)))
	if v125 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v134 = F_pthread_cond_wait(m, v71+int32(28), v71)
	mBase = m.M
	goto L47
L50:
	;
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 136, 8)))
	if base.Ui64(v31) <= base.Ui64(v126) {
		goto L22
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 156, 4)))
	if v131 == int32(0) {
		v145 = v115
		goto L21
	} else {
		goto L55
	}
L53:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 156, 4)))
	if v128 == int32(0) {
		v145 = v115
		goto L21
	} else {
		goto L54
	}
L54:
	;
	goto L49
L55:
	;
	goto L49
L56:
	;
	v147 = int32(0)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v147 <= v149 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v217
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v219
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v217 == int32(-1) {
		goto L85
	} else {
		goto L86
	}
L59:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v152 != 0 {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v171 = v147
	v172 = v147
	goto L61
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v31
	if v171 != v63 {
		goto L72
	} else {
		goto L73
	}
L62:
	;
	v153 = int32(0)
	v155 = F_my_seek(m, v149, v31, v153, v153)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v162 = v149
	goto L64
L64:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v165 = F_my_read(m, v162, v163, v63, v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L65
	} else {
		goto L68
	}
L65:
	;
	return int32(0)
L66:
	;
	if v155 == int64(-1) {
		goto L2
	} else {
		goto L67
	}
L67:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v162 = v161
	goto L64
L68:
	;
	if v165 != int32(-1) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v170 = v165
	goto L71
L70:
	;
	v170 = int32(0)
	goto L71
L71:
	;
	v171 = v165
	v172 = v170
	goto L61
L72:
	;
	v176 = v171
	goto L74
L73:
	;
	v176 = int32(0)
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v176
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178 + v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = v176
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 8))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v182
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 156, 4))) = v186
	v189 = v185 + int32(28)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	if v191 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v215 = F___pthread_mutex_unlock(m, v185)
	mBase = m.M
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v230 = v171
	v231 = v216
	goto L19
L76:
	;
	v195 = F___private_cond_signal(m, v189, int32(-1))
	mBase = m.M
	goto L75
L77:
	;
	goto L78
L78:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 12, 4)))
	if v196 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v198 = v185 + int32(36)
	goto L82
L80:
	;
	goto L81
L81:
	;
	goto L75
L82:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v205 = base.AtomicRmwCmpxchg32(m, v198, int32(0), v201, v201+int32(1))
	if v201 != v205 {
		goto L82
	} else {
		goto L84
	}
L83:
	;
	F___wasilibc_futex_wake_wasix(m, v198, int32(2147483647))
	mBase = m.M
	goto L81
L84:
	;
	goto L83
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v223
	goto L1
L86:
	;
	goto L87
L87:
	;
	v230 = v219 - v223
	v231 = v223
	goto L19
L88:
	;
	if base.Ui32(v230) < base.Ui32(v16) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v242 = v230
	goto L91
L90:
	;
	v242 = v16
	goto L91
L91:
	;
	if v242 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	base.MemoryCopy(m, v15, v231, v242)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v244 + v242
	v249 = v16 - v242
	if v249 != 0 {
		v15 = v15 + v242
		v16 = v249
		v22 = v242 + v22
		goto L6
	} else {
		goto L95
	}
L95:
	;
	goto L7
L96:
	;
	v296 = F___pthread_mutex_unlock(m, v266)
	mBase = m.M
	return int32(1)
L97:
	;
	v276 = F___private_cond_signal(m, v270, int32(-1))
	mBase = m.M
	goto L96
L98:
	;
	goto L99
L99:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 12, 4)))
	if v277 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v279 = v266 + int32(36)
	goto L103
L101:
	;
	goto L102
L102:
	;
	goto L96
L103:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v286 = base.AtomicRmwCmpxchg32(m, v279, int32(0), v282, v282+int32(1))
	if v282 != v286 {
		goto L103
	} else {
		goto L105
	}
L104:
	;
	F___wasilibc_futex_wake_wasix(m, v279, int32(2147483647))
	mBase = m.M
	goto L102
L105:
	;
	goto L104
}
func F__my_b_cache_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v8 != l1 {
		v11 = l2 & int32(-4096)
		if v11 == int32(0) {
			return int32(0)
		} else {
			v14 = v11
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			if v15 != 0 {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v22 = F_my_seek(m, v16, v17, int32(0), v19&int32(16))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v22 == int64(-1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
						return int32(1)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(0)
						v34 = base.I64_extend_i32_u(v14)
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						if v35&int32(3145728) == int32(0) {
							v70 = v35
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
							v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								if v76 == int32(0) {
									v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
									return int32(0)
								} else {
									v83 = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
									return v83
								}
							}
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999472, 0, 4)))
							if v41 == int32(0) {
								v70 = v35
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
								v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									if v76 == int32(0) {
										v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
										return int32(0)
									} else {
										v83 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
										return v83
									}
								}
							} else {
								v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								v45 = v44 + v34
								v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
								if base.Ui64(v45) <= base.Ui64(v46) {
									v70 = v35
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
									v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										if v76 == int32(0) {
											v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
											return int32(0)
										} else {
											v83 = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
											return v83
										}
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v45
									v57 = m.T0[v41].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(base.Ui32(v35^int32(-1))>>(uint(int32(21))%32))&int32(1))
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return int32(0)
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
										if v57 == int32(0) {
											v70 = v59
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
											v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
											mBase = m.M
											v77 = m.ExcPending
											if v77 != 0 {
												return int32(0)
											} else {
												if v76 == int32(0) {
													v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
													return int32(0)
												} else {
													v83 = int32(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
													return v83
												}
											}
										} else {
											if v59&int32(16) == int32(0) {
												v83 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
												return v83
											} else {
												v66 = int32(0)
												F_my_error(m, v57, v66, v66)
												mBase = m.M
												v69 = m.ExcPending
												if v69 != 0 {
													return int32(0)
												} else {
													v83 = int32(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
													return v83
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
				v34 = base.I64_extend_i32_u(v14)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				if v35&int32(3145728) == int32(0) {
					v70 = v35
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
					v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int32(0)
					} else {
						if v76 == int32(0) {
							v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
							return int32(0)
						} else {
							v83 = int32(-1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
							return v83
						}
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999472, 0, 4)))
					if v41 == int32(0) {
						v70 = v35
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
						v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							if v76 == int32(0) {
								v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
								return int32(0)
							} else {
								v83 = int32(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
								return v83
							}
						}
					} else {
						v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v45 = v44 + v34
						v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
						if base.Ui64(v45) <= base.Ui64(v46) {
							v70 = v35
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
							v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								if v76 == int32(0) {
									v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
									return int32(0)
								} else {
									v83 = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
									return v83
								}
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v45
							v57 = m.T0[v41].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(base.Ui32(v35^int32(-1))>>(uint(int32(21))%32))&int32(1))
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								if v57 == int32(0) {
									v70 = v59
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
									v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										if v76 == int32(0) {
											v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
											return int32(0)
										} else {
											v83 = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
											return v83
										}
									}
								} else {
									if v59&int32(16) == int32(0) {
										v83 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
										return v83
									} else {
										v66 = int32(0)
										F_my_error(m, v57, v66, v66)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											v83 = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
											return v83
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
		v14 = l2
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		if v15 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v22 = F_my_seek(m, v16, v17, int32(0), v19&int32(16))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v22 == int64(-1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
					return int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(0)
					v34 = base.I64_extend_i32_u(v14)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					if v35&int32(3145728) == int32(0) {
						v70 = v35
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
						v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							if v76 == int32(0) {
								v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
								return int32(0)
							} else {
								v83 = int32(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
								return v83
							}
						}
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999472, 0, 4)))
						if v41 == int32(0) {
							v70 = v35
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
							v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								if v76 == int32(0) {
									v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
									return int32(0)
								} else {
									v83 = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
									return v83
								}
							}
						} else {
							v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v45 = v44 + v34
							v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
							if base.Ui64(v45) <= base.Ui64(v46) {
								v70 = v35
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
								v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									if v76 == int32(0) {
										v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
										return int32(0)
									} else {
										v83 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
										return v83
									}
								}
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v45
								v57 = m.T0[v41].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(base.Ui32(v35^int32(-1))>>(uint(int32(21))%32))&int32(1))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									if v57 == int32(0) {
										v70 = v59
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
										v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											if v76 == int32(0) {
												v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
												return int32(0)
											} else {
												v83 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
												return v83
											}
										}
									} else {
										if v59&int32(16) == int32(0) {
											v83 = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
											return v83
										} else {
											v66 = int32(0)
											F_my_error(m, v57, v66, v66)
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												return int32(0)
											} else {
												v83 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
												return v83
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
			v34 = base.I64_extend_i32_u(v14)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			if v35&int32(3145728) == int32(0) {
				v70 = v35
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return int32(0)
				} else {
					if v76 == int32(0) {
						v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
						return int32(0)
					} else {
						v83 = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
						return v83
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999472, 0, 4)))
				if v41 == int32(0) {
					v70 = v35
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
					v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int32(0)
					} else {
						if v76 == int32(0) {
							v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
							return int32(0)
						} else {
							v83 = int32(-1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
							return v83
						}
					}
				} else {
					v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v45 = v44 + v34
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
					if base.Ui64(v45) <= base.Ui64(v46) {
						v70 = v35
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
						v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							if v76 == int32(0) {
								v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
								return int32(0)
							} else {
								v83 = int32(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
								return v83
							}
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v45
						v57 = m.T0[v41].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(base.Ui32(v35^int32(-1))>>(uint(int32(21))%32))&int32(1))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							if v57 == int32(0) {
								v70 = v59
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
								v76 = F_my_write(m, v73, l1, v14, v70|int32(4))
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									if v76 == int32(0) {
										v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v87 + v34
										return int32(0)
									} else {
										v83 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
										return v83
									}
								}
							} else {
								if v59&int32(16) == int32(0) {
									v83 = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
									return v83
								} else {
									v66 = int32(0)
									F_my_error(m, v57, v66, v66)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										v83 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v83
										return v83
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
func F_my_b_flush_io_cache(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v182 int32
	_ = v182
	v3 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v12 == int32(3) {
		v15 = l1
	} else {
		v15 = v3
	}
	if v12&int32(-2) != int32(2) {
		if v15 == int32(0) {
			v166 = v3
		} else {
			v155 = F___pthread_mutex_unlock(m, l0+int32(48))
			mBase = m.M
			v166 = int32(0)
		}
		return v166
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
		if v20 == int32(-1) {
			v23 = m.G0
			v25 = v23 - int32(512)
			m.G0 = v25
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))))
			if v31 != 0 {
				v32 = l0 + int32(120)
			} else {
				v32 = int32(0)
			}
			v33 = F_create_temp_file(m, v25, v27, v32)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v33
				m.G0 = v25 + int32(512)
				if int32(base.Ui32(v33)>>(uint(int32(31))%32)) != 0 {
					v182 = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
					return v182
				} else {
					if v15 != 0 {
						v47 = F___pthread_mutex_lock(m, l0+int32(48))
						mBase = m.M
					} else {
					}
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					if v48 == v49 {
						if v15 == int32(0) {
							v166 = v3
						} else {
							v155 = F___pthread_mutex_unlock(m, l0+int32(48))
							mBase = m.M
							v166 = int32(0)
						}
						return v166
					} else {
						v51 = int64(4294967295)
						v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						if v52 != v51 {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							v59 = v52 + base.I64_extend_i32_s(v48-v55)
						} else {
							v59 = v51
						}
						v60 = v48 - v49
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						if v12 == int32(3) {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							if v65&int32(3145728) == int32(0) {
								v89 = v65
								v91 = v49
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
								v95 = F_my_write(m, v92, v91, v60, v89|int32(4))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									if v95 != 0 {
										if v15 == int32(0) {
										} else {
											v115 = F___pthread_mutex_unlock(m, l0+int32(48))
											mBase = m.M
										}
										v182 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
										return v182
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v98
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
										if v15 == int32(0) {
										} else {
											v148 = F___pthread_mutex_unlock(m, l0+int32(48))
											mBase = m.M
										}
										v166 = int32(0)
										return v166
									}
								}
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999472, 0, 4)))
								if v71 == int32(0) {
									v89 = v65
									v91 = v49
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
									v95 = F_my_write(m, v92, v91, v60, v89|int32(4))
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										if v95 != 0 {
											if v15 == int32(0) {
											} else {
												v115 = F___pthread_mutex_unlock(m, l0+int32(48))
												mBase = m.M
											}
											v182 = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
											return v182
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v98
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
											if v15 == int32(0) {
											} else {
												v148 = F___pthread_mutex_unlock(m, l0+int32(48))
												mBase = m.M
											}
											v166 = int32(0)
											return v166
										}
									}
								} else {
									v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
									if base.Ui64(v59) <= base.Ui64(v74) {
										v89 = v65
										v91 = v49
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
										v95 = F_my_write(m, v92, v91, v60, v89|int32(4))
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											if v95 != 0 {
												if v15 == int32(0) {
												} else {
													v115 = F___pthread_mutex_unlock(m, l0+int32(48))
													mBase = m.M
												}
												v182 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
												return v182
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v98
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
												if v15 == int32(0) {
												} else {
													v148 = F___pthread_mutex_unlock(m, l0+int32(48))
													mBase = m.M
												}
												v166 = int32(0)
												return v166
											}
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v59
										v85 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(base.Ui32(v65^int32(-1))>>(uint(int32(21))%32))&int32(1))
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return int32(0)
										} else {
											if v85 != 0 {
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
												if v100&int32(16) != 0 {
													v103 = int32(0)
													F_my_error(m, v85, v103, v103)
													mBase = m.M
													v106 = m.ExcPending
													if v106 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
														if v15 == int32(0) {
														} else {
															v115 = F___pthread_mutex_unlock(m, l0+int32(48))
															mBase = m.M
														}
														v182 = int32(-1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
														return v182
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
													if v15 == int32(0) {
													} else {
														v115 = F___pthread_mutex_unlock(m, l0+int32(48))
														mBase = m.M
													}
													v182 = int32(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
													return v182
												}
											} else {
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
												v89 = v87
												v91 = v88
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
												v95 = F_my_write(m, v92, v91, v60, v89|int32(4))
												mBase = m.M
												v96 = m.ExcPending
												if v96 != 0 {
													return int32(0)
												} else {
													if v95 != 0 {
														if v15 == int32(0) {
														} else {
															v115 = F___pthread_mutex_unlock(m, l0+int32(48))
															mBase = m.M
														}
														v182 = int32(-1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
														return v182
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
														v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v98
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
														v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
														v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
														if v15 == int32(0) {
														} else {
															v148 = F___pthread_mutex_unlock(m, l0+int32(48))
															mBase = m.M
														}
														v166 = int32(0)
														return v166
													}
												}
											}
										}
									}
								}
							}
						} else {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							v117 = m.T0[v116].(func(*base.Module, int32, int32, int32) int32)(m, l0, v49, v60)
							mBase = m.M
							v118 = m.ExcPending
							if v118 != 0 {
								return int32(0)
							} else {
								if v117 != 0 {
									if v15 == int32(0) {
										v166 = v117
										return v166
									} else {
										v123 = F___pthread_mutex_unlock(m, l0+int32(48))
										mBase = m.M
										return v117
									}
								} else {
									v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
									if base.Ui64(v125) <= base.Ui64(v126) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v125
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
									if v15 == int32(0) {
									} else {
										v148 = F___pthread_mutex_unlock(m, l0+int32(48))
										mBase = m.M
									}
									v166 = int32(0)
									return v166
								}
							}
						}
					}
				}
			}
		} else {
			if v15 != 0 {
				v47 = F___pthread_mutex_lock(m, l0+int32(48))
				mBase = m.M
			} else {
			}
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v48 == v49 {
				if v15 == int32(0) {
					v166 = v3
				} else {
					v155 = F___pthread_mutex_unlock(m, l0+int32(48))
					mBase = m.M
					v166 = int32(0)
				}
				return v166
			} else {
				v51 = int64(4294967295)
				v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
				if v52 != v51 {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v59 = v52 + base.I64_extend_i32_s(v48-v55)
				} else {
					v59 = v51
				}
				v60 = v48 - v49
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				if v12 == int32(3) {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					if v65&int32(3145728) == int32(0) {
						v89 = v65
						v91 = v49
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
						v95 = F_my_write(m, v92, v91, v60, v89|int32(4))
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							if v95 != 0 {
								if v15 == int32(0) {
								} else {
									v115 = F___pthread_mutex_unlock(m, l0+int32(48))
									mBase = m.M
								}
								v182 = int32(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
								return v182
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v98
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
								if v15 == int32(0) {
								} else {
									v148 = F___pthread_mutex_unlock(m, l0+int32(48))
									mBase = m.M
								}
								v166 = int32(0)
								return v166
							}
						}
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999472, 0, 4)))
						if v71 == int32(0) {
							v89 = v65
							v91 = v49
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
							v95 = F_my_write(m, v92, v91, v60, v89|int32(4))
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								if v95 != 0 {
									if v15 == int32(0) {
									} else {
										v115 = F___pthread_mutex_unlock(m, l0+int32(48))
										mBase = m.M
									}
									v182 = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
									return v182
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v98
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
									if v15 == int32(0) {
									} else {
										v148 = F___pthread_mutex_unlock(m, l0+int32(48))
										mBase = m.M
									}
									v166 = int32(0)
									return v166
								}
							}
						} else {
							v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
							if base.Ui64(v59) <= base.Ui64(v74) {
								v89 = v65
								v91 = v49
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
								v95 = F_my_write(m, v92, v91, v60, v89|int32(4))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									if v95 != 0 {
										if v15 == int32(0) {
										} else {
											v115 = F___pthread_mutex_unlock(m, l0+int32(48))
											mBase = m.M
										}
										v182 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
										return v182
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v98
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
										if v15 == int32(0) {
										} else {
											v148 = F___pthread_mutex_unlock(m, l0+int32(48))
											mBase = m.M
										}
										v166 = int32(0)
										return v166
									}
								}
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v59
								v85 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(base.Ui32(v65^int32(-1))>>(uint(int32(21))%32))&int32(1))
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									if v85 != 0 {
										v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
										if v100&int32(16) != 0 {
											v103 = int32(0)
											F_my_error(m, v85, v103, v103)
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
												if v15 == int32(0) {
												} else {
													v115 = F___pthread_mutex_unlock(m, l0+int32(48))
													mBase = m.M
												}
												v182 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
												return v182
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
											if v15 == int32(0) {
											} else {
												v115 = F___pthread_mutex_unlock(m, l0+int32(48))
												mBase = m.M
											}
											v182 = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
											return v182
										}
									} else {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										v89 = v87
										v91 = v88
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
										v95 = F_my_write(m, v92, v91, v60, v89|int32(4))
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											if v95 != 0 {
												if v15 == int32(0) {
												} else {
													v115 = F___pthread_mutex_unlock(m, l0+int32(48))
													mBase = m.M
												}
												v182 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v182
												return v182
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v98
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
												if v15 == int32(0) {
												} else {
													v148 = F___pthread_mutex_unlock(m, l0+int32(48))
													mBase = m.M
												}
												v166 = int32(0)
												return v166
											}
										}
									}
								}
							}
						}
					}
				} else {
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
					v117 = m.T0[v116].(func(*base.Module, int32, int32, int32) int32)(m, l0, v49, v60)
					mBase = m.M
					v118 = m.ExcPending
					if v118 != 0 {
						return int32(0)
					} else {
						if v117 != 0 {
							if v15 == int32(0) {
								v166 = v117
								return v166
							} else {
								v123 = F___pthread_mutex_unlock(m, l0+int32(48))
								mBase = m.M
								return v117
							}
						} else {
							v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
							if base.Ui64(v125) <= base.Ui64(v126) {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v125
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v49 + v62 - (v60+v61)&int32(4095)
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v138
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v140 + int32(1)
							if v15 == int32(0) {
							} else {
								v148 = F___pthread_mutex_unlock(m, l0+int32(48))
								mBase = m.M
							}
							v166 = int32(0)
							return v166
						}
					}
				}
			}
		}
	}
}
func F_my_b_seek(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v5 == int32(3) {
		v9 = F_my_b_flush_io_cache(m, l0, int32(1))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			v12 = v11
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v14 = l1 - v13
			switch v12 - int32(1) {
			case 0, 2:
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if base.Ui64(v14) < base.Ui64(base.I64_extend_i32_s(v17-v18)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18 + base.I32_wrap_i64(v14)
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v18
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l1
					return
				}
			case 1:
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if base.Ui64(v14) < base.Ui64(base.I64_extend_i32_s(v27-v28)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v28 + base.I32_wrap_i64(v14)
					return
				} else {
					v36 = F_my_b_flush_io_cache(m, l0, int32(1))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v38 + v39 - base.I32_wrap_i64(l1)&int32(4095)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l1
						return
					}
				}
			default:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l1
				return
			}
		}
	} else {
		v12 = v5
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v14 = l1 - v13
		switch v12 - int32(1) {
		case 0, 2:
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if base.Ui64(v14) < base.Ui64(base.I64_extend_i32_s(v17-v18)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18 + base.I32_wrap_i64(v14)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v18
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l1
				return
			}
		case 1:
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if base.Ui64(v14) < base.Ui64(base.I64_extend_i32_s(v27-v28)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v28 + base.I32_wrap_i64(v14)
				return
			} else {
				v36 = F_my_b_flush_io_cache(m, l0, int32(1))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v38 + v39 - base.I32_wrap_i64(l1)&int32(4095)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l1
					return
				}
			}
		default:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l1
			return
		}
	}
}

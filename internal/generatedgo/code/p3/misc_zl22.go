package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL22binlog_spill_to_engineP11st_io_cachePKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v93 int32
	_ = v93
	var v98 int64
	_ = v98
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v110 int64
	_ = v110
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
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
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v321 int64
	_ = v321
	var v358 int32
	_ = v358
	v4 = int32(0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v26 != l1 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v358
L2:
	;
	v358 = int32(0)
	goto L1
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v29 = base.I32_rem_u_s(l2, v28)
	v30 = l2 - v29
	if v30 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	v33 = l2
	goto L5
L5:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468960, 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395880, 0, 4)))
	if base.Ui32(v35) < base.Ui32(v37) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v33 = v30
	goto L5
L7:
	;
	v39 = v35
	goto L9
L8:
	;
	v39 = v37
	goto L9
L9:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v41 = base.I64_extend_i32_u(v33)
	v42 = v40 + v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v45 = int32(8)
	v47 = v43 + v45
	if l0 != v47 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v49 = int32(272)
	goto L12
L11:
	;
	v49 = v45
	goto L12
L12:
	;
	v50 = v43 + v49
	v52 = v50 + int32(176)
	if l1 != v26 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v225 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v227 = l1 + v205
	v228 = v33 - v205
	if base.Ui32(v228) < base.Ui32(v39) {
		goto L54
	} else {
		goto L55
	}
L14:
	;
	v205 = v4
	v206 = v4
	v212 = v4
	goto L13
L15:
	;
	goto L16
L16:
	;
	if l0 == v47 {
		v205 = v4
		v206 = v4
		v212 = v4
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 488, 8)))
	v63 = v43 + int32(1200)
	v65 = v43 + int32(1204)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1204, 4)))
	v70 = v66
	v73 = v4
	v74 = v4
	v75 = base.B2i32(v55 != int64(-1)) & (base.B2i32(base.Ui64(v55) < base.Ui64(v42)) & base.B2i32(base.Ui64(v40) <= base.Ui64(v55)))
	v80 = v4
	goto L19
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1208, 4))) = v65
	v205 = v73
	v206 = v74
	v212 = v80
	goto L13
L19:
	;
	v93 = v75 & int32(1)
	if v93 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v185
	goto L18
L21:
	;
	goto L20
L22:
	;
	v143 = base.I32_wrap_i64(v136 - (v40 + base.I64_extend_i32_u(v73)))
	if v143 != 0 {
		goto L42
	} else {
		goto L43
	}
L23:
	;
	v131 = int32(0)
	if base.Ui64(v42) <= base.Ui64(v55) {
		v185 = v70
		goto L21
	} else {
		goto L40
	}
L24:
	;
	if base.Ui64(v123) < base.Ui64(v42) {
		v135 = v122
		v136 = v123
		v137 = v124
		v138 = v125
		goto L22
	} else {
		goto L38
	}
L25:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v122 = v117
	v123 = v116
	v124 = v70 + int32(4)
	v125 = v120
	goto L24
L26:
	;
	if v93 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	if v70 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 8)))
	if v55 == v98 {
		v116 = v55
		v117 = v63
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	if v70 == int32(0) {
		goto L23
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if v70 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v103 = int32(0)
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 8)))
	if base.Ui64(v105) <= base.Ui64(v55) {
		v116 = v105
		v117 = v103
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v122 = v63
	v123 = v55
	v124 = v103
	v125 = v70
	goto L24
L35:
	;
	v185 = int32(0)
	goto L21
L36:
	;
	goto L37
L37:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 8)))
	v116 = v110
	v117 = int32(0)
	goto L25
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v70
	if v70 == int32(0) {
		goto L18
	} else {
		goto L39
	}
L39:
	;
	v205 = v73
	v206 = v74
	v212 = v80
	goto L13
L40:
	;
	v135 = v63
	v136 = v55
	v137 = v131
	v138 = v131
	goto L22
L41:
	;
	v70 = v180
	v73 = v176
	v74 = v178
	v75 = v75 & base.B2i32(v178 == int32(0))
	v80 = v179
	goto L19
L42:
	;
	if base.Ui32(v39) < base.Ui32(v143) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	if v74 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	if v80 == int32(0) {
		v176 = v73
		v178 = v135
		v179 = v137
		v180 = v138
		goto L41
	} else {
		goto L45
	}
L45:
	;
	goto L42
L46:
	;
	v147 = int32(0)
	v149 = v39
	v150 = v147
	v151 = v147
	v152 = v70
	goto L48
L47:
	;
	v149 = v143
	v150 = v135
	v151 = v137
	v152 = v138
	goto L48
L48:
	;
	v154 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v156 = l1 + v73
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 188, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v155, v156, v149, v52, v74, v80)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	return int32(0)
L50:
	;
	v165 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	v166 = int32(1)
	if v160 != 0 {
		v358 = v166
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 192, 4)))
	v171 = m.T0[v170].(func(*base.Module, int32, int32, int32, int32) int32)(m, v167, v156, v149, v52)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	if v171 != 0 {
		v358 = v166
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v176 = v149 + v73
	v178 = v150
	v179 = v151
	v180 = v152
	goto L41
L54:
	;
	v230 = v228
	goto L56
L55:
	;
	v230 = v39
	goto L56
L56:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 188, 4)))
	v234 = m.T0[v233].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v226, v227, v230, v52, v206, v212)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	v237 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	v238 = int32(1)
	if v234 != 0 {
		v358 = v238
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 192, 4)))
	v243 = m.T0[v242].(func(*base.Module, int32, int32, int32, int32) int32)(m, v239, v227, v230, v52)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L49
	} else {
		goto L59
	}
L59:
	;
	if v243 != 0 {
		v358 = v238
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v245 = v230 + v205
	if base.Ui32(v245) < base.Ui32(v33) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v250 = v245
	goto L64
L62:
	;
	goto L63
L63:
	;
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 192, 8))) = v321 + v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v42
	goto L2
L64:
	;
	v273 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v275 = l1 + v250
	v276 = v33 - v250
	if base.Ui32(v276) < base.Ui32(v39) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L63
L66:
	;
	v278 = v276
	goto L68
L67:
	;
	v278 = v39
	goto L68
L68:
	;
	v279 = int32(0)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 188, 4)))
	v284 = m.T0[v283].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v274, v275, v278, v52, v279, v279)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L49
	} else {
		goto L69
	}
L69:
	;
	v287 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	if v284 != 0 {
		v358 = v238
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 192, 4)))
	v292 = m.T0[v291].(func(*base.Module, int32, int32, int32, int32) int32)(m, v288, v275, v278, v52)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L49
	} else {
		goto L71
	}
L71:
	;
	if v292 != 0 {
		v358 = v238
		goto L1
	} else {
		goto L72
	}
L72:
	;
	v294 = v250 + v278
	if base.Ui32(v294) < base.Ui32(v33) {
		v250 = v294
		goto L64
	} else {
		goto L73
	}
L73:
	;
	goto L65
}
func F__ZL22btr_page_tuple_smallerP9btr_cur_tPK8dtuple_tPPtmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	v6 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 4)))
	v23 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 42, 1))))
	if v6 <= v23 {
		v26 = int32(101)
	} else {
		v26 = int32(99)
	}
	v27 = v20 + v26
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27-int32(2))), 0, 2))))
	v31 = int32(8)
	v37 = (v30<<(uint(v31)%32) | int32(base.Ui32(v30)>>(uint(v31)%32))) & int32(65535)
	v39 = int32(0)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v43 = v27 & (v39 - v41)
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 42, 1))))
	if v44 < v39 {
		if v30 == int32(0) {
			v100 = v6
			m.G0 = v17 + int32(16)
			return v100
		} else {
			v54 = (v41 - int32(1)) & (v37 + v27)
			v55 = int32(112)
			if base.Ui32(v54) < base.Ui32(v55) {
				v100 = v6
				m.G0 = v17 + int32(16)
				return v100
			} else {
				v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(40))), 0, 2))))
				v60 = int32(8)
				if base.Ui32((v59<<(uint(v60)%32)|int32(base.Ui32(v59)>>(uint(v60)%32)))&int32(65535)) < base.Ui32(v54) {
					v100 = v6
					m.G0 = v17 + int32(16)
					return v100
				} else {
					v68 = v54 + v43
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 2))))
					if v72 != 0 {
						v78 = int32(0)
					} else {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4)))
						v78 = int32(base.Ui32(v73)>>(uint(int32(20))%32)) & int32(1023)
					}
					v79 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v68, v70, v71, v78, l3, l4)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v79
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v85 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 2))) = uint16(v85)
						v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 2))))
						v92 = F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt(m, l1, v68, v84, v79, v89, v17+int32(14))
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							v100 = int32(base.Ui32(v92) >> (uint(int32(31)) % 32))
							m.G0 = v17 + int32(16)
							return v100
						}
					}
				}
			}
		}
	} else {
		v54 = v37
		v55 = int32(116)
		if base.Ui32(v54) < base.Ui32(v55) {
			v100 = v6
			m.G0 = v17 + int32(16)
			return v100
		} else {
			v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(40))), 0, 2))))
			v60 = int32(8)
			if base.Ui32((v59<<(uint(v60)%32)|int32(base.Ui32(v59)>>(uint(v60)%32)))&int32(65535)) < base.Ui32(v54) {
				v100 = v6
				m.G0 = v17 + int32(16)
				return v100
			} else {
				v68 = v54 + v43
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 2))))
				if v72 != 0 {
					v78 = int32(0)
				} else {
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4)))
					v78 = int32(base.Ui32(v73)>>(uint(int32(20))%32)) & int32(1023)
				}
				v79 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v68, v70, v71, v78, l3, l4)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v79
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v85 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 2))) = uint16(v85)
					v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 2))))
					v92 = F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt(m, l1, v68, v84, v79, v89, v17+int32(14))
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						v100 = int32(base.Ui32(v92) >> (uint(int32(31)) % 32))
						m.G0 = v17 + int32(16)
						return v100
					}
				}
			}
		}
	}
}
func F__ZL22create_multilinestringPc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16765160)
	return l0
}
func F__ZL22fseg_alloc_free_extentPKhP11buf_block_tPS2_P11fil_space_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v128 int64
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v159 int64
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v290 int64
	_ = v290
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	v7 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if base.Ui32(l0-v14) <= base.Ui32(int32(49)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(37)
	v328 = F__ZNK11fil_space_t13set_corruptedEv(m, l3)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L13
	} else {
		goto L73
	}
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v276) {
		goto L58
	} else {
		goto L59
	}
L4:
	;
	v265 = int32(base.Ui32(v42)>>(uint(int32(1))%32)) & int32(7)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v265 != 0 {
		goto L55
	} else {
		goto L56
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v25 = int32(8)
	v29 = int32(base.Ui32((v19^base.I32_rotr(v19, int32(16)))&int32(-16711936))>>(uint(v25)%32)) ^ base.I32_rotr(v19, v25)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 76, 4)))
	if base.Ui32(v30) <= base.Ui32(v29) {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v58 = F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t(m, l3, int32(0), l2, l4, l5)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
	v33 = int32(8)
	v39 = (v32<<(uint(v33)%32) | int32(base.Ui32(v32)>>(uint(v33)%32))) & int32(65535)
	if base.Ui32(v39) < base.Ui32(int32(150)) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 192, 4)))
	v44 = v42 & int32(16)
	if v44 == int32(0) {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v51 = v42&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v51) {
		v271 = int32(0)
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(int32(2))%32))), 16873256, 4)))
	v271 = v56
	goto L3
L12:
	;
	return v259
L13:
	;
	return int32(0)
L14:
	;
	if v58 == int32(0) {
		v259 = v7
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v65 = v58 + int32(23)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v67&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, l4, v180, v58, l0, int32(8))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L13
	} else {
		goto L41
	}
L17:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v72 == int32(4) {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v75 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v75)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 168, 4)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v82) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L19
L21:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v156&int32(1) != 0 {
		goto L16
	} else {
		goto L39
	}
L22:
	;
	v85 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v66, int32(16), 8))), uint64(v85))
	goto L21
L23:
	;
	goto L24
L24:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v90 = v88 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v90)
	if v88&int32(3) == int32(1) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	goto L21
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v96 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v104 = v101
	v105 = v96 << (uint(int32(3)) % 32)
	goto L28
L28:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v108 != v66 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L25
L30:
	;
	v140 = int32(8)
	v143 = v105 - v140
	if v143 != 0 {
		v104 = v104 + v140
		v105 = v143
		goto L28
	} else {
		goto L38
	}
L31:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(4))), 0, 4)))
	if v112&int32(6) == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	if v112&int32(16) != 0 {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(4))), 0, 4))) = v112 | int32(16)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v124&int32(8) != 0 {
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v128 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v66, int32(16), 8)))))
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v128) < base.Ui64(int64(2)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v136 = int32(8)
	goto L37
L36:
	;
	v136 = int32(0)
	goto L37
L37:
	;
	v137 = v129&int32(247) | v136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v137)
	goto L21
L38:
	;
	goto L29
L39:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8)))
	v160 = int32(1)
	v162 = v65 - v77
	v165 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v159, v66, v160, v160, v162&int32(65535))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L13
	} else {
		goto L40
	}
L40:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v167)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 516, 4))) = v165 - v169 - int32(7)
	v175 = v162 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v175)
	goto L16
L41:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v188 = int32(65535)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 168, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 76, 4)))
	v198 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, l1, (l0-v184+int32(12))&v188, v190, (v58-v191+int32(8))&v188, v197, l4)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L13
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v198
	if v198 != 0 {
		v259 = v7
		goto L12
	} else {
		goto L43
	}
L43:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v205) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v243) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	v209 = int32(64)
	goto L47
L46:
	;
	v209 = int32(base.Ui32(int32(1048576)) >> (uint(v205) % 32))
	goto L47
L47:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v214 = (int32(0) - v212) & v58
	v226 = base.I32_div_u_s(v58-v214-int32(150), int32(base.Ui32(v209<<(uint(int32(1))%32)+int32(6))>>(uint(int32(3))%32))+int32(24))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
	v234 = int32(8)
	goto L44
L48:
	;
	v247 = int32(64)
	goto L50
L49:
	;
	v247 = int32(base.Ui32(int32(1048576)) >> (uint(v243) % 32))
	goto L50
L50:
	;
	v249 = F__ZL19fseg_fill_free_listPKhP11buf_block_tP11fil_space_tjP5mtr_t(m, l0, l1, l3, v209*v226+(int32(base.Ui32((v228^base.I32_rotr(v228, int32(16)))&int32(-16711936))>>(uint(v234)%32))^base.I32_rotr(v228, v234))+v247, l4)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L13
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v249
	if v249 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v253 = int32(0)
	goto L54
L53:
	;
	v253 = v58
	goto L54
L54:
	;
	v259 = v253
	goto L12
L55:
	;
	v269 = int32(512) << (uint(v265) % 32)
	goto L57
L56:
	;
	v269 = v268
	goto L57
L57:
	;
	v271 = v269
	goto L3
L58:
	;
	v286 = int32(48)
	goto L60
L59:
	;
	v286 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v276)%32))+int32(6))>>(uint(int32(3))%32)) + int32(32)
	goto L60
L60:
	;
	if base.Ui32(v271-v286) <= base.Ui32(v39) {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v290 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))))
	if v44 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	goto L64
L63:
	;
	goto L65
L64:
	;
	v307 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v29)|v290<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l4, l5)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L13
	} else {
		goto L68
	}
L65:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v307
	if v307 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 168, 4)))
	return v310 + v39 - int32(8)
L70:
	;
	goto L71
L71:
	;
	v315 = F__ZNK11fil_space_t13set_corruptedEv(m, l3)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L13
	} else {
		goto L72
	}
L72:
	;
	return int32(0)
L73:
	;
	return int32(0)
}
func F__ZL22fts_fetch_store_doc_idPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(28))), 0, 1))))
	if v12 == int32(1) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
		if base.Ui32(v15-int32(32)) <= base.Ui32(int32(-32)) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876479), int32(8702557), int32(2304))
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v15 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				base.MemoryCopy(m, v7+int32(16), v22, v15)
			} else {
			}
			v25 = v7 + int32(16)
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v15)), 0, 1))) = uint8(v27)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
			v33 = F_sscanf(m, v25, int32(8427357), v7)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				if v33 != int32(1) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8818864), int32(8702557), int32(2310))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(48)
					return int32(0)
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8745120), int32(8702557), int32(2303))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL22innodb_buf_pool_updateImEvP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v5 = int32(18740096)
	v6 = F___pthread_mutex_lock(m, v5)
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v7
	v9 = F___pthread_mutex_unlock(m, v5)
	mBase = m.M
	return
}
func F__ZL22row_undo_mod_clust_lowP11undo_node_tPPtPP16mem_block_info_tS4_PhP9que_thr_tP5mtr_t14btr_latch_mode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v107 int64
	_ = v107
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v19 = l0 + int32(88)
	v20 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v19, l6, l5)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v149 = int32(37)
			m.G0 = v15 + int32(16)
			return v149
		} else {
			if l6 != int32(10) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
				v29 = int32(40)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v29)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v29)), 0, 4)))
				v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 8)))
				v36 = F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t(m, int32(7), v19, l1, l2, v27, v28, l4, v35, l5)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v69 = v36
					if v69 != 0 {
						v149 = v69
						m.G0 = v15 + int32(16)
						return v149
					} else {
						v70 = int32(0)
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
						v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
						v75 = v73 - int64(1)
						if base.Ui64(int64(2)) < base.Ui64(v75) {
							v149 = v70
							m.G0 = v15 + int32(16)
							return v149
						} else {
							switch base.I32_wrap_i64(v75) - int32(1) {
							case 0:
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								v98 = v81
								v99 = v70
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
								v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
								v107 = int64(56)
								v109 = int64(65280)
								v111 = int64(40)
								v114 = int64(16711680)
								v116 = int64(24)
								v118 = int64(4278190080)
								v120 = int64(8)
								F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									return int32(0)
								} else {
									v149 = int32(0)
									m.G0 = v15 + int32(16)
									return v149
								}
							case 1:
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
								if v87 != v89 {
									v149 = v70
									m.G0 = v15 + int32(16)
									return v149
								} else {
									v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
									if v91 != int32(14) {
										v98 = v87
										v99 = v70
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
										v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
										v107 = int64(56)
										v109 = int64(65280)
										v111 = int64(40)
										v114 = int64(16711680)
										v116 = int64(24)
										v118 = int64(4278190080)
										v120 = int64(8)
										F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											v149 = int32(0)
											m.G0 = v15 + int32(16)
											return v149
										}
									} else {
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 29, 1))))
										if v95 == int32(255) {
											v149 = v70
											m.G0 = v15 + int32(16)
											return v149
										} else {
											v98 = v87
											v99 = v70
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
											v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
											v107 = int64(56)
											v109 = int64(65280)
											v111 = int64(40)
											v114 = int64(16711680)
											v116 = int64(24)
											v118 = int64(4278190080)
											v120 = int64(8)
											F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return int32(0)
											} else {
												v149 = int32(0)
												m.G0 = v15 + int32(16)
												return v149
											}
										}
									}
								}
							default:
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
								if v82 != v84 {
									v149 = v70
									m.G0 = v15 + int32(16)
									return v149
								} else {
									v98 = v82
									v99 = int32(1)
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
									v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
									v107 = int64(56)
									v109 = int64(65280)
									v111 = int64(40)
									v114 = int64(16711680)
									v116 = int64(24)
									v118 = int64(4278190080)
									v120 = int64(8)
									F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
									mBase = m.M
									v145 = m.ExcPending
									if v145 != 0 {
										return int32(0)
									} else {
										v149 = int32(0)
										m.G0 = v15 + int32(16)
										return v149
									}
								}
							}
						}
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
				v43 = int32(40)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v43)), 0, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v43)), 0, 4)))
				v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 8)))
				v50 = F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t(m, int32(7), v19, l1, l2, l3, v15+int32(12), v41, v42, l4, v49, l5)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
					if v52 != 0 {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8699900), int32(8705545), int32(135))
						mBase = m.M
						v160 = m.ExcPending
						if v160 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v50 != 0 {
							v69 = v50
							if v69 != 0 {
								v149 = v69
								m.G0 = v15 + int32(16)
								return v149
							} else {
								v70 = int32(0)
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
								v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
								v75 = v73 - int64(1)
								if base.Ui64(int64(2)) < base.Ui64(v75) {
									v149 = v70
									m.G0 = v15 + int32(16)
									return v149
								} else {
									switch base.I32_wrap_i64(v75) - int32(1) {
									case 0:
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										v98 = v81
										v99 = v70
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
										v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
										v107 = int64(56)
										v109 = int64(65280)
										v111 = int64(40)
										v114 = int64(16711680)
										v116 = int64(24)
										v118 = int64(4278190080)
										v120 = int64(8)
										F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											v149 = int32(0)
											m.G0 = v15 + int32(16)
											return v149
										}
									case 1:
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
										if v87 != v89 {
											v149 = v70
											m.G0 = v15 + int32(16)
											return v149
										} else {
											v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
											if v91 != int32(14) {
												v98 = v87
												v99 = v70
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
												v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
												v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
												v107 = int64(56)
												v109 = int64(65280)
												v111 = int64(40)
												v114 = int64(16711680)
												v116 = int64(24)
												v118 = int64(4278190080)
												v120 = int64(8)
												F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													return int32(0)
												} else {
													v149 = int32(0)
													m.G0 = v15 + int32(16)
													return v149
												}
											} else {
												v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
												v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 29, 1))))
												if v95 == int32(255) {
													v149 = v70
													m.G0 = v15 + int32(16)
													return v149
												} else {
													v98 = v87
													v99 = v70
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
													v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
													v107 = int64(56)
													v109 = int64(65280)
													v111 = int64(40)
													v114 = int64(16711680)
													v116 = int64(24)
													v118 = int64(4278190080)
													v120 = int64(8)
													F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														return int32(0)
													} else {
														v149 = int32(0)
														m.G0 = v15 + int32(16)
														return v149
													}
												}
											}
										}
									default:
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
										if v82 != v84 {
											v149 = v70
											m.G0 = v15 + int32(16)
											return v149
										} else {
											v98 = v82
											v99 = int32(1)
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
											v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
											v107 = int64(56)
											v109 = int64(65280)
											v111 = int64(40)
											v114 = int64(16711680)
											v116 = int64(24)
											v118 = int64(4278190080)
											v120 = int64(8)
											F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return int32(0)
											} else {
												v149 = int32(0)
												m.G0 = v15 + int32(16)
												return v149
											}
										}
									}
								}
							}
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
							if v53 != int32(16859932) {
								v69 = v50
								if v69 != 0 {
									v149 = v69
									m.G0 = v15 + int32(16)
									return v149
								} else {
									v70 = int32(0)
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
									v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
									v75 = v73 - int64(1)
									if base.Ui64(int64(2)) < base.Ui64(v75) {
										v149 = v70
										m.G0 = v15 + int32(16)
										return v149
									} else {
										switch base.I32_wrap_i64(v75) - int32(1) {
										case 0:
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											v98 = v81
											v99 = v70
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
											v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
											v107 = int64(56)
											v109 = int64(65280)
											v111 = int64(40)
											v114 = int64(16711680)
											v116 = int64(24)
											v118 = int64(4278190080)
											v120 = int64(8)
											F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return int32(0)
											} else {
												v149 = int32(0)
												m.G0 = v15 + int32(16)
												return v149
											}
										case 1:
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
											if v87 != v89 {
												v149 = v70
												m.G0 = v15 + int32(16)
												return v149
											} else {
												v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
												if v91 != int32(14) {
													v98 = v87
													v99 = v70
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
													v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
													v107 = int64(56)
													v109 = int64(65280)
													v111 = int64(40)
													v114 = int64(16711680)
													v116 = int64(24)
													v118 = int64(4278190080)
													v120 = int64(8)
													F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														return int32(0)
													} else {
														v149 = int32(0)
														m.G0 = v15 + int32(16)
														return v149
													}
												} else {
													v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
													v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 29, 1))))
													if v95 == int32(255) {
														v149 = v70
														m.G0 = v15 + int32(16)
														return v149
													} else {
														v98 = v87
														v99 = v70
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
														v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
														v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
														v107 = int64(56)
														v109 = int64(65280)
														v111 = int64(40)
														v114 = int64(16711680)
														v116 = int64(24)
														v118 = int64(4278190080)
														v120 = int64(8)
														F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return int32(0)
														} else {
															v149 = int32(0)
															m.G0 = v15 + int32(16)
															return v149
														}
													}
												}
											}
										default:
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
											if v82 != v84 {
												v149 = v70
												m.G0 = v15 + int32(16)
												return v149
											} else {
												v98 = v82
												v99 = int32(1)
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
												v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
												v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
												v107 = int64(56)
												v109 = int64(65280)
												v111 = int64(40)
												v114 = int64(16711680)
												v116 = int64(24)
												v118 = int64(4278190080)
												v120 = int64(8)
												F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													return int32(0)
												} else {
													v149 = int32(0)
													m.G0 = v15 + int32(16)
													return v149
												}
											}
										}
									}
								}
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 64, 4)))
								if v58 == int32(0) {
									v69 = v50
									if v69 != 0 {
										v149 = v69
										m.G0 = v15 + int32(16)
										return v149
									} else {
										v70 = int32(0)
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
										v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
										v75 = v73 - int64(1)
										if base.Ui64(int64(2)) < base.Ui64(v75) {
											v149 = v70
											m.G0 = v15 + int32(16)
											return v149
										} else {
											switch base.I32_wrap_i64(v75) - int32(1) {
											case 0:
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
												v98 = v81
												v99 = v70
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
												v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
												v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
												v107 = int64(56)
												v109 = int64(65280)
												v111 = int64(40)
												v114 = int64(16711680)
												v116 = int64(24)
												v118 = int64(4278190080)
												v120 = int64(8)
												F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													return int32(0)
												} else {
													v149 = int32(0)
													m.G0 = v15 + int32(16)
													return v149
												}
											case 1:
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
												if v87 != v89 {
													v149 = v70
													m.G0 = v15 + int32(16)
													return v149
												} else {
													v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
													if v91 != int32(14) {
														v98 = v87
														v99 = v70
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
														v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
														v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
														v107 = int64(56)
														v109 = int64(65280)
														v111 = int64(40)
														v114 = int64(16711680)
														v116 = int64(24)
														v118 = int64(4278190080)
														v120 = int64(8)
														F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return int32(0)
														} else {
															v149 = int32(0)
															m.G0 = v15 + int32(16)
															return v149
														}
													} else {
														v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
														v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 29, 1))))
														if v95 == int32(255) {
															v149 = v70
															m.G0 = v15 + int32(16)
															return v149
														} else {
															v98 = v87
															v99 = v70
															v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
															v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
															v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
															v107 = int64(56)
															v109 = int64(65280)
															v111 = int64(40)
															v114 = int64(16711680)
															v116 = int64(24)
															v118 = int64(4278190080)
															v120 = int64(8)
															F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																return int32(0)
															} else {
																v149 = int32(0)
																m.G0 = v15 + int32(16)
																return v149
															}
														}
													}
												}
											default:
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
												if v82 != v84 {
													v149 = v70
													m.G0 = v15 + int32(16)
													return v149
												} else {
													v98 = v82
													v99 = int32(1)
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
													v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
													v107 = int64(56)
													v109 = int64(65280)
													v111 = int64(40)
													v114 = int64(16711680)
													v116 = int64(24)
													v118 = int64(4278190080)
													v120 = int64(8)
													F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														return int32(0)
													} else {
														v149 = int32(0)
														m.G0 = v15 + int32(16)
														return v149
													}
												}
											}
										}
									}
								} else {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
									v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
									if v62 != int32(20) {
										v69 = v50
										if v69 != 0 {
											v149 = v69
											m.G0 = v15 + int32(16)
											return v149
										} else {
											v70 = int32(0)
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
											v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
											v75 = v73 - int64(1)
											if base.Ui64(int64(2)) < base.Ui64(v75) {
												v149 = v70
												m.G0 = v15 + int32(16)
												return v149
											} else {
												switch base.I32_wrap_i64(v75) - int32(1) {
												case 0:
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
													v98 = v81
													v99 = v70
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
													v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
													v107 = int64(56)
													v109 = int64(65280)
													v111 = int64(40)
													v114 = int64(16711680)
													v116 = int64(24)
													v118 = int64(4278190080)
													v120 = int64(8)
													F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														return int32(0)
													} else {
														v149 = int32(0)
														m.G0 = v15 + int32(16)
														return v149
													}
												case 1:
													v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
													if v87 != v89 {
														v149 = v70
														m.G0 = v15 + int32(16)
														return v149
													} else {
														v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
														if v91 != int32(14) {
															v98 = v87
															v99 = v70
															v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
															v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
															v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
															v107 = int64(56)
															v109 = int64(65280)
															v111 = int64(40)
															v114 = int64(16711680)
															v116 = int64(24)
															v118 = int64(4278190080)
															v120 = int64(8)
															F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																return int32(0)
															} else {
																v149 = int32(0)
																m.G0 = v15 + int32(16)
																return v149
															}
														} else {
															v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
															v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 29, 1))))
															if v95 == int32(255) {
																v149 = v70
																m.G0 = v15 + int32(16)
																return v149
															} else {
																v98 = v87
																v99 = v70
																v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
																v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
																v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
																v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
																v107 = int64(56)
																v109 = int64(65280)
																v111 = int64(40)
																v114 = int64(16711680)
																v116 = int64(24)
																v118 = int64(4278190080)
																v120 = int64(8)
																F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
																mBase = m.M
																v145 = m.ExcPending
																if v145 != 0 {
																	return int32(0)
																} else {
																	v149 = int32(0)
																	m.G0 = v15 + int32(16)
																	return v149
																}
															}
														}
													}
												default:
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
													v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
													if v82 != v84 {
														v149 = v70
														m.G0 = v15 + int32(16)
														return v149
													} else {
														v98 = v82
														v99 = int32(1)
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
														v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
														v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
														v107 = int64(56)
														v109 = int64(65280)
														v111 = int64(40)
														v114 = int64(16711680)
														v116 = int64(24)
														v118 = int64(4278190080)
														v120 = int64(8)
														F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return int32(0)
														} else {
															v149 = int32(0)
															m.G0 = v15 + int32(16)
															return v149
														}
													}
												}
											}
										}
									} else {
										F__Z17btr_reset_instantRK12dict_index_tbP5mtr_t(m, v56, int32(0), l5)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return int32(0)
										} else {
											v69 = v50
											if v69 != 0 {
												v149 = v69
												m.G0 = v15 + int32(16)
												return v149
											} else {
												v70 = int32(0)
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
												v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
												v75 = v73 - int64(1)
												if base.Ui64(int64(2)) < base.Ui64(v75) {
													v149 = v70
													m.G0 = v15 + int32(16)
													return v149
												} else {
													switch base.I32_wrap_i64(v75) - int32(1) {
													case 0:
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
														v98 = v81
														v99 = v70
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
														v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
														v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
														v107 = int64(56)
														v109 = int64(65280)
														v111 = int64(40)
														v114 = int64(16711680)
														v116 = int64(24)
														v118 = int64(4278190080)
														v120 = int64(8)
														F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return int32(0)
														} else {
															v149 = int32(0)
															m.G0 = v15 + int32(16)
															return v149
														}
													case 1:
														v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
														v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
														if v87 != v89 {
															v149 = v70
															m.G0 = v15 + int32(16)
															return v149
														} else {
															v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
															if v91 != int32(14) {
																v98 = v87
																v99 = v70
																v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
																v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
																v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
																v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
																v107 = int64(56)
																v109 = int64(65280)
																v111 = int64(40)
																v114 = int64(16711680)
																v116 = int64(24)
																v118 = int64(4278190080)
																v120 = int64(8)
																F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
																mBase = m.M
																v145 = m.ExcPending
																if v145 != 0 {
																	return int32(0)
																} else {
																	v149 = int32(0)
																	m.G0 = v15 + int32(16)
																	return v149
																}
															} else {
																v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
																v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 29, 1))))
																if v95 == int32(255) {
																	v149 = v70
																	m.G0 = v15 + int32(16)
																	return v149
																} else {
																	v98 = v87
																	v99 = v70
																	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
																	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
																	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
																	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
																	v107 = int64(56)
																	v109 = int64(65280)
																	v111 = int64(40)
																	v114 = int64(16711680)
																	v116 = int64(24)
																	v118 = int64(4278190080)
																	v120 = int64(8)
																	F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
																	mBase = m.M
																	v145 = m.ExcPending
																	if v145 != 0 {
																		return int32(0)
																	} else {
																		v149 = int32(0)
																		m.G0 = v15 + int32(16)
																		return v149
																	}
																}
															}
														}
													default:
														v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
														v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
														if v82 != v84 {
															v149 = v70
															m.G0 = v15 + int32(16)
															return v149
														} else {
															v98 = v82
															v99 = int32(1)
															v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
															v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99*int32(20))), 0, 4)))
															v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
															v107 = int64(56)
															v109 = int64(65280)
															v111 = int64(40)
															v114 = int64(16711680)
															v116 = int64(24)
															v118 = int64(4278190080)
															v120 = int64(8)
															F__ZN5trx_t11evict_tableEyb(m, v98, v106<<(uint(v107)%64)|v106&v109<<(uint(v111)%64)|(v106&v114<<(uint(v116)%64)|v106&v118<<(uint(v120)%64))|(int64(base.Ui64(v106)>>(uint(v120)%64))&v118|int64(base.Ui64(v106)>>(uint(v116)%64))&v114|(int64(base.Ui64(v106)>>(uint(v111)%64))&v109|int64(base.Ui64(v106)>>(uint(v107)%64)))), base.B2i32(v73 == int64(2)))
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																return int32(0)
															} else {
																v149 = int32(0)
																m.G0 = v15 + int32(16)
																return v149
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
}
func F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 float64
	_ = v45
	var v47 float64
	_ = v47
	var v51 int32
	_ = v51
	var v52 float64
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 float64
	_ = v100
	var v102 float64
	_ = v102
	var v106 int32
	_ = v106
	var v107 float64
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 float64
	_ = v174
	var v176 float64
	_ = v176
	var v180 int32
	_ = v180
	var v181 float64
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 float64
	_ = v249
	var v251 float64
	_ = v251
	var v255 int32
	_ = v255
	var v256 float64
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 float64
	_ = v326
	var v328 float64
	_ = v328
	var v332 int32
	_ = v332
	var v333 float64
	_ = v333
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v434 float64
	_ = v434
	var v436 float64
	_ = v436
	var v440 int32
	_ = v440
	var v441 float64
	_ = v441
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v462 int32
	_ = v462
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v691 int32
	_ = v691
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13 + v14
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13 + int32(5)
	v21 = int32(-1)
	switch v17 - v14 {
	case 0:
		goto L14
	case 1:
		goto L13
	case 2:
		goto L12
	case 3:
		goto L11
	case 4:
		goto L10
	case 5:
		goto L9
	case 6:
		goto L8
	default:
		v691 = v21
		goto L1
	}
L1:
	;
	return v691
L2:
	;
	v691 = int32(0)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v660
	goto L2
L4:
	;
	v604 = v264 & int32(7)
	if v604 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L5:
	;
	v515 = v355 & int32(3)
	if v515 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L6:
	;
	v660 = v205 + v203*int32(5)
	goto L3
L7:
	;
	v660 = v13 + v115<<(uint(int32(2))%32) + int32(9)
	goto L3
L8:
	;
	if l4 == int32(0) {
		v691 = v21
		goto L1
	} else {
		goto L135
	}
L9:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 4)))
	v357 = v13 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v357
	v359 = int32(0)
	if v355 == v359 {
		v691 = v359
		goto L1
	} else {
		goto L106
	}
L10:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 4)))
	v266 = v13 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v266
	v268 = int32(0)
	if v264 == v268 {
		v691 = v268
		goto L1
	} else {
		goto L83
	}
L11:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 4)))
	v205 = v13 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v205
	v207 = int32(0)
	if v203 == v207 {
		v691 = v207
		goto L1
	} else {
		goto L66
	}
L12:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13 + int32(9)
	v119 = int32(0)
	if v115 == v119 {
		v691 = v119
		goto L1
	} else {
		goto L43
	}
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13 + int32(9)
	v62 = int32(0)
	if v58 == v62 {
		v691 = v62
		goto L1
	} else {
		goto L26
	}
L14:
	;
	v25 = l2 << (uint(int32(4)) % 32)
	if v25 == int32(0) {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v32 = l3
	goto L16
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = v41 + int32(8)
	if base.Ui32(l1) < base.Ui32(v43) {
		v691 = v21
		goto L1
	} else {
		goto L18
	}
L17:
	;
	goto L2
L18:
	;
	v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v43
	v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	if base.F64_gt(v47, v45) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = v45
	goto L21
L20:
	;
	goto L21
L21:
	;
	v51 = v32 + int32(8)
	v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
	if base.F64_lt(v52, v45) != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = v45
	goto L24
L23:
	;
	goto L24
L24:
	;
	v56 = v32 + int32(16)
	if base.Ui32(v56) < base.Ui32(l3+v25) {
		v32 = v56
		goto L16
	} else {
		goto L25
	}
L25:
	;
	goto L17
L26:
	;
	v66 = l2 << (uint(int32(4)) % 32)
	if v66 == int32(0) {
		v691 = v62
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v77 = v58
	goto L28
L28:
	;
	v87 = l3
	goto L30
L29:
	;
	v691 = v62
	goto L1
L30:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v96 = v94 + int32(8)
	if base.Ui32(l1) < base.Ui32(v96) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v114 = v77 - int32(1)
	if v114 != 0 {
		v77 = v114
		goto L28
	} else {
		goto L42
	}
L32:
	;
	return int32(-1)
L33:
	;
	goto L34
L34:
	;
	v100 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v96
	v102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
	if base.F64_gt(v102, v100) != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8))) = v100
	goto L37
L36:
	;
	goto L37
L37:
	;
	v106 = v87 + int32(8)
	v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
	if base.F64_lt(v107, v100) != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v100
	goto L40
L39:
	;
	goto L40
L40:
	;
	v111 = v87 + int32(16)
	if base.Ui32(v111) < base.Ui32(l3+v66) {
		v87 = v111
		goto L30
	} else {
		goto L41
	}
L41:
	;
	goto L31
L42:
	;
	goto L29
L43:
	;
	v123 = l2 << (uint(int32(4)) % 32)
	if v123 == int32(0) {
		goto L7
	} else {
		goto L44
	}
L44:
	;
	v134 = v115
	goto L45
L45:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v139 + int32(4)
	if v140 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v691 = v119
	goto L1
L47:
	;
	v153 = v140
	goto L50
L48:
	;
	goto L49
L49:
	;
	v202 = v134 - int32(1)
	if v202 != 0 {
		v134 = v202
		goto L45
	} else {
		goto L65
	}
L50:
	;
	v161 = l3
	goto L52
L51:
	;
	goto L49
L52:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v170 = v168 + int32(8)
	if base.Ui32(l1) < base.Ui32(v170) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v188 = v153 - int32(1)
	if v188 != 0 {
		v153 = v188
		goto L50
	} else {
		goto L64
	}
L54:
	;
	return int32(-1)
L55:
	;
	goto L56
L56:
	;
	v174 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v170
	v176 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 8)))
	if base.F64_gt(v176, v174) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 8))) = v174
	goto L59
L58:
	;
	goto L59
L59:
	;
	v180 = v161 + int32(8)
	v181 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 8)))
	if base.F64_lt(v181, v174) != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 8))) = v174
	goto L62
L61:
	;
	goto L62
L62:
	;
	v185 = v161 + int32(16)
	if base.Ui32(v185) < base.Ui32(v123+l3) {
		v161 = v185
		goto L52
	} else {
		goto L63
	}
L63:
	;
	goto L53
L64:
	;
	goto L51
L65:
	;
	goto L46
L66:
	;
	v211 = l2 << (uint(int32(4)) % 32)
	if v211 == int32(0) {
		goto L6
	} else {
		goto L67
	}
L67:
	;
	v222 = v203
	goto L68
L68:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v227 + int32(5)
	v236 = l3
	goto L70
L69:
	;
	v691 = v207
	goto L1
L70:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v245 = v243 + int32(8)
	if base.Ui32(l1) < base.Ui32(v245) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v263 = v222 - int32(1)
	if v263 != 0 {
		v222 = v263
		goto L68
	} else {
		goto L82
	}
L72:
	;
	return int32(-1)
L73:
	;
	goto L74
L74:
	;
	v249 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v245
	v251 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 8)))
	if base.F64_gt(v251, v249) != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 8))) = v249
	goto L77
L76:
	;
	goto L77
L77:
	;
	v255 = v236 + int32(8)
	v256 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 8)))
	if base.F64_lt(v256, v249) != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 8))) = v249
	goto L80
L79:
	;
	goto L80
L80:
	;
	v260 = v236 + int32(16)
	if base.Ui32(v260) < base.Ui32(v211+l3) {
		v236 = v260
		goto L70
	} else {
		goto L81
	}
L81:
	;
	goto L71
L82:
	;
	goto L69
L83:
	;
	v272 = l2 << (uint(int32(4)) % 32)
	if v272 == int32(0) {
		goto L4
	} else {
		goto L84
	}
L84:
	;
	v283 = v264
	goto L85
L85:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v288 + int32(5)
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v288 + int32(9)
	if v292 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v691 = v268
	goto L1
L87:
	;
	v305 = v292
	goto L90
L88:
	;
	goto L89
L89:
	;
	v354 = v283 - int32(1)
	if v354 != 0 {
		v283 = v354
		goto L85
	} else {
		goto L105
	}
L90:
	;
	v313 = l3
	goto L92
L91:
	;
	goto L89
L92:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v322 = v320 + int32(8)
	if base.Ui32(l1) < base.Ui32(v322) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v340 = v305 - int32(1)
	if v340 != 0 {
		v305 = v340
		goto L90
	} else {
		goto L104
	}
L94:
	;
	return int32(-1)
L95:
	;
	goto L96
L96:
	;
	v326 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v322
	v328 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 8)))
	if base.F64_gt(v328, v326) != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 8))) = v326
	goto L99
L98:
	;
	goto L99
L99:
	;
	v332 = v313 + int32(8)
	v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 8)))
	if base.F64_lt(v333, v326) != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 8))) = v326
	goto L102
L101:
	;
	goto L102
L102:
	;
	v337 = v313 + int32(16)
	if base.Ui32(v337) < base.Ui32(v272+l3) {
		v313 = v337
		goto L92
	} else {
		goto L103
	}
L103:
	;
	goto L93
L104:
	;
	goto L91
L105:
	;
	goto L86
L106:
	;
	v363 = l2 << (uint(int32(4)) % 32)
	if v363 == int32(0) {
		goto L5
	} else {
		goto L107
	}
L107:
	;
	v374 = v355
	goto L108
L108:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v379 + int32(5)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v379 + int32(9)
	if v383 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v691 = v359
	goto L1
L110:
	;
	v398 = v383
	goto L113
L111:
	;
	goto L112
L112:
	;
	v476 = v374 - int32(1)
	if v476 != 0 {
		v374 = v476
		goto L108
	} else {
		goto L134
	}
L113:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v399 + int32(4)
	if v400 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	goto L112
L115:
	;
	v413 = v400
	goto L118
L116:
	;
	goto L117
L117:
	;
	v462 = v398 - int32(1)
	if v462 != 0 {
		v398 = v462
		goto L113
	} else {
		goto L133
	}
L118:
	;
	v421 = l3
	goto L120
L119:
	;
	goto L117
L120:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v430 = v428 + int32(8)
	if base.Ui32(l1) < base.Ui32(v430) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v448 = v413 - int32(1)
	if v448 != 0 {
		v413 = v448
		goto L118
	} else {
		goto L132
	}
L122:
	;
	return int32(-1)
L123:
	;
	goto L124
L124:
	;
	v434 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v430
	v436 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
	if base.F64_gt(v436, v434) != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v434
	goto L127
L126:
	;
	goto L127
L127:
	;
	v440 = v421 + int32(8)
	v441 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 8)))
	if base.F64_lt(v441, v434) != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 8))) = v434
	goto L130
L129:
	;
	goto L130
L130:
	;
	v445 = v421 + int32(16)
	if base.Ui32(v445) < base.Ui32(v363+l3) {
		v421 = v445
		goto L120
	} else {
		goto L131
	}
L131:
	;
	goto L121
L132:
	;
	goto L119
L133:
	;
	goto L114
L134:
	;
	goto L109
L135:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13 + int32(9)
	if v479 == int32(0) {
		goto L2
	} else {
		goto L136
	}
L136:
	;
	v493 = v479
	goto L137
L137:
	;
	v497 = int32(0)
	v498 = F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m, l0, l1, l2, l3, v497)
	mBase = m.M
	if v498 == v497 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	return int32(-1)
L139:
	;
	v503 = v493 - int32(1)
	if v503 != 0 {
		v493 = v503
		goto L137
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	goto L138
L142:
	;
	v691 = int32(0)
	goto L1
L143:
	;
	if base.Ui32(v355) < base.Ui32(int32(4)) {
		v691 = v359
		goto L1
	} else {
		goto L150
	}
L144:
	;
	v545 = v355
	v549 = v357
	goto L143
L145:
	;
	goto L146
L146:
	;
	v519 = v355
	v521 = v515
	v523 = v357
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v523 + int32(5)
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 5, 4)))
	v538 = v523 + v533<<(uint(int32(2))%32) + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v538
	v540 = int32(1)
	v541 = v519 - v540
	v543 = v521 - v540
	if v543 != 0 {
		v519 = v541
		v521 = v543
		v523 = v538
		goto L147
	} else {
		goto L149
	}
L148:
	;
	v545 = v541
	v549 = v538
	goto L143
L149:
	;
	goto L148
L150:
	;
	v559 = v545
	v563 = v549
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v563 + int32(5)
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 5, 4)))
	v574 = int32(2)
	v576 = v563 + v573<<(uint(v574)%32)
	v578 = v576 + int32(14)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v578
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	v583 = v576 + v580<<(uint(v574)%32)
	v585 = v583 + int32(23)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v585
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	v590 = v583 + v587<<(uint(v574)%32)
	v592 = v590 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v592
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
	v599 = v590 + v594<<(uint(v574)%32) + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v599
	v602 = v559 - int32(4)
	if v602 != 0 {
		v559 = v602
		v563 = v599
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v691 = v359
	goto L1
L153:
	;
	goto L152
L154:
	;
	if base.Ui32(v264) < base.Ui32(int32(8)) {
		v660 = v630
		goto L3
	} else {
		goto L161
	}
L155:
	;
	v628 = v264
	v630 = v266
	goto L154
L156:
	;
	goto L157
L157:
	;
	v610 = v604
	v614 = v266
	goto L158
L158:
	;
	v622 = v614 + int32(9)
	v624 = v610 - int32(1)
	if v624 != 0 {
		v610 = v624
		v614 = v622
		goto L158
	} else {
		goto L160
	}
L159:
	;
	v628 = v264 & int32(-8)
	v630 = v622
	goto L154
L160:
	;
	goto L159
L161:
	;
	v642 = v628
	v644 = v630
	goto L162
L162:
	;
	v652 = v644 + int32(72)
	v654 = v642 - int32(8)
	if v654 != 0 {
		v642 = v654
		v644 = v652
		goto L162
	} else {
		goto L164
	}
L163:
	;
	v660 = v652
	goto L3
L164:
	;
	goto L163
}
func F__ZL22sel_trees_must_be_oredP15RANGE_OPT_PARAMP8SEL_TREES2_6BitmapILj64EE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v38 int32
	_ = v38
	var v47 int64
	_ = v47
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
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
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v100 int64
	_ = v100
	var v112 int64
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v275 int32
	_ = v275
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v400 int64
	_ = v400
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if (v25|v26)&(l3^int64(-1)) != int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l3 == int64(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(1)
L4:
	;
	goto L5
L5:
	;
	v38 = l0 + int32(336)
	v47 = l3
	goto L6
L6:
	;
	v63 = base.I64_ctz(v47)
	v66 = base.I32_wrap_i64(v63) << (uint(int32(2)) % 32)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v66)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v66)), 0, 4)))
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 6, 2))))
	v73 = int32(20)
	v74 = v72 * v73
	v75 = v68 + v74
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 3, 1))))
	v78 = v76 * v73
	v82 = v78 + v68
	v87 = v47 & base.I64_rotl(int64(-2), v63)
	v100 = l3
	goto L8
L7:
	;
	return int32(1)
L8:
	;
	v112 = base.I64_ctz(v100)
	if base.Ui64(v112) <= base.Ui64(v63) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v87 != int64(0) {
		v47 = v87
		goto L6
	} else {
		goto L47
	}
L10:
	;
	v400 = v100 & base.I64_rotl(int64(-2), v112)
	if v400 != int64(0) {
		v100 = v400
		goto L8
	} else {
		goto L46
	}
L11:
	;
	v116 = base.I32_wrap_i64(v112) << (uint(int32(2)) % 32)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v117)), 0, 4)))
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 6, 2))))
	v121 = int32(20)
	v122 = v120 * v121
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v38)), 0, 4)))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 3, 1))))
	v127 = v125 * v121
	v128 = v124 + v127
	if base.Ui32(v72) <= base.Ui32(v76) {
		v167 = v82
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v191 = v122 + v124
	if v167 == v75 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v130 = v82
	goto L14
L14:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(12))), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 144, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32, int32) int32)(m, v156, v157)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v167 = v165
	goto L12
L16:
	;
	return int32(0)
L17:
	;
	if v160 != 0 {
		v167 = v130
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v165 = v130 + int32(20)
	if base.Ui32(v165) < base.Ui32(v75) {
		v130 = v165
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	if base.Ui32(v120) <= base.Ui32(v125) {
		v310 = v128
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v196 = int32(32)
	v201 = v167 + v196
	v205 = v124 + v127 + v196
	v208 = v122 - v127 - int32(20)
	goto L22
L22:
	;
	if base.Ui32(v75) <= base.Ui32(v201-int32(12)) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v208 == int32(0) {
		goto L10
	} else {
		goto L29
	}
L24:
	;
	goto L23
L25:
	;
	if base.Ui32(v191) <= base.Ui32(v205-int32(12)) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v231 = int32(20)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 144, 4)))
	v241 = m.T0[v240].(func(*base.Module, int32, int32) int32)(m, v234, v233)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L16
	} else {
		goto L27
	}
L27:
	;
	if v241 != 0 {
		v201 = v201 + v231
		v205 = v205 + v231
		v208 = v208 - v231
		goto L22
	} else {
		goto L28
	}
L28:
	;
	goto L20
L29:
	;
	goto L20
L30:
	;
	if v310 == v191 {
		goto L1
	} else {
		goto L37
	}
L31:
	;
	v275 = v128
	goto L32
L32:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+int32(12))), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 144, 4)))
	v300 = m.T0[v299].(func(*base.Module, int32, int32) int32)(m, v296, v297)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L16
	} else {
		goto L34
	}
L33:
	;
	v310 = v303
	goto L30
L34:
	;
	if v300 != 0 {
		v310 = v275
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v303 = v275 + int32(20)
	if base.Ui32(v303) < base.Ui32(v191) {
		v275 = v303
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	v332 = v310 + int32(32)
	v336 = v82 + int32(32)
	v338 = v74 - v78 - v73
	goto L38
L38:
	;
	if base.Ui32(v191) <= base.Ui32(v332-int32(12)) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v338 != 0 {
		goto L1
	} else {
		goto L45
	}
L40:
	;
	goto L39
L41:
	;
	if base.Ui32(v75) <= base.Ui32(v336-int32(12)) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v362 = int32(20)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 144, 4)))
	v372 = m.T0[v371].(func(*base.Module, int32, int32) int32)(m, v365, v364)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L16
	} else {
		goto L43
	}
L43:
	;
	if v372 != 0 {
		v332 = v332 + v362
		v336 = v336 + v362
		v338 = v338 - v362
		goto L38
	} else {
		goto L44
	}
L44:
	;
	goto L1
L45:
	;
	goto L10
L46:
	;
	goto L9
L47:
	;
	goto L7
}

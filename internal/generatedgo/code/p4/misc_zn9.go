package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Event_log11write_cacheEP3THDP17binlog_cache_data(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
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
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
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
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217, v217__h uint64
	_, _ = v217, v217__h
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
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
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v333 int64
	_ = v333
	var v334 int64
	_ = v334
	var v339 int32
	_ = v339
	v13 = m.G0
	v15 = v13 - int32(80)
	m.G0 = v15
	v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4))))
	v21 = F_reinit_io_cache(m, l1, int32(1), v19, int32(0))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(80)
	return v339
L2:
	;
	return int32(0)
L3:
	;
	if v21 != 0 {
		v339 = int32(1026)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v26 != v27 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v118 = int32(27464520)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v118)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L2
	} else {
		goto L39
	}
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465460, 0, 4)))
	if v30 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
	if v32 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v40 = base.B2i32(v38 == int32(2))
	if v38 == int32(2) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3824, 8)))
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3824, 8))) = v109 + (v110 - v111)
	if v108 != 0 {
		goto L36
	} else {
		goto L37
	}
L10:
	;
	v41 = int32(44)
	goto L12
L11:
	;
	v41 = int32(20)
	goto L12
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v41)), 0, 4)))
	if v38 == int32(2) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v46 = int32(40)
	goto L15
L14:
	;
	v46 = int32(16)
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v46)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v53 = v43 - v48
	v54 = v33 - v34
	v56 = v50
	goto L16
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465332, 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465328, 0, 4)))
	if base.Ui32(v53) < base.Ui32(v54) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	v108 = base.B2i32(v102 == int32(-1))
	goto L9
L18:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v85 + v68
	v88 = v54 - v68
	if v88 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L19:
	;
	v68 = v53
	goto L21
L20:
	;
	v68 = v54
	goto L21
L21:
	;
	if base.Ui32(v66+v68) <= base.Ui32(v64) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v68 == int32(0) {
		goto L18
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v80 = F__my_b_write(m, int32(27465288), v56, v68)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L2
	} else {
		goto L29
	}
L25:
	;
	if v68 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	base.MemoryCopy(m, v66, v56, v68)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v74 = int32(27465328)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465328, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465328, 0, 4))) = v76 + v68
	goto L18
L29:
	;
	if v80 == int32(0) {
		goto L18
	} else {
		goto L30
	}
L30:
	;
	v108 = int32(1)
	goto L9
L31:
	;
	goto L17
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v91
	v93 = int32(0)
	v95 = F__my_b_read(m, l1, v93, v93)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	if v95 != 0 {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v99 = v97 - v98
	if v99 != 0 {
		v53 = v99
		v54 = v88
		v56 = v98
		goto L16
	} else {
		goto L35
	}
L35:
	;
	goto L31
L36:
	;
	v117 = int32(1026)
	goto L38
L37:
	;
	v117 = int32(0)
	goto L38
L38:
	;
	v339 = v117
	goto L1
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(9369)
	v126, v126__h = 0x0, 0x0
	v127 = int32(4)
	base.Simd_p_v128_store(m, v15, v127, v126, v126__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(27465460)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v122
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	if v137 != int32(255) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v140 = v127
	goto L42
L41:
	;
	v140 = int32(0)
	goto L42
L42:
	;
	if v137 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v142 = v140
	goto L45
L44:
	;
	v142 = int32(0)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v142
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v146 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v147 = int32(4)
	goto L48
L47:
	;
	v147 = int32(0)
	goto L48
L48:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465460, 0, 4)))
	if v149 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465472, 0, 4)))
	v156 = v15 - (v151+int32(15))&int32(-16)
	m.G0 = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(9370)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v156
	goto L51
L50:
	;
	goto L51
L51:
	;
	v162 = int32(27464520)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v162)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L2
	} else {
		goto L52
	}
L52:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 28, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 104, 4)))
	if v173 == int32(2) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v176 = int32(40)
	goto L55
L54:
	;
	v176 = int32(16)
	goto L55
L55:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v176)), 0, 4)))
	v181 = v147 | int32(19)
	v191 = v168 - v169 + v178
	goto L56
L56:
	;
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	if v199 == int32(2) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3824, 8)))
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3824, 8))) = v333 + v334
	v339 = v323
	goto L1
L58:
	;
	goto L57
L59:
	;
	v202 = int32(40)
	goto L61
L60:
	;
	v202 = int32(16)
	goto L61
L61:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v202)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v195 == v196+base.I64_extend_i32_s(v204-v205) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v323 = int32(0)
	goto L58
L63:
	;
	goto L64
L64:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v213 = v211 + int32(19)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if base.Ui32(v213) <= base.Ui32(v214) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v233 = int32(1024)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 57, 4)))
	if base.Ui32(v234) < base.Ui32(v181) {
		v323 = v233
		goto L58
	} else {
		goto L71
	}
L66:
	;
	v217, v217__h = base.Simd_p_v128_load(m, v211, int32(0))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 15, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 63, 4))) = v218
	base.Simd_p_v128_store(m, v15, int32(48), v217, v217__h)
	goto L65
L67:
	;
	goto L68
L68:
	;
	v226 = F__my_b_read(m, l1, v15+int32(48), int32(19))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L2
	} else {
		goto L69
	}
L69:
	;
	if v226 == int32(0) {
		goto L65
	} else {
		goto L70
	}
L70:
	;
	v323 = int32(1024)
	goto L58
L71:
	;
	v236 = v234 + (v142 - v147)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 57, 4))) = v236
	v238 = v236 + v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 61, 4))) = v238
	v242 = F__ZN16Log_event_writer12write_headerEPhm(m, v15, v15+int32(48))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L2
	} else {
		goto L72
	}
L72:
	;
	if v242 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v323 = int32(1026)
	goto L58
L74:
	;
	goto L75
L75:
	;
	v245 = v234 - v181
	if v245 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v250 = base.B2i32(v248 == int32(2))
	if v248 == int32(2) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	if v146 != 0 {
		goto L103
	} else {
		goto L104
	}
L79:
	;
	v251 = int32(44)
	goto L81
L80:
	;
	v251 = int32(20)
	goto L81
L81:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v251)), 0, 4)))
	if v248 == int32(2) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v256 = int32(40)
	goto L84
L83:
	;
	v256 = int32(16)
	goto L84
L84:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v256)), 0, 4)))
	v263 = v253 - v258
	v266 = v245
	goto L85
L85:
	;
	if v263 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L78
L87:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v274
	v276 = int32(0)
	v278 = F__my_b_read(m, l1, v276, v276)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L2
	} else {
		goto L90
	}
L88:
	;
	v287 = v263
	goto L89
L89:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v266) < base.Ui32(v287) {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	if v278 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v284 = int32(0)
	goto L93
L92:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v284 = v281 - v282
	goto L93
L93:
	;
	if v284 == int32(0) {
		v323 = v233
		goto L58
	} else {
		goto L94
	}
L94:
	;
	v287 = v284
	goto L89
L95:
	;
	v290 = v266
	goto L97
L96:
	;
	v290 = v287
	goto L97
L97:
	;
	v291 = F__ZN16Log_event_writer10write_dataEPKhm(m, v15, v288, v290)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L2
	} else {
		goto L98
	}
L98:
	;
	if v291 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v323 = int32(1026)
	goto L58
L100:
	;
	goto L101
L101:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v294 + v290
	v298 = v266 - v290
	if v298 != 0 {
		v263 = v287 - v290
		v266 = v298
		goto L85
	} else {
		goto L102
	}
L102:
	;
	goto L86
L103:
	;
	v314 = F_my_b_read(m, l1, v15+int32(48), int32(4))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L2
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v317 = F__ZN16Log_event_writer12write_footerEv(m, v15)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L2
	} else {
		goto L108
	}
L106:
	;
	if v314 != 0 {
		v323 = v233
		goto L58
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	if v317 == int32(0) {
		v191 = v238
		goto L56
	} else {
		goto L109
	}
L109:
	;
	v323 = int32(1026)
	goto L58
}
func F__ZN9Event_log17check_cache_errorEP3THDP17binlog_cache_data(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	v3 = int32(0)
	if l1 == v3 {
		v49 = v3
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 556, 4)))
		if v7 != int32(5) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
			if v28 == int32(0) {
				v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4))))
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				if v31 == v32+base.I64_extend_i32_s(v33-v34) {
					v49 = int32(0)
				} else {
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 1))))
					if v39&int32(10) == int32(0) {
						v49 = int32(0)
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
						if v45 != 0 {
							v49 = int32(1)
						} else {
							v49 = int32(0)
						}
					}
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
				if v45 != 0 {
					v49 = int32(1)
				} else {
					v49 = int32(0)
				}
			}
		} else {
			v10 = int32(1)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			if v11 <= int32(1196) {
				if base.Ui32(v11-int32(41)) < base.Ui32(int32(2)) {
					v49 = v10
				} else {
					if v11 != int32(1026) {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
						if v28 == int32(0) {
							v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4))))
							v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
							if v31 == v32+base.I64_extend_i32_s(v33-v34) {
								v49 = int32(0)
							} else {
								v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 1))))
								if v39&int32(10) == int32(0) {
									v49 = int32(0)
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
									if v45 != 0 {
										v49 = int32(1)
									} else {
										v49 = int32(0)
									}
								}
							}
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
							if v45 != 0 {
								v49 = int32(1)
							} else {
								v49 = int32(0)
							}
						}
					} else {
						v49 = v10
					}
				}
			} else {
				if v11 == int32(1197) {
					v49 = v10
				} else {
					if v11 == int32(1598) {
						v49 = v10
					} else {
						if v11 == int32(1705) {
							v49 = v10
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
							if v28 == int32(0) {
								v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4))))
								v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
								if v31 == v32+base.I64_extend_i32_s(v33-v34) {
									v49 = int32(0)
								} else {
									v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 1))))
									if v39&int32(10) == int32(0) {
										v49 = int32(0)
									} else {
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
										if v45 != 0 {
											v49 = int32(1)
										} else {
											v49 = int32(0)
										}
									}
								}
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
								if v45 != 0 {
									v49 = int32(1)
								} else {
									v49 = int32(0)
								}
							}
						}
					}
				}
			}
		}
	}
	return v49
}
func F__ZN9Event_log32flush_and_set_pending_rows_eventEP3THDP14Rows_log_eventP17binlog_cache_datab(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int64
	_ = v148
	var v149 int64
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v157 int64
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int64
	_ = v198
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v224 int32
	_ = v224
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v314 int64
	_ = v314
	var v324 int64
	_ = v324
	var v326 int64
	_ = v326
	var v334 int32
	_ = v334
	var v358 int32
	_ = v358
	var v366 int64
	_ = v366
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int64
	_ = v405
	var v416 int32
	_ = v416
	var v432 int32
	_ = v432
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v469 int32
	_ = v469
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v528 int32
	_ = v528
	var v531 int64
	_ = v531
	var v532 int64
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v636 int32
	_ = v636
	v5 = l4
	v29 = m.G0
	v31 = v29 - int32(80)
	m.G0 = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
	if v33 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = int32(9369)
		v36, v36__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v31, int32(36), v36, v36__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4))) = l3
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 44, 4)))
		if v48 == int32(3) {
			v51 = int32(27468592)
		} else {
			v51 = l3 + int32(232)
		}
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
		if v52 != int32(255) {
			v55 = int32(4)
		} else {
			v55 = int32(0)
		}
		if v52 != 0 {
			v57 = v55
		} else {
			v57 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 52, 4))) = v57
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 164, 4)))
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 160, 4)))
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395760, 0, 4)))
		if base.Ui64(base.I64_extend_i32_s(v59-v60)) <= base.Ui64(base.I64_extend_i32_u(v64-int32(31))) {
			v469 = v33
			v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
			v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 4, 4)))
			v496 = m.T0[v495].(func(*base.Module, int32, int32) int32)(m, v469, v31+int32(32))
			mBase = m.M
			v497 = m.ExcPending
			if v497 != 0 {
				return int32(0)
			} else {
				v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
				v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 20, 4)))
				v500 = m.T0[v499].(func(*base.Module, int32) int32)(m, v469)
				mBase = m.M
				v501 = m.ExcPending
				if v501 != 0 {
					return int32(0)
				} else {
					v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 4)))
					if v502 != 0 {
						v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 228, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 228, 4))) = v503 | v500
					} else {
					}
					if v496 != 0 {
						F__ZN9Event_log15set_write_errorEP3THDb(m, l0, l1, v5)
						mBase = m.M
						v507 = m.ExcPending
						if v507 != 0 {
							return int32(0)
						} else {
							v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
							v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 556, 4)))
							if v509 != int32(5) {
								v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
								if v528 == int32(0) {
									v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
									v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
									v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
									v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
									if v531 == v532+base.I64_extend_i32_s(v533-v534) {
									} else {
										v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
										if v539&int32(10) == int32(0) {
										} else {
											v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
											if v544 == int32(0) {
											} else {
												if v5 != 0 {
													v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
													v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
													if v549&int32(1) == int32(0) {
													} else {
														v554 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
													}
												} else {
													v554 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
												}
											}
										}
									}
								} else {
									v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
									if v544 == int32(0) {
									} else {
										if v5 != 0 {
											v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
											v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
											if v549&int32(1) == int32(0) {
											} else {
												v554 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
											}
										} else {
											v554 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
										}
									}
								}
							} else {
								v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 8, 4)))
								if v512 <= int32(1196) {
									if base.Ui32(v512-int32(41)) < base.Ui32(int32(2)) {
										if v5 != 0 {
											v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
											v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
											if v549&int32(1) == int32(0) {
											} else {
												v554 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
											}
										} else {
											v554 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
										}
									} else {
										if v512 != int32(1026) {
											v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
											if v528 == int32(0) {
												v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
												v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
												v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
												v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
												if v531 == v532+base.I64_extend_i32_s(v533-v534) {
												} else {
													v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
													if v539&int32(10) == int32(0) {
													} else {
														v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
														if v544 == int32(0) {
														} else {
															if v5 != 0 {
																v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																if v549&int32(1) == int32(0) {
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																v554 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
															}
														}
													}
												}
											} else {
												v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
												if v544 == int32(0) {
												} else {
													if v5 != 0 {
														v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
														v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
														if v549&int32(1) == int32(0) {
														} else {
															v554 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
														}
													} else {
														v554 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
													}
												}
											}
										} else {
											if v5 != 0 {
												v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
												v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
												if v549&int32(1) == int32(0) {
												} else {
													v554 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
												}
											} else {
												v554 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
											}
										}
									}
								} else {
									if v512 == int32(1197) {
										if v5 != 0 {
											v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
											v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
											if v549&int32(1) == int32(0) {
											} else {
												v554 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
											}
										} else {
											v554 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
										}
									} else {
										if v512 == int32(1598) {
											if v5 != 0 {
												v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
												v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
												if v549&int32(1) == int32(0) {
												} else {
													v554 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
												}
											} else {
												v554 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
											}
										} else {
											if v512 == int32(1705) {
												if v5 != 0 {
													v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
													v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
													if v549&int32(1) == int32(0) {
													} else {
														v554 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
													}
												} else {
													v554 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
												}
											} else {
												v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
												if v528 == int32(0) {
													v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
													v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
													v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
													v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
													if v531 == v532+base.I64_extend_i32_s(v533-v534) {
													} else {
														v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
														if v539&int32(10) == int32(0) {
														} else {
															v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
															if v544 == int32(0) {
															} else {
																if v5 != 0 {
																	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																	if v549&int32(1) == int32(0) {
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															}
														}
													}
												} else {
													v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
													if v544 == int32(0) {
													} else {
														if v5 != 0 {
															v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
															v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
															if v549&int32(1) == int32(0) {
															} else {
																v554 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
															}
														} else {
															v554 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
														}
													}
												}
											}
										}
									}
								}
							}
							if v469 != v33 {
								v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
								v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 36, 4)))
								m.T0[v559].(func(*base.Module, int32))(m, v469)
								mBase = m.M
								v561 = m.ExcPending
								if v561 != 0 {
									return int32(0)
								} else {
									v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
									v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 36, 4)))
									m.T0[v563].(func(*base.Module, int32))(m, v33)
									mBase = m.M
									v565 = m.ExcPending
									if v565 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = int32(0)
										v636 = int32(1)
										m.G0 = v31 + int32(80)
										return v636
									}
								}
							} else {
								v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
								v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 36, 4)))
								m.T0[v563].(func(*base.Module, int32))(m, v33)
								mBase = m.M
								v565 = m.ExcPending
								if v565 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = int32(0)
									v636 = int32(1)
									m.G0 = v31 + int32(80)
									return v636
								}
							}
						}
					} else {
						if v469 != v33 {
							v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 36, 4)))
							m.T0[v571].(func(*base.Module, int32))(m, v469)
							mBase = m.M
							v573 = m.ExcPending
							if v573 != 0 {
								return int32(0)
							} else {
								v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
								v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 36, 4)))
								m.T0[v575].(func(*base.Module, int32))(m, v33)
								mBase = m.M
								v577 = m.ExcPending
								if v577 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = l2
									v636 = int32(0)
									m.G0 = v31 + int32(80)
									return v636
								}
							}
						} else {
							v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
							v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 36, 4)))
							m.T0[v575].(func(*base.Module, int32))(m, v33)
							mBase = m.M
							v577 = m.ExcPending
							if v577 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = l2
								v636 = int32(0)
								m.G0 = v31 + int32(80)
								return v636
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4))) = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v64
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 1))) = uint8(v5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = l1
			v73 = m.G0
			v75 = v73 - int32(16)
			m.G0 = v75
			v78 = v75 + int32(6)
			v80 = v31 + int32(12)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
			v82 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 96, 4))))
			if base.Ui64(v82) <= base.Ui64(int64(250)) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v82)
				v110 = v75 + int32(7)
			} else {
				if base.Ui64(v82) <= base.Ui64(int64(65535)) {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1, 2))) = uint16(v82)
					v91 = int32(252)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v91)
					v110 = v75 + int32(9)
				} else {
					if base.Ui64(v82) <= base.Ui64(int64(16777215)) {
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1, 2))) = uint16(v82)
						v98 = int32(253)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v98)
						v101 = int64(base.Ui64(v82) >> (uint(int64(16)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3, 1))) = uint8(v101)
						v110 = v75 + int32(10)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1, 8))) = v82
						v106 = int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v106)
						v110 = v75 + int32(15)
					}
				}
			}
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 184, 4)))
			if base.Ui32(v112-int32(166)) <= base.Ui32(int32(5)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 184, 4))) = v112 - int32(143)
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
				v121 = v120
			} else {
				v121 = v111
			}
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 88, 4)))
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 44, 4)))
			v130 = m.T0[v129].(func(*base.Module, int32) int32)(m, v121)
			mBase = m.M
			v133 = m.ExcPending
			if v133 != 0 {
				return int32(0)
			} else {
				v136 = int32(base.Ui32(v123+int32(7))>>(uint(int32(3))%32)) << (uint(base.B2i32(v130 == int32(31))) % 32)
				v140 = v136 + (v110 - (v75 + int32(6)))
				v142 = v140 + int32(35)
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 164, 4)))
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 160, 4)))
				v148 = base.I64_extend_i32_s(v145 - v146)
				v149 = base.I64_extend_i32_u(v142) + v148
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
				v152 = v150 - int32(32)
				v153 = base.I64_extend_i32_u(v152)
				v154 = base.I64_div_u_s(v149, v153)
				v157 = v149 - v154*v153
				v160 = base.I32_wrap_i64(v154) + base.B2i32(v157 != int64(0))
				v162 = v160 * int32(112)
				v164 = F_my_malloc(m, v162, int32(16))
				mBase = m.M
				v165 = m.ExcPending
				if v165 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = v164
					if v164 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v162
						F_my_error(m, int32(1037), int32(0), v75)
						mBase = m.M
						v173 = m.ExcPending
						if v173 != 0 {
							return int32(0)
						} else {
							v432 = int32(0)
							m.G0 = v75 + int32(16)
							if v432 != 0 {
								v469 = v432
								v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
								v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 4, 4)))
								v496 = m.T0[v495].(func(*base.Module, int32, int32) int32)(m, v469, v31+int32(32))
								mBase = m.M
								v497 = m.ExcPending
								if v497 != 0 {
									return int32(0)
								} else {
									v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
									v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 20, 4)))
									v500 = m.T0[v499].(func(*base.Module, int32) int32)(m, v469)
									mBase = m.M
									v501 = m.ExcPending
									if v501 != 0 {
										return int32(0)
									} else {
										v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 4)))
										if v502 != 0 {
											v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 228, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 228, 4))) = v503 | v500
										} else {
										}
										if v496 != 0 {
											F__ZN9Event_log15set_write_errorEP3THDb(m, l0, l1, v5)
											mBase = m.M
											v507 = m.ExcPending
											if v507 != 0 {
												return int32(0)
											} else {
												v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
												v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 556, 4)))
												if v509 != int32(5) {
													v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
													if v528 == int32(0) {
														v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
														v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
														v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
														v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
														if v531 == v532+base.I64_extend_i32_s(v533-v534) {
														} else {
															v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
															if v539&int32(10) == int32(0) {
															} else {
																v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																if v544 == int32(0) {
																} else {
																	if v5 != 0 {
																		v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																		v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																		if v549&int32(1) == int32(0) {
																		} else {
																			v554 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																		}
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																}
															}
														}
													} else {
														v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
														if v544 == int32(0) {
														} else {
															if v5 != 0 {
																v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																if v549&int32(1) == int32(0) {
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																v554 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
															}
														}
													}
												} else {
													v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 8, 4)))
													if v512 <= int32(1196) {
														if base.Ui32(v512-int32(41)) < base.Ui32(int32(2)) {
															if v5 != 0 {
																v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																if v549&int32(1) == int32(0) {
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																v554 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
															}
														} else {
															if v512 != int32(1026) {
																v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
																if v528 == int32(0) {
																	v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
																	v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
																	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
																	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
																	if v531 == v532+base.I64_extend_i32_s(v533-v534) {
																	} else {
																		v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
																		if v539&int32(10) == int32(0) {
																		} else {
																			v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																			if v544 == int32(0) {
																			} else {
																				if v5 != 0 {
																					v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																					v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																					if v549&int32(1) == int32(0) {
																					} else {
																						v554 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																					}
																				} else {
																					v554 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																				}
																			}
																		}
																	}
																} else {
																	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																	if v544 == int32(0) {
																	} else {
																		if v5 != 0 {
																			v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																			v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																			if v549&int32(1) == int32(0) {
																			} else {
																				v554 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																			}
																		} else {
																			v554 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																		}
																	}
																}
															} else {
																if v5 != 0 {
																	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																	if v549&int32(1) == int32(0) {
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															}
														}
													} else {
														if v512 == int32(1197) {
															if v5 != 0 {
																v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																if v549&int32(1) == int32(0) {
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																v554 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
															}
														} else {
															if v512 == int32(1598) {
																if v5 != 0 {
																	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																	if v549&int32(1) == int32(0) {
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																if v512 == int32(1705) {
																	if v5 != 0 {
																		v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																		v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																		if v549&int32(1) == int32(0) {
																		} else {
																			v554 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																		}
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																} else {
																	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
																	if v528 == int32(0) {
																		v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
																		v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
																		v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
																		v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
																		if v531 == v532+base.I64_extend_i32_s(v533-v534) {
																		} else {
																			v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
																			if v539&int32(10) == int32(0) {
																			} else {
																				v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																				if v544 == int32(0) {
																				} else {
																					if v5 != 0 {
																						v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																						v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																						if v549&int32(1) == int32(0) {
																						} else {
																							v554 = int32(1)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																						}
																					} else {
																						v554 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																					}
																				}
																			}
																		}
																	} else {
																		v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																		if v544 == int32(0) {
																		} else {
																			if v5 != 0 {
																				v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																				v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																				if v549&int32(1) == int32(0) {
																				} else {
																					v554 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																				}
																			} else {
																				v554 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																			}
																		}
																	}
																}
															}
														}
													}
												}
												if v469 != v33 {
													v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
													v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 36, 4)))
													m.T0[v559].(func(*base.Module, int32))(m, v469)
													mBase = m.M
													v561 = m.ExcPending
													if v561 != 0 {
														return int32(0)
													} else {
														v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
														v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 36, 4)))
														m.T0[v563].(func(*base.Module, int32))(m, v33)
														mBase = m.M
														v565 = m.ExcPending
														if v565 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = int32(0)
															v636 = int32(1)
															m.G0 = v31 + int32(80)
															return v636
														}
													}
												} else {
													v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
													v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 36, 4)))
													m.T0[v563].(func(*base.Module, int32))(m, v33)
													mBase = m.M
													v565 = m.ExcPending
													if v565 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = int32(0)
														v636 = int32(1)
														m.G0 = v31 + int32(80)
														return v636
													}
												}
											}
										} else {
											if v469 != v33 {
												v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
												v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 36, 4)))
												m.T0[v571].(func(*base.Module, int32))(m, v469)
												mBase = m.M
												v573 = m.ExcPending
												if v573 != 0 {
													return int32(0)
												} else {
													v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
													v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 36, 4)))
													m.T0[v575].(func(*base.Module, int32))(m, v33)
													mBase = m.M
													v577 = m.ExcPending
													if v577 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = l2
														v636 = int32(0)
														m.G0 = v31 + int32(80)
														return v636
													}
												}
											} else {
												v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
												v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 36, 4)))
												m.T0[v575].(func(*base.Module, int32))(m, v33)
												mBase = m.M
												v577 = m.ExcPending
												if v577 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = l2
													v636 = int32(0)
													m.G0 = v31 + int32(80)
													return v636
												}
											}
										}
									}
								}
							} else {
								v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
								v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 36, 4)))
								m.T0[v458].(func(*base.Module, int32))(m, v33)
								mBase = m.M
								v460 = m.ExcPending
								if v460 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = int32(0)
									v636 = int32(1)
									m.G0 = v31 + int32(80)
									return v636
								}
							}
						}
					} else {
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
						v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))))
						v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 52, 4))) = v176
						v178 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 48, 4))) = v178
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 28, 4))) = v178
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4))) = v178
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(16749940)
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 2352, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 36, 4))) = v188
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 7416, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 20, 4))) = v190
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 7420, 4)))
						if v175 != 0 {
							v195 = int32(2)
						} else {
							v195 = int32(1)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 44, 4))) = v195
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 24, 4))) = v192
						v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 1904, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 108, 4))) = v174
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 104, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 96, 8))) = base.I64_extend_i32_u(v152 - v142)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 88, 8))) = int64(0)
						v208 = v140 + int32(27)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 80, 4))) = v208
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 72, 8))) = v148 + base.I64_extend_i32_u(v208)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 64, 4))) = v160
						v214 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 60, 4))) = v214
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 56, 1))) = uint8(v214)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(16750948)
						v224 = base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(22))%64))) & int32(32768)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 40, 2))) = uint16(v224)
						if base.Ui32(int32(2)) <= base.Ui32(v160) {
							v250 = v75 + v150 - v136 - v110 - int32(61)
							v251 = int64(1)
							v254 = int32(2)
							v255 = int32(0)
							for {
								v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
								v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))))
								v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
								v271 = v270 + v255
								v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(164))), 0, 4))) = v274
								v278 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(160))), 0, 4))) = v278
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(140))), 0, 4))) = v278
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(128))), 0, 4))) = v278
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(120))), 0, 8))) = int64(0)
								v293 = v271 + int32(112)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = int32(16749940)
								v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 2352, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(148))), 0, 4))) = v298
								v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 7416, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(132))), 0, 4))) = v302
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 7420, 4)))
								if v269 != 0 {
									v309 = int32(2)
								} else {
									v309 = int32(1)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(156))), 0, 4))) = v309
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(136))), 0, 4))) = v304
								v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 1904, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(220))), 0, 4))) = v268
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(216))), 0, 4))) = int32(0)
								v324 = base.I64_extend_i32_u(v250)
								if v251 == base.I64_extend_i32_u(v160-int32(1)) {
									v326 = v157
								} else {
									v326 = v153
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(208))), 0, 8))) = v324 + v326
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(200))), 0, 8))) = v324
								v334 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(192))), 0, 4))) = v334
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(184))), 0, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(176))), 0, 4))) = v160
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(172))), 0, 4))) = v254
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(168))), 0, 1))) = uint8(v334)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = int32(16750948)
								v358 = base.I32_wrap_i64(int64(base.Ui64(v314)>>(uint(int64(22))%64))) & int32(32768)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(152))), 0, 2))) = uint16(v358)
								v366 = v251 + int64(1)
								if base.Ui64(v366) < base.Ui64(base.I64_extend_i32_u(v160)) {
									v250 = v250 + v152
									v251 = v366
									v254 = v254 + int32(1)
									v255 = v255 + int32(112)
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470960, 0, 4)))
						v400 = F_my_malloc(m, int32(64), int32(24))
						mBase = m.M
						v401 = m.ExcPending
						if v401 != 0 {
							return int32(0)
						} else {
							v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
							v403 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 52, 4))) = v403
							v405 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 44, 8))) = v405
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 40, 2))) = uint16(v403)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 28, 4))) = v403
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 16, 4))) = v403
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4))) = int32(16749940)
							v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401232, 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 20, 8))) = v405
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 36, 4))) = v416
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 8, 8))) = v405
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 60, 4))) = v160
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 56, 4))) = v402
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4))) = int32(16753704)
							v432 = v400
							m.G0 = v75 + int32(16)
							if v432 != 0 {
								v469 = v432
								v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
								v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 4, 4)))
								v496 = m.T0[v495].(func(*base.Module, int32, int32) int32)(m, v469, v31+int32(32))
								mBase = m.M
								v497 = m.ExcPending
								if v497 != 0 {
									return int32(0)
								} else {
									v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
									v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 20, 4)))
									v500 = m.T0[v499].(func(*base.Module, int32) int32)(m, v469)
									mBase = m.M
									v501 = m.ExcPending
									if v501 != 0 {
										return int32(0)
									} else {
										v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 4)))
										if v502 != 0 {
											v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 228, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 228, 4))) = v503 | v500
										} else {
										}
										if v496 != 0 {
											F__ZN9Event_log15set_write_errorEP3THDb(m, l0, l1, v5)
											mBase = m.M
											v507 = m.ExcPending
											if v507 != 0 {
												return int32(0)
											} else {
												v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
												v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 556, 4)))
												if v509 != int32(5) {
													v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
													if v528 == int32(0) {
														v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
														v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
														v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
														v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
														if v531 == v532+base.I64_extend_i32_s(v533-v534) {
														} else {
															v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
															if v539&int32(10) == int32(0) {
															} else {
																v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																if v544 == int32(0) {
																} else {
																	if v5 != 0 {
																		v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																		v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																		if v549&int32(1) == int32(0) {
																		} else {
																			v554 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																		}
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																}
															}
														}
													} else {
														v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
														if v544 == int32(0) {
														} else {
															if v5 != 0 {
																v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																if v549&int32(1) == int32(0) {
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																v554 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
															}
														}
													}
												} else {
													v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 8, 4)))
													if v512 <= int32(1196) {
														if base.Ui32(v512-int32(41)) < base.Ui32(int32(2)) {
															if v5 != 0 {
																v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																if v549&int32(1) == int32(0) {
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																v554 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
															}
														} else {
															if v512 != int32(1026) {
																v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
																if v528 == int32(0) {
																	v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
																	v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
																	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
																	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
																	if v531 == v532+base.I64_extend_i32_s(v533-v534) {
																	} else {
																		v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
																		if v539&int32(10) == int32(0) {
																		} else {
																			v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																			if v544 == int32(0) {
																			} else {
																				if v5 != 0 {
																					v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																					v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																					if v549&int32(1) == int32(0) {
																					} else {
																						v554 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																					}
																				} else {
																					v554 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																				}
																			}
																		}
																	}
																} else {
																	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																	if v544 == int32(0) {
																	} else {
																		if v5 != 0 {
																			v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																			v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																			if v549&int32(1) == int32(0) {
																			} else {
																				v554 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																			}
																		} else {
																			v554 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																		}
																	}
																}
															} else {
																if v5 != 0 {
																	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																	if v549&int32(1) == int32(0) {
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															}
														}
													} else {
														if v512 == int32(1197) {
															if v5 != 0 {
																v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																if v549&int32(1) == int32(0) {
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																v554 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
															}
														} else {
															if v512 == int32(1598) {
																if v5 != 0 {
																	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																	if v549&int32(1) == int32(0) {
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																} else {
																	v554 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																}
															} else {
																if v512 == int32(1705) {
																	if v5 != 0 {
																		v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																		v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																		if v549&int32(1) == int32(0) {
																		} else {
																			v554 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																		}
																	} else {
																		v554 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																	}
																} else {
																	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
																	if v528 == int32(0) {
																		v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 256, 4))))
																		v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
																		v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
																		v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
																		if v531 == v532+base.I64_extend_i32_s(v533-v534) {
																		} else {
																			v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 228, 1))))
																			if v539&int32(10) == int32(0) {
																			} else {
																				v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																				if v544 == int32(0) {
																				} else {
																					if v5 != 0 {
																						v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																						v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																						if v549&int32(1) == int32(0) {
																						} else {
																							v554 = int32(1)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																						}
																					} else {
																						v554 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																					}
																				}
																			}
																		}
																	} else {
																		v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
																		if v544 == int32(0) {
																		} else {
																			if v5 != 0 {
																				v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																				v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 28, 1))))
																				if v549&int32(1) == int32(0) {
																				} else {
																					v554 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																				}
																			} else {
																				v554 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 237, 1))) = uint8(v554)
																			}
																		}
																	}
																}
															}
														}
													}
												}
												if v469 != v33 {
													v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
													v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 36, 4)))
													m.T0[v559].(func(*base.Module, int32))(m, v469)
													mBase = m.M
													v561 = m.ExcPending
													if v561 != 0 {
														return int32(0)
													} else {
														v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
														v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 36, 4)))
														m.T0[v563].(func(*base.Module, int32))(m, v33)
														mBase = m.M
														v565 = m.ExcPending
														if v565 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = int32(0)
															v636 = int32(1)
															m.G0 = v31 + int32(80)
															return v636
														}
													}
												} else {
													v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
													v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 36, 4)))
													m.T0[v563].(func(*base.Module, int32))(m, v33)
													mBase = m.M
													v565 = m.ExcPending
													if v565 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = int32(0)
														v636 = int32(1)
														m.G0 = v31 + int32(80)
														return v636
													}
												}
											}
										} else {
											if v469 != v33 {
												v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
												v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 36, 4)))
												m.T0[v571].(func(*base.Module, int32))(m, v469)
												mBase = m.M
												v573 = m.ExcPending
												if v573 != 0 {
													return int32(0)
												} else {
													v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
													v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 36, 4)))
													m.T0[v575].(func(*base.Module, int32))(m, v33)
													mBase = m.M
													v577 = m.ExcPending
													if v577 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = l2
														v636 = int32(0)
														m.G0 = v31 + int32(80)
														return v636
													}
												}
											} else {
												v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
												v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 36, 4)))
												m.T0[v575].(func(*base.Module, int32))(m, v33)
												mBase = m.M
												v577 = m.ExcPending
												if v577 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = l2
													v636 = int32(0)
													m.G0 = v31 + int32(80)
													return v636
												}
											}
										}
									}
								}
							} else {
								v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
								v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 36, 4)))
								m.T0[v458].(func(*base.Module, int32))(m, v33)
								mBase = m.M
								v460 = m.ExcPending
								if v460 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = int32(0)
									v636 = int32(1)
									m.G0 = v31 + int32(80)
									return v636
								}
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4))) = l2
		v636 = int32(0)
		m.G0 = v31 + int32(80)
		return v636
	}
}
func F__ZN9FT_SELECT4initEv(m *base.Module, l0 int32) int32 {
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
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 264, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN9MYSQL_LOG17generate_new_nameEPcmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126852, 0, 4)))
	v10 = F_fn_format(m, l1, l3, v7, int32(8951523), int32(4))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZN9SORT_INFO15free_addon_buffEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v2 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4)))
		F_my_free(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 8))) = int64(0)
			return
		}
	} else {
		return
	}
}
func F__ZN9SORT_INFOD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	v4 = m.G0
	F_close_cached_file(m, l0+int32(40))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			F_my_free(m, v10)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
				F_my_free(m, v15)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
					F_my_free(m, v18)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
						F_my_free(m, v21)
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__ZN15Filesort_buffer16free_sort_bufferEv(m, l0)
							mBase = m.M
							v25 = m.ExcPending
							if v25 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return l0
							}
						}
					}
				}
			}
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
			F_my_free(m, v15)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
				F_my_free(m, v18)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
					F_my_free(m, v21)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F__ZN15Filesort_buffer16free_sort_bufferEv(m, l0)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					}
				}
			}
		}
	}
}
func F__ZN9Statement21pop_current_trg_eventEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v3 = l0 + int32(152)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	if v5 == int32(0) {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = v5 - int32(1)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 4)))
	}
	return
}
func F__ZN9XID_STATE17set_rollback_onlyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4))) = int32(3)
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	return
}
func F__ZN9range_set16add_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v385 int64
	_ = v385
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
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
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v550 int32
	_ = v550
	var v555 int32
	_ = v555
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if base.B2i32(base.Ui32(v8) <= base.Ui32(l2))&base.B2i32(base.Ui32(l2) <= base.Ui32(v10)) == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l2 == v10+int32(1) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v555 = l1
	goto L3
L3:
	;
	return v555
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v27 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v25 = v8
	v26 = l2
	goto L4
L6:
	;
	goto L7
L7:
	;
	if l2 == v8-int32(1) {
		v25 = l2
		v26 = v10
		goto L4
	} else {
		goto L8
	}
L8:
	;
	return l0 + int32(4)
L9:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l1 == v55 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v32 = l1
	goto L13
L11:
	;
	goto L12
L12:
	;
	v43 = v27
	goto L16
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v32 != v38 {
		v32 = v37
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v50 = v37
	goto L9
L15:
	;
	goto L14
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v47 != 0 {
		v43 = v47
		goto L16
	} else {
		goto L18
	}
L17:
	;
	v50 = v43
	goto L9
L18:
	;
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
	goto L21
L20:
	;
	goto L21
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v58 - int32(1)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v69 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	if l1 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L23:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v114 == v107 {
		goto L34
	} else {
		goto L35
	}
L24:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4))) = v102
	v107 = v96
	v108 = v102
	v109 = v98
	v113 = int32(0)
	goto L23
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v70 == int32(0) {
		v96 = l1
		v98 = v69
		goto L24
	} else {
		goto L28
	}
L26:
	;
	v84 = l1
	goto L27
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	if v90 != 0 {
		v96 = v84
		v98 = v90
		goto L24
	} else {
		goto L32
	}
L28:
	;
	v76 = v70
	goto L29
L29:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v81 != 0 {
		v76 = v81
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v84 = v76
	goto L27
L31:
	;
	goto L30
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	v107 = v84
	v108 = v91
	v109 = int32(0)
	v113 = int32(1)
	goto L23
L33:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 1))))
	if l1 != v107 {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v109
	if v62 == v107 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4))) = v109
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = v62
	v125 = v123
	goto L33
L37:
	;
	v124 = v109
	v125 = int32(0)
	goto L33
L38:
	;
	goto L39
L39:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v124 = v62
	v125 = v120
	goto L33
L40:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = v128
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v130 == l1 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v144 = v124
	goto L42
L42:
	;
	if v144 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L43:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4))) = v107
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4))) = v137
	if v137 != 0 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v107
	goto L43
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v107
	goto L43
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4))) = v107
	goto L49
L48:
	;
	goto L49
L49:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 1))) = uint8(v140)
	if v124 == l1 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v143 = v107
	goto L52
L51:
	;
	v143 = v124
	goto L52
L52:
	;
	v144 = v143
	goto L42
L53:
	;
	goto L22
L54:
	;
	if v126&int32(1) == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	if v113 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v152 = v144
	v155 = v125
	goto L59
L57:
	;
	goto L58
L58:
	;
	v365 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 1))) = uint8(v365)
	goto L53
L59:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 1))))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v162 != v155 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 8, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if v355 == v360 {
		goto L153
	} else {
		goto L154
	}
L62:
	;
	if v160&int32(1) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	if v160&int32(1) == int32(0) {
		goto L110
	} else {
		goto L111
	}
L65:
	;
	v168 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 1))) = uint8(v168)
	v170 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 1))) = uint8(v170)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4))) = v174
	if v174 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v189 = v152
	v192 = v155
	goto L67
L67:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	if v194 != 0 {
		goto L82
	} else {
		goto L83
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 4))) = v172
	goto L70
L69:
	;
	goto L70
L70:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = v177
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v179 == v172 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4))) = v173
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	if v152 == v185 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v173
	goto L71
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))) = v173
	goto L71
L75:
	;
	v187 = v155
	goto L77
L76:
	;
	v187 = v152
	goto L77
L77:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
	v189 = v187
	v192 = v188
	goto L67
L78:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 4)))
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 1))) = uint8(v237)
	v239 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 12, 1))) = uint8(v239)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 1))) = uint8(v239)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))) = v246
	if v246 != 0 {
		goto L103
	} else {
		goto L104
	}
L79:
	;
	v217 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))) = uint8(v217)
	v219 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 1))) = uint8(v219)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = v222
	if v222 != 0 {
		goto L96
	} else {
		goto L97
	}
L80:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 1))))
	if v213 == int32(1) {
		goto L79
	} else {
		goto L95
	}
L81:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
	if v209 == int32(0) {
		goto L79
	} else {
		goto L94
	}
L82:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))))
	if v195 != int32(1) {
		goto L81
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
	if v198 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L84
L86:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 12, 1))))
	if v199 != int32(1) {
		v212 = v198
		goto L80
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v202 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 1))) = uint8(v202)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
	if v189 != v204 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L88
L90:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 12, 1))))
	if v206 != 0 {
		v352 = v189
		v355 = v204
		goto L61
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v207 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 12, 1))) = uint8(v207)
	goto L22
L93:
	;
	goto L92
L94:
	;
	v212 = v209
	goto L80
L95:
	;
	v235 = v192
	goto L78
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 4))) = v192
	goto L98
L97:
	;
	goto L98
L98:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 4))) = v225
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	if v227 == v192 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4))) = v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4))) = v221
	v235 = v221
	goto L78
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = v221
	goto L99
L101:
	;
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v221
	goto L99
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4))) = v244
	goto L105
L104:
	;
	goto L105
L105:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4))) = v249
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	if v251 == v244 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 4))) = v245
	goto L22
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v245
	goto L106
L108:
	;
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v245
	goto L106
L110:
	;
	v261 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 1))) = uint8(v261)
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 1))) = uint8(v263)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = v267
	if v267 != 0 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v282 = v152
	v285 = v155
	goto L112
L112:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	if v287 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 8, 4))) = v265
	goto L115
L114:
	;
	goto L115
L115:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4))) = v270
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	if v272 == v265 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4))) = v266
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	if v152 == v278 {
		goto L120
	} else {
		goto L121
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v266
	goto L116
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4))) = v266
	goto L116
L120:
	;
	v280 = v155
	goto L122
L121:
	;
	v280 = v152
	goto L122
L122:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v282 = v280
	v285 = v281
	goto L112
L123:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 8, 4)))
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 12, 1))) = uint8(v332)
	v334 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 12, 1))) = uint8(v334)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 1))) = uint8(v334)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 8, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4))) = v341
	if v341 != 0 {
		goto L146
	} else {
		goto L147
	}
L124:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	if v293 != 0 {
		goto L128
	} else {
		goto L129
	}
L125:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 1))))
	if v290 == int32(1) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v330 = v285
	goto L123
L127:
	;
	if v287 != 0 {
		goto L133
	} else {
		goto L134
	}
L128:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 1))))
	if v294 != int32(1) {
		goto L127
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v297 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 12, 1))) = uint8(v297)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 1))))
	if base.B2i32(v300 == int32(1))&base.B2i32(v282 != v299) != 0 {
		v352 = v282
		v355 = v299
		goto L61
	} else {
		goto L132
	}
L131:
	;
	goto L130
L132:
	;
	v305 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 1))) = uint8(v305)
	goto L22
L133:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 1))))
	if v307 != int32(1) {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v311 = v293
	goto L135
L135:
	;
	v312 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 1))) = uint8(v312)
	v314 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 12, 1))) = uint8(v314)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4))) = v317
	if v317 != 0 {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	v330 = v285
	goto L123
L137:
	;
	goto L138
L138:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	v311 = v310
	goto L135
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4))) = v285
	goto L141
L140:
	;
	goto L141
L141:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 8, 4))) = v320
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	if v322 == v285 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4))) = v316
	v330 = v316
	goto L123
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v316
	goto L142
L144:
	;
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 4, 4))) = v316
	goto L142
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 8, 4))) = v339
	goto L148
L147:
	;
	goto L148
L148:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 8, 4))) = v344
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	if v346 == v339 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4))) = v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4))) = v340
	goto L22
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4))) = v340
	goto L149
L151:
	;
	goto L152
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4))) = v340
	goto L149
L153:
	;
	v362 = int32(4)
	goto L155
L154:
	;
	v362 = int32(0)
	goto L155
L155:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v362)), 0, 4)))
	v152 = v352
	v155 = v364
	goto L59
L156:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v387 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L157:
	;
	F_dlfree(m, l1)
	mBase = m.M
	goto L156
L158:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v378 == int32(0) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v382 = F_malloc_usable_size(m, l1)
	mBase = m.M
	v385 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v382))
	goto L157
L160:
	;
	v415 = F__Znwm(m, int32(24))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L174
	} else {
		goto L175
	}
L161:
	;
	v391 = l0 + int32(4)
	v409 = v391
	v412 = v391
	goto L160
L162:
	;
	goto L163
L163:
	;
	v395 = v387
	goto L164
L164:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 16, 4)))
	if base.Ui32(v25) < base.Ui32(v399) {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	v409 = v395
	v412 = v395 + int32(4)
	goto L160
L166:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	if v401 != 0 {
		v395 = v401
		goto L164
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	if base.Ui32(v25) <= base.Ui32(v399) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	v409 = v395
	v412 = v395
	goto L160
L170:
	;
	return v395
L171:
	;
	goto L172
L172:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 4, 4)))
	if v404 != 0 {
		v395 = v404
		goto L164
	} else {
		goto L173
	}
L173:
	;
	goto L165
L174:
	;
	return int32(0)
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 8, 4))) = v409
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 16, 8))) = base.I64_extend_i32_u(v25) | base.I64_extend_i32_u(v26)<<(uint(int64(32))%64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = v415
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4)))
	if v430 != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v430
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	v433 = v432
	goto L178
L177:
	;
	v433 = v415
	goto L178
L178:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v438 = base.B2i32(v434 == v433)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 12, 1))) = uint8(v438)
	if v434 == v433 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v550 + int32(1)
	v555 = v415
	goto L3
L180:
	;
	goto L179
L181:
	;
	v441 = v433
	goto L182
L182:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 8, 4)))
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 12, 1))))
	if v446 != 0 {
		goto L180
	} else {
		goto L184
	}
L183:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	if v506 != v441 {
		goto L215
	} else {
		goto L216
	}
L184:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4)))
	if v448 == v445 {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L183
L186:
	;
	if v434 != v447 {
		v441 = v447
		goto L182
	} else {
		goto L213
	}
L187:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 4, 4)))
	if v450 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	goto L189
L189:
	;
	if v448 == int32(0) {
		goto L185
	} else {
		goto L211
	}
L190:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	if v460 == v441 {
		goto L194
	} else {
		goto L195
	}
L191:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 12, 1))))
	if v453 != 0 {
		goto L190
	} else {
		goto L192
	}
L192:
	;
	v454 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 12, 1))) = uint8(v454)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 12, 1))) = uint8(base.B2i32(v434 == v447))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 12, 1))) = uint8(v454)
	goto L186
L193:
	;
	v479 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 12, 1))) = uint8(v479)
	v481 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 12, 1))) = uint8(v481)
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = v484
	if v484 != 0 {
		goto L204
	} else {
		goto L205
	}
L194:
	;
	v477 = v445
	v478 = v447
	goto L193
L195:
	;
	goto L196
L196:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 4, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 4, 4))) = v463
	if v463 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 8, 4))) = v445
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4)))
	v467 = v466
	goto L199
L198:
	;
	v467 = v447
	goto L199
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 4))) = v467
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	if v469 == v445 {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4))) = v462
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 4)))
	v477 = v462
	v478 = v475
	goto L193
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4))) = v462
	goto L200
L202:
	;
	goto L203
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 4, 4))) = v462
	goto L200
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 8, 4))) = v478
	goto L206
L205:
	;
	goto L206
L206:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 8, 4))) = v487
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	if v489 == v478 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 4, 4))) = v478
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 8, 4))) = v483
	goto L179
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4))) = v483
	goto L207
L209:
	;
	goto L210
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 4, 4))) = v483
	goto L207
L211:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 12, 1))))
	if v497 != 0 {
		goto L185
	} else {
		goto L212
	}
L212:
	;
	v498 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 12, 1))) = uint8(v498)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 12, 1))) = uint8(base.B2i32(v434 == v447))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 12, 1))) = uint8(v498)
	goto L186
L213:
	;
	goto L180
L214:
	;
	v524 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 12, 1))) = uint8(v524)
	v526 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 12, 1))) = uint8(v526)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 4, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 4, 4))) = v529
	if v529 != 0 {
		goto L225
	} else {
		goto L226
	}
L215:
	;
	v522 = v445
	v523 = v447
	goto L214
L216:
	;
	goto L217
L217:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v508
	if v508 != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 8, 4))) = v445
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4)))
	v512 = v511
	goto L220
L219:
	;
	v512 = v447
	goto L220
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v512
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	if v514 == v445 {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4))) = v506
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4)))
	v522 = v506
	v523 = v520
	goto L214
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v506
	goto L221
L223:
	;
	goto L224
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 4, 4))) = v506
	goto L221
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 8, 4))) = v523
	goto L227
L226:
	;
	goto L227
L227:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 8, 4))) = v532
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4)))
	if v534 == v523 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4))) = v523
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 8, 4))) = v528
	goto L180
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4))) = v528
	goto L228
L230:
	;
	goto L231
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 4, 4))) = v528
	goto L228
}

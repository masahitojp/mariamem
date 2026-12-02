package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL25binlog_savepoint_rollbackP3THDPv(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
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
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int64
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
	var v163 int64
	_ = v163
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v186 int64
	_ = v186
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int64
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v248 int64
	_ = v248
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	v12 = m.G0
	v14 = v12 - int32(1264)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))))
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v14 + int32(1264)
	return v327
L2:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 1))))
	if v310 != int32(1) {
		v327 = v309
		goto L1
	} else {
		goto L109
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(16752132)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 72, 4)))
	if v280 != 0 {
		goto L94
	} else {
		goto L95
	}
L4:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v135<<(uint(int32(5))%32))), 7552, 4)))
	goto L56
L5:
	;
	v24 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 232, 4))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 224, 8))) = int64(4398046512128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 2))) = uint16(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4))) = v14 + int32(240)
	goto L9
L6:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
	if v18 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v19&int32(128) == int32(0) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v39 = F__ZN13Binary_string4copyEPKcm(m, v14+int32(220), int32(8925748), int32(12))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v112 = int32(m.ExcTag)
	v113 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 1))))
	if v116 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L12:
	;
	if v39 != 0 {
		v309 = int32(1)
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2404, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(2408))), 0, 4)))
	v49 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v14+int32(216), v45, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	if v49 != 0 {
		v309 = int32(1)
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v52 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 224, 4)))
	v95 = int32(1)
	v98 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v14, l0, v93, v94, v95, int32(0), v95, v92)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L11
	} else {
		goto L41
	}
L17:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v73 != 0 {
		goto L28
	} else {
		goto L29
	}
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v53&int32(-2) != int32(2) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v58 = int32(0)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 556, 4)))
	if v60 != int32(5) {
		v92 = v58
		goto L16
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	if v63 == int32(0) {
		v92 = v58
		goto L16
	} else {
		goto L23
	}
L23:
	;
	__sv1, __sv1__h = base.Simd_p_fx133(m, v63, 0x5250000041d, 0x787000004a0)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v71 = int32(0)
	goto L26
L25:
	;
	v71 = v63
	goto L26
L26:
	;
	v92 = v71
	goto L16
L27:
	;
	v92 = v90
	goto L16
L28:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v90 = v74
	goto L27
L29:
	;
	goto L30
L30:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v76 - int32(4) {
	case 0, 1:
		goto L37
	default:
		goto L32
	case 4, 5:
		goto L36
	case 6:
		goto L34
	case 8, 9, 10, 11:
		v88 = int32(1927)
		goto L31
	case 12, 13:
		goto L35
	case 14, 15:
		goto L33
	}
L31:
	;
	v90 = v88
	goto L27
L32:
	;
	v88 = int32(0)
	goto L31
L33:
	;
	v90 = int32(1159)
	goto L27
L34:
	;
	v90 = int32(4052)
	goto L27
L35:
	;
	v90 = int32(1053)
	goto L27
L36:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v82 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v90 = int32(1317)
	goto L27
L38:
	;
	v83 = int32(4192)
	goto L40
L39:
	;
	v83 = int32(1969)
	goto L40
L40:
	;
	v90 = v83
	goto L27
L41:
	;
	goto L42
L42:
	;
	v100 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v98)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v102 = int32(m.ExcTag)
	v103 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v106 = F__ZN15Query_log_eventD2Ev(m, v98)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L46
	}
L45:
	;
	goto L3
L46:
	;
	{
		m.ExcTag = uint32(v102)
		m.ExcVals[0] = uint64(v103)
		m.ExcPending = 1
	}
	goto L11
L47:
	;
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 1))) = uint8(v119)
	goto L50
L48:
	;
	goto L49
L49:
	;
	{
		m.ExcTag = uint32(v112)
		m.ExcVals[0] = uint64(v113)
		m.ExcPending = 1
	}
	goto L54
L50:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4)))
	F_my_free(m, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L49
L52:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	return int32(0)
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	v141 = v139 + int32(272)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v143 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v271 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 408, 4))) = int32(0)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 496, 4)))
	if v148 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 408, 4))) = int32(0)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 496, 4)))
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 272, 8)))
	if base.Ui64(v170) <= base.Ui64(v133) {
		goto L67
	} else {
		goto L68
	}
L61:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 36, 4)))
	m.T0[v150].(func(*base.Module, int32))(m, v148)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L54
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v155 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 528, 4))))
	v159 = F_reinit_io_cache(m, v141, int32(2), v133+v155, int32(0))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L54
	} else {
		goto L65
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 496, 4))) = int32(0)
	goto L63
L65:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 280, 8))) = v161
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 488, 8)))
	if base.Ui64(v163) <= base.Ui64(v133) {
		goto L57
	} else {
		goto L66
	}
L66:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 488, 8))) = int64(-1)
	goto L57
L67:
	;
	if v169 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	if v169 != 0 {
		goto L82
	} else {
		goto L83
	}
L70:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 36, 4)))
	m.T0[v173].(func(*base.Module, int32))(m, v169)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L54
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 528, 4))))
	v182 = F_reinit_io_cache(m, v141, int32(2), v133+v178, int32(0))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L54
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 496, 4))) = int32(0)
	goto L72
L74:
	;
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 280, 8))) = v184
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 488, 8)))
	if base.Ui64(v133) < base.Ui64(v186) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 488, 8))) = int64(-1)
	goto L77
L76:
	;
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 372, 4))) = int32(9368)
	v197 = v139 + int32(1204)
	goto L78
L78:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	if v205 == int32(0) {
		goto L57
	} else {
		goto L80
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1208, 4))) = v205
	goto L57
L80:
	;
	if l1 != v205 {
		v197 = v205
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 36, 4)))
	m.T0[v213].(func(*base.Module, int32))(m, v169)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L54
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v218 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 528, 4))))
	v222 = F_reinit_io_cache(m, v141, int32(2), v170+v218, int32(0))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L54
	} else {
		goto L86
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 496, 4))) = int32(0)
	goto L84
L86:
	;
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 280, 8))) = v224
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 488, 8)))
	if base.Ui64(v170) < base.Ui64(v226) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 488, 8))) = int64(-1)
	goto L89
L88:
	;
	goto L89
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 272, 8))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 372, 4))) = int32(9368)
	v233 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1204, 4))) = v233
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 312, 4))) = v235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 300, 4))) = v235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1208, 4))) = v139 + int32(1204)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 412, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 316, 4))) = v235 + v241 - base.I32_wrap_i64(v133)&int32(4095)
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 464, 8))) = v248
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 196, 4)))
	m.T0[v257].(func(*base.Module, int32, int32, int32, int32))(m, l0, v139+int32(448), v233, l1+int32(4))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L54
	} else {
		goto L90
	}
L90:
	;
	goto L57
L91:
	;
	v327 = int32(0)
	goto L1
L92:
	;
	goto L93
L93:
	;
	v275 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9624, 1))) = uint8(v275)
	v327 = v275
	goto L1
L94:
	;
	goto L97
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(16749940)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
	if v291 == int32(0) {
		v309 = v100
		goto L2
	} else {
		goto L102
	}
L97:
	;
	F_my_free(m, v280)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L54
	} else {
		goto L101
	}
L100:
	;
	goto L98
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 42, 1))))
	if v294&int32(1) == int32(0) {
		v309 = v100
		goto L2
	} else {
		goto L103
	}
L103:
	;
	goto L104
L104:
	;
	F_my_free(m, v291)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v309 = v100
	goto L2
L106:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L54
	} else {
		goto L108
	}
L107:
	;
	goto L105
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	v313 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 1))) = uint8(v313)
	goto L110
L110:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4)))
	F_my_free(m, v315)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v327 = v309
	goto L1
L112:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L54
	} else {
		goto L114
	}
L113:
	;
	goto L111
L114:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL25fts_parallel_tokenizationPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v79, v79__h uint64
	_, _ = v79, v79__h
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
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
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v186 int32
	_ = v186
	var v189 int64
	_ = v189
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v242 int64
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int64
	_ = v262
	var v266 int64
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v276 int64
	_ = v276
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v290 int64
	_ = v290
	var v293 int64
	_ = v293
	var v295 int64
	_ = v295
	var v297 int64
	_ = v297
	var v299 int64
	_ = v299
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v355 int32
	_ = v355
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v387 int32
	_ = v387
	var v389 int64
	_ = v389
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v488 int64
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v552 int64
	_ = v552
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589, v589__h uint64
	_, _ = v589, v589__h
	var v594, v594__h uint64
	_, _ = v594, v594__h
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v689 int32
	_ = v689
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v850 int32
	_ = v850
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v920 int32
	_ = v920
	var v926 int32
	_ = v926
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v948 int32
	_ = v948
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1043 int32
	_ = v1043
	var v1047 int32
	_ = v1047
	var v1050 int64
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1101 int32
	_ = v1101
	var v1106 int32
	_ = v1106
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1159 int32
	_ = v1159
	var v1160 int64
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1178 int64
	_ = v1178
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1196 int64
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1214 int64
	_ = v1214
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1232 int64
	_ = v1232
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1249 int32
	_ = v1249
	var v1250 int64
	_ = v1250
	var v1254 int32
	_ = v1254
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1266 int32
	_ = v1266
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1278 int32
	_ = v1278
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1409 int32
	_ = v1409
	var v1412 int32
	_ = v1412
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1423 int64
	_ = v1423
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1430 int32
	_ = v1430
	var v1431 int32
	_ = v1431
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1445 int32
	_ = v1445
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1456 int32
	_ = v1456
	var v1457 int32
	_ = v1457
	var v1458 int64
	_ = v1458
	var v1462 int32
	_ = v1462
	var v1469 int32
	_ = v1469
	var v1471 int32
	_ = v1471
	var v1478 int32
	_ = v1478
	var v1498 int64
	_ = v1498
	var v1508 int32
	_ = v1508
	var v1510 int32
	_ = v1510
	var v1512 int32
	_ = v1512
	var v1516 int32
	_ = v1516
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1552 int32
	_ = v1552
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1561 int32
	_ = v1561
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1579 int32
	_ = v1579
	var v1581 int32
	_ = v1581
	var v1588 int32
	_ = v1588
	var v1608 int64
	_ = v1608
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1627 int32
	_ = v1627
	var v1633 int32
	_ = v1633
	var v1634 int32
	_ = v1634
	var v1639 int32
	_ = v1639
	var v1640 int32
	_ = v1640
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1662 int32
	_ = v1662
	var v1664 int32
	_ = v1664
	var v1665 int64
	_ = v1665
	var v1669 int32
	_ = v1669
	var v1680 int32
	_ = v1680
	var v1684 int32
	_ = v1684
	var v1687 int64
	_ = v1687
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1696 int32
	_ = v1696
	var v1698 int32
	_ = v1698
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1709 int32
	_ = v1709
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1715 int32
	_ = v1715
	var v1720 int32
	_ = v1720
	var v1721 int32
	_ = v1721
	var v1722 int64
	_ = v1722
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1735 int32
	_ = v1735
	var v1740 int32
	_ = v1740
	var v1742 int32
	_ = v1742
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1749 int32
	_ = v1749
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1753 int32
	_ = v1753
	var v1754 int32
	_ = v1754
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1768 int32
	_ = v1768
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1776 int32
	_ = v1776
	var v1777 int32
	_ = v1777
	var v1780 int32
	_ = v1780
	var v1781 int32
	_ = v1781
	var v1782 int32
	_ = v1782
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1795 int32
	_ = v1795
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1799 int32
	_ = v1799
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1811 int32
	_ = v1811
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1818 int32
	_ = v1818
	var v1824 int32
	_ = v1824
	var v1825 int32
	_ = v1825
	var v1826 int32
	_ = v1826
	var v1827 int32
	_ = v1827
	var v1828 int32
	_ = v1828
	var v1830 int32
	_ = v1830
	var v1831 int32
	_ = v1831
	var v1832 int32
	_ = v1832
	var v1838 int32
	_ = v1838
	var v1839 int32
	_ = v1839
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1846 int32
	_ = v1846
	var v1847 int32
	_ = v1847
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1855 int32
	_ = v1855
	var v1856 int32
	_ = v1856
	var v1857 int32
	_ = v1857
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1861 int32
	_ = v1861
	var v1862 int32
	_ = v1862
	var v1863 int32
	_ = v1863
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1873 int32
	_ = v1873
	var v1874 int32
	_ = v1874
	var v1875 int32
	_ = v1875
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1894 int32
	_ = v1894
	var v1900 int32
	_ = v1900
	var v1901 int32
	_ = v1901
	var v1904 int32
	_ = v1904
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1917 int32
	_ = v1917
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1920 int32
	_ = v1920
	var v1921 int32
	_ = v1921
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1931 int32
	_ = v1931
	var v1932 int32
	_ = v1932
	var v1933 int32
	_ = v1933
	var v1934 int32
	_ = v1934
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1942 int32
	_ = v1942
	var v1943 int32
	_ = v1943
	var v1944 int32
	_ = v1944
	var v1945 int32
	_ = v1945
	var v1946 int32
	_ = v1946
	var v1950 float64
	_ = v1950
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1958 int32
	_ = v1958
	var v1962 int32
	_ = v1962
	var v1963 int32
	_ = v1963
	var v1964 int32
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1970 int32
	_ = v1970
	var v1971 int32
	_ = v1971
	var v1972 int32
	_ = v1972
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v1975 int32
	_ = v1975
	var v1979 int32
	_ = v1979
	var v1981 float64
	_ = v1981
	var v1983 int32
	_ = v1983
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1987 int32
	_ = v1987
	var v1990 int32
	_ = v1990
	var v1991 int32
	_ = v1991
	var v1992 int32
	_ = v1992
	var v1993 int32
	_ = v1993
	var v1998 int32
	_ = v1998
	var v1999 int32
	_ = v1999
	var v2000 int32
	_ = v2000
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2007 int32
	_ = v2007
	var v2009 float64
	_ = v2009
	var v2011 int32
	_ = v2011
	var v2012 int32
	_ = v2012
	var v2013 int32
	_ = v2013
	var v2015 int32
	_ = v2015
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2020 int32
	_ = v2020
	var v2021 int32
	_ = v2021
	var v2026 int32
	_ = v2026
	var v2027 int32
	_ = v2027
	var v2028 int32
	_ = v2028
	var v2029 int32
	_ = v2029
	var v2030 int32
	_ = v2030
	var v2031 int32
	_ = v2031
	var v2035 int32
	_ = v2035
	var v2037 float64
	_ = v2037
	var v2039 int32
	_ = v2039
	var v2040 int32
	_ = v2040
	var v2041 int32
	_ = v2041
	var v2043 int32
	_ = v2043
	var v2046 int32
	_ = v2046
	var v2047 int32
	_ = v2047
	var v2048 int32
	_ = v2048
	var v2049 int32
	_ = v2049
	var v2054 int32
	_ = v2054
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2059 int32
	_ = v2059
	var v2061 int32
	_ = v2061
	var v2063 float64
	_ = v2063
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2067 int32
	_ = v2067
	var v2069 int32
	_ = v2069
	var v2072 int32
	_ = v2072
	var v2073 int32
	_ = v2073
	var v2076 int32
	_ = v2076
	var v2077 int32
	_ = v2077
	var v2082 int32
	_ = v2082
	var v2083 int32
	_ = v2083
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2089 int32
	_ = v2089
	var v2091 float64
	_ = v2091
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2095 int32
	_ = v2095
	var v2096 int32
	_ = v2096
	var v2098 int32
	_ = v2098
	var v2100 int32
	_ = v2100
	var v2109 int32
	_ = v2109
	var v2113 int32
	_ = v2113
	var v2143 int32
	_ = v2143
	var v2145 int32
	_ = v2145
	var v2182 int32
	_ = v2182
	var v2184 int32
	_ = v2184
	var v2223 int32
	_ = v2223
	var v2233 int32
	_ = v2233
	var v2263 int32
	_ = v2263
	var v2267 int32
	_ = v2267
	var v2271 int32
	_ = v2271
	var v2274 int64
	_ = v2274
	var v2276 int32
	_ = v2276
	var v2277 int32
	_ = v2277
	var v2278 int32
	_ = v2278
	var v2281 int32
	_ = v2281
	var v2282 int32
	_ = v2282
	var v2283 int32
	_ = v2283
	var v2285 int32
	_ = v2285
	var v2287 int32
	_ = v2287
	var v2289 int32
	_ = v2289
	var v2291 int32
	_ = v2291
	var v2292 int32
	_ = v2292
	var v2296 int32
	_ = v2296
	var v2300 int32
	_ = v2300
	var v2301 int32
	_ = v2301
	var v2302 int32
	_ = v2302
	var v2307 int32
	_ = v2307
	var v2308 int32
	_ = v2308
	var v2311 int32
	_ = v2311
	var v2313 int32
	_ = v2313
	var v2315 int32
	_ = v2315
	var v2319 int32
	_ = v2319
	var v2320 int32
	_ = v2320
	var v2322 int32
	_ = v2322
	var v2325 int32
	_ = v2325
	var v2329 int32
	_ = v2329
	var v2339 int32
	_ = v2339
	var v2347 int32
	_ = v2347
	v2 = int32(0)
	v39 = m.G0
	v41 = v39 - int32(704)
	m.G0 = v41
	v43 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 208, 8))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 200, 8))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 192, 8))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 156, 4))) = v2
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v53 = int32(4)
	base.MemoryFill(m, v41+v53, v2, int32(112))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4))) = v53
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1464, 4)))
	v62 = F__Z17thd_innodb_tmpdirP3THD(m, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v64 = int32(0)
	v67 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v64, int32(512), v64)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v67 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v67
	goto L6
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 152, 4))) = int32(0)
	v79, v79__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v41, int32(136), v79, v79__h)
	base.Simd_p_v128_store(m, v41, int32(120), v79, v79__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 8))) = int64(0)
	base.Simd_p_v128_store(m, v41, int32(168), v79, v79__h)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v93 = F__Z21fts_index_get_charsetP12dict_index_t(m, v92)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4))) = v93
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	v99 = l0 + int32(140)
	v100 = F___pthread_mutex_lock(m, v99)
	mBase = m.M
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v101 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v2143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	if v2143 != 0 {
		goto L404
	} else {
		goto L405
	}
L9:
	;
	v2109 = int32(0)
	v2113 = v1588
	goto L8
L10:
	;
	v1745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	if v1745 != 0 {
		goto L286
	} else {
		goto L287
	}
L11:
	;
	F__ZN2ib5errorD2Ev(m, v1633)
	mBase = m.M
	v1742 = m.ExcPending
	if v1742 != 0 {
		goto L1
	} else {
		goto L285
	}
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v1740 = m.ExcPending
	if v1740 != 0 {
		goto L1
	} else {
		goto L284
	}
L13:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v102 == int32(0) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v138 = l0 + int32(28)
	v139 = int32(4)
	v140 = l0 + v139
	v142 = v41 + int32(16)
	v144 = l0 + int32(76)
	v146 = l0 + int32(52)
	v147 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 340, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4))) = v150
	v152 = int32(108)
	v153 = l0 + v152
	v155 = v41 + v152
	v162 = int32(1)
	v169 = v101
	v186 = v2
	v189 = int64(0)
	goto L24
L16:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v108 = v101 + v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	if v109 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v115 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v107)), 0, 4))) = v111
	v115 = v111
	goto L17
L19:
	;
	goto L20
L20:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v113
	v115 = v113
	goto L17
L21:
	;
	v117 = v115 + v107
	goto L23
L22:
	;
	v117 = l0 + int32(108)
	goto L23
L23:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v118
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = int64(0)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v122 - int32(1)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v126 - v128 - int32(24)
	goto L15
L24:
	;
	if v169 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v1735 = m.ExcPending
	if v1735 != 0 {
		goto L1
	} else {
		goto L283
	}
L26:
	;
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	switch v1618 - int32(1) {
	case 0:
		goto L245
	case 1:
		goto L9
	default:
		goto L244
	}
L27:
	;
	v1508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v1510 = v1508 << (uint(int32(2)) % 32)
	v1512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v1510)), 0, 4)))
	if v1512 == int32(0) {
		v1581 = v1471
		v1588 = v1478
		v1608 = v1498
		goto L26
	} else {
		goto L233
	}
L28:
	;
	v1471 = v162
	v1478 = int32(0)
	v1498 = v189
	goto L27
L29:
	;
	goto L30
L30:
	;
	v205 = base.B2i32(v162 == int32(0))
	v212 = v169
	goto L32
L31:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v1469 = m.ExcPending
	if v1469 != 0 {
		goto L1
	} else {
		goto L232
	}
L32:
	;
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 8)))
	if v205&int32(1) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v1462 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	v1581 = int32(1)
	v1588 = int32(0)
	v1608 = v242
	goto L26
L34:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 8, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 4, 1))))
	if v250&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v266 = v242
	goto L36
L36:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 68, 4)))
	v269 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 308, 1))) = uint8(v269)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 648, 4))) = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v269
	v276 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 272, 8))) = v276
	v278, v278__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v41, int32(280), v278, v278__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 240, 8))) = v276
	base.Simd_p_v128_store(m, v41, int32(248), v278, v278__h)
	v286 = int64(56)
	v288 = int64(65280)
	v290 = int64(40)
	v293 = int64(16711680)
	v295 = int64(24)
	v297 = int64(4278190080)
	v299 = int64(8)
	v321 = base.I32_wrap_i64(v266)
	v327 = int32(8)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 44, 4)))
	v355 = v269
	goto L46
L37:
	;
	v257 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 136, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 120, 4))) = v256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v257
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 8)))
	v266 = v262
	goto L36
L38:
	;
	v253 = F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m, v41+int32(120)|v139, v249, v97, v248, v67)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L1
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 124, 4))) = v248
	v256 = v249
	goto L37
L41:
	;
	v256 = v253
	goto L37
L42:
	;
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 8, 4)))
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 272, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 8, 4))) = v1150 + v1151
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 12, 4)))
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 12, 4))) = v1155 + v1156
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v1160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 8, 8))) = v1160 + base.I64_extend_i32_u(v1156)
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v1156 + v1164
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 8, 4)))
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 8, 4))) = v1168 + v1169
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 12, 4)))
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 12, 4))) = v1173 + v1174
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v1178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 8, 8))) = v1178 + base.I64_extend_i32_u(v1174)
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4))) = v1174 + v1182
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 8, 4)))
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 8, 4))) = v1186 + v1187
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v1191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 12, 4)))
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 12, 4))) = v1191 + v1192
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v1196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 8, 8))) = v1196 + base.I64_extend_i32_u(v1192)
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v1192 + v1200
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 8, 4)))
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 8, 4))) = v1204 + v1205
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 12, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 12, 4))) = v1209 + v1210
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 8, 8))) = v1214 + base.I64_extend_i32_u(v1210)
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4))) = v1210 + v1218
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 8, 4)))
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 8, 4))) = v1222 + v1223
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 12, 4)))
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 12, 4))) = v1227 + v1228
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v1232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 8, 8))) = v1232 + base.I64_extend_i32_u(v1228)
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = v1228 + v1236
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1239)), 8, 4)))
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 292, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1239)), 8, 4))) = v1240 + v1241
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 12, 4)))
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 12, 4))) = v1245 + v1246
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 8, 8))) = v1250 + base.I64_extend_i32_u(v1246)
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4))) = v1246 + v1254
	if v1148 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L43:
	;
	v1148 = int32(1)
	goto L42
L44:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L1
	} else {
		goto L196
	}
L45:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8720444), int32(8701965), int32(548))
	mBase = m.M
	v1101 = m.ExcPending
	if v1101 != 0 {
		goto L1
	} else {
		goto L195
	}
L46:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v334 != 0 {
		goto L61
	} else {
		goto L62
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = int32(-1)
	goto L45
L48:
	;
	goto L47
L49:
	;
	v726 = int32(2)
	v727 = v689 << (uint(v726) % 32)
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v727)), 0, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 20, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 12, 4)))
	v737 = v41 + int32(240) + v727
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 8, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743+int32(24))), 0, 4)))
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743+int32(36))), 0, 4)))
	v751 = v749 - int32(-64)
	if base.Ui32(v746) < base.Ui32(v751) {
		goto L137
	} else {
		goto L138
	}
L50:
	;
	v625 = F__Z17innobase_strnxfrmPK15charset_info_stPKhm(m, v558, v41+int32(308), v557)
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L1
	} else {
		goto L126
	}
L51:
	;
	v586 = v41 + int32(664)
	v588 = int32(0)
	base.Simd_p_fx328(m, v586)
	goto L120
L52:
	;
	switch v559 - int32(95) {
	case 0, 2:
		goto L51
	default:
		goto L50
	}
L53:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L1
	} else {
		goto L119
	}
L54:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L1
	} else {
		goto L118
	}
L55:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822920), int32(8701965), int32(508))
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L1
	} else {
		goto L117
	}
L56:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 652, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 656, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 104, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 36, 4)))
	v502 = m.T0[v501].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v494, v495, v496, v41+int32(308), int32(336))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L1
	} else {
		goto L95
	}
L57:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 656, 4))) = v441
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 660, 4))) = v444
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 652, 4))) = v447
	v452 = F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st(m, v41+int32(652), int32(0))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L1
	} else {
		goto L81
	}
L58:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 120, 4)))
	v427 = F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m, v421, v422+v373, v379+v422, v41+int32(652))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L1
	} else {
		goto L77
	}
L59:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 108, 4)))
	if v418 != 0 {
		goto L57
	} else {
		goto L76
	}
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 8))) = int64(17179869184)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 696, 4))) = int32(0)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 680, 4))) = v387
	v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 684, 8))) = v389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 668, 4))) = int32(12413)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 664, 4))) = int32(12407)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 676, 4))) = v41 + int32(4)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 8, 4)))
	if v398 != 0 {
		goto L67
	} else {
		goto L68
	}
L61:
	;
	if v373 == int32(0) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 124, 4)))
	if base.Ui32(v373) < base.Ui32(v379) {
		goto L58
	} else {
		goto L66
	}
L64:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
	if v376 == int32(0) {
		goto L43
	} else {
		goto L65
	}
L65:
	;
	goto L59
L66:
	;
	goto L43
L67:
	;
	v401 = m.T0[v398].(func(*base.Module, int32) int32)(m, v41+int32(664))
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L1
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4, 4)))
	v406 = m.T0[v405].(func(*base.Module, int32) int32)(m, v41+int32(664))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L1
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 12, 4)))
	if v408 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v411 = m.T0[v408].(func(*base.Module, int32) int32)(m, v41+int32(664))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L1
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v413 + int32(1)
	goto L59
L75:
	;
	goto L74
L76:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v419
	goto L43
L77:
	;
	if v427 == int32(0) {
		goto L55
	} else {
		goto L78
	}
L78:
	;
	v431 = int32(0)
	v435 = F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st(m, v41+int32(652), v431)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L1
	} else {
		goto L79
	}
L79:
	;
	if v435 != 0 {
		v491 = v431
		v493 = v427
		goto L56
	} else {
		goto L80
	}
L80:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v437 + v427
	v355 = v427
	goto L46
L81:
	;
	if v452 != 0 {
		v491 = v418
		v493 = v355
		goto L56
	} else {
		goto L82
	}
L82:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
	if v454 == int32(0) {
		goto L54
	} else {
		goto L83
	}
L83:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v458 = v418 + v457
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 4, 4)))
	if v459 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v465 != 0 {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459+v457)), 0, 4))) = v461
	v465 = v461
	goto L84
L86:
	;
	goto L87
L87:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 4))) = v463
	v465 = v463
	goto L84
L88:
	;
	v469 = v465 + v457 + int32(4)
	goto L90
L89:
	;
	v469 = v155
	goto L90
L90:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4))) = v470
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 8))) = int64(0)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4))) = v474 - int32(1)
	if v418 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	goto L46
L92:
	;
	F_dlfree(m, v418)
	mBase = m.M
	goto L91
L93:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v481 == int32(0) {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v485 = F_malloc_usable_size(m, v418)
	mBase = m.M
	v488 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v485))
	goto L92
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 648, 4))) = v502
	v508 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502+(v41+int32(308)))), 0, 1))) = uint8(v508)
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4)))
	v514 = F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st(m, v41+int32(652), v513)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L1
	} else {
		goto L96
	}
L96:
	;
	if v514 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	if v334 != 0 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	goto L99
L99:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 648, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	if base.Ui32(int32(28)) < base.Ui32(v559) {
		goto L52
	} else {
		goto L115
	}
L100:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
	if v518 == int32(0) {
		goto L53
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v554 + v493
	v355 = v493
	goto L46
L103:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v522 = v491 + v521
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 4)))
	if v523 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	if v529 != 0 {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+v521)), 0, 4))) = v525
	v529 = v525
	goto L104
L106:
	;
	goto L107
L107:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 4))) = v527
	v529 = v527
	goto L104
L108:
	;
	v533 = v529 + v521 + int32(4)
	goto L110
L109:
	;
	v533 = v155
	goto L110
L110:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 4))) = v534
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 8))) = int64(0)
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4))) = v538 - int32(1)
	if v491 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v355 = v493
	goto L46
L112:
	;
	F_dlfree(m, v491)
	mBase = m.M
	goto L111
L113:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v545 == int32(0) {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v549 = F_malloc_usable_size(m, v491)
	mBase = m.M
	v552 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v549))
	goto L112
L115:
	;
	if int32(1)<<(uint(v559)%32)&int32(285749250) == int32(0) {
		goto L52
	} else {
		goto L116
	}
L116:
	;
	goto L51
L117:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L118:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L120:
	;
	if v557 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v599 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v599
	v689 = v599
	goto L49
L122:
	;
	goto L123
L123:
	;
	v605 = v41 + int32(308)
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 104, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 88, 4)))
	v613 = m.T0[v612].(func(*base.Module, int32, int32, int32) int32)(m, v558, v605, v605+v557)
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L1
	} else {
		goto L124
	}
L124:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 108, 4)))
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 36, 4)))
	m.T0[v616].(func(*base.Module, int32, int32, int32, int32))(m, v41+int32(664), v558, v605, v613)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L1
	} else {
		goto L125
	}
L125:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 664, 4)))
	v621 = base.I32_rem_u_s(v619, int32(6))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v621
	v689 = v621
	goto L49
L126:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857488, 0, 4)))
	if v628 == int32(0) {
		goto L48
	} else {
		goto L127
	}
L127:
	;
	v638 = v628
	v639 = int32(16857496)
	v640 = int32(0)
	goto L128
L128:
	;
	if v638 == v625 {
		v681 = v640
		goto L130
	} else {
		goto L131
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v681
	if base.Ui32(int32(6)) <= base.Ui32(v681) {
		goto L45
	} else {
		goto L136
	}
L130:
	;
	goto L129
L131:
	;
	if base.Ui32(v625) < base.Ui32(v638) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v681 = v640 - base.B2i32(v640 != int32(0))
	goto L130
L133:
	;
	goto L134
L134:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	if v678 != 0 {
		v638 = v678
		v639 = v639 + int32(8)
		v640 = v640 + int32(1)
		goto L128
	} else {
		goto L135
	}
L135:
	;
	v681 = v640
	goto L130
L136:
	;
	v689 = v681
	goto L49
L137:
	;
	v754 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v742, int32(60))
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L1
	} else {
		goto L140
	}
L138:
	;
	v761 = v743
	v762 = v749
	v763 = v751
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+int32(36))), 0, 4))) = v763
	v767 = v761 + v762
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730+v731<<(uint(v726)%32)+v738<<(uint(v726)%32))), 0, 4))) = v767
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 8, 4))) = v769
	v771 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 4, 1))))
	v773 = v771 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 4, 1))) = uint8(v773)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 4))) = v41 + int32(308)
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 4, 4)))
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778+int32(40))), 0, 4)))
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 4)))
	v783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 1))))
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 16, 4)))
	v787 = v783 | v784&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 16, 4))) = v787
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 12, 4))) = v789
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	v796 = v791&int32(16776960) | v787&int32(-16776961)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 16, 4))) = v796
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	v803 = v796&int32(-117440513) | v800&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 16, 4))) = v803
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 12, 4))) = v789 | int32(256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 16, 4))) = v803&int32(-939524097) | v805&int32(939524096)
	if v769 != int32(-1) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754+int32(36))), 0, 4)))
	v761 = v754
	v762 = v758
	v763 = v758 - int32(-64)
	goto L139
L141:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 8, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+int32(24))), 0, 4)))
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+int32(36))), 0, 4)))
	v828 = (v769 + int32(7)) & int32(-8)
	v829 = v824 + v828
	if base.Ui32(v821) < base.Ui32(v829) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	goto L143
L143:
	;
	if v268 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L144:
	;
	if v769 != 0 {
		goto L150
	} else {
		goto L151
	}
L145:
	;
	v832 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v817, v769)
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L1
	} else {
		goto L148
	}
L146:
	;
	v840 = v818
	v841 = v824
	v842 = v829
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(36))), 0, 4))) = v842
	v850 = v840 + v841
	goto L144
L148:
	;
	if v832 == int32(0) {
		v850 = int32(0)
		goto L144
	} else {
		goto L149
	}
L149:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832+int32(36))), 0, 4)))
	v840 = v832
	v841 = v838
	v842 = v838 + v828
	goto L147
L150:
	;
	base.MemoryCopy(m, v850, v41+int32(308), v769)
	goto L152
L151:
	;
	goto L152
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 4))) = v850
	goto L143
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 20, 4))) = v870
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 28, 4))) = v871
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 32, 4))) = int32(1280)
	v876 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 24, 1))))
	v878 = v876 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 24, 1))) = uint8(v878)
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 36, 4)))
	v883 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 36, 4))) = v880&int32(-1073741824) | v871<<(uint(v883)%32) | int32(6)
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 8, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890+int32(24))), 0, 4)))
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890+int32(36))), 0, 4)))
	v898 = v896 + v883
	if base.Ui32(v893) < base.Ui32(v898) {
		goto L158
	} else {
		goto L159
	}
L154:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 232, 8))) = v266<<(uint(v286)%64) | v266&v288<<(uint(v290)%64) | (v266&v293<<(uint(v295)%64) | v266&v297<<(uint(v299)%64)) | (int64(base.Ui64(v266)>>(uint(v299)%64))&v297 | int64(base.Ui64(v266)>>(uint(v295)%64))&v293 | (int64(base.Ui64(v266)>>(uint(v290)%64))&v288 | int64(base.Ui64(v266)>>(uint(v286)%64))))
	v870 = v41 + int32(232)
	v871 = int32(8)
	goto L153
L155:
	;
	goto L156
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 664, 4))) = int32(base.Ui32((v321^base.I32_rotr(v321, int32(16)))&int32(-16711936))>>(uint(v327)%32)) ^ base.I32_rotr(v321, v327)
	v870 = v41 + int32(664)
	v871 = int32(4)
	goto L153
L157:
	;
	if v871 != 0 {
		goto L163
	} else {
		goto L164
	}
L158:
	;
	v901 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v889, v871)
	mBase = m.M
	v902 = m.ExcPending
	if v902 != 0 {
		goto L1
	} else {
		goto L161
	}
L159:
	;
	v910 = v890
	v911 = v896
	v912 = v898
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910+int32(36))), 0, 4))) = v912
	v920 = v910 + v911
	goto L157
L161:
	;
	if v901 == int32(0) {
		v920 = int32(0)
		goto L157
	} else {
		goto L162
	}
L162:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901+int32(36))), 0, 4)))
	v910 = v901
	v911 = v907
	v912 = v907 + int32(8)
	goto L160
L163:
	;
	base.MemoryCopy(m, v920, v870, v871)
	goto L165
L164:
	;
	goto L165
L165:
	;
	if v791&int32(16711680) != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v926 = int32(3)
	goto L168
L167:
	;
	v926 = int32(2)
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 20, 4))) = v920
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v334 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 656, 4)))
	v938 = v933 + (v930 + v493) - v936
	goto L171
L170:
	;
	v938 = v930
	goto L171
L171:
	;
	if base.Ui32(v769) < base.Ui32(int32(128)) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v940 = int32(2)
	goto L174
L173:
	;
	v940 = v926
	goto L174
L174:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 48, 8))) = int64(1099511627780)
	v948 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 228, 4))) = int32(base.Ui32((v938^base.I32_rotr(v938, int32(16)))&int32(-16711936))>>(uint(v948)%32)) ^ base.I32_rotr(v938, v948)
	v954 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 44, 1))))
	v956 = v954 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 44, 1))) = uint8(v956)
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 56, 4))) = v958&int32(-1073741824) | int32(1030)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 40, 4))) = v41 + int32(228)
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 8, 4)))
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968+int32(24))), 0, 4)))
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968+int32(36))), 0, 4)))
	v976 = v974 + v948
	if base.Ui32(v971) < base.Ui32(v976) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v979 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v967, int32(4))
	mBase = m.M
	v980 = m.ExcPending
	if v980 != 0 {
		goto L1
	} else {
		goto L178
	}
L176:
	;
	v986 = v968
	v987 = v974
	v988 = v976
	goto L177
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986+int32(36))), 0, 4))) = v988
	v992 = v986 + v987
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4))) = v993
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 40, 4))) = v992
	v1001 = v41 + int32(272) + v727
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 0, 4)))
	v1005 = v769 + v940 + v871 + v1002 + int32(4)
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 8, 4)))
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	if base.Ui32(v1009-int32(1)) <= base.Ui32(v1005+v1006) {
		v1148 = int32(0)
		goto L42
	} else {
		goto L179
	}
L178:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979+int32(36))), 0, 4)))
	v986 = v979
	v987 = v983
	v988 = v983 + int32(8)
	goto L177
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4))) = v738 + int32(1)
	if v334 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
	if v1016 == int32(0) {
		goto L44
	} else {
		goto L183
	}
L181:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v1053 + v493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 0, 4))) = v1005
	v355 = v493
	goto L46
L183:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v1020 = v491 + v1019
	v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 4, 4)))
	if v1021 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	if v1027 != 0 {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021+v1019)), 0, 4))) = v1023
	v1027 = v1023
	goto L184
L186:
	;
	goto L187
L187:
	;
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 4))) = v1025
	v1027 = v1025
	goto L184
L188:
	;
	v1031 = v1027 + v1019 + int32(4)
	goto L190
L189:
	;
	v1031 = v155
	goto L190
L190:
	;
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 0, 4))) = v1032
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 0, 8))) = int64(0)
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4))) = v1036 - int32(1)
	if v491 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 0, 4))) = v1005
	v355 = v493
	goto L46
L192:
	;
	F_dlfree(m, v491)
	mBase = m.M
	goto L191
L193:
	;
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1043 == int32(0) {
		goto L192
	} else {
		goto L194
	}
L194:
	;
	v1047 = F_malloc_usable_size(m, v491)
	mBase = m.M
	v1050 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1047))
	goto L192
L195:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L196:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L197:
	;
	v1471 = int32(0)
	v1478 = v212
	v1498 = v242
	goto L27
L198:
	;
	goto L199
L199:
	;
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 124, 4)))
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	v1263 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v1260 + v1261 + v1263
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 156, 4))) = v1266 + v1263
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(40))), 0, 4)))
	v1273 = v67 + v1272
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	if v1274 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	if v1369 == v67 {
		goto L212
	} else {
		goto L213
	}
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v1273
	v1369 = int32(0)
	v1372 = v1273
	goto L200
L202:
	;
	v1278 = v1274
	goto L203
L203:
	;
	if base.Ui32(v1278) <= base.Ui32(v1273) {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	v1325 = v1273 - v1278
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 0, 4))) = v1325
	v1369 = v1278
	v1372 = v1325
	goto L200
L205:
	;
	goto L204
L206:
	;
	v1317 = v1278 + int32(36)
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 0, 4)))
	if base.Ui32(v1273) <= base.Ui32(v1278+v1318) {
		goto L205
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v67, v1278)
	mBase = m.M
	v1324 = m.ExcPending
	if v1324 != 0 {
		goto L1
	} else {
		goto L210
	}
L209:
	;
	goto L208
L210:
	;
	if v1322 != 0 {
		v1278 = v1322
		goto L203
	} else {
		goto L211
	}
L211:
	;
	goto L201
L212:
	;
	if v212 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L213:
	;
	v1409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369+int32(40))), 0, 4)))
	if v1372 != v1409 {
		goto L212
	} else {
		goto L214
	}
L214:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v67, v1369)
	mBase = m.M
	v1412 = m.ExcPending
	if v1412 != 0 {
		goto L1
	} else {
		goto L215
	}
L215:
	;
	goto L212
L216:
	;
	v1425 = F___pthread_mutex_lock(m, v99)
	mBase = m.M
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v1426 != 0 {
		goto L220
	} else {
		goto L221
	}
L217:
	;
	F_dlfree(m, v212)
	mBase = m.M
	goto L216
L218:
	;
	v1416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1416 == int32(0) {
		goto L217
	} else {
		goto L219
	}
L219:
	;
	v1420 = F_malloc_usable_size(m, v212)
	mBase = m.M
	v1423 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1420))
	goto L217
L220:
	;
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v1427 == int32(0) {
		goto L31
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	goto L33
L223:
	;
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v1431 = v1426 + v1430
	v1432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1431)), 4, 4)))
	if v1432 != 0 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	if v1438 != 0 {
		goto L228
	} else {
		goto L229
	}
L225:
	;
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1431)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432+v1430)), 0, 4))) = v1434
	v1438 = v1434
	goto L224
L226:
	;
	goto L227
L227:
	;
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1431)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v1436
	v1438 = v1436
	goto L224
L228:
	;
	v1440 = v1438 + v1430
	goto L230
L229:
	;
	v1440 = v153
	goto L230
L230:
	;
	v1441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1431)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1440)), 4, 4))) = v1441
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1431)), 0, 8))) = int64(0)
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v1445 - int32(1)
	v1449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v1450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 0, 4)))
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v1449 - v1451 - int32(24)
	v1456 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	v1457 = int32(0)
	v1458 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 8, 8)))
	if v242 == v1458 {
		v205 = v1457
		v212 = v1426
		goto L32
	} else {
		goto L231
	}
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(0)
	v205 = v1457
	v212 = v1426
	goto L32
L232:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L233:
	;
	if v1471 != 0 {
		v1581 = v1471
		v1588 = v1478
		v1608 = v1498
		goto L26
	} else {
		goto L234
	}
L234:
	;
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510+v140)), 0, 4)))
	F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t(m, v1516, int32(0))
	mBase = m.M
	v1519 = m.ExcPending
	if v1519 != 0 {
		goto L1
	} else {
		goto L235
	}
L235:
	;
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v1522 = v1520 << (uint(int32(2)) % 32)
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v1522)), 0, 4)))
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1522+v146)), 0, 4)))
	v1528 = F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m, v1524, v1526, int32(0))
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		goto L1
	} else {
		goto L236
	}
L236:
	;
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v1531 = int32(2)
	v1534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v1530<<(uint(v1531)%32))), 0, 4)))
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 4, 4))) = v1535 + int32(1)
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v1542 = v1540 << (uint(v1531) % 32)
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v1542)), 0, 4)))
	v1546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542+v144)), 0, 4)))
	v1547 = F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m, v1534, v1535, v1544, v1546)
	mBase = m.M
	v1548 = m.ExcPending
	if v1548 != 0 {
		goto L1
	} else {
		goto L237
	}
L237:
	;
	if v1547 == int32(0) {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v2109 = int32(59)
	v2113 = v1478
	goto L8
L239:
	;
	goto L240
L240:
	;
	v1552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v1552<<(uint(int32(2))%32))), 0, 4)))
	v1557 = F__Z19row_merge_buf_emptyP15row_merge_buf_t(m, v1556)
	mBase = m.M
	v1558 = m.ExcPending
	if v1558 != 0 {
		goto L1
	} else {
		goto L241
	}
L241:
	;
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v1561 = v1559 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v1561)), 0, 4))) = v1557
	v1564 = v1561 + v142
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 0, 4)))
	v1566 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 0, 4))) = v1566
	v1571 = v41 + int32(160) + v1561
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571)), 0, 4))) = v1565 + v1572
	if v1478 != 0 {
		v162 = v1566
		v169 = v1478
		v189 = v1498
		goto L24
	} else {
		goto L242
	}
L242:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8572339), int32(8701965), int32(861))
	mBase = m.M
	v1579 = m.ExcPending
	if v1579 != 0 {
		goto L1
	} else {
		goto L243
	}
L243:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L244:
	;
	if v1588 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L245:
	;
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v1621 == int32(0) {
		goto L10
	} else {
		goto L246
	}
L246:
	;
	if base.Ui32(v186) < base.Ui32(int32(10001)) {
		goto L244
	} else {
		goto L247
	}
L247:
	;
	v1627 = v41 + int32(308)
	base.MemoryFill(m, v1627, int32(0), int32(140))
	v1633 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1627)
	mBase = m.M
	v1634 = m.ExcPending
	if v1634 != 0 {
		goto L1
	} else {
		goto L248
	}
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 664, 4))) = int32(8924866)
	goto L249
L249:
	;
	v1639 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1633, v41+int32(664))
	mBase = m.M
	v1640 = m.ExcPending
	if v1640 != 0 {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v1664 = int32(m.ExcTag)
	v1665 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	F__ZN2ib5errorD2Ev(m, v1633)
	mBase = m.M
	v1669 = m.ExcPending
	if v1669 != 0 {
		goto L1
	} else {
		goto L258
	}
L252:
	;
	v1643 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v1639, v41+int32(156))
	mBase = m.M
	v1644 = m.ExcPending
	if v1644 != 0 {
		goto L251
	} else {
		goto L253
	}
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 664, 4))) = int32(8917550)
	v1649 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1643, v41+int32(664))
	mBase = m.M
	v1650 = m.ExcPending
	if v1650 != 0 {
		goto L251
	} else {
		goto L254
	}
L254:
	;
	v1651 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v1649, v153)
	mBase = m.M
	v1652 = m.ExcPending
	if v1652 != 0 {
		goto L251
	} else {
		goto L255
	}
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 664, 4))) = int32(8922610)
	v1657 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1651, v41+int32(664))
	mBase = m.M
	v1658 = m.ExcPending
	if v1658 != 0 {
		goto L251
	} else {
		goto L256
	}
L256:
	;
	v1661 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1657, v52+int32(12))
	mBase = m.M
	v1662 = m.ExcPending
	if v1662 != 0 {
		goto L251
	} else {
		goto L257
	}
L257:
	;
	goto L11
L258:
	;
	{
		m.ExcTag = uint32(v1664)
		m.ExcVals[0] = uint64(v1665)
		m.ExcPending = 1
	}
	goto L1
L259:
	;
	v1689 = F___pthread_mutex_lock(m, v99)
	mBase = m.M
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v1690 != 0 {
		goto L271
	} else {
		goto L272
	}
L260:
	;
	goto L263
L261:
	;
	goto L262
L262:
	;
	if v1588 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L263:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L259
L266:
	;
	goto L259
L267:
	;
	F_dlfree(m, v1588)
	mBase = m.M
	goto L266
L268:
	;
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1680 == int32(0) {
		goto L267
	} else {
		goto L269
	}
L269:
	;
	v1684 = F_malloc_usable_size(m, v1588)
	mBase = m.M
	v1687 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1684))
	goto L267
L270:
	;
	goto L25
L271:
	;
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v1691 == int32(0) {
		goto L270
	} else {
		goto L274
	}
L272:
	;
	goto L273
L273:
	;
	v1726 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v162 = v1581
	v169 = v1690
	v186 = v186 + base.B2i32(v1727 == int32(1))
	v189 = v1608
	goto L24
L274:
	;
	v1694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v1695 = v1690 + v1694
	v1696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 4, 4)))
	if v1696 != 0 {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	if v1702 != 0 {
		goto L279
	} else {
		goto L280
	}
L276:
	;
	v1698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1696+v1694)), 0, 4))) = v1698
	v1702 = v1698
	goto L275
L277:
	;
	goto L278
L278:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v1700
	v1702 = v1700
	goto L275
L279:
	;
	v1704 = v1702 + v1694
	goto L281
L280:
	;
	v1704 = v153
	goto L281
L281:
	;
	v1705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 4, 4))) = v1705
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 0, 8))) = int64(0)
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v1709 - int32(1)
	v1713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v1714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1690)), 0, 4)))
	v1715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1714)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v1713 - v1715 - int32(24)
	v1720 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	v1721 = int32(0)
	v1722 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1690)), 8, 8)))
	if v1608 == v1722 {
		v162 = v1581
		v169 = v1690
		v186 = v1721
		v189 = v1608
		goto L24
	} else {
		goto L282
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(0)
	v162 = v1581
	v169 = v1690
	v186 = v1721
	v189 = v1608
	goto L24
L283:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L284:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L285:
	;
	goto L10
L286:
	;
	v1746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t(m, v1746, int32(0))
	mBase = m.M
	v1749 = m.ExcPending
	if v1749 != 0 {
		goto L1
	} else {
		goto L289
	}
L287:
	;
	goto L288
L288:
	;
	v1776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
	if v1776 != 0 {
		goto L296
	} else {
		goto L297
	}
L289:
	;
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v1753 = F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m, v1750, v1751, int32(0))
	mBase = m.M
	v1754 = m.ExcPending
	if v1754 != 0 {
		goto L1
	} else {
		goto L290
	}
L290:
	;
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v1756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1755)), 4, 4)))
	if v1756 == int32(0) {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	v1768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v1769 = F__Z19row_merge_buf_emptyP15row_merge_buf_t(m, v1768)
	mBase = m.M
	v1770 = m.ExcPending
	if v1770 != 0 {
		goto L1
	} else {
		goto L295
	}
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1755)), 4, 4))) = v1756 + int32(1)
	v1762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v1764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v1765 = F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m, v1755, v1756, v1763, v1764)
	mBase = m.M
	v1766 = m.ExcPending
	if v1766 != 0 {
		goto L1
	} else {
		goto L293
	}
L293:
	;
	if v1765 != 0 {
		goto L291
	} else {
		goto L294
	}
L294:
	;
	v2109 = int32(59)
	v2113 = v1588
	goto L8
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v1769
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = int32(0)
	goto L288
L296:
	;
	v1777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t(m, v1777, int32(0))
	mBase = m.M
	v1780 = m.ExcPending
	if v1780 != 0 {
		goto L1
	} else {
		goto L299
	}
L297:
	;
	goto L298
L298:
	;
	v1807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
	if v1807 != 0 {
		goto L306
	} else {
		goto L307
	}
L299:
	;
	v1781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v1784 = F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m, v1781, v1782, int32(0))
	mBase = m.M
	v1785 = m.ExcPending
	if v1785 != 0 {
		goto L1
	} else {
		goto L300
	}
L300:
	;
	v1786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786)), 4, 4)))
	if v1787 == int32(0) {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1800 = F__Z19row_merge_buf_emptyP15row_merge_buf_t(m, v1799)
	mBase = m.M
	v1801 = m.ExcPending
	if v1801 != 0 {
		goto L1
	} else {
		goto L305
	}
L302:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786)), 4, 4))) = v1787 + int32(1)
	v1793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v1796 = F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m, v1786, v1787, v1794, v1795)
	mBase = m.M
	v1797 = m.ExcPending
	if v1797 != 0 {
		goto L1
	} else {
		goto L303
	}
L303:
	;
	if v1796 != 0 {
		goto L301
	} else {
		goto L304
	}
L304:
	;
	v2109 = int32(59)
	v2113 = v1588
	goto L8
L305:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1800
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4))) = int32(0)
	goto L298
L306:
	;
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t(m, v1808, int32(0))
	mBase = m.M
	v1811 = m.ExcPending
	if v1811 != 0 {
		goto L1
	} else {
		goto L309
	}
L307:
	;
	goto L308
L308:
	;
	v1838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4)))
	if v1838 != 0 {
		goto L316
	} else {
		goto L317
	}
L309:
	;
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v1815 = F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m, v1812, v1813, int32(0))
	mBase = m.M
	v1816 = m.ExcPending
	if v1816 != 0 {
		goto L1
	} else {
		goto L310
	}
L310:
	;
	v1817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v1818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 4, 4)))
	if v1818 == int32(0) {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v1831 = F__Z19row_merge_buf_emptyP15row_merge_buf_t(m, v1830)
	mBase = m.M
	v1832 = m.ExcPending
	if v1832 != 0 {
		goto L1
	} else {
		goto L315
	}
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 4, 4))) = v1818 + int32(1)
	v1824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v1827 = F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m, v1817, v1818, v1825, v1826)
	mBase = m.M
	v1828 = m.ExcPending
	if v1828 != 0 {
		goto L1
	} else {
		goto L313
	}
L313:
	;
	if v1827 != 0 {
		goto L311
	} else {
		goto L314
	}
L314:
	;
	v2109 = int32(59)
	v2113 = v1588
	goto L8
L315:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v1831
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = int32(0)
	goto L308
L316:
	;
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t(m, v1839, int32(0))
	mBase = m.M
	v1842 = m.ExcPending
	if v1842 != 0 {
		goto L1
	} else {
		goto L319
	}
L317:
	;
	goto L318
L318:
	;
	v1869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
	if v1869 != 0 {
		goto L326
	} else {
		goto L327
	}
L319:
	;
	v1843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v1846 = F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m, v1843, v1844, int32(0))
	mBase = m.M
	v1847 = m.ExcPending
	if v1847 != 0 {
		goto L1
	} else {
		goto L320
	}
L320:
	;
	v1848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1848)), 4, 4)))
	if v1849 == int32(0) {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1862 = F__Z19row_merge_buf_emptyP15row_merge_buf_t(m, v1861)
	mBase = m.M
	v1863 = m.ExcPending
	if v1863 != 0 {
		goto L1
	} else {
		goto L325
	}
L322:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1848)), 4, 4))) = v1849 + int32(1)
	v1855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v1857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v1858 = F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m, v1848, v1849, v1856, v1857)
	mBase = m.M
	v1859 = m.ExcPending
	if v1859 != 0 {
		goto L1
	} else {
		goto L323
	}
L323:
	;
	if v1858 != 0 {
		goto L321
	} else {
		goto L324
	}
L324:
	;
	v2109 = int32(59)
	v2113 = v1588
	goto L8
L325:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v1862
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4))) = int32(0)
	goto L318
L326:
	;
	v1870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t(m, v1870, int32(0))
	mBase = m.M
	v1873 = m.ExcPending
	if v1873 != 0 {
		goto L1
	} else {
		goto L329
	}
L327:
	;
	goto L328
L328:
	;
	v1900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4)))
	if v1900 != 0 {
		goto L336
	} else {
		goto L337
	}
L329:
	;
	v1874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v1877 = F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m, v1874, v1875, int32(0))
	mBase = m.M
	v1878 = m.ExcPending
	if v1878 != 0 {
		goto L1
	} else {
		goto L330
	}
L330:
	;
	v1879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v1880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 4, 4)))
	if v1880 == int32(0) {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1893 = F__Z19row_merge_buf_emptyP15row_merge_buf_t(m, v1892)
	mBase = m.M
	v1894 = m.ExcPending
	if v1894 != 0 {
		goto L1
	} else {
		goto L335
	}
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 4, 4))) = v1880 + int32(1)
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v1889 = F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m, v1879, v1880, v1887, v1888)
	mBase = m.M
	v1890 = m.ExcPending
	if v1890 != 0 {
		goto L1
	} else {
		goto L333
	}
L333:
	;
	if v1889 != 0 {
		goto L331
	} else {
		goto L334
	}
L334:
	;
	v2109 = int32(59)
	v2113 = v1588
	goto L8
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1893
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = int32(0)
	goto L328
L336:
	;
	v1901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t(m, v1901, int32(0))
	mBase = m.M
	v1904 = m.ExcPending
	if v1904 != 0 {
		goto L1
	} else {
		goto L339
	}
L337:
	;
	goto L338
L338:
	;
	v1931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v1932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 4, 4)))
	if v1932 != 0 {
		goto L347
	} else {
		goto L348
	}
L339:
	;
	v1905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v1908 = F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m, v1905, v1906, int32(0))
	mBase = m.M
	v1909 = m.ExcPending
	if v1909 != 0 {
		goto L1
	} else {
		goto L340
	}
L340:
	;
	v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1910)), 4, 4)))
	if v1911 == int32(0) {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	v1923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1924 = F__Z19row_merge_buf_emptyP15row_merge_buf_t(m, v1923)
	mBase = m.M
	v1925 = m.ExcPending
	if v1925 != 0 {
		goto L1
	} else {
		goto L345
	}
L342:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1910)), 4, 4))) = v1911 + int32(1)
	v1917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v1919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v1920 = F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m, v1910, v1911, v1918, v1919)
	mBase = m.M
	v1921 = m.ExcPending
	if v1921 != 0 {
		goto L1
	} else {
		goto L343
	}
L343:
	;
	if v1920 != 0 {
		goto L341
	} else {
		goto L344
	}
L344:
	;
	v2109 = int32(59)
	v2113 = v1588
	goto L8
L345:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1924
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4))) = int32(0)
	goto L338
L346:
	;
	F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, v2096)
	mBase = m.M
	v2100 = m.ExcPending
	if v2100 != 0 {
		goto L1
	} else {
		goto L403
	}
L347:
	;
	v1933 = F__ZL26row_merge_file_create_modePKci(m, v62)
	mBase = m.M
	v1934 = m.ExcPending
	if v1934 != 0 {
		goto L1
	} else {
		goto L350
	}
L348:
	;
	goto L349
L349:
	;
	v1962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v1963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1962)), 4, 4)))
	if v1963 != 0 {
		goto L357
	} else {
		goto L358
	}
L350:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 192, 4))) = v1933
	if v1933 == int32(-1) {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	v2109 = int32(13)
	v2113 = v1588
	goto L8
L352:
	;
	goto L353
L353:
	;
	v1940 = v41 + int32(192)
	v1941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v1943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 12, 4)))
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1942)), 0, 4)))
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v1946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v1950 = float64(0)
	v1952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v1953 = F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m, v1943, v1944, v1945, v1946, v1940, int32(0), v1950, v1950, v1952)
	mBase = m.M
	v1954 = m.ExcPending
	if v1954 != 0 {
		goto L1
	} else {
		goto L354
	}
L354:
	;
	if v1953 != 0 {
		v2096 = v1940
		v2098 = v1953
		goto L346
	} else {
		goto L355
	}
L355:
	;
	F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, v41+int32(192))
	mBase = m.M
	v1958 = m.ExcPending
	if v1958 != 0 {
		goto L1
	} else {
		goto L356
	}
L356:
	;
	goto L349
L357:
	;
	v1964 = F__ZL26row_merge_file_create_modePKci(m, v62)
	mBase = m.M
	v1965 = m.ExcPending
	if v1965 != 0 {
		goto L1
	} else {
		goto L360
	}
L358:
	;
	goto L359
L359:
	;
	v1990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v1991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1990)), 4, 4)))
	if v1991 != 0 {
		goto L367
	} else {
		goto L368
	}
L360:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 196, 4))) = v1964
	if v1964 == int32(-1) {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	v2109 = int32(13)
	v2113 = v1588
	goto L8
L362:
	;
	goto L363
L363:
	;
	v1970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v1972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1971)), 12, 4)))
	v1973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1971)), 0, 4)))
	v1974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v1975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v1979 = v41 + int32(192) | int32(4)
	v1981 = float64(0)
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v1984 = F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m, v1972, v1973, v1974, v1975, v1979, int32(0), v1981, v1981, v1983)
	mBase = m.M
	v1985 = m.ExcPending
	if v1985 != 0 {
		goto L1
	} else {
		goto L364
	}
L364:
	;
	if v1984 != 0 {
		v2096 = v1979
		v2098 = v1984
		goto L346
	} else {
		goto L365
	}
L365:
	;
	F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, v1979)
	mBase = m.M
	v1987 = m.ExcPending
	if v1987 != 0 {
		goto L1
	} else {
		goto L366
	}
L366:
	;
	goto L359
L367:
	;
	v1992 = F__ZL26row_merge_file_create_modePKci(m, v62)
	mBase = m.M
	v1993 = m.ExcPending
	if v1993 != 0 {
		goto L1
	} else {
		goto L370
	}
L368:
	;
	goto L369
L369:
	;
	v2018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v2019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2018)), 4, 4)))
	if v2019 != 0 {
		goto L377
	} else {
		goto L378
	}
L370:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 200, 4))) = v1992
	if v1992 == int32(-1) {
		goto L371
	} else {
		goto L372
	}
L371:
	;
	v2109 = int32(13)
	v2113 = v1588
	goto L8
L372:
	;
	goto L373
L373:
	;
	v1998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v1999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v2000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 12, 4)))
	v2001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 4)))
	v2002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v2007 = v41 + int32(192) | int32(8)
	v2009 = float64(0)
	v2011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v2012 = F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m, v2000, v2001, v2002, v2003, v2007, int32(0), v2009, v2009, v2011)
	mBase = m.M
	v2013 = m.ExcPending
	if v2013 != 0 {
		goto L1
	} else {
		goto L374
	}
L374:
	;
	if v2012 != 0 {
		v2096 = v2007
		v2098 = v2012
		goto L346
	} else {
		goto L375
	}
L375:
	;
	F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, v2007)
	mBase = m.M
	v2015 = m.ExcPending
	if v2015 != 0 {
		goto L1
	} else {
		goto L376
	}
L376:
	;
	goto L369
L377:
	;
	v2020 = F__ZL26row_merge_file_create_modePKci(m, v62)
	mBase = m.M
	v2021 = m.ExcPending
	if v2021 != 0 {
		goto L1
	} else {
		goto L380
	}
L378:
	;
	goto L379
L379:
	;
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v2047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 4, 4)))
	if v2047 != 0 {
		goto L387
	} else {
		goto L388
	}
L380:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 204, 4))) = v2020
	if v2020 == int32(-1) {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v2109 = int32(13)
	v2113 = v1588
	goto L8
L382:
	;
	goto L383
L383:
	;
	v2026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v2027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v2028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2027)), 12, 4)))
	v2029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2027)), 0, 4)))
	v2030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v2031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v2035 = v41 + int32(192) | int32(12)
	v2037 = float64(0)
	v2039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v2040 = F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m, v2028, v2029, v2030, v2031, v2035, int32(0), v2037, v2037, v2039)
	mBase = m.M
	v2041 = m.ExcPending
	if v2041 != 0 {
		goto L1
	} else {
		goto L384
	}
L384:
	;
	if v2040 != 0 {
		v2096 = v2035
		v2098 = v2040
		goto L346
	} else {
		goto L385
	}
L385:
	;
	F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, v2035)
	mBase = m.M
	v2043 = m.ExcPending
	if v2043 != 0 {
		goto L1
	} else {
		goto L386
	}
L386:
	;
	goto L379
L387:
	;
	v2048 = F__ZL26row_merge_file_create_modePKci(m, v62)
	mBase = m.M
	v2049 = m.ExcPending
	if v2049 != 0 {
		goto L1
	} else {
		goto L390
	}
L388:
	;
	goto L389
L389:
	;
	v2072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2072)), 4, 4)))
	if v2073 == int32(0) {
		goto L9
	} else {
		goto L397
	}
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 208, 4))) = v2048
	if v2048 == int32(-1) {
		goto L391
	} else {
		goto L392
	}
L391:
	;
	v2109 = int32(13)
	v2113 = v1588
	goto L8
L392:
	;
	goto L393
L393:
	;
	v2054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v2055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2055)), 12, 4)))
	v2057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2055)), 0, 4)))
	v2058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v2059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v2061 = v41 + int32(208)
	v2063 = float64(0)
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v2066 = F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m, v2056, v2057, v2058, v2059, v2061, int32(0), v2063, v2063, v2065)
	mBase = m.M
	v2067 = m.ExcPending
	if v2067 != 0 {
		goto L1
	} else {
		goto L394
	}
L394:
	;
	if v2066 != 0 {
		v2096 = v2061
		v2098 = v2066
		goto L346
	} else {
		goto L395
	}
L395:
	;
	F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, v2061)
	mBase = m.M
	v2069 = m.ExcPending
	if v2069 != 0 {
		goto L1
	} else {
		goto L396
	}
L396:
	;
	goto L389
L397:
	;
	v2076 = F__ZL26row_merge_file_create_modePKci(m, v62)
	mBase = m.M
	v2077 = m.ExcPending
	if v2077 != 0 {
		goto L1
	} else {
		goto L398
	}
L398:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 212, 4))) = v2076
	if v2076 == int32(-1) {
		goto L399
	} else {
		goto L400
	}
L399:
	;
	v2109 = int32(13)
	v2113 = v1588
	goto L8
L400:
	;
	goto L401
L401:
	;
	v2082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	v2083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v2084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2083)), 12, 4)))
	v2085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2083)), 0, 4)))
	v2086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v2087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v2089 = v41 + int32(212)
	v2091 = float64(0)
	v2093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v2094 = F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m, v2084, v2085, v2086, v2087, v2089, int32(0), v2091, v2091, v2093)
	mBase = m.M
	v2095 = m.ExcPending
	if v2095 != 0 {
		goto L1
	} else {
		goto L402
	}
L402:
	;
	v2096 = v2089
	v2098 = v2094
	goto L346
L403:
	;
	v2109 = v2098
	v2113 = v1588
	goto L8
L404:
	;
	v2145 = v2143
	goto L407
L405:
	;
	goto L406
L406:
	;
	v2223 = F___pthread_mutex_lock(m, v99)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v2109
	v2233 = v2113
	goto L412
L407:
	;
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2145)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v67, v2145)
	mBase = m.M
	v2184 = m.ExcPending
	if v2184 != 0 {
		goto L1
	} else {
		goto L409
	}
L408:
	;
	goto L406
L409:
	;
	if v2182 != 0 {
		v2145 = v2182
		goto L407
	} else {
		goto L410
	}
L410:
	;
	goto L408
L411:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v2347 = m.ExcPending
	if v2347 != 0 {
		goto L1
	} else {
		goto L442
	}
L412:
	;
	v2263 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	if v2233 != 0 {
		goto L414
	} else {
		goto L415
	}
L413:
	;
	v2307 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	v2308 = F___pthread_mutex_lock(m, v99)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(1)
	v2311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v2313 = v2311 + int32(20)
	v2315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2313)), 0, 4)))
	if v2315 == int32(0) {
		goto L433
	} else {
		goto L434
	}
L414:
	;
	if v2233 == int32(0) {
		goto L418
	} else {
		goto L419
	}
L415:
	;
	goto L416
L416:
	;
	v2276 = F___pthread_mutex_lock(m, v99)
	mBase = m.M
	v2277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v2277 != 0 {
		goto L421
	} else {
		goto L422
	}
L417:
	;
	goto L416
L418:
	;
	F_dlfree(m, v2233)
	mBase = m.M
	goto L417
L419:
	;
	v2267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2267 == int32(0) {
		goto L418
	} else {
		goto L420
	}
L420:
	;
	v2271 = F_malloc_usable_size(m, v2233)
	mBase = m.M
	v2274 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2271))
	goto L418
L421:
	;
	v2278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v2278 == int32(0) {
		goto L411
	} else {
		goto L424
	}
L422:
	;
	goto L423
L423:
	;
	goto L413
L424:
	;
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v2282 = v2277 + v2281
	v2283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2282)), 4, 4)))
	if v2283 != 0 {
		goto L426
	} else {
		goto L427
	}
L425:
	;
	if v2289 != 0 {
		goto L429
	} else {
		goto L430
	}
L426:
	;
	v2285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2282)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2283+v2281)), 0, 4))) = v2285
	v2289 = v2285
	goto L425
L427:
	;
	goto L428
L428:
	;
	v2287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2282)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v2287
	v2289 = v2287
	goto L425
L429:
	;
	v2291 = v2289 + v2281
	goto L431
L430:
	;
	v2291 = v153
	goto L431
L431:
	;
	v2292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2282)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2291)), 4, 4))) = v2292
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2282)), 0, 8))) = int64(0)
	v2296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v2296 - int32(1)
	v2300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v2301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2277)), 0, 4)))
	v2302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2301)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v2300 - v2302 - int32(24)
	v2233 = v2277
	goto L412
L432:
	;
	v2339 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	m.G0 = v41 + int32(704)
	return
L433:
	;
	v2319 = F___private_cond_signal(m, v2313, int32(1))
	mBase = m.M
	goto L432
L434:
	;
	goto L435
L435:
	;
	v2320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2313)), 12, 4)))
	if v2320 != 0 {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v2322 = v2311 + int32(28)
	goto L439
L437:
	;
	goto L438
L438:
	;
	goto L432
L439:
	;
	v2325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2322)), 0, 4)))
	v2329 = base.AtomicRmwCmpxchg32(m, v2322, int32(0), v2325, v2325+int32(1))
	if v2325 != v2329 {
		goto L439
	} else {
		goto L441
	}
L440:
	;
	F___wasilibc_futex_wake_wasix(m, v2322, int32(1))
	mBase = m.M
	goto L438
L441:
	;
	goto L440
L442:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL25ibb_file_hash_constructorPh(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v2, v2__h = 0x0, 0x0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16001360, 0, 4)))
	v5 = l0 + v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v5, int32(16), v2, v2__h)
	base.Simd_p_v128_store(m, v5, int32(0), v2, v2__h)
	return
}
func F__ZL25innobase_close_connectionP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	v6 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v9<<(uint(int32(5))%32))), 7552, 4)))
	if v13 == int32(0) {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
		F_thd_set_ha_data(m, l0, v20, int32(0))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v230 = m.ExcPending
			if v230 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v25 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(112), 4)))))
			switch v25 {
			case 0:
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1594, 1))) = uint8(v29)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1456, 8))) = int64(0)
				v233 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1435, 1))) = uint8(v233)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1433, 2))) = uint16(v233)
				F__ZN5trx_t4freeEv(m, v13)
				mBase = m.M
				v238 = m.ExcPending
				if v238 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			case 1:
				v26 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(112), 4))), uint32(v26))
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1594, 1))) = uint8(v29)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1456, 8))) = int64(0)
				v233 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1435, 1))) = uint8(v233)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1433, 2))) = uint16(v233)
				F__ZN5trx_t4freeEv(m, v13)
				mBase = m.M
				v238 = m.ExcPending
				if v238 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			case 2:
				F__Z25lock_unlock_table_autoincP5trx_t(m, v13)
				mBase = m.M
				v217 = m.ExcPending
				if v217 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v230 = m.ExcPending
					if v230 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v218 = F__Z22trx_rollback_for_mysqlP5trx_t(m, v13)
					mBase = m.M
					v219 = m.ExcPending
					if v219 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v230 = m.ExcPending
						if v230 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1456, 8))) = int64(0)
						v233 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1435, 1))) = uint8(v233)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1433, 2))) = uint16(v233)
						F__ZN5trx_t4freeEv(m, v13)
						mBase = m.M
						v238 = m.ExcPending
						if v238 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					}
				}
			case 3:
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1532, 4)))
				if v31 == int32(0) {
					F__Z25lock_unlock_table_autoincP5trx_t(m, v13)
					mBase = m.M
					v217 = m.ExcPending
					if v217 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v230 = m.ExcPending
						if v230 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v218 = F__Z22trx_rollback_for_mysqlP5trx_t(m, v13)
						mBase = m.M
						v219 = m.ExcPending
						if v219 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v230 = m.ExcPending
							if v230 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1456, 8))) = int64(0)
							v233 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1435, 1))) = uint8(v233)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1433, 2))) = uint16(v233)
							F__ZN5trx_t4freeEv(m, v13)
							mBase = m.M
							v238 = m.ExcPending
							if v238 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					}
				} else {
					v34 = m.G0
					v35 = int32(0)
					base.AtomicStore32_8(m, v13, int32(1384), v35)
					v39 = v13 + int32(88)
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
					if v46&int32(15) == int32(0) {
						v52 = int32(10)
						v54 = base.AtomicRmwCmpxchg32(m, v39, int32(4), int32(0), v52)
						v187 = v54 & v52
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
						v60 = v58 & int32(1073741823)
						v61 = m.G1
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(4))), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4)))
						if v60 != v65 {
							v90 = int32(56)
							if v60 == int32(1073741822) {
								v174 = v90
								v180 = v174
							} else {
								if v60 == int32(0) {
									if v58 == int32(0) {
										if v57&int32(128) != 0 {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4)))
											if v102 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4))) = int32(-12)
											} else {
											}
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v13 + int32(104)
											if v107 != 0 {
												v113 = v65 | int32(-2147483648)
											} else {
												v113 = v65
											}
											v115 = v113
										} else {
											v115 = v65
										}
										v120 = base.AtomicRmwCmpxchg32(m, v39, int32(4), v58, v115|v58&int32(1073741824))
										if v58 != v120 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
											v124 = int32(12)
											if v57&v124 == v124 {
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
												if v128 != 0 {
													v174 = v90
													v180 = v174
												} else {
													v180 = int32(10)
												}
											} else {
												v180 = int32(10)
											}
										} else {
											if v57&int32(8) == int32(0) {
												v147 = v58
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
												v153 = v64 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
												v156 = v13 + int32(104)
												if v150 != v153 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
												v162 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
												if v147 == v162 {
													v174 = v162
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
													v174 = int32(62)
												}
												v180 = v174
											} else {
												v134 = v58
												v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
												if v137 == int32(0) {
													v147 = v134
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
													v153 = v64 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
													v156 = v13 + int32(104)
													if v150 != v153 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
													v162 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
													if v147 == v162 {
														v174 = v162
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
														v174 = int32(62)
													}
													v180 = v174
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
													if v57&int32(4) != 0 {
														v146 = int32(56)
													} else {
														v146 = int32(10)
													}
													v180 = v146
												}
											}
										}
									} else {
										if v57&int32(4) != 0 {
											if v57&int32(128) != 0 {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4)))
												if v102 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4))) = int32(-12)
												} else {
												}
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v13 + int32(104)
												if v107 != 0 {
													v113 = v65 | int32(-2147483648)
												} else {
													v113 = v65
												}
												v115 = v113
											} else {
												v115 = v65
											}
											v120 = base.AtomicRmwCmpxchg32(m, v39, int32(4), v58, v115|v58&int32(1073741824))
											if v58 != v120 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
												v124 = int32(12)
												if v57&v124 == v124 {
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
													if v128 != 0 {
														v174 = v90
														v180 = v174
													} else {
														v180 = int32(10)
													}
												} else {
													v180 = int32(10)
												}
											} else {
												if v57&int32(8) == int32(0) {
													v147 = v58
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
													v153 = v64 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
													v156 = v13 + int32(104)
													if v150 != v153 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
													v162 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
													if v147 == v162 {
														v174 = v162
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
														v174 = int32(62)
													}
													v180 = v174
												} else {
													v134 = v58
													v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
													if v137 == int32(0) {
														v147 = v134
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
														v153 = v64 + int32(72)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
														v156 = v13 + int32(104)
														if v150 != v153 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
														v162 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
														if v147 == v162 {
															v174 = v162
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
															v174 = int32(62)
														}
														v180 = v174
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
														if v57&int32(4) != 0 {
															v146 = int32(56)
														} else {
															v146 = int32(10)
														}
														v180 = v146
													}
												}
											}
										} else {
											v180 = int32(10)
										}
									}
								} else {
									v180 = int32(10)
								}
							}
						} else {
							if v57&int32(8) == int32(0) {
								if v57&int32(3) != int32(1) {
									v90 = int32(56)
									if v60 == int32(1073741822) {
										v174 = v90
										v180 = v174
									} else {
										if v60 == int32(0) {
											if v58 == int32(0) {
												if v57&int32(128) != 0 {
													v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4)))
													if v102 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4))) = int32(-12)
													} else {
													}
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v13 + int32(104)
													if v107 != 0 {
														v113 = v65 | int32(-2147483648)
													} else {
														v113 = v65
													}
													v115 = v113
												} else {
													v115 = v65
												}
												v120 = base.AtomicRmwCmpxchg32(m, v39, int32(4), v58, v115|v58&int32(1073741824))
												if v58 != v120 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
													v124 = int32(12)
													if v57&v124 == v124 {
														v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
														if v128 != 0 {
															v174 = v90
															v180 = v174
														} else {
															v180 = int32(10)
														}
													} else {
														v180 = int32(10)
													}
												} else {
													if v57&int32(8) == int32(0) {
														v147 = v58
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
														v153 = v64 + int32(72)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
														v156 = v13 + int32(104)
														if v150 != v153 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
														v162 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
														if v147 == v162 {
															v174 = v162
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
															v174 = int32(62)
														}
														v180 = v174
													} else {
														v134 = v58
														v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
														if v137 == int32(0) {
															v147 = v134
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
															v153 = v64 + int32(72)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
															v156 = v13 + int32(104)
															if v150 != v153 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
															v162 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
															if v147 == v162 {
																v174 = v162
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
																v174 = int32(62)
															}
															v180 = v174
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
															if v57&int32(4) != 0 {
																v146 = int32(56)
															} else {
																v146 = int32(10)
															}
															v180 = v146
														}
													}
												}
											} else {
												if v57&int32(4) != 0 {
													if v57&int32(128) != 0 {
														v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4)))
														if v102 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4))) = int32(-12)
														} else {
														}
														v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v13 + int32(104)
														if v107 != 0 {
															v113 = v65 | int32(-2147483648)
														} else {
															v113 = v65
														}
														v115 = v113
													} else {
														v115 = v65
													}
													v120 = base.AtomicRmwCmpxchg32(m, v39, int32(4), v58, v115|v58&int32(1073741824))
													if v58 != v120 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
														v124 = int32(12)
														if v57&v124 == v124 {
															v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
															if v128 != 0 {
																v174 = v90
																v180 = v174
															} else {
																v180 = int32(10)
															}
														} else {
															v180 = int32(10)
														}
													} else {
														if v57&int32(8) == int32(0) {
															v147 = v58
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
															v153 = v64 + int32(72)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
															v156 = v13 + int32(104)
															if v150 != v153 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
															v162 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
															if v147 == v162 {
																v174 = v162
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
																v174 = int32(62)
															}
															v180 = v174
														} else {
															v134 = v58
															v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
															if v137 == int32(0) {
																v147 = v134
																v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
																v153 = v64 + int32(72)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
																v156 = v13 + int32(104)
																if v150 != v153 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
																v162 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
																if v147 == v162 {
																	v174 = v162
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
																	v174 = int32(62)
																}
																v180 = v174
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
																if v57&int32(4) != 0 {
																	v146 = int32(56)
																} else {
																	v146 = int32(10)
																}
																v180 = v146
															}
														}
													}
												} else {
													v180 = int32(10)
												}
											}
										} else {
											v180 = int32(10)
										}
									}
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
									if base.Ui32(int32(2147483646)) < base.Ui32(v83) {
										v174 = int32(6)
										v180 = v174
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = v83 + int32(1)
										v180 = int32(0)
									}
								}
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
								if int32(0) <= v71 {
									if v57&int32(3) != int32(1) {
										v90 = int32(56)
										if v60 == int32(1073741822) {
											v174 = v90
											v180 = v174
										} else {
											if v60 == int32(0) {
												if v58 == int32(0) {
													if v57&int32(128) != 0 {
														v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4)))
														if v102 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4))) = int32(-12)
														} else {
														}
														v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v13 + int32(104)
														if v107 != 0 {
															v113 = v65 | int32(-2147483648)
														} else {
															v113 = v65
														}
														v115 = v113
													} else {
														v115 = v65
													}
													v120 = base.AtomicRmwCmpxchg32(m, v39, int32(4), v58, v115|v58&int32(1073741824))
													if v58 != v120 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
														v124 = int32(12)
														if v57&v124 == v124 {
															v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
															if v128 != 0 {
																v174 = v90
																v180 = v174
															} else {
																v180 = int32(10)
															}
														} else {
															v180 = int32(10)
														}
													} else {
														if v57&int32(8) == int32(0) {
															v147 = v58
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
															v153 = v64 + int32(72)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
															v156 = v13 + int32(104)
															if v150 != v153 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
															v162 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
															if v147 == v162 {
																v174 = v162
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
																v174 = int32(62)
															}
															v180 = v174
														} else {
															v134 = v58
															v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
															if v137 == int32(0) {
																v147 = v134
																v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
																v153 = v64 + int32(72)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
																v156 = v13 + int32(104)
																if v150 != v153 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
																v162 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
																if v147 == v162 {
																	v174 = v162
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
																	v174 = int32(62)
																}
																v180 = v174
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
																if v57&int32(4) != 0 {
																	v146 = int32(56)
																} else {
																	v146 = int32(10)
																}
																v180 = v146
															}
														}
													}
												} else {
													if v57&int32(4) != 0 {
														if v57&int32(128) != 0 {
															v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4)))
															if v102 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4))) = int32(-12)
															} else {
															}
															v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v13 + int32(104)
															if v107 != 0 {
																v113 = v65 | int32(-2147483648)
															} else {
																v113 = v65
															}
															v115 = v113
														} else {
															v115 = v65
														}
														v120 = base.AtomicRmwCmpxchg32(m, v39, int32(4), v58, v115|v58&int32(1073741824))
														if v58 != v120 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
															v124 = int32(12)
															if v57&v124 == v124 {
																v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
																if v128 != 0 {
																	v174 = v90
																	v180 = v174
																} else {
																	v180 = int32(10)
																}
															} else {
																v180 = int32(10)
															}
														} else {
															if v57&int32(8) == int32(0) {
																v147 = v58
																v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
																v153 = v64 + int32(72)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
																v156 = v13 + int32(104)
																if v150 != v153 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
																v162 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
																if v147 == v162 {
																	v174 = v162
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
																	v174 = int32(62)
																}
																v180 = v174
															} else {
																v134 = v58
																v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
																if v137 == int32(0) {
																	v147 = v134
																	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
																	v153 = v64 + int32(72)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
																	v156 = v13 + int32(104)
																	if v150 != v153 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
																	} else {
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
																	v162 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
																	if v147 == v162 {
																		v174 = v162
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
																		v174 = int32(62)
																	}
																	v180 = v174
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
																	if v57&int32(4) != 0 {
																		v146 = int32(56)
																	} else {
																		v146 = int32(10)
																	}
																	v180 = v146
																}
															}
														}
													} else {
														v180 = int32(10)
													}
												}
											} else {
												v180 = int32(10)
											}
										}
									} else {
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
										if base.Ui32(int32(2147483646)) < base.Ui32(v83) {
											v174 = int32(6)
											v180 = v174
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = v83 + int32(1)
											v180 = int32(0)
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
									v134 = v58 & int32(1073741824)
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
									if v137 == int32(0) {
										v147 = v134
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v150
										v153 = v64 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v153
										v156 = v13 + int32(104)
										if v150 != v153 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150-int32(4))), 0, 4))) = v156
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))) = v156
										v162 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v162
										if v147 == v162 {
											v174 = v162
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(0)
											v174 = int32(62)
										}
										v180 = v174
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(0)
										if v57&int32(4) != 0 {
											v146 = int32(56)
										} else {
											v146 = int32(10)
										}
										v180 = v146
									}
								}
							}
						}
						v187 = v180
					}
					if v187 != 0 {
						F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v39)
						mBase = m.M
						v192 = m.ExcPending
						if v192 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v230 = m.ExcPending
							if v230 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1464, 4))) = int32(0)
							v195 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1424, 1))) = uint8(v195)
							v197 = F___pthread_mutex_unlock(m, v39)
							mBase = m.M
							v201 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1594, 1))) = uint8(v201)
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1772, 4)))
							if v203 != 0 {
								F_lf_pinbox_put_pins(m, v203)
								mBase = m.M
								v205 = m.ExcPending
								if v205 != 0 {
									m.ExcPending = 0
									m.G0 = v34
									F__ZSt9terminatev(m)
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										m.ExcPending = 0
										m.G0 = v6
										F__ZSt9terminatev(m)
										mBase = m.M
										v230 = m.ExcPending
										if v230 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1772, 4))) = int32(0)
									return int32(0)
								}
							} else {
								return int32(0)
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1464, 4))) = int32(0)
						v195 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1424, 1))) = uint8(v195)
						v197 = F___pthread_mutex_unlock(m, v39)
						mBase = m.M
						v201 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1594, 1))) = uint8(v201)
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1772, 4)))
						if v203 != 0 {
							F_lf_pinbox_put_pins(m, v203)
							mBase = m.M
							v205 = m.ExcPending
							if v205 != 0 {
								m.ExcPending = 0
								m.G0 = v34
								F__ZSt9terminatev(m)
								mBase = m.M
								v211 = m.ExcPending
								if v211 != 0 {
									m.ExcPending = 0
									m.G0 = v6
									F__ZSt9terminatev(m)
									mBase = m.M
									v230 = m.ExcPending
									if v230 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1772, 4))) = int32(0)
								return int32(0)
							}
						} else {
							return int32(0)
						}
					}
				}
			default:
				return int32(0)
			}
		}
	}
}
func F__ZL25purge_truncation_callbackPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	goto L1
L1:
	;
	v7 = int32(27584832)
	goto L7
L2:
	;
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L2
L5:
	;
	v28 = v26
	goto L4
L6:
	;
	v26 = int32(10)
	goto L5
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 0, 4)))
	switch v14&int32(2147483647) - int32(2147483646) {
	case 0:
		v26 = int32(6)
		goto L5
	case 1:
		goto L6
	default:
		goto L9
	}
L8:
	;
	v28 = int32(0)
	goto L4
L9:
	;
	v22 = base.AtomicRmwCmpxchg32(m, v7, int32(0), v14, v14+int32(1))
	if v22 != v14 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27584832))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v36 = int32(0)
	base.Simd_p_fx335(m, v5)
	goto L16
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	v40 = int32(27584832)
	goto L20
L17:
	;
	v76 = F__ZNK11purge_sys_t8iterator12free_historyEv(m, v5)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L14
	} else {
		goto L32
	}
L19:
	;
	goto L17
L20:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 0, 4)))
	v52 = int32(1)
	v56 = v51 & int32(2147483647)
	if v56 != v52 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v63 != 0 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v59 = v51 - v52
	goto L24
L23:
	;
	v59 = int32(0)
	goto L24
L24:
	;
	if v56 != int32(2147483647) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v63 = v59
	goto L27
L26:
	;
	v63 = int32(0)
	goto L27
L27:
	;
	v65 = base.AtomicRmwCmpxchg32(m, v40, int32(0), v51, v63)
	if v65 != v51 {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	goto L19
L30:
	;
	v67 = int32(0)
	if base.B2i32(v50 == v67)&base.B2i32(v67 <= v51) != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	F___wasilibc_futex_wake_wasix(m, v40, v56)
	mBase = m.M
	goto L29
L32:
	;
	m.G0 = v5 + int32(16)
	return
}
func F__ZL25row_mysql_get_table_errorP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v10 != 0 {
		v11 = int32(37)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
		if v12 == int32(0) {
			v46 = v11
			m.G0 = v8 + int32(16)
			return v46
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
			if v15 == int32(2) {
				v46 = v11
				m.G0 = v8 + int32(16)
				return v46
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
				v19 = F__Z24innodb_decryption_failedP3THDP12dict_table_t(m, v18, l1)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v46 = v19
					m.G0 = v8 + int32(16)
					return v46
				}
			}
		}
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v24 = int32(47)
		v25 = F___strchrnul(m, v23, v24)
		mBase = m.M
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
		if v27 == v24 {
			v31 = v25
		} else {
			v31 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v23
		if v31 != 0 {
			v35 = v31 - v23
		} else {
			v35 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v35
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v23 + v35 + int32(1)
		F__Z15sql_print_errorPKcz(m, int32(8745790), v8)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return int32(0)
		} else {
			v46 = int32(41)
			m.G0 = v8 + int32(16)
			return v46
		}
	}
}
func F__ZL25scheduler_wait_sync_beginv(m *base.Module) {
	var v4 int32
	_ = v4
	F_thd_wait_begin(m, int32(0), int32(10))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F__ZL25server_mpvio_write_packetP13st_plugin_vioPKhi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 float64
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v115 int64
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int64
	_ = v136
	var v137 int32
	_ = v137
	var v143 int64
	_ = v143
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int64
	_ = v220
	var v222 int64
	_ = v222
	var v226 int64
	_ = v226
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v296 int64
	_ = v296
	var v298 int64
	_ = v298
	var v302 int64
	_ = v302
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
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
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1096, 4))) = v4
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4)))
	if v18 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v354 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4))) = v354
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1092, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 4))) = int32(8951523)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4))) = v360 + v354
	m.G0 = v14 - int32(-64)
	return v346
L2:
	;
	v21 = m.G0
	v23 = v21 - int32(32)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v30 = v23 - (l2+int32(141))&int32(-16)
	m.G0 = v30
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395796, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v33)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 572, 1))))
	if v37 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v209 = v207 + int32(576)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4)))
	if v210 == int32(2) {
		goto L61
	} else {
		goto L62
	}
L5:
	;
	v38 = int64(264165652478)
	goto L7
L6:
	;
	v38 = int64(264174041086)
	goto L7
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 7192, 8))) = v38
	if l2 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L32
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v43 = F_memdup_root(m, v42, l1, l2)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v60 = v25 + int32(10412)
	goto L24
L12:
	;
	return int32(0)
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1108, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1104, 4))) = v43
	if base.Ui32(int32(19)) < base.Ui32(l2) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v83 = l1
	v84 = l2
	goto L8
L15:
	;
	goto L16
L16:
	;
	if l2 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	base.MemoryCopy(m, v23, l1, l2)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v52 = int32(20)
	v54 = v52 - l2
	if v54 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	base.MemoryFill(m, l2+v23, int32(0), v54)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v83 = v23
	v84 = v52
	goto L8
L23:
	;
	v83 = v60
	v84 = int32(20)
	goto L8
L24:
	;
	v66 = v60
	goto L27
L26:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v81)
	goto L23
L27:
	;
	v68 = F_my_rnd(m, v25+int32(1776))
	mBase = m.M
	v73 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(v68, float64(94)), float64(33)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v73)
	v76 = v66 + int32(1)
	if base.Ui32(v76) < base.Ui32(v25+int32(10432)) {
		v66 = v76
		goto L27
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	goto L28
L30:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 10312, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 1, 4))) = uint32(v109)
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 13, 1))) = uint8(v112)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 5, 8))) = v111
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 7192, 8)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 14, 2))) = uint16(v115)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if base.Ui32(int32(256)) <= base.Ui32(v119) {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	goto L30
L32:
	;
	v90 = v30 + int32(1)
	v91 = int32(27400512)
	v92 = int32(60)
	goto L33
L33:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v94)
	if v94 == int32(0) {
		v104 = v90
		goto L31
	} else {
		goto L35
	}
L34:
	;
	v104 = v99
	goto L31
L35:
	;
	v98 = int32(1)
	v99 = v90 + v98
	v103 = v92 - v98
	if v103 != 0 {
		v90 = v99
		v91 = v91 + v98
		v92 = v103
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4)))
	v125 = F_get_charset_by_csname(m, v122, int32(32), int32(16))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L12
	} else {
		goto L40
	}
L38:
	;
	v131 = v119
	goto L39
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 1))) = uint8(v131)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 10340, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 17, 2))) = uint16(v134)
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 7192, 8)))
	v137 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 22, 4))) = v137
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 21, 1))) = uint8(v84)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 26, 2))) = uint16(v137)
	v143 = int64(base.Ui64(v136) >> (uint(int64(16)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 19, 2))) = uint16(v143)
	v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 7196, 4))))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4))) = uint32(v145)
	v148 = v104 + int32(32)
	v150 = v84 - int32(8)
	if v150 != 0 {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	if v125 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v128 = v125
	goto L43
L42:
	;
	v128 = int32(18519836)
	goto L43
L43:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v131 = v129
	goto L39
L44:
	;
	base.MemoryCopy(m, v148, v83+int32(8), v150)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v154 = v150 + v148
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4)))
	v159 = F_strlen(m, v158)
	mBase = m.M
	if v159 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v185 = int32(1)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v192 = F_my_net_write(m, v186+int32(576), v30, v181-v30+v185)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L12
	} else {
		goto L56
	}
L48:
	;
	goto L47
L49:
	;
	v161 = v154
	v162 = v158
	v163 = v159
	goto L52
L50:
	;
	v175 = v154
	goto L51
L51:
	;
	v179 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))) = uint8(v179)
	v181 = v175
	goto L48
L52:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v165)
	if v165 == int32(0) {
		v181 = v161
		goto L48
	} else {
		goto L54
	}
L53:
	;
	v175 = v170
	goto L51
L54:
	;
	v169 = int32(1)
	v170 = v161 + v169
	v174 = v163 - v169
	if v174 != 0 {
		v161 = v170
		v162 = v162 + v169
		v163 = v174
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	if v192 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v199 = F_net_flush(m, v196+int32(576))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L12
	} else {
		goto L60
	}
L58:
	;
	v203 = v185
	goto L59
L59:
	;
	m.G0 = v23 + int32(32)
	v346 = v203
	goto L1
L60:
	;
	v203 = base.B2i32(v199 != int32(0))
	goto L59
L61:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	if v216 != int32(8660380) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v343 = F_net_write_command(m, v209, int32(1), int32(8951523), int32(0), l1, l2)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L12
	} else {
		goto L88
	}
L64:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559776, 0, 4)))
	if v216 != v293 {
		goto L81
	} else {
		goto L82
	}
L65:
	;
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 8)))
	v222 = int64(32)
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559776, 0, 8)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
	v235 = m.T0[v234].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v220), base.I32_wrap_i64(int64(base.Ui64(v220)>>(uint(v222)%64))), base.I32_wrap_i64(v226), base.I32_wrap_i64(int64(base.Ui64(v226)>>(uint(v222)%64))), int32(0))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L12
	} else {
		goto L66
	}
L66:
	;
	if v235 != 0 {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395739, 0, 1))))
	if v238 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 7193, 1))))
	if v240&int32(2) != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	v282 = int32(1)
	v285 = F_my_net_write(m, v209, int32(18559784), v282)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L12
	} else {
		goto L78
	}
L71:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 7160, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v245
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v244
	F_my_error(m, int32(1275), int32(0), v12+int32(-32))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L12
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v269 = int32(0)
	F_my_error(m, int32(1251), v269, v269)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L12
	} else {
		goto L76
	}
L74:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 2516, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 1100, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 7160, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 4, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 1688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v258
	F__Z17general_log_printP3THD19enum_server_commandPKcz(m, v239, int32(11), v256, v12+int32(-48))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L12
	} else {
		goto L75
	}
L75:
	;
	v346 = int32(1)
	goto L1
L76:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 2516, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 1004, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v275
	F__Z17general_log_printP3THD19enum_server_commandPKcz(m, v239, int32(11), int32(8519065), v14)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L12
	} else {
		goto L77
	}
L77:
	;
	v346 = int32(1)
	goto L1
L78:
	;
	if v285 != 0 {
		v346 = v282
		goto L1
	} else {
		goto L79
	}
L79:
	;
	v287 = F_net_flush(m, v209)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L12
	} else {
		goto L80
	}
L80:
	;
	v346 = base.B2i32(v287 != int32(0))
	goto L1
L81:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18559784, 0, 1))))
	v333 = F_strlen(m, v216)
	mBase = m.M
	v336 = F_net_write_command(m, v209, v332, v216, v333+int32(1), l1, l2)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L12
	} else {
		goto L87
	}
L82:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 8)))
	v298 = int64(32)
	v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16768928, 0, 8)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 4, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v296), base.I32_wrap_i64(int64(base.Ui64(v296)>>(uint(v298)%64))), base.I32_wrap_i64(v302), base.I32_wrap_i64(int64(base.Ui64(v302)>>(uint(v298)%64))), int32(0))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L12
	} else {
		goto L83
	}
L83:
	;
	if v311 != 0 {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v314 = int32(0)
	F_my_error(m, int32(1251), v314, v314)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L12
	} else {
		goto L85
	}
L85:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 2516, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 1004, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v321
	F__Z17general_log_printP3THD19enum_server_commandPKcz(m, v318, int32(11), int32(8519065), v12+int32(-16))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L12
	} else {
		goto L86
	}
L86:
	;
	v346 = int32(1)
	goto L1
L87:
	;
	v346 = base.B2i32(v336 != int32(0))
	goto L1
L88:
	;
	v346 = v343
	goto L1
}

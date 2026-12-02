package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z13binlog_commitP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int64
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(528)
	m.G0 = v14
	if l1 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	v24 = base.B2i32(v19&int32(24) == int32(0))
	goto L3
L2:
	;
	v24 = int32(1)
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v26<<(uint(int32(5))%32))), 7552, 4)))
	goto L5
L4:
	;
	m.G0 = v14 + int32(528)
	return v330
L5:
	;
	if v30 == int32(0) {
		v330 = v4
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1909, 1))))
	if v33&int32(8) != 0 {
		v330 = v4
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18548004, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v39, int64(32))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 232, 4)))
	if v43 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 496, 4)))
	if v64 != 0 {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 264, 4))))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
	if v46 == v47+base.I64_extend_i32_s(v48-v49) {
		v63 = v4
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v59 = F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr(m, l0, l1, v30)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 236, 1))))
	if v54&int32(10) == int32(0) {
		v63 = v4
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	return int32(0)
L15:
	;
	v63 = v59
	goto L8
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v36
	v330 = v322
	goto L4
L17:
	;
	if v24^int32(1)|v63 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L18:
	;
	v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 528, 4))))
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 272, 8)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 312, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 304, 4)))
	if v65 != v66+base.I64_extend_i32_s(v67-v68) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 500, 1))))
	if v73&int32(10) != 0 {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(40))), 0, 4)))
	if v79 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L21
L23:
	;
	v100 = v30 + int32(272)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(40))), 0, 4)))
	if v104 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L24:
	;
	if v84 != int32(2) {
		goto L23
	} else {
		goto L28
	}
L25:
	;
	v84 = int32(4)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	v84 = v83
	goto L24
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v91 = l0 + v88<<(uint(int32(5))%32)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 7572, 4)))
	if v92 == int32(0) {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 7576, 1))))
	if v95&int32(1) != 0 {
		goto L17
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	v141 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1225, 2))) = uint16(v141)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1213, 2))) = uint16(v141)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1192, 8))) = int64(0)
	v322 = v140
	goto L16
L32:
	;
	F__ZN17binlog_cache_data5resetEv(m, v100)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L14
	} else {
		goto L44
	}
L33:
	;
	if v109 == int32(2) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v109 = int32(4)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4)))
	v109 = v108
	goto L33
L37:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v113 == int32(0) {
		v135 = v63
		goto L32
	} else {
		goto L40
	}
L38:
	;
	v118 = v63
	goto L39
L39:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v120 == int32(0) {
		v135 = v118
		goto L32
	} else {
		goto L42
	}
L40:
	;
	v116 = F__ZL25binlog_engine_xa_rollbackP3THDP17binlog_cache_mngr(m, l0, v30)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L14
	} else {
		goto L41
	}
L41:
	;
	v118 = v116
	goto L39
L42:
	;
	F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v100)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L14
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1208, 4))) = v30 + int32(1204)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1200, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 680, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 372, 4))) = int32(9368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 308, 4))) = v30
	v140 = v118
	goto L31
L44:
	;
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 680, 1))) = uint8(v138)
	v140 = v135
	goto L31
L45:
	;
	if l1 != 0 {
		v322 = v314
		goto L16
	} else {
		goto L97
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = int32(16752132)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 72, 4)))
	if v237 != 0 {
		goto L73
	} else {
		goto L74
	}
L47:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 4)))
	if v156 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v228 == int32(0) {
		v314 = v63
		goto L45
	} else {
		goto L71
	}
L50:
	;
	base.MemoryFill(m, v14+int32(224), int32(0), int32(291))
	v168 = int32(21577)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 228, 2))) = uint16(v168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 224, 4))) = int32(1296912195)
	v172 = int32(6)
	if v154 != int32(106) {
		v203 = v153
		v205 = v172
		goto L54
	} else {
		goto L55
	}
L51:
	;
	if v154 != int32(105) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v161 = F__ZL30binlog_commit_flush_xa_prepareP3THDbP17binlog_cache_mngr(m, l0, l1, v30)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L14
	} else {
		goto L53
	}
L53:
	;
	v314 = v161
	goto L45
L54:
	;
	goto L62
L55:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4092, 4)))
	if v175 == int32(3) {
		v203 = v153
		v205 = v172
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(40))), 0, 4)))
	v184 = v182 + int32(12)
	goto L57
L57:
	;
	if v179 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 480, 1))) = uint8(v185)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 456, 4))) = v184
	v203 = v184
	v205 = v172
	goto L54
L59:
	;
	goto L60
L60:
	;
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8925326, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 232, 2))) = uint16(v189)
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8925318, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 224, 8))) = v192
	v198 = F__ZN11event_xid_t9serializeEPcm(m, v184, v14+int32(224)|int32(10))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L14
	} else {
		goto L61
	}
L61:
	;
	v200 = F_strlen(m, v198)
	mBase = m.M
	v203 = v184
	v205 = v200 + int32(10)
	goto L54
L62:
	;
	goto L65
L64:
	;
	v221 = int32(m.ExcTag)
	v222 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v225 = F__ZN15Query_log_eventD2Ev(m, v220)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L14
	} else {
		goto L70
	}
L65:
	;
	v210 = int32(1)
	v214 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v14+int32(8), l0, v14+int32(224), v205, v210, v210, v210, int32(0))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v218 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, v30, v214, l1, int32(0), int32(1), l2)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		v220 = v214
		goto L64
	} else {
		goto L69
	}
L67:
	;
	v220 = v203
	goto L64
L68:
	;
	goto L66
L69:
	;
	goto L46
L70:
	;
	{
		m.ExcTag = uint32(v221)
		m.ExcVals[0] = uint64(v222)
		m.ExcPending = 1
	}
	goto L14
L71:
	;
	v231 = int32(1)
	v233 = F__ZN3THD31binlog_flush_pending_rows_eventEbb(m, l0, v231, v231)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L14
	} else {
		goto L72
	}
L72:
	;
	v314 = v63
	goto L45
L73:
	;
	goto L76
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = int32(16749940)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
	if v248 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L76:
	;
	F_my_free(m, v237)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L75
L78:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L14
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1224, 1))))
	if v264 != int32(1) {
		v314 = v218
		goto L45
	} else {
		goto L89
	}
L82:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 42, 1))))
	if v251&int32(1) == int32(0) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	goto L84
L84:
	;
	F_my_free(m, v248)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L81
L86:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L14
	} else {
		goto L88
	}
L87:
	;
	goto L85
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1232, 1))))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1228, 4)))
	v272 = (v268 + int32(3)) & int32(2147483647)
	switch v272 - int32(1) {
	case 0:
		goto L90
	case 1:
		goto L92
	default:
		goto L91
	}
L90:
	;
	v310 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1224, 1))) = uint8(v310)
	v314 = v267
	goto L45
L91:
	;
	F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v272-int32(3), int32(1))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L14
	} else {
		goto L96
	}
L92:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v276<<(uint(int32(5))%32))), 7552, 4)))
	goto L93
L93:
	;
	if v280 == int32(0) {
		goto L90
	} else {
		goto L94
	}
L94:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 560, 8))) = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 548, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 544, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 536, 8))) = int64(85899345921)
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395832, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 556, 4))) = v292
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 224, 4)))
	m.T0[v300].(func(*base.Module, int32, int32))(m, v280+int32(536), v280+int32(448))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L14
	} else {
		goto L95
	}
L95:
	;
	goto L90
L96:
	;
	goto L90
L97:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 488, 8))) = int64(-1)
	v322 = v314
	goto L16
}
func F__Z13buf_is_zeroesN3st_4spanIKhEE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = int32(0)
	if v5 == v6 {
		v30 = v6
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return base.B2i32(v30 == int32(0))
L2:
	;
	goto L1
L3:
	;
	v11 = v2
	v12 = v4
	v13 = v5
	goto L4
L4:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v17 == v18 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v30 = v17 - v18
	goto L2
L6:
	;
	v20 = int32(1)
	v25 = v13 - v20
	if v25 != 0 {
		v11 = v11 + v20
		v12 = v12 + v20
		v13 = v25
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v30 = v6
	goto L2
}
func F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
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
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	v1 = l0
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l1 != 0 {
		v15 = l1
	} else {
		v15 = v11 + int32(12)
	}
	v18 = base.I32_wrap_i64(int64(base.Ui64(v1) >> (uint(int64(32)) % 64)))
	v19 = F__ZN11fil_space_t3getEj(m, v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		m.ExcPending = 0
		m.G0 = v11
		F__ZSt9terminatev(m)
		mBase = m.M
		v75 = m.ExcPending
		if v75 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v19 == int32(0) {
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = uint32(v1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F__Z21sql_print_informationPKcz(m, int32(8659426), v11)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(40)
				v95 = int32(0)
				m.G0 = v11 + int32(16)
				return v95
			}
		} else {
			v31 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v31
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 192, 4)))
			if v34&int32(16) != 0 {
				v49 = v31
				v52 = F___pthread_mutex_lock(m, int32(18740096))
				mBase = m.M
				v54 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(1))
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v54
					v58 = F___pthread_mutex_unlock(m, int32(18740096))
					mBase = m.M
					v59 = v49
					v61 = m.G1
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
					v78 = F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m, v1, v59, v15, l2, v19, v11+int32(8), v64)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						if v80 == int32(0) {
							v95 = v78
							m.G0 = v11 + int32(16)
							return v95
						} else {
							v84 = F___pthread_mutex_lock(m, int32(18740096))
							mBase = m.M
							F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v80)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v88 = F___pthread_mutex_unlock(m, int32(18740096))
								mBase = m.M
								v95 = v78
								m.G0 = v11 + int32(16)
								return v95
							}
						}
					}
				}
			} else {
				v40 = int32(base.Ui32(v34)>>(uint(int32(1))%32)) & int32(7)
				if v40 == int32(0) {
					v49 = v31
					v52 = F___pthread_mutex_lock(m, int32(18740096))
					mBase = m.M
					v54 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(1))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v54
						v58 = F___pthread_mutex_unlock(m, int32(18740096))
						mBase = m.M
						v59 = v49
						v61 = m.G1
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
						v78 = F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m, v1, v59, v15, l2, v19, v11+int32(8), v64)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							if v80 == int32(0) {
								v95 = v78
								m.G0 = v11 + int32(16)
								return v95
							} else {
								v84 = F___pthread_mutex_lock(m, int32(18740096))
								mBase = m.M
								F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v80)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v88 = F___pthread_mutex_unlock(m, int32(18740096))
									mBase = m.M
									v95 = v78
									m.G0 = v11 + int32(16)
									return v95
								}
							}
						}
					}
				} else {
					v44 = int32(512) << (uint(v40) % 32)
					if l3 == int32(0) {
						v59 = v44
						v61 = m.G1
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
						v78 = F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m, v1, v59, v15, l2, v19, v11+int32(8), v64)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							if v80 == int32(0) {
								v95 = v78
								m.G0 = v11 + int32(16)
								return v95
							} else {
								v84 = F___pthread_mutex_lock(m, int32(18740096))
								mBase = m.M
								F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v80)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v88 = F___pthread_mutex_unlock(m, int32(18740096))
									mBase = m.M
									v95 = v78
									m.G0 = v11 + int32(16)
									return v95
								}
							}
						}
					} else {
						v49 = v44 | int32(1)
						v52 = F___pthread_mutex_lock(m, int32(18740096))
						mBase = m.M
						v54 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(1))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v54
							v58 = F___pthread_mutex_unlock(m, int32(18740096))
							mBase = m.M
							v59 = v49
							v61 = m.G1
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
							v78 = F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m, v1, v59, v15, l2, v19, v11+int32(8), v64)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								if v80 == int32(0) {
									v95 = v78
									m.G0 = v11 + int32(16)
									return v95
								} else {
									v84 = F___pthread_mutex_lock(m, int32(18740096))
									mBase = m.M
									F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v80)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v88 = F___pthread_mutex_unlock(m, int32(18740096))
										mBase = m.M
										v95 = v78
										m.G0 = v11 + int32(16)
										return v95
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
func F__Z13fil_space_getj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v2 = int32(0)
	goto L1
L1:
	;
	v7 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v12 = base.I32_rem_u_s(l0, v11)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v12<<(uint(int32(2))%32))), 0, 4)))
	if v16 == int32(0) {
		v30 = v2
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v30
L4:
	;
	v33 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L2
L5:
	;
	v20 = v16
	goto L6
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(32))), 0, 4)))
	if l0 == v25 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v30 = v2
	goto L4
L8:
	;
	v30 = v20
	goto L4
L9:
	;
	goto L10
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	if v27 != 0 {
		v20 = v27
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
}
func F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	v6 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v6)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(int32(-3)) < base.Ui32(v21-int32(7)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v219
L2:
	;
	if v176 != 0 {
		v219 = v176
		goto L1
	} else {
		goto L66
	}
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v27 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8723788), int32(8701920), int32(530))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L17
	} else {
		goto L65
	}
L6:
	;
	v32 = base.B2i32(l0 == int32(7)) ^ base.B2i32(l0 == int32(8))
	v34 = v27
	v38 = l0
	v42 = v6
	v45 = v6
	goto L10
L7:
	;
	goto L8
L8:
	;
	v167 = F__Z18trx_is_interruptedPK5trx_t(m, v26)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L17
	} else {
		goto L61
	}
L9:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8747594), int32(8701920), int32(601))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L17
	} else {
		goto L60
	}
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	switch v47 {
	case 0:
		goto L14
	default:
		goto L13
	case 5:
		goto L15
	}
L11:
	;
	v123 = F__Z18trx_is_interruptedPK5trx_t(m, v26)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L17
	} else {
		goto L45
	}
L12:
	;
	if v114 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L13:
	;
	v70 = int32(0)
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 1))))
	if v71 != 0 {
		v113 = v38
		v114 = v70
		v115 = v42
		v116 = v45
		goto L12
	} else {
		goto L22
	}
L14:
	;
	v60 = int32(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	switch v61 - int32(1) {
	case 0:
		goto L20
	case 1:
		goto L21
	default:
		v113 = v61
		v114 = v60
		v115 = v34
		v116 = v45
		goto L12
	}
L15:
	;
	if v32 != 0 {
		v113 = v38
		v114 = int32(0)
		v115 = v42
		v116 = v45
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v51 = F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb(m, v38, v34, l2, l3, v17+int32(15))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))))
	if v55 != int32(1) {
		v113 = v38
		v114 = v51
		v115 = v42
		v116 = v45
		goto L12
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v38
	v113 = v38
	v114 = v51
	v115 = v42
	v116 = int32(1)
	goto L12
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = int32(7)
	v113 = int32(1)
	v114 = v60
	v115 = v34
	v116 = v45
	goto L12
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = int32(8)
	v113 = int32(2)
	v114 = v60
	v115 = v34
	v116 = v45
	goto L12
L22:
	;
	if v38 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v83 = int32(1)
	if base.Ui32(v38-v83) <= base.Ui32(v83) {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	if v42 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
	if v76 == v38 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	if base.Ui32(v76-int32(9)) <= base.Ui32(int32(-3)) {
		goto L9
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	v87 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v87)
	v113 = v38
	v114 = v70
	v115 = v42
	v116 = v45
	goto L12
L29:
	;
	goto L30
L30:
	;
	if l0 != int32(8) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if l0 != int32(7) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	if v38 != int32(8) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v94 = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, int32(2), v34, l3)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L17
	} else {
		goto L34
	}
L34:
	;
	v96 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 1))) = uint8(v96)
	v113 = int32(8)
	v114 = v94
	v115 = v42
	v116 = v45
	goto L12
L35:
	;
	if v32 != 0 {
		v113 = v38
		v114 = v70
		v115 = v42
		v116 = v45
		goto L12
	} else {
		goto L39
	}
L36:
	;
	if v38 != int32(7) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v104 = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, int32(1), v34, l3)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L17
	} else {
		goto L38
	}
L38:
	;
	v106 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 1))) = uint8(v106)
	v113 = int32(7)
	v114 = v104
	v115 = v42
	v116 = v45
	goto L12
L39:
	;
	v109 = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, v38, v34, l3)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L17
	} else {
		goto L40
	}
L40:
	;
	v111 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 1))) = uint8(v111)
	v113 = v38
	v114 = v109
	v115 = v42
	v116 = v45
	goto L12
L41:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4)))
	if v120 != 0 {
		v34 = v120
		v38 = v113
		v42 = v115
		v45 = v116
		goto L10
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L11
L44:
	;
	goto L43
L45:
	;
	if v123 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v125 = int32(12)
	goto L48
L47:
	;
	v125 = v114
	goto L48
L48:
	;
	if v123 != 0 {
		v219 = v125
		goto L1
	} else {
		goto L49
	}
L49:
	;
	if v116 == int32(0) {
		v219 = v125
		goto L1
	} else {
		goto L50
	}
L50:
	;
	if v114 != 0 {
		v176 = v114
		goto L2
	} else {
		goto L51
	}
L51:
	;
	v134 = v27
	goto L52
L52:
	;
	v142 = int32(0)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v143 != int32(5) {
		v154 = v142
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v176 = v154
	goto L2
L54:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 4)))
	if v155 == int32(0) {
		v176 = v154
		goto L2
	} else {
		goto L58
	}
L55:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 20, 4)))
	if v146 == int32(1) {
		v154 = v142
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v152 = F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb(m, int32(8), v134, l2, l3, v17+int32(15))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L17
	} else {
		goto L57
	}
L57:
	;
	v154 = v152
	goto L54
L58:
	;
	if v154 == int32(0) {
		v134 = v155
		goto L52
	} else {
		goto L59
	}
L59:
	;
	goto L53
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	if v167 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v169 = int32(12)
	goto L64
L63:
	;
	v169 = int32(0)
	goto L64
L64:
	;
	v219 = v169
	goto L1
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v197 = v27
	goto L67
L67:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	if v204 == int32(5) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v219 = v212
	goto L1
L69:
	;
	v210 = F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb(m, int32(7), v197, l2, l3, v17+int32(15))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L17
	} else {
		goto L72
	}
L70:
	;
	v212 = int32(0)
	goto L71
L71:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 32, 4)))
	if v213 == int32(0) {
		v219 = v212
		goto L1
	} else {
		goto L73
	}
L72:
	;
	v212 = v210
	goto L71
L73:
	;
	if v212 == int32(0) {
		v197 = v213
		goto L67
	} else {
		goto L74
	}
L74:
	;
	goto L68
}
func F__Z13get_lock_dataP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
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
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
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
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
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
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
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
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	v5 = int32(0)
	if l2 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v189 = v176 << (uint(int32(3)) % 32)
	v190 = int32(2)
	v194 = v189 + v177<<(uint(v190)%32) + int32(20)
	if l3&v190 != 0 {
		goto L46
	} else {
		goto L47
	}
L2:
	;
	v176 = v5
	v177 = v5
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l3&int32(4) != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v26 = l1
	v27 = v5
	v28 = v5
	v30 = l2
	goto L8
L6:
	;
	goto L7
L7:
	;
	if l2 != int32(1) {
		goto L19
	} else {
		goto L20
	}
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 552, 4)))
	if v41 != int32(2) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v176 = v57
	v177 = v58
	goto L1
L10:
	;
	v63 = v30 - int32(1)
	if v63 != 0 {
		v26 = v26 + int32(4)
		v27 = v57
		v28 = v58
		v30 = v63
		goto L8
	} else {
		goto L18
	}
L11:
	;
	v45 = v41
	goto L13
L12:
	;
	v45 = int32(0)
	goto L13
L13:
	;
	if v45 != 0 {
		v57 = v27
		v58 = v28
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 752, 4)))
	if v46 != 0 {
		v57 = v27
		v58 = v28
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 512, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v49)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	v57 = v52 + v27
	v58 = v28 + int32(1)
	goto L10
L18:
	;
	goto L9
L19:
	;
	v74 = l1
	v75 = v5
	v76 = v5
	v78 = v5
	goto L22
L20:
	;
	v141 = v5
	v142 = v5
	v144 = v5
	goto L21
L21:
	;
	v153 = int32(2)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v144<<(uint(v153)%32))), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 552, 4)))
	if v158 != v153 {
		goto L40
	} else {
		goto L41
	}
L22:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 552, 4)))
	if v89 != int32(2) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if l2&int32(1) == int32(0) {
		v176 = v126
		v177 = v127
		goto L1
	} else {
		goto L39
	}
L24:
	;
	v93 = v89
	goto L26
L25:
	;
	v93 = int32(0)
	goto L26
L26:
	;
	if v93 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 512, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v98)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L16
	} else {
		goto L30
	}
L28:
	;
	v104 = v75
	v105 = v76
	goto L29
L29:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 552, 4)))
	if v111 != int32(2) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v104 = v101 + v75
	v105 = v76 + int32(1)
	goto L29
L31:
	;
	v115 = v111
	goto L33
L32:
	;
	v115 = int32(0)
	goto L33
L33:
	;
	if v115 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 512, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, v120)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L16
	} else {
		goto L37
	}
L35:
	;
	v126 = v104
	v127 = v105
	goto L36
L36:
	;
	v132 = v78 + int32(2)
	if l2&int32(-2) != v132 {
		v74 = v74 + int32(8)
		v75 = v126
		v76 = v127
		v78 = v132
		goto L22
	} else {
		goto L38
	}
L37:
	;
	v126 = v123 + v104
	v127 = v105 + int32(1)
	goto L36
L38:
	;
	goto L23
L39:
	;
	v141 = v126
	v142 = v127
	v144 = v132
	goto L21
L40:
	;
	v162 = v158
	goto L42
L41:
	;
	v162 = int32(0)
	goto L42
L42:
	;
	if v162 != 0 {
		v176 = v141
		v177 = v142
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 512, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32) int32)(m, v165)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L16
	} else {
		goto L44
	}
L44:
	;
	v176 = v168 + v141
	v177 = v142 + int32(1)
	goto L1
L45:
	;
	if v206 != 0 {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v198 = F_alloc_root(m, v197, v194)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L16
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412532, 0, 4)))
	v203 = F_my_malloc(m, v194, int32(0))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L16
	} else {
		goto L50
	}
L49:
	;
	v206 = v198
	goto L45
L50:
	;
	v206 = v203
	goto L45
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 16, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v177
	v210 = v206 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4))) = v210
	v212 = v189 + v210
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v212
	if l2 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	return v206
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 12, 4))) = (v373 - v210) >> (uint(int32(2)) % 32)
	goto L53
L55:
	;
	v373 = v210
	goto L54
L56:
	;
	goto L57
L57:
	;
	v217 = l3 & int32(1)
	v224 = v212
	v225 = v210
	v231 = int32(0)
	goto L58
L58:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v231<<(uint(int32(2))%32))), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 552, 4)))
	switch v243 {
	case 0, 2:
		goto L61
	default:
		v352 = v224
		v353 = v225
		goto L60
	}
L59:
	;
	v373 = v353
	goto L54
L60:
	;
	v367 = v231 + int32(1)
	if v367 != l2 {
		v224 = v352
		v225 = v353
		v231 = v367
		goto L58
	} else {
		goto L96
	}
L61:
	;
	if l3&int32(4) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 752, 4)))
	if v244 != 0 {
		v352 = v224
		v353 = v225
		goto L60
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 552, 4)))
	if v217 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L64
L66:
	;
	v248 = v246
	goto L68
L67:
	;
	v248 = int32(-1)
	goto L68
L68:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 516, 4)))
	v251 = m.T0[v250].(func(*base.Module, int32, int32, int32, int32) int32)(m, v245, l0, v225, v248)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L16
	} else {
		goto L69
	}
L69:
	;
	if v217 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v254 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 456, 4))) = (v251 - v225) >> (uint(v254) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 452, 4))) = (v225 - v210) >> (uint(v254) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 448, 4))) = (v224 - v212) >> (uint(v254) % 32)
	goto L72
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = v241
	v267 = v224 + int32(4)
	if v251 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v352 = v267
	v353 = int32(0)
	goto L60
L74:
	;
	goto L75
L75:
	;
	if v225 != v251 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v273 = v241 + int32(168)
	v278 = v225
	goto L79
L77:
	;
	goto L78
L78:
	;
	v352 = v267
	v353 = v251
	goto L60
L79:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 24, 4))) = v241
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 1132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 28, 4))) = v295
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 168, 4)))
	if v297 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L78
L81:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 108, 4))) = v321
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 36, 4))) = v327
	v330 = v278 + int32(4)
	if v330 != v251 {
		v278 = v330
		goto L79
	} else {
		goto L95
	}
L82:
	;
	v321 = int32(8951523)
	goto L81
L83:
	;
	goto L84
L84:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 172, 4)))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 184, 1))))
	if v302 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v301)), 0, 1))))
	if v306 == int32(0) {
		v321 = v297
		goto L81
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 176, 4)))
	if base.Ui32(v309) <= base.Ui32(v301) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L87
L89:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v321 = v320
	goto L81
L90:
	;
	v313 = F__ZN13Binary_string11realloc_rawEm(m, v273, v301+int32(1))
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L16
	} else {
		goto L93
	}
L91:
	;
	v316 = v297
	goto L92
L92:
	;
	v318 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316+v301)), 0, 1))) = uint8(v318)
	goto L89
L93:
	;
	if v313 != 0 {
		goto L89
	} else {
		goto L94
	}
L94:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v316 = v315
	goto L92
L95:
	;
	goto L80
L96:
	;
	goto L59
}
func F__Z13row_undo_stepP9que_thr_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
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
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int64
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v79 int64
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int32
	_ = v97
	var v106 int64
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int64
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int64
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v428 int64
	_ = v428
	var v431 int64
	_ = v431
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v495 int64
	_ = v495
	var v502 int32
	_ = v502
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v690 int64
	_ = v690
	var v694 int32
	_ = v694
	var v700 int32
	_ = v700
	var v701 int64
	_ = v701
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v713 int64
	_ = v713
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v755 int32
	_ = v755
	var v756 int64
	_ = v756
	var v760 int64
	_ = v760
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v771 int64
	_ = v771
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v820 int32
	_ = v820
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v848 int32
	_ = v848
	var v857 int64
	_ = v857
	var v860 int32
	_ = v860
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v877 int64
	_ = v877
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v891 int64
	_ = v891
	var v894 int32
	_ = v894
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v911 int64
	_ = v911
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1037 int32
	_ = v1037
	var v1044 int32
	_ = v1044
	var v1050 int32
	_ = v1050
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1065 int32
	_ = v1065
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1101 int32
	_ = v1101
	var v1106 int32
	_ = v1106
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1128 int32
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1157 int32
	_ = v1157
	var v1161 int32
	_ = v1161
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1188 int64
	_ = v1188
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1206 int32
	_ = v1206
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1220 int32
	_ = v1220
	var v1226 int32
	_ = v1226
	var v1239 int32
	_ = v1239
	var v1242 int32
	_ = v1242
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1264 int32
	_ = v1264
	var v1287 int32
	_ = v1287
	var v1289 int32
	_ = v1289
	var v1291 int64
	_ = v1291
	var v1295 int64
	_ = v1295
	var v1299 int64
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1361 int32
	_ = v1361
	var v1365 int32
	_ = v1365
	var v1380 int32
	_ = v1380
	var v1382 int32
	_ = v1382
	var v1385 int32
	_ = v1385
	var v1390 int32
	_ = v1390
	var v1407 int32
	_ = v1407
	var v1412 int32
	_ = v1412
	var v1415 int32
	_ = v1415
	var v1432 int32
	_ = v1432
	var v1435 int32
	_ = v1435
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1468 int32
	_ = v1468
	var v1470 int32
	_ = v1470
	var v1485 int32
	_ = v1485
	var v1487 int32
	_ = v1487
	var v1505 int32
	_ = v1505
	var v1508 int32
	_ = v1508
	var v1509 int64
	_ = v1509
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1526 int32
	_ = v1526
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1532 int32
	_ = v1532
	var v1535 int32
	_ = v1535
	var v1539 int32
	_ = v1539
	var v1541 int32
	_ = v1541
	var v1543 int32
	_ = v1543
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1558 int32
	_ = v1558
	var v1563 int32
	_ = v1563
	var v1564 int64
	_ = v1564
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1575 int32
	_ = v1575
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1583 int32
	_ = v1583
	var v1588 int32
	_ = v1588
	var v1598 int32
	_ = v1598
	var v1603 int32
	_ = v1603
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1628 int32
	_ = v1628
	var v1643 int32
	_ = v1643
	var v1654 int32
	_ = v1654
	var v1657 int32
	_ = v1657
	var v1660 int32
	_ = v1660
	var v1661 int32
	_ = v1661
	var v1665 int32
	_ = v1665
	var v1668 int32
	_ = v1668
	var v1676 int32
	_ = v1676
	var v1687 int32
	_ = v1687
	var v1689 int32
	_ = v1689
	var v1692 int32
	_ = v1692
	var v1695 int32
	_ = v1695
	var v1696 int32
	_ = v1696
	var v1698 int32
	_ = v1698
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1708 int32
	_ = v1708
	var v1710 int32
	_ = v1710
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1719 int32
	_ = v1719
	var v1724 int32
	_ = v1724
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1732 int32
	_ = v1732
	var v1736 int32
	_ = v1736
	var v1739 int64
	_ = v1739
	var v1741 int32
	_ = v1741
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1758 int32
	_ = v1758
	var v1761 int32
	_ = v1761
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1783 int32
	_ = v1783
	var v1788 int32
	_ = v1788
	var v1790 int32
	_ = v1790
	var v1792 int32
	_ = v1792
	var v1817 int32
	_ = v1817
	var v1819 int32
	_ = v1819
	var v1830 int32
	_ = v1830
	var v1833 int32
	_ = v1833
	var v1839 int32
	_ = v1839
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1851 int32
	_ = v1851
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1854 int32
	_ = v1854
	var v1857 int32
	_ = v1857
	var v1863 int32
	_ = v1863
	var v1865 int32
	_ = v1865
	var v1866 int32
	_ = v1866
	var v1875 int32
	_ = v1875
	v2 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(736)
	m.G0 = v19
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567744, 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	goto L2
L1:
	;
	m.G0 = v1875 + int32(736)
	return v1866
L2:
	;
	v24 = int32(40)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v24)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v24)), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1438, 1))))
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 8))) = v690
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1512, 8))) = v690
	F__ZN5mtr_tD2Ev(m, v113)
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L169
	} else {
		goto L171
	}
L4:
	;
	v700 = int32(m.ExcTag)
	v701 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	F__ZN5mtr_tD2Ev(m, v694)
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L169
	} else {
		goto L170
	}
L5:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 2, 1))))
	v485 = int32(15)
	v486 = v484 & v485
	if base.Ui32(v485) < base.Ui32(v486) {
		goto L124
	} else {
		goto L125
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1496, 4))) = v480
	v1866 = v475
	v1875 = v19
	goto L1
L7:
	;
	if v22 == v29 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744383, 0, 1))))
	if v32&int32(1) != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if v36 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v39 = int32(12)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v41 == int32(3) {
		v475 = v2
		v480 = v39
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if v22 == v29 {
		v475 = v2
		v480 = v39
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	goto L16
L14:
	;
	goto L15
L15:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1556, 4)))
	if v50 != 0 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	F__Z24trx_roll_report_progressv(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v694 = v2
	goto L4
L19:
	;
	goto L17
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1556, 4))) = int32(0)
	goto L23
L21:
	;
	goto L22
L22:
	;
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1544, 8)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1540, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1532, 4)))
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 1))) = uint8(v58)
	if v57 == v58 {
		v69 = v58
		goto L27
	} else {
		goto L28
	}
L23:
	;
	F__Z21trx_undo_try_truncateP5trx_t(m, v49)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	v694 = v2
	goto L4
L26:
	;
	goto L24
L27:
	;
	if v56 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L28:
	;
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 192, 8)))
	if v63 == int64(-1) {
		v69 = v58
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if base.Ui64(v55) <= base.Ui64(v63) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v68 = v57
	goto L32
L31:
	;
	v68 = int32(0)
	goto L32
L32:
	;
	v69 = v68
	goto L27
L33:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v471
	v475 = l0
	v480 = int32(0)
	goto L6
L34:
	;
	v96 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 184, 2))))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 160, 4)))
	v106 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 180, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8))) = v96 | (base.I64_extend_i32_u(int32(base.Ui32(v97-(v95+int32(18637568)))>>(uint(int32(7))%32)))<<(uint(int64(48))%64) | v106<<(uint(int64(16))%64))
	goto L48
L35:
	;
	v93 = v69
	v95 = int32(16832)
	goto L34
L36:
	;
	v88 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 1))) = uint8(v88)
	v93 = v56
	v95 = int32(448)
	goto L34
L37:
	;
	if v69 != 0 {
		goto L35
	} else {
		goto L43
	}
L38:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 192, 8)))
	if v73 == int64(-1) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if base.Ui64(v73) < base.Ui64(v55) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	if v69 == int32(0) {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 192, 8)))
	if base.Ui64(v79) < base.Ui64(v73) {
		goto L36
	} else {
		goto L42
	}
L42:
	;
	goto L35
L43:
	;
	goto L44
L44:
	;
	F__Z21trx_undo_try_truncateP5trx_t(m, v49)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v84 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1552, 1))) = uint8(v84)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1544, 8))) = int64(0)
	goto L33
L46:
	;
	v694 = v57
	goto L4
L47:
	;
	goto L45
L48:
	;
	v113 = v19 + int32(8)
	v114 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 688, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 160, 4))) = v114
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 12, 4))) = v49
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 20, 4))) = v19 + int32(40)
	v128 = v19 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 176, 4))) = v128
	v131 = v19 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 168, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 164, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 172, 4))) = v128
	goto L51
L49:
	;
	v135 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 688, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 160, 4))) = v135
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 2))) = uint16(v135)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v135
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 712, 4))) = v135
	v152 = v19 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 176, 4))) = v152
	v155 = v19 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 168, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 164, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 172, 4))) = v152
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 1))))
	v161 = v159 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 6, 1))) = uint8(v161)
	goto L52
L51:
	;
	goto L49
L52:
	;
	v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 180, 4))))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 160, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 32, 4))))
	v171 = int32(0)
	v174 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v163|v166<<(uint(int64(32))%64), int32(1), v171, int32(10), v113, v171)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		v694 = v113
		goto L4
	} else {
		goto L53
	}
L53:
	;
	if v174 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	F__ZN5mtr_tD2Ev(m, v113)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		v694 = v113
		goto L4
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v184 = base.AtomicLoad32_16u(m, v174, int32(30))
	if v184 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L33
L58:
	;
	v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 184, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 732, 4))) = v174
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 164, 4)))
	v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 172, 2))))
	v224 = F__Z21trx_undo_get_prev_recRP11buf_block_ttjtbP5mtr_t(m, v19+int32(732), v218, v222, v223, v113)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		v694 = v113
		goto L4
	} else {
		goto L69
	}
L59:
	;
	v189 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, v174, int32(30), v189)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v193 = base.AtomicLoad32_16u(m, v174, int32(178))
	if v193&int32(16) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	goto L58
L63:
	;
	v198 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
	if v198 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v200 = base.AtomicLoad32_16u(m, v174, int32(30))
	if v200 == int32(0) {
		goto L62
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v213 = base.AtomicRmwOr32_16u(m, v174, int32(178), int32(16))
	goto L62
L67:
	;
	v205 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	if base.Ui32((v205-v200)&int32(65535)) <= base.Ui32(v198) {
		goto L62
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	if v224 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 732, 4)))
	if v174 != v226 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v431 = int64(-1)
	goto L72
L72:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 192, 8))) = v431
	v435 = base.AtomicRmwAdd32(m, v174, int32(180), int32(1))
	F__ZN5mtr_t6commitEv(m, v113)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		v694 = v113
		goto L4
	} else {
		goto L118
	}
L73:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1556, 4))) = v228 + int32(1)
	goto L75
L74:
	;
	goto L75
L75:
	;
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 180, 4))) = uint32(v232)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 168, 4)))
	v235 = v224 - v234
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 184, 2))) = uint16(v235)
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 3, 1))))
	if v240 != int32(255) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v431 = v428
	goto L72
L77:
	;
	if base.I32_extend8_s(v240) < int32(0) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	v301 = v224 + int32(4)
	v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 1))))
	if int32(0) <= v302 {
		goto L93
	} else {
		goto L94
	}
L80:
	;
	if base.Ui32(v240) <= base.Ui32(int32(191)) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v298 = v240
	goto L82
L82:
	;
	v428 = base.I64_extend_i32_u(v298)
	goto L76
L83:
	;
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 3, 2))))
	v249 = int32(8)
	v428 = base.I64_extend_i32_u((v248<<(uint(v249)%32) | int32(base.Ui32(v248)>>(uint(v249)%32))) & int32(16383))
	goto L76
L84:
	;
	goto L85
L85:
	;
	if base.Ui32(v240) <= base.Ui32(int32(223)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(5))), 0, 1))))
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 3, 2))))
	v428 = base.I64_extend_i32_u(v261 | (v262<<(uint(int32(16))%32)|v262)&int32(2096896))
	goto L76
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v240) <= base.Ui32(int32(239)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 3, 4)))
	v274 = v272 & int32(-241)
	v280 = int32(8)
	v428 = base.I64_extend_i32_u(int32(base.Ui32((v272^base.I32_rotr(v274, int32(16)))&int32(-16711936))>>(uint(v280)%32)) ^ base.I32_rotr(v274, v280))
	goto L76
L90:
	;
	goto L91
L91:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	v292 = int32(8)
	v298 = int32(base.Ui32((v286^base.I32_rotr(v286, int32(16)))&int32(-16711936))>>(uint(v292)%32)) ^ base.I32_rotr(v286, v292)
	goto L82
L92:
	;
	v366 = v362 + v301
	v367 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
	if int32(0) <= v367 {
		goto L106
	} else {
		goto L107
	}
L93:
	;
	v360 = v302 & int32(255)
	v362 = int32(1)
	goto L92
L94:
	;
	goto L95
L95:
	;
	if base.Ui32(v302) <= base.Ui32(int32(-65)) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 2))))
	v311 = int32(8)
	v360 = (v310<<(uint(v311)%32) | int32(base.Ui32(v310)>>(uint(v311)%32))) & int32(16383)
	v362 = int32(2)
	goto L92
L97:
	;
	goto L98
L98:
	;
	if base.Ui32(v302) <= base.Ui32(int32(-33)) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(6))), 0, 1))))
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 2))))
	v360 = v323 | (v324<<(uint(int32(16))%32)|v324)&int32(2096896)
	v362 = int32(3)
	goto L92
L100:
	;
	goto L101
L101:
	;
	if base.Ui32(v302) <= base.Ui32(int32(-17)) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	v336 = v334 & int32(-241)
	v342 = int32(8)
	v360 = int32(base.Ui32((v334^base.I32_rotr(v336, int32(16)))&int32(-16711936))>>(uint(v342)%32)) ^ base.I32_rotr(v336, v342)
	v362 = int32(4)
	goto L92
L103:
	;
	goto L104
L104:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 5, 4)))
	v354 = int32(8)
	v360 = int32(base.Ui32((v348^base.I32_rotr(v348, int32(16)))&int32(-16711936))>>(uint(v354)%32)) ^ base.I32_rotr(v348, v354)
	v362 = int32(5)
	goto L92
L105:
	;
	v428 = base.I64_extend_i32_u(v360)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v421)
	goto L76
L106:
	;
	v421 = v367 & int32(255)
	goto L105
L107:
	;
	goto L108
L108:
	;
	if base.Ui32(v367) <= base.Ui32(int32(-65)) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v374 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 2))))
	v375 = int32(8)
	v421 = (v374<<(uint(v375)%32) | int32(base.Ui32(v374)>>(uint(v375)%32))) & int32(16383)
	goto L105
L110:
	;
	goto L111
L111:
	;
	if base.Ui32(v367) <= base.Ui32(int32(-33)) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+int32(2))), 0, 1))))
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 2))))
	v421 = v386 | (v387<<(uint(int32(16))%32)|v387)&int32(2096896)
	goto L105
L113:
	;
	goto L114
L114:
	;
	if base.Ui32(v367) <= base.Ui32(int32(-17)) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v398 = v396 & int32(-241)
	v404 = int32(8)
	v421 = int32(base.Ui32((v396^base.I32_rotr(v398, int32(16)))&int32(-16711936))>>(uint(v404)%32)) ^ base.I32_rotr(v398, v404)
	goto L105
L116:
	;
	goto L117
L117:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 1, 4)))
	v415 = int32(8)
	v421 = int32(base.Ui32((v409^base.I32_rotr(v409, int32(16)))&int32(-16711936))>>(uint(v415)%32)) ^ base.I32_rotr(v409, v415)
	goto L105
L118:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 168, 4)))
	v439 = v438 + v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = v439
	v441 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 2))))
	v442 = int32(8)
	v448 = (v441<<(uint(v442)%32) | int32(base.Ui32(v441)>>(uint(v442)%32))) & int32(65535)
	if base.Ui32(v218) < base.Ui32(v448) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v448) < base.Ui32(v451-int32(8)) {
		goto L5
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v457 = base.AtomicRmwSub32(m, v174, int32(180), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = int32(0)
	F__ZN5mtr_tD2Ev(m, v113)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		v694 = v113
		goto L4
	} else {
		goto L123
	}
L122:
	;
	goto L121
L123:
	;
	goto L33
L124:
	;
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 3, 1))))
	if v502 != int32(255) {
		goto L128
	} else {
		goto L129
	}
L125:
	;
	if int32(1)<<(uint(v486)%32)&int32(36352) == int32(0) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v495 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8))) = v495 | int64(36028797018963968)
	goto L124
L127:
	;
	goto L3
L128:
	;
	if base.I32_extend8_s(v502) < int32(0) {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	v563 = v439 + int32(4)
	v564 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 1))))
	if int32(0) <= v564 {
		goto L144
	} else {
		goto L145
	}
L131:
	;
	if base.Ui32(v502) <= base.Ui32(int32(191)) {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	v560 = v502
	goto L133
L133:
	;
	v690 = base.I64_extend_i32_u(v560)
	goto L127
L134:
	;
	v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 3, 2))))
	v511 = int32(8)
	v690 = base.I64_extend_i32_u((v510<<(uint(v511)%32) | int32(base.Ui32(v510)>>(uint(v511)%32))) & int32(16383))
	goto L127
L135:
	;
	goto L136
L136:
	;
	if base.Ui32(v502) <= base.Ui32(int32(223)) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439+int32(5))), 0, 1))))
	v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 3, 2))))
	v690 = base.I64_extend_i32_u(v523 | (v524<<(uint(int32(16))%32)|v524)&int32(2096896))
	goto L127
L138:
	;
	goto L139
L139:
	;
	if base.Ui32(v502) <= base.Ui32(int32(239)) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 3, 4)))
	v536 = v534 & int32(-241)
	v542 = int32(8)
	v690 = base.I64_extend_i32_u(int32(base.Ui32((v534^base.I32_rotr(v536, int32(16)))&int32(-16711936))>>(uint(v542)%32)) ^ base.I32_rotr(v536, v542))
	goto L127
L141:
	;
	goto L142
L142:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4)))
	v554 = int32(8)
	v560 = int32(base.Ui32((v548^base.I32_rotr(v548, int32(16)))&int32(-16711936))>>(uint(v554)%32)) ^ base.I32_rotr(v548, v554)
	goto L133
L143:
	;
	v628 = v624 + v563
	v629 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))))
	if int32(0) <= v629 {
		goto L157
	} else {
		goto L158
	}
L144:
	;
	v622 = v564 & int32(255)
	v624 = int32(1)
	goto L143
L145:
	;
	goto L146
L146:
	;
	if base.Ui32(v564) <= base.Ui32(int32(-65)) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 2))))
	v573 = int32(8)
	v622 = (v572<<(uint(v573)%32) | int32(base.Ui32(v572)>>(uint(v573)%32))) & int32(16383)
	v624 = int32(2)
	goto L143
L148:
	;
	goto L149
L149:
	;
	if base.Ui32(v564) <= base.Ui32(int32(-33)) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439+int32(6))), 0, 1))))
	v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 2))))
	v622 = v585 | (v586<<(uint(int32(16))%32)|v586)&int32(2096896)
	v624 = int32(3)
	goto L143
L151:
	;
	goto L152
L152:
	;
	if base.Ui32(v564) <= base.Ui32(int32(-17)) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
	v598 = v596 & int32(-241)
	v604 = int32(8)
	v622 = int32(base.Ui32((v596^base.I32_rotr(v598, int32(16)))&int32(-16711936))>>(uint(v604)%32)) ^ base.I32_rotr(v598, v604)
	v624 = int32(4)
	goto L143
L154:
	;
	goto L155
L155:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 5, 4)))
	v616 = int32(8)
	v622 = int32(base.Ui32((v610^base.I32_rotr(v610, int32(16)))&int32(-16711936))>>(uint(v616)%32)) ^ base.I32_rotr(v610, v616)
	v624 = int32(5)
	goto L143
L156:
	;
	v690 = base.I64_extend_i32_u(v622)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v683)
	goto L127
L157:
	;
	v683 = v629 & int32(255)
	goto L156
L158:
	;
	goto L159
L159:
	;
	if base.Ui32(v629) <= base.Ui32(int32(-65)) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v636 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
	v637 = int32(8)
	v683 = (v636<<(uint(v637)%32) | int32(base.Ui32(v636)>>(uint(v637)%32))) & int32(16383)
	goto L156
L161:
	;
	goto L162
L162:
	;
	if base.Ui32(v629) <= base.Ui32(int32(-33)) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(2))), 0, 1))))
	v649 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
	v683 = v648 | (v649<<(uint(int32(16))%32)|v649)&int32(2096896)
	goto L156
L164:
	;
	goto L165
L165:
	;
	if base.Ui32(v629) <= base.Ui32(int32(-17)) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
	v660 = v658 & int32(-241)
	v666 = int32(8)
	v683 = int32(base.Ui32((v658^base.I32_rotr(v660, int32(16)))&int32(-16711936))>>(uint(v666)%32)) ^ base.I32_rotr(v660, v666)
	goto L156
L167:
	;
	goto L168
L168:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 1, 4)))
	v677 = int32(8)
	v683 = int32(base.Ui32((v671^base.I32_rotr(v671, int32(16)))&int32(-16711936))>>(uint(v677)%32)) ^ base.I32_rotr(v671, v677)
	goto L156
L169:
	;
	return int32(0)
L170:
	;
	{
		m.ExcTag = uint32(v700)
		m.ExcVals[0] = uint64(v701)
		m.ExcPending = 1
	}
	goto L169
L171:
	;
	v713 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8)))
	if base.Ui64(int64(36028797018963968)) <= base.Ui64(v713) {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	v1727 = base.AtomicRmwSub32(m, v1716, int32(180), int32(1))
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 180, 4)))
	if v1728 == int32(0) {
		goto L442
	} else {
		goto L443
	}
L173:
	;
	v716 = int32(0)
	v717 = m.G0
	v719 = v717 - int32(192)
	m.G0 = v719
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 1439, 1))))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	v725 = v23 + int32(72)
	v735 = m.G0
	v736 = int32(16)
	v737 = v735 - v736
	m.G0 = v737
	v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 2, 1))))
	v740 = int32(7)
	v741 = int32(base.Ui32(v739) >> (uint(v740) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(166))), 0, 1))) = uint8(v741)
	v744 = v739 & int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 1))) = uint8(v744)
	v749 = int32(base.Ui32(v739)>>(uint(int32(4))%32)) & v740
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(167))), 0, 1))) = uint8(v749)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 12, 4))) = v723 + int32(3)
	v755 = v737 + int32(12)
	v756 = F__ZL30mach_read_next_much_compressedPPKh(m, v755)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(176))), 0, 8))) = v756
	v760 = F__ZL30mach_read_next_much_compressedPPKh(m, v755)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(168))), 0, 8))) = v760
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 12, 4)))
	m.G0 = v737 + v736
	goto L176
L174:
	;
	goto L175
L175:
	;
	v1706 = F__Z12row_undo_modP11undo_node_tP9que_thr_t(m, v23, l0)
	mBase = m.M
	v1707 = m.ExcPending
	if v1707 != 0 {
		goto L169
	} else {
		goto L440
	}
L176:
	;
	v766 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 200, 4))) = v766
	v768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 1))))
	if v768 == v766 {
		goto L180
	} else {
		goto L181
	}
L177:
	;
	if v961 != 0 {
		goto L251
	} else {
		goto L252
	}
L178:
	;
	v891 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 168, 8)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739772, 0, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739768, 0, 4)))
	v904 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v891)>>(uint(int64(32))%64)))+base.I32_wrap_i64(v891)*int32(31), v903)
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894+v904<<(uint(int32(2))%32))), 0, 4)))
	if v908 != 0 {
		goto L226
	} else {
		goto L227
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4))) = v889
	v961 = v889
	goto L177
L180:
	;
	v771 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 168, 8)))
	v774 = int32(0)
	v777 = F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m, v771, v722&int32(1), v774, v774, v774)
	mBase = m.M
	v778 = m.ExcPending
	if v778 != 0 {
		goto L169
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	if v722&int32(1) == int32(0) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	v889 = v777
	goto L179
L184:
	;
	goto L187
L185:
	;
	goto L186
L186:
	;
	v857 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 168, 8)))
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739772, 0, 4)))
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739768, 0, 4)))
	v870 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v857)>>(uint(int64(32))%64)))+base.I32_wrap_i64(v857)*int32(31), v869)
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+v870<<(uint(int32(2))%32))), 0, 4)))
	if v874 != 0 {
		goto L216
	} else {
		goto L217
	}
L187:
	;
	v783 = int32(18739648)
	v786 = F___pthread_rwlock_tryrdlock(m, v783)
	mBase = m.M
	if v786 != int32(10) {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	goto L178
L191:
	;
	goto L190
L192:
	;
	v791 = int32(-100)
	goto L193
L193:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v793 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v806 = F___pthread_rwlock_tryrdlock(m, v783)
	mBase = m.M
	if v806 != int32(10) {
		goto L191
	} else {
		goto L201
	}
L195:
	;
	goto L194
L196:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v796 != 0 {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v797 = base.AtomicFence(m)
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v798 == int32(0) {
		goto L195
	} else {
		goto L198
	}
L198:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v801 != 0 {
		goto L195
	} else {
		goto L199
	}
L199:
	;
	v802 = base.AtomicFence(m)
	v804 = v791 + int32(2)
	if v804 != 0 {
		v791 = v804
		goto L193
	} else {
		goto L200
	}
L200:
	;
	goto L195
L201:
	;
	goto L202
L202:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v813 = int32(2147483647)
	if v812&v813 != v813 {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	goto L191
L204:
	;
	v848 = F___pthread_rwlock_tryrdlock(m, v783)
	mBase = m.M
	if v848 == int32(10) {
		goto L202
	} else {
		goto L214
	}
L205:
	;
	goto L206
L206:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v824 = base.AtomicRmwCmpxchg32(m, v783, int32(4), v820, v820+int32(1))
	if v820 != v824 {
		goto L206
	} else {
		goto L208
	}
L207:
	;
	v826 = int32(-1)
	v828 = base.AtomicRmwCmpxchg32(m, v783, int32(0), v812, v826)
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v831 = F___timedwait(m, v783, v826)
	mBase = m.M
	goto L209
L208:
	;
	goto L207
L209:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v839 = base.AtomicRmwCmpxchg32(m, v783, int32(4), v835, v835-int32(1))
	if v835 != v839 {
		goto L209
	} else {
		goto L211
	}
L210:
	;
	if v831 == int32(0) {
		goto L204
	} else {
		goto L212
	}
L211:
	;
	goto L210
L212:
	;
	if v831 != int32(27) {
		goto L191
	} else {
		goto L213
	}
L213:
	;
	goto L204
L214:
	;
	goto L203
L215:
	;
	v889 = v888
	goto L179
L216:
	;
	v876 = v874
	goto L219
L217:
	;
	goto L218
L218:
	;
	v888 = int32(0)
	goto L215
L219:
	;
	v877 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 8)))
	if v857 == v877 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	goto L218
L221:
	;
	v881 = base.AtomicRmwAdd32(m, v876, int32(352), int32(1))
	v888 = v876
	goto L215
L222:
	;
	goto L223
L223:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 8, 4)))
	if v882 != 0 {
		v876 = v882
		goto L219
	} else {
		goto L224
	}
L224:
	;
	goto L220
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4))) = v922
	goto L235
L226:
	;
	v910 = v908
	goto L229
L227:
	;
	goto L228
L228:
	;
	v922 = int32(0)
	goto L225
L229:
	;
	v911 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 8)))
	if v891 == v911 {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	goto L228
L231:
	;
	v915 = base.AtomicRmwAdd32(m, v910, int32(352), int32(1))
	v922 = v910
	goto L225
L232:
	;
	goto L233
L233:
	;
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 8, 4)))
	if v916 != 0 {
		v910 = v916
		goto L229
	} else {
		goto L234
	}
L234:
	;
	goto L230
L235:
	;
	v924 = int32(18739648)
	goto L239
L236:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v961 = v960
	goto L177
L238:
	;
	goto L236
L239:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v936 = int32(1)
	v940 = v935 & int32(2147483647)
	if v940 != v936 {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	if v947 != 0 {
		goto L248
	} else {
		goto L249
	}
L241:
	;
	v943 = v935 - v936
	goto L243
L242:
	;
	v943 = int32(0)
	goto L243
L243:
	;
	if v940 != int32(2147483647) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v947 = v943
	goto L246
L245:
	;
	v947 = int32(0)
	goto L246
L246:
	;
	v949 = base.AtomicRmwCmpxchg32(m, v924, int32(0), v935, v947)
	if v949 != v935 {
		goto L239
	} else {
		goto L247
	}
L247:
	;
	goto L240
L248:
	;
	goto L238
L249:
	;
	v951 = int32(0)
	if base.B2i32(v934 == v951)&base.B2i32(v951 <= v935) != 0 {
		goto L248
	} else {
		goto L250
	}
L250:
	;
	F___wasilibc_futex_wake_wasix(m, v924, v940)
	mBase = m.M
	goto L248
L251:
	;
	v962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 1))))
	switch v962 - int32(9) {
	case 0:
		goto L257
	case 1, 2, 6:
		goto L256
	default:
		goto L255
	}
L252:
	;
	v1687 = l0
	v1689 = v23
	v1692 = v716
	v1695 = v174
	v1696 = v19
	v1698 = v29
	goto L253
L253:
	;
	m.G0 = v719 + int32(192)
	v1708 = v1687
	v1710 = v1689
	v1716 = v1695
	v1717 = v1696
	v1719 = v1698
	v1724 = v1692
	goto L172
L254:
	;
	v1687 = l0
	v1689 = v23
	v1692 = v1676
	v1695 = v174
	v1696 = v19
	v1698 = v29
	goto L253
L255:
	;
	v1665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1668 = base.AtomicRmwSub32(m, v1665, int32(352), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4))) = int32(0)
	v1676 = v716
	goto L254
L256:
	;
	v1118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 38, 1))))
	if v1118&int32(128) != 0 {
		goto L255
	} else {
		goto L300
	}
L257:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 12, 4)))
	v966 = F_strlen(m, v965)
	mBase = m.M
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	v968 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 2))))
	v969 = int32(8)
	v974 = int32(65535)
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v985 = (v968<<(uint(v969)%32)|int32(base.Ui32(v968)>>(uint(v969)%32)))&v974 - v762&(v977-int32(1))&v974 - int32(2)
	if v966 == v985 {
		goto L259
	} else {
		goto L260
	}
L258:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 28, 4)))
	if v1023 == int32(0) {
		goto L255
	} else {
		goto L273
	}
L259:
	;
	v987 = int32(0)
	if v985 == v987 {
		v1011 = v987
		goto L263
	} else {
		goto L264
	}
L260:
	;
	goto L261
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 160, 4))) = v985
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 156, 4))) = v762
	v1021 = F__Z26dict_table_rename_in_cacheP12dict_table_tN3st_4spanIKcEEb(m, v961, v719+int32(156), int32(1))
	mBase = m.M
	v1022 = m.ExcPending
	if v1022 != 0 {
		goto L169
	} else {
		goto L272
	}
L262:
	;
	if v1011 == int32(0) {
		goto L258
	} else {
		goto L271
	}
L263:
	;
	goto L262
L264:
	;
	v992 = v965
	v993 = v762
	v994 = v985
	goto L265
L265:
	;
	v998 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 1))))
	v999 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 1))))
	if v998 == v999 {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	v1011 = v998 - v999
	goto L263
L267:
	;
	v1001 = int32(1)
	v1006 = v994 - v1001
	if v1006 != 0 {
		v992 = v992 + v1001
		v993 = v993 + v1001
		v994 = v1006
		goto L265
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	goto L266
L270:
	;
	v1011 = v987
	goto L263
L271:
	;
	goto L261
L272:
	;
	goto L255
L273:
	;
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 32, 4)))
	if v1026 == int32(0) {
		goto L255
	} else {
		goto L274
	}
L274:
	;
	v1030 = v719 + int32(8)
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 32, 4)))
	switch v1037 + int32(2) {
	case 0:
		goto L278
	default:
		goto L277
	case 2:
		v1073 = int32(13)
		v1074 = int32(8571903)
		goto L276
	}
L275:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 12, 4)))
	if v1079 == v985 {
		goto L286
	} else {
		goto L287
	}
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 4, 4))) = v1073
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4))) = v1074
	goto L275
L277:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v1044-int32(1)) < base.Ui32(v1037) {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	v1073 = int32(16)
	v1074 = int32(8412101)
	goto L276
L279:
	;
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v1037) < base.Ui32(v1050+v1044) {
		v1073 = int32(0)
		v1074 = int32(0)
		goto L276
	} else {
		goto L282
	}
L280:
	;
	goto L281
L281:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 52, 4)))
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 4, 4)))
	v1057 = F_strchr(m, v1055, int32(47))
	mBase = m.M
	v1059 = v1057
	v1060 = v1055
	goto L283
L282:
	;
	goto L281
L283:
	;
	v1065 = v1059 + int32(1)
	v1067 = F_strchr(m, v1065, int32(47))
	mBase = m.M
	if v1067 != 0 {
		v1059 = v1067
		v1060 = v1065
		goto L283
	} else {
		goto L285
	}
L284:
	;
	v1068 = F_strlen(m, v1060)
	mBase = m.M
	v1073 = v1068 - int32(4)
	v1074 = v1060
	goto L276
L285:
	;
	goto L284
L286:
	;
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4)))
	v1082 = int32(0)
	if v985 == v1082 {
		v1106 = v1082
		goto L290
	} else {
		goto L291
	}
L287:
	;
	goto L288
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 152, 4))) = v985
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 148, 4))) = v762
	v1116 = F__ZNK12dict_table_t17rename_tablespaceEN3st_4spanIKcEEb(m, v961, v719+int32(148), int32(1))
	mBase = m.M
	v1117 = m.ExcPending
	if v1117 != 0 {
		goto L169
	} else {
		goto L299
	}
L289:
	;
	if v1106 == int32(0) {
		goto L255
	} else {
		goto L298
	}
L290:
	;
	goto L289
L291:
	;
	v1087 = v762
	v1088 = v1081
	v1089 = v985
	goto L292
L292:
	;
	v1093 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 0, 1))))
	v1094 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 1))))
	if v1093 == v1094 {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	v1106 = v1093 - v1094
	goto L290
L294:
	;
	v1096 = int32(1)
	v1101 = v1089 - v1096
	if v1101 != 0 {
		v1087 = v1087 + v1096
		v1088 = v1088 + v1096
		v1089 = v1101
		goto L292
	} else {
		goto L297
	}
L295:
	;
	goto L296
L296:
	;
	goto L293
L297:
	;
	v1106 = v1082
	goto L290
L298:
	;
	goto L288
L299:
	;
	goto L255
L300:
	;
	v1121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 49, 1))))
	if v1121&int32(8) != 0 {
		goto L255
	} else {
		goto L301
	}
L301:
	;
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 28, 4)))
	if v1124 == int32(0) {
		goto L255
	} else {
		goto L302
	}
L302:
	;
	v1128 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1124, int32(92), 4)))))
	if base.Ui32(int32(1073741824)) <= base.Ui32(v1128) {
		goto L255
	} else {
		goto L303
	}
L303:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 92, 4)))
	if v1132 != 0 {
		goto L307
	} else {
		goto L308
	}
L304:
	;
	v1660 = F__ZN2ib4warnD2Ev(m, v1167)
	mBase = m.M
	v1661 = m.ExcPending
	if v1661 != 0 {
		goto L169
	} else {
		goto L439
	}
L305:
	;
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 4))) = v1199
	v1201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 1))))
	switch v1201 - int32(10) {
	case 0:
		goto L328
	default:
		goto L329
	case 5:
		goto L327
	}
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 0, 4))) = int32(0)
	goto L305
L307:
	;
	v1134 = v23 + int32(204)
	v1135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 1))))
	switch v1135 - int32(11) {
	case 0:
		goto L310
	default:
		goto L311
	case 4:
		goto L306
	}
L308:
	;
	goto L309
L309:
	;
	v1161 = v719 + int32(8)
	base.MemoryFill(m, v1161, int32(0), int32(140))
	v1167 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1161)
	mBase = m.M
	v1168 = m.ExcPending
	if v1168 != 0 {
		goto L169
	} else {
		goto L318
	}
L310:
	;
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 228, 4)))
	v1145 = F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t(m, v762, v1132, v1134, v1144)
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L169
	} else {
		goto L314
	}
L311:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 204, 4))) = int32(16859932)
	v1140 = F__Z29row_undo_search_clust_to_pcurP11undo_node_t(m, v23)
	mBase = m.M
	v1141 = m.ExcPending
	if v1141 != 0 {
		goto L169
	} else {
		goto L312
	}
L312:
	;
	if v1140 == int32(0) {
		goto L255
	} else {
		goto L313
	}
L313:
	;
	goto L305
L314:
	;
	v1147 = F__Z29row_undo_search_clust_to_pcurP11undo_node_t(m, v23)
	mBase = m.M
	v1148 = m.ExcPending
	if v1148 != 0 {
		goto L169
	} else {
		goto L315
	}
L315:
	;
	if v1147 == int32(0) {
		goto L255
	} else {
		goto L316
	}
L316:
	;
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 46, 2))))
	if v1152&int32(16368) == int32(0) {
		goto L305
	} else {
		goto L317
	}
L317:
	;
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 208, 4)))
	F__Z20trx_undo_read_v_colsPK12dict_table_tPKhP8dtuple_tb(m, v1151, v1145, v1157, int32(0))
	mBase = m.M
	goto L305
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 188, 4))) = int32(8923829)
	goto L319
L319:
	;
	v1173 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1167, v719+int32(188))
	mBase = m.M
	v1174 = m.ExcPending
	if v1174 != 0 {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1187 = int32(m.ExcTag)
	v1188 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v719
	v1191 = F__ZN2ib4warnD2Ev(m, v1167)
	mBase = m.M
	v1192 = m.ExcPending
	if v1192 != 0 {
		goto L169
	} else {
		goto L325
	}
L322:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1178 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1173, v1175+int32(12))
	mBase = m.M
	v1179 = m.ExcPending
	if v1179 != 0 {
		goto L321
	} else {
		goto L323
	}
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 188, 4))) = int32(8645757)
	v1184 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1178, v719+int32(188))
	mBase = m.M
	v1185 = m.ExcPending
	if v1185 != 0 {
		goto L321
	} else {
		goto L324
	}
L324:
	;
	goto L304
L325:
	;
	{
		m.ExcTag = uint32(v1187)
		m.ExcVals[0] = uint64(v1188)
		m.ExcPending = 1
	}
	goto L169
L326:
	;
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1657 = base.AtomicRmwSub32(m, v1654, int32(352), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4))) = int32(0)
	v1676 = v1643
	goto L254
L327:
	;
	v1580 = int32(0)
	v1581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 92, 4)))
	if v1581 != 0 {
		goto L422
	} else {
		goto L423
	}
L328:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v1577 = m.ExcPending
	if v1577 != 0 {
		goto L169
	} else {
		goto L420
	}
L329:
	;
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1199)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 4))) = v1204
	v1206 = int32(0)
	v1210 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1206, int32(1024), v1206)
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		goto L169
	} else {
		goto L330
	}
L330:
	;
	if v1210 != 0 {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 8, 4))) = v1210
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 4, 4))) = v1210
	goto L333
L332:
	;
	goto L333
L333:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 4)))
	if v1220 != 0 {
		goto L335
	} else {
		goto L336
	}
L334:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 224, 4))) = v1452
	v1468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 8, 4)))
	if v1468 != 0 {
		goto L381
	} else {
		goto L382
	}
L335:
	;
	v1226 = v1220
	goto L338
L336:
	;
	v1435 = v1206
	goto L337
L337:
	;
	v1452 = v1435
	v1456 = int32(0)
	goto L334
L338:
	;
	v1239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 25, 1))))
	if v1239&int32(12) != 0 {
		goto L340
	} else {
		goto L341
	}
L339:
	;
	v1435 = int32(0)
	goto L337
L340:
	;
	v1432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 60, 4)))
	if v1432 != 0 {
		v1226 = v1432
		goto L338
	} else {
		goto L380
	}
L341:
	;
	v1242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 37, 1))))
	if v1242&int32(16) != 0 {
		goto L340
	} else {
		goto L342
	}
L342:
	;
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 208, 4)))
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 212, 4)))
	v1248 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v1245, v1246, v1226, v1210, int32(0))
	mBase = m.M
	v1249 = m.ExcPending
	if v1249 != 0 {
		goto L169
	} else {
		goto L344
	}
L343:
	;
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 8, 4)))
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210+int32(40))), 0, 4)))
	v1357 = v1210 + v1356
	if base.Ui32(v1355) <= base.Ui32(v1357) {
		goto L368
	} else {
		goto L369
	}
L344:
	;
	if v1248 == int32(0) {
		goto L343
	} else {
		goto L345
	}
L345:
	;
	v1253 = F__ZL27row_undo_ins_remove_sec_low14btr_latch_modeP12dict_index_tP8dtuple_tP9que_thr_t(m, int32(2), v1226, v1248, l0)
	mBase = m.M
	v1254 = m.ExcPending
	if v1254 != 0 {
		goto L169
	} else {
		goto L346
	}
L346:
	;
	if v1253 == int32(0) {
		goto L343
	} else {
		goto L347
	}
L347:
	;
	v1258 = F__ZL27row_undo_ins_remove_sec_low14btr_latch_modeP12dict_index_tP8dtuple_tP9que_thr_t(m, int32(42), v1226, v1248, l0)
	mBase = m.M
	v1259 = m.ExcPending
	if v1259 != 0 {
		goto L169
	} else {
		goto L348
	}
L348:
	;
	if v1258 == int32(0) {
		goto L343
	} else {
		goto L349
	}
L349:
	;
	v1264 = int32(0)
	goto L350
L350:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 8))) = int64(50000000)
	v1287 = m.G0
	v1289 = v1287 - int32(16)
	m.G0 = v1289
	v1291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(8))), 0, 8)))
	if v1291 <= int64(0) {
		goto L354
	} else {
		goto L355
	}
L351:
	;
	if v1327 == int32(0) {
		goto L343
	} else {
		goto L366
	}
L352:
	;
	goto L351
L353:
	;
	v1327 = F__ZL27row_undo_ins_remove_sec_low14btr_latch_modeP12dict_index_tP8dtuple_tP9que_thr_t(m, int32(42), v1226, v1248, l0)
	mBase = m.M
	v1328 = m.ExcPending
	if v1328 != 0 {
		goto L169
	} else {
		goto L363
	}
L354:
	;
	m.G0 = v1289 + int32(16)
	goto L353
L355:
	;
	v1295 = base.I64_div_u_s(v1291, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 0, 8))) = v1295
	v1299 = v1295*int64(3294967296) + v1291
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 8, 4))) = uint32(v1299)
	v1301 = m.G1
	goto L356
L356:
	;
	v1307 = F_clock_nanosleep(m, v1289)
	mBase = m.M
	if v1307 != 0 {
		goto L358
	} else {
		goto L359
	}
L357:
	;
	goto L354
L358:
	;
	v1308 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 4))) = v1307
	v1312 = int32(-1)
	goto L360
L359:
	;
	v1312 = int32(0)
	goto L360
L360:
	;
	if v1312 != int32(-1) {
		goto L354
	} else {
		goto L361
	}
L361:
	;
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1301)), 0, 4)))
	if v1315 == int32(27) {
		goto L356
	} else {
		goto L362
	}
L362:
	;
	goto L357
L363:
	;
	if v1327 == int32(0) {
		goto L352
	} else {
		goto L364
	}
L364:
	;
	if base.Ui32(v1264) < base.Ui32(int32(99)) {
		v1264 = v1264 + int32(1)
		goto L350
	} else {
		goto L365
	}
L365:
	;
	goto L352
L366:
	;
	v1452 = v1226
	v1456 = v1327
	goto L334
L367:
	;
	v1407 = v1357 - v1390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390+int32(36))), 0, 4))) = v1407
	if v1390 == v1210 {
		goto L340
	} else {
		goto L377
	}
L368:
	;
	v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355+int32(36))), 0, 4)))
	if base.Ui32(v1357) <= base.Ui32(v1355+v1361) {
		v1390 = v1355
		goto L367
	} else {
		goto L371
	}
L369:
	;
	goto L370
L370:
	;
	v1365 = v1355
	goto L372
L371:
	;
	goto L370
L372:
	;
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1365)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1210, v1365)
	mBase = m.M
	v1382 = m.ExcPending
	if v1382 != 0 {
		goto L169
	} else {
		goto L374
	}
L373:
	;
	v1390 = v1380
	goto L367
L374:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380+int32(36))), 0, 4)))
	if base.Ui32(v1357) < base.Ui32(v1380) {
		v1365 = v1380
		goto L372
	} else {
		goto L375
	}
L375:
	;
	if base.Ui32(v1380+v1385) < base.Ui32(v1357) {
		v1365 = v1380
		goto L372
	} else {
		goto L376
	}
L376:
	;
	goto L373
L377:
	;
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390+int32(40))), 0, 4)))
	if v1407 != v1412 {
		goto L340
	} else {
		goto L378
	}
L378:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1210, v1390)
	mBase = m.M
	v1415 = m.ExcPending
	if v1415 != 0 {
		goto L169
	} else {
		goto L379
	}
L379:
	;
	goto L340
L380:
	;
	goto L339
L381:
	;
	v1470 = v1468
	goto L384
L382:
	;
	goto L383
L383:
	;
	if v1456 != 0 {
		v1643 = v1456
		goto L326
	} else {
		goto L388
	}
L384:
	;
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1210, v1470)
	mBase = m.M
	v1487 = m.ExcPending
	if v1487 != 0 {
		goto L169
	} else {
		goto L386
	}
L385:
	;
	goto L383
L386:
	;
	if v1485 != 0 {
		v1470 = v1485
		goto L384
	} else {
		goto L387
	}
L387:
	;
	goto L385
L388:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v1505 = m.ExcPending
	if v1505 != 0 {
		goto L169
	} else {
		goto L389
	}
L389:
	;
	if v722&int32(1) != 0 {
		goto L391
	} else {
		goto L392
	}
L390:
	;
	if v1554 != 0 {
		v1643 = v1554
		goto L326
	} else {
		goto L413
	}
L391:
	;
	v1552 = F__ZL29row_undo_ins_remove_clust_recP11undo_node_t(m, v23)
	mBase = m.M
	v1553 = m.ExcPending
	if v1553 != 0 {
		goto L169
	} else {
		goto L412
	}
L392:
	;
	v1508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 0, 8)))
	if v1509 != int64(3) {
		goto L391
	} else {
		goto L393
	}
L393:
	;
	F__ZN10dict_sys_t4lockEv(m)
	mBase = m.M
	v1513 = m.ExcPending
	if v1513 != 0 {
		goto L169
	} else {
		goto L394
	}
L394:
	;
	v1514 = F__ZL29row_undo_ins_remove_clust_recP11undo_node_t(m, v23)
	mBase = m.M
	v1515 = m.ExcPending
	if v1515 != 0 {
		goto L169
	} else {
		goto L395
	}
L395:
	;
	goto L396
L396:
	;
	v1516 = int32(18739648)
	goto L400
L399:
	;
	v1554 = v1514
	goto L390
L400:
	;
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v1528 = int32(1)
	v1532 = v1527 & int32(2147483647)
	if v1532 != v1528 {
		goto L402
	} else {
		goto L403
	}
L401:
	;
	if v1539 != 0 {
		goto L409
	} else {
		goto L410
	}
L402:
	;
	v1535 = v1527 - v1528
	goto L404
L403:
	;
	v1535 = int32(0)
	goto L404
L404:
	;
	if v1532 != int32(2147483647) {
		goto L405
	} else {
		goto L406
	}
L405:
	;
	v1539 = v1535
	goto L407
L406:
	;
	v1539 = int32(0)
	goto L407
L407:
	;
	v1541 = base.AtomicRmwCmpxchg32(m, v1516, int32(0), v1527, v1539)
	if v1541 != v1527 {
		goto L400
	} else {
		goto L408
	}
L408:
	;
	goto L401
L409:
	;
	goto L399
L410:
	;
	v1543 = int32(0)
	if base.B2i32(v1526 == v1543)&base.B2i32(v1543 <= v1527) != 0 {
		goto L409
	} else {
		goto L411
	}
L411:
	;
	F___wasilibc_futex_wake_wasix(m, v1516, v1532)
	mBase = m.M
	goto L409
L412:
	;
	v1554 = v1552
	goto L390
L413:
	;
	v1555 = int32(0)
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1558 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1556, int32(216), 4)))))
	if v1558&int32(1) == v1555 {
		v1643 = v1555
		goto L326
	} else {
		goto L414
	}
L414:
	;
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1563)), 232, 8)))
	if v1564 != int64(0) {
		goto L415
	} else {
		goto L416
	}
L415:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1563)), 232, 8))) = v1564 - int64(1)
	goto L417
L416:
	;
	goto L417
L417:
	;
	if v722&int32(1) != 0 {
		v1643 = v1555
		goto L326
	} else {
		goto L418
	}
L418:
	;
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m, v1572, v1573)
	mBase = m.M
	v1575 = m.ExcPending
	if v1575 != 0 {
		goto L169
	} else {
		goto L419
	}
L419:
	;
	v1643 = v1555
	goto L326
L420:
	;
	v1578 = F__ZL29row_undo_ins_remove_clust_recP11undo_node_t(m, v23)
	mBase = m.M
	v1579 = m.ExcPending
	if v1579 != 0 {
		goto L169
	} else {
		goto L421
	}
L421:
	;
	v1643 = v1578
	goto L326
L422:
	;
	v1583 = v1581
	v1588 = v1580
	goto L425
L423:
	;
	v1628 = v1580
	goto L424
L424:
	;
	v1643 = v1628
	goto L326
L425:
	;
	v1598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 25, 1))))
	if v1598&int32(8) != 0 {
		v1620 = v1588
		goto L427
	} else {
		goto L428
	}
L426:
	;
	v1628 = v1620
	goto L424
L427:
	;
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 60, 4)))
	if v1621 != 0 {
		v1583 = v1621
		v1588 = v1620
		goto L425
	} else {
		goto L438
	}
L428:
	;
	v1603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583+int32(36))), 0, 2))))
	v1607 = int32(base.Ui32(v1603)>>(uint(int32(10))%32)) & int32(3)
	v1608 = int32(2)
	if base.Ui32(v1607-v1608) < base.Ui32(v1608) {
		v1620 = v1588
		goto L427
	} else {
		goto L429
	}
L429:
	;
	if v1607 == int32(1) {
		goto L430
	} else {
		goto L431
	}
L430:
	;
	F_abort(m)
	mBase = m.M
	v1615 = m.ExcPending
	if v1615 != 0 {
		goto L169
	} else {
		goto L433
	}
L431:
	;
	goto L432
L432:
	;
	v1616 = F__ZN12dict_index_t5clearEP9que_thr_t(m, v1583, l0)
	mBase = m.M
	v1617 = m.ExcPending
	if v1617 != 0 {
		goto L169
	} else {
		goto L434
	}
L433:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L434:
	;
	if v1616 != 0 {
		goto L435
	} else {
		goto L436
	}
L435:
	;
	v1618 = v1616
	goto L437
L436:
	;
	v1618 = v1588
	goto L437
L437:
	;
	v1620 = v1618
	goto L427
L438:
	;
	goto L426
L439:
	;
	goto L255
L440:
	;
	v1708 = l0
	v1710 = v23
	v1716 = v174
	v1717 = v19
	v1719 = v29
	v1724 = v1706
	goto L172
L441:
	;
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 128, 4)))
	if v1741 != 0 {
		goto L445
	} else {
		goto L446
	}
L442:
	;
	F_dlfree(m, v1728)
	mBase = m.M
	goto L441
L443:
	;
	v1732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1732 == int32(0) {
		goto L442
	} else {
		goto L444
	}
L444:
	;
	v1736 = F_malloc_usable_size(m, v1728)
	mBase = m.M
	v1739 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1736))
	goto L442
L445:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v1741, int32(1))
	mBase = m.M
	v1744 = m.ExcPending
	if v1744 != 0 {
		goto L169
	} else {
		goto L448
	}
L446:
	;
	goto L447
L447:
	;
	v1745 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 136, 4))) = v1745
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 128, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 176, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 168, 4))) = v1745
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 100, 4))) = v1745
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 92, 4))) = v1745
	v1758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 228, 4)))
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758+int32(40))), 0, 4)))
	v1762 = v1758 + v1761
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 8, 4)))
	if v1763 != 0 {
		goto L450
	} else {
		goto L451
	}
L448:
	;
	goto L447
L449:
	;
	if v1758 == v1817 {
		goto L460
	} else {
		goto L461
	}
L450:
	;
	v1765 = v1763
	goto L453
L451:
	;
	goto L452
L452:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v1762
	v1817 = v1745
	v1819 = v1762
	goto L449
L453:
	;
	if base.Ui32(v1762) < base.Ui32(v1765) {
		goto L455
	} else {
		goto L456
	}
L454:
	;
	goto L452
L455:
	;
	v1790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1758, v1765)
	mBase = m.M
	v1792 = m.ExcPending
	if v1792 != 0 {
		goto L169
	} else {
		goto L458
	}
L456:
	;
	v1783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765+int32(36))), 0, 4)))
	if base.Ui32(v1765+v1783) < base.Ui32(v1762) {
		goto L455
	} else {
		goto L457
	}
L457:
	;
	v1788 = v1762 - v1765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765+int32(36))), 0, 4))) = v1788
	v1817 = v1765
	v1819 = v1788
	goto L449
L458:
	;
	if v1790 != 0 {
		v1765 = v1790
		goto L453
	} else {
		goto L459
	}
L459:
	;
	goto L454
L460:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 48, 4))) = v1710
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1719)), 1496, 4))) = v1724
	if v1724 == int32(0) {
		v1866 = v1708
		v1875 = v1717
		goto L1
	} else {
		goto L464
	}
L461:
	;
	v1830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817+int32(40))), 0, 4)))
	if v1819 != v1830 {
		goto L460
	} else {
		goto L462
	}
L462:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1758, v1817)
	mBase = m.M
	v1833 = m.ExcPending
	if v1833 != 0 {
		goto L169
	} else {
		goto L463
	}
L463:
	;
	goto L460
L464:
	;
	v1839 = v1717 + int32(8)
	base.MemoryFill(m, v1839, int32(0), int32(140))
	v1845 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1839)
	mBase = m.M
	v1846 = m.ExcPending
	if v1846 != 0 {
		goto L169
	} else {
		goto L465
	}
L465:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1717)), 732, 4))) = int32(8895923)
	goto L466
L466:
	;
	v1851 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1845, v1717+int32(732))
	mBase = m.M
	v1852 = m.ExcPending
	if v1852 != 0 {
		goto L468
	} else {
		goto L469
	}
L467:
	;
	F__ZN2ib5fatalD2Ev(m, v1845)
	mBase = m.M
	v1865 = m.ExcPending
	if v1865 != 0 {
		goto L169
	} else {
		goto L473
	}
L468:
	;
	m.ExcPending = 0
	m.G0 = v1717
	F__ZN2ib5fatalD2Ev(m, v1845)
	mBase = m.M
	v1863 = m.ExcPending
	if v1863 != 0 {
		goto L169
	} else {
		goto L472
	}
L469:
	;
	v1853 = F__ZN2ib6loggerlsE7dberr_t(m, v1851, v1724)
	mBase = m.M
	v1854 = m.ExcPending
	if v1854 != 0 {
		goto L468
	} else {
		goto L470
	}
L470:
	;
	F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v1853, int32(8842721))
	mBase = m.M
	v1857 = m.ExcPending
	if v1857 != 0 {
		goto L468
	} else {
		goto L471
	}
L471:
	;
	goto L467
L472:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L473:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

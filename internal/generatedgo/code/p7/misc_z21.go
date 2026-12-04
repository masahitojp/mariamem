package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z21check_duplicate_namesP3THDR4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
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
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v158 int64
	_ = v158
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int64
	_ = v236
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v256 int64
	_ = v256
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v279 int32
	_ = v279
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int64
	_ = v318
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v336 int64
	_ = v336
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v413 int32
	_ = v413
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(288)
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v20 == v4 {
		v413 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(288)
	return v413
L2:
	;
	if l2 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v391
	F_my_error(m, int32(1060), int32(0), v16-int32(-64))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L9
	} else {
		goto L90
	}
L4:
	;
	v28 = v20
	v35 = v19
	goto L7
L5:
	;
	goto L6
L6:
	;
	v115 = v20
	v122 = v19
	goto L25
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 396, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v413 = int32(0)
	goto L1
L9:
	;
	return int32(0)
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 112, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v46 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 2))))
	v52 = v50 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 2))) = uint16(v52)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if v55 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v110 != 0 {
		v28 = v110
		v35 = v109
		goto L7
	} else {
		goto L24
	}
L16:
	;
	if v55 == v28 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v61 = v55
	v67 = v54
	goto L18
L18:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 52, 8)))
	v75 = int64(32)
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 8)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v73), base.I32_wrap_i64(int64(base.Ui64(v73)>>(uint(v75)%64))), base.I32_wrap_i64(v78), base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(v75)%64))), int32(0))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L9
	} else {
		goto L20
	}
L19:
	;
	goto L15
L20:
	;
	if v87 == int32(0) {
		v381 = v28
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v92 == int32(0) {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	if v92 != v28 {
		v61 = v92
		v67 = v91
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	goto L8
L25:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 396, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, v115)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L9
	} else {
		goto L27
	}
L26:
	;
	v413 = int32(0)
	goto L1
L27:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 112, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32) int32)(m, v127)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	if v131 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 68, 2))))
	v137 = v135 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 68, 2))) = uint16(v137)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	if v140 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 4, 4)))
	if v376 != 0 {
		v115 = v376
		v122 = v375
		goto L25
	} else {
		goto L89
	}
L33:
	;
	if v115 == v140 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v149 = v140
	v156 = v139
	goto L35
L35:
	;
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 52, 8)))
	v160 = int64(32)
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 52, 8)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v158), base.I32_wrap_i64(int64(base.Ui64(v158)>>(uint(v160)%64))), base.I32_wrap_i64(v163), base.I32_wrap_i64(int64(base.Ui64(v163)>>(uint(v160)%64))), int32(0))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L9
	} else {
		goto L38
	}
L36:
	;
	goto L32
L37:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	if v358 == int32(0) {
		goto L32
	} else {
		goto L87
	}
L38:
	;
	if v172 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 68, 1))))
	if v174&int32(8) != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 68, 1))))
	if v177&int32(8) != 0 {
		v381 = v115
		goto L3
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 60, 4)))
	if v264 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L43:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 60, 4)))
	if v180 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 52, 4)))
	v184 = v183
	goto L46
L45:
	;
	v184 = v180
	goto L46
L46:
	;
	v193 = int32(0)
	goto L47
L47:
	;
	if v193 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 60, 4)))
	if v253 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L49:
	;
	v227 = l1
	goto L55
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v193
	v207 = F_my_snprintf(m, v16+int32(80), int32(192), int32(8505758), v16+int32(48))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L9
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v184
	v216 = F_my_snprintf(m, v16+int32(80), int32(192), int32(8505748), v16+int32(32))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L9
	} else {
		goto L54
	}
L53:
	;
	v218 = v207
	goto L49
L54:
	;
	v218 = v216
	goto L49
L55:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4)))
	if v233 == v149 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L48
L57:
	;
	if v233 != v115 {
		v227 = v232
		goto L55
	} else {
		goto L61
	}
L58:
	;
	v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 52, 8)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	v247 = m.T0[v246].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v236), base.I32_wrap_i64(int64(base.Ui64(v236)>>(uint(int64(32))%64))), v16+int32(80), v218, int32(0))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L9
	} else {
		goto L59
	}
L59:
	;
	if v247 != 0 {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v193 = v193 + int32(1)
	goto L47
L61:
	;
	goto L56
L62:
	;
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 52, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 60, 8))) = v256
	goto L64
L63:
	;
	goto L64
L64:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v149, l0, v16+int32(80), v218, v261)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L9
	} else {
		goto L65
	}
L65:
	;
	goto L37
L66:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 52, 4)))
	v268 = v267
	goto L68
L67:
	;
	v268 = v264
	goto L68
L68:
	;
	v279 = int32(0)
	goto L69
L69:
	;
	if v279 != 0 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 60, 4)))
	if v333 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L71:
	;
	v303 = l1
	goto L78
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v268
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v279
	v291 = F_my_snprintf(m, v16+int32(80), int32(192), int32(8505758), v16+int32(16))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L9
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v268
	v298 = F_my_snprintf(m, v16+int32(80), int32(192), int32(8505748), v16)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L9
	} else {
		goto L76
	}
L75:
	;
	v300 = v291
	goto L71
L76:
	;
	v300 = v298
	goto L71
L77:
	;
	goto L70
L78:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
	if v315 == v115 {
		goto L77
	} else {
		goto L80
	}
L79:
	;
	v279 = v279 + int32(1)
	goto L69
L80:
	;
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 52, 8)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v329 = m.T0[v328].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v318), base.I32_wrap_i64(int64(base.Ui64(v318)>>(uint(int64(32))%64))), v16+int32(80), v300, int32(0))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L9
	} else {
		goto L81
	}
L81:
	;
	if v329 != 0 {
		v303 = v314
		goto L78
	} else {
		goto L82
	}
L82:
	;
	goto L79
L83:
	;
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 52, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 60, 8))) = v336
	goto L85
L84:
	;
	goto L85
L85:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v115, l0, v16+int32(80), v300, v341)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L9
	} else {
		goto L86
	}
L86:
	;
	goto L37
L87:
	;
	if v115 != v358 {
		v149 = v358
		v156 = v357
		goto L35
	} else {
		goto L88
	}
L88:
	;
	goto L36
L89:
	;
	goto L26
L90:
	;
	v413 = int32(1)
	goto L1
}
func F__Z21create_partition_namePcmPKcS1_jb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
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
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	v8 = m.G0
	v10 = v8 - int32(576)
	m.G0 = v10
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = F__Z21tablename_to_filenamePKcPcm(m, l3, v10-int32(-64))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v20 = l3
	goto L3
L3:
	;
	v22 = l1 - int32(1)
	switch l4 {
	case 0:
		goto L9
	case 1:
		goto L8
	default:
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	v20 = v10 - int32(-64)
	goto L3
L6:
	;
	if v22 == v168-l0 {
		goto L52
	} else {
		goto L53
	}
L7:
	;
	v119 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(8913551)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8913547)
	v126 = int32(16)
	v129 = m.G0
	v131 = v129 - v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4))) = v10 + v126
	if l2 == v119 {
		v161 = l0
		goto L39
	} else {
		goto L40
	}
L8:
	;
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(8913541)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = int32(8913547)
	v80 = m.G0
	v82 = v80 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4))) = v10 + int32(48)
	if l2 == v70 {
		v112 = l0
		goto L25
	} else {
		goto L26
	}
L9:
	;
	v23 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8913547)
	v31 = m.G0
	v33 = v31 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v10 + int32(32)
	if l2 == v23 {
		v63 = l0
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v168 = v63
	goto L6
L11:
	;
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v68)
	goto L10
L12:
	;
	v37 = l0 + v22
	v38 = l0
	v40 = l2
	goto L13
L13:
	;
	if v38 == v37 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v63 = v44
	goto L11
L15:
	;
	v63 = v37
	goto L11
L16:
	;
	goto L17
L17:
	;
	v44 = v38
	v46 = v40
	goto L19
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v58 + int32(4)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v62 != 0 {
		v38 = v44
		v40 = v62
		goto L13
	} else {
		goto L23
	}
L19:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v49)
	if v49 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v63 = v37
	goto L11
L21:
	;
	v53 = int32(1)
	v56 = v44 + v53
	if v56 != v37 {
		v44 = v56
		v46 = v46 + v53
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	goto L14
L24:
	;
	v168 = v112
	goto L6
L25:
	;
	v117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v117)
	goto L24
L26:
	;
	v86 = l0 + v22
	v87 = l0
	v89 = l2
	goto L27
L27:
	;
	if v87 == v86 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v112 = v93
	goto L25
L29:
	;
	v112 = v86
	goto L25
L30:
	;
	goto L31
L31:
	;
	v93 = v87
	v95 = v89
	goto L33
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4))) = v107 + int32(4)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v111 != 0 {
		v87 = v93
		v89 = v111
		goto L27
	} else {
		goto L37
	}
L33:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v98)
	if v98 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L34:
	;
	v112 = v86
	goto L25
L35:
	;
	v102 = int32(1)
	v105 = v93 + v102
	if v105 != v86 {
		v93 = v105
		v95 = v95 + v102
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	goto L28
L38:
	;
	v168 = v161
	goto L6
L39:
	;
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v166)
	goto L38
L40:
	;
	v135 = l0 + v22
	v136 = l0
	v138 = l2
	goto L41
L41:
	;
	if v136 == v135 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v161 = v142
	goto L39
L43:
	;
	v161 = v135
	goto L39
L44:
	;
	goto L45
L45:
	;
	v142 = v136
	v144 = v138
	goto L47
L46:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4))) = v156 + int32(4)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v160 != 0 {
		v136 = v142
		v138 = v160
		goto L41
	} else {
		goto L51
	}
L47:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v147)
	if v147 == int32(0) {
		goto L46
	} else {
		goto L49
	}
L48:
	;
	v161 = v135
	goto L39
L49:
	;
	v151 = int32(1)
	v154 = v142 + v151
	if v154 != v135 {
		v142 = v154
		v144 = v144 + v151
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	goto L42
L52:
	;
	v172 = F_strlen(m, v20)
	mBase = m.M
	v173 = F_strlen(m, l2)
	mBase = m.M
	if base.Ui32(v173) < base.Ui32(v172) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v182 = int32(0)
	goto L54
L54:
	;
	m.G0 = v10 + int32(576)
	return v182
L55:
	;
	v175 = v20
	goto L57
L56:
	;
	v175 = l2
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v175
	F_my_error(m, int32(1680), int32(0), v10)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L4
	} else {
		goto L58
	}
L58:
	;
	v182 = int32(140)
	goto L54
}
func F__Z21create_table_precheckP3THDP10TABLE_LISTS2_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v14 int64
	_ = v14
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3328, 4)))
	if v6&int32(1) != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 504, 8))) = int64(1099511627775)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 368, 4)))
		if v12 != 0 {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
		}
		v14 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3528, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 504, 8))) = int64(1099511627775)
	}
	v22 = F__Z28check_fk_parent_table_accessP3THDP14HA_CREATE_INFOP10Alter_infoRK25st_mysql_const_lex_string(m, l0, v5+int32(4168), l1+int32(20))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		return v22
	}
}
func F__Z21fil_flush_file_spacesv(m *base.Module) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	v5 = m.G0
	goto L1
L1:
	;
	goto L6
L3:
	;
	v123 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
	goto L1
L4:
	;
	v116 = base.AtomicRmwAnd32(m, v17, int32(92), int32(-268435457))
	goto L3
L5:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 1))))
	if v79 != 0 {
		goto L32
	} else {
		goto L33
	}
L6:
	;
	v11 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v13 = int32(18741620)
	goto L10
L7:
	;
	return
L8:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L30
	} else {
		goto L31
	}
L9:
	;
	v68 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L7
L10:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v17 == int32(18741620) {
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v26 = int32(1)
	v28 = base.AtomicRmwAdd32(m, v17, int32(92), v26)
	v30 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v33 = v26
	goto L14
L12:
	;
	v21 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(92), 4)))))
	if v21&int32(1342177280) != int32(268435456) {
		v13 = v17
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v39 = base.AtomicRmwCmpxchg32(m, v17, int32(92), v33, v33|int32(268435456))
	if v33 != v39 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18741616, 0, 1))))
	if v49 != 0 {
		goto L4
	} else {
		goto L21
	}
L16:
	;
	if v39&int32(1073741824) != 0 {
		goto L3
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	if v39&int32(268435456) == int32(0) {
		v33 = v39
		goto L14
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v50 = int32(0)
	v53 = base.AtomicRmwAdd32(m, v50, int32(27618852), int32(1))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
	if v54 == v50 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v58 = v54
	goto L23
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	if v61 != int32(-1) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L5
L25:
	;
	v64 = F__Z18os_file_flush_funci(m, v61)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4)))
	if v66 != 0 {
		v58 = v66
		goto L23
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	goto L24
L30:
	;
	return
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	goto L35
L33:
	;
	goto L34
L34:
	;
	v109 = base.AtomicRmwSub32(m, int32(0), int32(27618852), int32(1))
	goto L4
L35:
	;
	v81 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 1))))
	if v82 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L34
L38:
	;
	v85 = int32(18741628)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741628, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741628, 0, 4))) = v87 - int32(1)
	v91 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 1))) = uint8(v91)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4))) = v93
	goto L40
L39:
	;
	goto L40
L40:
	;
	v100 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L36
}
func F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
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
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618848, 0, 4)))
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v23
L2:
	;
	v12 = l0
	goto L4
L3:
	;
	v12 = v11
	goto L4
L4:
	;
	v13 = F_strlen(m, v12)
	mBase = m.M
	v14 = int32(2)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(v14)%32))), 18741696, 4)))
	v17 = F_strlen(m, v16)
	mBase = m.M
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v23 = F___wrap_malloc(m, v13+v17+v19+v14)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v23 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v29 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v59 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v23)), 0, 1))) = uint8(v59)
	if l3 == v59 {
		v92 = v56
		v94 = v29
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v37 != int32(46) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v33 != int32(47) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v56 = int32(0)
	goto L8
L12:
	;
	if v13 == int32(0) {
		v56 = v13
		goto L8
	} else {
		goto L20
	}
L13:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if v40 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v44 = base.B2i32(v40 != int32(47))
	goto L16
L15:
	;
	v44 = int32(0)
	goto L16
L16:
	;
	if v44 != 0 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	if v29 == int32(0) {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if v48 != int32(46) {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v56 = int32(0)
	goto L8
L20:
	;
	base.MemoryCopy(m, v23, v12, v13)
	v56 = v13
	goto L8
L21:
	;
	if v94 != 0 {
		goto L30
	} else {
		goto L31
	}
L22:
	;
	v66 = F_strlen(m, v23)
	mBase = m.M
	v73 = v66 + int32(1)
	goto L25
L23:
	;
	if v85 == int32(0) {
		v92 = v56
		v94 = v29
		goto L21
	} else {
		goto L29
	}
L24:
	;
	goto L23
L25:
	;
	v75 = int32(0)
	if v73 == v75 {
		v85 = v75
		goto L24
	} else {
		goto L27
	}
L26:
	;
	v85 = v80
	goto L24
L27:
	;
	v79 = v73 - int32(1)
	v80 = v79 + v23
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v81 != int32(47) {
		v73 = v79
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v88 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v88)
	v90 = F_strlen(m, v23)
	mBase = m.M
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v92 = v90
	v94 = v91
	goto L21
L30:
	;
	if v92 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v120 = v92
	goto L32
L32:
	;
	if base.Ui32(v120) <= base.Ui32(v17) {
		goto L41
	} else {
		goto L42
	}
L33:
	;
	if v94 != 0 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v111 = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v98 = v92 + v23
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98-int32(1))), 0, 1))))
	if v101 == int32(47) {
		v111 = v92
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v104 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v104)
	v107 = v92 + int32(1)
	v109 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v107)), 0, 1))) = uint8(v109)
	v111 = v107
	goto L33
L38:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	base.MemoryCopy(m, v111+v23, v114, v94)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v116 = v111 + v94
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v116)), 0, 1))) = uint8(v118)
	v120 = v116
	goto L32
L41:
	;
	v133 = v120 + v23
	if v17 != 0 {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v124 = v23 + (v120 - v17)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v125 != v126 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	if v17 == int32(0) {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	base.MemoryCopy(m, v124, v16, v17)
	return v23
L45:
	;
	base.MemoryCopy(m, v133, v16, v17)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v136 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v17)), 0, 1))) = uint8(v136)
	goto L1
}
func F__Z21os_aio_pending_writesv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v3 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4)))
	F__ZNSt3__25mutex4lockEv(m, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4)))
		F__ZNSt3__25mutex6unlockEv(m, v5)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			return v18
		}
	}
}
func F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v9 = int32(base.Ui32(v5)>>(uint(int32(20))%32)) & int32(1023)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	if v11&int32(1) != 0 {
		v14 = int32(0)
		F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m, l0, l1, l2, v9, v14, v14)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			return
		}
	} else {
		v18 = int32(0)
		F__ZL30rec_init_offsets_comp_ordinaryILb0ELb1EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m, l0, l1, l2, v9, v18, v18)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			return
		}
	}
}
func F__Z21restore_prev_sj_stateyPK13st_join_tablej(m *base.Module, l0 int64, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v30 int64
	_ = v30
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 668, 4)))
	if v6 == int32(0) {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 664, 4)))
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8)))
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v10 & (v11 ^ int64(-1))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 664, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 260, 4)))
		if v17 != 0 {
			return
		} else {
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 8)))
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8)))
			v22 = v18 & (v19 ^ int64(-1))
			if l0&v22 == v22 {
				v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 280, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 280, 8))) = v25 & (v18 ^ int64(-1))
				return
			} else {
				v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 280, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 280, 8))) = v30 | v18
				return
			}
		}
	}
}
func F__Z21tablename_to_filenamePKcPcm(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v19 int32
	_ = v19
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
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v414 int32
	_ = v414
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v445 int32
	_ = v445
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v476 int32
	_ = v476
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v538 int32
	_ = v538
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v569 int32
	_ = v569
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v631 int32
	_ = v631
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v662 int32
	_ = v662
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v693 int32
	_ = v693
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v724 int32
	_ = v724
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v755 int32
	_ = v755
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v786 int32
	_ = v786
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v833 int32
	_ = v833
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v9 != int32(35) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v833
L2:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v111 = int32(512)
	v116 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v110, l0, v111, int32(18485760), l1, v111, v7+int32(12))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L30
	} else {
		goto L33
	}
L3:
	;
	v12 = int32(8913733)
	goto L6
L4:
	;
	if v53-v55 != 0 {
		goto L2
	} else {
		goto L19
	}
L6:
	;
	goto L7
L7:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v19 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	goto L4
L9:
	;
	v51 = v12
	v53 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v27 = l0 + int32(1)
	v28 = v12
	v29 = int32(8)
	v30 = v19
	goto L13
L12:
	;
	v51 = v47
	v53 = v49
	goto L8
L13:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v30 != v32 {
		v47 = v28
		v49 = v30
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v47 = v41
	v49 = int32(0)
	goto L12
L15:
	;
	if v32 == int32(0) {
		v47 = v28
		v49 = v30
		goto L12
	} else {
		goto L16
	}
L16:
	;
	if v29 == int32(0) {
		v47 = v28
		v49 = v30
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v38 = int32(1)
	v41 = v28 + v38
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v42 != 0 {
		v27 = v27 + v38
		v28 = v41
		v29 = v29 - v38
		v30 = v42
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	goto L22
L20:
	;
	v91 = v87 - l1
	if v91 == int32(0) {
		goto L2
	} else {
		goto L29
	}
L21:
	;
	goto L20
L22:
	;
	v67 = l1
	v68 = l0 + int32(9)
	v69 = int32(511)
	goto L25
L24:
	;
	v85 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v85)
	v87 = v76
	goto L21
L25:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v71)
	if v71 == int32(0) {
		v87 = v67
		goto L21
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	v75 = int32(1)
	v76 = v67 + v75
	v80 = v69 - v75
	if v80 != 0 {
		v67 = v76
		v68 = v68 + v75
		v69 = v80
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l1
	v99 = F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m, v7+int32(4), int32(1))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return int32(0)
L31:
	;
	if v99 == int32(0) {
		v833 = v91
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v105)
	v833 = v105
	goto L1
L33:
	;
	v118 = int32(0)
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16839136, 1))))
	if v120&int32(1) == v118 {
		v820 = v118
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if v820 == int32(0) {
		v833 = v116
		goto L1
	} else {
		goto L191
	}
L35:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16839136, 1))))
	if v126&int32(2) == int32(0) {
		v820 = v118
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16839136, 1))))
	if v132&int32(4) == int32(0) {
		v820 = v118
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v137 = int32(1)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v145 = int32(8754642)
	v146 = l1
	goto L40
L38:
	;
	if v166 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L44
	}
L39:
	;
	v166 = v153 - v156
	goto L38
L40:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v151)), 0, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v154)), 0, 1))))
	if v153 != v156 {
		goto L39
	} else {
		goto L42
	}
L41:
	;
	v166 = int32(0)
	goto L38
L42:
	;
	v158 = int32(1)
	if v151 != 0 {
		v145 = v145 + v158
		v146 = v146 + v158
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v176 = int32(8749923)
	v177 = l1
	goto L47
L45:
	;
	if v197 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L51
	}
L46:
	;
	v197 = v184 - v187
	goto L45
L47:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v182)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v185)), 0, 1))))
	if v184 != v187 {
		goto L46
	} else {
		goto L49
	}
L48:
	;
	v197 = int32(0)
	goto L45
L49:
	;
	v189 = int32(1)
	if v182 != 0 {
		v176 = v176 + v189
		v177 = v177 + v189
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v207 = int32(8720173)
	v208 = l1
	goto L54
L52:
	;
	if v228 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L58
	}
L53:
	;
	v228 = v215 - v218
	goto L52
L54:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v213)), 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v216)), 0, 1))))
	if v215 != v218 {
		goto L53
	} else {
		goto L56
	}
L55:
	;
	v228 = int32(0)
	goto L52
L56:
	;
	v220 = int32(1)
	if v213 != 0 {
		v207 = v207 + v220
		v208 = v208 + v220
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v238 = int32(8758531)
	v239 = l1
	goto L61
L59:
	;
	if v259 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L65
	}
L60:
	;
	v259 = v246 - v249
	goto L59
L61:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v244)), 0, 1))))
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v247)), 0, 1))))
	if v246 != v249 {
		goto L60
	} else {
		goto L63
	}
L62:
	;
	v259 = int32(0)
	goto L59
L63:
	;
	v251 = int32(1)
	if v244 != 0 {
		v238 = v238 + v251
		v239 = v239 + v251
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v269 = int32(8819038)
	v270 = l1
	goto L68
L66:
	;
	if v290 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L72
	}
L67:
	;
	v290 = v277 - v280
	goto L66
L68:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v275)), 0, 1))))
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v278)), 0, 1))))
	if v277 != v280 {
		goto L67
	} else {
		goto L70
	}
L69:
	;
	v290 = int32(0)
	goto L66
L70:
	;
	v282 = int32(1)
	if v275 != 0 {
		v269 = v269 + v282
		v270 = v270 + v282
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v300 = int32(8817303)
	v301 = l1
	goto L75
L73:
	;
	if v321 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L79
	}
L74:
	;
	v321 = v308 - v311
	goto L73
L75:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v306)), 0, 1))))
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v309)), 0, 1))))
	if v308 != v311 {
		goto L74
	} else {
		goto L77
	}
L76:
	;
	v321 = int32(0)
	goto L73
L77:
	;
	v313 = int32(1)
	if v306 != 0 {
		v300 = v300 + v313
		v301 = v301 + v313
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v331 = int32(8815362)
	v332 = l1
	goto L82
L80:
	;
	if v352 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L86
	}
L81:
	;
	v352 = v339 - v342
	goto L80
L82:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))))
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330+v337)), 0, 1))))
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330+v340)), 0, 1))))
	if v339 != v342 {
		goto L81
	} else {
		goto L84
	}
L83:
	;
	v352 = int32(0)
	goto L80
L84:
	;
	v344 = int32(1)
	if v337 != 0 {
		v331 = v331 + v344
		v332 = v332 + v344
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v362 = int32(8813980)
	v363 = l1
	goto L89
L87:
	;
	if v383 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L93
	}
L88:
	;
	v383 = v370 - v373
	goto L87
L89:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361+v368)), 0, 1))))
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361+v371)), 0, 1))))
	if v370 != v373 {
		goto L88
	} else {
		goto L91
	}
L90:
	;
	v383 = int32(0)
	goto L87
L91:
	;
	v375 = int32(1)
	if v368 != 0 {
		v362 = v362 + v375
		v363 = v363 + v375
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v393 = int32(8813260)
	v394 = l1
	goto L96
L94:
	;
	if v414 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L100
	}
L95:
	;
	v414 = v401 - v404
	goto L94
L96:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v399)), 0, 1))))
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v402)), 0, 1))))
	if v401 != v404 {
		goto L95
	} else {
		goto L98
	}
L97:
	;
	v414 = int32(0)
	goto L94
L98:
	;
	v406 = int32(1)
	if v399 != 0 {
		v393 = v393 + v406
		v394 = v394 + v406
		goto L96
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v424 = int32(8810978)
	v425 = l1
	goto L103
L101:
	;
	if v445 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L107
	}
L102:
	;
	v445 = v432 - v435
	goto L101
L103:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))))
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v430)), 0, 1))))
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))))
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v433)), 0, 1))))
	if v432 != v435 {
		goto L102
	} else {
		goto L105
	}
L104:
	;
	v445 = int32(0)
	goto L101
L105:
	;
	v437 = int32(1)
	if v430 != 0 {
		v424 = v424 + v437
		v425 = v425 + v437
		goto L103
	} else {
		goto L106
	}
L106:
	;
	goto L104
L107:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v455 = int32(8810533)
	v456 = l1
	goto L110
L108:
	;
	if v476 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L114
	}
L109:
	;
	v476 = v463 - v466
	goto L108
L110:
	;
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 1))))
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v461)), 0, 1))))
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))))
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v464)), 0, 1))))
	if v463 != v466 {
		goto L109
	} else {
		goto L112
	}
L111:
	;
	v476 = int32(0)
	goto L108
L112:
	;
	v468 = int32(1)
	if v461 != 0 {
		v455 = v455 + v468
		v456 = v456 + v468
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v486 = int32(8810040)
	v487 = l1
	goto L117
L115:
	;
	if v507 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L121
	}
L116:
	;
	v507 = v494 - v497
	goto L115
L117:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 1))))
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485+v492)), 0, 1))))
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485+v495)), 0, 1))))
	if v494 != v497 {
		goto L116
	} else {
		goto L119
	}
L118:
	;
	v507 = int32(0)
	goto L115
L119:
	;
	v499 = int32(1)
	if v492 != 0 {
		v486 = v486 + v499
		v487 = v487 + v499
		goto L117
	} else {
		goto L120
	}
L120:
	;
	goto L118
L121:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v517 = int32(8809500)
	v518 = l1
	goto L124
L122:
	;
	if v538 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L128
	}
L123:
	;
	v538 = v525 - v528
	goto L122
L124:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))))
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+v523)), 0, 1))))
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+v526)), 0, 1))))
	if v525 != v528 {
		goto L123
	} else {
		goto L126
	}
L125:
	;
	v538 = int32(0)
	goto L122
L126:
	;
	v530 = int32(1)
	if v523 != 0 {
		v517 = v517 + v530
		v518 = v518 + v530
		goto L124
	} else {
		goto L127
	}
L127:
	;
	goto L125
L128:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v548 = int32(8818988)
	v549 = l1
	goto L131
L129:
	;
	if v569 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L135
	}
L130:
	;
	v569 = v556 - v559
	goto L129
L131:
	;
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+v554)), 0, 1))))
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+v557)), 0, 1))))
	if v556 != v559 {
		goto L130
	} else {
		goto L133
	}
L132:
	;
	v569 = int32(0)
	goto L129
L133:
	;
	v561 = int32(1)
	if v554 != 0 {
		v548 = v548 + v561
		v549 = v549 + v561
		goto L131
	} else {
		goto L134
	}
L134:
	;
	goto L132
L135:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v579 = int32(8817278)
	v580 = l1
	goto L138
L136:
	;
	if v600 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L142
	}
L137:
	;
	v600 = v587 - v590
	goto L136
L138:
	;
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 1))))
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578+v585)), 0, 1))))
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 1))))
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578+v588)), 0, 1))))
	if v587 != v590 {
		goto L137
	} else {
		goto L140
	}
L139:
	;
	v600 = int32(0)
	goto L136
L140:
	;
	v592 = int32(1)
	if v585 != 0 {
		v579 = v579 + v592
		v580 = v580 + v592
		goto L138
	} else {
		goto L141
	}
L141:
	;
	goto L139
L142:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v610 = int32(8815348)
	v611 = l1
	goto L145
L143:
	;
	if v631 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L149
	}
L144:
	;
	v631 = v618 - v621
	goto L143
L145:
	;
	v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 1))))
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+v616)), 0, 1))))
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 1))))
	v621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+v619)), 0, 1))))
	if v618 != v621 {
		goto L144
	} else {
		goto L147
	}
L146:
	;
	v631 = int32(0)
	goto L143
L147:
	;
	v623 = int32(1)
	if v616 != 0 {
		v610 = v610 + v623
		v611 = v611 + v623
		goto L145
	} else {
		goto L148
	}
L148:
	;
	goto L146
L149:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v641 = int32(8813947)
	v642 = l1
	goto L152
L150:
	;
	if v662 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L156
	}
L151:
	;
	v662 = v649 - v652
	goto L150
L152:
	;
	v647 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 1))))
	v649 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640+v647)), 0, 1))))
	v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 1))))
	v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640+v650)), 0, 1))))
	if v649 != v652 {
		goto L151
	} else {
		goto L154
	}
L153:
	;
	v662 = int32(0)
	goto L150
L154:
	;
	v654 = int32(1)
	if v647 != 0 {
		v641 = v641 + v654
		v642 = v642 + v654
		goto L152
	} else {
		goto L155
	}
L155:
	;
	goto L153
L156:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v672 = int32(8813255)
	v673 = l1
	goto L159
L157:
	;
	if v693 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L163
	}
L158:
	;
	v693 = v680 - v683
	goto L157
L159:
	;
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 1))))
	v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671+v678)), 0, 1))))
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 1))))
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671+v681)), 0, 1))))
	if v680 != v683 {
		goto L158
	} else {
		goto L161
	}
L160:
	;
	v693 = int32(0)
	goto L157
L161:
	;
	v685 = int32(1)
	if v678 != 0 {
		v672 = v672 + v685
		v673 = v673 + v685
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L160
L163:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v703 = int32(8810957)
	v704 = l1
	goto L166
L164:
	;
	if v724 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L170
	}
L165:
	;
	v724 = v711 - v714
	goto L164
L166:
	;
	v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 1))))
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+v709)), 0, 1))))
	v712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 1))))
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+v712)), 0, 1))))
	if v711 != v714 {
		goto L165
	} else {
		goto L168
	}
L167:
	;
	v724 = int32(0)
	goto L164
L168:
	;
	v716 = int32(1)
	if v709 != 0 {
		v703 = v703 + v716
		v704 = v704 + v716
		goto L166
	} else {
		goto L169
	}
L169:
	;
	goto L167
L170:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v734 = int32(8810528)
	v735 = l1
	goto L173
L171:
	;
	if v755 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L177
	}
L172:
	;
	v755 = v742 - v745
	goto L171
L173:
	;
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 0, 1))))
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733+v740)), 0, 1))))
	v743 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 1))))
	v745 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733+v743)), 0, 1))))
	if v742 != v745 {
		goto L172
	} else {
		goto L175
	}
L174:
	;
	v755 = int32(0)
	goto L171
L175:
	;
	v747 = int32(1)
	if v740 != 0 {
		v734 = v734 + v747
		v735 = v735 + v747
		goto L173
	} else {
		goto L176
	}
L176:
	;
	goto L174
L177:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v765 = int32(8810023)
	v766 = l1
	goto L180
L178:
	;
	if v786 == int32(0) {
		v820 = v137
		goto L34
	} else {
		goto L184
	}
L179:
	;
	v786 = v773 - v776
	goto L178
L180:
	;
	v771 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 0, 1))))
	v773 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v771)), 0, 1))))
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 1))))
	v776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v774)), 0, 1))))
	if v773 != v776 {
		goto L179
	} else {
		goto L182
	}
L181:
	;
	v786 = int32(0)
	goto L178
L182:
	;
	v778 = int32(1)
	if v771 != 0 {
		v765 = v765 + v778
		v766 = v766 + v778
		goto L180
	} else {
		goto L183
	}
L183:
	;
	goto L181
L184:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v796 = int32(8809495)
	v797 = l1
	goto L187
L185:
	;
	v820 = base.B2i32(v817 == int32(0))
	goto L34
L186:
	;
	v817 = v804 - v807
	goto L185
L187:
	;
	v802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 1))))
	v804 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795+v802)), 0, 1))))
	v805 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 1))))
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795+v805)), 0, 1))))
	if v804 != v807 {
		goto L186
	} else {
		goto L189
	}
L188:
	;
	v817 = int32(0)
	goto L185
L189:
	;
	v809 = int32(1)
	if v802 != 0 {
		v796 = v796 + v809
		v797 = v797 + v809
		goto L187
	} else {
		goto L190
	}
L190:
	;
	goto L188
L191:
	;
	if base.Ui32(int32(512)) <= base.Ui32(v116+int32(4)) {
		v833 = v116
		goto L1
	} else {
		goto L192
	}
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v116)), 0, 4))) = int32(4210752)
	v833 = v116 + int32(3)
	goto L1
}
func F__Z21xa_recover_get_fieldsP3THDP4ListI4ItemEPPFcPvS5_E(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v15 = F_alloc_root(m, v13, int32(96))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		m.ExcPending = 0
		m.G0 = v11
		F__ZSt9terminatev(m)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v15 != 0 {
			v23 = F__ZN4ItemC2EP3THD(m, v15, l0)
			mBase = m.M
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = int32(18522012)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4))) = int32(16267728)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16266852)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))) = int32(8787470)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = int32(11)
		} else {
		}
		v42 = F_alloc_root(m, v13, int32(8))
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v42 == int32(0) {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v15
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(18586424)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v42
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v61
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v63 + int32(1)
			}
			v68 = F_alloc_root(m, v13, int32(96))
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v68 != 0 {
					v76 = F__ZN4ItemC2EP3THD(m, v68, l0)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = int32(18522012)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 88, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 80, 4))) = int32(16267728)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(16266852)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 56, 4))) = int32(12)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 52, 4))) = int32(8590134)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(11)
				} else {
				}
				v95 = F_alloc_root(m, v13, int32(8))
				mBase = m.M
				v96 = m.ExcPending
				if v96 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v95 == int32(0) {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v68
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(18586424)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v95
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v114
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v116 + int32(1)
					}
					v121 = F_alloc_root(m, v13, int32(96))
					mBase = m.M
					v122 = m.ExcPending
					if v122 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v121 != 0 {
							v129 = F__ZN4ItemC2EP3THD(m, v121, l0)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = int32(18522012)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 80, 4))) = int32(16267728)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(16266852)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 56, 4))) = int32(12)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 52, 4))) = int32(8590097)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = int32(11)
						} else {
						}
						v148 = F_alloc_root(m, v13, int32(8))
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
							if v148 == int32(0) {
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v121
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(18586424)
								v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v148
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v167
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v169 + int32(1)
							}
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4058, 4)))
							v176 = v174 & int32(512)
							if l2 != 0 {
								if v176 != 0 {
									v179 = int32(16663)
								} else {
									v179 = int32(16664)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v179
							} else {
							}
							v182 = F_alloc_root(m, v13, int32(84))
							mBase = m.M
							v183 = m.ExcPending
							if v183 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v182 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8710707)
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
									v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521988, 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(0)
									if v176 != 0 {
										v204 = int32(18485088)
									} else {
										v204 = int32(18521900)
									}
									v206 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v182, l0, v11, v11+int32(8), v204, int32(6))
									mBase = m.M
									v207 = m.ExcPending
									if v207 != 0 {
										return
									} else {
										if v176 != 0 {
											v212 = v195 * int32(285)
										} else {
											v212 = v197 << (uint(int32(7)) % 32)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4))) = v212
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 80, 4))) = int32(16284916)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = int32(16284036)
										v222 = F_alloc_root(m, v13, int32(8))
										mBase = m.M
										v223 = m.ExcPending
										if v223 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v229 = m.ExcPending
											if v229 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v222 == int32(0) {
												v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = v182
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = int32(18586424)
												v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v222
												v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v241
												v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v243 + int32(1)
											}
											m.G0 = v11 + int32(16)
											return
										}
									}
								} else {
									v222 = F_alloc_root(m, v13, int32(8))
									mBase = m.M
									v223 = m.ExcPending
									if v223 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v229 = m.ExcPending
										if v229 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v222 == int32(0) {
											v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = v182
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = int32(18586424)
											v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v222
											v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v241
											v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v243 + int32(1)
										}
										m.G0 = v11 + int32(16)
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

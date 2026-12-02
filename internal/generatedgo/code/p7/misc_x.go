package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_X509PrintSignature_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v348 int32
	_ = v348
	v12 = m.G0
	v14 = v12 - int32(320)
	m.G0 = v14
	if l2 <= int32(0) {
		v348 = int32(1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(320)
	return v348
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4))) = int32(8927432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 4))) = int32(8951523)
	v31 = F_snprintf(m, v14+int32(240), int32(80), int32(8505577), v14+int32(96))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	if l4 != 0 {
		goto L20
	} else {
		goto L21
	}
L4:
	;
	v82 = int32(0)
	v84 = v82
	v85 = v80
	v88 = v82
	goto L3
L5:
	;
	v80 = int32(0)
	goto L4
L6:
	;
	return int32(0)
L7:
	;
	if int32(79) < v31 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v39 = F_wolfSSL_BIO_write(m, l0, v14+int32(240), v31)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v39 <= int32(0) {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v43 = int32(0)
	v45 = F_wolfSSL_OBJ_nid2obj_ex(m, l3, v43)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if v45 == int32(0) {
		v80 = v43
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v49 = int32(0)
	v54 = F_wolfSSL_OBJ_obj2txt(m, v14+int32(240), int32(80), v45, v49)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	v84 = v49
	v85 = v45
	v88 = int32(0)
	goto L3
L14:
	;
	if v54 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = v14 + int32(240)
	v67 = F_snprintf(m, v14+int32(128), int32(100), int32(8934758), v14+int32(80))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	if int32(99) < v67 {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v73 = F_wolfSSL_BIO_write(m, l0, v14+int32(128), v67)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v76 = base.B2i32(int32(0) < v73)
	v84 = v76
	v85 = v45
	v88 = v76
	goto L3
L19:
	;
	F_wolfSSL_Free(m, v85)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L6
	} else {
		goto L93
	}
L20:
	;
	if v85 == int32(0) {
		v348 = v88
		goto L1
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v120 = int32(0)
	if v84 == v120 {
		v291 = v120
		goto L40
	} else {
		goto L41
	}
L23:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 72, 1))))
	if v91&int32(2) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v94 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 68, 4)))
	if v100 != 0 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	F_wolfSSL_Free(m, v94)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L6
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = int32(0)
	goto L26
L30:
	;
	goto L29
L31:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 32, 1))))
	if v101&int32(1) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 72, 1))))
	if v117&int32(1) != 0 {
		v335 = v88
		goto L19
	} else {
		goto L39
	}
L34:
	;
	F_wolfSSL_Free(m, v100)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L6
	} else {
		goto L38
	}
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
	if v106 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	F_wolfSSL_Free(m, v106)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	goto L34
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 68, 4))) = int32(0)
	goto L33
L39:
	;
	v348 = v88
	goto L1
L40:
	;
	if v85 == int32(0) {
		v348 = v291
		goto L1
	} else {
		goto L76
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = int32(8951523)
	v126 = l5 + int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v126
	v134 = F_snprintf(m, v14+int32(128), int32(100), int32(8505376), v14-int32(-64))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	if int32(99) < v134 {
		v291 = v120
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v138
	v146 = F_snprintf(m, v14+int32(122), int32(6), int32(8421760), v14+int32(48))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L6
	} else {
		goto L44
	}
L44:
	;
	if int32(5) < v146 {
		v291 = v120
		goto L40
	} else {
		goto L45
	}
L45:
	;
	if int32(99)-v134 <= v146 {
		v291 = v120
		goto L40
	} else {
		goto L46
	}
L46:
	;
	if v146|v134 < int32(0) {
		v291 = v120
		goto L40
	} else {
		goto L47
	}
L47:
	;
	if v146 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	base.MemoryCopy(m, v14+int32(128)+v134, v14+int32(122), v146)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v162 = v146 + v134
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+(v14+int32(128)))), 0, 1))) = uint8(v166)
	if l2 != int32(1) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v170 = int32(1)
	v177 = l1 + v170
	v179 = v170
	v180 = int32(-1)
	v181 = v162
	v186 = l2 - v170
	goto L54
L52:
	;
	v268 = v162
	goto L53
L53:
	;
	if v268 <= int32(0) {
		v291 = int32(1)
		goto L40
	} else {
		goto L74
	}
L54:
	;
	v187 = int32(18)
	v188 = base.I32_div_u_s(v179, v187)
	if v180+v188*v187 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v268 = v249
	goto L53
L56:
	;
	if int32(99)-v236 <= v235 {
		v291 = v120
		goto L40
	} else {
		goto L68
	}
L57:
	;
	v196 = F_wolfSSL_BIO_write(m, l0, v14+int32(128), v181)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L6
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v223
	v231 = F_snprintf(m, v14+int32(122), int32(6), int32(8421759), v14+int32(32))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L6
	} else {
		goto L66
	}
L60:
	;
	if v196 <= int32(0) {
		v291 = v120
		goto L40
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(8951523)
	v209 = F_snprintf(m, v14+int32(128), int32(100), int32(8505374), v14+int32(16))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L6
	} else {
		goto L62
	}
L62:
	;
	if int32(99) < v209 {
		v291 = v120
		goto L40
	} else {
		goto L63
	}
L63:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v213
	v219 = F_snprintf(m, v14+int32(122), int32(6), int32(8421760), v14)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L6
	} else {
		goto L64
	}
L64:
	;
	if v219 <= int32(5) {
		v235 = v219
		v236 = v209
		goto L56
	} else {
		goto L65
	}
L65:
	;
	v291 = v120
	goto L40
L66:
	;
	if int32(5) < v231 {
		v291 = v120
		goto L40
	} else {
		goto L67
	}
L67:
	;
	v235 = v231
	v236 = v181
	goto L56
L68:
	;
	if v235|v236 < int32(0) {
		v291 = v120
		goto L40
	} else {
		goto L69
	}
L69:
	;
	if v235 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	base.MemoryCopy(m, v14+int32(128)+v236, v14+int32(122), v235)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v249 = v235 + v236
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+(v14+int32(128)))), 0, 1))) = uint8(v253)
	v255 = int32(1)
	v262 = v186 - v255
	if v262 != 0 {
		v177 = v177 + v255
		v179 = v179 + v255
		v180 = v180 - v255
		v181 = v249
		v186 = v262
		goto L54
	} else {
		goto L73
	}
L73:
	;
	goto L55
L74:
	;
	v279 = F_wolfSSL_BIO_write(m, l0, v14+int32(128), v268)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L6
	} else {
		goto L75
	}
L75:
	;
	v291 = base.B2i32(int32(0) < v279)
	goto L40
L76:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 72, 1))))
	if v296&int32(2) != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v299 != 0 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 68, 4)))
	if v305 != 0 {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	F_wolfSSL_Free(m, v299)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L6
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = int32(0)
	goto L79
L83:
	;
	goto L82
L84:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 32, 1))))
	if v306&int32(1) == int32(0) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 72, 1))))
	if v322&int32(1) == int32(0) {
		v348 = v291
		goto L1
	} else {
		goto L92
	}
L87:
	;
	F_wolfSSL_Free(m, v305)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L6
	} else {
		goto L91
	}
L88:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 24, 4)))
	if v311 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	F_wolfSSL_Free(m, v311)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L6
	} else {
		goto L90
	}
L90:
	;
	goto L87
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 68, 4))) = int32(0)
	goto L86
L92:
	;
	v335 = v291
	goto L19
L93:
	;
	v348 = v335
	goto L1
}

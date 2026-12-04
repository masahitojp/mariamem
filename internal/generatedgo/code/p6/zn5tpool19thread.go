package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5tpool19thread_pool_generic10add_threadEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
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
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int64
	_ = v212
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int64
	_ = v290
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v17 = v15 + v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if base.Ui32(v18) <= base.Ui32(v17) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	if v20 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if base.Ui32(v53) <= base.Ui32(v17) {
		goto L15
	} else {
		goto L16
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4)))
	if v25 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8)))
	v30 = v25 + int32(172)
	v31 = F__ZNSt3__25mutex8try_lockEv(m, v30)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	if v31 == int32(0) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 196, 1))))
	if v35 != int32(1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__ZNSt3__25mutex6unlockEv(m, v30)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L6
	} else {
		goto L14
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	if v38 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(8))), 16, 8))) = base.I64_extend32_s(v28) * int64(1000)
	goto L9
L12:
	;
	goto L13
L13:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4))) = uint32(v28)
	goto L9
L14:
	;
	goto L3
L15:
	;
	v55 = F__ZNSt3__26chrono12system_clock3nowEv(m)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L18
	}
L16:
	;
	v78 = v53
	goto L17
L17:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v78 != v79 {
		goto L26
	} else {
		goto L27
	}
L18:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 8)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if base.Ui32(v17) < base.Ui32(v60<<(uint(int32(2))%32)) {
		v74 = int64(0)
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v55-v57 < v74 {
		goto L1
	} else {
		goto L25
	}
L20:
	;
	if base.Ui32(v17) < base.Ui32(v60<<(uint(int32(3))%32)) {
		v74 = int64(50000)
		goto L19
	} else {
		goto L21
	}
L21:
	;
	if base.Ui32(v17) < base.Ui32(v60<<(uint(int32(4))%32)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v73 = int64(100000)
	goto L24
L23:
	;
	v73 = int64(200000)
	goto L24
L24:
	;
	v74 = v73
	goto L19
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	v78 = v76
	goto L17
L26:
	;
	v81 = int32(1)
	v83 = base.AtomicRmwXchg32_8u(m, l0, int32(408), v81)
	if v83&v81 != 0 {
		goto L1
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v86 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v86)
	v89 = l0 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v89
	F__ZNSt3__25mutex4lockEv(m, v89)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L6
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v98 = base.I32_div_s(v94-v95, int32(144))
	if v93 != v98 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 56, 4))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v157
	if v166 != 0 {
		goto L42
	} else {
		goto L43
	}
L32:
	;
	F__ZNSt3__25mutex6unlockEv(m, v153)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L6
	} else {
		goto L41
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v93 + int32(1)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v93<<(uint(int32(2))%32))), 0, 4)))
	v144 = v107
	v153 = v89
	goto L32
L34:
	;
	goto L35
L35:
	;
	goto L36
L36:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, l0+int32(48), v13+int32(24))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L6
	} else {
		goto L38
	}
L37:
	;
	v131 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v124 + v131
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v124<<(uint(int32(2))%32))), 0, 4)))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v139 != v131 {
		v157 = v138
		goto L31
	} else {
		goto L40
	}
L38:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v129 = base.I32_div_s(v125-v126, int32(144))
	if v124 == v129 {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	v144 = v138
	v153 = v142
	goto L32
L41:
	;
	v157 = v144
	goto L31
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4))) = v157
	goto L44
L43:
	;
	goto L44
L44:
	;
	v171 = l0 + int32(172)
	v172 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 60, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v157
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v175 == v172 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v157
	goto L47
L46:
	;
	goto L47
L47:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v179 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(12331)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l0
	goto L48
L48:
	;
	v196 = F__ZNSt3__26threadC2IMN5tpool19thread_pool_genericEFvPNS2_11worker_dataEEJPS3_RS5_ETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSB_DpOT0_(m, v13+int32(16), v13+int32(24), v13+int32(12), v13+int32(20))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v333 = F__ZNSt3__26threadD2Ev(m, v196)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L6
	} else {
		goto L99
	}
L50:
	;
	v211 = int32(m.ExcTag)
	v212 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v211 == int32(1) {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	v198 = F__ZNSt3__26chrono12system_clock3nowEv(m)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 8))) = v198
	goto L53
L53:
	;
	F__ZNSt3__26thread6detachEv(m, v196)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L49
L55:
	;
	v203 = int32(m.ExcTag)
	v204 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v207 = F__ZNSt3__26threadD2Ev(m, v196)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L50
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	{
		m.ExcTag = uint32(v203)
		m.ExcVals[0] = uint64(v204)
		m.ExcPending = 1
	}
	goto L50
L58:
	;
	v216 = int32(v212)
	m.G0 = v13
	v218 = m.G1
	v220 = v218 + int32(356)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = int32(16858280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = int32(0)
	F__Unwind_CallPersonality(m, v216)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L6
	} else {
		goto L60
	}
L59:
	;
	m.ExcPending = 1
	goto L6
L60:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	if v227 == int32(1) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27549888, 0, 1))))
	if v304 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L62:
	;
	v230 = F___cxa_begin_catch(m, v216)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L6
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	{
		m.ExcTag = uint32(v211)
		m.ExcVals[0] = uint64(v212)
		m.ExcPending = 1
	}
	goto L6
L65:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v232 == v233 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = v253 - int32(1)
	goto L76
L67:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v235
	if v235 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 56, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	if v242 == v232 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 56, 4))) = int32(0)
	goto L66
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = int32(0)
	goto L66
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 60, 4))) = int32(0)
	goto L66
L74:
	;
	goto L75
L75:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 56, 4))) = v241
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 60, 4))) = v249
	goto L66
L76:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	F__ZNSt3__25mutex4lockEv(m, v89)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v289 = int32(m.ExcTag)
	v290 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	goto L88
L79:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 100, 4)))
	v262 = v260 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 100, 4))) = v262
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 72, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 76, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v262<<(uint(int32(2))%32))), 0, 4))) = v257
	v273 = base.I32_div_s(v265-v264, int32(144))
	if v273 != v260 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	F__ZNSt3__25mutex6unlockEv(m, v89)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L78
	} else {
		goto L87
	}
L81:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 100, 4)))
	if v275 != 0 {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(48))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L78
	} else {
		goto L86
	}
L84:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 96, 4)))
	if v276 == int32(0) {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	goto L80
L87:
	;
	goto L61
L88:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	{
		m.ExcTag = uint32(v289)
		m.ExcVals[0] = uint64(v290)
		m.ExcPending = 1
	}
	goto L6
L90:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L6
	} else {
		goto L92
	}
L91:
	;
	goto L89
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L93:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 4)))
	v309 = m.T0[v308].(func(*base.Module, int32) int32)(m, v230)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L6
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v327 = int32(0)
	base.AtomicStore32_8(m, l0, int32(408), v327)
	F___cxa_end_catch(m)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L6
	} else {
		goto L98
	}
L96:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v311 + v312
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v319 = F_fprintf(m, v317, int32(8931572), v13)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L6
	} else {
		goto L97
	}
L97:
	;
	v322 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27549888, 0, 1))) = uint8(v322)
	goto L95
L98:
	;
	goto L1
L99:
	;
	goto L1
}
func F__ZN5tpool19thread_pool_generic12create_timerEPFvPvES1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v55 int32
	_ = v55
	v8 = F__Znwm(m, int32(208))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16858460)
		v16 = v8 + int32(60)
		v18 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(12335)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16858200)
		base.MemoryFill(m, v8+int32(76), v18, int32(84))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 164, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 4))) = l1
		v33, v33__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(176), v33, v33__h)
		v36 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v36
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 200, 4))) = v36
		v40 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 196, 1))) = uint8(v40)
		v43 = v8 + int32(8)
		v45, v45__h = 0x0, 0x0
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8))) = int64(0)
		base.Simd_p_v128_store(m, v43, int32(16), v45, v45__h)
		base.Simd_p_v128_store(m, v43, int32(0), v45, v45__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 44, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4))) = int32(12337)
		v55 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 1))) = uint8(v55)
		return v8
	}
}

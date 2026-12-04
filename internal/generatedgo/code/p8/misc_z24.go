package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z24dtuple_vcol_data_missingRK8dtuple_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v14 = int32(base.Ui32(v10)>>(uint(int32(10))%32)) & int32(1023)
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v22 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v22*int32(12))), 0, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
	if v33&int32(32) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v75 = v22 + int32(1)
	if v75 != v14 {
		v22 = v75
		goto L4
	} else {
		goto L15
	}
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	v42 = int32(base.Ui32(v38)>>(uint(int32(20))%32)) & int32(1023)
	if v42 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	v46 = v15 + int32(16)
	v47 = v45
	v50 = v42
	goto L9
L9:
	;
	if v47 != v32 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L6
L11:
	;
	v64 = v50 - int32(1)
	if v64 != 0 {
		v46 = v46 + int32(20)
		v47 = v47 + int32(32)
		v50 = v64
		goto L9
	} else {
		goto L14
	}
L12:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v56 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	return int32(1)
L14:
	;
	goto L10
L15:
	;
	goto L5
}
func F__Z24fts_valid_stopword_tablePKcPS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = l0
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v7 + int32(160)
	return v388
L2:
	;
	v388 = int32(0)
	goto L1
L3:
	;
	v12 = F_strlen(m, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
	v18 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v7+int32(12), int32(0))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	F__ZN2ib5errorD2Ev(m, v31)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L5
	} else {
		goto L111
	}
L5:
	;
	return int32(0)
L6:
	;
	if v18 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v25 = v7 + int32(12)
	base.MemoryFill(m, v25, int32(0), int32(140))
	v31 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v25)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v58 = v7 + int32(12)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))))
	if v64&int32(32) != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8925130)
	goto L11
L11:
	;
	v37 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v31, v7+int32(156))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v50 = int32(m.ExcTag)
	v51 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	F__ZN2ib5errorD2Ev(m, v31)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L17
	}
L14:
	;
	v41 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v37, v7+int32(8))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8831648)
	v47 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v41, v7+int32(156))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L4
L17:
	;
	{
		m.ExcTag = uint32(v50)
		m.ExcVals[0] = uint64(v51)
		m.ExcPending = 1
	}
	goto L5
L18:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8618693, 0, 1))))
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if v145 == int32(0) {
		v168 = v144
		v169 = v145
		goto L42
	} else {
		goto L43
	}
L19:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4)))
	if v67 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	v103 = base.I32_div_s(v59-v100, int32(20))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	if v104 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = int64(0)
	goto L18
L23:
	;
	goto L24
L24:
	;
	v72 = F_strlen(m, v67)
	mBase = m.M
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	if v73 != v59 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v81 = v67
	v82 = v72
	v83 = (v59 - v73) >> (uint(int32(5)) % 32)
	goto L28
L26:
	;
	v94 = v67
	v95 = v72
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))) = v95
	goto L18
L28:
	;
	v86 = int32(1)
	v87 = v81 + v82 + v86
	v88 = F_strlen(m, v87)
	mBase = m.M
	v90 = v83 - v86
	if v90 != 0 {
		v81 = v87
		v82 = v88
		v83 = v90
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v94 = v87
	v95 = v88
	goto L27
L30:
	;
	goto L29
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = int64(0)
	goto L18
L32:
	;
	goto L33
L33:
	;
	v109 = F_strlen(m, v104)
	mBase = m.M
	if v59 != v100 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v114 = v104
	v115 = v109
	v116 = v103
	goto L37
L35:
	;
	v127 = v104
	v128 = v109
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))) = v128
	goto L18
L37:
	;
	v119 = int32(1)
	v120 = v114 + v115 + v119
	v121 = F_strlen(m, v120)
	mBase = m.M
	v123 = v116 - v119
	if v123 != 0 {
		v114 = v120
		v115 = v121
		v116 = v123
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v127 = v120
	v128 = v121
	goto L36
L39:
	;
	goto L38
L40:
	;
	F__ZN2ib5errorD2Ev(m, v178)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L5
	} else {
		goto L110
	}
L41:
	;
	if v169-v168 != 0 {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	goto L41
L43:
	;
	if v144 != v145 {
		v168 = v144
		v169 = v145
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v153 = v140 + int32(1)
	v154 = int32(8618694)
	goto L45
L45:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v158 == int32(0) {
		v168 = v157
		v169 = v158
		goto L42
	} else {
		goto L47
	}
L46:
	;
	v168 = v157
	v169 = v158
	goto L42
L47:
	;
	v161 = int32(1)
	if v157 == v158 {
		v153 = v153 + v161
		v154 = v154 + v161
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v172 = v7 + int32(12)
	base.MemoryFill(m, v172, int32(0), int32(140))
	v178 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v172)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L5
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 1))))
	switch v205 - int32(1) {
	case 0, 11:
		goto L61
	default:
		goto L62
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8925090)
	goto L53
L53:
	;
	v184 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v178, v7+int32(156))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v197 = int32(m.ExcTag)
	v198 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	F__ZN2ib5errorD2Ev(m, v178)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L59
	}
L56:
	;
	v188 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v184, v7+int32(8))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8863569)
	v194 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v188, v7+int32(156))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L40
L59:
	;
	{
		m.ExcTag = uint32(v197)
		m.ExcVals[0] = uint64(v198)
		m.ExcPending = 1
	}
	goto L5
L60:
	;
	F__ZN2ib5errorD2Ev(m, v215)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L5
	} else {
		goto L109
	}
L61:
	;
	if l1 != 0 {
		goto L71
	} else {
		goto L72
	}
L62:
	;
	v209 = v7 + int32(12)
	base.MemoryFill(m, v209, int32(0), int32(140))
	v215 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v209)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8925050)
	goto L64
L64:
	;
	v221 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v215, v7+int32(156))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v234 = int32(m.ExcTag)
	v235 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	F__ZN2ib5errorD2Ev(m, v215)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L5
	} else {
		goto L70
	}
L67:
	;
	v225 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v221, v7+int32(8))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8631354)
	v231 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v225, v7+int32(156))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L60
L70:
	;
	{
		m.ExcTag = uint32(v234)
		m.ExcVals[0] = uint64(v235)
		m.ExcPending = 1
	}
	goto L5
L71:
	;
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 76, 2))))
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(78))), 0, 1))))
	v247 = v241 | v244<<(uint(int32(16))%32)
	if v247&int32(1048575) != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	v344 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 2, 2))))
	v346 = v344 & int32(32767)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = v346
	v349 = F_get_charset(m, v346, int32(16))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L5
	} else {
		goto L99
	}
L74:
	;
	v251 = v7 + int32(12)
	v258 = v204 + int32(base.Ui32(v247)>>(uint(int32(10))%32))&int32(1023)*int32(20)
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 1, 1))))
	if v263&int32(32) != 0 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	v341 = int32(8618693)
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v341
	goto L73
L77:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v341 = v339
	goto L76
L78:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4)))
	if v266 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	v302 = base.I32_div_s(v258-v299, int32(20))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	if v303 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 8))) = int64(0)
	goto L77
L82:
	;
	goto L83
L83:
	;
	v271 = F_strlen(m, v266)
	mBase = m.M
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	if v272 != v258 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v280 = v266
	v281 = v271
	v282 = (v258 - v272) >> (uint(int32(5)) % 32)
	goto L87
L85:
	;
	v293 = v266
	v294 = v271
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = v293
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4))) = v294
	goto L77
L87:
	;
	v285 = int32(1)
	v286 = v280 + v281 + v285
	v287 = F_strlen(m, v286)
	mBase = m.M
	v289 = v282 - v285
	if v289 != 0 {
		v280 = v286
		v281 = v287
		v282 = v289
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v293 = v286
	v294 = v287
	goto L86
L89:
	;
	goto L88
L90:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 8))) = int64(0)
	goto L77
L91:
	;
	goto L92
L92:
	;
	v308 = F_strlen(m, v303)
	mBase = m.M
	if v258 != v299 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v313 = v303
	v314 = v308
	v315 = v302
	goto L96
L94:
	;
	v326 = v303
	v327 = v308
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = v326
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4))) = v327
	goto L77
L96:
	;
	v318 = int32(1)
	v319 = v313 + v314 + v318
	v320 = F_strlen(m, v319)
	mBase = m.M
	v322 = v315 - v318
	if v322 != 0 {
		v313 = v319
		v314 = v320
		v315 = v322
		goto L96
	} else {
		goto L98
	}
L97:
	;
	v326 = v319
	v327 = v320
	goto L95
L98:
	;
	goto L97
L99:
	;
	if v349 != 0 {
		v388 = v349
		goto L1
	} else {
		goto L100
	}
L100:
	;
	v352 = v7 + int32(12)
	base.MemoryFill(m, v352, int32(0), int32(140))
	v358 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v352)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L5
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8921081)
	goto L102
L102:
	;
	v364 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v358, v7+int32(156))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	F__ZN2ib5fatalD2Ev(m, v358)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L5
	} else {
		goto L108
	}
L104:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZN2ib5fatalD2Ev(m, v358)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L5
	} else {
		goto L107
	}
L105:
	;
	v368 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v364, v7+int32(152))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	goto L103
L107:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	goto L2
L110:
	;
	goto L2
L111:
	;
	goto L2
}
func F__Z24init_global_client_statsv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v1 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398228, 0, 4)))
	v12 = F_my_hash_init2(m, v1, int32(27501392), v1, int32(18485312), v6, v1, v1, int32(11813), int32(663), v1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		return
	}
}
func F__Z24lock_update_node_pointerPK11buf_block_tS1_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(168))), 0, 4)))
	v17 = v15 + int32(99)
	v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
	if v18 < int32(0) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
		v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 97, 2))))
		v26 = int32(8)
		if v25 != 0 {
			v36 = (v22 - int32(1)) & (v17 + (v25<<(uint(v26)%32)|int32(base.Ui32(v25)>>(uint(v26)%32)))&int32(65535))
		} else {
			v36 = int32(0)
		}
		v47 = v36
		v49 = int32(-4)
	} else {
		v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
		v39 = int32(8)
		v47 = (v38<<(uint(v39)%32) | int32(base.Ui32(v38)>>(uint(v39)%32))) & int32(65535)
		v49 = int32(-5)
	}
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+(v47+v15))), 0, 2))))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v58 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v11+int32(8), int32(27587688), v56, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		v78 = l0
		v79 = int32(m.ExcTag)
		v80 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		F__ZN14LockMultiGuardD2Ev(m, v78)
		mBase = m.M
		v84 = m.ExcPending
		if v84 != 0 {
		} else {
			{
				m.ExcTag = uint32(v79)
				m.ExcVals[0] = uint64(v80)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(168))), 0, 4)))
		v66 = int32(8)
		F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m, v60, v57, v62, v56, v65, int32(base.Ui32((v52<<(uint(v66)%32)|int32(base.Ui32(v52)>>(uint(v66)%32)))&int32(65528))>>(uint(int32(3))%32)), int32(1))
		mBase = m.M
		v77 = m.ExcPending
		if v77 != 0 {
			v78 = v58
			v79 = int32(m.ExcTag)
			v80 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			F__ZN14LockMultiGuardD2Ev(m, v78)
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
			} else {
				{
					m.ExcTag = uint32(v79)
					m.ExcVals[0] = uint64(v80)
					m.ExcPending = 1
				}
			}
			return
		} else {
			F__ZN14LockMultiGuardD2Ev(m, v58)
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
				return
			} else {
				m.G0 = v11 + int32(16)
				return
			}
		}
	}
}
func F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	var v11 int64
	_ = v11
	var v15 int64
	_ = v15
	var v23 int32
	_ = v23
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	v4 = int32(0)
	v6 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v7 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v11 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v15 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v6 | v7<<(uint(int64(8))%64) | v11<<(uint(int64(16))%64) | v15<<(uint(int64(24))%64)
	if base.Ui32(int32(6)) < base.Ui32(l2) {
		v62 = v4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v62
	} else {
		v23 = int32(1) << (uint(l2) % 32)
		if v23&int32(6) == int32(0) {
			if v23&int32(24) != 0 {
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
				v55 = (v48 | v49<<(uint(int32(8))%32)) * int32(100)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(int32(2))%32))), 16951696, 4)))
				if base.Ui32(v55) <= base.Ui32(v59) {
				} else {
					v62 = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v62
				}
			} else {
				if int32(1)<<(uint(l2)%32)&int32(96) == int32(0) {
					v62 = v4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v62
				} else {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
					v55 = v36 | v37<<(uint(int32(8))%32) | v41<<(uint(int32(16))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(int32(2))%32))), 16951696, 4)))
					if base.Ui32(v55) <= base.Ui32(v59) {
					} else {
						v62 = v59
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v62
					}
				}
			}
		} else {
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
			v55 = v45 * int32(10000)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(int32(2))%32))), 16951696, 4)))
			if base.Ui32(v55) <= base.Ui32(v59) {
			} else {
				v62 = v59
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v62
			}
		}
	}
	return
}
func F__Z24read_hex_bucket_endpointP16st_json_engine_tP5FieldP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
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
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v204 int32
	_ = v204
	v11 = m.G0
	v13 = v11 - int32(160)
	m.G0 = v13
	v15 = int32(1)
	v16 = F_json_read_value(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(160)
	return v204
L2:
	;
	return int32(0)
L3:
	;
	if v16 != 0 {
		v204 = v15
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v20 != int32(3) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v32 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))) = uint16(v32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 8))) = int64(549755813888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v13 + int32(26)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	goto L11
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(8602549)
	v204 = v15
	goto L1
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v23 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v24&int32(1) == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))))
	if v182 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L11:
	;
	v49 = v24
	v50 = v43
	v51 = v43
	goto L15
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v150
	goto L10
L13:
	;
	v157 = int32(m.ExcTag)
	v158 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))))
	if v161 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L14:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 444, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L13
	} else {
		goto L28
	}
L15:
	;
	v54 = v49 + v50
	if base.Ui32(v54) <= base.Ui32(v51) {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(8602549)
	goto L10
L17:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v58 = v56 - int32(48)
	if base.Ui32(v58&int32(255)) <= base.Ui32(int32(9)) {
		v74 = v58
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 1))))
	if base.Ui32(int32(10)) <= base.Ui32((v77-int32(48))&int32(255)) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v65 = v56 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32((v65-int32(97))&int32(255)) {
		v74 = int32(-1)
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v74 = v65 - int32(87)
	goto L18
L21:
	;
	goto L16
L22:
	;
	v86 = v77 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32((v86-int32(97))&int32(255)) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	v93 = v77
	v94 = int32(-48)
	goto L24
L24:
	;
	if v74 == int32(-1) {
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v93 = v86
	v94 = int32(-87)
	goto L24
L26:
	;
	v98 = int32(4)
	v100 = v93 + v94 | v74<<(uint(v98)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 159, 1))) = uint8(v100)
	v107 = F__ZN6String6appendEPKcm(m, v13+v98, v13+int32(159), int32(1))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v49 = v111
	v50 = v112
	v51 = v51 + int32(2)
	goto L15
L28:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 52, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v117, v118, v121)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 152, 4)))
	v129 = m.T0[v128].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	v132 = l2 + int32(4)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v133 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v136 = base.B2i32(base.Ui32(v129) <= base.Ui32(v133))
	goto L33
L32:
	;
	v136 = int32(0)
	goto L33
L33:
	;
	if v136 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v139 = F__ZN13Binary_string10real_allocEm(m, v132, v129)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L13
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 228, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L13
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 396, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v141, v144, v146, int32(0))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L13
	} else {
		goto L39
	}
L39:
	;
	goto L12
L40:
	;
	v164 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))) = uint8(v164)
	goto L43
L41:
	;
	goto L42
L42:
	;
	{
		m.ExcTag = uint32(v157)
		m.ExcVals[0] = uint64(v158)
		m.ExcPending = 1
	}
	goto L2
L43:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	F_my_free(m, v166)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L42
L45:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L2
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))) = uint8(v185)
	goto L51
L49:
	;
	goto L50
L50:
	;
	v204 = base.B2i32(base.Ui32(v51) < base.Ui32(v54))
	goto L1
L51:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	F_my_free(m, v187)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L50
L53:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L2
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z24rtr_merge_and_update_mbrP9btr_cur_tS0_PtS1_PhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 float64
	_ = v22
	var v23 int32
	_ = v23
	var v24 float64
	_ = v24
	var v26 float64
	_ = v26
	var v28 float64
	_ = v28
	var v29 float64
	_ = v29
	var v30 float64
	_ = v30
	var v31 float64
	_ = v31
	var v32 float64
	_ = v32
	var v33 float64
	_ = v33
	var v36 float64
	_ = v36
	var v39 float64
	_ = v39
	var v43 float64
	_ = v43
	var v46 float64
	_ = v46
	var v50 float64
	_ = v50
	var v53 float64
	_ = v53
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	v17 = m.G0
	v19 = v17 - int32(48)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v24 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	if base.F64_lt(v22, v24) != 0 {
		v26 = v22
	} else {
		v26 = v24
	}
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = v26
	v28 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
	v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8)))
	v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
	v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 8)))
	v32 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8)))
	v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8)))
	if base.F64_ne(v22, v24) != 0 {
		if base.F64_lt(v30, v33) != 0 {
			v36 = v33
		} else {
			v36 = v30
		}
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8))) = v36
		if base.F64_gt(v29, v32) != 0 {
			v43 = v32
		} else {
			v43 = v29
		}
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = v43
		if base.F64_lt(v28, v31) != 0 {
			v50 = v31
		} else {
			v50 = v28
		}
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8))) = v50
		F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m, l0, l2, l1, l3, v19+int32(8), int32(0), l4)
		mBase = m.M
		v60 = m.ExcPending
		if v60 != 0 {
			return
		} else {
			m.G0 = v19 + int32(48)
			return
		}
	} else {
		if base.F64_lt(v30, v33) != 0 {
			v39 = v33
		} else {
			v39 = v30
		}
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8))) = v39
		if base.F64_eq(v30, v33) != 0 {
			if base.F64_gt(v29, v32) != 0 {
				v46 = v32
			} else {
				v46 = v29
			}
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = v46
			if base.F64_eq(v29, v32) != 0 {
				if base.F64_lt(v28, v31) != 0 {
					v53 = v31
				} else {
					v53 = v28
				}
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8))) = v53
				if base.F64_eq(v28, v31) != 0 {
					v66 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v19+int32(44), int32(1), l1, int32(16), int32(0), l4)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
						if v68 != 0 {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733189), int32(8705476), int32(1851))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v66 != 0 {
								m.G0 = v19 + int32(48)
								return
							} else {
								v70 = F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m, l1, int32(0), l4)
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return
								} else {
									m.G0 = v19 + int32(48)
									return
								}
							}
						}
					}
				} else {
					F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m, l0, l2, l1, l3, v19+int32(8), int32(0), l4)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return
					} else {
						m.G0 = v19 + int32(48)
						return
					}
				}
			} else {
				if base.F64_lt(v28, v31) != 0 {
					v50 = v31
				} else {
					v50 = v28
				}
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8))) = v50
				F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m, l0, l2, l1, l3, v19+int32(8), int32(0), l4)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return
				} else {
					m.G0 = v19 + int32(48)
					return
				}
			}
		} else {
			if base.F64_gt(v29, v32) != 0 {
				v43 = v32
			} else {
				v43 = v29
			}
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = v43
			if base.F64_lt(v28, v31) != 0 {
				v50 = v31
			} else {
				v50 = v28
			}
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8))) = v50
			F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m, l0, l2, l1, l3, v19+int32(8), int32(0), l4)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				m.G0 = v19 + int32(48)
				return
			}
		}
	}
}
func F__Z24trx_roll_report_progressv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	v5 = m.G0
	v7 = v5 - int32(176)
	m.G0 = v7
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = int64(0)
	v19 = int64(1000000000)
	v22 = F___wasi_clock_time_get(m, int32(0), v19, v14+int32(8))
	mBase = m.M
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
	v25 = base.I64_div_u_s(v23, v19)
	m.G0 = v14 + int32(16)
	v31 = F___pthread_mutex_lock(m, int32(18739328))
	mBase = m.M
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739408, 0, 8)))
	v35 = v25 - v34
	if int64(15) <= v35 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739408, 0, 8))) = v25
	} else {
	}
	v41 = base.B2i32(int64(14) < v35)
	v43 = F___pthread_mutex_unlock(m, int32(18739328))
	mBase = m.M
	if int64(14) < v35 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 160, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = int32(0)
		v48 = F__Z11current_trxv(m)
		mBase = m.M
		v49 = m.ExcPending
		if v49 != 0 {
			v67 = v41
			v69 = int32(m.ExcTag)
			v70 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
			if v73 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v73
				if v73 == int32(0) {
				} else {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v78 == int32(0) {
					} else {
						v82 = F_malloc_usable_size(m, v73)
						mBase = m.M
						v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
					}
				}
				F_dlfree(m, v73)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v69)
				m.ExcVals[0] = uint64(v70)
				m.ExcPending = 1
			}
			return
		} else {
			v54 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18673076), int32(0), 4)))))
			v60 = F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_(m, v7+int32(12), v54+int32(32), int32(12383), v7+int32(152))
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				v67 = v41
				v69 = int32(m.ExcTag)
				v70 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
				if v73 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v73
					if v73 == int32(0) {
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v78 == int32(0) {
						} else {
							v82 = F_malloc_usable_size(m, v73)
							mBase = m.M
							v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
						}
					}
					F_dlfree(m, v73)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v69)
					m.ExcVals[0] = uint64(v70)
					m.ExcPending = 1
				}
				return
			} else {
				v65 = F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m, int32(18672960), v48, int32(12382), v60)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					v67 = v60
					v69 = int32(m.ExcTag)
					v70 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
					if v73 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v73
						if v73 == int32(0) {
						} else {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v78 == int32(0) {
							} else {
								v82 = F_malloc_usable_size(m, v73)
								mBase = m.M
								v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
							}
						}
						F_dlfree(m, v73)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v69)
						m.ExcVals[0] = uint64(v70)
						m.ExcPending = 1
					}
					return
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
					if v88 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v88
						if v88 == int32(0) {
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v93 == int32(0) {
							} else {
								v97 = F_malloc_usable_size(m, v88)
								mBase = m.M
								v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
							}
						}
						F_dlfree(m, v88)
						mBase = m.M
					} else {
					}
					v103 = v7 + int32(12)
					base.MemoryFill(m, v103, int32(0), int32(140))
					v109 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v103)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 172, 4))) = int32(8929133)
						v115 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v109, v7+int32(172))
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							v138 = int32(m.ExcTag)
							v139 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZN2ib4infoD2Ev(m, v109)
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v138)
									m.ExcVals[0] = uint64(v139)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v119 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v115, v7+int32(152))
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								v138 = int32(m.ExcTag)
								v139 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZN2ib4infoD2Ev(m, v109)
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
								} else {
									{
										m.ExcTag = uint32(v138)
										m.ExcVals[0] = uint64(v139)
										m.ExcPending = 1
									}
								}
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 172, 4))) = int32(8930881)
								v125 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v119, v7+int32(172))
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									v138 = int32(m.ExcTag)
									v139 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									F__ZN2ib4infoD2Ev(m, v109)
									mBase = m.M
									v143 = m.ExcPending
									if v143 != 0 {
									} else {
										{
											m.ExcTag = uint32(v138)
											m.ExcVals[0] = uint64(v139)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v129 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v125, v7+int32(160))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										v138 = int32(m.ExcTag)
										v139 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v7
										F__ZN2ib4infoD2Ev(m, v109)
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
										} else {
											{
												m.ExcTag = uint32(v138)
												m.ExcVals[0] = uint64(v139)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 172, 4))) = int32(8458824)
										v135 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v129, v7+int32(172))
										mBase = m.M
										v136 = m.ExcPending
										if v136 != 0 {
											v138 = int32(m.ExcTag)
											v139 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v7
											F__ZN2ib4infoD2Ev(m, v109)
											mBase = m.M
											v143 = m.ExcPending
											if v143 != 0 {
											} else {
												{
													m.ExcTag = uint32(v138)
													m.ExcVals[0] = uint64(v139)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN2ib4infoD2Ev(m, v109)
											mBase = m.M
											v146 = m.ExcPending
											if v146 != 0 {
												return
											} else {
												m.G0 = v7 + int32(176)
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
	} else {
		m.G0 = v7 + int32(176)
		return
	}
}

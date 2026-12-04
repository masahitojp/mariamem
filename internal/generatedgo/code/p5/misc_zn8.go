package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8Datetime19round_or_invalidateEP3THDjPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(int32(2))%32))), 16951952, 4)))
	v8 = F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim(m, l0, l1, l3, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		if v8 == int32(0) {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l2)<<(uint(int32(3))%32))), 18550368, 4)))
			v18 = base.I32_rem_s(v12, v17)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v12 - v18
		} else {
		}
		return
	}
}
func F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int64
	_ = v186
	var v191 int64
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int64
	_ = v206
	var v209 int64
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int64
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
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
	var v255 int64
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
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
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v421 int32
	_ = v421
	v5 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(128)
	m.G0 = v17
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
	goto L2
L1:
	;
	m.G0 = v17 + int32(128)
	return v421
L2:
	;
	v24 = F__Z19check_stack_overrunP3THDlPh(m, v22, int32(16000))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v24 != 0 {
		v421 = v5
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v28 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v421 = int32(0)
	goto L1
L7:
	;
	v364 = F__ZN13Binary_string7reserveEmm(m, l3+int32(4), int32(5), int32(512))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L3
	} else {
		goto L138
	}
L8:
	;
	v352 = F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m, l0, v350, l2, l3)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L3
	} else {
		goto L135
	}
L9:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v345 != 0 {
		goto L6
	} else {
		goto L134
	}
L10:
	;
	v31 = F_json_scan_next(m, l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(1)
	goto L6
L13:
	;
	if v31 != 0 {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v41 = v5
	v42 = v5
	v43 = v5
	v45 = v5
	goto L15
L15:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v49 != int32(1) {
		goto L9
	} else {
		goto L17
	}
L16:
	;
	goto L9
L17:
	;
	v53 = F_json_read_keyname_chr(m, l1)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	if v53 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v57 = int32(1)
	goto L21
L20:
	;
	v57 = int32(0)
	goto L21
L21:
	;
	v62 = v57
	v64 = v41
	v65 = v42
	v66 = v43
	v68 = v45
	v69 = int32(0)
	goto L23
L22:
	;
	v323 = F_json_skip_key(m, l1)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L3
	} else {
		goto L130
	}
L23:
	;
	if v62 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v315 != 0 {
		goto L6
	} else {
		goto L129
	}
L25:
	;
	v74 = int32(0)
	v80 = v74
	goto L29
L26:
	;
	goto L27
L27:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v110 != 0 {
		goto L6
	} else {
		goto L35
	}
L28:
	;
	v62 = int32(1)
	v69 = v108
	goto L23
L29:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v90) {
		v108 = v74
		goto L28
	} else {
		goto L31
	}
L30:
	;
	v108 = v102
	goto L28
L31:
	;
	if base.Ui32(int32(10)) < base.Ui32(v80) {
		v108 = v74
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v99 = v90 | int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(13)+v80)), 0, 1))) = uint8(v99)
	v102 = v80 + int32(1)
	v103 = F_json_read_keyname_chr(m, l1)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	if v103 == int32(0) {
		v80 = v102
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	switch v69 - int32(4) {
	case 0:
		goto L47
	default:
		v319 = v64
		v320 = v65
		v321 = v66
		v322 = v68
		goto L22
	case 4:
		goto L44
	case 6:
		goto L45
	case 7:
		goto L46
	}
L36:
	;
	goto L24
L37:
	;
	v62 = int32(0)
	v64 = v310
	v65 = v311
	v66 = v312
	v68 = v313
	goto L23
L38:
	;
	v300 = F_json_scan_next(m, l1)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L3
	} else {
		goto L124
	}
L39:
	;
	base.MemoryCopy(m, v17+int32(24), l1, int32(104))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v295 = F_json_skip_to_level(m, l1, v294)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L3
	} else {
		goto L122
	}
L40:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v275 != int32(1) {
		goto L9
	} else {
		goto L118
	}
L41:
	;
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 8)))
	if v255 != int64(8751185004910830951) {
		v319 = v64
		v320 = v65
		v321 = v66
		v322 = v68
		goto L22
	} else {
		goto L108
	}
L42:
	;
	if v65 != 0 {
		goto L9
	} else {
		goto L103
	}
L43:
	;
	v358 = int32(18561376)
	v359 = l1
	goto L7
L44:
	;
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 8)))
	if v233 != int64(8315178135798768998) {
		goto L41
	} else {
		goto L97
	}
L45:
	;
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 8)))
	v209 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(21))), 0, 2))))
	if v206^int64(7598263500303983975)|(v209^int64(29541)) != int64(0) {
		v319 = v64
		v320 = v65
		v321 = v66
		v322 = v68
		goto L22
	} else {
		goto L88
	}
L46:
	;
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 8)))
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(16))), 0, 8)))
	if v186^int64(7020664749254733667)|(v191^int64(8315180248822539378)) != int64(0) {
		v319 = v64
		v320 = v65
		v321 = v66
		v322 = v68
		goto L22
	} else {
		goto L81
	}
L47:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 4)))
	if v113 != int32(1701869940) {
		v319 = v64
		v320 = v65
		v321 = v66
		v322 = v68
		goto L22
	} else {
		goto L48
	}
L48:
	;
	v116 = F_json_read_value(m, l1)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L3
	} else {
		goto L49
	}
L49:
	;
	if v116 != 0 {
		goto L6
	} else {
		goto L50
	}
L50:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v118 != int32(3) {
		goto L9
	} else {
		goto L51
	}
L51:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v123 = F__ZN8Geometry10find_classEPKcm(m, v121, v122)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L3
	} else {
		goto L54
	}
L52:
	;
	if v64 != int32(1) {
		goto L9
	} else {
		goto L80
	}
L53:
	;
	v173 = F_json_scan_next(m, l1)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L3
	} else {
		goto L74
	}
L54:
	;
	if v123 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	if base.B2i32(v123 == int32(18561376))&base.B2i32(v64 == int32(2)) != 0 {
		v358 = v123
		v359 = v66
		goto L7
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v132 == int32(17) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	if v64 == int32(3) {
		v358 = v123
		v359 = v66
		goto L7
	} else {
		goto L59
	}
L59:
	;
	if v64 != 0 {
		goto L9
	} else {
		goto L60
	}
L60:
	;
	v171 = v123
	v172 = v68
	goto L53
L61:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v137 = int32(17)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v136, v137, int32(16766432), v137, int32(0))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L3
	} else {
		goto L64
	}
L62:
	;
	v154 = v132
	goto L63
L63:
	;
	if v154 != int32(7) {
		goto L9
	} else {
		goto L70
	}
L64:
	;
	if v144 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v148 = int32(18561376)
	if v64 == int32(0) {
		v171 = v148
		v172 = v68
		goto L53
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v154 = v153
	goto L63
L68:
	;
	if v64 != int32(4) {
		goto L9
	} else {
		goto L69
	}
L69:
	;
	v358 = v148
	v359 = v66
	goto L7
L70:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v159 = int32(7)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v158, v159, int32(16766450), v159, int32(0))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L3
	} else {
		goto L71
	}
L71:
	;
	if v166 != 0 {
		goto L9
	} else {
		goto L72
	}
L72:
	;
	if v64 != 0 {
		goto L52
	} else {
		goto L73
	}
L73:
	;
	v171 = int32(0)
	v172 = int32(1)
	goto L53
L74:
	;
	if v173 != 0 {
		goto L9
	} else {
		goto L75
	}
L75:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v175 != int32(1) {
		goto L9
	} else {
		goto L76
	}
L76:
	;
	v178 = int32(0)
	v179 = F_json_read_keyname_chr(m, l1)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L3
	} else {
		goto L77
	}
L77:
	;
	if v179 == int32(0) {
		v310 = v178
		v311 = v171
		v312 = v66
		v313 = v172
		goto L37
	} else {
		goto L78
	}
L78:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v183 != 0 {
		goto L6
	} else {
		goto L79
	}
L79:
	;
	v319 = v178
	v320 = v171
	v321 = v66
	v322 = v172
	goto L22
L80:
	;
	v350 = v66
	goto L8
L81:
	;
	if v64 != 0 {
		goto L9
	} else {
		goto L82
	}
L82:
	;
	v197 = F_json_read_value(m, l1)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L3
	} else {
		goto L83
	}
L83:
	;
	if v197 != 0 {
		goto L6
	} else {
		goto L84
	}
L84:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v199 != int32(2) {
		goto L9
	} else {
		goto L85
	}
L85:
	;
	if v65 == int32(0) {
		goto L39
	} else {
		goto L86
	}
L86:
	;
	if v65 == int32(18561376) {
		goto L39
	} else {
		goto L87
	}
L87:
	;
	v358 = v65
	v359 = l1
	goto L7
L88:
	;
	if v64 != 0 {
		goto L9
	} else {
		goto L89
	}
L89:
	;
	v215 = F_json_read_value(m, l1)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L3
	} else {
		goto L90
	}
L90:
	;
	if v215 != 0 {
		goto L6
	} else {
		goto L91
	}
L91:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v217 != int32(2) {
		goto L9
	} else {
		goto L92
	}
L92:
	;
	if v65 == int32(18561376) {
		goto L43
	} else {
		goto L93
	}
L93:
	;
	if v65 != 0 {
		goto L9
	} else {
		goto L94
	}
L94:
	;
	base.MemoryCopy(m, v17+int32(24), l1, int32(104))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v229 = F_json_skip_to_level(m, l1, v228)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L3
	} else {
		goto L95
	}
L95:
	;
	if v229 == int32(0) {
		v297 = int32(2)
		v298 = int32(0)
		v299 = v68
		goto L38
	} else {
		goto L96
	}
L96:
	;
	goto L6
L97:
	;
	if v64 != 0 {
		goto L9
	} else {
		goto L98
	}
L98:
	;
	v236 = F_json_read_value(m, l1)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L3
	} else {
		goto L99
	}
L99:
	;
	if v236 != 0 {
		goto L6
	} else {
		goto L100
	}
L100:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v238 != int32(2) {
		goto L9
	} else {
		goto L101
	}
L101:
	;
	if v65 != int32(18561376) {
		goto L42
	} else {
		goto L102
	}
L102:
	;
	goto L43
L103:
	;
	base.MemoryCopy(m, v17+int32(24), l1, int32(104))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v249 = F_json_skip_to_level(m, l1, v248)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L3
	} else {
		goto L104
	}
L104:
	;
	if v249 != 0 {
		goto L6
	} else {
		goto L105
	}
L105:
	;
	v251 = F_json_scan_next(m, l1)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L3
	} else {
		goto L106
	}
L106:
	;
	if v251 == int32(0) {
		goto L40
	} else {
		goto L107
	}
L107:
	;
	goto L9
L108:
	;
	v258 = F_json_read_value(m, l1)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L3
	} else {
		goto L109
	}
L109:
	;
	if v258 != 0 {
		goto L6
	} else {
		goto L110
	}
L110:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v260 != int32(1) {
		goto L9
	} else {
		goto L111
	}
L111:
	;
	if v68 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v350 = l1
	goto L8
L113:
	;
	goto L114
L114:
	;
	if v65 != 0 {
		goto L9
	} else {
		goto L115
	}
L115:
	;
	base.MemoryCopy(m, v17+int32(24), l1, int32(104))
	v267 = int32(0)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v271 = F_json_skip_to_level(m, l1, v270)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L3
	} else {
		goto L116
	}
L116:
	;
	if v271 == int32(0) {
		v297 = int32(1)
		v298 = v267
		v299 = v267
		goto L38
	} else {
		goto L117
	}
L117:
	;
	goto L6
L118:
	;
	v280 = int32(4)
	v281 = int32(0)
	v282 = F_json_read_keyname_chr(m, l1)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L3
	} else {
		goto L119
	}
L119:
	;
	if v282 == int32(0) {
		v310 = v280
		v311 = v281
		v312 = v17 + int32(24)
		v313 = v68
		goto L37
	} else {
		goto L120
	}
L120:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v286 != 0 {
		goto L6
	} else {
		goto L121
	}
L121:
	;
	v319 = v280
	v320 = v281
	v321 = v17 + int32(24)
	v322 = v68
	goto L22
L122:
	;
	if v295 != 0 {
		goto L6
	} else {
		goto L123
	}
L123:
	;
	v297 = int32(3)
	v298 = v65
	v299 = v68
	goto L38
L124:
	;
	if v300 != 0 {
		goto L9
	} else {
		goto L125
	}
L125:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v302 != int32(1) {
		goto L9
	} else {
		goto L126
	}
L126:
	;
	v307 = F_json_read_keyname_chr(m, l1)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L3
	} else {
		goto L127
	}
L127:
	;
	if v307 != 0 {
		goto L36
	} else {
		goto L128
	}
L128:
	;
	v310 = v297
	v311 = v298
	v312 = v17 + int32(24)
	v313 = v299
	goto L37
L129:
	;
	v319 = v297
	v320 = v298
	v321 = v17 + int32(24)
	v322 = v299
	goto L22
L130:
	;
	if v323 != 0 {
		goto L6
	} else {
		goto L131
	}
L131:
	;
	v325 = F_json_scan_next(m, l1)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L3
	} else {
		goto L132
	}
L132:
	;
	if v325 == int32(0) {
		v41 = v319
		v42 = v320
		v43 = v321
		v45 = v322
		goto L15
	} else {
		goto L133
	}
L133:
	;
	goto L16
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(1)
	goto L6
L135:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v355 = F_json_skip_to_level(m, l1, v354)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L3
	} else {
		goto L136
	}
L136:
	;
	if v355 != 0 {
		goto L6
	} else {
		goto L137
	}
L137:
	;
	v421 = v352
	goto L1
L138:
	;
	if v364 != 0 {
		goto L6
	} else {
		goto L139
	}
L139:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 20, 4)))
	v367 = m.T0[v366].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L3
	} else {
		goto L140
	}
L140:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v370 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v369 + v370
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+v373)), 0, 1))) = uint8(v370)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 4)))
	v379 = m.T0[v378].(func(*base.Module, int32) int32)(m, v367)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L3
	} else {
		goto L141
	}
L141:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+v382)), 0, 4))) = v384
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v386 + int32(4)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 28, 4)))
	v392 = m.T0[v391].(func(*base.Module, int32, int32, int32, int32) int32)(m, v367, v359, l2, l3)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L3
	} else {
		goto L142
	}
L142:
	;
	if v392 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	if l1 == v359 {
		goto L6
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v398 = F_json_skip_to_level(m, l1, v397)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L3
	} else {
		goto L147
	}
L146:
	;
	base.MemoryCopy(m, l1, v359, int32(104))
	goto L6
L147:
	;
	if v398 == int32(0) {
		v421 = v367
		goto L1
	} else {
		goto L148
	}
L148:
	;
	goto L6
}
func F__ZN8Geometry7as_jsonEP6StringjPPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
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
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	v10 = l1 + int32(4)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
		v21 = F__ZN13Binary_string7reserveEmm(m, v10, v17+int32(29), int32(512))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v129 = int32(1)
				return v129
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v26 = int32(34)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v24)), 0, 1))) = uint8(v26)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v28 + int32(1)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				base.MemoryCopy(m, v37+v38, int32(16766388), int32(5))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v41 + int32(4)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				base.MemoryCopy(m, v49+v50, int32(8913912), int32(5))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v53 + int32(4)
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
				v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					return int32(0)
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
					v63 = v17 + int32(1)
					if v63 != 0 {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						base.MemoryCopy(m, v64+v65, v60, v63)
					} else {
					}
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v68 + v17
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					base.MemoryCopy(m, v76+v77, int32(8913917), int32(5))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v80 + int32(4)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4)))
					v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int32(0)
					} else {
						if v85 == int32(18561376) {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							base.MemoryCopy(m, v94+v95, int32(16766393), int32(11))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v98 + int32(10)
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							base.MemoryCopy(m, v106+v107, int32(16766404), int32(12))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v110 + int32(11)
						}
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						base.MemoryCopy(m, v118+v119, int32(8929853), int32(4))
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v122 + int32(3)
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 36, 4)))
						v127 = m.T0[v126].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							v129 = v127
							return v129
						}
					}
				}
			}
		}
	}
}
func F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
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
	v4 = int32(0)
	if base.Ui32(l2) < base.Ui32(int32(9)) {
		v32 = v4
		return v32
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 4)))
		if base.Ui32(v8-int32(8)) < base.Ui32(int32(-7)) {
			v32 = v4
			return v32
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(int32(2))%32))), 18561200, 4)))
			if v15 == int32(0) {
				v32 = v4
				return v32
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
				v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					if v19 == int32(0) {
						v32 = v4
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = l1 + l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = l1 + int32(9)
						v32 = v19
					}
					return v32
				}
			}
		}
	}
}
func F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v83 int64
	_ = v83
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v125 int32
	_ = v125
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v245 int64
	_ = v245
	var v248 int64
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v291 int64
	_ = v291
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v319 int32
	_ = v319
	var v322 int64
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v395 int64
	_ = v395
	var v398 int64
	_ = v398
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v437 int32
	_ = v437
	var v441 int64
	_ = v441
	var v442 int32
	_ = v442
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v469 int32
	_ = v469
	var v472 int64
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int64
	_ = v554
	var v557 int64
	_ = v557
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v596 int32
	_ = v596
	var v600 int64
	_ = v600
	var v601 int32
	_ = v601
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int64
	_ = v635
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v648 int64
	_ = v648
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	v2 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v19 = v16 + v18
	v20 = int32(-10)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 99, 2))))
	if v21 == int32(29696) {
		v343 = v2
		v344 = v20
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v365 = int32(29696)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 2))) = uint16(v365)
	v367 = int32(1)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 110, 1))))
	v373 = v357 + v367 | v370&int32(-16)
	v375 = l0 + int32(8)
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v377&v367 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L2:
	;
	v357 = v343
	v359 = v344 + v19 - int32(2)
	goto L1
L3:
	;
	v24 = int32(8)
	v33 = l0 + v24
	v35 = v16
	v37 = v2
	v38 = v20
	v39 = v16 + (v21<<(uint(v24)%32)|int32(base.Ui32(v21)>>(uint(v24)%32)))&int32(65535)
	goto L4
L4:
	;
	v46 = v37 + int32(1)
	if v46 != int32(4) {
		v180 = v46
		v181 = v38
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v181 == int32(-10) {
		v343 = v180
		v344 = v181
		goto L2
	} else {
		goto L31
	}
L6:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39-int32(2))), 0, 2))))
	v188 = int32(8)
	if v187 != int32(29696) {
		v35 = v184
		v37 = v180
		v38 = v181
		v39 = v184 + (v187<<(uint(v188)%32)|int32(base.Ui32(v187)>>(uint(v188)%32)))&int32(65535)
		goto L4
	} else {
		goto L30
	}
L7:
	;
	v50 = v38 - int32(2)
	v52 = v39 - v35
	v53 = int32(8)
	v59 = v52<<(uint(v53)%32) | int32(base.Ui32(v52&int32(65280))>>(uint(v53)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v50)), 0, 2))) = uint16(v59)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v62 = int32(0)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	v69 = v39 - int32(6)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v74 = v70&int32(-16) | int32(4)
	if base.B2i32(v63&int32(1) == v62)&base.B2i32(v74 == v70) != 0 {
		v180 = v62
		v181 = v50
		goto L6
	} else {
		goto L8
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v74)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 168, 4)))
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v83) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v157&int32(1) != 0 {
		v180 = v62
		v181 = v50
		goto L6
	} else {
		goto L27
	}
L10:
	;
	v86 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v61, int32(16), 8))), uint64(v86))
	goto L9
L11:
	;
	goto L12
L12:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 6, 1))))
	v91 = v89 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 6, 1))) = uint8(v91)
	if v89&int32(3) == int32(1) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	goto L9
L14:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4)))
	if v97 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	v105 = v102
	v106 = v97 << (uint(int32(3)) % 32)
	goto L16
L16:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v109 != v61 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L13
L18:
	;
	v141 = int32(8)
	v144 = v106 - v141
	if v144 != 0 {
		v105 = v105 + v141
		v106 = v144
		goto L16
	} else {
		goto L26
	}
L19:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(4))), 0, 4)))
	if v113&int32(6) == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if v113&int32(16) != 0 {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(4))), 0, 4))) = v113 | int32(16)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 6, 1))))
	if v125&int32(8) != 0 {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v129 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v61, int32(16), 8)))))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 6, 1))))
	if base.Ui64(v129) < base.Ui64(int64(2)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v137 = int32(8)
	goto L25
L24:
	;
	v137 = int32(0)
	goto L25
L25:
	;
	v138 = v130&int32(247) | v137
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 6, 1))) = uint8(v138)
	goto L9
L26:
	;
	goto L17
L27:
	;
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
	v161 = int32(1)
	v163 = v69 - v78
	v166 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v33, v160, v61, v161, v161, v163&int32(65535))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return
L29:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))) = uint8(v168)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 516, 4))) = v166 - v170 - int32(7)
	v176 = v163 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v176)
	v180 = v62
	v181 = v50
	goto L6
L30:
	;
	goto L5
L31:
	;
	if base.Ui32(int32(8)) < base.Ui32(v180+int32(5)) {
		v343 = v180
		v344 = v181
		goto L2
	} else {
		goto L32
	}
L32:
	;
	v204 = v181 + v19
	v205 = int32(0)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 2))))
	v211 = int32(8)
	v220 = v204&(v205-v207) + (v210<<(uint(v211)%32)|int32(base.Ui32(v210)>>(uint(v211)%32)))&int32(65535) - int32(6)
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	v223 = v221 & int32(-16)
	v225 = v180 + int32(4)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v227&int32(1) == v205 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v232 = int32(255)
	if v221&v232 == v223&v232 {
		v357 = v225
		v359 = v204
		goto L1
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))) = uint8(v223)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 168, 4)))
	v240 = l0 + int32(8)
	v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v245) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L35
L37:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v319&int32(1) != 0 {
		v357 = v225
		v359 = v204
		goto L1
	} else {
		goto L55
	}
L38:
	;
	v248 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v226, int32(16), 8))), uint64(v248))
	goto L37
L39:
	;
	goto L40
L40:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 6, 1))))
	v253 = v251 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 6, 1))) = uint8(v253)
	if v251&int32(3) == int32(1) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	goto L37
L42:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 4)))
	if v259 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	v267 = v264
	v268 = v259 << (uint(int32(3)) % 32)
	goto L44
L44:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	if v271 != v226 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L41
L46:
	;
	v303 = int32(8)
	v306 = v268 - v303
	if v306 != 0 {
		v267 = v267 + v303
		v268 = v306
		goto L44
	} else {
		goto L54
	}
L47:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(4))), 0, 4)))
	if v275&int32(6) == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	if v275&int32(16) != 0 {
		goto L41
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(4))), 0, 4))) = v275 | int32(16)
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 6, 1))))
	if v287&int32(8) != 0 {
		goto L41
	} else {
		goto L50
	}
L50:
	;
	v291 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v226, int32(16), 8)))))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 6, 1))))
	if base.Ui64(v291) < base.Ui64(int64(2)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v299 = int32(8)
	goto L53
L52:
	;
	v299 = int32(0)
	goto L53
L53:
	;
	v300 = v292&int32(247) | v299
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 6, 1))) = uint8(v300)
	goto L37
L54:
	;
	goto L45
L55:
	;
	v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 8)))
	v323 = int32(1)
	v325 = v220 - v238
	v328 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v240, v322, v226, v323, v323, v325&int32(65535))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L28
	} else {
		goto L56
	}
L56:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))) = uint8(v330)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 516, 4))) = v328 - v332 - int32(7)
	v338 = v325 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v338)
	v357 = v225
	v359 = v204
	goto L1
L57:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	if v493 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L58:
	;
	v382 = int32(255)
	if v370&v382 == v373&v382 {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v388 = v369 + int32(110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))) = uint8(v373)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 168, 4)))
	v395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v395) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L60
L62:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v469&int32(1) != 0 {
		goto L57
	} else {
		goto L80
	}
L63:
	;
	v398 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v376, int32(16), 8))), uint64(v398))
	goto L62
L64:
	;
	goto L65
L65:
	;
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))))
	v403 = v401 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))) = uint8(v403)
	if v401&int32(3) == int32(1) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	goto L62
L67:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 24, 4)))
	if v409 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 20, 4)))
	v417 = v414
	v418 = v409 << (uint(int32(3)) % 32)
	goto L69
L69:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	if v421 != v376 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L66
L71:
	;
	v453 = int32(8)
	v456 = v418 - v453
	if v456 != 0 {
		v417 = v417 + v453
		v418 = v456
		goto L69
	} else {
		goto L79
	}
L72:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(4))), 0, 4)))
	if v425&int32(6) == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	if v425&int32(16) != 0 {
		goto L66
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(4))), 0, 4))) = v425 | int32(16)
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))))
	if v437&int32(8) != 0 {
		goto L66
	} else {
		goto L75
	}
L75:
	;
	v441 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v376, int32(16), 8)))))
	v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))))
	if base.Ui64(v441) < base.Ui64(int64(2)) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v449 = int32(8)
	goto L78
L77:
	;
	v449 = int32(0)
	goto L78
L78:
	;
	v450 = v442&int32(247) | v449
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))) = uint8(v450)
	goto L62
L79:
	;
	goto L70
L80:
	;
	v472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 8)))
	v473 = int32(1)
	v475 = v388 - v390
	v478 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v375, v472, v376, v473, v473, v475&int32(65535))
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L28
	} else {
		goto L81
	}
L81:
	;
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))) = uint8(v480)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 516, 4))) = v478 - v482 - int32(7)
	v488 = v475 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v488)
	goto L57
L82:
	;
	m.G0 = v14 + int32(16)
	return
L83:
	;
	v496 = int32(2)
	v497 = v493 + v496
	v498 = int32(8)
	v500 = int32(65280)
	v504 = v497<<(uint(v498)%32) | int32(base.Ui32(v497&v500)>>(uint(v498)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 2))) = uint16(v504)
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v508 = v506 - v507
	v515 = v508<<(uint(v498)%32) | int32(base.Ui32(v508&v500)>>(uint(v498)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10, 2))) = uint16(v515)
	v519 = v19 - int32(10) - v359
	v521 = base.I32_div_s(v519, v496)
	v523 = v521 + int32(1)
	v530 = v523<<(uint(v498)%32) | int32(base.Ui32(v523&v500)>>(uint(v498)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 2))) = uint16(v530)
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, v375, v532, v507+int32(38), v14+v498, int32(6))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L28
	} else {
		goto L84
	}
L84:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	v545 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, v375, v540, v541+int32(54), v544)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L28
	} else {
		goto L85
	}
L85:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 168, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v554 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v554) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v628&int32(1) != 0 {
		goto L82
	} else {
		goto L104
	}
L87:
	;
	v557 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v547, int32(16), 8))), uint64(v557))
	goto L86
L88:
	;
	goto L89
L89:
	;
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))))
	v562 = v560 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))) = uint8(v562)
	if v560&int32(3) == int32(1) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	goto L86
L91:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 24, 4)))
	if v568 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 20, 4)))
	v576 = v573
	v577 = v568 << (uint(int32(3)) % 32)
	goto L93
L93:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 4)))
	if v580 != v547 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L90
L95:
	;
	v612 = int32(8)
	v615 = v577 - v612
	if v615 != 0 {
		v576 = v576 + v612
		v577 = v615
		goto L93
	} else {
		goto L103
	}
L96:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576+int32(4))), 0, 4)))
	if v584&int32(6) == int32(0) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	if v584&int32(16) != 0 {
		goto L90
	} else {
		goto L98
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576+int32(4))), 0, 4))) = v584 | int32(16)
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))))
	if v596&int32(8) != 0 {
		goto L90
	} else {
		goto L99
	}
L99:
	;
	v600 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v547, int32(16), 8)))))
	v601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))))
	if base.Ui64(v600) < base.Ui64(int64(2)) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v608 = int32(8)
	goto L102
L101:
	;
	v608 = int32(0)
	goto L102
L102:
	;
	v609 = v601&int32(247) | v608
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))) = uint8(v609)
	goto L86
L103:
	;
	goto L94
L104:
	;
	v631 = v359 - v549
	v632 = v548 + v631
	if base.Ui32(v519) <= base.Ui32(int32(490)) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v665 = v519 + v631
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v665)
	goto L82
L106:
	;
	v635 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 8)))
	v639 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v375, v635, v547, v519, int32(1), v631&int32(65535))
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L28
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v648 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 8)))
	v652 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v375, v648, v547, v519, int32(0), v631&int32(65535))
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L28
	} else {
		goto L113
	}
L109:
	;
	if v519 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	base.MemoryCopy(m, v639, v632, v519)
	goto L112
L111:
	;
	goto L112
L112:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 516, 4))) = v639 + v519 - v642 - int32(8)
	goto L105
L113:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 516, 4))) = v652 - v654 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(168), v632, v519)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L28
	} else {
		goto L114
	}
L114:
	;
	goto L105
}
func F__ZN8Protocol10wire_writeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v8 = F_my_net_write(m, v2+int32(576), v6, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v8 != int32(0))
	}
}
func F__ZN8Protocol13end_statementEv(m *base.Module, l0 int32) {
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
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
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
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16248, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 1))))
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 556, 4)))
		switch v8 - int32(1) {
		case 0, 2:
			v59 = F__ZN3THD29report_collected_unit_resultsEv(m, v5)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if v59 != 0 {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16248, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 556, 4)))
					if v63 == int32(5) {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4)))
						v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v66, v62+int32(18), v62)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return
						} else {
							if v71 == int32(0) {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
								v126 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
							} else {
							}
							return
						}
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 10340, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 552, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4)))
						v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, l0, v75, v76)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return
						} else {
							if v79 == int32(0) {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
								v126 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
							} else {
							}
							return
						}
					}
				} else {
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 10340, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16248, 4)))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 552, 4)))
					v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 536, 8)))
					v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 544, 8)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
					v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int64, int64, int32) int32)(m, l0, v83, v85, v86, v87, v84+int32(18))
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return
					} else {
						if v92 == int32(0) {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
							v126 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
						} else {
						}
						return
					}
				}
			}
		case 1, 3:
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16548, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10340, 4)))
			if v11 != int32(0) {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16248, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 552, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, l0, v15|int32(8), v19)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v25 = F__ZN3THD29report_collected_unit_resultsEv(m, v24)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16248, 4)))
						if v25 == int32(0) {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 10340, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 552, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
							v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, l0, v43, v44)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return
							} else {
								if v47 == int32(0) {
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
									v126 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
								} else {
								}
								return
							}
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 556, 4)))
							if v31 != int32(5) {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 10340, 4)))
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 552, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
								v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, l0, v43, v44)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return
								} else {
									if v47 == int32(0) {
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
										v126 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
									} else {
									}
									return
								}
							} else {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
								v39 = m.T0[v38].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v34, v28+int32(18), v28)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return
								} else {
									if v39 == int32(0) {
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
										v126 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
									} else {
									}
									return
								}
							}
						}
					}
				}
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16248, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 552, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
				v55 = m.T0[v54].(func(*base.Module, int32, int32, int32) int32)(m, l0, v15, v52)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return
				} else {
					if v55 == int32(0) {
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
						v126 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
					} else {
					}
					return
				}
			}
		case 4:
			F__ZN3THD28stop_collecting_unit_resultsEv(m, v5)
			mBase = m.M
			v111 = m.ExcPending
			if v111 != 0 {
				return
			} else {
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16248, 4)))
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4)))
				v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 24, 4)))
				v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v114, v113+int32(18), v113)
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					return
				} else {
					if v119 != 0 {
					} else {
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
						v126 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
					}
					return
				}
			}
		case 5:
			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
			v126 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
			return
		default:
			F__ZN3THD28stop_collecting_unit_resultsEv(m, v5)
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return
			} else {
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 10340, 4)))
				v100 = int32(0)
				v101 = int64(0)
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4)))
				v106 = m.T0[v105].(func(*base.Module, int32, int32, int32, int64, int64, int32) int32)(m, l0, v99, v100, v101, v101, v100)
				mBase = m.M
				v107 = m.ExcPending
				if v107 != 0 {
					return
				} else {
					if v106 == int32(0) {
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16248, 4)))
						v126 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 1))) = uint8(v126)
					} else {
					}
					return
				}
			}
		}
	}
}
func F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(896)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8))) = int64(3289944949502)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = int32(9)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))) = uint16(v3)
	v22 = v9 + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v9 + int32(92)
	v28 = l1
	goto L2
L1:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 1))))
	if v98 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v35 = int32(0)
	v36 = base.B2i32(v34 != v35)
	if v34 == v35 {
		v97 = v36
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v93, v93__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v54+int32(4), int32(0), v93, v93__h)
	v97 = v53
	goto L1
L4:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 1))))
	if v39 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8))) = int64(3289944949502)
	goto L7
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = int32(18521900)
	goto L10
L8:
	;
	goto L3
L9:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16248, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 556, 4)))
	if v88 != int32(5) {
		v28 = v33
		goto L2
	} else {
		goto L26
	}
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32) int32)(m, v34, l0, v9)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v65 = int32(m.ExcTag)
	v66 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 1))))
	if v69 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	if v49 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v53 = int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 1))))
	if v55 != v53 {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 1))) = uint8(v58)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	F_my_free(m, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L8
L17:
	;
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 1))) = uint8(v72)
	goto L20
L18:
	;
	goto L19
L19:
	;
	{
		m.ExcTag = uint32(v65)
		m.ExcVals[0] = uint64(v66)
		m.ExcPending = 1
	}
	goto L24
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
	F_my_free(m, v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	return int32(0)
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v97 = v36
	goto L1
L27:
	;
	v101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 1))) = uint8(v101)
	goto L30
L28:
	;
	goto L29
L29:
	;
	m.G0 = v9 + int32(896)
	return v97
L30:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
	F_my_free(m, v103)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L24
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int64
	_ = v83
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v102 int64
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v248 int32
	_ = v248
	var v249 int64
	_ = v249
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v284 int32
	_ = v284
	var v285 int64
	_ = v285
	var v291 int32
	_ = v291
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
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v362 int32
	_ = v362
	var v370 int32
	_ = v370
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v551 int32
	_ = v551
	var v552 int64
	_ = v552
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v586 int32
	_ = v586
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	v12 = m.G0
	v14 = v12 - int32(448)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 572, 1))))
	if v17 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(448)
	return v613
L2:
	;
	v20 = m.G0
	v22 = v20 - int32(480)
	m.G0 = v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 7196, 1))))
	if v26&int32(16) == int32(0) {
		v78 = int32(1)
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(16009828)
	v362 = v14 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 32, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 8, 4))) = v16 + int32(1752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4))) = v16 + int32(1728)
	goto L103
L5:
	;
	if l2&int32(1) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 5424, 4)))
	if v32 == int32(0) {
		v78 = int32(1)
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if l2&int32(4) != 0 {
		v78 = int32(1)
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 10476, 4)))
	if v39 != 0 {
		v78 = int32(1)
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 117, 1))))
	if v40 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4))) = v73
	v78 = int32(1)
	goto L5
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2484, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
	if v65 != v66 {
		v73 = v65
		goto L10
	} else {
		goto L22
	}
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2484, 4)))
	v73 = v63
	goto L10
L13:
	;
	v43 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 116, 2))) = uint16(v43)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	if v46 == int32(0) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 116, 1))))
	if v56 != 0 {
		goto L11
	} else {
		goto L19
	}
L16:
	;
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 116, 1))) = uint8(v49)
	v51 = F__ZL18calc_metadata_hashP3THDP4ListI4ItemE(m, v25, l1)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4))) = v51
	goto L12
L19:
	;
	v57 = F__ZL18calc_metadata_hashP3THDP4ListI4ItemE(m, v25, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4)))
	if v57 == v59 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4))) = v57
	goto L12
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 3776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 3776, 4))) = v68 + int32(1)
	v78 = int32(0)
	goto L5
L23:
	;
	m.G0 = v22 + int32(480)
	v613 = v348
	goto L1
L24:
	;
	if v78 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L25:
	;
	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	if base.Ui64(v83) <= base.Ui64(int64(250)) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 7196, 1))))
	if v113&int32(16) != 0 {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v83)
	v111 = v22 + int32(1)
	goto L26
L28:
	;
	goto L29
L29:
	;
	if base.Ui64(v83) <= base.Ui64(int64(65535)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 2))) = uint16(v83)
	v92 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v92)
	v111 = v22 + int32(3)
	goto L26
L31:
	;
	goto L32
L32:
	;
	if base.Ui64(v83) <= base.Ui64(int64(16777215)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 2))) = uint16(v83)
	v99 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v99)
	v102 = int64(base.Ui64(v83) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 3, 1))) = uint8(v102)
	v111 = v22 + int32(4)
	goto L26
L34:
	;
	goto L35
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 8))) = v83
	v107 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v107)
	v111 = v22 + int32(9)
	goto L26
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v78)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v120 = v111 + int32(1)
	v121 = v119
	goto L38
L37:
	;
	v120 = v111
	v121 = v112
	goto L38
L38:
	;
	v125 = F_my_net_write(m, v121+int32(576), v22, v120-v22)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L17
	} else {
		goto L39
	}
L39:
	;
	if v125 == int32(0) {
		goto L24
	} else {
		goto L40
	}
L40:
	;
	v348 = int32(1)
	goto L23
L41:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 2516, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 164, 4)))
	F_my_message(m, int32(1041), v341, int32(0))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L17
	} else {
		goto L102
	}
L42:
	;
	if l2&int32(2) == int32(0) {
		goto L85
	} else {
		goto L86
	}
L43:
	;
	v134 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 2))) = uint16(v134)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 8))) = int64(1503238553600)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v22 + int32(58)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16009984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v142 + int32(1752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v142 + int32(1728)
	goto L45
L44:
	;
	switch v215 {
	case 0:
		goto L42
	default:
		v348 = v222
		goto L23
	case 6:
		goto L41
	}
L45:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 2164, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 1740, 4)))
	if v156 != 0 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	goto L44
L47:
	;
	v248 = int32(m.ExcTag)
	v249 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16009984)
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 1))))
	if v254 == int32(1) {
		goto L77
	} else {
		goto L78
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16009984)
	v222 = int32(1)
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 1))))
	if v223 != v222 {
		goto L44
	} else {
		goto L71
	}
L49:
	;
	v170 = l1
	v175 = int32(0)
	goto L56
L50:
	;
	v159 = base.B2i32(base.Ui32(v155) <= base.Ui32(v156))
	goto L52
L51:
	;
	v159 = int32(0)
	goto L52
L52:
	;
	if v159 != 0 {
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v162 = F__ZN13Binary_string10real_allocEm(m, v142+int32(1732), v155)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L47
	} else {
		goto L54
	}
L54:
	;
	if v162 == int32(0) {
		goto L49
	} else {
		goto L55
	}
L55:
	;
	v215 = int32(6)
	goto L48
L56:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	if v180 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v215 = v204
	goto L48
L58:
	;
	v215 = int32(0)
	goto L48
L59:
	;
	goto L60
L60:
	;
	F__ZN13Protocol_text18prepare_for_resendEv(m, v22)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L47
	} else {
		goto L61
	}
L61:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v189 = F__ZN10Send_fieldC2EP3THDP4Item(m, v22+int32(408), v188, v180)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L47
	} else {
		goto L62
	}
L62:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 92, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32) int32)(m, v180)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L47
	} else {
		goto L63
	}
L63:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 168, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32, int32) int32)(m, v193, v180)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L47
	} else {
		goto L64
	}
L64:
	;
	v199 = F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m, v22, v188, v189, v197, v175)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L47
	} else {
		goto L65
	}
L65:
	;
	if v199 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v215 = int32(6)
	goto L48
L67:
	;
	goto L68
L68:
	;
	v202 = F__ZN8Protocol5writeEv(m, v22)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L47
	} else {
		goto L69
	}
L69:
	;
	v204 = int32(1)
	if v202 == int32(0) {
		v170 = v179
		v175 = v175 + v204
		goto L56
	} else {
		goto L70
	}
L70:
	;
	goto L57
L71:
	;
	v226 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 1))) = uint8(v226)
	goto L72
L72:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	F_my_free(m, v228)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L46
L74:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L47
	} else {
		goto L76
	}
L75:
	;
	goto L73
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L77:
	;
	v257 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 1))) = uint8(v257)
	goto L80
L78:
	;
	goto L79
L79:
	;
	{
		m.ExcTag = uint32(v248)
		m.ExcVals[0] = uint64(v249)
		m.ExcPending = 1
	}
	goto L17
L80:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	F_my_free(m, v259)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L79
L82:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L17
	} else {
		goto L84
	}
L83:
	;
	goto L81
L84:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L85:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 44, 4)))
	v335 = m.T0[v334].(func(*base.Module, int32, int32) int32)(m, l0, v332)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L17
	} else {
		goto L101
	}
L86:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 7192, 8)))
	if v285&int64(16777216) != int64(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v291 = v284 + int32(576)
	if v285&int64(512) != int64(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v323 == int32(0) {
		goto L85
	} else {
		goto L100
	}
L89:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 10340, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 16248, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 688, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 60, 4)))
	v300 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v300)
	v302 = int32(65535)
	if base.Ui32(v302) <= base.Ui32(v299) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	v319 = F_my_net_write(m, v291, int32(18561180), int32(1))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L17
	} else {
		goto L99
	}
L92:
	;
	v305 = v302
	goto L94
L93:
	;
	v305 = v299
	goto L94
L94:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 2))) = uint16(v305)
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 10448, 1))))
	if v309 == int32(1) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v312 = v296 & int32(-9)
	goto L97
L96:
	;
	v312 = v296
	goto L97
L97:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 3, 2))) = uint16(v312)
	v315 = F_my_net_write(m, v291, v22, int32(5))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L17
	} else {
		goto L98
	}
L98:
	;
	v323 = v315
	goto L88
L99:
	;
	v323 = v319
	goto L88
L100:
	;
	v348 = int32(1)
	goto L23
L101:
	;
	v348 = v335
	goto L23
L102:
	;
	v348 = v222
	goto L23
L103:
	;
	v370 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = v14 + int32(90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(16009984)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 2))) = uint16(v370)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 8))) = int64(1503238553600)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 528, 4)))
	if v385 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8))) = int64(560)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v14 + int32(440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v14 + int32(444)
	goto L108
L105:
	;
	v586 = v370
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(16009984)
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 1))))
	if v596 != int32(1) {
		v613 = v586
		goto L1
	} else {
		goto L148
	}
L107:
	;
	v586 = v575
	goto L106
L108:
	;
	v398 = F_my_multi_malloc(m, int32(48), v14)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L110
	} else {
		goto L113
	}
L109:
	;
	v575 = v538
	goto L107
L110:
	;
	v551 = int32(m.ExcTag)
	v552 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(16009984)
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 1))))
	if v557 == int32(1) {
		goto L140
	} else {
		goto L141
	}
L111:
	;
	if l2&int32(2) == int32(0) {
		goto L127
	} else {
		goto L128
	}
L112:
	;
	v497 = int32(0)
	F_my_error(m, int32(1041), v497, v497)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L110
	} else {
		goto L126
	}
L113:
	;
	if v398 == int32(0) {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 440, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4))) = v403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 552, 4))) = v403
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4))) = v403
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 440, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 560, 4))) = v408 + int32(12)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 4, 4))) = v408
	v415 = v412 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v415
	v417 = int32(0)
	F_init_alloc_root(m, v417, v415, int32(8192), v417, v417)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L110
	} else {
		goto L115
	}
L115:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 4))) = int32(12)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 56, 4))) = v386
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v434 = F_alloc_root(m, v426+int32(8), v431*int32(84))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L110
	} else {
		goto L116
	}
L116:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 544, 4))) = v434
	if v434 == int32(0) {
		goto L112
	} else {
		goto L117
	}
L117:
	;
	v444 = int32(0)
	v449 = l1
	goto L118
L118:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 4, 4)))
	if v453 == int32(0) {
		goto L111
	} else {
		goto L120
	}
L119:
	;
	goto L112
L120:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v457 = m.G0
	v459 = v457 - int32(80)
	m.G0 = v459
	v465 = F__ZN10Send_fieldC2EP3THDP4Item(m, v459+int32(8), v456, v453)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L110
	} else {
		goto L121
	}
L121:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 92, 4)))
	v469 = m.T0[v468].(func(*base.Module, int32) int32)(m, v453)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L110
	} else {
		goto L122
	}
L122:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 168, 4)))
	v473 = m.T0[v472].(func(*base.Module, int32, int32) int32)(m, v469, v453)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L110
	} else {
		goto L123
	}
L123:
	;
	v475 = F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m, v14+int32(32), v456, v465, v473, v444)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L110
	} else {
		goto L124
	}
L124:
	;
	m.G0 = v459 + int32(80)
	if v475 == int32(0) {
		v444 = v444 + int32(1)
		v449 = v452
		goto L118
	} else {
		goto L125
	}
L125:
	;
	goto L119
L126:
	;
	v575 = int32(1)
	goto L107
L127:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 44, 4)))
	v538 = m.T0[v537].(func(*base.Module, int32, int32) int32)(m, l0, v535)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L110
	} else {
		goto L139
	}
L128:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 528, 4)))
	if v506 == int32(0) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 10340, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 16248, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 688, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 60, 4)))
	v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 10448, 1))))
	if v513 == int32(1) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 10340, 4))) = v509 & int32(-9)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 552, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 8, 4))) = v509
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 552, 4)))
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 4)))
	v525 = int32(65535)
	if base.Ui32(v525) <= base.Ui32(v512) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v528 = v525
	goto L135
L134:
	;
	v528 = v512
	goto L135
L135:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 10476, 4)))
	if v529 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v530 = int32(0)
	goto L138
L137:
	;
	v530 = v528
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 4, 4))) = v530
	goto L127
L139:
	;
	goto L109
L140:
	;
	v560 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 1))) = uint8(v560)
	goto L143
L141:
	;
	goto L142
L142:
	;
	{
		m.ExcTag = uint32(v551)
		m.ExcVals[0] = uint64(v552)
		m.ExcPending = 1
	}
	goto L17
L143:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	F_my_free(m, v562)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L142
L145:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L17
	} else {
		goto L147
	}
L146:
	;
	goto L144
L147:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L148:
	;
	v599 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 1))) = uint8(v599)
	goto L149
L149:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	F_my_free(m, v601)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v613 = v586
	goto L1
L151:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L17
	} else {
		goto L153
	}
L152:
	;
	goto L150
L153:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 float64
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v64 int32
	_ = v64
	var v66 int64
	_ = v66
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v94 int64
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v14 = v11 + int32(8)
	v16 = v11 + int32(24)
	v19 = base.F64_lt(l3, float64(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v19)
	if v19 != 0 {
		v22 = base.F64_neg(l3)
	} else {
		v22 = l3
	}
	v24 = base.F64_gt(v22, float64(9.223372036854776e+18))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 13, 1))) = uint8(v24)
	if v24 != 0 {
		v26 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v26
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(9223372036854775807)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v26
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = base.I64_trunc_sat_f64_u(v22)
		v38 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(v22, base.F64_floor(v22)), float64(1e+09)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v38
		v40 = int32(1000)
		v41 = base.I32_rem_u_s(v38, v40)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v41
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
		v45 = base.I32_div_u_s(v43, v40)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v45
	}
	v49 = v11 + int32(8)
	v51 = l2 + int32(512)
	if l2 != 0 {
		v53 = v51
	} else {
		v53 = int32(0)
	}
	if l4&int32(24) != 0 {
		v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 1))))
		v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
		if base.Ui64(int64(98991231239999)) < base.Ui64(v59-int64(999999995960)) {
			if base.Ui64(int64(876494160000)) <= base.Ui64(v59) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(2)
				v122 = int32(1)
			} else {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
				v76 = F_number_to_time_only(m, v58, v59, v74, int32(87649415), l0, v53)
				mBase = m.M
				v122 = base.B2i32(v76 != int32(0))
			}
		} else {
			if v58 != 0 {
				if base.Ui64(int64(876494160000)) <= base.Ui64(v59) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(2)
					v122 = int32(1)
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
					v76 = F_number_to_time_only(m, v58, v59, v74, int32(87649415), l0, v53)
					mBase = m.M
					v122 = base.B2i32(v76 != int32(0))
				}
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
				v66 = F_number_to_datetime_or_date(m, v59, v64, l0, int64(33554432), v53)
				mBase = m.M
				v122 = base.B2i32(v66 == int64(-1))
			}
		}
	} else {
		if l4&int32(4) != 0 {
			v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
			if base.Ui64(v81) <= base.Ui64(int64(9999999)) {
				v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 1))))
				v112 = v84
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
				v116 = F_number_to_time_only(m, base.I32_extend8_s(v112), v81, v114, int32(838), l0, v53)
				mBase = m.M
				v118 = v116
			} else {
				v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 1))))
				if base.Ui64(int64(99991231235959)) < base.Ui64(v81) {
					v112 = v85
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
					v116 = F_number_to_time_only(m, base.I32_extend8_s(v112), v81, v114, int32(838), l0, v53)
					mBase = m.M
					v118 = v116
				} else {
					if v85&int32(1) != 0 {
						v112 = v85
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
						v116 = F_number_to_time_only(m, base.I32_extend8_s(v112), v81, v114, int32(838), l0, v53)
						mBase = m.M
						v118 = v116
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
						v94 = F_number_to_datetime_or_date(m, v81, v90, l0, base.I64_extend_i32_u(l4&int32(58720256)), v53)
						mBase = m.M
						v118 = base.I32_wrap_i64(int64(base.Ui64(v94) >> (uint(int64(63)) % 64)))
					}
				}
			}
			v122 = base.B2i32(v118 != int32(0))
		} else {
			v98 = int32(1)
			v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 1))))
			if v99 == v98 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(2)
				v122 = v98
			} else {
				v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
				v109 = F_number_to_datetime_or_date(m, v104, v105, l0, base.I64_extend_i32_u(l4&int32(58720256)), v53)
				mBase = m.M
				v122 = base.B2i32(v109 == int64(-1))
			}
		}
	}
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 13, 1))))
	if v124 == int32(1) {
		v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v127 | int32(1)
	} else {
	}
	if v122 == int32(0) {
		if l4&int32(96) != int32(64) {
			v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
			if v160 != 0 {
				v164 = F_my_gcvt(m, l3, int32(1), int32(512), l2, int32(0))
				mBase = m.M
				v165 = m.ExcPending
				if v165 != 0 {
					return
				} else {
					m.G0 = v11 + int32(32)
					return
				}
			} else {
				m.G0 = v11 + int32(32)
				return
			}
		} else {
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
			v140 = F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m, l0, l1, v53, l4&int32(58720285), v139)
			mBase = m.M
			v141 = m.ExcPending
			if v141 != 0 {
				return
			} else {
				if v140 == int32(0) {
				} else {
					if l4&int32(4) != 0 {
						v148 = int32(2)
					} else {
						v148 = int32(1)
					}
					if l4&int32(1) != 0 {
						v152 = v148
					} else {
						v152 = int32(-2)
					}
					v153, v153__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(16), v153, v153__h)
					base.Simd_p_v128_store(m, l0, int32(0), v153, v153__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v152
				}
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
				if v160 != 0 {
					v164 = F_my_gcvt(m, l3, int32(1), int32(512), l2, int32(0))
					mBase = m.M
					v165 = m.ExcPending
					if v165 != 0 {
						return
					} else {
						m.G0 = v11 + int32(32)
						return
					}
				} else {
					m.G0 = v11 + int32(32)
					return
				}
			}
		}
	} else {
		if l4&int32(4) != 0 {
			v148 = int32(2)
		} else {
			v148 = int32(1)
		}
		if l4&int32(1) != 0 {
			v152 = v148
		} else {
			v152 = int32(-2)
		}
		v153, v153__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(16), v153, v153__h)
		base.Simd_p_v128_store(m, l0, int32(0), v153, v153__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v152
		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
		if v160 != 0 {
			v164 = F_my_gcvt(m, l3, int32(1), int32(512), l2, int32(0))
			mBase = m.M
			v165 = m.ExcPending
			if v165 != 0 {
				return
			} else {
				m.G0 = v11 + int32(32)
				return
			}
		} else {
			m.G0 = v11 + int32(32)
			return
		}
	}
}
func F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v483 int32
	_ = v483
	var v493 int32
	_ = v493
	var v502 int32
	_ = v502
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v14 = v11 + int32(8)
	v19 = F__Z18my_decimal2secondsPK10my_decimalPyPmS3_(m, l3, v14, v11+int32(16), v11+int32(24))
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v19)
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 13, 1))) = uint8(base.B2i32(base.Ui64(int64(9223372036854775806)) < base.Ui64(v21)))
	goto L1
L1:
	;
	v26 = v11 + int32(8)
	v28 = l2 + int32(512)
	if l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v137 != 0 {
		goto L47
	} else {
		goto L48
	}
L3:
	;
	v30 = v28
	goto L5
L4:
	;
	v30 = int32(0)
	goto L5
L5:
	;
	if l4&int32(24) != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	if v99 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L7:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 13, 1))))
	if v101 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L8:
	;
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	if base.Ui64(int64(98991231239999)) < base.Ui64(v36-int64(999999995960)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	if l4&int32(4) != 0 {
		goto L19
	} else {
		goto L20
	}
L11:
	;
	if base.Ui64(int64(876494160000)) <= base.Ui64(v36) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	if v35 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v43 = F_number_to_datetime_or_date(m, v36, v41, l0, int64(33554432), v30)
	mBase = m.M
	v99 = base.B2i32(v43 == int64(-1))
	goto L7
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2)
	v99 = int32(1)
	goto L7
L15:
	;
	goto L16
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v53 = F_number_to_time_only(m, v35, v36, v51, int32(87649415), l0, v30)
	mBase = m.M
	v99 = base.B2i32(v53 != int32(0))
	goto L7
L17:
	;
	v99 = base.B2i32(v95 != int32(0))
	goto L7
L18:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v93 = F_number_to_time_only(m, base.I32_extend8_s(v89), v58, v91, int32(838), l0, v30)
	mBase = m.M
	v95 = v93
	goto L17
L19:
	;
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	if base.Ui64(v58) <= base.Ui64(int64(9999999)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v75 = int32(1)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))))
	if v76 == v75 {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))))
	v89 = v61
	goto L18
L23:
	;
	goto L24
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))))
	if base.Ui64(int64(99991231235959)) < base.Ui64(v58) {
		v89 = v62
		goto L18
	} else {
		goto L25
	}
L25:
	;
	if v62&int32(1) != 0 {
		v89 = v62
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v71 = F_number_to_datetime_or_date(m, v58, v67, l0, base.I64_extend_i32_u(l4&int32(58720256)), v30)
	mBase = m.M
	v95 = base.I32_wrap_i64(int64(base.Ui64(v71) >> (uint(int64(63)) % 64)))
	goto L17
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2)
	v99 = v75
	goto L7
L28:
	;
	goto L29
L29:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v86 = F_number_to_datetime_or_date(m, v81, v82, l0, base.I64_extend_i32_u(l4&int32(58720256)), v30)
	mBase = m.M
	v99 = base.B2i32(v86 == int64(-1))
	goto L7
L30:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v104 | int32(1)
	goto L32
L31:
	;
	goto L32
L32:
	;
	goto L6
L33:
	;
	if l4&int32(96) != int32(64) {
		goto L2
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if l4&int32(4) != 0 {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v117 = F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m, l0, l1, v30, l4&int32(58720285), v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	return
L38:
	;
	if v117 == int32(0) {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	goto L35
L40:
	;
	v125 = int32(2)
	goto L42
L41:
	;
	v125 = int32(1)
	goto L42
L42:
	;
	if l4&int32(1) != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v129 = v125
	goto L45
L44:
	;
	v129 = int32(-2)
	goto L45
L45:
	;
	v130, v130__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(16), v130, v130__h)
	base.Simd_p_v128_store(m, l0, int32(0), v130, v130__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v129
	goto L46
L46:
	;
	goto L2
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(512)
	v141 = v11 + int32(8)
	v144 = int32(32)
	v153 = m.G0
	v154 = int32(16)
	v155 = v153 - v154
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v161 = base.I32_rem_s(v157-int32(1), int32(9))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v154)), 0, 4)))
	if v157 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	goto L49
L49:
	;
	m.G0 = v11 + int32(32)
	return
L50:
	;
	goto L49
L51:
	;
	v287 = v276 & int32(65535)
	if int32(0)-v287 == v156 {
		goto L76
	} else {
		goto L77
	}
L52:
	;
	v276 = int32(0)
	v281 = v164
	goto L51
L53:
	;
	goto L54
L54:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v168 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v227 = base.I32_rem_u_s((v214-int32(1))&int32(65535), int32(9))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227<<(uint(int32(2))%32))), 16037152, 4)))
	if v218 < v230 {
		goto L70
	} else {
		goto L71
	}
L56:
	;
	v214 = v157
	v216 = v164
	v218 = v168
	goto L55
L57:
	;
	goto L58
L58:
	;
	v170 = v164 + int32(4)
	v173 = v157 + (v161 ^ int32(-1))
	v175 = v173 & int32(65535)
	if v175 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v276 = int32(0)
	v281 = v170
	goto L51
L60:
	;
	goto L61
L61:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	if v179 != 0 {
		v214 = v173
		v216 = v170
		v218 = v179
		goto L55
	} else {
		goto L62
	}
L62:
	;
	v189 = v175
	v193 = v164 + int32(8)
	goto L64
L63:
	;
	v214 = v197
	v216 = v202 - int32(4)
	v218 = v200
	goto L55
L64:
	;
	v197 = v189 - int32(9)
	v199 = v197 & int32(65535)
	if v199 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v276 = int32(0)
	v281 = v193
	goto L51
L66:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v202 = v193 + int32(4)
	if v200 == int32(0) {
		v189 = v199
		v193 = v202
		goto L64
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	goto L65
L69:
	;
	goto L63
L70:
	;
	v238 = v214
	v239 = v227
	goto L73
L71:
	;
	v262 = v214
	goto L72
L72:
	;
	v276 = v262
	v281 = v216
	goto L51
L73:
	;
	v246 = int32(1)
	v247 = v238 - v246
	v249 = v239 - v246
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v218 < v254 {
		v238 = v247
		v239 = v249
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v262 = v247
	goto L72
L75:
	;
	goto L74
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 4))) = int32(0)
	v295 = int32(1)
	v296 = v155 + int32(12)
	goto L78
L77:
	;
	v295 = v287
	v296 = v281
	goto L78
L78:
	;
	v298 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
	goto L80
L80:
	;
	goto L81
L81:
	;
	if base.Ui32(v295) <= base.Ui32(int32(1)) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v303 = int32(1)
	goto L84
L83:
	;
	v303 = v295
	goto L84
L84:
	;
	goto L86
L86:
	;
	goto L87
L87:
	;
	v309 = v298 + (v303 + (base.B2i32(v156 != int32(0)) + v156))
	goto L90
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = v352
	v360 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
	if v362 != 0 {
		goto L116
	} else {
		goto L117
	}
L90:
	;
	goto L91
L91:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v320 = v318 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = v320
	if v309 < v318 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v351 = v156
	v352 = v309
	v354 = v295
	v355 = v156
	goto L88
L102:
	;
	goto L103
L103:
	;
	v323 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
	v324 = int32(0)
	v325 = v309 - v320
	v330 = v325 - base.B2i32(v156 != v324)&base.B2i32(v156 < v325)
	v331 = v156 - v330
	v332 = base.B2i32(v156 < v330)
	if v156 < v330 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v333 = v324
	goto L106
L105:
	;
	v333 = v331
	goto L106
L106:
	;
	v335 = int32(0)
	if v156 < v330 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v340 = v331
	goto L109
L108:
	;
	v340 = v335
	goto L109
L109:
	;
	goto L110
L110:
	;
	goto L112
L112:
	;
	goto L113
L113:
	;
	goto L115
L115:
	;
	v351 = v333
	v352 = v323 + (v333 + v303 + base.B2i32(v333 != v335))
	v354 = v340 + v295
	v355 = v333
	goto L88
L116:
	;
	v363 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v363)
	v367 = l2 + int32(1)
	goto L118
L117:
	;
	v367 = l2
	goto L118
L118:
	;
	if v355 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v523 = v303 - v354 - base.B2i32(v354 == int32(0))
	if v523 != 0 {
		goto L144
	} else {
		goto L145
	}
L120:
	;
	v370 = v367 + v303
	v371 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))) = uint8(v371)
	v374 = v370 + int32(1)
	if int32(0) < v355 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v378 = int32(0)
	if v378 < v354 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v493 = v374
	goto L123
L123:
	;
	if v351 == v355 {
		goto L119
	} else {
		goto L142
	}
L124:
	;
	v381 = int32(8)
	goto L126
L125:
	;
	v381 = v378
	goto L126
L126:
	;
	v384 = base.I32_div_s(v381+v354, int32(9))
	v390 = v296 + v384<<(uint(int32(2))%32)
	v391 = v355
	v394 = v374
	goto L127
L127:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	v403 = int32(9)
	if base.Ui32(v403) <= base.Ui32(v391) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v493 = v473
	goto L123
L129:
	;
	v406 = v403
	goto L131
L130:
	;
	v406 = v391
	goto L131
L131:
	;
	if v406&int32(1) != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v410 = base.I32_div_s(v402, int32(100000000))
	v412 = v410 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))) = uint8(v412)
	v414 = int32(1)
	v424 = v394 + v414
	v425 = (v410*int32(-100000000) + v402) * int32(10)
	v426 = v406 - v414
	goto L134
L133:
	;
	v424 = v394
	v425 = v402
	v426 = v406
	goto L134
L134:
	;
	if v391 != int32(1) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v435 = v424
	v436 = v425
	v439 = v426
	goto L138
L136:
	;
	v473 = v424
	goto L137
L137:
	;
	v483 = int32(9)
	if v483 < v391 {
		v390 = v390 + int32(4)
		v391 = v391 - v483
		v394 = v473
		goto L127
	} else {
		goto L141
	}
L138:
	;
	v444 = base.I32_div_s(v436, int32(100000000))
	v445 = int32(48)
	v446 = v444 + v445
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))) = uint8(v446)
	v452 = v444*int32(-100000000) + v436
	v454 = base.I32_div_s(v452, int32(10000000))
	v456 = v454 + v445
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+int32(1))), 0, 1))) = uint8(v456)
	v463 = int32(2)
	v464 = v435 + v463
	v466 = v439 - v463
	if v466 != 0 {
		v435 = v464
		v436 = v454*int32(-1000000000) + v452*int32(100)
		v439 = v466
		goto L138
	} else {
		goto L140
	}
L139:
	;
	v473 = v464
	goto L137
L140:
	;
	goto L139
L141:
	;
	goto L128
L142:
	;
	v502 = v351 - v355
	if v502 == int32(0) {
		goto L119
	} else {
		goto L143
	}
L143:
	;
	base.MemoryFill(m, v493, v144, v502)
	goto L119
L144:
	;
	if v523 != 0 {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v526 = v367
	goto L146
L146:
	;
	if v354 != 0 {
		goto L151
	} else {
		goto L152
	}
L147:
	;
	base.MemoryFill(m, v367, v144, v523)
	goto L149
L148:
	;
	goto L149
L149:
	;
	v526 = v367 + v523
	goto L146
L150:
	;
	goto L50
L151:
	;
	if v354 <= int32(0) {
		goto L150
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v637 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))) = uint8(v637)
	goto L150
L154:
	;
	v533 = base.I32_div_u_s(v354+int32(8), int32(9))
	v537 = v526 + v354
	v539 = v296 + v533<<(uint(int32(2))%32)
	v545 = v354
	goto L155
L155:
	;
	v552 = v539 - int32(4)
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	v554 = int32(9)
	if base.Ui32(v554) <= base.Ui32(v545) {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L150
L157:
	;
	if v545 != int32(1) {
		goto L164
	} else {
		goto L165
	}
L158:
	;
	v557 = v554
	goto L160
L159:
	;
	v557 = v545
	goto L160
L160:
	;
	if v557&int32(1) == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v574 = v537
	v575 = v553
	v576 = v557
	goto L157
L162:
	;
	goto L163
L163:
	;
	v562 = int32(1)
	v563 = v537 - v562
	v565 = base.I32_div_s(v553, int32(10))
	v570 = v565*int32(246) + v553 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 1))) = uint8(v570)
	v574 = v563
	v575 = v565
	v576 = v557 - v562
	goto L157
L164:
	;
	v587 = v575
	v588 = v574 - int32(2)
	v591 = v576
	goto L167
L165:
	;
	v619 = v574
	goto L166
L166:
	;
	v633 = int32(9)
	if v633 < v545 {
		v537 = v619
		v539 = v552
		v545 = v545 - v633
		goto L155
	} else {
		goto L170
	}
L167:
	;
	v596 = base.I32_div_s(v587, int32(10))
	v598 = base.I32_div_s(v587, int32(100))
	v599 = int32(246)
	v602 = int32(48)
	v603 = v596 + v598*v599 + v602
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 1))) = uint8(v603)
	v611 = v596*v599 + v587 + v602
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588+int32(1))), 0, 1))) = uint8(v611)
	v613 = int32(2)
	v614 = v588 - v613
	v616 = v591 - v613
	if v616 != 0 {
		v587 = v598
		v588 = v614
		v591 = v616
		goto L167
	} else {
		goto L169
	}
L168:
	;
	v619 = v614 + int32(2)
	goto L166
L169:
	;
	goto L168
L170:
	;
	goto L156
}
func F__ZN8Temporal18default_round_modeEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1884, 1))))
	if v4&int32(4) != 0 {
		v7 = int32(64)
	} else {
		v7 = int32(32)
	}
	return v7
}
func F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v6 = F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim(m, l0, l1, l3, l4)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		if v6 == int32(0) {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l2)<<(uint(int32(3))%32))), 18550368, 4)))
			v16 = base.I32_rem_s(v10, v15)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v10 - v16
		} else {
		}
		return
	}
}
func F__ZN8Temporal9Warn_pushD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	if v10 != 0 {
		v11 = m.G0
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
		if int32(0) <= v17 {
			if v17 == int32(2) {
				v24 = int32(8635969)
			} else {
				v24 = int32(8634795)
			}
			if v17 != 0 {
				v26 = v24
			} else {
				v26 = int32(8623537)
			}
			v37 = v26
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
			if v28&int32(24) != 0 {
				v37 = int32(8577824)
			} else {
				if v28&int32(4) != 0 {
					v35 = int32(8635969)
				} else {
					v35 = int32(8634795)
				}
				v37 = v35
			}
		}
		F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m, v15, int32(base.Ui32(v17)>>(uint(int32(31))%32)), v10, v37, v14, v13, v12, l0)
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN8feedback13fill_feedbackEP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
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
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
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
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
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
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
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
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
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
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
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
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v243 int64
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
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
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v295 int32
	_ = v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = int32(18626380)
	v11 = F__ZN8feedbackL9make_condEP3THDP10TABLE_LISTP19st_mysql_lex_string(m, l0, l1, int32(18761728))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return int32(1)
L2:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750348, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = v295
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v11 == int32(1) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v17 = F__Z14fill_variablesP3THDP10TABLE_LISTP4Item(m, l0, l1, v11)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = int32(18626336)
	if v17 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v22 = F__ZN8feedbackL9make_condEP3THDP10TABLE_LISTP19st_mysql_lex_string(m, l0, l1, int32(27750352))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if v22 == int32(1) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v26 = F__Z11fill_statusP3THDP10TABLE_LISTP4Item(m, l0, l1, v22)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750348, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = v29
	if v26 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(1)
L12:
	;
	goto L13
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v37 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(12900), int32(-1), int32(-2), v36)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	if v37 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(1)
L16:
	;
	goto L17
L17:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32) int32)(m, v43, int32(8444070), int32(9), v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v52 = int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v56 = F_sysconf(m, int32(84))
	mBase = m.M
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 72, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int64, int32) int32)(m, v54, base.I64_extend_i32_s(v56), v52)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v63 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v41)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L21
	}
L20:
	;
	if v112 != 0 {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	if v63 != 0 {
		v112 = v52
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, int32(8578370), int32(9), v70)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v78 = F_sysconf(m, int32(85))
	mBase = m.M
	v79 = int32(1)
	v81 = F_sysconf(m, int32(30))
	mBase = m.M
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 72, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32, int64, int32) int32)(m, v76, base.I64_extend_i32_s(v81)*base.I64_extend_i32_s(v78), v79)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v90 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v41)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L3
	} else {
		goto L25
	}
L25:
	;
	if v90 != 0 {
		v112 = v79
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32, int32, int32) int32)(m, v93, int32(8422895), int32(3), v97)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L3
	} else {
		goto L27
	}
L27:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	v104 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4))))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 72, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32, int64, int32) int32)(m, v103, v104, int32(1))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L3
	} else {
		goto L28
	}
L28:
	;
	v110 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v41)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	v112 = v110
	goto L20
L30:
	;
	return int32(1)
L31:
	;
	goto L32
L32:
	;
	v117 = int32(1)
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27750226, 0, 1))))
	if v119 == v117 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v214 != 0 {
		goto L1
	} else {
		goto L53
	}
L34:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 116, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32, int32, int32, int32) int32)(m, v124, int32(8636617), int32(13), v128)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L3
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v214 = int32(0)
	goto L33
L37:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 116, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	v135 = int32(27749836)
	v137 = F_strlen(m, v135)
	mBase = m.M
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 48, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32, int32, int32, int32) int32)(m, v134, v135, v137, v128)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L3
	} else {
		goto L38
	}
L38:
	;
	v142 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v122)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L3
	} else {
		goto L39
	}
L39:
	;
	if v142 != 0 {
		v214 = v117
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 116, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 48, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32, int32, int32, int32) int32)(m, v145, int32(8626021), int32(13), v149)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 116, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	v156 = int32(27749966)
	v158 = F_strlen(m, v156)
	mBase = m.M
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 48, 4)))
	v161 = m.T0[v160].(func(*base.Module, int32, int32, int32, int32) int32)(m, v155, v156, v158, v128)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L3
	} else {
		goto L42
	}
L42:
	;
	v163 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v122)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L3
	} else {
		goto L43
	}
L43:
	;
	if v163 != 0 {
		v214 = v117
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 116, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 48, 4)))
	v173 = m.T0[v172].(func(*base.Module, int32, int32, int32, int32) int32)(m, v166, int32(8560391), int32(13), v170)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L3
	} else {
		goto L45
	}
L45:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 116, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	v177 = int32(27750031)
	v179 = F_strlen(m, v177)
	mBase = m.M
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 48, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32, int32, int32) int32)(m, v176, v177, v179, v128)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L3
	} else {
		goto L46
	}
L46:
	;
	v184 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v122)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	if v184 != 0 {
		v214 = v117
		goto L33
	} else {
		goto L48
	}
L48:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 116, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 48, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int32, int32, int32) int32)(m, v187, int32(8633385), int32(13), v191)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L3
	} else {
		goto L49
	}
L49:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 116, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	v198 = int32(27750096)
	v200 = F_strlen(m, v198)
	mBase = m.M
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 48, 4)))
	v203 = m.T0[v202].(func(*base.Module, int32, int32, int32, int32) int32)(m, v197, v198, v200, v128)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L3
	} else {
		goto L50
	}
L50:
	;
	v205 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v122)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L3
	} else {
		goto L51
	}
L51:
	;
	if v205 != 0 {
		v214 = v117
		goto L33
	} else {
		goto L52
	}
L52:
	;
	goto L36
L53:
	;
	v215 = m.G0
	v217 = v215 - int32(112)
	m.G0 = v217
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v222 = int32(1)
	goto L55
L54:
	;
	m.G0 = v217 + int32(112)
	return base.B2i32(v284 != int32(0))
L55:
	;
	if base.Ui32(v222-int32(1)) <= base.Ui32(int32(4094)) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v284 = int32(0)
	goto L54
L57:
	;
	v279 = v222 + int32(1)
	if v279 != int32(4096) {
		v222 = v279
		goto L55
	} else {
		goto L69
	}
L58:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 18919296, 4)))
	v238 = base.B2i32(v234 != int32(0))
	goto L60
L59:
	;
	v238 = int32(0)
	goto L60
L60:
	;
	if v238 == int32(0) {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(3))%32))), 18935808, 8)))
	if v243 == int64(0) {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v246 = F_get_charset_name(m, v222)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L3
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = v246
	v253 = F_my_snprintf(m, v217+int32(16), int32(96), int32(8511927), v217)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L3
	} else {
		goto L64
	}
L64:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 116, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 48, 4)))
	v263 = m.T0[v262].(func(*base.Module, int32, int32, int32, int32) int32)(m, v256, v217+int32(16), v253, v260)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L3
	} else {
		goto L65
	}
L65:
	;
	v265 = int32(1)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 116, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 72, 4)))
	v271 = m.T0[v270].(func(*base.Module, int32, int64, int32) int32)(m, v267, v243, v265)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L3
	} else {
		goto L66
	}
L66:
	;
	v273 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v219)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L3
	} else {
		goto L67
	}
L67:
	;
	if v273 != 0 {
		v284 = v265
		goto L54
	} else {
		goto L68
	}
L68:
	;
	goto L57
L69:
	;
	goto L56
}
func F__ZN8feedback8Url_http5abortEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v2 != int32(-1) {
		v5 = F___wrap_close(m, v2)
		mBase = m.M
	} else {
	}
	return
}
func F__ZN8sux_lockI14ssux_lock_implILb1EEE4initEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int64
	_ = v69
	var v73 int64
	_ = v73
	var v77 int64
	_ = v77
	var v81 int64
	_ = v81
	var v85 int64
	_ = v85
	var v89 int64
	_ = v89
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v128 int64
	_ = v128
	var v132 int64
	_ = v132
	var v136 int64
	_ = v136
	var v140 int64
	_ = v140
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	v10 = m.G0
	v12 = v10 - int32(32)
	v14 = v12 + int32(16)
	v15 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v15
	v18 = v12 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v15
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 8))) = v23
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 8))) = v27
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(20))), 0, 8))) = v31
	v44 = m.G0
	v46 = v44 - int32(48)
	v48 = v46 + int32(8)
	v49 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8))) = v49
	v52 = v46 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v49
	v56 = v46 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v49
	v60 = v46 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v49
	v64 = v46 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = v49
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v49
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 8))) = v69
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 8))) = v73
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(44))), 0, 8))) = v77
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(52))), 0, 8))) = v81
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(60))), 0, 8))) = v85
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 8))) = v89
	v103 = m.G0
	v105 = v103 - int32(48)
	v107 = v105 + int32(8)
	v108 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = v108
	v111 = v105 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8))) = v108
	v115 = v105 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8))) = v108
	v119 = v105 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8))) = v108
	v123 = v105 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8))) = v108
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8))) = v108
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(76))), 0, 8))) = v128
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(84))), 0, 8))) = v132
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(92))), 0, 8))) = v136
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(100))), 0, 8))) = v140
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(108))), 0, 8))) = v144
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(116))), 0, 8))) = v148
	return
}

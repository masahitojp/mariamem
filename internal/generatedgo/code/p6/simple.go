package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_init_simple_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v91 int64
	_ = v91
	var v95 int64
	_ = v95
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int64
	_ = v150
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v392 int64
	_ = v392
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v470 int32
	_ = v470
	v17, v17__h = 0x0, 0x0
	v33 = m.G0
	v35 = v33 - int32(112)
	m.G0 = v35
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v37 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v35 + int32(112)
	return v470
L2:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if int32(0) < v38 {
		v470 = int32(0)
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v41
	v45, v45__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(168), v45, v45__h)
	base.Simd_p_v128_store(m, l0, int32(184), v17, v17__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(4294967295)
	if v37 == v41 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	v54 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v54
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v54)
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v58)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v58
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v58)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v58
	v74 = m.G0
	v76 = v74 - int32(32)
	v78 = v76 + int32(16)
	v79 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = v79
	v82 = v76 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8))) = v79
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 8))) = v79
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(108))), 0, 8))) = v87
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(116))), 0, 8))) = v91
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(124))), 0, 8))) = v95
	goto L11
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	v106 = base.I32_div_u_s(l2, l1+int32(141))
	if base.Ui32(int32(8)) <= base.Ui32(v106) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
	goto L8
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v459 = int32(0)
	if v459 < v433 {
		goto L57
	} else {
		goto L58
	}
L14:
	;
	v118 = l0 + int32(92)
	v121 = int32(128)
	if base.Ui32(l5) <= base.Ui32(v121) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v424 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v424)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v433 = v426
	goto L13
L17:
	;
	v124 = v121
	goto L19
L18:
	;
	v124 = l5
	goto L19
L19:
	;
	v125 = int32(1)
	v126 = v124 - v125
	v129 = int32(base.Ui32(v126)>>(uint(v125)%32)) | v126
	v130 = int32(2)
	v132 = int32(base.Ui32(v129)>>(uint(v130)%32)) | v129
	v135 = int32(base.Ui32(v132)>>(uint(int32(4))%32)) | v132
	v136 = int32(8)
	v138 = int32(base.Ui32(v135)>>(uint(v136)%32)) | v135
	v141 = int32(base.Ui32(v138)>>(uint(int32(16))%32)) | v138
	v147 = v141 + v125
	v150 = base.I64_extend_i32_u(v147 << (uint(v130) % 32))
	v162 = l1
	v169 = v106
	goto L20
L20:
	;
	v193 = int32(1)
	v194 = v169 - v193
	v197 = int32(base.Ui32(v194)>>(uint(v193)%32)) | v194
	v198 = int32(2)
	v200 = int32(base.Ui32(v197)>>(uint(v198)%32)) | v197
	v203 = int32(base.Ui32(v200)>>(uint(int32(4))%32)) | v200
	v206 = int32(base.Ui32(v203)>>(uint(int32(8))%32)) | v203
	v213 = (int32(base.Ui32(v206)>>(uint(int32(16))%32))|v206)<<(uint(v193)%32) + v198
	v219 = v213 << (uint(base.B2i32(base.Ui32(v213) < base.Ui32(int32(base.Ui32(v169*int32(5))>>(uint(v198)%32))))) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v219
	v232 = int32(72)
	v237 = v169 + v193
	v246 = v141<<(uint(int32(3))%32) + v136 + v169*(v162+int32(136)) + v219<<(uint(v198)%32)
	v247 = v169
	v250 = v162 * v237
	v253 = v169*v232 + v232
	v254 = l3 * v237
	v255 = l4 * v237
	goto L22
L21:
	;
	v386 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v386
	v392 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v392
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v386
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8))) = v392
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v392
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v392
	v402 = int32(1)
	v403 = v279 + v402
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v169 << (uint(v402) % 32)
	if l3 != 0 {
		goto L51
	} else {
		goto L52
	}
L22:
	;
	v274 = v253 - int32(72)
	v275 = v250 - v162
	v276 = v254 - l3
	v277 = v255 - l4
	v279 = v247 - int32(1)
	if base.Ui32(v247) < base.Ui32(int32(9)) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v275
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916944, 0, 4)))
	v290 = F_my_large_malloc(m, l0+int32(8), v289)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L23
L25:
	;
	if base.Ui32(l2) < base.Ui32(v246) {
		v246 = v246 + (int32(-72) - v162)
		v247 = v279
		v250 = v275
		v253 = v274
		v254 = v276
		v255 = v277
		goto L22
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	return int32(0)
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v290
	if v290 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L21
L30:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(32))), 0, 4))) = l0 + int32(76)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(48))), 0, 4))) = l0 + int32(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(56))), 0, 8))) = base.I64_extend_i32_u(v169 << (uint(int32(6)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-int32(-64))), 0, 4))) = l0 + int32(152)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(72))), 0, 8))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(80))), 0, 4))) = l0 + int32(156)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(88))), 0, 8))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(96))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 8))) = base.I64_extend_i32_u(v295 << (uint(int32(2)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v118
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 8))) = base.I64_extend_i32_u(v274)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893372, 0, 4)))
	v325 = F_my_multi_malloc_large(m, v322, v35+int32(16))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L27
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v335 = v279 + int32(1)
	if base.Ui32(v335) <= base.Ui32(int32(7)) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	if v325 != 0 {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F_my_large_free(m, v327, v328)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L27
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(0)
	goto L32
L36:
	;
	v338 = m.G1
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(368))), 0, 4)))
	goto L39
L37:
	;
	goto L38
L38:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v162 = v385
	v169 = int32(base.Ui32(v335)>>(uint(int32(2))%32)) * int32(3)
	goto L20
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4))) = int32(48)
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v344 * (v279 + int32(1))
	F_my_error(m, int32(5), int32(4096), v35)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L27
	} else {
		goto L40
	}
L40:
	;
	v353 = m.G1
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(368))), 0, 4)))
	goto L41
L41:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v358 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v358
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v362 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F_my_large_free(m, v362, v363)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L27
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v368 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(0)
	goto L44
L46:
	;
	F_my_free(m, v368)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L27
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v373 = m.G1
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+int32(368))), 0, 4)))
	goto L50
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(0)
	goto L48
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4))) = v357
	v378 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v378)
	v470 = v378
	goto L1
L51:
	;
	v410 = base.I32_div_u_s(v276, int32(100))
	v413 = v410 + int32(1)
	goto L53
L52:
	;
	v413 = v403
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v147
	if l4 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v417 = base.I32_div_u_s(v277, int32(100))
	v418 = v417
	goto L56
L55:
	;
	v418 = v403
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v418
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = int64(0)
	v422 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v422)
	v433 = v403
	goto L13
L57:
	;
	v462 = v433
	goto L59
L58:
	;
	v462 = v459
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v462
	v470 = v433
	goto L1
}
func F_simple_key_cache_insert(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var __phi39 int64
	_ = __phi39
	var v41 int32
	_ = v41
	var __phi41 int32
	_ = __phi41
	var v42 int32
	_ = v42
	var __phi42 int32
	_ = __phi42
	var v45 int32
	_ = v45
	var __phi45 int32
	_ = __phi45
	var v46 int32
	_ = v46
	var __phi46 int32
	_ = __phi46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int64
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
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
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v467 int32
	_ = v467
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v554 int32
	_ = v554
	v7 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v20 == v7 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(16)
	return v554
L2:
	;
	v554 = v7
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = l0 + int32(108)
	v25 = F___pthread_mutex_lock(m, v24)
	mBase = m.M
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v26 == int32(0) {
		v538 = v7
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v545 = F___pthread_mutex_unlock(m, v24)
	mBase = m.M
	v554 = v538
	goto L1
L6:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v29 != 0 {
		v538 = v7
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v30 + int32(1)
	v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v35 = base.I64_rem_u_s(l2, v34)
	__phi39 = l2
	__phi41 = l4
	__phi42 = l5
	__phi45 = v7
	__phi46 = base.I32_wrap_i64(v35)
	v39 = __phi39
	v41 = __phi41
	v42 = __phi42
	v45 = __phi45
	v46 = __phi46
	goto L9
L8:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v476 = v474 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v476
	if v476 != 0 {
		v538 = v467
		goto L5
	} else {
		goto L125
	}
L9:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v52 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	if v337 != 0 {
		goto L93
	} else {
		goto L94
	}
L11:
	;
	v467 = v45
	goto L8
L12:
	;
	goto L13
L13:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v55 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v467 = v45
	goto L8
L15:
	;
	goto L16
L16:
	;
	v56 = int32(184)
	base.Simd_p_fx267(m, l0, 0x1, 0x1)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v64 = v39 - base.I64_extend_i32_u(v46)
	v68 = F_find_key_block(m, l0, l1, v64, l3, int32(0), v18+int32(12))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	if v68 == int32(0) {
		v467 = v45
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v74 = v62 - v46
	if base.Ui32(v42) < base.Ui32(v74) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v76 = v42
	goto L22
L21:
	;
	v76 = v74
	goto L22
L22:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 1))))
	if v77&int32(1) != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 24, 4)))
	v289 = v287 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 24, 4))) = v289
	if v289 != 0 {
		goto L75
	} else {
		goto L76
	}
L24:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	switch v80 - int32(1) {
	case 0:
		goto L25
	case 1:
		goto L26
	default:
		goto L23
	}
L25:
	;
	v115 = int32(0)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.B2i32(v46 == v115)&base.B2i32(base.Ui32(v117) <= base.Ui32(v76)) == v115 {
		goto L37
	} else {
		goto L38
	}
L26:
	;
	v83 = m.G1
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(368))), 0, 4)))
	goto L27
L27:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
	if v87 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4))) = v86
	goto L32
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 4))) = v86
	goto L28
L30:
	;
	goto L31
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 84, 4))) = v86
	goto L28
L32:
	;
	v113 = F___pthread_cond_timedwait(m, v86+int32(4), v24, int32(0))
	mBase = m.M
	goto L34
L33:
	;
	goto L23
L34:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 4)))
	if v114 != 0 {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4))) = int32(0)
	goto L23
L37:
	;
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v122 + int64(1)
	v126 = F___pthread_mutex_unlock(m, v24)
	mBase = m.M
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 16, 8)))
	v132 = F_my_pread(m, v128, v129, v117, v130, int32(0))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L17
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v195 = F___pthread_mutex_unlock(m, v24)
	mBase = m.M
	if v76 != 0 {
		goto L58
	} else {
		goto L59
	}
L40:
	;
	v134 = F___pthread_mutex_lock(m, v24)
	mBase = m.M
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
	if base.Ui32(v132) < base.Ui32(v46+v76) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v143 = v135 | int32(1)
	goto L43
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 4))) = v132
	v143 = v135 | int32(2)
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4))) = v143
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
	if v145 == int32(0) {
		goto L23
	} else {
		goto L44
	}
L44:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 84, 4)))
	v155 = v148
	goto L45
L45:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 84, 4)))
	v165 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 84, 4))) = v165
	v168 = v155 + int32(4)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v170 == v165 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L36
L47:
	;
	if v155 != v145 {
		v155 = v164
		goto L45
	} else {
		goto L57
	}
L48:
	;
	v174 = F___private_cond_signal(m, v168, int32(1))
	mBase = m.M
	goto L47
L49:
	;
	goto L50
L50:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
	if v175 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v177 = v155 + int32(12)
	goto L54
L52:
	;
	goto L53
L53:
	;
	goto L47
L54:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v184 = base.AtomicRmwCmpxchg32(m, v177, int32(0), v180, v180+int32(1))
	if v180 != v184 {
		goto L54
	} else {
		goto L56
	}
L55:
	;
	F___wasilibc_futex_wake_wasix(m, v177, int32(1))
	mBase = m.M
	goto L53
L56:
	;
	goto L55
L57:
	;
	goto L46
L58:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
	base.MemoryCopy(m, v196, v41, v76)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v198 = F___pthread_mutex_lock(m, v24)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 4))) = v76
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4))) = v200 | int32(2)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
	if v204 == int32(0) {
		goto L23
	} else {
		goto L61
	}
L61:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 84, 4)))
	v214 = v207
	goto L62
L62:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 84, 4)))
	v224 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 84, 4))) = v224
	v227 = v214 + int32(4)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	if v229 == v224 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L36
L64:
	;
	if v214 != v204 {
		v214 = v223
		goto L62
	} else {
		goto L74
	}
L65:
	;
	v233 = F___private_cond_signal(m, v227, int32(1))
	mBase = m.M
	goto L64
L66:
	;
	goto L67
L67:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 12, 4)))
	if v234 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v236 = v214 + int32(12)
	goto L71
L69:
	;
	goto L70
L70:
	;
	goto L64
L71:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v243 = base.AtomicRmwCmpxchg32(m, v236, int32(0), v239, v239+int32(1))
	if v239 != v243 {
		goto L71
	} else {
		goto L73
	}
L72:
	;
	F___wasilibc_futex_wake_wasix(m, v236, int32(1))
	mBase = m.M
	goto L70
L73:
	;
	goto L72
L74:
	;
	goto L63
L75:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 1))))
	if v320&int32(1) == int32(0) {
		goto L88
	} else {
		goto L89
	}
L76:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 64, 4)))
	if v291 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	if v295 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L75
L79:
	;
	v299 = F___private_cond_signal(m, v291, int32(1))
	mBase = m.M
	goto L78
L80:
	;
	goto L81
L81:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 4)))
	if v300 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v302 = v291 + int32(8)
	goto L85
L83:
	;
	goto L84
L84:
	;
	goto L78
L85:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v309 = base.AtomicRmwCmpxchg32(m, v302, int32(0), v305, v305+int32(1))
	if v305 != v309 {
		goto L85
	} else {
		goto L87
	}
L86:
	;
	F___wasilibc_futex_wake_wasix(m, v302, int32(1))
	mBase = m.M
	goto L84
L87:
	;
	goto L86
L88:
	;
	F_unreg_request_1(m, l0, v68, int32(1))
	mBase = m.M
	v331 = int32(0)
	v333 = v42 - v76
	if v333 != 0 {
		__phi39 = v64 + base.I64_extend_i32_u(v46+v76)
		__phi41 = v41 + v76
		__phi42 = v333
		__phi45 = v331
		__phi46 = v331
		v39 = __phi39
		v41 = __phi41
		v42 = __phi42
		v45 = __phi45
		v46 = __phi46
		goto L9
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	goto L10
L91:
	;
	v467 = v331
	goto L8
L92:
	;
	v467 = int32(1)
	goto L8
L93:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4))) = v338 | int32(8)
	v342 = F__my_thread_var(m)
	mBase = m.M
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 24, 4)))
	if v344 != 0 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	goto L95
L95:
	;
	F_unreg_request_1(m, l0, v68, int32(0))
	mBase = m.M
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
	if v376&int32(128) != 0 {
		goto L102
	} else {
		goto L103
	}
L96:
	;
	v348 = v342 + int32(4)
	goto L99
L97:
	;
	goto L98
L98:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4))) = v365 & int32(-9)
	goto L95
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 64, 4))) = v348
	v355 = F_pthread_cond_wait(m, v348, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 64, 4))) = int32(0)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 24, 4)))
	if v359 != 0 {
		goto L99
	} else {
		goto L101
	}
L100:
	;
	goto L98
L101:
	;
	goto L100
L102:
	;
	goto L92
L103:
	;
	if v376&int32(1) == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v68 == v383 {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	goto L106
L106:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 4)))
	if v404 == int32(1) {
		goto L115
	} else {
		goto L116
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(0)
	goto L106
L108:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L107
L109:
	;
	goto L110
L110:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4))) = v387
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = v389
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v68 == v391 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v393
	goto L113
L112:
	;
	goto L113
L113:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v395 != v68 {
		goto L107
	} else {
		goto L114
	}
L114:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v397
	goto L107
L115:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v407 - int32(1)
	goto L117
L116:
	;
	goto L117
L117:
	;
	v411 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 4))) = v411
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	if v415 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 12, 4))) = v414
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	v418 = v417
	goto L120
L119:
	;
	v418 = v411
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = v418
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	F_unlink_hash_1(m, l0, v420)
	mBase = m.M
	v422 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v422
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 8))) = int64(0)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 36, 4))) = v426
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v68
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v431 + int32(1)
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
	if v435 == v422 {
		goto L102
	} else {
		goto L121
	}
L121:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 84, 4)))
	v441 = v438
	goto L122
L122:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 84, 4))) = int32(0)
	v449 = F_pthread_cond_signal(m, v441+int32(4))
	mBase = m.M
	if v441 != v435 {
		v441 = v444
		goto L122
	} else {
		goto L124
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4))) = int32(0)
	goto L102
L124:
	;
	goto L123
L125:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v478 == int32(0) {
		v538 = v467
		goto L5
	} else {
		goto L126
	}
L126:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 84, 4)))
	v488 = v481
	goto L127
L127:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 84, 4)))
	v498 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 84, 4))) = v498
	v501 = v488 + int32(4)
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4)))
	if v503 == v498 {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
	v538 = v467
	goto L5
L129:
	;
	if v488 != v478 {
		v488 = v497
		goto L127
	} else {
		goto L139
	}
L130:
	;
	v507 = F___private_cond_signal(m, v501, int32(1))
	mBase = m.M
	goto L129
L131:
	;
	goto L132
L132:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 12, 4)))
	if v508 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v510 = v488 + int32(12)
	goto L136
L134:
	;
	goto L135
L135:
	;
	goto L129
L136:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	v517 = base.AtomicRmwCmpxchg32(m, v510, int32(0), v513, v513+int32(1))
	if v513 != v517 {
		goto L136
	} else {
		goto L138
	}
L137:
	;
	F___wasilibc_futex_wake_wasix(m, v510, int32(1))
	mBase = m.M
	goto L135
L138:
	;
	goto L137
L139:
	;
	goto L128
}

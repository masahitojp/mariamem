package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z30dict_index_set_merge_thresholdRK3THDP12dict_index_tm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v168 int64
	_ = v168
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v242 int64
	_ = v242
	var v243 int64
	_ = v243
	var v245 int64
	_ = v245
	var v247 int64
	_ = v247
	var v250 int64
	_ = v250
	var v252 int64
	_ = v252
	var v254 int64
	_ = v254
	var v256 int64
	_ = v256
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v432 int32
	_ = v432
	var v449 int32
	_ = v449
	var v450 int64
	_ = v450
	var v454 int32
	_ = v454
	v13, v13__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(784)
	m.G0 = v16
	v19 = v16 - int32(-64)
	v20 = F__Z10thd_to_trxPK3THD(m, l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 688, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v19 + int32(32)
	v36 = v19 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 176, 4))) = v36
	v39 = v19 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 164, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 172, 4))) = v36
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 8))) = int64(0)
	v47, v47__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(32), v47, v47__h)
	base.Simd_p_v128_store(m, v16, int32(16), v13, v13__h)
	goto L4
L4:
	;
	v52 = int32(0)
	v55 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v52, int32(624), v52)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v449 = int32(m.ExcTag)
	v450 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN5mtr_tD2Ev(m, v19)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L1
	} else {
		goto L50
	}
L7:
	;
	if v55 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v55
	goto L10
L9:
	;
	goto L10
L10:
	;
	v65 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 688, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4))) = v65
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 2))) = uint16(v65)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 712, 4))) = v65
	v82 = v19 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 176, 4))) = v82
	v85 = v19 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 164, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 172, 4))) = v82
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 6, 1))))
	v91 = v89 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 6, 1))) = uint8(v91)
	goto L11
L11:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739704, 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 92, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(24))), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(36))), 0, 4)))
	v104 = v102 + int32(56)
	if base.Ui32(v99) < base.Ui32(v104) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v107 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v55, int32(56))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L6
	} else {
		goto L15
	}
L13:
	;
	v114 = v96
	v115 = v102
	v116 = v104
	goto L14
L14:
	;
	v117 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v117)), 0, 4))) = v116
	v120 = v114 + v115
	v121 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 6, 2))) = uint16(v121)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v121)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = v120 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 2, 4))) = int32(131074)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(24))), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v117)), 0, 4)))
	v140 = v138 + int32(8)
	if base.Ui32(v135) < base.Ui32(v140) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4)))
	v114 = v107
	v115 = v111
	v116 = v111 + int32(56)
	goto L14
L16:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8)))
	v166 = int64(56)
	v168 = int64(65280)
	v170 = int64(40)
	v173 = int64(16711680)
	v175 = int64(24)
	v177 = int64(4278190080)
	v179 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8))) = v165<<(uint(v166)%64) | v165&v168<<(uint(v170)%64) | (v165&v173<<(uint(v175)%64) | v165&v177<<(uint(v179)%64)) | (int64(base.Ui64(v165)>>(uint(v179)%64))&v177 | int64(base.Ui64(v165)>>(uint(v175)%64))&v173 | (int64(base.Ui64(v165)>>(uint(v170)%64))&v168 | int64(base.Ui64(v165)>>(uint(v166)%64))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4))) = v163
	v203 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 24, 4))) = v203
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 1))))
	v207 = v205 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 1))) = uint8(v207)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(24))), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(36))), 0, 4)))
	v218 = v216 + v203
	if base.Ui32(v213) < base.Ui32(v218) {
		goto L23
	} else {
		goto L24
	}
L17:
	;
	v144 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v55, int32(8))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L6
	} else {
		goto L20
	}
L18:
	;
	v153 = v132
	v154 = v138
	v155 = v140
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(36))), 0, 4))) = v155
	v163 = v153 + v154
	goto L16
L20:
	;
	if v144 == int32(0) {
		v163 = int32(0)
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(36))), 0, 4)))
	v153 = v144
	v154 = v150
	v155 = v150 + int32(8)
	goto L19
L22:
	;
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v243 = int64(56)
	v245 = int64(65280)
	v247 = int64(40)
	v250 = int64(16711680)
	v252 = int64(24)
	v254 = int64(4278190080)
	v256 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 8))) = v242<<(uint(v243)%64) | v242&v245<<(uint(v247)%64) | (v242&v250<<(uint(v252)%64) | v242&v254<<(uint(v256)%64)) | (int64(base.Ui64(v242)>>(uint(v256)%64))&v254 | int64(base.Ui64(v242)>>(uint(v252)%64))&v250 | (int64(base.Ui64(v242)>>(uint(v247)%64))&v245 | int64(base.Ui64(v242)>>(uint(v243)%64))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 20, 4))) = v241
	v280 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 28, 4))) = v280
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 24, 1))))
	v284 = v282 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 24, 1))) = uint8(v284)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 40, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 1))))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4)))
	v293 = v289 | v290&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4))) = v293
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 12, 4))) = v295
	v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 5, 2))))
	v302 = v293&int32(-16776961) | v299<<(uint(v280)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4))) = v302
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
	v309 = v302&int32(-117440513) | v306&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4))) = v309
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4))) = v309&int32(-939524097) | v313&int32(939524096)
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 25, 1))))
	if v318&int32(16) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v222 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v55, int32(8))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L6
	} else {
		goto L26
	}
L24:
	;
	v231 = v210
	v232 = v216
	v233 = v218
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4))) = v233
	v241 = v231 + v232
	goto L22
L26:
	;
	if v222 == int32(0) {
		v241 = int32(0)
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(36))), 0, 4)))
	v231 = v222
	v232 = v228
	v233 = v228 + int32(8)
	goto L25
L28:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 40, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 12, 4)))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 4, 1))))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 36, 4)))
	v335 = v331 | v332&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 36, 4))) = v335
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 32, 4))) = v337
	v341 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 5, 2))))
	v344 = v335&int32(-16776961) | v341<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 36, 4))) = v344
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 4, 4)))
	v351 = v344&int32(-117440513) | v348&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 36, 4))) = v351
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 36, 4))) = v351&int32(-939524097) | v355&int32(939524096)
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 25, 1))))
	if v360&int32(16) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	if v289 != int32(14) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 12, 4))) = v295 | int32(2048)
	goto L28
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v95
	v373 = int32(2)
	v375 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v16+int32(16), v120, v373, v373, v19)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L6
	} else {
		goto L35
	}
L32:
	;
	if v331 != int32(14) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 32, 4))) = v337 | int32(2048)
	goto L31
L34:
	;
	F__ZN5mtr_t6commitEv(m, v19)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L6
	} else {
		goto L41
	}
L35:
	;
	if v375 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 2))))
	v378 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 2, 2))))
	if v377 != v378 {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380-int32(4))), 0, 2))))
	if v383&int32(65031) != int32(5120) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v391 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v380, int32(9), v16+int32(12))
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L6
	} else {
		goto L39
	}
L39:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v395 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v19, v393, v380+v391, l2)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L6
	} else {
		goto L40
	}
L40:
	;
	goto L34
L41:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	if v401 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v402 = v401
	goto L45
L43:
	;
	goto L44
L44:
	;
	F__ZN5mtr_tD2Ev(m, v19)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L6
	} else {
		goto L49
	}
L45:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v55, v402)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L6
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	if v415 != 0 {
		v402 = v415
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	m.G0 = v16 + int32(784)
	return
L50:
	;
	{
		m.ExcTag = uint32(v449)
		m.ExcVals[0] = uint64(v450)
		m.ExcPending = 1
	}
	goto L1
}
func F__Z30sync_dynamic_session_variablesP3THDb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412580, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1804, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477044, 0, 4)))
	v16 = F_my_realloc(m, v12, v14, int32(88))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1804, 4))) = v16
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v20 = F___pthread_mutex_lock(m, int32(27404240))
	mBase = m.M
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1804, 4)))
	v22 = v21
	goto L5
L4:
	;
	v22 = v16
	goto L5
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400692, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1812, 4)))
	v26 = v24 - v25
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400684, 0, 4)))
	base.MemoryCopy(m, v22+v25, v29+v25, v26)
	goto L8
L7:
	;
	goto L8
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27476156, 0, 4)))
	if v33 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v37 = int32(0)
	goto L12
L10:
	;
	goto L11
L11:
	;
	if l1 != 0 {
		goto L24
	} else {
		goto L25
	}
L12:
	;
	v44 = int32(27476144)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27476144, 12, 4)))
	if base.Ui32(v37) < base.Ui32(v46) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L11
L14:
	;
	v76 = v37 + int32(1)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27476156, 0, 4)))
	if base.Ui32(v76) < base.Ui32(v78) {
		v37 = v76
		goto L12
	} else {
		goto L23
	}
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1800, 4)))
	if base.Ui32(v54) <= base.Ui32(v55) {
		goto L14
	} else {
		goto L19
	}
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27476144, 20, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v37*int32(12))), 8, 4)))
	v53 = v52
	goto L18
L17:
	;
	v53 = int32(0)
	goto L18
L18:
	;
	goto L15
L19:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 13, 1))))
	if v57 != int32(133) {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1804, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v62 = v60 + v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v63 == int32(0) {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412580, 0, 4)))
	v69 = F_my_strdup(m, v63, int32(24))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v69
	goto L14
L23:
	;
	goto L13
L24:
	;
	v90 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	goto L26
L25:
	;
	goto L26
L26:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400680, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1800, 4))) = v92
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27400688, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1808, 8))) = v95
	return
}
func F__Z31dict_table_col_in_clustered_keyPK12dict_table_tm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(28))), 0, 4)))
	v13 = int32(base.Ui32(v9)>>(uint(int32(10))%32)) & int32(1023)
	if v13 == v3 {
		v35 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v35
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4)))
	v21 = v20
	v24 = v13
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v26 != v16+l1*int32(20) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v35 = int32(1)
	goto L1
L5:
	;
	v31 = v24 - int32(1)
	if v31 != 0 {
		v21 = v21 + int32(12)
		v24 = v31
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v35 = v3
	goto L1
}
func F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v19 int32
	_ = v19
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(13)
	v16 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v58 = int32(1)
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v12
			m.G0 = v9 + int32(32)
			return v58
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(16768944)
			v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = v23
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if l2 != 0 {
				v34 = int32(1346)
			} else {
				v34 = int32(1090)
			}
			v37 = F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m, l0, v25+int32(3528), v9+int32(28), v9+int32(20), v34, v9+int32(24))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				if v37 == int32(0) {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v44 = F__Z20mysql_handle_derivedP3LEXj(m, v42, int32(3))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						if v44 == int32(0) {
							v58 = int32(0)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v12
							m.G0 = v9 + int32(32)
							return v58
						} else {
							v49 = F__Z19close_thread_tablesP3THD(m, l0)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), v9+int32(12))
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									v58 = int32(1)
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v12
									m.G0 = v9 + int32(32)
									return v58
								}
							}
						}
					}
				} else {
					v49 = F__Z19close_thread_tablesP3THD(m, l0)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), v9+int32(12))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return int32(0)
						} else {
							v58 = int32(1)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v12
							m.G0 = v9 + int32(32)
							return v58
						}
					}
				}
			}
		}
	}
}
func F__Z31trx_undo_mem_create_at_db_startP10trx_rseg_tmj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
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
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v155 int64
	_ = v155
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v196 int64
	_ = v196
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v205 int64
	_ = v205
	var v226 int64
	_ = v226
	var v230 int64
	_ = v230
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v245 int64
	_ = v245
	var v246 int64
	_ = v246
	var v248 int64
	_ = v248
	var v250 int64
	_ = v250
	var v253 int64
	_ = v253
	var v255 int64
	_ = v255
	var v257 int64
	_ = v257
	var v259 int64
	_ = v259
	var v280 int64
	_ = v280
	var v288 int32
	_ = v288
	var v290 int64
	_ = v290
	var v292 int64
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v370 int32
	_ = v370
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v432 int64
	_ = v432
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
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
	var v692 int64
	_ = v692
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v753 int64
	_ = v753
	var v766 int32
	_ = v766
	var v781 int32
	_ = v781
	var v797 int32
	_ = v797
	var v798 int64
	_ = v798
	var v804 int32
	_ = v804
	var v809 int32
	_ = v809
	var v823 int32
	_ = v823
	v19 = m.G0
	v21 = v19 - int32(928)
	m.G0 = v21
	v24 = v21 + int32(208)
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 688, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 4))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v21 + int32(240)
	v40 = v21 + int32(372)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = v40
	v43 = v21 + int32(380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4))) = v40
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 688, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 4))) = v47
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v47
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 712, 4))) = v47
	v64 = v21 + int32(372)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = v64
	v67 = v21 + int32(380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4))) = v64
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 1))))
	v73 = v71 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 1))) = uint8(v73)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v77 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 32, 4))))
	v82 = F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(l2)|v77<<(uint(int64(32))%64), v24, int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		v797 = int32(m.ExcTag)
		v798 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v21
		F__ZN5mtr_tD2Ev(m, v24)
		mBase = m.M
		v804 = m.ExcPending
		if v804 != 0 {
		} else {
			{
				m.ExcTag = uint32(v797)
				m.ExcVals[0] = uint64(v798)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		if v82 == int32(0) {
			F__ZN5mtr_t6commitEv(m, v24)
			mBase = m.M
			v781 = m.ExcPending
			if v781 != 0 {
				v797 = int32(m.ExcTag)
				v798 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v21
				F__ZN5mtr_tD2Ev(m, v24)
				mBase = m.M
				v804 = m.ExcPending
				if v804 != 0 {
				} else {
					{
						m.ExcTag = uint32(v797)
						m.ExcVals[0] = uint64(v798)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v809 = int32(0)
				F__ZN5mtr_tD2Ev(m, v24)
				mBase = m.M
				v823 = m.ExcPending
				if v823 != 0 {
					return int32(0)
				} else {
					m.G0 = v21 + int32(928)
					return v809
				}
			}
		} else {
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 168, 4)))
			v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 38, 2))))
			v88 = int32(8)
			v94 = (v87<<(uint(v88)%32) | int32(base.Ui32(v87)>>(uint(v88)%32))) & int32(65535)
			if base.Ui32(int32(3)) <= base.Ui32(v94) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v94
				F__Z15sql_print_errorPKcz(m, int32(8430629), v21)
				mBase = m.M
				v766 = m.ExcPending
				if v766 != 0 {
					v797 = int32(m.ExcTag)
					v798 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v21
					F__ZN5mtr_tD2Ev(m, v24)
					mBase = m.M
					v804 = m.ExcPending
					if v804 != 0 {
					} else {
						{
							m.ExcTag = uint32(v797)
							m.ExcVals[0] = uint64(v798)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					F__ZN5mtr_t6commitEv(m, v24)
					mBase = m.M
					v781 = m.ExcPending
					if v781 != 0 {
						v797 = int32(m.ExcTag)
						v798 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v21
						F__ZN5mtr_tD2Ev(m, v24)
						mBase = m.M
						v804 = m.ExcPending
						if v804 != 0 {
						} else {
							{
								m.ExcTag = uint32(v797)
								m.ExcVals[0] = uint64(v798)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v809 = int32(0)
						F__ZN5mtr_tD2Ev(m, v24)
						mBase = m.M
						v823 = m.ExcPending
						if v823 != 0 {
							return int32(0)
						} else {
							m.G0 = v21 + int32(928)
							return v809
						}
					}
				}
			} else {
				v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 58, 2))))
				v98 = int32(8)
				v102 = v97<<(uint(v98)%32) | int32(base.Ui32(v97)>>(uint(v98)%32))
				v104 = v102 & int32(65535)
				if base.Ui32(int32(86)) <= base.Ui32(v104) {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
					if base.Ui32(v104) < base.Ui32(v108-int32(46)) {
						v119 = v104 + v86
						v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8)))
						v121 = int64(56)
						v123 = int64(65280)
						v125 = int64(40)
						v128 = int64(16711680)
						v130 = int64(24)
						v132 = int64(4278190080)
						v134 = int64(8)
						v155 = v120<<(uint(v121)%64) | v120&v123<<(uint(v125)%64) | (v120&v128<<(uint(v130)%64) | v120&v132<<(uint(v134)%64)) | (int64(base.Ui64(v120)>>(uint(v134)%64))&v132 | int64(base.Ui64(v120)>>(uint(v130)%64))&v128 | (int64(base.Ui64(v120)>>(uint(v125)%64))&v123 | int64(base.Ui64(v120)>>(uint(v121)%64))))
						if base.Ui64(int64(281474976710656)) <= base.Ui64(v155) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 8))) = v155
							F__Z15sql_print_errorPKcz(m, int32(8419044), v21-int32(-64))
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								v797 = int32(m.ExcTag)
								v798 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v21
								F__ZN5mtr_tD2Ev(m, v24)
								mBase = m.M
								v804 = m.ExcPending
								if v804 != 0 {
								} else {
									{
										m.ExcTag = uint32(v797)
										m.ExcVals[0] = uint64(v798)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								F__ZN5mtr_t6commitEv(m, v24)
								mBase = m.M
								v781 = m.ExcPending
								if v781 != 0 {
									v797 = int32(m.ExcTag)
									v798 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v21
									F__ZN5mtr_tD2Ev(m, v24)
									mBase = m.M
									v804 = m.ExcPending
									if v804 != 0 {
									} else {
										{
											m.ExcTag = uint32(v797)
											m.ExcVals[0] = uint64(v798)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v809 = int32(0)
									F__ZN5mtr_tD2Ev(m, v24)
									mBase = m.M
									v823 = m.ExcPending
									if v823 != 0 {
										return int32(0)
									} else {
										m.G0 = v21 + int32(928)
										return v809
									}
								}
							}
						} else {
							v165 = v155 + int64(1)
							v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 56, 2))))
							v167 = int32(8)
							v175 = (v166<<(uint(v167)%32) | int32(base.Ui32(v166&int32(65280))>>(uint(v167)%32))) & int32(65535)
							switch v175 - int32(1) {
							case 0, 4:
								if v87 != int32(256) {
									v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 32, 2))))
									if v180 == int32(0) {
										v292 = v165
									} else {
										v183 = int32(8)
										v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+(v180<<(uint(v183)%32)|int32(base.Ui32(v180)>>(uint(v183)%32)))&int32(65535))), 8, 8)))
										v192 = int64(56)
										v194 = int64(65280)
										v196 = int64(40)
										v199 = int64(16711680)
										v201 = int64(24)
										v203 = int64(4278190080)
										v205 = int64(8)
										v226 = v191<<(uint(v192)%64) | v191&v194<<(uint(v196)%64) | (v191&v199<<(uint(v201)%64) | v191&v203<<(uint(v205)%64)) | (int64(base.Ui64(v191)>>(uint(v205)%64))&v203 | int64(base.Ui64(v191)>>(uint(v201)%64))&v199 | (int64(base.Ui64(v191)>>(uint(v196)%64))&v194 | int64(base.Ui64(v191)>>(uint(v192)%64))))
										if base.Ui64(v155) < base.Ui64(v226) {
											v230 = v226 + int64(1)
										} else {
											v230 = v165
										}
										v292 = v230
									}
									v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 1))))
									if v294 != 0 {
										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 46, 4)))
										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 50, 4)))
										v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 54, 4)))
										base.MemoryCopy(m, v21+int32(80), v119+int32(58), int32(128))
										v304 = int32(16)
										v307 = int32(-16711936)
										v309 = int32(8)
										v337 = int32(base.Ui32((v296^base.I32_rotr(v296, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v296, v309)
										v338 = int32(base.Ui32((v297^base.I32_rotr(v297, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v297, v309)
										v339 = int32(base.Ui32((v295^base.I32_rotr(v295, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v295, v309)
									} else {
										v337 = v87
										v338 = v94
										v339 = int32(-1)
									}
									v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
									if base.Ui64(v340) < base.Ui64(v292) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v292
									} else {
									}
									if base.Ui32(int32(base.Ui32(v108)>>(uint(int32(4))%32))) <= base.Ui32(l1) {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732188), int32(8703539), int32(1158))
										mBase = m.M
										v350 = m.ExcPending
										if v350 != 0 {
											v797 = int32(m.ExcTag)
											v798 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v21
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v804 = m.ExcPending
											if v804 != 0 {
											} else {
												{
													m.ExcTag = uint32(v797)
													m.ExcVals[0] = uint64(v798)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v352 = F___wrap_malloc(m, int32(216))
										mBase = m.M
										v353 = m.ExcPending
										if v353 != 0 {
											v797 = int32(m.ExcTag)
											v798 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v21
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v804 = m.ExcPending
											if v804 != 0 {
											} else {
												{
													m.ExcTag = uint32(v797)
													m.ExcVals[0] = uint64(v798)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											if v352 == int32(0) {
												v809 = int32(0)
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v823 = m.ExcPending
												if v823 != 0 {
													return int32(0)
												} else {
													m.G0 = v21 + int32(928)
													return v809
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 24, 4))) = v338
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 20, 4))) = v337
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 16, 4))) = v339
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 8))) = v155
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = l1
												base.MemoryCopy(m, v352+int32(28), v21+int32(80), int32(128))
												v370 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 4))) = v370
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 160, 4))) = l0
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 172, 2))) = uint16(v102)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 164, 4))) = l2
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 8))) = int64(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = l2
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 200, 4))) = v370
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 180, 4))) = l2
												v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 21, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 156, 1))) = uint8(base.B2i32(v381 != v370))
												v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 168, 4)))
												v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 70, 4)))
												v392 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 176, 4))) = int32(base.Ui32((v386^base.I32_rotr(v386, int32(16)))&int32(-16711936))>>(uint(v392)%32)) ^ base.I32_rotr(v386, v392)
												v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 84, 2))))
												v403 = v398<<(uint(v392)%32) | int32(base.Ui32(v398)>>(uint(v392)%32))
												if base.Ui32(v403&int32(65535)) < base.Ui32(int32(44)) {
													if v352 == int32(0) {
													} else {
														v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v746 == int32(0) {
														} else {
															v750 = F_malloc_usable_size(m, v352)
															mBase = m.M
															v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
														}
													}
													F_dlfree(m, v352)
													mBase = m.M
													F__ZN5mtr_t6commitEv(m, v24)
													mBase = m.M
													v781 = m.ExcPending
													if v781 != 0 {
														v797 = int32(m.ExcTag)
														v798 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v21
														F__ZN5mtr_tD2Ev(m, v24)
														mBase = m.M
														v804 = m.ExcPending
														if v804 != 0 {
														} else {
															{
																m.ExcTag = uint32(v797)
																m.ExcVals[0] = uint64(v798)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v809 = int32(0)
														F__ZN5mtr_tD2Ev(m, v24)
														mBase = m.M
														v823 = m.ExcPending
														if v823 != 0 {
															return int32(0)
														} else {
															m.G0 = v21 + int32(928)
															return v809
														}
													}
												} else {
													v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 80, 4)))
													v414 = int32(8)
													v418 = int32(base.Ui32((v408^base.I32_rotr(v408, int32(16)))&int32(-16711936))>>(uint(v414)%32)) ^ base.I32_rotr(v408, v414)
													v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 76, 4)))
													if base.Ui32(v420) <= base.Ui32(v418) {
														if v352 == int32(0) {
														} else {
															v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v746 == int32(0) {
															} else {
																v750 = F_malloc_usable_size(m, v352)
																mBase = m.M
																v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
															}
														}
														F_dlfree(m, v352)
														mBase = m.M
														F__ZN5mtr_t6commitEv(m, v24)
														mBase = m.M
														v781 = m.ExcPending
														if v781 != 0 {
															v797 = int32(m.ExcTag)
															v798 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v21
															F__ZN5mtr_tD2Ev(m, v24)
															mBase = m.M
															v804 = m.ExcPending
															if v804 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v797)
																	m.ExcVals[0] = uint64(v798)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v809 = int32(0)
															F__ZN5mtr_tD2Ev(m, v24)
															mBase = m.M
															v823 = m.ExcPending
															if v823 != 0 {
																return int32(0)
															} else {
																m.G0 = v21 + int32(928)
																return v809
															}
														}
													} else {
														v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
														if base.Ui32(v423-int32(46)) <= base.Ui32(v403&int32(65535)) {
															if v352 == int32(0) {
															} else {
																v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v746 == int32(0) {
																} else {
																	v750 = F_malloc_usable_size(m, v352)
																	mBase = m.M
																	v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																}
															}
															F_dlfree(m, v352)
															mBase = m.M
															F__ZN5mtr_t6commitEv(m, v24)
															mBase = m.M
															v781 = m.ExcPending
															if v781 != 0 {
																v797 = int32(m.ExcTag)
																v798 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v21
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v804 = m.ExcPending
																if v804 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v797)
																		m.ExcVals[0] = uint64(v798)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v809 = int32(0)
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v823 = m.ExcPending
																if v823 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v21 + int32(928)
																	return v809
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 180, 4))) = v418
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = v418
															v432 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 32, 4))))
															v437 = F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v418)|v432<<(uint(int64(32))%64), v24, int32(0))
															mBase = m.M
															v438 = m.ExcPending
															if v438 != 0 {
																v797 = int32(m.ExcTag)
																v798 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v21
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v804 = m.ExcPending
																if v804 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v797)
																		m.ExcVals[0] = uint64(v798)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																if v437 == int32(0) {
																	if v352 == int32(0) {
																	} else {
																		v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v746 == int32(0) {
																		} else {
																			v750 = F_malloc_usable_size(m, v352)
																			mBase = m.M
																			v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																		}
																	}
																	F_dlfree(m, v352)
																	mBase = m.M
																	F__ZN5mtr_t6commitEv(m, v24)
																	mBase = m.M
																	v781 = m.ExcPending
																	if v781 != 0 {
																		v797 = int32(m.ExcTag)
																		v798 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v21
																		F__ZN5mtr_tD2Ev(m, v24)
																		mBase = m.M
																		v804 = m.ExcPending
																		if v804 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v797)
																				m.ExcVals[0] = uint64(v798)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v809 = int32(0)
																		F__ZN5mtr_tD2Ev(m, v24)
																		mBase = m.M
																		v823 = m.ExcPending
																		if v823 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v21 + int32(928)
																			return v809
																		}
																	}
																} else {
																	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
																	if v443 != l2 {
																		v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																		v463 = v445
																		v465 = int32(56)
																		v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 42, 2))))
																		v467 = int32(8)
																		v472 = v463
																		v474 = v465
																		v475 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
																	} else {
																		v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																		v448 = v447 + v102&int32(65535)
																		v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 18, 2))))
																		v450 = int32(8)
																		v454 = v449<<(uint(v450)%32) | int32(base.Ui32(v449)>>(uint(v450)%32))
																		v455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 30, 2))))
																		if v455 == int32(0) {
																			v463 = v447
																			v465 = v454
																			v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 42, 2))))
																			v467 = int32(8)
																			v472 = v463
																			v474 = v465
																			v475 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
																		} else {
																			v458 = int32(8)
																			v472 = v447
																			v474 = v454
																			v475 = v455<<(uint(v458)%32) | int32(base.Ui32(v455)>>(uint(v458)%32))
																		}
																	}
																	v476 = int32(65535)
																	v479 = v475 & v476
																	if base.Ui32(v474&v476) < base.Ui32(v479) {
																		v484 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v479-int32(2))), 0, 2))))
																		v485 = int32(8)
																		v495 = v472 + (v484<<(uint(v485)%32)|int32(base.Ui32(v484)>>(uint(v485)%32)))&int32(65535)
																	} else {
																		v495 = int32(0)
																	}
																	if v495 != 0 {
																		v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																		v497 = v495 - v496
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 2))) = uint16(v497)
																		v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 1))))
																		if v502 != int32(255) {
																			if base.I32_extend8_s(v502) < int32(0) {
																				if base.Ui32(v502) <= base.Ui32(int32(191)) {
																					v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 2))))
																					v511 = int32(8)
																					v690 = base.I64_extend_i32_u((v510<<(uint(v511)%32) | int32(base.Ui32(v510)>>(uint(v511)%32))) & int32(16383))
																				} else {
																					if base.Ui32(v502) <= base.Ui32(int32(223)) {
																						v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(5))), 0, 1))))
																						v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 2))))
																						v690 = base.I64_extend_i32_u(v523 | (v524<<(uint(int32(16))%32)|v524)&int32(2096896))
																					} else {
																						if base.Ui32(v502) <= base.Ui32(int32(239)) {
																							v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 4)))
																							v536 = v534 & int32(-241)
																							v542 = int32(8)
																							v690 = base.I64_extend_i32_u(int32(base.Ui32((v534^base.I32_rotr(v536, int32(16)))&int32(-16711936))>>(uint(v542)%32)) ^ base.I32_rotr(v536, v542))
																						} else {
																							v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4)))
																							v554 = int32(8)
																							v560 = int32(base.Ui32((v548^base.I32_rotr(v548, int32(16)))&int32(-16711936))>>(uint(v554)%32)) ^ base.I32_rotr(v548, v554)
																							v690 = base.I64_extend_i32_u(v560)
																						}
																					}
																				}
																			} else {
																				v560 = v502
																				v690 = base.I64_extend_i32_u(v560)
																			}
																		} else {
																			v563 = v495 + int32(4)
																			v564 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 1))))
																			if int32(0) <= v564 {
																				v622 = v564 & int32(255)
																				v624 = int32(1)
																			} else {
																				if base.Ui32(v564) <= base.Ui32(int32(-65)) {
																					v572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 2))))
																					v573 = int32(8)
																					v622 = (v572<<(uint(v573)%32) | int32(base.Ui32(v572)>>(uint(v573)%32))) & int32(16383)
																					v624 = int32(2)
																				} else {
																					if base.Ui32(v564) <= base.Ui32(int32(-33)) {
																						v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(6))), 0, 1))))
																						v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 2))))
																						v622 = v585 | (v586<<(uint(int32(16))%32)|v586)&int32(2096896)
																						v624 = int32(3)
																					} else {
																						if base.Ui32(v564) <= base.Ui32(int32(-17)) {
																							v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
																							v598 = v596 & int32(-241)
																							v604 = int32(8)
																							v622 = int32(base.Ui32((v596^base.I32_rotr(v598, int32(16)))&int32(-16711936))>>(uint(v604)%32)) ^ base.I32_rotr(v598, v604)
																							v624 = int32(4)
																						} else {
																							v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 5, 4)))
																							v616 = int32(8)
																							v622 = int32(base.Ui32((v610^base.I32_rotr(v610, int32(16)))&int32(-16711936))>>(uint(v616)%32)) ^ base.I32_rotr(v610, v616)
																							v624 = int32(5)
																						}
																					}
																				}
																			}
																			v628 = v624 + v563
																			v629 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))))
																			if int32(0) <= v629 {
																				v683 = v629 & int32(255)
																			} else {
																				if base.Ui32(v629) <= base.Ui32(int32(-65)) {
																					v636 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
																					v637 = int32(8)
																					v683 = (v636<<(uint(v637)%32) | int32(base.Ui32(v636)>>(uint(v637)%32))) & int32(16383)
																				} else {
																					if base.Ui32(v629) <= base.Ui32(int32(-33)) {
																						v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(2))), 0, 1))))
																						v649 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
																						v683 = v648 | (v649<<(uint(int32(16))%32)|v649)&int32(2096896)
																					} else {
																						if base.Ui32(v629) <= base.Ui32(int32(-17)) {
																							v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
																							v660 = v658 & int32(-241)
																							v666 = int32(8)
																							v683 = int32(base.Ui32((v658^base.I32_rotr(v660, int32(16)))&int32(-16711936))>>(uint(v666)%32)) ^ base.I32_rotr(v660, v666)
																						} else {
																							v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 1, 4)))
																							v677 = int32(8)
																							v683 = int32(base.Ui32((v671^base.I32_rotr(v671, int32(16)))&int32(-16711936))>>(uint(v677)%32)) ^ base.I32_rotr(v671, v677)
																						}
																					}
																				}
																			}
																			v690 = base.I64_extend_i32_u(v622)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v683)
																		}
																		v692 = v690
																	} else {
																		v692 = int64(-1)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = v175
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 8))) = v692
																	if v166 != int32(512) {
																		v698 = l0 - int32(-64)
																		v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 12, 4)))
																		v702 = v352 + v701
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 4))) = int32(0)
																		v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4))) = v705
																		if v705 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705+v701)), 4, 4))) = v352
																		} else {
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4))) = v352
																		v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4)))
																		if v710 == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4))) = v352
																		} else {
																		}
																		v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4))) = v714 + int32(1)
																	} else {
																		v719 = l0 + int32(80)
																		v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 12, 4)))
																		v723 = v352 + v722
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 4, 4))) = int32(0)
																		v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4))) = v726
																		if v726 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726+v722)), 4, 4))) = v352
																		} else {
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4))) = v352
																		v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4)))
																		if v731 == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4))) = v352
																		} else {
																		}
																		v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = v735 + int32(1)
																	}
																	F__ZN5mtr_t6commitEv(m, v24)
																	mBase = m.M
																	v740 = m.ExcPending
																	if v740 != 0 {
																		v797 = int32(m.ExcTag)
																		v798 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v21
																		F__ZN5mtr_tD2Ev(m, v24)
																		mBase = m.M
																		v804 = m.ExcPending
																		if v804 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v797)
																				m.ExcVals[0] = uint64(v798)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v809 = v352
																		F__ZN5mtr_tD2Ev(m, v24)
																		mBase = m.M
																		v823 = m.ExcPending
																		if v823 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v21 + int32(928)
																			return v809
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
									F__Z15sql_print_errorPKcz(m, int32(8544932), int32(0))
									mBase = m.M
									v234 = m.ExcPending
									if v234 != 0 {
										v797 = int32(m.ExcTag)
										v798 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v21
										F__ZN5mtr_tD2Ev(m, v24)
										mBase = m.M
										v804 = m.ExcPending
										if v804 != 0 {
										} else {
											{
												m.ExcTag = uint32(v797)
												m.ExcVals[0] = uint64(v798)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										F__ZN5mtr_t6commitEv(m, v24)
										mBase = m.M
										v781 = m.ExcPending
										if v781 != 0 {
											v797 = int32(m.ExcTag)
											v798 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v21
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v804 = m.ExcPending
											if v804 != 0 {
											} else {
												{
													m.ExcTag = uint32(v797)
													m.ExcVals[0] = uint64(v798)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v809 = int32(0)
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v823 = m.ExcPending
											if v823 != 0 {
												return int32(0)
											} else {
												m.G0 = v21 + int32(928)
												return v809
											}
										}
									}
								}
							case 1:
								if v87 == int32(0) {
									v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 8)))
									v246 = int64(56)
									v248 = int64(65280)
									v250 = int64(40)
									v253 = int64(16711680)
									v255 = int64(24)
									v257 = int64(4278190080)
									v259 = int64(8)
									v280 = v245<<(uint(v246)%64) | v245&v248<<(uint(v250)%64) | (v245&v253<<(uint(v255)%64) | v245&v257<<(uint(v259)%64)) | (int64(base.Ui64(v245)>>(uint(v259)%64))&v257 | int64(base.Ui64(v245)>>(uint(v255)%64))&v253 | (int64(base.Ui64(v245)>>(uint(v250)%64))&v248 | int64(base.Ui64(v245)>>(uint(v246)%64))))
									if base.Ui64(int64(281474976710656)) <= base.Ui64(v280) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 8))) = v280
										F__Z15sql_print_errorPKcz(m, int32(8419014), v21+int32(48))
										mBase = m.M
										v288 = m.ExcPending
										if v288 != 0 {
											v797 = int32(m.ExcTag)
											v798 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v21
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v804 = m.ExcPending
											if v804 != 0 {
											} else {
												{
													m.ExcTag = uint32(v797)
													m.ExcVals[0] = uint64(v798)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											F__ZN5mtr_t6commitEv(m, v24)
											mBase = m.M
											v781 = m.ExcPending
											if v781 != 0 {
												v797 = int32(m.ExcTag)
												v798 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v21
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v804 = m.ExcPending
												if v804 != 0 {
												} else {
													{
														m.ExcTag = uint32(v797)
														m.ExcVals[0] = uint64(v798)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v809 = int32(0)
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v823 = m.ExcPending
												if v823 != 0 {
													return int32(0)
												} else {
													m.G0 = v21 + int32(928)
													return v809
												}
											}
										}
									} else {
										if base.Ui64(v155) < base.Ui64(v280) {
											v290 = v280
										} else {
											v290 = v155
										}
										v292 = v290
										v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 1))))
										if v294 != 0 {
											v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 46, 4)))
											v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 50, 4)))
											v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 54, 4)))
											base.MemoryCopy(m, v21+int32(80), v119+int32(58), int32(128))
											v304 = int32(16)
											v307 = int32(-16711936)
											v309 = int32(8)
											v337 = int32(base.Ui32((v296^base.I32_rotr(v296, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v296, v309)
											v338 = int32(base.Ui32((v297^base.I32_rotr(v297, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v297, v309)
											v339 = int32(base.Ui32((v295^base.I32_rotr(v295, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v295, v309)
										} else {
											v337 = v87
											v338 = v94
											v339 = int32(-1)
										}
										v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
										if base.Ui64(v340) < base.Ui64(v292) {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v292
										} else {
										}
										if base.Ui32(int32(base.Ui32(v108)>>(uint(int32(4))%32))) <= base.Ui32(l1) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732188), int32(8703539), int32(1158))
											mBase = m.M
											v350 = m.ExcPending
											if v350 != 0 {
												v797 = int32(m.ExcTag)
												v798 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v21
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v804 = m.ExcPending
												if v804 != 0 {
												} else {
													{
														m.ExcTag = uint32(v797)
														m.ExcVals[0] = uint64(v798)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v352 = F___wrap_malloc(m, int32(216))
											mBase = m.M
											v353 = m.ExcPending
											if v353 != 0 {
												v797 = int32(m.ExcTag)
												v798 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v21
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v804 = m.ExcPending
												if v804 != 0 {
												} else {
													{
														m.ExcTag = uint32(v797)
														m.ExcVals[0] = uint64(v798)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												if v352 == int32(0) {
													v809 = int32(0)
													F__ZN5mtr_tD2Ev(m, v24)
													mBase = m.M
													v823 = m.ExcPending
													if v823 != 0 {
														return int32(0)
													} else {
														m.G0 = v21 + int32(928)
														return v809
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 24, 4))) = v338
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 20, 4))) = v337
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 16, 4))) = v339
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 8))) = v155
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = l1
													base.MemoryCopy(m, v352+int32(28), v21+int32(80), int32(128))
													v370 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 4))) = v370
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 160, 4))) = l0
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 172, 2))) = uint16(v102)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 164, 4))) = l2
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 8))) = int64(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = l2
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 200, 4))) = v370
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 180, 4))) = l2
													v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 21, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 156, 1))) = uint8(base.B2i32(v381 != v370))
													v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 168, 4)))
													v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 70, 4)))
													v392 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 176, 4))) = int32(base.Ui32((v386^base.I32_rotr(v386, int32(16)))&int32(-16711936))>>(uint(v392)%32)) ^ base.I32_rotr(v386, v392)
													v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 84, 2))))
													v403 = v398<<(uint(v392)%32) | int32(base.Ui32(v398)>>(uint(v392)%32))
													if base.Ui32(v403&int32(65535)) < base.Ui32(int32(44)) {
														if v352 == int32(0) {
														} else {
															v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v746 == int32(0) {
															} else {
																v750 = F_malloc_usable_size(m, v352)
																mBase = m.M
																v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
															}
														}
														F_dlfree(m, v352)
														mBase = m.M
														F__ZN5mtr_t6commitEv(m, v24)
														mBase = m.M
														v781 = m.ExcPending
														if v781 != 0 {
															v797 = int32(m.ExcTag)
															v798 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v21
															F__ZN5mtr_tD2Ev(m, v24)
															mBase = m.M
															v804 = m.ExcPending
															if v804 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v797)
																	m.ExcVals[0] = uint64(v798)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v809 = int32(0)
															F__ZN5mtr_tD2Ev(m, v24)
															mBase = m.M
															v823 = m.ExcPending
															if v823 != 0 {
																return int32(0)
															} else {
																m.G0 = v21 + int32(928)
																return v809
															}
														}
													} else {
														v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 80, 4)))
														v414 = int32(8)
														v418 = int32(base.Ui32((v408^base.I32_rotr(v408, int32(16)))&int32(-16711936))>>(uint(v414)%32)) ^ base.I32_rotr(v408, v414)
														v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 76, 4)))
														if base.Ui32(v420) <= base.Ui32(v418) {
															if v352 == int32(0) {
															} else {
																v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v746 == int32(0) {
																} else {
																	v750 = F_malloc_usable_size(m, v352)
																	mBase = m.M
																	v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																}
															}
															F_dlfree(m, v352)
															mBase = m.M
															F__ZN5mtr_t6commitEv(m, v24)
															mBase = m.M
															v781 = m.ExcPending
															if v781 != 0 {
																v797 = int32(m.ExcTag)
																v798 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v21
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v804 = m.ExcPending
																if v804 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v797)
																		m.ExcVals[0] = uint64(v798)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v809 = int32(0)
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v823 = m.ExcPending
																if v823 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v21 + int32(928)
																	return v809
																}
															}
														} else {
															v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
															if base.Ui32(v423-int32(46)) <= base.Ui32(v403&int32(65535)) {
																if v352 == int32(0) {
																} else {
																	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v746 == int32(0) {
																	} else {
																		v750 = F_malloc_usable_size(m, v352)
																		mBase = m.M
																		v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																	}
																}
																F_dlfree(m, v352)
																mBase = m.M
																F__ZN5mtr_t6commitEv(m, v24)
																mBase = m.M
																v781 = m.ExcPending
																if v781 != 0 {
																	v797 = int32(m.ExcTag)
																	v798 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v21
																	F__ZN5mtr_tD2Ev(m, v24)
																	mBase = m.M
																	v804 = m.ExcPending
																	if v804 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v797)
																			m.ExcVals[0] = uint64(v798)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v809 = int32(0)
																	F__ZN5mtr_tD2Ev(m, v24)
																	mBase = m.M
																	v823 = m.ExcPending
																	if v823 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v21 + int32(928)
																		return v809
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 180, 4))) = v418
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = v418
																v432 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 32, 4))))
																v437 = F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v418)|v432<<(uint(int64(32))%64), v24, int32(0))
																mBase = m.M
																v438 = m.ExcPending
																if v438 != 0 {
																	v797 = int32(m.ExcTag)
																	v798 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v21
																	F__ZN5mtr_tD2Ev(m, v24)
																	mBase = m.M
																	v804 = m.ExcPending
																	if v804 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v797)
																			m.ExcVals[0] = uint64(v798)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	if v437 == int32(0) {
																		if v352 == int32(0) {
																		} else {
																			v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v746 == int32(0) {
																			} else {
																				v750 = F_malloc_usable_size(m, v352)
																				mBase = m.M
																				v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																			}
																		}
																		F_dlfree(m, v352)
																		mBase = m.M
																		F__ZN5mtr_t6commitEv(m, v24)
																		mBase = m.M
																		v781 = m.ExcPending
																		if v781 != 0 {
																			v797 = int32(m.ExcTag)
																			v798 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v21
																			F__ZN5mtr_tD2Ev(m, v24)
																			mBase = m.M
																			v804 = m.ExcPending
																			if v804 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v797)
																					m.ExcVals[0] = uint64(v798)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v809 = int32(0)
																			F__ZN5mtr_tD2Ev(m, v24)
																			mBase = m.M
																			v823 = m.ExcPending
																			if v823 != 0 {
																				return int32(0)
																			} else {
																				m.G0 = v21 + int32(928)
																				return v809
																			}
																		}
																	} else {
																		v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
																		if v443 != l2 {
																			v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																			v463 = v445
																			v465 = int32(56)
																			v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 42, 2))))
																			v467 = int32(8)
																			v472 = v463
																			v474 = v465
																			v475 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
																		} else {
																			v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																			v448 = v447 + v102&int32(65535)
																			v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 18, 2))))
																			v450 = int32(8)
																			v454 = v449<<(uint(v450)%32) | int32(base.Ui32(v449)>>(uint(v450)%32))
																			v455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 30, 2))))
																			if v455 == int32(0) {
																				v463 = v447
																				v465 = v454
																				v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 42, 2))))
																				v467 = int32(8)
																				v472 = v463
																				v474 = v465
																				v475 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
																			} else {
																				v458 = int32(8)
																				v472 = v447
																				v474 = v454
																				v475 = v455<<(uint(v458)%32) | int32(base.Ui32(v455)>>(uint(v458)%32))
																			}
																		}
																		v476 = int32(65535)
																		v479 = v475 & v476
																		if base.Ui32(v474&v476) < base.Ui32(v479) {
																			v484 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v479-int32(2))), 0, 2))))
																			v485 = int32(8)
																			v495 = v472 + (v484<<(uint(v485)%32)|int32(base.Ui32(v484)>>(uint(v485)%32)))&int32(65535)
																		} else {
																			v495 = int32(0)
																		}
																		if v495 != 0 {
																			v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																			v497 = v495 - v496
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 2))) = uint16(v497)
																			v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 1))))
																			if v502 != int32(255) {
																				if base.I32_extend8_s(v502) < int32(0) {
																					if base.Ui32(v502) <= base.Ui32(int32(191)) {
																						v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 2))))
																						v511 = int32(8)
																						v690 = base.I64_extend_i32_u((v510<<(uint(v511)%32) | int32(base.Ui32(v510)>>(uint(v511)%32))) & int32(16383))
																					} else {
																						if base.Ui32(v502) <= base.Ui32(int32(223)) {
																							v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(5))), 0, 1))))
																							v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 2))))
																							v690 = base.I64_extend_i32_u(v523 | (v524<<(uint(int32(16))%32)|v524)&int32(2096896))
																						} else {
																							if base.Ui32(v502) <= base.Ui32(int32(239)) {
																								v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 4)))
																								v536 = v534 & int32(-241)
																								v542 = int32(8)
																								v690 = base.I64_extend_i32_u(int32(base.Ui32((v534^base.I32_rotr(v536, int32(16)))&int32(-16711936))>>(uint(v542)%32)) ^ base.I32_rotr(v536, v542))
																							} else {
																								v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4)))
																								v554 = int32(8)
																								v560 = int32(base.Ui32((v548^base.I32_rotr(v548, int32(16)))&int32(-16711936))>>(uint(v554)%32)) ^ base.I32_rotr(v548, v554)
																								v690 = base.I64_extend_i32_u(v560)
																							}
																						}
																					}
																				} else {
																					v560 = v502
																					v690 = base.I64_extend_i32_u(v560)
																				}
																			} else {
																				v563 = v495 + int32(4)
																				v564 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 1))))
																				if int32(0) <= v564 {
																					v622 = v564 & int32(255)
																					v624 = int32(1)
																				} else {
																					if base.Ui32(v564) <= base.Ui32(int32(-65)) {
																						v572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 2))))
																						v573 = int32(8)
																						v622 = (v572<<(uint(v573)%32) | int32(base.Ui32(v572)>>(uint(v573)%32))) & int32(16383)
																						v624 = int32(2)
																					} else {
																						if base.Ui32(v564) <= base.Ui32(int32(-33)) {
																							v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(6))), 0, 1))))
																							v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 2))))
																							v622 = v585 | (v586<<(uint(int32(16))%32)|v586)&int32(2096896)
																							v624 = int32(3)
																						} else {
																							if base.Ui32(v564) <= base.Ui32(int32(-17)) {
																								v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
																								v598 = v596 & int32(-241)
																								v604 = int32(8)
																								v622 = int32(base.Ui32((v596^base.I32_rotr(v598, int32(16)))&int32(-16711936))>>(uint(v604)%32)) ^ base.I32_rotr(v598, v604)
																								v624 = int32(4)
																							} else {
																								v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 5, 4)))
																								v616 = int32(8)
																								v622 = int32(base.Ui32((v610^base.I32_rotr(v610, int32(16)))&int32(-16711936))>>(uint(v616)%32)) ^ base.I32_rotr(v610, v616)
																								v624 = int32(5)
																							}
																						}
																					}
																				}
																				v628 = v624 + v563
																				v629 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))))
																				if int32(0) <= v629 {
																					v683 = v629 & int32(255)
																				} else {
																					if base.Ui32(v629) <= base.Ui32(int32(-65)) {
																						v636 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
																						v637 = int32(8)
																						v683 = (v636<<(uint(v637)%32) | int32(base.Ui32(v636)>>(uint(v637)%32))) & int32(16383)
																					} else {
																						if base.Ui32(v629) <= base.Ui32(int32(-33)) {
																							v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(2))), 0, 1))))
																							v649 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
																							v683 = v648 | (v649<<(uint(int32(16))%32)|v649)&int32(2096896)
																						} else {
																							if base.Ui32(v629) <= base.Ui32(int32(-17)) {
																								v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
																								v660 = v658 & int32(-241)
																								v666 = int32(8)
																								v683 = int32(base.Ui32((v658^base.I32_rotr(v660, int32(16)))&int32(-16711936))>>(uint(v666)%32)) ^ base.I32_rotr(v660, v666)
																							} else {
																								v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 1, 4)))
																								v677 = int32(8)
																								v683 = int32(base.Ui32((v671^base.I32_rotr(v671, int32(16)))&int32(-16711936))>>(uint(v677)%32)) ^ base.I32_rotr(v671, v677)
																							}
																						}
																					}
																				}
																				v690 = base.I64_extend_i32_u(v622)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v683)
																			}
																			v692 = v690
																		} else {
																			v692 = int64(-1)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = v175
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 8))) = v692
																		if v166 != int32(512) {
																			v698 = l0 - int32(-64)
																			v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 12, 4)))
																			v702 = v352 + v701
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 4))) = int32(0)
																			v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4))) = v705
																			if v705 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705+v701)), 4, 4))) = v352
																			} else {
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4))) = v352
																			v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4)))
																			if v710 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4))) = v352
																			} else {
																			}
																			v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4))) = v714 + int32(1)
																		} else {
																			v719 = l0 + int32(80)
																			v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 12, 4)))
																			v723 = v352 + v722
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 4, 4))) = int32(0)
																			v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4))) = v726
																			if v726 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726+v722)), 4, 4))) = v352
																			} else {
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4))) = v352
																			v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4)))
																			if v731 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4))) = v352
																			} else {
																			}
																			v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = v735 + int32(1)
																		}
																		F__ZN5mtr_t6commitEv(m, v24)
																		mBase = m.M
																		v740 = m.ExcPending
																		if v740 != 0 {
																			v797 = int32(m.ExcTag)
																			v798 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v21
																			F__ZN5mtr_tD2Ev(m, v24)
																			mBase = m.M
																			v804 = m.ExcPending
																			if v804 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v797)
																					m.ExcVals[0] = uint64(v798)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v809 = v352
																			F__ZN5mtr_tD2Ev(m, v24)
																			mBase = m.M
																			v823 = m.ExcPending
																			if v823 != 0 {
																				return int32(0)
																			} else {
																				m.G0 = v21 + int32(928)
																				return v809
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
								} else {
									v292 = v165
									v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 1))))
									if v294 != 0 {
										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 46, 4)))
										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 50, 4)))
										v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 54, 4)))
										base.MemoryCopy(m, v21+int32(80), v119+int32(58), int32(128))
										v304 = int32(16)
										v307 = int32(-16711936)
										v309 = int32(8)
										v337 = int32(base.Ui32((v296^base.I32_rotr(v296, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v296, v309)
										v338 = int32(base.Ui32((v297^base.I32_rotr(v297, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v297, v309)
										v339 = int32(base.Ui32((v295^base.I32_rotr(v295, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v295, v309)
									} else {
										v337 = v87
										v338 = v94
										v339 = int32(-1)
									}
									v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
									if base.Ui64(v340) < base.Ui64(v292) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v292
									} else {
									}
									if base.Ui32(int32(base.Ui32(v108)>>(uint(int32(4))%32))) <= base.Ui32(l1) {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732188), int32(8703539), int32(1158))
										mBase = m.M
										v350 = m.ExcPending
										if v350 != 0 {
											v797 = int32(m.ExcTag)
											v798 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v21
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v804 = m.ExcPending
											if v804 != 0 {
											} else {
												{
													m.ExcTag = uint32(v797)
													m.ExcVals[0] = uint64(v798)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v352 = F___wrap_malloc(m, int32(216))
										mBase = m.M
										v353 = m.ExcPending
										if v353 != 0 {
											v797 = int32(m.ExcTag)
											v798 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v21
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v804 = m.ExcPending
											if v804 != 0 {
											} else {
												{
													m.ExcTag = uint32(v797)
													m.ExcVals[0] = uint64(v798)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											if v352 == int32(0) {
												v809 = int32(0)
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v823 = m.ExcPending
												if v823 != 0 {
													return int32(0)
												} else {
													m.G0 = v21 + int32(928)
													return v809
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 24, 4))) = v338
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 20, 4))) = v337
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 16, 4))) = v339
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 8))) = v155
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = l1
												base.MemoryCopy(m, v352+int32(28), v21+int32(80), int32(128))
												v370 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 4))) = v370
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 160, 4))) = l0
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 172, 2))) = uint16(v102)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 164, 4))) = l2
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 8))) = int64(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = l2
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 200, 4))) = v370
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 180, 4))) = l2
												v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 21, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 156, 1))) = uint8(base.B2i32(v381 != v370))
												v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 168, 4)))
												v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 70, 4)))
												v392 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 176, 4))) = int32(base.Ui32((v386^base.I32_rotr(v386, int32(16)))&int32(-16711936))>>(uint(v392)%32)) ^ base.I32_rotr(v386, v392)
												v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 84, 2))))
												v403 = v398<<(uint(v392)%32) | int32(base.Ui32(v398)>>(uint(v392)%32))
												if base.Ui32(v403&int32(65535)) < base.Ui32(int32(44)) {
													if v352 == int32(0) {
													} else {
														v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v746 == int32(0) {
														} else {
															v750 = F_malloc_usable_size(m, v352)
															mBase = m.M
															v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
														}
													}
													F_dlfree(m, v352)
													mBase = m.M
													F__ZN5mtr_t6commitEv(m, v24)
													mBase = m.M
													v781 = m.ExcPending
													if v781 != 0 {
														v797 = int32(m.ExcTag)
														v798 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v21
														F__ZN5mtr_tD2Ev(m, v24)
														mBase = m.M
														v804 = m.ExcPending
														if v804 != 0 {
														} else {
															{
																m.ExcTag = uint32(v797)
																m.ExcVals[0] = uint64(v798)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v809 = int32(0)
														F__ZN5mtr_tD2Ev(m, v24)
														mBase = m.M
														v823 = m.ExcPending
														if v823 != 0 {
															return int32(0)
														} else {
															m.G0 = v21 + int32(928)
															return v809
														}
													}
												} else {
													v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 80, 4)))
													v414 = int32(8)
													v418 = int32(base.Ui32((v408^base.I32_rotr(v408, int32(16)))&int32(-16711936))>>(uint(v414)%32)) ^ base.I32_rotr(v408, v414)
													v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 76, 4)))
													if base.Ui32(v420) <= base.Ui32(v418) {
														if v352 == int32(0) {
														} else {
															v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v746 == int32(0) {
															} else {
																v750 = F_malloc_usable_size(m, v352)
																mBase = m.M
																v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
															}
														}
														F_dlfree(m, v352)
														mBase = m.M
														F__ZN5mtr_t6commitEv(m, v24)
														mBase = m.M
														v781 = m.ExcPending
														if v781 != 0 {
															v797 = int32(m.ExcTag)
															v798 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v21
															F__ZN5mtr_tD2Ev(m, v24)
															mBase = m.M
															v804 = m.ExcPending
															if v804 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v797)
																	m.ExcVals[0] = uint64(v798)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v809 = int32(0)
															F__ZN5mtr_tD2Ev(m, v24)
															mBase = m.M
															v823 = m.ExcPending
															if v823 != 0 {
																return int32(0)
															} else {
																m.G0 = v21 + int32(928)
																return v809
															}
														}
													} else {
														v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
														if base.Ui32(v423-int32(46)) <= base.Ui32(v403&int32(65535)) {
															if v352 == int32(0) {
															} else {
																v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v746 == int32(0) {
																} else {
																	v750 = F_malloc_usable_size(m, v352)
																	mBase = m.M
																	v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																}
															}
															F_dlfree(m, v352)
															mBase = m.M
															F__ZN5mtr_t6commitEv(m, v24)
															mBase = m.M
															v781 = m.ExcPending
															if v781 != 0 {
																v797 = int32(m.ExcTag)
																v798 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v21
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v804 = m.ExcPending
																if v804 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v797)
																		m.ExcVals[0] = uint64(v798)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v809 = int32(0)
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v823 = m.ExcPending
																if v823 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v21 + int32(928)
																	return v809
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 180, 4))) = v418
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = v418
															v432 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 32, 4))))
															v437 = F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v418)|v432<<(uint(int64(32))%64), v24, int32(0))
															mBase = m.M
															v438 = m.ExcPending
															if v438 != 0 {
																v797 = int32(m.ExcTag)
																v798 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v21
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v804 = m.ExcPending
																if v804 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v797)
																		m.ExcVals[0] = uint64(v798)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																if v437 == int32(0) {
																	if v352 == int32(0) {
																	} else {
																		v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v746 == int32(0) {
																		} else {
																			v750 = F_malloc_usable_size(m, v352)
																			mBase = m.M
																			v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																		}
																	}
																	F_dlfree(m, v352)
																	mBase = m.M
																	F__ZN5mtr_t6commitEv(m, v24)
																	mBase = m.M
																	v781 = m.ExcPending
																	if v781 != 0 {
																		v797 = int32(m.ExcTag)
																		v798 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v21
																		F__ZN5mtr_tD2Ev(m, v24)
																		mBase = m.M
																		v804 = m.ExcPending
																		if v804 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v797)
																				m.ExcVals[0] = uint64(v798)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v809 = int32(0)
																		F__ZN5mtr_tD2Ev(m, v24)
																		mBase = m.M
																		v823 = m.ExcPending
																		if v823 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v21 + int32(928)
																			return v809
																		}
																	}
																} else {
																	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
																	if v443 != l2 {
																		v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																		v463 = v445
																		v465 = int32(56)
																		v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 42, 2))))
																		v467 = int32(8)
																		v472 = v463
																		v474 = v465
																		v475 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
																	} else {
																		v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																		v448 = v447 + v102&int32(65535)
																		v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 18, 2))))
																		v450 = int32(8)
																		v454 = v449<<(uint(v450)%32) | int32(base.Ui32(v449)>>(uint(v450)%32))
																		v455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 30, 2))))
																		if v455 == int32(0) {
																			v463 = v447
																			v465 = v454
																			v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 42, 2))))
																			v467 = int32(8)
																			v472 = v463
																			v474 = v465
																			v475 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
																		} else {
																			v458 = int32(8)
																			v472 = v447
																			v474 = v454
																			v475 = v455<<(uint(v458)%32) | int32(base.Ui32(v455)>>(uint(v458)%32))
																		}
																	}
																	v476 = int32(65535)
																	v479 = v475 & v476
																	if base.Ui32(v474&v476) < base.Ui32(v479) {
																		v484 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v479-int32(2))), 0, 2))))
																		v485 = int32(8)
																		v495 = v472 + (v484<<(uint(v485)%32)|int32(base.Ui32(v484)>>(uint(v485)%32)))&int32(65535)
																	} else {
																		v495 = int32(0)
																	}
																	if v495 != 0 {
																		v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																		v497 = v495 - v496
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 2))) = uint16(v497)
																		v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 1))))
																		if v502 != int32(255) {
																			if base.I32_extend8_s(v502) < int32(0) {
																				if base.Ui32(v502) <= base.Ui32(int32(191)) {
																					v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 2))))
																					v511 = int32(8)
																					v690 = base.I64_extend_i32_u((v510<<(uint(v511)%32) | int32(base.Ui32(v510)>>(uint(v511)%32))) & int32(16383))
																				} else {
																					if base.Ui32(v502) <= base.Ui32(int32(223)) {
																						v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(5))), 0, 1))))
																						v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 2))))
																						v690 = base.I64_extend_i32_u(v523 | (v524<<(uint(int32(16))%32)|v524)&int32(2096896))
																					} else {
																						if base.Ui32(v502) <= base.Ui32(int32(239)) {
																							v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 4)))
																							v536 = v534 & int32(-241)
																							v542 = int32(8)
																							v690 = base.I64_extend_i32_u(int32(base.Ui32((v534^base.I32_rotr(v536, int32(16)))&int32(-16711936))>>(uint(v542)%32)) ^ base.I32_rotr(v536, v542))
																						} else {
																							v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4)))
																							v554 = int32(8)
																							v560 = int32(base.Ui32((v548^base.I32_rotr(v548, int32(16)))&int32(-16711936))>>(uint(v554)%32)) ^ base.I32_rotr(v548, v554)
																							v690 = base.I64_extend_i32_u(v560)
																						}
																					}
																				}
																			} else {
																				v560 = v502
																				v690 = base.I64_extend_i32_u(v560)
																			}
																		} else {
																			v563 = v495 + int32(4)
																			v564 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 1))))
																			if int32(0) <= v564 {
																				v622 = v564 & int32(255)
																				v624 = int32(1)
																			} else {
																				if base.Ui32(v564) <= base.Ui32(int32(-65)) {
																					v572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 2))))
																					v573 = int32(8)
																					v622 = (v572<<(uint(v573)%32) | int32(base.Ui32(v572)>>(uint(v573)%32))) & int32(16383)
																					v624 = int32(2)
																				} else {
																					if base.Ui32(v564) <= base.Ui32(int32(-33)) {
																						v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(6))), 0, 1))))
																						v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 2))))
																						v622 = v585 | (v586<<(uint(int32(16))%32)|v586)&int32(2096896)
																						v624 = int32(3)
																					} else {
																						if base.Ui32(v564) <= base.Ui32(int32(-17)) {
																							v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
																							v598 = v596 & int32(-241)
																							v604 = int32(8)
																							v622 = int32(base.Ui32((v596^base.I32_rotr(v598, int32(16)))&int32(-16711936))>>(uint(v604)%32)) ^ base.I32_rotr(v598, v604)
																							v624 = int32(4)
																						} else {
																							v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 5, 4)))
																							v616 = int32(8)
																							v622 = int32(base.Ui32((v610^base.I32_rotr(v610, int32(16)))&int32(-16711936))>>(uint(v616)%32)) ^ base.I32_rotr(v610, v616)
																							v624 = int32(5)
																						}
																					}
																				}
																			}
																			v628 = v624 + v563
																			v629 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))))
																			if int32(0) <= v629 {
																				v683 = v629 & int32(255)
																			} else {
																				if base.Ui32(v629) <= base.Ui32(int32(-65)) {
																					v636 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
																					v637 = int32(8)
																					v683 = (v636<<(uint(v637)%32) | int32(base.Ui32(v636)>>(uint(v637)%32))) & int32(16383)
																				} else {
																					if base.Ui32(v629) <= base.Ui32(int32(-33)) {
																						v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(2))), 0, 1))))
																						v649 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
																						v683 = v648 | (v649<<(uint(int32(16))%32)|v649)&int32(2096896)
																					} else {
																						if base.Ui32(v629) <= base.Ui32(int32(-17)) {
																							v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
																							v660 = v658 & int32(-241)
																							v666 = int32(8)
																							v683 = int32(base.Ui32((v658^base.I32_rotr(v660, int32(16)))&int32(-16711936))>>(uint(v666)%32)) ^ base.I32_rotr(v660, v666)
																						} else {
																							v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 1, 4)))
																							v677 = int32(8)
																							v683 = int32(base.Ui32((v671^base.I32_rotr(v671, int32(16)))&int32(-16711936))>>(uint(v677)%32)) ^ base.I32_rotr(v671, v677)
																						}
																					}
																				}
																			}
																			v690 = base.I64_extend_i32_u(v622)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v683)
																		}
																		v692 = v690
																	} else {
																		v692 = int64(-1)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = v175
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 8))) = v692
																	if v166 != int32(512) {
																		v698 = l0 - int32(-64)
																		v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 12, 4)))
																		v702 = v352 + v701
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 4))) = int32(0)
																		v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4))) = v705
																		if v705 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705+v701)), 4, 4))) = v352
																		} else {
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4))) = v352
																		v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4)))
																		if v710 == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4))) = v352
																		} else {
																		}
																		v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4))) = v714 + int32(1)
																	} else {
																		v719 = l0 + int32(80)
																		v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 12, 4)))
																		v723 = v352 + v722
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 4, 4))) = int32(0)
																		v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4))) = v726
																		if v726 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726+v722)), 4, 4))) = v352
																		} else {
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4))) = v352
																		v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4)))
																		if v731 == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4))) = v352
																		} else {
																		}
																		v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = v735 + int32(1)
																	}
																	F__ZN5mtr_t6commitEv(m, v24)
																	mBase = m.M
																	v740 = m.ExcPending
																	if v740 != 0 {
																		v797 = int32(m.ExcTag)
																		v798 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v21
																		F__ZN5mtr_tD2Ev(m, v24)
																		mBase = m.M
																		v804 = m.ExcPending
																		if v804 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v797)
																				m.ExcVals[0] = uint64(v798)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v809 = v352
																		F__ZN5mtr_tD2Ev(m, v24)
																		mBase = m.M
																		v823 = m.ExcPending
																		if v823 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v21 + int32(928)
																			return v809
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
							default:
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v175
								F__Z15sql_print_errorPKcz(m, int32(8430588), v21+int32(32))
								mBase = m.M
								v240 = m.ExcPending
								if v240 != 0 {
									v797 = int32(m.ExcTag)
									v798 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v21
									F__ZN5mtr_tD2Ev(m, v24)
									mBase = m.M
									v804 = m.ExcPending
									if v804 != 0 {
									} else {
										{
											m.ExcTag = uint32(v797)
											m.ExcVals[0] = uint64(v798)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									F__ZN5mtr_t6commitEv(m, v24)
									mBase = m.M
									v781 = m.ExcPending
									if v781 != 0 {
										v797 = int32(m.ExcTag)
										v798 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v21
										F__ZN5mtr_tD2Ev(m, v24)
										mBase = m.M
										v804 = m.ExcPending
										if v804 != 0 {
										} else {
											{
												m.ExcTag = uint32(v797)
												m.ExcVals[0] = uint64(v798)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v809 = int32(0)
										F__ZN5mtr_tD2Ev(m, v24)
										mBase = m.M
										v823 = m.ExcPending
										if v823 != 0 {
											return int32(0)
										} else {
											m.G0 = v21 + int32(928)
											return v809
										}
									}
								}
							case 3:
								if v87 == int32(256) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v94
									F__Z15sql_print_errorPKcz(m, int32(8430629), v21)
									mBase = m.M
									v766 = m.ExcPending
									if v766 != 0 {
										v797 = int32(m.ExcTag)
										v798 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v21
										F__ZN5mtr_tD2Ev(m, v24)
										mBase = m.M
										v804 = m.ExcPending
										if v804 != 0 {
										} else {
											{
												m.ExcTag = uint32(v797)
												m.ExcVals[0] = uint64(v798)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										F__ZN5mtr_t6commitEv(m, v24)
										mBase = m.M
										v781 = m.ExcPending
										if v781 != 0 {
											v797 = int32(m.ExcTag)
											v798 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v21
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v804 = m.ExcPending
											if v804 != 0 {
											} else {
												{
													m.ExcTag = uint32(v797)
													m.ExcVals[0] = uint64(v798)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v809 = int32(0)
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v823 = m.ExcPending
											if v823 != 0 {
												return int32(0)
											} else {
												m.G0 = v21 + int32(928)
												return v809
											}
										}
									}
								} else {
									v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 8)))
									v246 = int64(56)
									v248 = int64(65280)
									v250 = int64(40)
									v253 = int64(16711680)
									v255 = int64(24)
									v257 = int64(4278190080)
									v259 = int64(8)
									v280 = v245<<(uint(v246)%64) | v245&v248<<(uint(v250)%64) | (v245&v253<<(uint(v255)%64) | v245&v257<<(uint(v259)%64)) | (int64(base.Ui64(v245)>>(uint(v259)%64))&v257 | int64(base.Ui64(v245)>>(uint(v255)%64))&v253 | (int64(base.Ui64(v245)>>(uint(v250)%64))&v248 | int64(base.Ui64(v245)>>(uint(v246)%64))))
									if base.Ui64(int64(281474976710656)) <= base.Ui64(v280) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 8))) = v280
										F__Z15sql_print_errorPKcz(m, int32(8419014), v21+int32(48))
										mBase = m.M
										v288 = m.ExcPending
										if v288 != 0 {
											v797 = int32(m.ExcTag)
											v798 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v21
											F__ZN5mtr_tD2Ev(m, v24)
											mBase = m.M
											v804 = m.ExcPending
											if v804 != 0 {
											} else {
												{
													m.ExcTag = uint32(v797)
													m.ExcVals[0] = uint64(v798)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											F__ZN5mtr_t6commitEv(m, v24)
											mBase = m.M
											v781 = m.ExcPending
											if v781 != 0 {
												v797 = int32(m.ExcTag)
												v798 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v21
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v804 = m.ExcPending
												if v804 != 0 {
												} else {
													{
														m.ExcTag = uint32(v797)
														m.ExcVals[0] = uint64(v798)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v809 = int32(0)
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v823 = m.ExcPending
												if v823 != 0 {
													return int32(0)
												} else {
													m.G0 = v21 + int32(928)
													return v809
												}
											}
										}
									} else {
										if base.Ui64(v155) < base.Ui64(v280) {
											v290 = v280
										} else {
											v290 = v155
										}
										v292 = v290
										v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 1))))
										if v294 != 0 {
											v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 46, 4)))
											v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 50, 4)))
											v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 54, 4)))
											base.MemoryCopy(m, v21+int32(80), v119+int32(58), int32(128))
											v304 = int32(16)
											v307 = int32(-16711936)
											v309 = int32(8)
											v337 = int32(base.Ui32((v296^base.I32_rotr(v296, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v296, v309)
											v338 = int32(base.Ui32((v297^base.I32_rotr(v297, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v297, v309)
											v339 = int32(base.Ui32((v295^base.I32_rotr(v295, v304))&v307)>>(uint(v309)%32)) ^ base.I32_rotr(v295, v309)
										} else {
											v337 = v87
											v338 = v94
											v339 = int32(-1)
										}
										v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
										if base.Ui64(v340) < base.Ui64(v292) {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v292
										} else {
										}
										if base.Ui32(int32(base.Ui32(v108)>>(uint(int32(4))%32))) <= base.Ui32(l1) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732188), int32(8703539), int32(1158))
											mBase = m.M
											v350 = m.ExcPending
											if v350 != 0 {
												v797 = int32(m.ExcTag)
												v798 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v21
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v804 = m.ExcPending
												if v804 != 0 {
												} else {
													{
														m.ExcTag = uint32(v797)
														m.ExcVals[0] = uint64(v798)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v352 = F___wrap_malloc(m, int32(216))
											mBase = m.M
											v353 = m.ExcPending
											if v353 != 0 {
												v797 = int32(m.ExcTag)
												v798 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v21
												F__ZN5mtr_tD2Ev(m, v24)
												mBase = m.M
												v804 = m.ExcPending
												if v804 != 0 {
												} else {
													{
														m.ExcTag = uint32(v797)
														m.ExcVals[0] = uint64(v798)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												if v352 == int32(0) {
													v809 = int32(0)
													F__ZN5mtr_tD2Ev(m, v24)
													mBase = m.M
													v823 = m.ExcPending
													if v823 != 0 {
														return int32(0)
													} else {
														m.G0 = v21 + int32(928)
														return v809
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 24, 4))) = v338
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 20, 4))) = v337
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 16, 4))) = v339
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 8))) = v155
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = l1
													base.MemoryCopy(m, v352+int32(28), v21+int32(80), int32(128))
													v370 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 4))) = v370
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 160, 4))) = l0
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 172, 2))) = uint16(v102)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 164, 4))) = l2
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 8))) = int64(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = l2
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 200, 4))) = v370
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 180, 4))) = l2
													v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 21, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 156, 1))) = uint8(base.B2i32(v381 != v370))
													v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 168, 4)))
													v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 70, 4)))
													v392 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 176, 4))) = int32(base.Ui32((v386^base.I32_rotr(v386, int32(16)))&int32(-16711936))>>(uint(v392)%32)) ^ base.I32_rotr(v386, v392)
													v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 84, 2))))
													v403 = v398<<(uint(v392)%32) | int32(base.Ui32(v398)>>(uint(v392)%32))
													if base.Ui32(v403&int32(65535)) < base.Ui32(int32(44)) {
														if v352 == int32(0) {
														} else {
															v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v746 == int32(0) {
															} else {
																v750 = F_malloc_usable_size(m, v352)
																mBase = m.M
																v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
															}
														}
														F_dlfree(m, v352)
														mBase = m.M
														F__ZN5mtr_t6commitEv(m, v24)
														mBase = m.M
														v781 = m.ExcPending
														if v781 != 0 {
															v797 = int32(m.ExcTag)
															v798 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v21
															F__ZN5mtr_tD2Ev(m, v24)
															mBase = m.M
															v804 = m.ExcPending
															if v804 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v797)
																	m.ExcVals[0] = uint64(v798)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v809 = int32(0)
															F__ZN5mtr_tD2Ev(m, v24)
															mBase = m.M
															v823 = m.ExcPending
															if v823 != 0 {
																return int32(0)
															} else {
																m.G0 = v21 + int32(928)
																return v809
															}
														}
													} else {
														v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 80, 4)))
														v414 = int32(8)
														v418 = int32(base.Ui32((v408^base.I32_rotr(v408, int32(16)))&int32(-16711936))>>(uint(v414)%32)) ^ base.I32_rotr(v408, v414)
														v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 76, 4)))
														if base.Ui32(v420) <= base.Ui32(v418) {
															if v352 == int32(0) {
															} else {
																v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v746 == int32(0) {
																} else {
																	v750 = F_malloc_usable_size(m, v352)
																	mBase = m.M
																	v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																}
															}
															F_dlfree(m, v352)
															mBase = m.M
															F__ZN5mtr_t6commitEv(m, v24)
															mBase = m.M
															v781 = m.ExcPending
															if v781 != 0 {
																v797 = int32(m.ExcTag)
																v798 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v21
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v804 = m.ExcPending
																if v804 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v797)
																		m.ExcVals[0] = uint64(v798)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v809 = int32(0)
																F__ZN5mtr_tD2Ev(m, v24)
																mBase = m.M
																v823 = m.ExcPending
																if v823 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v21 + int32(928)
																	return v809
																}
															}
														} else {
															v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
															if base.Ui32(v423-int32(46)) <= base.Ui32(v403&int32(65535)) {
																if v352 == int32(0) {
																} else {
																	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v746 == int32(0) {
																	} else {
																		v750 = F_malloc_usable_size(m, v352)
																		mBase = m.M
																		v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																	}
																}
																F_dlfree(m, v352)
																mBase = m.M
																F__ZN5mtr_t6commitEv(m, v24)
																mBase = m.M
																v781 = m.ExcPending
																if v781 != 0 {
																	v797 = int32(m.ExcTag)
																	v798 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v21
																	F__ZN5mtr_tD2Ev(m, v24)
																	mBase = m.M
																	v804 = m.ExcPending
																	if v804 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v797)
																			m.ExcVals[0] = uint64(v798)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v809 = int32(0)
																	F__ZN5mtr_tD2Ev(m, v24)
																	mBase = m.M
																	v823 = m.ExcPending
																	if v823 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v21 + int32(928)
																		return v809
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 180, 4))) = v418
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = v418
																v432 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 32, 4))))
																v437 = F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v418)|v432<<(uint(int64(32))%64), v24, int32(0))
																mBase = m.M
																v438 = m.ExcPending
																if v438 != 0 {
																	v797 = int32(m.ExcTag)
																	v798 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v21
																	F__ZN5mtr_tD2Ev(m, v24)
																	mBase = m.M
																	v804 = m.ExcPending
																	if v804 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v797)
																			m.ExcVals[0] = uint64(v798)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	if v437 == int32(0) {
																		if v352 == int32(0) {
																		} else {
																			v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v746 == int32(0) {
																			} else {
																				v750 = F_malloc_usable_size(m, v352)
																				mBase = m.M
																				v753 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v750))
																			}
																		}
																		F_dlfree(m, v352)
																		mBase = m.M
																		F__ZN5mtr_t6commitEv(m, v24)
																		mBase = m.M
																		v781 = m.ExcPending
																		if v781 != 0 {
																			v797 = int32(m.ExcTag)
																			v798 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v21
																			F__ZN5mtr_tD2Ev(m, v24)
																			mBase = m.M
																			v804 = m.ExcPending
																			if v804 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v797)
																					m.ExcVals[0] = uint64(v798)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v809 = int32(0)
																			F__ZN5mtr_tD2Ev(m, v24)
																			mBase = m.M
																			v823 = m.ExcPending
																			if v823 != 0 {
																				return int32(0)
																			} else {
																				m.G0 = v21 + int32(928)
																				return v809
																			}
																		}
																	} else {
																		v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
																		if v443 != l2 {
																			v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																			v463 = v445
																			v465 = int32(56)
																			v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 42, 2))))
																			v467 = int32(8)
																			v472 = v463
																			v474 = v465
																			v475 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
																		} else {
																			v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																			v448 = v447 + v102&int32(65535)
																			v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 18, 2))))
																			v450 = int32(8)
																			v454 = v449<<(uint(v450)%32) | int32(base.Ui32(v449)>>(uint(v450)%32))
																			v455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 30, 2))))
																			if v455 == int32(0) {
																				v463 = v447
																				v465 = v454
																				v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 42, 2))))
																				v467 = int32(8)
																				v472 = v463
																				v474 = v465
																				v475 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
																			} else {
																				v458 = int32(8)
																				v472 = v447
																				v474 = v454
																				v475 = v455<<(uint(v458)%32) | int32(base.Ui32(v455)>>(uint(v458)%32))
																			}
																		}
																		v476 = int32(65535)
																		v479 = v475 & v476
																		if base.Ui32(v474&v476) < base.Ui32(v479) {
																			v484 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v479-int32(2))), 0, 2))))
																			v485 = int32(8)
																			v495 = v472 + (v484<<(uint(v485)%32)|int32(base.Ui32(v484)>>(uint(v485)%32)))&int32(65535)
																		} else {
																			v495 = int32(0)
																		}
																		if v495 != 0 {
																			v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 168, 4)))
																			v497 = v495 - v496
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 2))) = uint16(v497)
																			v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 1))))
																			if v502 != int32(255) {
																				if base.I32_extend8_s(v502) < int32(0) {
																					if base.Ui32(v502) <= base.Ui32(int32(191)) {
																						v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 2))))
																						v511 = int32(8)
																						v690 = base.I64_extend_i32_u((v510<<(uint(v511)%32) | int32(base.Ui32(v510)>>(uint(v511)%32))) & int32(16383))
																					} else {
																						if base.Ui32(v502) <= base.Ui32(int32(223)) {
																							v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(5))), 0, 1))))
																							v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 2))))
																							v690 = base.I64_extend_i32_u(v523 | (v524<<(uint(int32(16))%32)|v524)&int32(2096896))
																						} else {
																							if base.Ui32(v502) <= base.Ui32(int32(239)) {
																								v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 3, 4)))
																								v536 = v534 & int32(-241)
																								v542 = int32(8)
																								v690 = base.I64_extend_i32_u(int32(base.Ui32((v534^base.I32_rotr(v536, int32(16)))&int32(-16711936))>>(uint(v542)%32)) ^ base.I32_rotr(v536, v542))
																							} else {
																								v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4)))
																								v554 = int32(8)
																								v560 = int32(base.Ui32((v548^base.I32_rotr(v548, int32(16)))&int32(-16711936))>>(uint(v554)%32)) ^ base.I32_rotr(v548, v554)
																								v690 = base.I64_extend_i32_u(v560)
																							}
																						}
																					}
																				} else {
																					v560 = v502
																					v690 = base.I64_extend_i32_u(v560)
																				}
																			} else {
																				v563 = v495 + int32(4)
																				v564 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 1))))
																				if int32(0) <= v564 {
																					v622 = v564 & int32(255)
																					v624 = int32(1)
																				} else {
																					if base.Ui32(v564) <= base.Ui32(int32(-65)) {
																						v572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 2))))
																						v573 = int32(8)
																						v622 = (v572<<(uint(v573)%32) | int32(base.Ui32(v572)>>(uint(v573)%32))) & int32(16383)
																						v624 = int32(2)
																					} else {
																						if base.Ui32(v564) <= base.Ui32(int32(-33)) {
																							v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(6))), 0, 1))))
																							v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 2))))
																							v622 = v585 | (v586<<(uint(int32(16))%32)|v586)&int32(2096896)
																							v624 = int32(3)
																						} else {
																							if base.Ui32(v564) <= base.Ui32(int32(-17)) {
																								v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
																								v598 = v596 & int32(-241)
																								v604 = int32(8)
																								v622 = int32(base.Ui32((v596^base.I32_rotr(v598, int32(16)))&int32(-16711936))>>(uint(v604)%32)) ^ base.I32_rotr(v598, v604)
																								v624 = int32(4)
																							} else {
																								v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 5, 4)))
																								v616 = int32(8)
																								v622 = int32(base.Ui32((v610^base.I32_rotr(v610, int32(16)))&int32(-16711936))>>(uint(v616)%32)) ^ base.I32_rotr(v610, v616)
																								v624 = int32(5)
																							}
																						}
																					}
																				}
																				v628 = v624 + v563
																				v629 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))))
																				if int32(0) <= v629 {
																					v683 = v629 & int32(255)
																				} else {
																					if base.Ui32(v629) <= base.Ui32(int32(-65)) {
																						v636 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
																						v637 = int32(8)
																						v683 = (v636<<(uint(v637)%32) | int32(base.Ui32(v636)>>(uint(v637)%32))) & int32(16383)
																					} else {
																						if base.Ui32(v629) <= base.Ui32(int32(-33)) {
																							v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(2))), 0, 1))))
																							v649 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
																							v683 = v648 | (v649<<(uint(int32(16))%32)|v649)&int32(2096896)
																						} else {
																							if base.Ui32(v629) <= base.Ui32(int32(-17)) {
																								v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
																								v660 = v658 & int32(-241)
																								v666 = int32(8)
																								v683 = int32(base.Ui32((v658^base.I32_rotr(v660, int32(16)))&int32(-16711936))>>(uint(v666)%32)) ^ base.I32_rotr(v660, v666)
																							} else {
																								v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 1, 4)))
																								v677 = int32(8)
																								v683 = int32(base.Ui32((v671^base.I32_rotr(v671, int32(16)))&int32(-16711936))>>(uint(v677)%32)) ^ base.I32_rotr(v671, v677)
																							}
																						}
																					}
																				}
																				v690 = base.I64_extend_i32_u(v622)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v683)
																			}
																			v692 = v690
																		} else {
																			v692 = int64(-1)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = v175
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 8))) = v692
																		if v166 != int32(512) {
																			v698 = l0 - int32(-64)
																			v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 12, 4)))
																			v702 = v352 + v701
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 4))) = int32(0)
																			v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4))) = v705
																			if v705 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705+v701)), 4, 4))) = v352
																			} else {
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4))) = v352
																			v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4)))
																			if v710 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4))) = v352
																			} else {
																			}
																			v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4))) = v714 + int32(1)
																		} else {
																			v719 = l0 + int32(80)
																			v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 12, 4)))
																			v723 = v352 + v722
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 4, 4))) = int32(0)
																			v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4))) = v726
																			if v726 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726+v722)), 4, 4))) = v352
																			} else {
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 4))) = v352
																			v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4)))
																			if v731 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4))) = v352
																			} else {
																			}
																			v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = v735 + int32(1)
																		}
																		F__ZN5mtr_t6commitEv(m, v24)
																		mBase = m.M
																		v740 = m.ExcPending
																		if v740 != 0 {
																			v797 = int32(m.ExcTag)
																			v798 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v21
																			F__ZN5mtr_tD2Ev(m, v24)
																			mBase = m.M
																			v804 = m.ExcPending
																			if v804 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v797)
																					m.ExcVals[0] = uint64(v798)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v809 = v352
																			F__ZN5mtr_tD2Ev(m, v24)
																			mBase = m.M
																			v823 = m.ExcPending
																			if v823 != 0 {
																				return int32(0)
																			} else {
																				m.G0 = v21 + int32(928)
																				return v809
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
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v104
						F__Z15sql_print_errorPKcz(m, int32(8429755), v21+int32(16))
						mBase = m.M
						v118 = m.ExcPending
						if v118 != 0 {
							v797 = int32(m.ExcTag)
							v798 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v21
							F__ZN5mtr_tD2Ev(m, v24)
							mBase = m.M
							v804 = m.ExcPending
							if v804 != 0 {
							} else {
								{
									m.ExcTag = uint32(v797)
									m.ExcVals[0] = uint64(v798)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							F__ZN5mtr_t6commitEv(m, v24)
							mBase = m.M
							v781 = m.ExcPending
							if v781 != 0 {
								v797 = int32(m.ExcTag)
								v798 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v21
								F__ZN5mtr_tD2Ev(m, v24)
								mBase = m.M
								v804 = m.ExcPending
								if v804 != 0 {
								} else {
									{
										m.ExcTag = uint32(v797)
										m.ExcVals[0] = uint64(v798)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v809 = int32(0)
								F__ZN5mtr_tD2Ev(m, v24)
								mBase = m.M
								v823 = m.ExcPending
								if v823 != 0 {
									return int32(0)
								} else {
									m.G0 = v21 + int32(928)
									return v809
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v104
					F__Z15sql_print_errorPKcz(m, int32(8429755), v21+int32(16))
					mBase = m.M
					v118 = m.ExcPending
					if v118 != 0 {
						v797 = int32(m.ExcTag)
						v798 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v21
						F__ZN5mtr_tD2Ev(m, v24)
						mBase = m.M
						v804 = m.ExcPending
						if v804 != 0 {
						} else {
							{
								m.ExcTag = uint32(v797)
								m.ExcVals[0] = uint64(v798)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						F__ZN5mtr_t6commitEv(m, v24)
						mBase = m.M
						v781 = m.ExcPending
						if v781 != 0 {
							v797 = int32(m.ExcTag)
							v798 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v21
							F__ZN5mtr_tD2Ev(m, v24)
							mBase = m.M
							v804 = m.ExcPending
							if v804 != 0 {
							} else {
								{
									m.ExcTag = uint32(v797)
									m.ExcVals[0] = uint64(v798)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v809 = int32(0)
							F__ZN5mtr_tD2Ev(m, v24)
							mBase = m.M
							v823 = m.ExcPending
							if v823 != 0 {
								return int32(0)
							} else {
								m.G0 = v21 + int32(928)
								return v809
							}
						}
					}
				}
			}
		}
	}
}
func F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v131 int32
	_ = v131
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v181 int64
	_ = v181
	var v183 int64
	_ = v183
	var v190 int64
	_ = v190
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v205 int32
	_ = v205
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
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int64
	_ = v360
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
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
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v464 int32
	_ = v464
	var v465 int64
	_ = v465
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	v26 = m.G0
	v28 = v26 - int32(736)
	m.G0 = v28
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	v35 = int32(16)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v35)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v35)), 0, 4)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8)))
	if v30^v33|base.I64_extend_i32_u(v37^v40)|(v44^v45) == int64(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v28 + int32(736)
	return
L2:
	;
	if l6 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 192, 4)))
	if v57&int32(16) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8582679), int32(8703003), int32(6239))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L8:
	;
	v66 = int32(base.Ui32(v57)>>(uint(int32(1))%32)) & int32(7)
	if v66 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v71 = int32(0)
	goto L10
L10:
	;
	v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v73 = int32(16)
	v74 = l1 + v73
	v76 = l4 + int32(32)
	v78 = l1 + int32(4)
	v79 = int32(18740096)
	v81 = v28 + v73
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 12, 4)))
	v83 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 160, 4))) = v83
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4))) = v82
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4))) = v28 + int32(48)
	v97 = v28 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 176, 4))) = v97
	v100 = v28 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 168, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 164, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 172, 4))) = v97
	goto L14
L11:
	;
	v69 = int32(512) << (uint(v66) % 32)
	goto L13
L12:
	;
	v69 = int32(0)
	goto L13
L13:
	;
	v71 = v69
	goto L10
L14:
	;
	goto L15
L15:
	;
	goto L19
L16:
	;
	F__ZN5mtr_tD2Ev(m, v81)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L6
	} else {
		goto L97
	}
L17:
	;
	v464 = int32(m.ExcTag)
	v465 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	F__ZN5mtr_tD2Ev(m, v81)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L6
	} else {
		goto L96
	}
L18:
	;
	F__ZN5mtr_t6commitEv(m, v81)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L17
	} else {
		goto L95
	}
L19:
	;
	v131 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 160, 4))) = v131
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 2))) = uint16(v131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v131
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 712, 4))) = v131
	v148 = v28 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 176, 4))) = v148
	v151 = v28 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 168, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 164, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 172, 4))) = v148
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 6, 1))))
	v157 = v155 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 6, 1))) = uint8(v157)
	goto L21
L20:
	;
	F_abort(m)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L17
	} else {
		goto L94
	}
L21:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4))) = v159
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 6, 1))))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 6, 1))))
	v169 = v161&int32(1) | v164&int32(252) | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 6, 1))) = uint8(v169)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	if v171 == int32(-1) {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if base.I32_extend8_s(v174) < int32(0) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	if l6&base.B2i32(base.Ui32(int32(63)) < base.Ui32(v174)) != 0 {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v181 = int64(56)
	v183 = int64(65280)
	v190 = base.I64_extend_i32_u(v171) << (uint(int64(32)) % 64)
	v191 = v190 | v72
	v192 = int64(16711680)
	v205 = int32(8)
	v222 = int32(0)
	v225 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v72<<(uint(v181)%64)|v72&v183<<(uint(int64(40))%64)|(v191&v192<<(uint(int64(24))%64)|v191&int64(4278190080)<<(uint(int64(8))%64))|(base.I64_extend_i32_u(v171<<(uint(int32(24))%32))|base.I64_extend_i32_u(v171<<(uint(v205)%32))&v192|(base.I64_extend_i32_u(int32(base.Ui32(v171)>>(uint(v205)%32)))&v183|int64(base.Ui64(v190)>>(uint(v181)%64)))), int32(2), v222, int32(10), v81, v222)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	if v225 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v231 = base.AtomicRmwAdd32(m, l4, int32(180), int32(1))
	v232 = m.G1
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+int32(4))), 0, 4)))
	goto L28
L27:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 28, 4)))
	if base.Ui32(v260) <= base.Ui32(v259) {
		goto L40
	} else {
		goto L41
	}
L28:
	;
	v237 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l4, int32(164), 4)))))
	if v235 == v237 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 160, 4))) = v239 + int32(1)
	goto L27
L30:
	;
	goto L31
L31:
	;
	v243 = int32(0)
	v246 = base.AtomicRmwCmpxchg32(m, v76, v243, v243, int32(3))
	if v246 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v76)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L17
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v251 = base.AtomicRmwOr32(m, l4, int32(156), int32(-2147483648))
	if v251 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v76, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L17
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l4, int32(164), 4))), uint32(v235))
	goto L27
L39:
	;
	goto L38
L40:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v28+int32(36), v28+int32(48), int32(8))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L17
	} else {
		goto L43
	}
L41:
	;
	v268 = v259
	goto L42
L42:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
	v272 = v269 + v268<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = l4
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 4))) = v276 + int32(1)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 168, 4)))
	v281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 24, 2))))
	v282 = int32(8)
	v286 = v281<<(uint(v282)%32) | int32(base.Ui32(v281)>>(uint(v282)%32))
	if v71 != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 4)))
	v268 = v267
	goto L42
L44:
	;
	goto L20
L45:
	;
	v430 = base.AtomicRmwAdd32(m, v225, int32(180), int32(1))
	F__ZN5mtr_t6commitEv(m, v81)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L17
	} else {
		goto L88
	}
L46:
	;
	if base.Ui32(int32(2)) <= base.Ui32((v286-int32(11))&int32(65535)) {
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if v281 == int32(2560) {
		goto L67
	} else {
		goto L68
	}
L49:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 28, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 4)))
	if v298 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v325 = F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m, l0, v225, v81, int32(1), v324)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L17
	} else {
		goto L60
	}
L51:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 20, 4)))
	v302 = v301
	v304 = v298 << (uint(int32(3)) % 32)
	goto L54
L52:
	;
	goto L53
L53:
	;
	v324 = int32(0)
	goto L50
L54:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	if v305 != v296 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L53
L56:
	;
	v313 = int32(8)
	v316 = v304 - v313
	if v316 != 0 {
		v302 = v302 + v313
		v304 = v316
		goto L54
	} else {
		goto L59
	}
L57:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302+int32(4))), 0, 4)))
	if v309 != int32(256) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v324 = int32(1)
	goto L50
L59:
	;
	goto L55
L60:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 172, 4)))
	if v327 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v293
	F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t(m, l4, l2, l0, l3, l5, v81)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L17
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v338 = int32(8)
	v343 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v81, l4, v78, int32(base.Ui32((v293^base.I32_rotr(v293, int32(16)))&int32(-16711936))>>(uint(v338)%32))^base.I32_rotr(v293, v338))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L17
	} else {
		goto L65
	}
L64:
	;
	goto L45
L65:
	;
	v346 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v81, l4, v74, int32(0))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L17
	} else {
		goto L66
	}
L66:
	;
	goto L45
L67:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 42, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 28, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 4)))
	if v382 != 0 {
		goto L76
	} else {
		goto L77
	}
L68:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v351 = F__ZN11fil_space_t3getEj(m, v350)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L17
	} else {
		goto L69
	}
L69:
	;
	if v351 == int32(0) {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 192, 1))))
	if v355&int32(48) != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 52, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4)))
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = uint32(v360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = int32(8651794)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v286 & int32(65535)
	F__Z15sql_print_errorPKcz(m, int32(8430669), v28)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L17
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v374 = base.AtomicRmwSub32(m, v351, int32(92), int32(1))
	goto L67
L74:
	;
	goto L73
L75:
	;
	v409 = F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m, l0, v225, v81, int32(1), v408)
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L17
	} else {
		goto L85
	}
L76:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 20, 4)))
	v386 = v385
	v388 = v382 << (uint(int32(3)) % 32)
	goto L79
L77:
	;
	goto L78
L78:
	;
	v408 = int32(0)
	goto L75
L79:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	if v389 != v380 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	v397 = int32(8)
	v400 = v388 - v397
	if v400 != 0 {
		v386 = v386 + v397
		v388 = v400
		goto L79
	} else {
		goto L84
	}
L82:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+int32(4))), 0, 4)))
	if v393 != int32(256) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v408 = int32(1)
	goto L75
L84:
	;
	goto L80
L85:
	;
	v416 = int32(8)
	v421 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v81, l4, v78, int32(base.Ui32((v377^base.I32_rotr(v377, int32(16)))&int32(-16711936))>>(uint(v416)%32))^base.I32_rotr(v377, v416))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L17
	} else {
		goto L86
	}
L86:
	;
	v424 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v81, l4, v74, int32(0))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L17
	} else {
		goto L87
	}
L87:
	;
	goto L45
L88:
	;
	v433 = F___pthread_mutex_lock(m, v79)
	mBase = m.M
	v434 = int32(1)
	v436 = base.AtomicRmwSub32(m, v225, int32(180), v434)
	v438 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v225, v434)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L17
	} else {
		goto L90
	}
L89:
	;
	v446 = F___pthread_mutex_unlock(m, v79)
	mBase = m.M
	goto L19
L90:
	;
	if v438 != 0 {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 172, 4)))
	if v440 == int32(0) {
		goto L89
	} else {
		goto L92
	}
L92:
	;
	v444 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v225, int32(0))
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L17
	} else {
		goto L93
	}
L93:
	;
	goto L89
L94:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L95:
	;
	goto L16
L96:
	;
	{
		m.ExcTag = uint32(v464)
		m.ExcVals[0] = uint64(v465)
		m.ExcPending = 1
	}
	goto L6
L97:
	;
	goto L1
}
func F__Z32handle_sql2003_note184_exceptionP3THDP4ItembS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int64
	_ = v67
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int64
	_ = v166
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v191 int64
	_ = v191
	var v223 int64
	_ = v223
	var v225 int64
	_ = v225
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v240, v240__h uint64
	_, _ = v240, v240__h
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != int32(16) {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if l2 != 0 {
				v39 = F_alloc_root(m, v37, int32(448))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v39 == int32(0) {
						return int32(0)
					} else {
						v159 = F__ZN4ItemC2EP3THD(m, v39, l0)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 96, 4))) = int32(2)
						v162 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 4))) = v162
						v164 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 112, 1))) = uint8(v164)
						v166 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 104, 8))) = v166
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 92, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 88, 4))) = l1
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 120, 8))) = v166
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = int32(16360184)
						v175 = v159 + int32(88)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 84, 4))) = v175
						v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 68, 2))))
						v179 = v177 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 68, 2))) = uint16(v179)
						v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
						v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 70, 2))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = int32(16361128)
						v189 = v182 | v181
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 70, 2))) = uint16(v189)
						v191 = int64(80)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 200, 8))) = v191
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 192, 4))) = v159 + int32(210)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 184, 8))) = v166
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 168, 4))) = v162
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 164, 1))) = uint8(v164)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 148, 4))) = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 144, 4))) = int32(18767492)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 140, 4))) = v159 + int32(92)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 136, 4))) = v175
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 208, 2))) = uint16(v162)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 300, 8))) = v191
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 309, 1))) = uint8(v162)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 292, 4))) = v159 + int32(310)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 196, 4))) = v162
						v223 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						v225 = v223 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v225)>>(uint(int64(32))%64))) != 0 {
							v230 = int32(-1)
						} else {
							v230 = base.I32_wrap_i64(v225)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v230
						v232 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 308, 1))) = uint8(v232)
						v234 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 392, 4))) = v234
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 296, 4))) = v232
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 412, 2))) = uint16(v232)
						v240, v240__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v159, int32(396), v240, v240__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 416, 4))) = v234
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 436, 2))) = uint16(v232)
						base.Simd_p_v128_store(m, v159, int32(420), v240, v240__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 440, 4))) = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 128, 4))) = int32(16228340)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = int32(16227428)
						return v159
					}
				}
			} else {
				v48 = F_alloc_root(m, v37, int32(440))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v48 == int32(0) {
						return int32(0)
					} else {
						v60 = F__ZN4ItemC2EP3THD(m, v48, l0)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = int32(2)
						v63 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = v63
						v65 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 112, 1))) = uint8(v65)
						v67 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 104, 8))) = v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 88, 4))) = l1
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 120, 8))) = v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16360184)
						v76 = v60 + int32(88)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 4))) = v76
						v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))))
						v80 = v78 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v80)
						v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
						v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 70, 2))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16361128)
						v90 = v83 | v82
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 70, 2))) = uint16(v90)
						v92 = int64(80)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 200, 8))) = v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 192, 4))) = v60 + int32(210)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 184, 8))) = v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 168, 4))) = v63
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 164, 1))) = uint8(v65)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 148, 4))) = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 144, 4))) = int32(18767492)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 140, 4))) = v60 + int32(92)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4))) = v76
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 208, 2))) = uint16(v63)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 300, 8))) = v92
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 309, 1))) = uint8(v63)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 292, 4))) = v60 + int32(310)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 196, 4))) = v63
						v124 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						v126 = v124 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v126)>>(uint(int64(32))%64))) != 0 {
							v131 = int32(-1)
						} else {
							v131 = base.I32_wrap_i64(v126)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v131
						v133 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 308, 1))) = uint8(v133)
						v135 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 392, 4))) = v135
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 296, 4))) = v133
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 412, 2))) = uint16(v133)
						v141, v141__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v60, int32(396), v141, v141__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 416, 4))) = v135
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 436, 2))) = uint16(v133)
						base.Simd_p_v128_store(m, v60, int32(420), v141, v141__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 4))) = int32(16758596)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16757684)
						v265 = v60
						return v265
					}
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 856, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l3)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if v19 != int32(1) {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if l2 != 0 {
						v39 = F_alloc_root(m, v37, int32(448))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v39 == int32(0) {
								return int32(0)
							} else {
								v159 = F__ZN4ItemC2EP3THD(m, v39, l0)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 96, 4))) = int32(2)
								v162 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 4))) = v162
								v164 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 112, 1))) = uint8(v164)
								v166 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 104, 8))) = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 92, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 88, 4))) = l1
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 120, 8))) = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = int32(16360184)
								v175 = v159 + int32(88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 84, 4))) = v175
								v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 68, 2))))
								v179 = v177 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 68, 2))) = uint16(v179)
								v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
								v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4))) = int32(18519836)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = int32(16361128)
								v189 = v182 | v181
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 70, 2))) = uint16(v189)
								v191 = int64(80)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 200, 8))) = v191
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 192, 4))) = v159 + int32(210)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 184, 8))) = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 168, 4))) = v162
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 164, 1))) = uint8(v164)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 148, 4))) = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 144, 4))) = int32(18767492)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 140, 4))) = v159 + int32(92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 136, 4))) = v175
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 208, 2))) = uint16(v162)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 300, 8))) = v191
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 309, 1))) = uint8(v162)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 292, 4))) = v159 + int32(310)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 196, 4))) = v162
								v223 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
								v225 = v223 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v225)>>(uint(int64(32))%64))) != 0 {
									v230 = int32(-1)
								} else {
									v230 = base.I32_wrap_i64(v225)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v230
								v232 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 308, 1))) = uint8(v232)
								v234 = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 392, 4))) = v234
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 296, 4))) = v232
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 412, 2))) = uint16(v232)
								v240, v240__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v159, int32(396), v240, v240__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 416, 4))) = v234
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 436, 2))) = uint16(v232)
								base.Simd_p_v128_store(m, v159, int32(420), v240, v240__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 440, 4))) = int32(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 128, 4))) = int32(16228340)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = int32(16227428)
								return v159
							}
						}
					} else {
						v48 = F_alloc_root(m, v37, int32(440))
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v48 == int32(0) {
								return int32(0)
							} else {
								v60 = F__ZN4ItemC2EP3THD(m, v48, l0)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = int32(2)
								v63 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = v63
								v65 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 112, 1))) = uint8(v65)
								v67 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 104, 8))) = v67
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 88, 4))) = l1
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 120, 8))) = v67
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16360184)
								v76 = v60 + int32(88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 4))) = v76
								v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))))
								v80 = v78 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v80)
								v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
								v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = int32(18519836)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16361128)
								v90 = v83 | v82
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 70, 2))) = uint16(v90)
								v92 = int64(80)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 200, 8))) = v92
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 192, 4))) = v60 + int32(210)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 184, 8))) = v67
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 168, 4))) = v63
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 164, 1))) = uint8(v65)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 148, 4))) = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 144, 4))) = int32(18767492)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 140, 4))) = v60 + int32(92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4))) = v76
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 208, 2))) = uint16(v63)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 300, 8))) = v92
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 309, 1))) = uint8(v63)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 292, 4))) = v60 + int32(310)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 196, 4))) = v63
								v124 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
								v126 = v124 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v126)>>(uint(int64(32))%64))) != 0 {
									v131 = int32(-1)
								} else {
									v131 = base.I32_wrap_i64(v126)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v131
								v133 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 308, 1))) = uint8(v133)
								v135 = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 392, 4))) = v135
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 296, 4))) = v133
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 412, 2))) = uint16(v133)
								v141, v141__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v60, int32(396), v141, v141__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 416, 4))) = v135
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 436, 2))) = uint16(v133)
								base.Simd_p_v128_store(m, v60, int32(420), v141, v141__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 4))) = int32(16758596)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16757684)
								v265 = v60
								return v265
							}
						}
					}
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 136, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1408, 4))) = int32(0)
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v29 = F_alloc_root(m, v27, int32(320))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v29 != 0 {
							v257 = F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex(m, v29, l0, l1, v26)
							mBase = m.M
							v258 = m.ExcPending
							if v258 != 0 {
								return int32(0)
							} else {
								if l2 != 0 {
									v265 = v29
									return v265
								} else {
									v259 = F__Z17negate_expressionP3THDP4Item(m, l0, v29)
									mBase = m.M
									v260 = m.ExcPending
									if v260 != 0 {
										return int32(0)
									} else {
										return v259
									}
								}
							}
						} else {
							if l2 != 0 {
								v265 = v29
								return v265
							} else {
								v259 = F__Z17negate_expressionP3THDP4Item(m, l0, v29)
								mBase = m.M
								v260 = m.ExcPending
								if v260 != 0 {
									return int32(0)
								} else {
									return v259
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z32innodb_base_col_setup_for_storedPK12dict_table_tPK5FieldP12dict_s_col_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int64
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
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
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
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
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int64
	_ = v162
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v277 int64
	_ = v277
	var v279 int64
	_ = v279
	var v282 int64
	_ = v282
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v365 int32
	_ = v365
	v4 = int32(0)
	v16 = m.G0
	v17 = int32(16)
	v18 = v16 - v17
	m.G0 = v18
	v20 = m.G0
	v22 = v20 - v17
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 336, 4))) = v24 + int32(240)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 256, 4)))
	v36 = int32(base.Ui32(v30+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v36 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
	base.MemoryFill(m, v37, int32(0), v36)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v43 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v43
	v50 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, v42, v22, v40, int32(1))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v54 = v52 + int32(240)
	v55 = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if base.Ui32(v58) <= base.Ui32(v59) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v82 = v78 & int32(1023)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v82
	if v82 != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v62 = v55
	v63 = v58
	goto L10
L8:
	;
	v78 = v55
	goto L9
L9:
	;
	goto L6
L10:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v73 = base.I32_popcnt(base.I32_wrap_i64(v65)) + v62 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v65)>>(uint(int64(32))%64))))
	v75 = v63 + int32(8)
	if base.Ui32(v75) <= base.Ui32(v59) {
		v62 = v73
		v63 = v75
		goto L10
	} else {
		goto L12
	}
L11:
	;
	v78 = v73
	goto L9
L12:
	;
	goto L11
L13:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(24))), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(36))), 0, 4)))
	v93 = v82 << (uint(int32(2)) % 32)
	v97 = (v93 + int32(4)) & int32(8184)
	v98 = v91 + v97
	if base.Ui32(v88) < base.Ui32(v98) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 336, 4))) = v25
	m.G0 = v22 + int32(16)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 588, 4)))
	if v129 == int32(0) {
		v365 = v4
		goto L23
	} else {
		goto L24
	}
L16:
	;
	v100 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v84, v93)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	v106 = v85
	v107 = v98
	v108 = v91
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(36))), 0, 4))) = v107
	v112 = v106 + v108
	if v93 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(36))), 0, 4)))
	v106 = v100
	v107 = v104 + v97
	v108 = v104
	goto L18
L20:
	;
	base.MemoryFill(m, v112, int32(0), v93)
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v112
	goto L15
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v365
	m.G0 = v18 + int32(16)
	return
L24:
	;
	v136 = v127
	v137 = v128
	v140 = v4
	v143 = v4
	goto L25
L25:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 116, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v140<<(uint(int32(2))%32))), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 124, 4)))
	if v152 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v365 = v346
	goto L23
L27:
	;
	v351 = v140 + int32(1)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 588, 4)))
	if base.Ui32(v351) < base.Ui32(v352) {
		v136 = v339
		v137 = v340
		v140 = v351
		v143 = v346
		goto L25
	} else {
		goto L65
	}
L28:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	if v153 != int32(1) {
		v339 = v136
		v340 = v137
		v346 = v143
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 240, 4)))
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(base.Ui32(v140)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v162)>>(uint(base.I64_extend_i32_u(v140))%64))&int64(1) == int64(0) {
		v339 = v136
		v340 = v137
		v346 = v143
		goto L27
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 2))))
	if v169&int32(4092) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+v143<<(uint(int32(2))%32))), 0, 4))) = v324 + v308*int32(20)
	v330 = v143 + int32(1)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v330 == v331 {
		v365 = v330
		goto L23
	} else {
		goto L64
	}
L34:
	;
	v308 = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v175 = int32(0)
	v180 = v175
	v181 = v175
	goto L37
L37:
	;
	v193 = v18 + int32(8)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v195 = v194 + v181
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 1, 1))))
	if v200&int32(32) != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v308 = v298
	goto L33
L39:
	;
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 24, 8)))
	v279 = int64(32)
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 4)))
	v291 = m.T0[v290].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v277), base.I32_wrap_i64(int64(base.Ui64(v277)>>(uint(v279)%64))), base.I32_wrap_i64(v282), base.I32_wrap_i64(int64(base.Ui64(v282)>>(uint(v279)%64))), int32(0))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L61
	}
L40:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v203 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v239 = base.I32_div_s(v195-v236, int32(20))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v240 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 8))) = int64(0)
	goto L39
L44:
	;
	goto L45
L45:
	;
	v208 = F_strlen(m, v203)
	mBase = m.M
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v209 != v195 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v217 = v203
	v218 = v208
	v219 = (v195 - v209) >> (uint(int32(5)) % 32)
	goto L49
L47:
	;
	v230 = v203
	v231 = v208
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4))) = v231
	goto L39
L49:
	;
	v222 = int32(1)
	v223 = v217 + v218 + v222
	v224 = F_strlen(m, v223)
	mBase = m.M
	v226 = v219 - v222
	if v226 != 0 {
		v217 = v223
		v218 = v224
		v219 = v226
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v230 = v223
	v231 = v224
	goto L48
L51:
	;
	goto L50
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 8))) = int64(0)
	goto L39
L53:
	;
	goto L54
L54:
	;
	v245 = F_strlen(m, v240)
	mBase = m.M
	if v195 != v236 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v250 = v240
	v251 = v245
	v252 = v239
	goto L58
L56:
	;
	v263 = v240
	v264 = v245
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4))) = v264
	goto L39
L58:
	;
	v255 = int32(1)
	v256 = v250 + v251 + v255
	v257 = F_strlen(m, v256)
	mBase = m.M
	v259 = v252 - v255
	if v259 != 0 {
		v250 = v256
		v251 = v257
		v252 = v259
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v263 = v256
	v264 = v257
	goto L57
L60:
	;
	goto L59
L61:
	;
	if v291 == int32(0) {
		v308 = v180
		goto L33
	} else {
		goto L62
	}
L62:
	;
	v298 = v180 + int32(1)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v298) < base.Ui32(int32(base.Ui32(v299)>>(uint(int32(10))%32))&int32(1023)) {
		v180 = v298
		v181 = v181 + int32(20)
		goto L37
	} else {
		goto L63
	}
L63:
	;
	goto L38
L64:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v339 = v333
	v340 = v334
	v346 = v330
	goto L27
L65:
	;
	goto L26
}
func F__Z33fil_space_set_recv_size_and_flagsjjj(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v103 int32
	_ = v103
	var v117 int32
	_ = v117
	v9 = m.G0
	goto L1
L1:
	;
	v11 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v16 = base.I32_rem_u_s(l0, v15)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v16<<(uint(int32(2))%32))), 0, 4)))
	if v20 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return
L3:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L34
	} else {
		goto L35
	}
L4:
	;
	v103 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L2
L5:
	;
	v26 = v20
	goto L6
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(32))), 0, 4)))
	if l0 != v33 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v41 = int32(0)
	v43 = F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m, int32(18739312), base.I64_extend_i32_u(l0)<<(uint(int64(32))%64), int64(-1), v41, v41)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L12
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
	if v35 != 0 {
		v26 = v35
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	goto L4
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	if v45 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if l1 != 0 {
		goto L30
	} else {
		goto L31
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4)))
	v51 = int32(0)
	goto L15
L15:
	;
	v58 = base.AtomicRmwCmpxchg32(m, v26, int32(92), v51, v51+int32(1))
	if v51 != v58 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	if v62 != int32(-1) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	if base.Ui32(v58) < base.Ui32(int32(1073741824)) {
		v51 = v58
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	goto L4
L21:
	;
	v67 = base.AtomicRmwSub32(m, v26, int32(92), int32(1))
	goto L13
L22:
	;
	goto L23
L23:
	;
	goto L24
L24:
	;
	v69 = F__ZL18fil_node_open_fileP10fil_node_tPKhb(m, v46, v43, int32(1))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v79 = base.AtomicRmwSub32(m, v26, int32(92), int32(1))
	if v69 == int32(0) {
		goto L4
	} else {
		goto L29
	}
L26:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L3
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	goto L13
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 4))) = l1
	goto L32
L31:
	;
	goto L32
L32:
	;
	if l2 == int32(16) {
		goto L4
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 192, 4))) = l2
	goto L4
L34:
	;
	return
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	if v15 == v16 {
		goto L1
	} else {
		goto L8
	}
L3:
	;
	goto L2
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	if v12 != 0 {
		v15 = v12
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v15 = v14
	goto L3
L7:
	;
	goto L6
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v19 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v22 = v18
	v23 = v19
	goto L10
L10:
	;
	v27 = int64(4294967888)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v27
	v34 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32) int32)(m, v23, v8, v15, int32(1))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L1
L12:
	;
	return
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v37 != 0 {
		v22 = v36
		v23 = v37
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
}
func F__Z34mysql_trans_commit_alter_copy_dataP3THD(m *base.Module, l0 int32) int32 {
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
	var v22 int32
	_ = v22
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
	v7 = int32(1)
	v9 = F__Z21ha_enable_transactionP3THDb(m, l0, v7)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v22 = v7
			return v22
		} else {
			v13 = F__Z17trans_commit_stmtP3THD(m, l0)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v15 = F__Z21trans_commit_implicitP3THD(m, l0)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v6
					v22 = v13 | v15
					return v22
				}
			}
		}
	}
}
func F__Z36dict_index_zip_pad_optimal_page_sizeP12dict_index_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739776, 0, 4)))
	if v4 == int32(0) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		return v8
	} else {
		v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(144), 4)))))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		v14 = v13 - v11
		v15 = int32(100)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739780, 0, 4)))
		v21 = base.I32_div_u_s((v15-v17)*v13, v15)
		if base.Ui32(v21) < base.Ui32(v14) {
			v23 = v14
		} else {
			v23 = v21
		}
		return v23
	}
}
func F__Z37logs_empty_and_mark_files_at_shutdownv(m *base.Module) int64 {
	var __spinGuard uint32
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int64
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v250 int64
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v277 int32
	_ = v277
	var v280 int64
	_ = v280
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v295 int64
	_ = v295
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int64
	_ = v322
	var v326 int64
	_ = v326
	var v330 int64
	_ = v330
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v370 int32
	_ = v370
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	goto L1
L1:
	;
	F__Z21sql_print_informationPKcz(m, int32(8859638), int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L122
	} else {
		goto L123
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744392, 0, 4)))
	if v14 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744392, 0, 4))) = int32(0)
	goto L8
L6:
	;
	goto L7
L7:
	;
	F__Z19dict_stats_shutdownv(m)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L3
	} else {
		goto L12
	}
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	m.T0[v19].(func(*base.Module, int32))(m, v14)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	goto L3
L11:
	;
	goto L9
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4))) = int32(2)
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18740940, 0, 1))))
	if v28 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v39 = int32(27742912)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742912, 0, 4))) = int32(0)
	if v40 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v32 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v34) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	F__Z14buf_dump_startv(m)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	goto L21
L19:
	;
	goto L20
L20:
	;
	v49 = int32(0)
	goto L25
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	m.T0[v45].(func(*base.Module, int32))(m, v40)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	goto L3
L24:
	;
	goto L22
L25:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v54 != int32(1) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8))) = int64(100000000)
	v318 = m.G0
	v320 = v318 - int32(16)
	m.G0 = v320
	v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(24))), 0, 8)))
	if v322 <= int64(0) {
		goto L113
	} else {
		goto L114
	}
L28:
	;
	v308 = int32(0)
	goto L27
L29:
	;
	v134 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v134 != 0 {
		goto L52
	} else {
		goto L53
	}
L30:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v58 != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v60) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v63 = int32(0)
	v67 = m.G0
	v69 = v67 - int32(16)
	m.G0 = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = v63
	v76 = F___pthread_mutex_lock(m, int32(18637888))
	mBase = m.M
	v77 = int32(18637952)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637952, 0, 4)))
	if v78 != v77 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v113 == int32(0) {
		goto L29
	} else {
		goto L48
	}
L34:
	;
	v83 = v78
	goto L37
L35:
	;
	goto L36
L36:
	;
	v110 = F___pthread_mutex_unlock(m, int32(18637888))
	mBase = m.M
	goto L46
L37:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v86 = v69 + int32(12)
	v88 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v83, int32(112), 4)))))
	switch v88 - int32(2) {
	case 0:
		goto L42
	case 1, 2:
		goto L41
	case 3:
		v96 = v86
		goto L40
	default:
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v102 != int32(18637952) {
		v83 = v102
		goto L37
	} else {
		goto L44
	}
L40:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v97 + int32(1)
	goto L39
L41:
	;
	v96 = v69 + int32(8)
	goto L40
L42:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 72, 8)))
	if v91 != int64(0) {
		v96 = v86
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	goto L38
L46:
	;
	goto L47
L47:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	m.G0 = v69 + int32(16)
	goto L33
L48:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742792, 0, 4)))
	if v120 == int32(0) {
		v308 = v49
		goto L27
	} else {
		goto L49
	}
L49:
	;
	if base.Ui32(v49) < base.Ui32(int32(601)) {
		v308 = v49
		goto L27
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v113
	F__Z21sql_print_informationPKcz(m, int32(8591830), v7+int32(16))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L3
	} else {
		goto L51
	}
L51:
	;
	goto L28
L52:
	;
	v138 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v138 != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739840, 0, 4)))
	if v164 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L55:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742792, 0, 4)))
	if v153 == int32(0) {
		v308 = v49
		goto L27
	} else {
		goto L64
	}
L56:
	;
	v140 = F___pthread_mutex_lock(m, int32(27586872))
	mBase = m.M
	v142 = int32(0)
	v143 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v143 == v142 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	goto L55
L59:
	;
	v151 = F___pthread_mutex_unlock(m, int32(27586872))
	mBase = m.M
	goto L58
L60:
	;
	goto L61
L61:
	;
	v147 = F_pthread_cond_broadcast(m, int32(27586900))
	mBase = m.M
	goto L59
L64:
	;
	if base.Ui32(v49) <= base.Ui32(int32(600)) {
		v308 = v49
		goto L27
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8694102)
	F__Z21sql_print_informationPKcz(m, int32(8449507), v7)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L3
	} else {
		goto L66
	}
L66:
	;
	goto L28
L67:
	;
	v250 = F__Z11log_get_lsnv(m)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L3
	} else {
		goto L96
	}
L68:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v168 == int32(2) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	F__ZN5tpool13waitable_task4waitEv(m, int32(27617288))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L3
	} else {
		goto L74
	}
L70:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v172 != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v174&int32(1) == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	F__Z19log_make_checkpointv(m)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L3
	} else {
		goto L73
	}
L73:
	;
	goto L69
L74:
	;
	F__ZN5tpool13waitable_task4waitEv(m, int32(27567640))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L3
	} else {
		goto L75
	}
L75:
	;
	v188 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4))) = int32(3)
	goto L76
L76:
	;
	v198 = base.AtomicLoad32_8u(m, int32(27616740), int32(0))
	if v198 == int32(1) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v232 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v234 != int32(2) {
		goto L67
	} else {
		goto L92
	}
L78:
	;
	v201 = int32(18740424)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740424, 0, 4)))
	if v203 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	v230 = F___pthread_cond_timedwait(m, int32(18740520), int32(18740352), int32(0))
	mBase = m.M
	goto L91
L82:
	;
	v207 = F___private_cond_signal(m, v201, int32(1))
	mBase = m.M
	goto L81
L83:
	;
	goto L84
L84:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740424, 12, 4)))
	if v208 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v210 = int32(18740432)
	goto L88
L86:
	;
	goto L87
L87:
	;
	goto L81
L88:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740432, 0, 4)))
	v217 = base.AtomicRmwCmpxchg32(m, v210, int32(0), v213, v213+int32(1))
	if v213 != v217 {
		goto L88
	} else {
		goto L90
	}
L89:
	;
	F___wasilibc_futex_wake_wasix(m, v210, int32(1))
	mBase = m.M
	goto L87
L90:
	;
	goto L89
L91:
	;
	goto L76
L92:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v238 != 0 {
		goto L67
	} else {
		goto L93
	}
L93:
	;
	F__Z21sql_print_informationPKcz(m, int32(8912305), int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L3
	} else {
		goto L94
	}
L94:
	;
	F__Z24log_buffer_flush_to_diskb(m, int32(1))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L3
	} else {
		goto L95
	}
L95:
	;
	goto L67
L96:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v253 == int32(2) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L98:
	;
	m.G0 = v7 + int32(32)
	return v250
L99:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v257&int32(1) == int32(0) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4))) = int32(3)
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(0))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L3
	} else {
		goto L101
	}
L101:
	;
	F__Z34os_aio_wait_until_no_pending_readsb(m, int32(0))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L3
	} else {
		goto L102
	}
L102:
	;
	v272 = int32(0)
	v273 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
	if v277 < v272 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	if base.Ui64(v295) <= base.Ui64(v250) {
		goto L98
	} else {
		goto L110
	}
L104:
	;
	v280 = int64(8)
	goto L106
L105:
	;
	v280 = int64(0)
	goto L106
L106:
	;
	if v250 == v273+v280+int64(16) {
		goto L103
	} else {
		goto L107
	}
L107:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v286 == int32(6) {
		goto L103
	} else {
		goto L108
	}
L108:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8749161), int32(8704523), int32(1508))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L3
	} else {
		goto L109
	}
L109:
	;
	goto L97
L110:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8545336), int32(8704523), int32(1509))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L3
	} else {
		goto L111
	}
L111:
	;
	goto L97
L112:
	;
	v49 = v308 + int32(1)
	goto L25
L113:
	;
	m.G0 = v320 + int32(16)
	goto L112
L114:
	;
	v326 = base.I64_div_u_s(v322, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v326
	v330 = v326*int64(3294967296) + v322
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 8, 4))) = uint32(v330)
	v332 = m.G1
	goto L115
L115:
	;
	v338 = F_clock_nanosleep(m, v320)
	mBase = m.M
	if v338 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L113
L117:
	;
	v339 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4))) = v338
	v343 = int32(-1)
	goto L119
L118:
	;
	v343 = int32(0)
	goto L119
L119:
	;
	if v343 != int32(-1) {
		goto L113
	} else {
		goto L120
	}
L120:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	if v346 == int32(27) {
		goto L115
	} else {
		goto L121
	}
L121:
	;
	goto L116
L122:
	;
	return int64(0)
L123:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int64
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int64
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v15 == v4 {
		v174 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	m.G0 = v12 + int32(48)
	if v177 != 0 {
		goto L45
	} else {
		goto L46
	}
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v24 = v14 + int32(4)
	v25 = v15
	v27 = v4
	goto L6
L4:
	;
	goto L5
L5:
	;
	v110 = v14 + int32(4)
	v111 = v15
	v113 = v4
	goto L30
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 100, 2))))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(base.Ui32(v31)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v37)>>(uint(base.I64_extend_i32_u(v31))%64)))&int32(1) != 0 {
		v100 = v27
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v174 = v100
	goto L1
L8:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v104 != 0 {
		v24 = v24 + int32(4)
		v25 = v104
		v27 = v100
		goto L6
	} else {
		goto L29
	}
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 124, 4)))
	if v43 != 0 {
		v100 = v27
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4)))
	if v44&int32(402657280) != int32(4096) {
		v100 = v27
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 244, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if v51 == int32(247) {
		v100 = v27
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	if v59 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	if v85 != int32(1) {
		v100 = v27
		goto L8
	} else {
		goto L24
	}
L16:
	;
	v60 = v59
	goto L18
L17:
	;
	v60 = l2
	goto L18
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 244, 4)))
	if v61 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1692, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 380, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v63
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1423), v62, v12+int32(32))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L12
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1456, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v74
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1364), v73, v12+int32(16))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L12
	} else {
		goto L23
	}
L22:
	;
	goto L15
L23:
	;
	goto L15
L24:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 28, 1))))
	if v89 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	if v92&int64(4194304) == int64(0) {
		v100 = v27
		goto L8
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v100 = int32(1)
	goto L8
L28:
	;
	goto L27
L29:
	;
	goto L7
L30:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 100, 2))))
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+int32(base.Ui32(v117)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v123)>>(uint(base.I64_extend_i32_u(v117))%64)))&int32(1) != 0 {
		v164 = v113
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v174 = v164
	goto L1
L32:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	if v167 != 0 {
		v110 = v110 + int32(4)
		v111 = v167
		v113 = v164
		goto L30
	} else {
		goto L44
	}
L33:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 124, 4)))
	if v129 != 0 {
		v164 = v113
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 96, 4)))
	if v130&int32(402657280) != int32(4096) {
		v164 = v113
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 244, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v111)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L12
	} else {
		goto L36
	}
L36:
	;
	if v137 == int32(247) {
		v164 = v113
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 1456, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v144
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1364), v143, v12)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L12
	} else {
		goto L38
	}
L38:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	if v150 != int32(1) {
		v164 = v113
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 1))))
	if v154 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	if v157&int64(4194304) == int64(0) {
		v164 = v113
		goto L32
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v164 = int32(1)
	goto L32
L43:
	;
	goto L42
L44:
	;
	goto L31
L45:
	;
	v182 = v174
	goto L47
L46:
	;
	v182 = int32(0)
	goto L47
L47:
	;
	return v182
}
func F__Z39get_partition_id_cols_list_for_endpointP14partition_infobbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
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
	var v121 int32
	_ = v121
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v257 int32
	_ = v257
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v305 int32
	_ = v305
	var v312 int32
	_ = v312
	v5 = int32(0)
	v20 = l1 ^ l2
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	if l3 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v312
L2:
	;
	if l1 != 0 {
		goto L87
	} else {
		goto L88
	}
L3:
	;
	v25 = l3 << (uint(int32(2)) % 32)
	v32 = v21
	v39 = v5
	goto L6
L4:
	;
	goto L5
L5:
	;
	if v20 != 0 {
		goto L43
	} else {
		goto L44
	}
L6:
	;
	v49 = int32(base.Ui32(v32+v39) >> (uint(int32(1)) % 32))
	v53 = v23 + v49*v22*int32(20)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 88, 4)))
	v62 = v53
	v66 = v55
	v70 = v25
	goto L11
L7:
	;
	v312 = v132
	goto L1
L8:
	;
	if base.Ui32(v136) < base.Ui32(v132) {
		v32 = v132
		v39 = v136
		goto L6
	} else {
		goto L41
	}
L9:
	;
	v132 = v32
	v136 = v49 + int32(1)
	goto L8
L10:
	;
	if int32(0) < v99 {
		goto L9
	} else {
		goto L40
	}
L11:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(16))), 0, 1))))
	if v77 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 88, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v25)), 0, 4)))
	if v113 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L13:
	;
	v132 = v49
	v136 = v39
	goto L8
L14:
	;
	goto L15
L15:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(17))), 0, 1))))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	if v82 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v106 = int32(4)
	v109 = v70 - v106
	if v109 != 0 {
		v62 = v62 + int32(20)
		v66 = v66 + v106
		v70 = v109
		goto L11
	} else {
		goto L29
	}
L17:
	;
	if v88&int32(255) != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 102, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	v88 = v83 & v84
	goto L17
L19:
	;
	goto L20
L20:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 506, 1))))
	v88 = v87
	goto L17
L21:
	;
	if v80&int32(1) != 0 {
		goto L16
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v80&int32(1) != 0 {
		goto L9
	} else {
		goto L25
	}
L24:
	;
	v132 = v49
	v136 = v39
	goto L8
L25:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 268, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32, int32) int32)(m, v81, v95, v96)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	return int32(0)
L27:
	;
	if v99 != 0 {
		goto L10
	} else {
		goto L28
	}
L28:
	;
	goto L16
L29:
	;
	goto L12
L30:
	;
	if l2 != 0 {
		v290 = v49
		goto L2
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if v20 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if l1 != 0 {
		goto L9
	} else {
		goto L34
	}
L34:
	;
	v132 = v49
	v136 = v39
	goto L8
L35:
	;
	v132 = v49
	v136 = v39
	goto L8
L36:
	;
	goto L37
L37:
	;
	if l1 != 0 {
		goto L9
	} else {
		goto L38
	}
L38:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+l3*int32(20))), 16, 1))))
	if v121 == int32(0) {
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v132 = v49
	v136 = v39
	goto L8
L40:
	;
	v132 = v49
	v136 = v39
	goto L8
L41:
	;
	goto L7
L42:
	;
	if l2 == int32(0) {
		v312 = v21
		goto L1
	} else {
		goto L82
	}
L43:
	;
	if l1 != 0 {
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	if l2 != 0 {
		goto L61
	} else {
		goto L62
	}
L46:
	;
	v145 = v21
	v147 = v5
	goto L47
L47:
	;
	v162 = int32(base.Ui32(v145+v147) >> (uint(int32(1)) % 32))
	v166 = v23 + v162*v22*int32(20)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 88, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v169 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v312 = v175
	goto L1
L49:
	;
	if base.Ui32(v176) < base.Ui32(v175) {
		v145 = v175
		v147 = v176
		goto L47
	} else {
		goto L60
	}
L50:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 16, 1))))
	if v170 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	if l2 != 0 {
		v290 = v162
		goto L2
	} else {
		goto L59
	}
L53:
	;
	v171 = v162
	goto L55
L54:
	;
	v171 = v145
	goto L55
L55:
	;
	if v170 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v174 = v147
	goto L58
L57:
	;
	v174 = v162 + int32(1)
	goto L58
L58:
	;
	v175 = v171
	v176 = v174
	goto L49
L59:
	;
	v175 = v162
	v176 = v147
	goto L49
L60:
	;
	goto L48
L61:
	;
	v183 = v21
	goto L64
L62:
	;
	goto L63
L63:
	;
	if l1 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L64:
	;
	v199 = int32(base.Ui32(v183) >> (uint(int32(1)) % 32))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v199*v22*int32(20))), 8, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 88, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	if v206 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	return int32(0)
L66:
	;
	v290 = v199
	goto L2
L67:
	;
	goto L68
L68:
	;
	if v199 != 0 {
		v183 = v199
		goto L64
	} else {
		goto L69
	}
L69:
	;
	goto L65
L70:
	;
	return int32(0)
L71:
	;
	goto L72
L72:
	;
	v219 = v21
	v221 = v5
	goto L73
L73:
	;
	v236 = int32(base.Ui32(v219+v221) >> (uint(int32(1)) % 32))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v236*v22*int32(20))), 8, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 88, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	if v243 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v312 = v244
	goto L1
L75:
	;
	v244 = v236
	goto L77
L76:
	;
	v244 = v219
	goto L77
L77:
	;
	if v243 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v247 = v221
	goto L80
L79:
	;
	v247 = v236 + int32(1)
	goto L80
L80:
	;
	if base.Ui32(v247) < base.Ui32(v244) {
		v219 = v244
		v221 = v247
		goto L73
	} else {
		goto L81
	}
L81:
	;
	goto L74
L82:
	;
	v257 = v5
	goto L83
L83:
	;
	v272 = int32(base.Ui32(v21+v257) >> (uint(int32(1)) % 32))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v272*v22*int32(20))), 8, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 88, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	if v279 == int32(0) {
		v290 = v272
		goto L2
	} else {
		goto L85
	}
L84:
	;
	v312 = v21
	goto L1
L85:
	;
	v283 = v272 + int32(1)
	if base.Ui32(v283) < base.Ui32(v21) {
		v257 = v283
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	return v290
L88:
	;
	goto L89
L89:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v312 = v290 + base.B2i32(base.Ui32(v290) < base.Ui32(v305))
	goto L1
}

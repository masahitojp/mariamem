package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int64
	_ = v144
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v159 int64
	_ = v159
	var v161 int64
	_ = v161
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v274 int64
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v296 int64
	_ = v296
	var v302 int32
	_ = v302
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int64
	_ = v358
	var v361 int64
	_ = v361
	var v362 int64
	_ = v362
	var v364 int64
	_ = v364
	var v366 int64
	_ = v366
	var v369 int64
	_ = v369
	var v371 int64
	_ = v371
	var v373 int64
	_ = v373
	var v375 int64
	_ = v375
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v528 int32
	_ = v528
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v556 int32
	_ = v556
	v6 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(624)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 620, 4))) = v6
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 2))) = uint16(v6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v6
	v31 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 2))) = uint16(v31)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
	if v34 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 620, 4)))
	if v513 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(37)
	goto L1
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 192, 4)))
	if v37&int32(16) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	goto L7
L5:
	;
	goto L6
L6:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
	v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4))))
	v57 = v55 << (uint(int64(32)) % 64)
	v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))))
	v59 = v57 | v58
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v62 != 0 {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	F__Z15btr_read_failed7dberr_tRK12dict_index_t(m, v474, v22)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L25
	} else {
		goto L89
	}
L11:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 36, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 168, 4)))
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 42, 1))))
	if v136&int32(1) == base.B2i32(int32(0) <= v140) {
		goto L2
	} else {
		goto L35
	}
L12:
	;
	if v97 != 0 {
		v134 = v97
		goto L11
	} else {
		goto L24
	}
L13:
	;
	goto L12
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v64 = v63
	v68 = v62
	goto L17
L15:
	;
	goto L16
L16:
	;
	v97 = int32(0)
	goto L13
L17:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(4))), 0, 4)))
	v73 = v71 & int32(-17)
	if base.B2i32(v73 != int32(2))&base.B2i32(l2 != v73) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 8)))
	if v81 == v59 {
		v97 = v80
		goto L13
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v87 = v68 - int32(1)
	if v87 != 0 {
		v64 = v64 + int32(8)
		v68 = v87
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	goto L18
L24:
	;
	v102 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v59, l2, v52, int32(10), l4, v20+int32(12))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return int32(0)
L26:
	;
	if v102 == int32(0) {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v102, v22)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v111 = base.AtomicLoad32_16u(m, v102, int32(178))
	if v111&int32(16) != 0 {
		v134 = v102
		goto L11
	} else {
		goto L29
	}
L29:
	;
	v116 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
	if v116 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v118 = base.AtomicLoad32_16u(m, v102, int32(30))
	if v118 == int32(0) {
		v134 = v102
		goto L11
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v131 = base.AtomicRmwOr32_16u(m, v102, int32(178), int32(16))
	v134 = v102
	goto L11
L33:
	;
	v123 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	if base.Ui32((v123-v118)&int32(65535)) <= base.Ui32(v116) {
		v134 = v102
		goto L11
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(66))), 0, 8)))
	v148 = int64(56)
	v150 = int64(65280)
	v152 = int64(40)
	v155 = int64(16711680)
	v157 = int64(24)
	v159 = int64(4278190080)
	v161 = int64(8)
	if v144 != v147<<(uint(v148)%64)|v147&v150<<(uint(v152)%64)|(v147&v155<<(uint(v157)%64)|v147&v159<<(uint(v161)%64))|(int64(base.Ui64(v147)>>(uint(v161)%64))&v159|int64(base.Ui64(v147)>>(uint(v157)%64))&v155|(int64(base.Ui64(v147)>>(uint(v152)%64))&v150|int64(base.Ui64(v147)>>(uint(v148)%64)))) {
		goto L2
	} else {
		goto L36
	}
L36:
	;
	v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 2))))
	if v184 == int32(48709) {
		goto L2
	} else {
		goto L37
	}
L37:
	;
	v187 = int32(8)
	v193 = (v184<<(uint(v187)%32) | int32(base.Ui32(v184)>>(uint(v187)%32))) & int32(65535)
	if base.B2i32(v193 != int32(17855))&base.B2i32(v193 != int32(18)) != 0 {
		goto L2
	} else {
		goto L38
	}
L38:
	;
	v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
	if v199 == int32(0) {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v134
	v203 = int32(8)
	v209 = (v199<<(uint(v203)%32) | int32(base.Ui32(v199)>>(uint(v203)%32))) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = v209 + int32(1)
	v215 = l3 + int32(24)
	v217 = l3 + int32(28)
	v218 = F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m, l1, int32(4), v215, v217, l3)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L25
	} else {
		goto L40
	}
L40:
	;
	if v218 != 0 {
		goto L2
	} else {
		goto L41
	}
L41:
	;
	if l0 == v209 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v228 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v221, v22, v20+int32(16), int32(0), int32(-1), v20+int32(620))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L25
	} else {
		goto L43
	}
L43:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 2, 2))))
	v234 = v232 - int32(1)
	if v234 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v234<<(uint(int32(1))%32))), 4, 2))))
	v241 = v238 & int32(16383)
	goto L46
L45:
	;
	v241 = int32(0)
	goto L46
L46:
	;
	v248 = v241 + v230
	v251 = v209
	v255 = v228
	goto L47
L47:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
	v268 = int32(8)
	v274 = v57 | base.I64_extend_i32_u(int32(base.Ui32((v260^base.I32_rotr(v260, int32(16)))&int32(-16711936))>>(uint(v268)%32))^base.I32_rotr(v260, v268))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v277 != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 36, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 168, 4)))
	v354 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 42, 1))))
	if v350&int32(1) == base.B2i32(int32(0) <= v354) {
		goto L2
	} else {
		goto L72
	}
L50:
	;
	if v312 != 0 {
		v346 = v312
		goto L49
	} else {
		goto L62
	}
L51:
	;
	goto L50
L52:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v279 = v278
	v283 = v277
	goto L55
L53:
	;
	goto L54
L54:
	;
	v312 = int32(0)
	goto L51
L55:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(4))), 0, 4)))
	v288 = v286 & int32(-17)
	if base.B2i32(v288 != int32(2))&base.B2i32(l2 != v288) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 8)))
	if v296 == v274 {
		v312 = v295
		goto L51
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v302 = v283 - int32(1)
	if v302 != 0 {
		v279 = v279 + int32(8)
		v283 = v302
		goto L55
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	goto L56
L62:
	;
	v318 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v274, l2, int32(0), int32(10), l4, v20+int32(12))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L25
	} else {
		goto L63
	}
L63:
	;
	if v318 == int32(0) {
		goto L10
	} else {
		goto L64
	}
L64:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v318, v22)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L25
	} else {
		goto L65
	}
L65:
	;
	v325 = base.AtomicLoad32_16u(m, v318, int32(178))
	if v325&int32(16) != 0 {
		v346 = v318
		goto L49
	} else {
		goto L66
	}
L66:
	;
	v330 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
	if v330 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v332 = base.AtomicLoad32_16u(m, v318, int32(30))
	if v332 == int32(0) {
		v346 = v318
		goto L49
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v345 = base.AtomicRmwOr32_16u(m, v318, int32(178), int32(16))
	v346 = v318
	goto L49
L70:
	;
	v337 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	if base.Ui32((v337-v332)&int32(65535)) <= base.Ui32(v330) {
		v346 = v318
		goto L49
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(66))), 0, 8)))
	v362 = int64(56)
	v364 = int64(65280)
	v366 = int64(40)
	v369 = int64(16711680)
	v371 = int64(24)
	v373 = int64(4278190080)
	v375 = int64(8)
	if v358 != v361<<(uint(v362)%64)|v361&v364<<(uint(v366)%64)|(v361&v369<<(uint(v371)%64)|v361&v373<<(uint(v375)%64))|(int64(base.Ui64(v361)>>(uint(v375)%64))&v373|int64(base.Ui64(v361)>>(uint(v371)%64))&v369|(int64(base.Ui64(v361)>>(uint(v366)%64))&v364|int64(base.Ui64(v361)>>(uint(v362)%64)))) {
		goto L2
	} else {
		goto L73
	}
L73:
	;
	v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 24, 2))))
	if v398 == int32(48709) {
		goto L2
	} else {
		goto L74
	}
L74:
	;
	v401 = int32(8)
	v407 = (v398<<(uint(v401)%32) | int32(base.Ui32(v398)>>(uint(v401)%32))) & int32(65535)
	if base.B2i32(v407 != int32(17855))&base.B2i32(v407 != int32(18)) != 0 {
		goto L2
	} else {
		goto L75
	}
L75:
	;
	v413 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 64, 2))))
	v414 = int32(8)
	v420 = (v413<<(uint(v414)%32) | int32(base.Ui32(v413)>>(uint(v414)%32))) & int32(65535)
	if v251 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v346
	v434 = F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m, l1, int32(4), v215, v217, l3)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L25
	} else {
		goto L82
	}
L77:
	;
	if v413 == int32(0) {
		goto L2
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v429 = v251 - int32(1)
	if v429 != v420 {
		goto L2
	} else {
		goto L81
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = v420 + int32(1)
	v431 = v420
	goto L76
L81:
	;
	v431 = v429
	goto L76
L82:
	;
	if v434 != 0 {
		goto L2
	} else {
		goto L83
	}
L83:
	;
	if l0 == v431 {
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v437 = int32(0)
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v443 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v438, v22, v255, v437, int32(-1), v20+int32(620))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L25
	} else {
		goto L85
	}
L85:
	;
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 2, 2))))
	v447 = v445 - int32(1)
	if v447 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v447<<(uint(int32(1))%32))), 4, 2))))
	v454 = v451 & int32(16383)
	goto L88
L87:
	;
	v454 = v437
	goto L88
L88:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v248 = v454 + v455
	v251 = v431
	v255 = v443
	goto L47
L89:
	;
	goto L1
L90:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	m.G0 = v20 + int32(624)
	return v556
L91:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 8, 4)))
	if v516 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v528 = v516
	goto L93
L93:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v513, v528)
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L25
	} else {
		goto L95
	}
L94:
	;
	goto L90
L95:
	;
	if v536 != 0 {
		v528 = v536
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
}
func F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v41 int64
	_ = v41
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(128)
	m.G0 = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 8))) = int64(0)
	v18 = v9 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v22 = v9 + int32(8)
	base.MemoryCopy(m, v22, v20+int32(4), int32(80))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
	if v28 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v62 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = int32(16771120)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v64 < int32(7) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v35 = v32
	goto L4
L3:
	;
	v35 = v18
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4))) = v35
	base.Simd_p_fx575(m, v20, v22)
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 109, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 105, 8))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v20 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 8))) = int64(162)
	v50 = int32(0)
	base.MemoryFill(m, v20+int32(16), v50, int32(76))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 108, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 100, 4))) = v50
	v58 = v20 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = v58
	goto L1
L5:
	;
	v75 = int32(133122)
	goto L7
L6:
	;
	v75 = int32(131074)
	goto L7
L7:
	;
	v78 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l0, v67+int32(3528), l1, v62, v75, v9+int32(124))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v78 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v85 = l1
	goto L13
L11:
	;
	goto L12
L12:
	;
	F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list(m, v20, v9+int32(8))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L8
	} else {
		goto L20
	}
L13:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 148, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1208, 1))) = uint8(v92)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v96 = v94 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 340, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 336, 4))) = v96
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	if v99 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 120, 4)))
	m.T0[v102].(func(*base.Module, int32, int32))(m, v99, int32(0))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L8
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v105 != 0 {
		v85 = v105
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L14
L20:
	;
	m.G0 = v9 + int32(128)
	return v78
}
func F__Z27row_mysql_read_true_varcharPmPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	switch l2 - int32(1) {
	case 0:
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v15 = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
		return l1 + l2
	case 1:
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		v15 = v6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
		return l1 + l2
	default:
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820553), int32(8704083), int32(154))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z27uses_only_table_name_fieldsP4ItemP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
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
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int64
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int64
	_ = v120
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
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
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
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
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
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	v3 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v217
L2:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 116, 4)))
	v203 = m.T0[v202].(func(*base.Module, int32) int32)(m, v191)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L3
	} else {
		goto L57
	}
L3:
	;
	return int32(0)
L4:
	;
	if v13 != int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v19 = l0
	goto L8
L6:
	;
	v155 = l0
	goto L7
L7:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 96, 4)))
	if v165 == int32(0) {
		v191 = v155
		goto L2
	} else {
		goto L50
	}
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 112, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L10
	}
L9:
	;
	v155 = v148
	goto L7
L10:
	;
	if v31 == int32(17) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 684, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 112, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L3
	} else {
		goto L23
	}
L14:
	;
	if v37 == int32(0) {
		v191 = v19
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v43 = v3
	goto L16
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 688, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v19, v43)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L18
	}
L17:
	;
	v191 = v19
	goto L2
L18:
	;
	v55 = F__Z27uses_only_table_name_fieldsP4ItemP10TABLE_LIST(m, v53, l1)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L3
	} else {
		goto L19
	}
L19:
	;
	if v55 == int32(0) {
		v217 = v3
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v60 = v43 + int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 684, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	if base.Ui32(v60) < base.Ui32(v63) {
		v43 = v60
		goto L16
	} else {
		goto L22
	}
L22:
	;
	goto L17
L23:
	;
	if v68 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	v74 = int32(8953159)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4)))
	if int32(0) <= v76 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 112, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L3
	} else {
		goto L41
	}
L27:
	;
	v81 = v73 + v76*int32(40)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
	v85 = v83
	v86 = v82
	goto L29
L28:
	;
	v85 = v3
	v86 = v74
	goto L29
L29:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4)))
	if int32(0) <= v87 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v92 = v73 + v87*int32(40)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
	v96 = v94
	v97 = v93
	goto L32
L31:
	;
	v96 = v3
	v97 = v74
	goto L32
L32:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4)))
	if v98 != v100 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	return int32(0)
L34:
	;
	goto L35
L35:
	;
	v104 = int32(0)
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 128, 8)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v86, v85, base.I32_wrap_i64(v106), base.I32_wrap_i64(int64(base.Ui64(v106)>>(uint(int64(32))%64))), v104)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L3
	} else {
		goto L36
	}
L36:
	;
	if v115 == int32(0) {
		v191 = v19
		goto L2
	} else {
		goto L37
	}
L37:
	;
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 128, 8)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v129 = m.T0[v128].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v97, v96, base.I32_wrap_i64(v120), base.I32_wrap_i64(int64(base.Ui64(v120)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L3
	} else {
		goto L38
	}
L38:
	;
	if v129 != 0 {
		v217 = v104
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v191 = v19
	goto L2
L40:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 112, 4)))
	v151 = m.T0[v150].(func(*base.Module, int32) int32)(m, v148)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L3
	} else {
		goto L48
	}
L41:
	;
	if v133 == int32(22) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
	v148 = v137
	goto L40
L43:
	;
	goto L44
L44:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 112, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L3
	} else {
		goto L45
	}
L45:
	;
	if v140 != int32(12) {
		v191 = v19
		goto L2
	} else {
		goto L46
	}
L46:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 396, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	v148 = v146
	goto L40
L48:
	;
	if v151 != int32(1) {
		v19 = v148
		goto L8
	} else {
		goto L49
	}
L49:
	;
	goto L9
L50:
	;
	v170 = v3
	v172 = v3
	goto L51
L51:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 84, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v170)), 0, 4)))
	v181 = F__Z27uses_only_table_name_fieldsP4ItemP10TABLE_LIST(m, v180, l1)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L3
	} else {
		goto L53
	}
L52:
	;
	v191 = v155
	goto L2
L53:
	;
	if v181 == int32(0) {
		v217 = v3
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v188 = v172 + int32(1)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 96, 4)))
	if base.Ui32(v188) < base.Ui32(v189) {
		v170 = v170 + int32(4)
		v172 = v188
		goto L51
	} else {
		goto L55
	}
L55:
	;
	goto L52
L56:
	;
	v217 = int32(1)
	goto L1
L57:
	;
	if v203 != int32(16) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 284, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32) int32)(m, v191)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L3
	} else {
		goto L59
	}
L59:
	;
	if v209 != 0 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	return int32(0)
}

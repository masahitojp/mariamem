package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z21dict_index_copy_typesP8dtuple_tPK12dict_index_tm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v75 int32
	_ = v75
	if l2 != 0 {
		v15 = l2
		v19 = int32(0)
		v20 = int32(16)
		for {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v25 = v24 + v20
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v19)), 0, 4)))
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v33 = v29 | v30&int32(-256)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v33
			v36 = v25 - int32(4)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v37
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 5, 2))))
			v44 = v33&int32(-16776961) | v41<<(uint(int32(8))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v44
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
			v51 = v44&int32(-117440513) | v48&int32(117440512)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v51
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v51&int32(-939524097) | v55&int32(939524096)
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
			if v60&int32(16) == int32(0) {
			} else {
				if v29 != int32(14) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v37 | int32(2048)
				}
			}
			v75 = v15 - int32(1)
			if v75 != 0 {
				v15 = v75
				v19 = v19 + int32(12)
				v20 = v20 + int32(20)
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__Z21dict_load_tablespacesPKNSt3__23setIjNS_4lessIjEENS_9allocatorIjEEEEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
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
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int64
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v403 int64
	_ = v403
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v438 int32
	_ = v438
	var v452 int32
	_ = v452
	var v453 int64
	_ = v453
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v498 int32
	_ = v498
	v3 = int32(0)
	v9, v9__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(896)
	m.G0 = v16
	v18 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 824, 8))) = v18
	base.Simd_p_v128_store(m, v16, int32(808), v9, v9__h)
	base.Simd_p_v128_store(m, v16, int32(792), v9, v9__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 840, 8))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 832, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 848, 4))) = v3
	base.Simd_p_v128_store(m, v16, int32(856), v9, v9__h)
	base.Simd_p_v128_store(m, v16, int32(872), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 888, 4))) = v3
	goto L1
L1:
	;
	goto L4
L2:
	;
	F__Z30fil_set_max_space_id_if_biggerj(m, v429)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L109
	} else {
		goto L111
	}
L3:
	;
	v452 = int32(m.ExcTag)
	v453 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN5mtr_tD2Ev(m, v38)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L109
	} else {
		goto L110
	}
L4:
	;
	v38 = v16 + int32(72)
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 160, 4))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v16 + int32(104)
	v54 = v16 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4))) = v54
	v57 = v16 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 164, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4))) = v54
	goto L7
L5:
	;
	v61 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 160, 4))) = v61
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 2))) = uint16(v61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v61
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 712, 4))) = v61
	v78 = v16 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4))) = v78
	v81 = v16 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 164, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4))) = v78
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))))
	v87 = v85 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))) = uint8(v87)
	goto L8
L7:
	;
	goto L5
L8:
	;
	goto L9
L9:
	;
	v91 = int32(0)
	v95 = base.AtomicRmwCmpxchg32(m, int32(18739648), v91, v91, int32(2147483647))
	goto L13
L10:
	;
	if v95 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	goto L10
L13:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L3
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if l0 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L18
L20:
	;
	F__ZN5mtr_t6commitEv(m, v38)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L3
	} else {
		goto L108
	}
L21:
	;
	v192 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 884, 4))) = v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 832, 4))) = v192
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 872, 8))) = int64(4294967299)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 836, 8))) = int64(1)
	v202 = int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739696, 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 92, 4)))
	v207 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, v16+int32(792), v202, v205, v202, v38)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L3
	} else {
		goto L46
	}
L22:
	;
	if l1 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749904, 0, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, int32(1))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	if v105 != int32(-1) {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v109 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 884, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 832, 4))) = v109
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 872, 8))) = int64(4294967299)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 836, 8))) = int64(1)
	v119 = int32(1)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739696, 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 92, 4)))
	v124 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, v16+int32(792), v119, v122, v119, v38)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	if v124 != 0 {
		v429 = v3
		goto L20
	} else {
		goto L27
	}
L27:
	;
	goto L28
L28:
	;
	v141 = F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m, v16+int32(792), v38)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L3
	} else {
		goto L30
	}
L29:
	;
	v153 = v141
	v155 = v3
	goto L33
L30:
	;
	if v141 == int32(0) {
		v429 = v3
		goto L20
	} else {
		goto L31
	}
L31:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141-int32(6))), 0, 1))))
	if v147&int32(32) != 0 {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	goto L29
L33:
	;
	v163 = F__ZL25dict_sys_tables_rec_checkPKh(m, v153)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L3
	} else {
		goto L35
	}
L34:
	;
	v429 = v187
	goto L20
L35:
	;
	if v163 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v170 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v153, int32(9), v16+int32(56))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L3
	} else {
		goto L39
	}
L37:
	;
	v187 = v155
	goto L38
L38:
	;
	v190 = F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m, v16+int32(792), v38)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L3
	} else {
		goto L43
	}
L39:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v153)), 0, 4)))
	v179 = int32(8)
	v183 = int32(base.Ui32((v173^base.I32_rotr(v173, int32(16)))&int32(-16711936))>>(uint(v179)%32)) ^ base.I32_rotr(v173, v179)
	if base.Ui32(v183) < base.Ui32(v155) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v185 = v155
	goto L42
L41:
	;
	v185 = v183
	goto L42
L42:
	;
	v187 = v185
	goto L38
L43:
	;
	if v190 != 0 {
		v153 = v190
		v155 = v187
		goto L33
	} else {
		goto L44
	}
L44:
	;
	goto L34
L45:
	;
	v249 = l0 + int32(4)
	v253 = v238
	v255 = v3
	goto L57
L46:
	;
	if v207 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v238 = int32(0)
	goto L45
L48:
	;
	goto L49
L49:
	;
	goto L50
L50:
	;
	v225 = F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m, v16+int32(792), v38)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L3
	} else {
		goto L52
	}
L51:
	;
	v238 = v225
	goto L45
L52:
	;
	if v225 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v238 = int32(0)
	goto L45
L54:
	;
	goto L55
L55:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225-int32(6))), 0, 1))))
	if v232&int32(32) != 0 {
		goto L50
	} else {
		goto L56
	}
L56:
	;
	goto L51
L57:
	;
	if v253 == int32(0) {
		v429 = v255
		goto L20
	} else {
		goto L59
	}
L59:
	;
	v265 = F__ZL25dict_sys_tables_rec_checkPKh(m, v253)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L3
	} else {
		goto L61
	}
L60:
	;
	v422 = F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m, v16+int32(792), v38)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L3
	} else {
		goto L107
	}
L61:
	;
	if v265 != 0 {
		v412 = v255
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v270 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v253, int32(0), v16+int32(68))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L3
	} else {
		goto L63
	}
L63:
	;
	v272 = int32(0)
	v284 = F__ZL24dict_sys_tables_rec_readPKhbP5mtr_tPyPjS4_S4_S4_S3_(m, v253, v272, v38, v16+int32(56), v16+int32(52), v16+int32(48), v16+int32(44), v16+int32(40), v272)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L3
	} else {
		goto L64
	}
L64:
	;
	if v284 != 0 {
		v412 = v255
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	if v286 == int32(0) {
		v412 = v255
		goto L60
	} else {
		goto L66
	}
L66:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	v290 = F__Z33fil_space_for_table_exists_in_memjj(m, v286, v289)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L3
	} else {
		goto L67
	}
L67:
	;
	if v290 != 0 {
		v412 = v255
		goto L60
	} else {
		goto L68
	}
L68:
	;
	if l0 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	if v292 == int32(0) {
		v412 = v255
		goto L60
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v332 = v253 + v270
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 1))))
	if v333&int32(32) != 0 {
		goto L84
	} else {
		goto L85
	}
L72:
	;
	v296 = v292
	v301 = v249
	goto L73
L73:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 16, 4)))
	v309 = base.B2i32(base.Ui32(v308) < base.Ui32(v286))
	if base.Ui32(v308) < base.Ui32(v286) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v310 == v249 {
		v412 = v255
		goto L60
	} else {
		goto L82
	}
L75:
	;
	v310 = v301
	goto L77
L76:
	;
	v310 = v296
	goto L77
L77:
	;
	if base.Ui32(v308) < base.Ui32(v286) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v313 = int32(4)
	goto L80
L79:
	;
	v313 = int32(0)
	goto L80
L80:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v313)), 0, 4)))
	if v315 != 0 {
		v296 = v315
		v301 = v310
		goto L73
	} else {
		goto L81
	}
L81:
	;
	goto L74
L82:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 16, 4)))
	if base.Ui32(v286) < base.Ui32(v317) {
		v412 = v255
		goto L60
	} else {
		goto L83
	}
L83:
	;
	goto L71
L84:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v332
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v336
	F__Z21sql_print_informationPKcz(m, int32(8453492), v16+int32(16))
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L3
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v332
	v347 = int32(0)
	v352 = F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m, v347, v16+int32(32), int32(1), v347)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L3
	} else {
		goto L88
	}
L87:
	;
	v412 = v255
	goto L60
L88:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253-int32(6))), 0, 1))))
	v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = v357
	v359 = F__Z20dict_tf_to_fsp_flagsj(m, v289)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L3
	} else {
		goto L89
	}
L89:
	;
	v362 = v356 & int32(32)
	v363 = int32(0)
	v368 = F__Z12fil_ibd_openjjN11fil_space_t8validateEN3st_4spanIKcEEPS3_P7dberr_t(m, v286, v359, base.B2i32(v362 == v363), v16+int32(24), v352, v363)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L3
	} else {
		goto L90
	}
L90:
	;
	if v362 != 0 {
		v392 = v286
		goto L91
	} else {
		goto L92
	}
L91:
	;
	if v352 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L92:
	;
	if v368 != 0 {
		v392 = v286
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if v371 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v332
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v384
	F__Z17sql_print_warningPKcz(m, int32(8853418), v16)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L3
	} else {
		goto L99
	}
L95:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742788, 0, 1))))
	if v373&int32(1) == int32(0) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v379) {
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v383 = F_strstr(m, v352, int32(8573954))
	mBase = m.M
	if v383 != 0 {
		v392 = v286
		goto L91
	} else {
		goto L98
	}
L98:
	;
	goto L94
L99:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v392 = v390
	goto L91
L100:
	;
	if base.Ui32(v392) < base.Ui32(v255) {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	F_dlfree(m, v352)
	mBase = m.M
	goto L100
L102:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v396 == int32(0) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v400 = F_malloc_usable_size(m, v352)
	mBase = m.M
	v403 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v400))
	goto L101
L104:
	;
	v406 = v255
	goto L106
L105:
	;
	v406 = v392
	goto L106
L106:
	;
	v412 = v406
	goto L60
L107:
	;
	v253 = v422
	v255 = v412
	goto L57
L108:
	;
	goto L2
L109:
	;
	return
L110:
	;
	{
		m.ExcTag = uint32(v452)
		m.ExcVals[0] = uint64(v453)
		m.ExcPending = 1
	}
	goto L109
L111:
	;
	goto L112
L112:
	;
	v461 = int32(18739648)
	goto L116
L113:
	;
	F__ZN5mtr_tD2Ev(m, v38)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L109
	} else {
		goto L128
	}
L115:
	;
	goto L113
L116:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v473 = int32(1)
	v477 = v472 & int32(2147483647)
	if v477 != v473 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	if v484 != 0 {
		goto L125
	} else {
		goto L126
	}
L118:
	;
	v480 = v472 - v473
	goto L120
L119:
	;
	v480 = int32(0)
	goto L120
L120:
	;
	if v477 != int32(2147483647) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v484 = v480
	goto L123
L122:
	;
	v484 = int32(0)
	goto L123
L123:
	;
	v486 = base.AtomicRmwCmpxchg32(m, v461, int32(0), v472, v484)
	if v486 != v472 {
		goto L116
	} else {
		goto L124
	}
L124:
	;
	goto L117
L125:
	;
	goto L115
L126:
	;
	v488 = int32(0)
	if base.B2i32(v471 == v488)&base.B2i32(v488 <= v472) != 0 {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	F___wasilibc_futex_wake_wasix(m, v461, v477)
	mBase = m.M
	goto L125
L128:
	;
	m.G0 = v16 + int32(896)
	return
}
func F__Z21dict_table_has_columnPK12dict_table_tRK25st_mysql_const_lex_stringm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int64
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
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
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int64
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v13 = v11 & int32(1023)
	if base.Ui32(l2) < base.Ui32(v13) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v229
L2:
	;
	v116 = int32(0)
	goto L26
L3:
	;
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), v76, v78, base.I32_wrap_i64(v84), base.I32_wrap_i64(int64(base.Ui64(v84)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L22
	} else {
		goto L23
	}
L4:
	;
	v76 = int32(0)
	v78 = int32(0)
	goto L3
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v18 = v15 + l2*int32(20)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if v19&int32(32) != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	if v13 != 0 {
		goto L2
	} else {
		goto L21
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v22 == int32(0) {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v47 == int32(0) {
		goto L4
	} else {
		goto L16
	}
L11:
	;
	v25 = F_strlen(m, v22)
	mBase = m.M
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v18 == v26 {
		v76 = v22
		v78 = v25
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v34 = v22
	v35 = (v18 - v26) >> (uint(int32(5)) % 32)
	v36 = v25
	goto L13
L13:
	;
	v42 = int32(1)
	v43 = v34 + v36 + v42
	v44 = F_strlen(m, v43)
	mBase = m.M
	v46 = v35 - v42
	if v46 != 0 {
		v34 = v43
		v35 = v46
		v36 = v44
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v76 = v43
	v78 = v44
	goto L3
L15:
	;
	goto L14
L16:
	;
	v50 = F_strlen(m, v47)
	mBase = m.M
	if l2 == int32(0) {
		v76 = v47
		v78 = v50
		goto L3
	} else {
		goto L17
	}
L17:
	;
	v56 = v47
	v57 = l2
	v58 = v50
	goto L18
L18:
	;
	v64 = int32(1)
	v65 = v56 + v58 + v64
	v66 = F_strlen(m, v65)
	mBase = m.M
	v68 = v57 - v64
	if v68 != 0 {
		v56 = v65
		v57 = v68
		v58 = v66
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v76 = v65
	v78 = v66
	goto L3
L20:
	;
	goto L19
L21:
	;
	return int32(0)
L22:
	;
	return int32(0)
L23:
	;
	if v93 == int32(0) {
		v229 = l2
		goto L1
	} else {
		goto L24
	}
L24:
	;
	goto L2
L25:
	;
	if base.Ui32(v221) < base.Ui32(v13) {
		goto L49
	} else {
		goto L50
	}
L26:
	;
	if l2 != v116 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v221 = v13
	goto L25
L28:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v124 = v121 + v116*int32(20)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
	if v125&int32(32) != 0 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	goto L30
L30:
	;
	v213 = v116 + int32(1)
	if v213 != v13 {
		v116 = v213
		goto L26
	} else {
		goto L48
	}
L31:
	;
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), v181, v183, base.I32_wrap_i64(v189), base.I32_wrap_i64(int64(base.Ui64(v189)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L22
	} else {
		goto L46
	}
L32:
	;
	v176 = int32(0)
	v181 = v176
	v183 = v176
	goto L31
L33:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v128 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v153 == int32(0) {
		goto L32
	} else {
		goto L41
	}
L36:
	;
	v131 = F_strlen(m, v128)
	mBase = m.M
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v124 == v132 {
		v181 = v128
		v183 = v131
		goto L31
	} else {
		goto L37
	}
L37:
	;
	v140 = v128
	v141 = (v124 - v132) >> (uint(int32(5)) % 32)
	v142 = v131
	goto L38
L38:
	;
	v148 = int32(1)
	v149 = v140 + v142 + v148
	v150 = F_strlen(m, v149)
	mBase = m.M
	v152 = v141 - v148
	if v152 != 0 {
		v140 = v149
		v141 = v152
		v142 = v150
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v181 = v149
	v183 = v150
	goto L31
L40:
	;
	goto L39
L41:
	;
	v156 = F_strlen(m, v153)
	mBase = m.M
	if v116 == int32(0) {
		v181 = v153
		v183 = v156
		goto L31
	} else {
		goto L42
	}
L42:
	;
	v162 = v153
	v163 = v116
	v164 = v156
	goto L43
L43:
	;
	v170 = int32(1)
	v171 = v162 + v164 + v170
	v172 = F_strlen(m, v171)
	mBase = m.M
	v174 = v163 - v170
	if v174 != 0 {
		v162 = v171
		v163 = v174
		v164 = v172
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v181 = v171
	v183 = v172
	goto L31
L45:
	;
	goto L44
L46:
	;
	if v198 == int32(0) {
		v221 = v116
		goto L25
	} else {
		goto L47
	}
L47:
	;
	goto L30
L48:
	;
	goto L27
L49:
	;
	v226 = v221
	goto L51
L50:
	;
	v226 = v13
	goto L51
L51:
	;
	v229 = v226
	goto L1
}

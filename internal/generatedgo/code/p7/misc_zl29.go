package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL29check_proxy_protocol_networksP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		v10 = m.G0
		v12 = v10 - int32(16)
		m.G0 = v12
		v18 = F__ZL14parse_networksPKcPP6subnetPm(m, v9, v12+int32(12), v12+int32(8))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			F_my_free(m, v22)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				m.G0 = v12 + int32(16)
				return base.B2i32(v18 != int32(0))
			}
		}
	}
}
func F__ZL29get_part_id_charset_func_partP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_(m, v5, v6, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			if v16 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v20 = v19
				v21 = v15 + int32(4)
				v22 = v16
				for {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v24
					v26 = int32(4)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					if v28 != 0 {
						v20 = v20 + v26
						v21 = v21 + v26
						v22 = v28
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			return v13
		}
	}
}
func F__ZL29innobase_update_foreign_cacheP23ha_innobase_inplace_ctxP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v126 int32
	_ = v126
	var v134, v134__h uint64
	_, _ = v134, v134__h
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int64
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v315 int64
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int64
	_ = v361
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v377 int64
	_ = v377
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int64
	_ = v384
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v503 int64
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v528 int32
	_ = v528
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v552 int64
	_ = v552
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v587 int64
	_ = v587
	v10 = m.G0
	v12 = v10 - int32(912)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = int32(0)
	goto L4
L2:
	;
	v88 = v14
	goto L3
L3:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v88 == v89 {
		goto L26
	} else {
		goto L27
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v21<<(uint(int32(2))%32))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4)))
	if v30 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v88 = v78
	goto L3
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
	if v50 != 0 {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	if v30 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v30, v32)
	mBase = m.M
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v30, v34)
	mBase = m.M
	F___wrap_free(m, v31)
	mBase = m.M
	goto L12
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	goto L8
L14:
	;
	F_dlfree(m, v30)
	mBase = m.M
	goto L13
L15:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v40 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v44 = F_malloc_usable_size(m, v30)
	mBase = m.M
	v47 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v44))
	goto L14
L17:
	;
	v54 = v50
	goto L20
L18:
	;
	goto L19
L19:
	;
	v75 = v21 + int32(1)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v75) < base.Ui32(v76) {
		v21 = v75
		goto L4
	} else {
		goto L25
	}
L20:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v49, v54)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	return int32(0)
L23:
	;
	if v60 != 0 {
		v54 = v60
		goto L20
	} else {
		goto L24
	}
L24:
	;
	goto L21
L25:
	;
	goto L5
L26:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v91 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v126 = v89
	goto L28
L28:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 896, 8))) = int64(0)
	v134, v134__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(880), v134, v134__h)
	goto L37
L29:
	;
	v92 = int32(0)
	v97 = v92
	v98 = v92
	goto L32
L30:
	;
	goto L31
L31:
	;
	v126 = v14
	goto L28
L32:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v97)), 0, 4)))
	F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t(m, v105)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L22
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	v111 = v98 + int32(1)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if base.Ui32(v111) < base.Ui32(v112) {
		v97 = v97 + int32(4)
		v98 = v111
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	F__ZN5mtr_tD2Ev(m, v138)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L22
	} else {
		goto L111
	}
L37:
	;
	v138 = v12 + int32(160)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v140 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 688, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 160, 4))) = v140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = v139
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4))) = v12 + int32(192)
	v154 = v12 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 176, 4))) = v154
	v157 = v12 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 168, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 164, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 172, 4))) = v154
	goto L40
L38:
	;
	F__ZN2ib5errorD2Ev(m, v337)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L22
	} else {
		goto L110
	}
L39:
	;
	v383 = int32(m.ExcTag)
	v384 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v388 = v12 + int32(880)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 20, 4))) = int32(0)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	v399 = (v395 - v396) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v399) {
		goto L92
	} else {
		goto L93
	}
L40:
	;
	goto L41
L41:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v164 = int32(1)
	v168 = F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE(m, v138, v161, v162, int64(1), v164, v164, v12+int32(880))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L38
L43:
	;
	v376 = int32(m.ExcTag)
	v377 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	F__ZN5mtr_tD2Ev(m, v138)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L39
	} else {
		goto L90
	}
L44:
	;
	v171 = v126 + int32(12)
	if v168 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if v168 != int32(36) {
		v468 = v168
		goto L36
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 900, 4)))
	if v256 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 900, 4))) = int32(0)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 888, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	v180 = (v176 - v177) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v180) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v186 = v177
	goto L52
L50:
	;
	v219 = v180
	goto L51
L51:
	;
	switch v219 - int32(1) {
	case 0:
		v228 = int32(512)
		goto L60
	case 1:
		goto L61
	default:
		goto L59
	}
L52:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	if v192 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v219 = v212
	goto L51
L54:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	v207 = v205 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4))) = v207
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 888, 4)))
	v211 = int32(2)
	v212 = (v209 - v207) >> (uint(v211) % 32)
	if base.Ui32(v211) < base.Ui32(v212) {
		v186 = v207
		goto L52
	} else {
		goto L58
	}
L55:
	;
	F_dlfree(m, v192)
	mBase = m.M
	goto L54
L56:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v196 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v200 = F_malloc_usable_size(m, v192)
	mBase = m.M
	v203 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v200))
	goto L55
L58:
	;
	goto L53
L59:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v234 = int32(0)
	v238 = F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE(m, v138, v231, v232, int64(1), v234, v234, v12+int32(880))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L43
	} else {
		goto L62
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 896, 4))) = v228
	goto L59
L61:
	;
	v228 = int32(1024)
	goto L60
L62:
	;
	if v238 != 0 {
		v468 = v238
		goto L36
	} else {
		goto L63
	}
L63:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v240
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1088), int32(8609591), v12)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L43
	} else {
		goto L64
	}
L64:
	;
	goto L47
L65:
	;
	v468 = int32(0)
	goto L36
L66:
	;
	goto L67
L67:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 896, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	v265 = v260
	v266 = v261
	goto L69
L68:
	;
	v331 = v12 + int32(20)
	base.MemoryFill(m, v331, int32(0), int32(140))
	v337 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v331)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L43
	} else {
		goto L81
	}
L69:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(base.Ui32(v265)>>(uint(int32(8))%32))&int32(16777212))), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+v265&int32(1023)<<(uint(int32(2))%32))), 0, 4)))
	v283 = F_strlen(m, v282)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v282
	v289 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v12+int32(20), int32(0))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L43
	} else {
		goto L71
	}
L70:
	;
	v468 = int32(0)
	goto L36
L71:
	;
	if v289 == int32(0) {
		goto L68
	} else {
		goto L72
	}
L72:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 900, 4)))
	v294 = int32(1)
	v295 = v293 - v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 900, 4))) = v295
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 896, 4)))
	v299 = v297 + v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 896, 4))) = v299
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	if base.Ui32(int32(2048)) <= base.Ui32(v299) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	if v304 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v326 = v299
	v327 = v301
	v328 = v295
	goto L75
L75:
	;
	if v328 != 0 {
		v265 = v326
		v266 = v327
		goto L69
	} else {
		goto L80
	}
L76:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	v319 = v317 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4))) = v319
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 896, 4)))
	v323 = v321 - int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 896, 4))) = v323
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 900, 4)))
	v326 = v323
	v327 = v319
	v328 = v325
	goto L75
L77:
	;
	F_dlfree(m, v304)
	mBase = m.M
	goto L76
L78:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v308 == int32(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v312 = F_malloc_usable_size(m, v304)
	mBase = m.M
	v315 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v312))
	goto L77
L80:
	;
	goto L70
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 908, 4))) = int32(8923600)
	goto L82
L82:
	;
	v343 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v337, v12+int32(908))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L42
L84:
	;
	v360 = int32(m.ExcTag)
	v361 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	F__ZN2ib5errorD2Ev(m, v337)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L43
	} else {
		goto L89
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v282
	v348 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v343, v12+int32(16))
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 908, 4))) = int32(8589645)
	v354 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v348, v12+int32(908))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	v356 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v354, v171)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L84
	} else {
		goto L88
	}
L88:
	;
	goto L83
L89:
	;
	{
		m.ExcTag = uint32(v360)
		m.ExcVals[0] = uint64(v361)
		m.ExcPending = 1
	}
	goto L43
L90:
	;
	{
		m.ExcTag = uint32(v376)
		m.ExcVals[0] = uint64(v377)
		m.ExcPending = 1
	}
	goto L39
L91:
	;
	{
		m.ExcTag = uint32(v383)
		m.ExcVals[0] = uint64(v384)
		m.ExcPending = 1
	}
	goto L22
L92:
	;
	v403 = v396
	goto L95
L93:
	;
	v420 = v396
	v421 = v395
	v422 = v399
	goto L94
L94:
	;
	switch v422 - int32(1) {
	case 0:
		v428 = int32(512)
		goto L99
	case 1:
		goto L100
	default:
		goto L98
	}
L95:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
	F___wrap_free(m, v407)
	mBase = m.M
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	v411 = v409 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4))) = v411
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 4)))
	v415 = int32(2)
	v416 = (v413 - v411) >> (uint(v415) % 32)
	if base.Ui32(v415) < base.Ui32(v416) {
		v403 = v411
		goto L95
	} else {
		goto L97
	}
L96:
	;
	v420 = v411
	v421 = v413
	v422 = v416
	goto L94
L97:
	;
	goto L96
L98:
	;
	if v420 == v421 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 16, 4))) = v428
	goto L98
L100:
	;
	v428 = int32(1024)
	goto L99
L101:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	if v457 != 0 {
		goto L107
	} else {
		goto L108
	}
L102:
	;
	v433 = v420
	goto L103
L103:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	F___wrap_free(m, v437)
	mBase = m.M
	v440 = v433 + int32(4)
	if v440 != v421 {
		v433 = v440
		goto L103
	} else {
		goto L105
	}
L104:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 4)))
	if v442 == v443 {
		goto L101
	} else {
		goto L106
	}
L105:
	;
	goto L104
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 4))) = v443 + (v442-v443+int32(3))&int32(-4)
	goto L101
L107:
	;
	F___wrap_free(m, v457)
	mBase = m.M
	goto L109
L108:
	;
	goto L109
L109:
	;
	goto L91
L110:
	;
	v468 = int32(31)
	goto L36
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 900, 4))) = int32(0)
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 888, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	v480 = (v476 - v477) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v480) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v486 = v477
	goto L115
L113:
	;
	v518 = v477
	v519 = v476
	v521 = v480
	goto L114
L114:
	;
	switch v521 - int32(1) {
	case 0:
		v528 = int32(512)
		goto L123
	case 1:
		goto L124
	default:
		goto L122
	}
L115:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	if v492 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v518 = v507
	v519 = v509
	v521 = v512
	goto L114
L117:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	v507 = v505 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4))) = v507
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 888, 4)))
	v511 = int32(2)
	v512 = (v509 - v507) >> (uint(v511) % 32)
	if base.Ui32(v511) < base.Ui32(v512) {
		v486 = v507
		goto L115
	} else {
		goto L121
	}
L118:
	;
	F_dlfree(m, v492)
	mBase = m.M
	goto L117
L119:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v496 == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v500 = F_malloc_usable_size(m, v492)
	mBase = m.M
	v503 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v500))
	goto L118
L121:
	;
	goto L116
L122:
	;
	if v518 == v519 {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 896, 4))) = v528
	goto L122
L124:
	;
	v528 = int32(1024)
	goto L123
L125:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 880, 4)))
	if v576 != 0 {
		goto L135
	} else {
		goto L136
	}
L126:
	;
	v535 = v518
	goto L127
L127:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4)))
	if v541 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 888, 4)))
	if v557 == v558 {
		goto L125
	} else {
		goto L134
	}
L129:
	;
	v555 = v535 + int32(4)
	if v555 != v519 {
		v535 = v555
		goto L127
	} else {
		goto L133
	}
L130:
	;
	F_dlfree(m, v541)
	mBase = m.M
	goto L129
L131:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v545 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v549 = F_malloc_usable_size(m, v541)
	mBase = m.M
	v552 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v549))
	goto L130
L133:
	;
	goto L128
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 888, 4))) = v558 + (v557-v558+int32(3))&int32(-4)
	goto L125
L135:
	;
	if v576 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	goto L137
L137:
	;
	m.G0 = v12 + int32(912)
	return v468
L138:
	;
	goto L137
L139:
	;
	F_dlfree(m, v576)
	mBase = m.M
	goto L138
L140:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v580 == int32(0) {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v584 = F_malloc_usable_size(m, v576)
	mBase = m.M
	v587 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v584))
	goto L139
}
func F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v96 int64
	_ = v96
	var v98 int32
	_ = v98
	var v108 int64
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v228 int32
	_ = v228
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v244 int32
	_ = v244
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	v4 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(48))), 0, 4)))
	if v14 == v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if l1 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L2:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	if v70&int32(519) != int32(3) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v62 = int32(-1)
	goto L2
L4:
	;
	v22 = v4
	goto L5
L5:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2-int32(-64)+int32(base.Ui32(v22)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v33)>>(uint(v22&int32(7))%32))&int32(1) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v44 = int32(1)
	if v22 != v44 {
		v62 = v22
		goto L2
	} else {
		goto L11
	}
L7:
	;
	v42 = v22 + int32(1)
	if v42 != v14 {
		v22 = v42
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	goto L3
L11:
	;
	v85 = v44
	v86 = v4
	goto L1
L12:
	;
	v80 = int32(0)
	goto L14
L13:
	;
	v80 = base.B2i32(v70&int32(24576) == int32(0))
	goto L14
L14:
	;
	v85 = v62
	v86 = v80
	goto L1
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v256
	return
L16:
	;
	v256 = v244
	v260 = int32(0)
	goto L15
L17:
	;
	v182 = v114
	v186 = int32(0)
	v189 = v4
	v190 = v4
	goto L45
L18:
	;
	v244 = int32(0)
	goto L16
L19:
	;
	v125 = int32(base.Ui32(v85) >> (uint(int32(3)) % 32))
	v129 = int32(1) << (uint(v85&int32(7)) % 32)
	if v86 != 0 {
		goto L17
	} else {
		goto L29
	}
L20:
	;
	v114 = int32(0)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8)))
	v98 = l1
	goto L24
L23:
	;
	if v98 == l2 {
		goto L18
	} else {
		goto L28
	}
L24:
	;
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 40, 8)))
	if v108 == v96 {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v114 = int32(0)
	goto L19
L26:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
	if v110 != 0 {
		v98 = v110
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v114 = v98
	goto L19
L29:
	;
	v131 = v114
	goto L30
L30:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(48))), 0, 4)))
	if base.Ui32(v143) <= base.Ui32(v85) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L18
L32:
	;
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 8)))
	v154 = v131
	goto L38
L33:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v125)), 64, 1))))
	if v129&v146 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v150 = F__Z16lock_has_to_waitPK9ib_lock_tS1_(m, l2, v131)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	return
L36:
	;
	if v150 != 0 {
		v244 = v131
		goto L16
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	if v164 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v164 != l2 {
		v131 = v164
		goto L30
	} else {
		goto L44
	}
L40:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 40, 8)))
	if v165 != v152 {
		v154 = v164
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	goto L42
L44:
	;
	goto L31
L45:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+int32(48))), 0, 4)))
	if base.Ui32(v194) <= base.Ui32(v85) {
		v223 = v186
		v224 = v189
		v225 = v190
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v256 = int32(0)
	v260 = v223
	goto L15
L47:
	;
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 40, 8)))
	v228 = v182
	goto L63
L48:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v125)), 64, 1))))
	if v129&v197 == int32(0) {
		v223 = v186
		v224 = v189
		v225 = v190
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v201 != v92 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v223 = v220
	v224 = v221
	v225 = int32(1)
	goto L47
L51:
	;
	v208 = F__Z16lock_has_to_waitPK9ib_lock_tS1_(m, l2, v182)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L35
	} else {
		goto L54
	}
L52:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 56, 4)))
	if v203&int32(774) != int32(2) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v220 = v186
	v221 = v182
	goto L50
L54:
	;
	if v208 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v223 = v186
	v224 = v182
	v225 = v190
	goto L47
L56:
	;
	goto L57
L57:
	;
	if v190 == int32(0) {
		v244 = v182
		goto L16
	} else {
		goto L58
	}
L58:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 56, 4)))
	if v214&int32(25344) != int32(256) {
		v244 = v182
		goto L16
	} else {
		goto L59
	}
L59:
	;
	if v186 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v219 = v186
	goto L62
L61:
	;
	v219 = v189
	goto L62
L62:
	;
	v220 = v219
	v221 = v189
	goto L50
L63:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16, 4)))
	if v238 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v238 != l2 {
		v182 = v238
		v186 = v223
		v189 = v224
		v190 = v225
		goto L45
	} else {
		goto L69
	}
L65:
	;
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 40, 8)))
	if v239 != v226 {
		v228 = v238
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	goto L67
L69:
	;
	goto L46
}

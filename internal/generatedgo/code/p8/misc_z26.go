package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z26btr_rec_get_field_ref_offsPKtm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	if l1 != 0 {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l1<<(uint(int32(1))%32))), 4, 2))))
		v11 = v7 & int32(16383)
	} else {
		v11 = int32(0)
	}
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l1<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	v20 = v18 & int32(49152)
	if v20 == int32(32768) {
		v29 = int32(-1)
	} else {
		if v20 == int32(49152) {
			v29 = int32(-2)
		} else {
			v29 = v18&int32(16383) - v11
		}
	}
	return v29 + v11 - int32(20)
}
func F__Z26finalize_encryption_pluginPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4)))
	v6 = base.B2i32(v5 != l0)
	if v6 == v2 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752088, 0, 4))) = int32(16409)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4))) = int32(16410)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752084, 0, 4))) = int32(16411)
	} else {
	}
	if l0 == int32(0) {
		v30 = v2
		if v6 == int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4)))
			F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v35)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4))) = int32(0)
				return v30
			}
		} else {
			return v30
		}
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
		if v21 == int32(0) {
			v30 = v2
			if v6 == int32(0) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4)))
				F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v35)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4))) = int32(0)
					return v30
				}
			} else {
				return v30
			}
		} else {
			v25 = m.T0[v21].(func(*base.Module, int32) int32)(m, int32(0))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v30 = v25
				if v6 == int32(0) {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4)))
					F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v35)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4))) = int32(0)
						return v30
					}
				} else {
					return v30
				}
			}
		}
	}
}
func F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v8, v9, v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		F__ZN5TABLE19restore_blob_valuesEP6Stringb(m, v7, v13, int32(0))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			return
		}
	}
}
func F__Z26is_set_timestamp_forbiddenP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(1056)
	m.G0 = v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398336, 0, 4)))
	switch v9 {
	case 0:
		v74 = v2
		goto L1
	case 1:
		goto L4
	case 2:
		goto L3
	default:
		goto L2
	}
L1:
	;
	m.G0 = v6 + int32(1056)
	return v74
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(2))%32)+int32(18633776))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v14
	v22 = int32(16)
	v25 = m.G0
	v27 = v25 - v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v6 + v22
	goto L7
L3:
	;
	v74 = v2
	goto L1
L4:
	;
	v74 = v2
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v6 + int32(32)
	F_my_error(m, int32(1290), int32(0), v6)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	v62 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v62)
	goto L5
L7:
	;
	v31 = v6 + int32(1055)
	v32 = v6 + int32(32)
	v34 = int32(8801837)
	goto L8
L8:
	;
	if v32 == v31 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v57 = v38
	goto L6
L10:
	;
	v57 = v31
	goto L6
L11:
	;
	goto L12
L12:
	;
	v38 = v32
	v40 = v34
	goto L14
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v52 + int32(4)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v56 != 0 {
		v32 = v38
		v34 = v56
		goto L8
	} else {
		goto L18
	}
L14:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v43)
	if v43 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v57 = v31
	goto L6
L16:
	;
	v47 = int32(1)
	v50 = v38 + v47
	if v50 != v31 {
		v38 = v50
		v40 = v40 + v47
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	goto L9
L19:
	;
	return int32(0)
L20:
	;
	v74 = int32(1)
	goto L1
}
func F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v586 int32
	_ = v586
	var v632 int32
	_ = v632
	v6 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 168, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 42, 1))))
	v32 = v30 & int32(-128)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 2))))
	if base.B2i32(v34 == v6)&base.B2i32(l1 == int32(12)) == v6 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v26 + int32(16)
	return v632
L2:
	;
	v632 = int32(0)
	goto L1
L3:
	;
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(38))), 0, 2))))
	v202 = int32(8)
	v210 = (v201<<(uint(v202)%32)|int32(base.Ui32(v201)>>(uint(v202)%32)))&int32(65535) - int32(1)
	if base.Ui32(v210) < base.Ui32(int32(2)) {
		goto L42
	} else {
		goto L43
	}
L4:
	;
	if int32(5) <= l1 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v57 = int32(4)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 51, 1))))
	if v58&int32(7) != int32(2) {
		v192 = v57
		goto L3
	} else {
		goto L18
	}
L7:
	;
	goto L10
L8:
	;
	goto L9
L9:
	;
	if l1 != int32(4) {
		v192 = l1
		goto L3
	} else {
		goto L16
	}
L10:
	;
	v45 = F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info(m, v28, v33, l0, l1, l4, int32(0))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v632 = v45
	goto L1
L14:
	;
	return int32(0)
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	if v34 != 0 {
		v192 = l1
		goto L3
	} else {
		goto L17
	}
L17:
	;
	goto L6
L18:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v63&int32(16) != 0 {
		v192 = v57
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(48))), 0, 2))))
	if v68 == int32(0) {
		v192 = v57
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(52))), 0, 2))))
	v74 = int32(8)
	if base.Ui32((v73<<(uint(v74)%32)|int32(base.Ui32(v73)>>(uint(v74)%32)))&int32(65535)) < base.Ui32(int32(3)) {
		v192 = v57
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v83) < base.Ui32(v84) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v86 = v83
	goto L24
L23:
	;
	v86 = v84
	goto L24
L24:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 14, 2))) = uint16(v86)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 2))) = uint16(v86)
	v89 = int32(8)
	v96 = v29 + (v68<<(uint(v89)%32)|int32(base.Ui32(v68)>>(uint(v89)%32)))&int32(65535)
	v99 = F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm(m, l0, v96, v33, v26+int32(14), v32)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L14
	} else {
		goto L25
	}
L25:
	;
	if v99 < int32(0) {
		v192 = v57
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-int32(2))), 0, 2))))
	if v32 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 14, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v96
	goto L2
L28:
	;
	if int32(0) <= v180 {
		v192 = v57
		goto L3
	} else {
		goto L41
	}
L29:
	;
	if v105&int32(65535) == int32(0) {
		v192 = v57
		goto L3
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v145 = int32(8)
	v153 = (v105<<(uint(v145)%32) | int32(base.Ui32(v105&int32(65280))>>(uint(v145)%32))) & int32(65535)
	if base.Ui32(v153) < base.Ui32(int32(116)) {
		v192 = v57
		goto L3
	} else {
		goto L37
	}
L32:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v114 = int32(8)
	v124 = (v111 - int32(1)) & (v96 + (v105<<(uint(v114)%32)|int32(base.Ui32(v105&int32(65280))>>(uint(v114)%32)))&int32(65535))
	if base.Ui32(v124) < base.Ui32(int32(112)) {
		v192 = v57
		goto L3
	} else {
		goto L33
	}
L33:
	;
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(40))), 0, 2))))
	v130 = int32(8)
	if base.Ui32((v129<<(uint(v130)%32)|int32(base.Ui32(v129)>>(uint(v130)%32)))&int32(65535)) < base.Ui32(v124) {
		v192 = v57
		goto L3
	} else {
		goto L34
	}
L34:
	;
	if v124 == int32(112) {
		goto L27
	} else {
		goto L35
	}
L35:
	;
	v143 = F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm(m, l0, v124+v29, v33, v26+int32(12), v32)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L14
	} else {
		goto L36
	}
L36:
	;
	v180 = v143
	goto L28
L37:
	;
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(40))), 0, 2))))
	v159 = int32(8)
	if base.Ui32((v158<<(uint(v159)%32)|int32(base.Ui32(v158)>>(uint(v159)%32)))&int32(65535)) < base.Ui32(v153) {
		v192 = v57
		goto L3
	} else {
		goto L38
	}
L38:
	;
	if v105&int32(65535) == int32(29696) {
		goto L27
	} else {
		goto L39
	}
L39:
	;
	v175 = F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm(m, l0, v29+v153, v33, v26+int32(12), int32(0))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L14
	} else {
		goto L40
	}
L40:
	;
	v180 = v175
	goto L28
L41:
	;
	v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v183)
	goto L27
L42:
	;
	v306 = v197
	v309 = v210
	v311 = v198
	v323 = int32(0)
	goto L44
L43:
	;
	v216 = int32(1)
	v226 = v197
	v229 = v210
	v230 = int32(0)
	v231 = v198
	goto L45
L44:
	;
	v324 = int32(1)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v329 = v29 + v326 - int32(10)
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329-v309<<(uint(v324)%32))), 0, 2))))
	v334 = int32(8)
	v338 = v333<<(uint(v334)%32) | int32(base.Ui32(v333)>>(uint(v334)%32))
	if base.Ui32(int32(99)) <= base.Ui32(v338&int32(65535)) {
		goto L59
	} else {
		goto L60
	}
L45:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v246 = v229 + v230
	v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v244-v246&int32(-2)-int32(10))), 0, 2))))
	v253 = int32(8)
	v259 = (v252<<(uint(v253)%32) | int32(base.Ui32(v252)>>(uint(v253)%32))) & int32(65535)
	if base.Ui32(v259) < base.Ui32(int32(99)) {
		v632 = v216
		goto L1
	} else {
		goto L47
	}
L46:
	;
	v306 = v289
	v309 = v290
	v311 = v292
	v323 = int32(0) - v291<<(uint(int32(1))%32)
	goto L44
L47:
	;
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(40))), 0, 2))))
	v263 = int32(8)
	if base.Ui32((v262<<(uint(v263)%32)|int32(base.Ui32(v262)>>(uint(v263)%32)))&int32(65535)) < base.Ui32(v259) {
		v632 = v216
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v272 = int32(base.Ui32(v246) >> (uint(int32(1)) % 32))
	v274 = v226 & int32(65535)
	if base.Ui32(v231) < base.Ui32(v274) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v276 = v231
	goto L51
L50:
	;
	v276 = v274
	goto L51
L51:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10, 2))) = uint16(v276)
	v283 = F__ZL19page_cur_dtuple_cmpRK8dtuple_tPKhRK12dict_index_tPtmb(m, l0, v259+v29, v33, v26+int32(10), v32, base.B2i32(v34 == int32(0)))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L14
	} else {
		goto L54
	}
L52:
	;
	if base.Ui32(int32(1)) < base.Ui32(v290-v291) {
		v226 = v289
		v229 = v290
		v230 = v291
		v231 = v292
		goto L45
	} else {
		goto L58
	}
L53:
	;
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10, 2))))
	v289 = v288
	v290 = v229
	v291 = v272
	v292 = v231
	goto L52
L54:
	;
	if int32(0) < v283 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	if v283 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10, 2))))
	v289 = v226
	v290 = v272
	v291 = v230
	v292 = v287
	goto L52
L57:
	;
	switch v192 - v216 {
	case 0, 3:
		goto L53
	default:
		goto L56
	}
L58:
	;
	goto L46
L59:
	;
	v343 = int32(65535)
	v344 = v338 & v343
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(40))), 0, 2))))
	v350 = int32(8)
	if base.Ui32(v344) <= base.Ui32((v349<<(uint(v350)%32)|int32(base.Ui32(v349)>>(uint(v350)%32)))&v343) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v361 = v6
	goto L61
L61:
	;
	v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323+v329)), 0, 2))))
	v364 = int32(8)
	v370 = (v363<<(uint(v364)%32) | int32(base.Ui32(v363)>>(uint(v364)%32))) & int32(65535)
	if base.Ui32(v370) < base.Ui32(int32(99)) {
		v632 = v324
		goto L1
	} else {
		goto L65
	}
L62:
	;
	v358 = v29 + v344
	goto L64
L63:
	;
	v358 = int32(0)
	goto L64
L64:
	;
	v361 = v358
	goto L61
L65:
	;
	v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(40))), 0, 2))))
	v376 = int32(8)
	if base.Ui32((v375<<(uint(v376)%32)|int32(base.Ui32(v375)>>(uint(v376)%32)))&int32(65535)) < base.Ui32(v370) {
		v632 = v324
		goto L1
	} else {
		goto L66
	}
L66:
	;
	if v361 == int32(0) {
		v632 = v324
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v386 = v370 + v29
	v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386-int32(2))), 0, 2))))
	if v32 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v28
	if v192 < int32(3) {
		goto L112
	} else {
		goto L113
	}
L69:
	;
	v392 = int32(8)
	v398 = v389<<(uint(v392)%32) | int32(base.Ui32(v389&int32(65280))>>(uint(v392)%32))
	if base.Ui32(v398&int32(65535)) < base.Ui32(int32(116)) {
		v632 = v324
		goto L1
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	if v389&int32(65535) == int32(0) {
		v632 = v324
		goto L1
	} else {
		goto L92
	}
L72:
	;
	v412 = v398
	v413 = v306
	v417 = v386
	v418 = v311
	v421 = v361
	goto L73
L73:
	;
	v430 = int32(65535)
	v431 = v412 & v430
	v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(40))), 0, 2))))
	v433 = int32(8)
	if base.Ui32((v432<<(uint(v433)%32)|int32(base.Ui32(v432)>>(uint(v433)%32)))&v430) < base.Ui32(v431) {
		v632 = v324
		goto L1
	} else {
		goto L75
	}
L74:
	;
	v632 = v324
	goto L1
L75:
	;
	v441 = v29 + v431
	if v441 == v421 {
		v566 = v413
		v570 = v417
		v571 = v418
		v574 = v421
		goto L68
	} else {
		goto L76
	}
L76:
	;
	v444 = v413 & int32(65535)
	if base.Ui32(v418) < base.Ui32(v444) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v446 = v418
	goto L79
L78:
	;
	v446 = v444
	goto L79
L79:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))) = uint16(v446)
	v452 = F__ZL19page_cur_dtuple_cmpRK8dtuple_tPKhRK12dict_index_tPtmb(m, l0, v441, v33, v26+int32(8), v32, base.B2i32(v34 == int32(0)))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L14
	} else {
		goto L81
	}
L80:
	;
	v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461-int32(2))), 0, 2))))
	v467 = int32(8)
	v471 = v466<<(uint(v467)%32) | int32(base.Ui32(v466)>>(uint(v467)%32))
	if base.Ui32(int32(116)) <= base.Ui32(v471&int32(65535)) {
		v412 = v471
		v413 = v460
		v417 = v461
		v418 = v462
		v421 = v463
		goto L73
	} else {
		goto L91
	}
L81:
	;
	if int32(0) < v452 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v456 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))))
	v460 = v456
	v461 = v441
	v462 = v418
	v463 = v421
	goto L80
L83:
	;
	goto L84
L84:
	;
	if v452 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v459 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))))
	v460 = v413
	v461 = v417
	v462 = v459
	v463 = v441
	goto L80
L86:
	;
	switch v192 - int32(1) {
	case 0, 3:
		goto L87
	default:
		goto L85
	}
L87:
	;
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))))
	if v457 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v460 = v457
	v461 = v441
	v462 = v418
	v463 = v421
	goto L80
L89:
	;
	goto L90
L90:
	;
	v458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v460 = v458
	v461 = v441
	v462 = v418
	v463 = v421
	goto L80
L91:
	;
	goto L74
L92:
	;
	v487 = v389
	v488 = v306
	v492 = v386
	v493 = v311
	v496 = v361
	goto L93
L93:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v509 = int32(8)
	v519 = (v506 - int32(1)) & (v492 + (v487<<(uint(v509)%32)|int32(base.Ui32(v487&int32(65280))>>(uint(v509)%32)))&int32(65535))
	if base.Ui32(v519) < base.Ui32(int32(112)) {
		v632 = v324
		goto L1
	} else {
		goto L95
	}
L94:
	;
	v632 = v324
	goto L1
L95:
	;
	v522 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(40))), 0, 2))))
	v523 = int32(8)
	if base.Ui32((v522<<(uint(v523)%32)|int32(base.Ui32(v522)>>(uint(v523)%32)))&int32(65535)) < base.Ui32(v519) {
		v632 = v324
		goto L1
	} else {
		goto L96
	}
L96:
	;
	v531 = v519 + v29
	if v531 == v496 {
		v566 = v488
		v570 = v492
		v571 = v493
		v574 = v496
		goto L68
	} else {
		goto L97
	}
L97:
	;
	v534 = v488 & int32(65535)
	if base.Ui32(v493) < base.Ui32(v534) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v536 = v493
	goto L100
L99:
	;
	v536 = v534
	goto L100
L100:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))) = uint16(v536)
	v542 = F__ZL19page_cur_dtuple_cmpRK8dtuple_tPKhRK12dict_index_tPtmb(m, l0, v531, v33, v26+int32(8), v32, base.B2i32(v34 == int32(0)))
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L14
	} else {
		goto L104
	}
L101:
	;
	v559 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554-int32(2))), 0, 2))))
	if v559 != 0 {
		v487 = v559
		v488 = v553
		v492 = v554
		v493 = v555
		v496 = v556
		goto L93
	} else {
		goto L111
	}
L102:
	;
	v552 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))))
	v553 = v488
	v554 = v492
	v555 = v552
	v556 = v531
	goto L101
L103:
	;
	v553 = v551
	v554 = v531
	v555 = v493
	v556 = v496
	goto L101
L104:
	;
	if int32(0) < v542 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))))
	v551 = v546
	goto L103
L106:
	;
	goto L107
L107:
	;
	if v542 != 0 {
		goto L102
	} else {
		goto L108
	}
L108:
	;
	switch v192 - int32(1) {
	case 0, 3:
		goto L109
	default:
		goto L102
	}
L109:
	;
	v549 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))))
	if v549 != 0 {
		v551 = v549
		goto L103
	} else {
		goto L110
	}
L110:
	;
	v550 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v551 = v550
	goto L103
L111:
	;
	goto L94
L112:
	;
	v586 = v574
	goto L114
L113:
	;
	v586 = v570
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v586
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v571)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v566)
	goto L2
}
func F__Z26partition_ft_get_relevanceP10st_ft_info(m *base.Module, l0 int32) float32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 float32
	_ = v15
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1412, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+v4<<(uint(int32(2))%32))), 0, 4)))
	if v8 == int32(0) {
		return float32(-1)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) float32)(m, v8)
		mBase = m.M
		return v15
	}
}

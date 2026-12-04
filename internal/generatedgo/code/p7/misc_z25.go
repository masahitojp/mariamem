package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v4 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 526, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 8))) = int64(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2432, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2428, 4)))
		F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v11, v10)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2432, 4))) = int32(0)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4396, 4)))
			F__ZN7sp_head7destroyEPS_(m, v16)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4396, 4))) = int32(0)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
				F__ZN15LEX_MASTER_INFO5resetEb(m, v5+int32(3576), base.B2i32(v23 == int32(60)))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					F_delete_dynamic(m, v5+int32(4552))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l2
						return
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2432, 4))) = int32(0)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4396, 4)))
		F__ZN7sp_head7destroyEPS_(m, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4396, 4))) = int32(0)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			F__ZN15LEX_MASTER_INFO5resetEb(m, v5+int32(3576), base.B2i32(v23 == int32(60)))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				F_delete_dynamic(m, v5+int32(4552))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l2
					return
				}
			}
		}
	}
}
func F__Z25fill_schema_enabled_rolesP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 424, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4)))
		base.MemoryCopy(m, v7, v8, v6)
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 116, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v12 != 0 {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 102, 1))))
		v15 = v13 | v14
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v15)
	} else {
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
	v18 = F__Z25schema_table_store_recordP3THDP5TABLE(m, v17, v4)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		return v18
	}
}
func F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	v3, v3__h = 0x0, 0x0
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = l0
	goto L4
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(52))), 0, 4)))
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v16 = v9 + int32(48)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	F_my_free(m, v17)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(60))), 0, 4)))
	if v38 != 0 {
		v9 = v9 + int32(56)
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(4)
	v24, v24__h = 0x0, 0x0
	v25 = int32(0)
	base.Simd_p_v128_store(m, v9+int32(16), v25, v24, v24__h)
	base.Simd_p_v128_store(m, v9+int32(32), v25, v3, v3__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v25
	goto L8
L11:
	;
	goto L5
}
func F__Z25fts_ast_text_set_distanceP14fts_ast_node_tm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v3 != int32(3) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8722434), int32(8702075), int32(436))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v6 != int32(-1) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792887), int32(8702075), int32(437))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
				return
			}
		}
	} else {
		return
	}
}
func F__Z25my_datetime_binary_lengthj(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	v2 = int32(1)
	return int32(base.Ui32(l0+v2)>>(uint(v2)%32)) + int32(5)
}
func F__Z25run_fill_key_cache_tablesPKcP12st_key_cachePv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	v4 = int32(0)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 1))))
	if v9 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v15 = F_strlen(m, l0)
	mBase = m.M
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v52
L5:
	;
	v20 = v4
	goto L8
L6:
	;
	v41 = v4
	goto L7
L7:
	;
	v43 = F__ZL28store_key_cache_table_recordP3THDP5TABLEPKcmP12st_key_cachejj(m, v14, l2, l0, v15, l1, v41, int32(0))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L10
	} else {
		goto L14
	}
L8:
	;
	v25 = int32(1)
	v27 = v20 + v25
	v28 = F__ZL28store_key_cache_table_recordP3THDP5TABLEPKcmP12st_key_cachejj(m, v14, l2, l0, v15, l1, v16, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v41 = v16
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	if v28 != 0 {
		v52 = v25
		goto L4
	} else {
		goto L12
	}
L12:
	;
	if v27 != v16 {
		v20 = v27
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	v52 = v43
	goto L4
}
func F__Z25srv_undo_tablespaces_initbP5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int64
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int64
	_ = v291
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v486 int32
	_ = v486
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int64
	_ = v619
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v633 int32
	_ = v633
	v11 = m.G0
	v13 = v11 - int32(4240)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4))) = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	if base.Ui32(v19) < base.Ui32(int32(129)) {
		goto L8
	} else {
		goto L9
	}
L1:
	;
	m.G0 = v13 + int32(4240)
	return v633
L2:
	;
	v590 = v13 + int32(92)
	base.MemoryFill(m, v590, int32(0), int32(140))
	v596 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v590)
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L25
	} else {
		goto L164
	}
L3:
	;
	F__ZN2ib5errorD2Ev(m, v101)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L25
	} else {
		goto L163
	}
L4:
	;
	v543 = F___pthread_mutex_unlock(m, int32(18739328))
	mBase = m.M
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	if v545 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L5:
	;
	v477 = v472 + int32(1)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	if base.Ui32(v479+int32(128)) <= base.Ui32(v477) {
		v537 = v321
		goto L4
	} else {
		goto L139
	}
L6:
	;
	v537 = v460
	goto L4
L7:
	;
	if l0 == int32(0) {
		v472 = v441
		goto L5
	} else {
		goto L137
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744960, 0, 4)))
	if int32(2) <= v24 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8736143), int32(8702216), int32(873))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L25
	} else {
		goto L136
	}
L11:
	;
	v27 = l0
	goto L13
L12:
	;
	v27 = int32(0)
	goto L13
L13:
	;
	if v27 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v19 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8791536), int32(8702216), int32(874))
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L25
	} else {
		goto L135
	}
L17:
	;
	v321 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621216, 0, 4))) = v314
	v325 = F___pthread_mutex_lock(m, int32(18739328))
	mBase = m.M
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	if l0 != 0 {
		goto L99
	} else {
		goto L100
	}
L18:
	;
	v32 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4))) = v32
	v314 = v32
	v315 = v24
	goto L17
L19:
	;
	goto L20
L20:
	;
	if l0 == int32(0) {
		v314 = v19
		v315 = v24
		goto L17
	} else {
		goto L21
	}
L21:
	;
	if v19 == int32(0) {
		v314 = v19
		v315 = v24
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v45 = int32(0)
	goto L23
L23:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621204, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v52
	v55 = v45 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = v55
	v63 = F_snprintf(m, v13+int32(240), int32(4000), int32(8423953), v13-int32(-64))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744960, 0, 4)))
	v314 = v307
	v315 = v310
	goto L17
L25:
	;
	return int32(0)
L26:
	;
	v68 = v13 + int32(240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4))) = v68
	v72 = F__Z32os_file_create_subdirs_if_neededPKc(m, v68)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v79 = base.B2i32(v77 != int32(0))
	v83 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v13+int32(240), v79, int32(100), v79, v13+int32(235))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 235, 1))))
	if v85 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v88 = int32(0)
	v90 = F__Z22os_file_get_last_errorbb(m, v88, v88)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L25
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v121 != 0 {
		goto L43
	} else {
		goto L44
	}
L32:
	;
	if v90 == int32(73) {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	v95 = v13 + int32(92)
	base.MemoryFill(m, v95, int32(0), int32(140))
	v101 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v95)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L25
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8925894)
	goto L35
L35:
	;
	v107 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v101, v13+int32(80))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v113 = int32(m.ExcTag)
	v114 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib5errorD2Ev(m, v101)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L25
	} else {
		goto L40
	}
L38:
	;
	v111 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v107, v13+int32(236))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	goto L3
L40:
	;
	{
		m.ExcTag = uint32(v113)
		m.ExcVals[0] = uint64(v114)
		m.ExcPending = 1
	}
	goto L25
L41:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	if base.Ui32(v55) < base.Ui32(v307) {
		v45 = v55
		goto L23
	} else {
		goto L98
	}
L42:
	;
	F__ZN2ib4infoD2Ev(m, v129)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L25
	} else {
		goto L97
	}
L43:
	;
	base.MemoryFill(m, v13+int32(92), int32(0), int32(140))
	goto L46
L44:
	;
	goto L45
L45:
	;
	v151 = v13 + int32(92)
	base.MemoryFill(m, v151, int32(0), int32(140))
	v157 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v151)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L25
	} else {
		goto L56
	}
L46:
	;
	goto L49
L48:
	;
	v143 = int32(m.ExcTag)
	v144 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib4infoD2Ev(m, v141)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L25
	} else {
		goto L55
	}
L49:
	;
	v129 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v13+int32(92))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v133 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v129, v13+int32(236))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		v141 = v129
		goto L48
	} else {
		goto L53
	}
L51:
	;
	v141 = v83
	goto L48
L52:
	;
	goto L50
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8656356)
	v139 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v133, v13+int32(80))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		v141 = v129
		goto L48
	} else {
		goto L54
	}
L54:
	;
	goto L42
L55:
	;
	{
		m.ExcTag = uint32(v143)
		m.ExcVals[0] = uint64(v144)
		m.ExcPending = 1
	}
	goto L25
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8923568)
	goto L57
L57:
	;
	v163 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v157, v13+int32(80))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	F__ZN2ib4infoD2Ev(m, v157)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L25
	} else {
		goto L64
	}
L59:
	;
	v176 = int32(m.ExcTag)
	v177 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib4infoD2Ev(m, v157)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L25
	} else {
		goto L63
	}
L60:
	;
	v167 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v163, v13+int32(236))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8675055)
	v173 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v167, v13+int32(80))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L58
L63:
	;
	{
		m.ExcTag = uint32(v176)
		m.ExcVals[0] = uint64(v177)
		m.ExcPending = 1
	}
	goto L25
L64:
	;
	v186 = v13 + int32(92)
	base.MemoryFill(m, v186, int32(0), int32(140))
	v192 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v186)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L25
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8923497)
	goto L66
L66:
	;
	v198 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v192, v13+int32(80))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	F__ZN2ib4infoD2Ev(m, v192)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L25
	} else {
		goto L74
	}
L68:
	;
	v221 = int32(m.ExcTag)
	v222 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib4infoD2Ev(m, v192)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L25
	} else {
		goto L73
	}
L69:
	;
	v202 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v198, v13+int32(236))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8920970)
	v208 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v202, v13+int32(80))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 8))) = base.I64_extend_i32_u(int32(640) << (uint(v212) % 32))
	v218 = F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m, v208, v13+int32(80))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L68
	} else {
		goto L72
	}
L72:
	;
	goto L67
L73:
	;
	{
		m.ExcTag = uint32(v221)
		m.ExcVals[0] = uint64(v222)
		m.ExcPending = 1
	}
	goto L25
L74:
	;
	v231 = v13 + int32(92)
	base.MemoryFill(m, v231, int32(0), int32(140))
	v237 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v231)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L25
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8929090)
	goto L76
L76:
	;
	v243 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v237, v13+int32(80))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	F__ZN2ib4infoD2Ev(m, v237)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L25
	} else {
		goto L82
	}
L78:
	;
	v252 = int32(m.ExcTag)
	v253 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib4infoD2Ev(m, v237)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L25
	} else {
		goto L81
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8861319)
	v249 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v243, v13+int32(80))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	goto L77
L81:
	;
	{
		m.ExcTag = uint32(v252)
		m.ExcVals[0] = uint64(v253)
		m.ExcPending = 1
	}
	goto L25
L82:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4)))
	v264 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4))))
	v267 = F__Z16os_file_set_sizePKciyb(m, v261, v83, int64(640)<<(uint(v264)%64), int32(0))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L25
	} else {
		goto L83
	}
L83:
	;
	if v267 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v269 = F__Z18os_file_close_funci(m, v83)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L25
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v272 = v13 + int32(92)
	base.MemoryFill(m, v272, int32(0), int32(140))
	v278 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v272)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L25
	} else {
		goto L88
	}
L87:
	;
	goto L41
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8923206)
	goto L89
L89:
	;
	v284 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v278, v13+int32(80))
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	F__ZN2ib5errorD2Ev(m, v278)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L25
	} else {
		goto L95
	}
L91:
	;
	v290 = int32(m.ExcTag)
	v291 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib5errorD2Ev(m, v278)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L25
	} else {
		goto L94
	}
L92:
	;
	v288 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v284, v13+int32(236))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	goto L90
L94:
	;
	{
		m.ExcTag = uint32(v290)
		m.ExcVals[0] = uint64(v291)
		m.ExcPending = 1
	}
	goto L25
L95:
	;
	v299 = F__Z18os_file_close_funci(m, v83)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L25
	} else {
		goto L96
	}
L96:
	;
	goto L2
L97:
	;
	goto L41
L98:
	;
	goto L24
L99:
	;
	v331 = v327 - int32(1)
	goto L101
L100:
	;
	v331 = v321
	goto L101
L101:
	;
	if v315 != int32(4) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v335 = int32(128)
	goto L104
L103:
	;
	v335 = v314
	goto L104
L104:
	;
	if v315 == int32(2) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v338 = v314
	goto L107
L106:
	;
	v338 = v335
	goto L107
L107:
	;
	if l0 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v339 = v314
	goto L110
L109:
	;
	v339 = v338
	goto L110
L110:
	;
	if v339 == int32(0) {
		v472 = v331
		goto L5
	} else {
		goto L111
	}
L111:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621204, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = int32(1)
	v353 = F_snprintf(m, v13+int32(240), int32(4000), int32(8428597), v13+int32(48))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L25
	} else {
		goto L112
	}
L112:
	;
	v355 = int32(37)
	v359 = F__ZL24srv_undo_tablespace_openbPKcj(m, l0, v13+int32(240), int32(0))
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L25
	} else {
		goto L114
	}
L113:
	;
	v363 = int32(27621212)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4))) = v365 + int32(1)
	if v365 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	switch v359 + int32(1) {
	case 0:
		v460 = v355
		goto L6
	case 1:
		v441 = v331
		goto L7
	default:
		goto L113
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4))) = v359
	goto L117
L116:
	;
	goto L117
L117:
	;
	if v339 == int32(1) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v472 = v359
	goto L5
L119:
	;
	goto L120
L120:
	;
	v383 = v359
	v384 = int32(1)
	goto L121
L121:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621204, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v387
	v390 = v384 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v390
	v398 = F_snprintf(m, v13+int32(240), int32(4000), int32(8428597), v13+int32(32))
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L25
	} else {
		goto L123
	}
L122:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8667144), int32(8702216), int32(831))
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L25
	} else {
		goto L134
	}
L123:
	;
	v402 = F__ZL24srv_undo_tablespace_openbPKcj(m, l0, v13+int32(240), v384)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L25
	} else {
		goto L126
	}
L124:
	;
	if v402 == v383+int32(1) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v441 = v383
	goto L7
L126:
	;
	switch v402 + int32(1) {
	case 0:
		v460 = v355
		goto L6
	case 1:
		goto L125
	default:
		goto L124
	}
L127:
	;
	v409 = int32(27621212)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4))) = v411 + int32(1)
	if v411 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	goto L129
L129:
	;
	goto L122
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4))) = v402
	goto L132
L131:
	;
	goto L132
L132:
	;
	if v390 != v339 {
		v383 = v402
		v384 = v390
		goto L121
	} else {
		goto L133
	}
L133:
	;
	v472 = v402
	goto L5
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L135:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v13 + int32(240)
	F__Z15sql_print_errorPKcz(m, int32(8863231), v13+int32(16))
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L25
	} else {
		goto L138
	}
L138:
	;
	v460 = int32(11)
	goto L6
L139:
	;
	v486 = v477
	goto L140
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v486
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621204, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v495
	v501 = F_snprintf(m, v13+int32(240), int32(4000), int32(8428597), v13)
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L25
	} else {
		goto L143
	}
L141:
	;
	v537 = int32(0)
	goto L4
L142:
	;
	goto L141
L143:
	;
	v506 = F__ZL24srv_undo_tablespace_openbPKcj(m, int32(0), v13+int32(240), v486)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L25
	} else {
		goto L144
	}
L144:
	;
	if base.Ui32(int32(-3)) < base.Ui32(v506-int32(1)) {
		goto L142
	} else {
		goto L145
	}
L145:
	;
	v512 = int32(27621212)
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4))) = v514 + int32(1)
	if v514 != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v524 = v486 + int32(1)
	if base.Ui32(v524) < base.Ui32(v522+int32(128)) {
		v486 = v524
		goto L140
	} else {
		goto L150
	}
L147:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	v522 = v519
	goto L146
L148:
	;
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4))) = v506
	v522 = v506
	goto L146
L150:
	;
	goto L142
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4))) = int32(0)
	goto L153
L152:
	;
	goto L153
L153:
	;
	if l0 == int32(0) {
		v633 = v537
		goto L1
	} else {
		goto L154
	}
L154:
	;
	if v537 != 0 {
		v633 = v537
		goto L1
	} else {
		goto L155
	}
L155:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	if v554 == int32(0) {
		v633 = v537
		goto L1
	} else {
		goto L156
	}
L156:
	;
	v561 = int32(1)
	goto L157
L157:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	v573 = F__Z13fil_space_getj(m, v561+v569-int32(1))
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L25
	} else {
		goto L159
	}
L158:
	;
	v633 = v576
	goto L1
L159:
	;
	v576 = F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m, v573, int32(640), l1)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L25
	} else {
		goto L160
	}
L160:
	;
	if v576 != 0 {
		v633 = v576
		goto L1
	} else {
		goto L161
	}
L161:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	if base.Ui32(v561) < base.Ui32(v579) {
		v561 = v561 + int32(1)
		goto L157
	} else {
		goto L162
	}
L162:
	;
	goto L158
L163:
	;
	goto L2
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8912621)
	goto L165
L165:
	;
	v602 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v596, v13+int32(80))
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	F__ZN2ib5errorD2Ev(m, v596)
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L25
	} else {
		goto L172
	}
L167:
	;
	v618 = int32(m.ExcTag)
	v619 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib5errorD2Ev(m, v596)
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L25
	} else {
		goto L171
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v13 + int32(240)
	v609 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v602, v13+int32(80))
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(8863611)
	v615 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v609, v13+int32(80))
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L167
	} else {
		goto L170
	}
L170:
	;
	goto L166
L171:
	;
	{
		m.ExcTag = uint32(v618)
		m.ExcVals[0] = uint64(v619)
		m.ExcPending = 1
	}
	goto L25
L172:
	;
	v633 = int32(11)
	goto L1
}

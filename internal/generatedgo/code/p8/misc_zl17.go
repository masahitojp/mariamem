package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL17fts_read_stopwordPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4)))
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 76, 2))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(78))), 0, 1))))
	v32 = v26 | v29<<(uint(int32(16))%32)
	if v32&int32(1048575) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(48)
	return int32(1)
L2:
	;
	v103 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v21, v12+int32(28), v12+int32(36))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L24
	} else {
		goto L25
	}
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v32&int32(1023)*int32(20))), 4, 1))))
	if v45 == int32(6) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	if v19 == int32(-1) {
		goto L1
	} else {
		goto L23
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	v50 = int32(0)
	if v49 == v50 {
		v74 = v50
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if v79 != int32(255) {
		goto L1
	} else {
		goto L20
	}
L9:
	;
	if v74 != 0 {
		goto L1
	} else {
		goto L18
	}
L10:
	;
	goto L9
L11:
	;
	v55 = v38
	v56 = int32(16877323)
	v57 = v49
	goto L12
L12:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v61 == v62 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v74 = v61 - v62
	goto L10
L14:
	;
	v64 = int32(1)
	v69 = v57 - v64
	if v69 != 0 {
		v55 = v55 + v64
		v56 = v56 + v64
		v57 = v69
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v74 = v50
	goto L10
L18:
	;
	if v19 != int32(-1) {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	goto L1
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16877331, 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(3))), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16877334, 0, 4)))
	if v82^v84|(v88^v90) != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v19 != int32(-1) {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	goto L1
L23:
	;
	goto L2
L24:
	;
	return int32(0)
L25:
	;
	if v103 == int32(0) {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v111 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v22, int32(40), int32(4))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v111
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(24))), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(36))), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	v125 = v121&int32(-8) + int32(8)
	v126 = v120 + v125
	if base.Ui32(v117) < base.Ui32(v126) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v130 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v23, v121+int32(1))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L24
	} else {
		goto L31
	}
L29:
	;
	v136 = v114
	v137 = v120
	v138 = v126
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+int32(36))), 0, 4))) = v138
	v142 = v136 + v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	if v144 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(36))), 0, 4)))
	v136 = v130
	v137 = v134
	v138 = v134 + v125
	goto L30
L32:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	base.MemoryCopy(m, v142, v145, v144)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v147 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v147
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v149
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v149)), 0, 1))) = uint8(v147)
	v155 = v12 + int32(12)
	F__Z10rbt_insertP8ib_rbt_tPKvS2_(m, v21, v155, v155)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L24
	} else {
		goto L35
	}
L35:
	;
	goto L1
}
func F__ZL17mark_as_dependentP3THDP13st_select_lexS2_P10Item_identS4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	if l4 == int32(0) {
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 146, 1))))
		if v17 != int32(1) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 140, 4))) = l1
		}
	}
	v21 = F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m, l2, l0, l1, l4)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return
	} else {
		if v21 != 0 {
			m.G0 = v13 + int32(32)
			return
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4160, 1))))
			if v24&int32(2) == int32(0) {
				m.G0 = v13 + int32(32)
				return
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 112, 4)))
				if v29 != 0 {
					v31 = v29
				} else {
					v31 = int32(8953159)
				}
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 120, 4)))
				if v33 != 0 {
					v35 = v33
				} else {
					v35 = int32(8953159)
				}
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1104, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 588, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 588, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v41
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v31
				if v36 != 0 {
					v56 = int32(8863664)
				} else {
					v56 = int32(8953159)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v56
				if v32 != 0 {
					v60 = int32(8863664)
				} else {
					v60 = int32(8953159)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v60
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1276), v39, v13)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return
				} else {
					m.G0 = v13 + int32(32)
					return
				}
			}
		}
	}
}
func F__ZL17ror_intersect_addP18ROR_INTERSECT_INFOP16st_ror_scan_infoP18Json_writer_objectbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int64
	_ = v42
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 float64
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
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
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v248 int32
	_ = v248
	var v261 int32
	_ = v261
	var v264 float64
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int64
	_ = v271
	var v276 int32
	_ = v276
	var v285 float64
	_ = v285
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int64
	_ = v306
	var v311 float64
	_ = v311
	var v314 int32
	_ = v314
	var v317 float64
	_ = v317
	var v320 float64
	_ = v320
	var v322 float64
	_ = v322
	var v323 int64
	_ = v323
	var v325 float64
	_ = v325
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int64
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int64
	_ = v343
	var v346 float64
	_ = v346
	var v347 float64
	_ = v347
	var v350 int32
	_ = v350
	var v351 float64
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v469 int64
	_ = v469
	var v470 int64
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v488 int64
	_ = v488
	var v489 int64
	_ = v489
	var v492 int32
	_ = v492
	var v495 int64
	_ = v495
	var v500 int64
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v521 int64
	_ = v521
	var v522 int64
	_ = v522
	var v523 int32
	_ = v523
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 float64
	_ = v544
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 float64
	_ = v565
	var v567 int64
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 float64
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int64
	_ = v575
	var v576 int32
	_ = v576
	var v581 float64
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int64
	_ = v584
	var v585 int32
	_ = v585
	var v586 float64
	_ = v586
	var v588 float64
	_ = v588
	var v589 int32
	_ = v589
	var v590 float64
	_ = v590
	var v593 int32
	_ = v593
	var v594 float64
	_ = v594
	var v595 float64
	_ = v595
	var v598 float64
	_ = v598
	var v600 float64
	_ = v600
	var v602 float64
	_ = v602
	var v603 float64
	_ = v603
	var v605 float64
	_ = v605
	var v607 float64
	_ = v607
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	v6 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(3984)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29*int32(120))), 72, 4)))
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 22, 2))))
	v36 = v34 - int32(1)
	v37 = int32(3)
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(base.Ui32(v36)>>(uint(v37)%32))&int32(536870904))), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v37
	v49 = base.I32_wrap_i64(int64(base.Ui64(v42) >> (uint(base.I64_extend_i32_u(v36)) % 64)))
	v51 = l0 + int32(8)
	v53 = v23 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v53
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 392, 8)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v59 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v291&int32(1) == int32(0) {
		goto L39
	} else {
		goto L40
	}
L2:
	;
	v285 = float64(1)
	v291 = v49
	v292 = v58
	goto L1
L3:
	;
	goto L4
L4:
	;
	v66 = int32(0)
	v73 = v66
	v74 = v49
	v76 = float64(1)
	v77 = v66
	v78 = v23 + int32(48)
	v81 = v59
	v83 = v58
	goto L5
L5:
	;
	v88 = int32(1)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3, 1))))
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v91*int32(28))), 22, 2))))
	v97 = v95 - v88
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(base.Ui32(v97)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	v106 = base.I32_wrap_i64(int64(base.Ui64(v103) >> (uint(base.I64_extend_i32_u(v97)) % 64)))
	v108 = v106 & v88
	if v74&v88 == v108 {
		v261 = v73
		v264 = v76
		v265 = v77
		v266 = v78
		v271 = v83
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v285 = v264
	v291 = v106
	v292 = v271
	goto L1
L7:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 4)))
	if v276 != 0 {
		v73 = v261
		v74 = v106
		v76 = v264
		v77 = v265
		v78 = v266
		v81 = v276
		v83 = v271
		goto L5
	} else {
		goto L38
	}
L8:
	;
	if v77 != 0 {
		v140 = v73
		v142 = v77
		v143 = v78
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 48, 4)))
	if v81 != v145 {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v110 = int32(1)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if v112&int32(129) == v110 {
		v140 = v110
		v142 = v111
		v143 = v78
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 1))))
	if v119 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v140 = v110
	v142 = v111
	v143 = v117 + v78
	goto L9
L13:
	;
	if v117 == int32(0) {
		goto L12
	} else {
		goto L17
	}
L14:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v122 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v125 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v125)
	v128 = v117 - v125
	if v128 == int32(0) {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	base.MemoryFill(m, v78+int32(1), int32(0), v128)
	goto L12
L17:
	;
	base.MemoryCopy(m, v78, v118, v117)
	goto L12
L18:
	;
	v152 = v140
	v153 = v145
	v157 = v143
	goto L21
L19:
	;
	v213 = v140
	v217 = v142
	v218 = v143
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4))) = v213
	v232 = v218 - (v23 + int32(48))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4))) = v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v232
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 312, 4)))
	v245 = m.T0[v244].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, v237, v238, v23+int32(32), v23+int32(16), v23)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v167&int32(129) != int32(1) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v213 = v205
	v217 = v153
	v218 = v200
	goto L20
L23:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 3, 1))))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v172*int32(28))), 16, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 20, 4)))
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 1))))
	if v178 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v200 = v157
	goto L25
L25:
	;
	v202 = int32(1)
	v205 = v152<<(uint(v202)%32) | v202
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 48, 4)))
	if v206 != v81 {
		v152 = v205
		v153 = v206
		v157 = v200
		goto L21
	} else {
		goto L32
	}
L26:
	;
	v200 = v176 + v157
	goto L25
L27:
	;
	if v176 == int32(0) {
		goto L26
	} else {
		goto L31
	}
L28:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	if v181 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v184 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v184)
	v187 = v176 - v184
	if v187 == int32(0) {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	base.MemoryFill(m, v157+int32(1), int32(0), v187)
	goto L26
L31:
	;
	base.MemoryCopy(m, v157, v177, v176)
	goto L26
L32:
	;
	goto L22
L33:
	;
	return int32(0)
L34:
	;
	if v108 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v261 = v213
	v264 = v76
	v265 = v217
	v266 = v218
	v271 = v245
	goto L7
L36:
	;
	goto L37
L37:
	;
	v261 = v213
	v264 = base.F64_mul(v76, base.F64_div(base.F64_convert_i64_u(v245), base.F64_convert_i64_u(v83)))
	v265 = v217
	v266 = v218
	v271 = int64(-1)
	goto L7
L38:
	;
	goto L6
L39:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301+v302<<(uint(int32(3))%32))), 592, 8)))
	v311 = base.F64_mul(v285, base.F64_div(base.F64_convert_i64_u(v306), base.F64_convert_i64_u(v292)))
	goto L41
L40:
	;
	v311 = v285
	goto L41
L41:
	;
	v314 = l4 | base.F64_ne(v311, float64(1))
	if v314 != int32(1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	m.G0 = v23 + int32(3984)
	return v314
L43:
	;
	v317 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = base.F64_mul(v311, v317)
	if l3 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v544 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v544
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v546 + int32(1)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v550 != 0 {
		goto L96
	} else {
		goto L97
	}
L45:
	;
	v320 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v322 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18586400, 0, 8)))
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v325 = base.F64_mul(v322, base.F64_convert_i64_u(v323))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = base.F64_add(v320, v325)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v328 == int32(0) {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v343 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v339<<(uint(int32(3))%32))), 592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v337 + v343
	v346 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	v347 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = base.F64_add(v346, v347)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v350 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v332 = F__ZN11Json_writer10add_memberEPKc(m, v328, int32(8435798))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L33
	} else {
		goto L49
	}
L49:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v334, v325)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L33
	} else {
		goto L50
	}
L50:
	;
	goto L44
L51:
	;
	v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	v353 = F__ZN11Json_writer10add_memberEPKc(m, v350, int32(8435798))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L33
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v360 = l1 + int32(72)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	v372 = int32(63)
	v374 = int32(6)
	v375 = int32(base.Ui32(v371+v372) >> (uint(v374) % 32))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 16, 4)))
	v380 = int32(base.Ui32(v376+v372) >> (uint(v374) % 32))
	if base.Ui32(v375) < base.Ui32(v380) {
		goto L58
	} else {
		goto L59
	}
L54:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v355, v351)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L33
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v504 != 0 {
		goto L44
	} else {
		goto L87
	}
L57:
	;
	v488 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 8)))
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 8)))
	if base.Ui32(v371) < base.Ui32(v376) {
		goto L81
	} else {
		goto L82
	}
L58:
	;
	v382 = v375
	goto L60
L59:
	;
	v382 = v380
	goto L60
L60:
	;
	if base.Ui32(v382) < base.Ui32(int32(2)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v478 = v370
	v479 = v369
	goto L57
L62:
	;
	goto L63
L63:
	;
	v386 = v369 ^ int32(-1)
	v389 = v369 + v382<<(uint(int32(3))%32)
	v390 = int32(8)
	v391 = v389 - v390
	v393 = v369 + v390
	if base.Ui32(v393) < base.Ui32(v391) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v459 = v449
	v460 = v450
	goto L78
L65:
	;
	v449 = v370
	v450 = v369
	goto L64
L66:
	;
	v395 = v391
	goto L68
L67:
	;
	v395 = v393
	goto L68
L68:
	;
	v396 = v386 + v395
	if base.Ui32(v396) < base.Ui32(int32(152)) {
		goto L65
	} else {
		goto L69
	}
L69:
	;
	v400 = v389 - int32(8)
	if base.Ui32(v393) < base.Ui32(v400) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v402 = v400
	goto L72
L71:
	;
	v402 = v393
	goto L72
L72:
	;
	v407 = (v402+v386)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v369) < base.Ui32(v370+v407))&base.B2i32(base.Ui32(v370) < base.Ui32(v407+v369)) != 0 {
		goto L65
	} else {
		goto L73
	}
L73:
	;
	v413 = int32(3)
	v416 = int32(base.Ui32(v396)>>(uint(v413)%32)) + int32(1)
	v418 = v416 & int32(1073741822)
	v420 = v418 << (uint(v413) % 32)
	v421 = v370 + v420
	v422 = v420 + v369
	v425 = v369
	v426 = v370
	v427 = v418
	goto L74
L74:
	;
	v433 = int32(0)
	base.Simd_p_fx108(m, v425, v426)
	v440 = int32(16)
	v445 = v427 - int32(2)
	if v445 != 0 {
		v425 = v425 + v440
		v426 = v426 + v440
		v427 = v445
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if v418 == v416 {
		v478 = v421
		v479 = v422
		goto L57
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v449 = v421
	v450 = v422
	goto L64
L78:
	;
	v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 8)))
	v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 8))) = v469 | v470
	v473 = int32(8)
	v474 = v459 + v473
	v476 = v460 + v473
	if base.Ui32(v476) < base.Ui32(v391) {
		v459 = v474
		v460 = v476
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v478 = v474
	v479 = v476
	goto L57
L80:
	;
	goto L79
L81:
	;
	v492 = v371
	goto L83
L82:
	;
	v492 = v376
	goto L83
L83:
	;
	v495 = int64(-1)
	if v492&int32(63) != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v500 = int64(-1)<<(uint(base.I64_extend_i32_u(v492))%64) ^ v495
	goto L86
L85:
	;
	v500 = v495
	goto L86
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 8))) = v488 | v489&v500
	goto L56
L87:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v507 = v505 + int32(1136)
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 4, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	v514 = v513
	v515 = v512
	goto L89
L88:
	;
	if v537 == int32(0) {
		goto L44
	} else {
		goto L95
	}
L89:
	;
	if base.Ui32(v511) < base.Ui32(v514) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v537 = int32(0)
	goto L88
L91:
	;
	v537 = int32(1)
	goto L88
L92:
	;
	goto L93
L93:
	;
	v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 8)))
	v522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 8)))
	v523 = int32(8)
	if v522&(v521^int64(-1)) == int64(0) {
		v514 = v514 + v523
		v515 = v515 + v523
		goto L89
	} else {
		goto L94
	}
L94:
	;
	goto L90
L95:
	;
	v540 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v540)
	goto L44
L96:
	;
	v552 = F__ZN11Json_writer10add_memberEPKc(m, v550, int32(8435788))
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L33
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v557 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v554, v544)
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L33
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 4, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 4, 4)))
	v565 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v567 = base.I64_trunc_sat_f64_u(base.F64_ceil(v565))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 80, 4)))
	m.T0[v569].(func(*base.Module, int32, int32, int64))(m, v23+int32(48), v564, v567)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L33
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v619 == int32(0) {
		goto L42
	} else {
		goto L114
	}
L104:
	;
	v572 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4)))
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 60, 4)))
	v575 = m.T0[v574].(func(*base.Module, int32) int64)(m, v564)
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L33
	} else {
		goto L106
	}
L105:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v590 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 2040, 8)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 120, 4)))
	v594 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 64, 8)))
	v595 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 56, 8)))
	v598 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 8)))
	v600 = base.F64_add(base.F64_mul(v565, v590), base.F64_add(base.F64_mul(base.F64_convert_i64_u(v567), base.F64_add(v594, v595)), v598))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 8))) = v600
	v602 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v603 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 8)))
	v605 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 48, 8)))
	v607 = base.F64_add(v600, base.F64_mul(base.F64_mul(v588, v603), v605))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = base.F64_add(v602, v607)
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v610 == int32(0) {
		goto L42
	} else {
		goto L111
	}
L106:
	;
	if base.F64_gt(v572, base.F64_convert_i64_u(v575)) == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v581 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8)))
	v588 = v581
	goto L105
L108:
	;
	goto L109
L109:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 60, 4)))
	v584 = m.T0[v583].(func(*base.Module, int32) int64)(m, v564)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L33
	} else {
		goto L110
	}
L110:
	;
	v586 = base.F64_convert_i64_u(v584)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8))) = v586
	v588 = v586
	goto L105
L111:
	;
	v614 = F__ZN11Json_writer10add_memberEPKc(m, v610, int32(8435669))
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L33
	} else {
		goto L112
	}
L112:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v616, v607)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L33
	} else {
		goto L113
	}
L113:
	;
	goto L42
L114:
	;
	v623 = F__ZN11Json_writer10add_memberEPKc(m, v619, int32(8435669))
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L33
	} else {
		goto L115
	}
L115:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer6add_llEx(m, v625, int64(0))
	mBase = m.M
	v628 = m.ExcPending
	if v628 != 0 {
		goto L33
	} else {
		goto L116
	}
L116:
	;
	goto L42
}
func F__ZL17set_emb_join_nestP4ListI10TABLE_LISTEPS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = v5
	for {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		if v10 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 600, 4)))
			if v11 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v15 = v14
				for {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
					if v19 != 0 {
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4)))
						if v20 != 0 {
							F__ZL17set_emb_join_nestP4ListI10TABLE_LISTEPS0_(m, v20, l1)
							mBase = m.M
							v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
							v15 = v22
							continue
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4)))
							if v23 != 0 {
								v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 548, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 668, 4))) = l1
							} else {
							}
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
							v15 = v26
							continue
						}
						continue
					} else {
						break
					}
					break
				}
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
				v6 = v27
				continue
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
				if v28 != 0 {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 548, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 668, 4))) = l1
				} else {
				}
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
				v6 = v31
				continue
			}
			continue
		} else {
			break
		}
		break
	}
	return
}

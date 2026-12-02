package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9ha_myisam12rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	v5 = m.G0
	v7 = v5 - int32(1024)
	m.G0 = v7
	v14 = F_fn_format(m, v7+int32(512), l1, int32(8951523), int32(8764322), int32(260))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v21 = F_fn_format(m, v7, l2, int32(8951523), int32(8764322), int32(260))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v26 = F_my_rename_with_symlink(m, v7+int32(512), v7, int32(16))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 != 0 {
					v28 = m.G1
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(368))), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v34 = v32
				} else {
					v34 = int32(0)
				}
				v40 = F_fn_format(m, v7+int32(512), l1, int32(8951523), int32(8784923), int32(260))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v45 = F_fn_format(m, v7, l2, int32(8951523), int32(8784923), int32(260))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v50 = F_my_rename_with_symlink(m, v7+int32(512), v7, int32(16))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							if v50 == int32(0) {
								v59 = v34
							} else {
								if v34 != 0 {
									v59 = v34
								} else {
									v54 = m.G1
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
									v59 = v58
								}
							}
							m.G0 = v7 + int32(1024)
							return v59
						}
					}
				}
			}
		}
	}
}
func F__ZN9ha_myisam13idx_cond_pushEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 260, 4)))
	v10 = v7 + l1*int32(120)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v51
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
	v18 = v12 + int32(24)
	v19 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4))) = l1
	v34 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v34)
	v36 = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v37 != l1 {
		v51 = v36
		goto L1
	} else {
		goto L9
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v20&int32(32) != 0 {
		v51 = l2
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L4
L7:
	;
	v26 = v19 - int32(1)
	if v26 != 0 {
		v18 = v18 + int32(28)
		v19 = v26
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 556, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 552, 4))) = int32(929)
	v43 = int32(1)
	goto L11
L10:
	;
	v51 = v36
	goto L1
L11:
	;
	goto L13
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 551, 1))) = uint8(v43)
	goto L10
}
func F__ZN9ha_myisam16records_in_rangeEjPK12st_key_rangeS2_P13st_page_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v7 = F_mi_records_in_range(m, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int64(0)
	} else {
		return v7
	}
}
func F__ZN9ha_myisam17start_bulk_insertEyj(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v54 int64
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v148 int64
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int64
	_ = v204
	var v205 int32
	_ = v205
	var v210 int64
	_ = v210
	var v213 int32
	_ = v213
	var v216 int64
	_ = v216
	var v221 int64
	_ = v221
	var v222 int64
	_ = v222
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int64
	_ = v236
	var v240 int64
	_ = v240
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int64
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v330 int64
	_ = v330
	var v331 int64
	_ = v331
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int64
	_ = v375
	var v377 int32
	_ = v377
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int64
	_ = v394
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v406 int64
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v418 int32
	_ = v418
	var v425 int64
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v441 int64
	_ = v441
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v462 int64
	_ = v462
	var v463 int64
	_ = v463
	var v467 int32
	_ = v467
	var v483 int32
	_ = v483
	v4 = int32(0)
	v6 = int64(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2252, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 4)))
	v28 = v26 * base.I32_wrap_i64(l1)
	if base.Ui32(v24) < base.Ui32(v28) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = v24
	goto L3
L2:
	;
	v30 = v28
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v30
	if base.Ui64(int64(-11)) < base.Ui64(l1-int64(11)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 152, 8)))
	v46 = int64(-1)
	v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 304, 4))))
	if base.Ui64(int64(64)) <= base.Ui64(v48) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 733, 1))))
	if v36 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v41 = F_mi_extra(m, v37, int32(14), v20+int32(12))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return
L8:
	;
	goto L4
L9:
	;
	v54 = v46
	goto L11
L10:
	;
	v54 = v46<<(uint(v48)%64) ^ v46
	goto L11
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 1))) = uint8(base.B2i32(v45 == v54))
	v60 = base.B2i32(base.Ui64(int64(-100)) < base.Ui64(l1-int64(100)))
	if base.Ui64(int64(-100)) < base.Ui64(l1-int64(100)) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v483 = v467 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 1))) = uint8(v483)
	m.G0 = v20 + int32(16)
	return
L13:
	;
	v372 = int32(0)
	v373 = v85
	v375 = int64(0)
	v377 = int32(64)
	goto L70
L14:
	;
	v185 = int32(0)
	if base.Ui64(int64(-100)) < base.Ui64(l1-int64(100)) {
		v467 = v185
		goto L12
	} else {
		goto L40
	}
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
	if v62 != int64(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if v54 != v45 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 297, 1))))
	if v66&int32(2) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 308, 4))) = v69 | int32(1)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 152, 8))) = int64(0)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 304, 4)))
	v467 = base.B2i32(v77 != int32(0))
	goto L12
L19:
	;
	goto L20
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 304, 4)))
	if v81 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v467 = int32(0)
	goto L12
L22:
	;
	goto L23
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 420, 4)))
	if l2&int32(1) == int32(0) {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	v95 = int32(0)
	v96 = v85
	v98 = int64(0)
	v100 = int32(64)
	goto L25
L25:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(6))), 0, 1))))
	if v112&int32(16) != 0 {
		v175 = v95
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v467 = v175
	goto L12
L27:
	;
	v182 = v98 + int64(1)
	v183 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 304, 4))))
	if base.Ui64(v182) < base.Ui64(v183) {
		v95 = v175
		v96 = v96 + int32(68)
		v98 = v182
		v100 = v100 + int32(120)
		goto L25
	} else {
		goto L39
	}
L28:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v117 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 308, 4))))
	if v117 == v98+int64(1) {
		v175 = v95
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 18, 2))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 1))))
	switch v125 - int32(2) {
	case 0:
		v152 = int32(1)
		goto L31
	default:
		goto L32
	case 2:
		goto L33
	}
L30:
	;
	if v154 != 0 {
		v175 = v95
		goto L27
	} else {
		goto L37
	}
L31:
	;
	v154 = v152
	goto L30
L32:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 6, 1))))
	if v141&int32(40) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542144, 0, 8)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 32, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 88, 4)))
	v154 = base.B2i32(base.Ui64(v129) < base.Ui64(l1*base.I64_extend_i32_u(v123+v132*int32(31)-int32(254))))
	goto L30
L34:
	;
	v154 = int32(0)
	goto L30
L35:
	;
	goto L36
L36:
	;
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542144, 0, 8)))
	v152 = base.B2i32(base.Ui64(v148) < base.Ui64(l1*base.I64_extend_i32_u(v123)))
	goto L31
L37:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 112, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v100)), 0, 4)))
	switch v158 - int32(2) {
	case 0, 3:
		v175 = v95
		goto L27
	default:
		goto L38
	}
L38:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 152, 8))) = v161 & base.I64_rotl(int64(-2), v98)
	v166 = int32(1)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 308, 4))) = v168 | v166
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 550, 1))) = uint8(v166)
	v175 = v166
	goto L27
L39:
	;
	goto L26
L40:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 4)))
	if v186 != 0 {
		v467 = v185
		goto L12
	} else {
		goto L41
	}
L41:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1960, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 304, 4)))
	if v189 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 420, 4)))
	v200 = v4
	v202 = v190 + int32(18)
	v204 = v6
	v205 = v4
	v210 = v6
	goto L46
L43:
	;
	goto L44
L44:
	;
	v467 = v185
	goto L12
L45:
	;
	goto L44
L46:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202-int32(12))), 0, 1))))
	if v213&int32(1) != 0 {
		v233 = v200
		v234 = v205
		v236 = v210
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v233 == int32(0) {
		goto L45
	} else {
		goto L53
	}
L48:
	;
	v240 = v204 + int64(1)
	if base.I64_extend_i32_u(v189) != v240 {
		v200 = v233
		v202 = v202 + int32(68)
		v204 = v240
		v205 = v234
		v210 = v236
		goto L46
	} else {
		goto L52
	}
L49:
	;
	v216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 308, 4))))
	if v216 == v204+int64(1) {
		v233 = v200
		v234 = v205
		v236 = v210
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v221 = int64(1) << (uint(v204) % 64)
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 152, 8)))
	if v221&v222 == int64(0) {
		v233 = v200
		v234 = v205
		v236 = v210
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 2))))
	v233 = v200 + int32(1)
	v234 = v205 + v229 + int32(16)
	v236 = v221 | v210
	goto L48
L52:
	;
	goto L47
L53:
	;
	if base.Ui32(v187) < base.Ui32(v233<<(uint(int32(14))%32)) {
		goto L45
	} else {
		goto L54
	}
L54:
	;
	if l1 == int64(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997492, 0, 4)))
	v266 = F_my_malloc(m, v189*int32(340)+v233<<(uint(int32(3))%32), int32(0))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L7
	} else {
		goto L59
	}
L56:
	;
	v256 = base.I32_div_u_s(v187, v234<<(uint(int32(4))%32))
	v257 = v256
	goto L55
L57:
	;
	if base.Ui64(base.I64_extend_i32_u(v187)) <= base.Ui64(l1*base.I64_extend_i32_u(v234)) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v257 = base.I32_wrap_i64(l1)
	goto L55
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 4))) = v266
	if v266 == int32(0) {
		goto L45
	} else {
		goto L60
	}
L60:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 304, 4)))
	if v271 == int32(0) {
		goto L45
	} else {
		goto L61
	}
L61:
	;
	v280 = int32(0)
	v288 = v280
	v290 = v266 + v271*int32(340)
	v292 = int64(0)
	v293 = v190 + int32(18)
	v294 = v280
	goto L62
L62:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v236)>>(uint(v292)%64))&int64(1)) != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L45
L64:
	;
	v330 = v292 + int64(1)
	v331 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 304, 4))))
	if base.Ui64(v330) < base.Ui64(v331) {
		v288 = v288 + int32(340)
		v290 = v321
		v292 = v330
		v293 = v293 + int32(68)
		v294 = v294 + int32(1)
		goto L62
	} else {
		goto L69
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4))) = v43
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 4)))
	v307 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 2))))
	v308 = v257 * v307
	v309 = int32(0)
	F_init_tree(m, v305+v288, v308, v308, v309, int32(810), int32(811), v290, v309)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L7
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+v288)), 0, 4))) = int32(0)
	v321 = v290
	goto L64
L68:
	;
	v321 = v290 + int32(8)
	goto L64
L69:
	;
	goto L63
L70:
	;
	v388 = v373 + int32(6)
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))))
	if v389&int32(16) != 0 {
		v455 = v372
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v467 = v455
	goto L12
L72:
	;
	v462 = v375 + int64(1)
	v463 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 304, 4))))
	if base.Ui64(v462) < base.Ui64(v463) {
		v372 = v455
		v373 = v373 + int32(68)
		v375 = v462
		v377 = v377 + int32(120)
		goto L70
	} else {
		goto L85
	}
L73:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	v394 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 308, 4))))
	if v394 == v375+int64(1) {
		v455 = v372
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v400 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 18, 2))))
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 8, 1))))
	switch v402 - int32(2) {
	case 0:
		v429 = int32(1)
		goto L76
	default:
		goto L77
	case 2:
		goto L78
	}
L75:
	;
	if v431 != 0 {
		v455 = v372
		goto L72
	} else {
		goto L82
	}
L76:
	;
	v431 = v429
	goto L75
L77:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 6, 1))))
	if v418&int32(40) == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542144, 0, 8)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 32, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 88, 4)))
	v431 = base.B2i32(base.Ui64(v406) < base.Ui64(l1*base.I64_extend_i32_u(v400+v409*int32(31)-int32(254))))
	goto L75
L79:
	;
	v431 = int32(0)
	goto L75
L80:
	;
	goto L81
L81:
	;
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542144, 0, 8)))
	v429 = base.B2i32(base.Ui64(v425) < base.Ui64(l1*base.I64_extend_i32_u(v400)))
	goto L76
L82:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))))
	if v432&int32(1) != 0 {
		v455 = v372
		goto L72
	} else {
		goto L83
	}
L83:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 112, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+v377)), 0, 4)))
	switch v438 - int32(2) {
	case 0, 3:
		v455 = v372
		goto L72
	default:
		goto L84
	}
L84:
	;
	v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 152, 8))) = v441 & base.I64_rotl(int64(-2), v375)
	v446 = int32(1)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 308, 4))) = v448 | v446
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v453 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 550, 1))) = uint8(v453)
	v455 = v446
	goto L72
L85:
	;
	goto L71
}
func F__ZN9ha_myisam8positionEPKh(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v143 int32
	_ = v143
	var v147 int64
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 224, 8)))
	switch v4 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v6)
	case 1:
		v158 = base.I32_wrap_i64(v6)
		v159 = int32(8)
		v165 = v158<<(uint(v159)%32) | int32(base.Ui32(v158&int32(65280))>>(uint(v159)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v165)
	case 2:
		v147 = int64(base.Ui64(v6) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v147)
		v149 = base.I32_wrap_i64(v6)
		v150 = int32(8)
		v156 = v149<<(uint(v150)%32) | int32(base.Ui32(v149&int32(65280))>>(uint(v150)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1, 2))) = uint16(v156)
	case 3:
		v129 = base.I32_wrap_i64(v6)
		v143 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v129) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v129)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v129)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v129)
		base.Simd_p_v128_store32_lane(m, v3, v143, v143, __sv1, __sv1__h)
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v6)
		v113 = base.I32_wrap_i64(v6)
		v126 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v6) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v113)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v113)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v113)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v126, v126, __sv5, __sv5__h)
	case 5:
		v79 = base.I32_wrap_i64(v6)
		v80 = int32(8)
		v86 = v79<<(uint(v80)%32) | int32(base.Ui32(v79&int32(65280))>>(uint(v80)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 2))) = uint16(v86)
		v105 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v6) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v6)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v79)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v79)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v105, v105, __sv9, __sv9__h)
	case 6:
		v47 = int64(base.Ui64(v6) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v47)
		v49 = base.I32_wrap_i64(v6)
		v50 = int32(8)
		v56 = v49<<(uint(v50)%32) | int32(base.Ui32(v49&int32(65280))>>(uint(v50)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 5, 2))) = uint16(v56)
		v76 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v6) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v6)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v6)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v49)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v76, v76, __sv13, __sv13__h)
	case 7:
		v28 = base.I32_wrap_i64(v6)
		v43 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v6) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v6)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v6)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v6)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v28)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v28)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v28)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v28)
		base.Simd_p_v128_store64_lane(m, v3, v43, v43, __sv17, __sv17__h)
	default:
	}
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 308, 4))) = v170 | int32(2)
	return
}
func F__ZN9ha_myisam8rnd_initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if l1 != 0 {
		v5 = int32(0)
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v7 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 436, 4))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 312, 4))) = int32(-1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 232, 8))) = v7
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 300, 1))))
		if v11&int32(16) == v5 {
			v30 = v5
			return v30
		} else {
			v19 = F_my_b_flush_io_cache(m, v4+int32(376), int32(1))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v19 == int32(0) {
					v30 = v5
				} else {
					v25 = m.G1
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(368))), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					v30 = v29
				}
				return v30
			}
		}
	} else {
		v32 = F_mi_reset(m, v4)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			return v32
		}
	}
}

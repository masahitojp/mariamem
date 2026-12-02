package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19TABLE_STATISTICS_CBD2Ev(m *base.Module, l0 int32) int32 {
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
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	v15 = v10
	goto L4
L2:
	;
	goto L3
L3:
	;
	goto L12
L4:
	;
	v21 = v15 + int32(32)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	m.T0[v24].(func(*base.Module, int32))(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(0)
	v32 = v15 + int32(40)
	if base.Ui32(v32) < base.Ui32(v10+v9*int32(40)) {
		v15 = v32
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L8
L11:
	;
	goto L5
L12:
	;
	F_free_root(m, l0+int32(4), int32(0))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	return l0
L14:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L9
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN19Table_map_log_event17write_data_headerEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = uint32(v10)
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 2))) = uint16(v12)
	v15 = int64(base.Ui64(v10) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 2))) = uint16(v15)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v19 = int32(8)
		v22 = F_crc32_z(m, v18, v8+v19, v19)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v22
	} else {
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v25 = int32(1)
	v27 = l1 + v24>>(uint(v25)%32)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v29 = int32(8)
	if v24&v25 != 0 {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v28)), 0, 4)))
		v37 = v36
	} else {
		v37 = v28
	}
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, v27, v8+v29, v29)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(16)
		return base.B2i32(v38 != int32(0))
	}
}
func F__ZN19Table_map_log_event6get_dbEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 4)))
	return v2
}
func F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v58 int64
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v154 int64
	_ = v154
	var v157 int64
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var __phi182 int32
	_ = __phi182
	var v184 int32
	_ = v184
	var __phi184 int32
	_ = __phi184
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var __phi232 int32
	_ = __phi232
	var v234 int32
	_ = v234
	var __phi234 int32
	_ = __phi234
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v242 int64
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var __phi282 int32
	_ = __phi282
	var v284 int32
	_ = v284
	var __phi284 int32
	_ = __phi284
	var v286 int32
	_ = v286
	var v287 int64
	_ = v287
	var v289 int64
	_ = v289
	var v292 int64
	_ = v292
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var __phi332 int32
	_ = __phi332
	var v334 int32
	_ = v334
	var __phi334 int32
	_ = __phi334
	var v336 int32
	_ = v336
	var v337 int64
	_ = v337
	var v339 int64
	_ = v339
	var v342 int64
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var __phi382 int32
	_ = __phi382
	var v384 int32
	_ = v384
	var __phi384 int32
	_ = __phi384
	var v386 int32
	_ = v386
	var v387 int64
	_ = v387
	var v389 int64
	_ = v389
	var v392 int64
	_ = v392
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v436 int32
	_ = v436
	var __phi436 int32
	_ = __phi436
	var v438 int32
	_ = v438
	var __phi438 int32
	_ = __phi438
	var v440 int32
	_ = v440
	var v441 int64
	_ = v441
	var v443 int64
	_ = v443
	var v446 int64
	_ = v446
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v483 int32
	_ = v483
	var v484 int64
	_ = v484
	var v486 int64
	_ = v486
	var v489 int64
	_ = v489
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l2 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v507
L2:
	;
	v476 = v176
	goto L114
L3:
	;
	if v7 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	if v7 != 0 {
		goto L48
	} else {
		goto L49
	}
L6:
	;
	v13 = v7
	goto L9
L7:
	;
	goto L8
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v44 != 0 {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 8)))
	v20 = int64(32)
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v17, base.I32_wrap_i64(v18), base.I32_wrap_i64(int64(base.Ui64(v18)>>(uint(v20)%64))), base.I32_wrap_i64(v23), base.I32_wrap_i64(int64(base.Ui64(v23)>>(uint(v20)%64))), int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	if v31 == int32(0) {
		v507 = v13
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if v37 != 0 {
		v13 = v37
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	v48 = v44
	goto L18
L16:
	;
	goto L17
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v77 != 0 {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 8)))
	v55 = int64(32)
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 108, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v52, base.I32_wrap_i64(v53), base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(v55)%64))), base.I32_wrap_i64(v58), base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(v55)%64))), int32(0))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L11
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	if v66 == int32(0) {
		v507 = v48
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	if v70 != 0 {
		v48 = v70
		goto L18
	} else {
		goto L22
	}
L22:
	;
	goto L19
L23:
	;
	v81 = v77
	goto L26
L24:
	;
	goto L25
L25:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v110 != 0 {
		goto L31
	} else {
		goto L32
	}
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 8)))
	v88 = int64(32)
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 108, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v85, base.I32_wrap_i64(v86), base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(v88)%64))), base.I32_wrap_i64(v91), base.I32_wrap_i64(int64(base.Ui64(v91)>>(uint(v88)%64))), int32(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L11
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	if v99 == int32(0) {
		v507 = v81
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	if v103 != 0 {
		v81 = v103
		goto L26
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	v114 = v110
	goto L34
L32:
	;
	goto L33
L33:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v143 != 0 {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 20, 8)))
	v121 = int64(32)
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 108, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v118, base.I32_wrap_i64(v119), base.I32_wrap_i64(int64(base.Ui64(v119)>>(uint(v121)%64))), base.I32_wrap_i64(v124), base.I32_wrap_i64(int64(base.Ui64(v124)>>(uint(v121)%64))), int32(0))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L11
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	if v132 == int32(0) {
		v507 = v114
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
	if v136 != 0 {
		v114 = v136
		goto L34
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	v147 = v143
	goto L42
L40:
	;
	goto L41
L41:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v176 != 0 {
		goto L2
	} else {
		goto L47
	}
L42:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 8)))
	v154 = int64(32)
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 108, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v151, base.I32_wrap_i64(v152), base.I32_wrap_i64(int64(base.Ui64(v152)>>(uint(v154)%64))), base.I32_wrap_i64(v157), base.I32_wrap_i64(int64(base.Ui64(v157)>>(uint(v154)%64))), int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L11
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	if v165 == int32(0) {
		v507 = v147
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4)))
	if v169 != 0 {
		v147 = v169
		goto L42
	} else {
		goto L46
	}
L46:
	;
	goto L43
L47:
	;
	return int32(0)
L48:
	;
	__phi182 = v7
	__phi184 = l0
	v182 = __phi182
	v184 = __phi184
	goto L51
L49:
	;
	goto L50
L50:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v226 != 0 {
		goto L59
	} else {
		goto L60
	}
L51:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 20, 8)))
	v189 = int64(32)
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 108, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v186, base.I32_wrap_i64(v187), base.I32_wrap_i64(int64(base.Ui64(v187)>>(uint(v189)%64))), base.I32_wrap_i64(v192), base.I32_wrap_i64(int64(base.Ui64(v192)>>(uint(v189)%64))), int32(0))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L11
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	if v200 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4))) = v204
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v207 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v206 - v207
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 160, 1))))
	if v210 == v207 {
		v507 = v182
		goto L1
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
	if v219 != 0 {
		__phi182 = v219
		__phi184 = v182 + int32(8)
		v182 = __phi182
		v184 = __phi184
		goto L51
	} else {
		goto L58
	}
L57:
	;
	v214 = v210 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 160, 1))) = uint8(v214)
	goto L56
L58:
	;
	goto L52
L59:
	;
	__phi232 = v226
	__phi234 = l0 + int32(4)
	v232 = __phi232
	v234 = __phi234
	goto L62
L60:
	;
	goto L61
L61:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v276 != 0 {
		goto L70
	} else {
		goto L71
	}
L62:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 8)))
	v239 = int64(32)
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 108, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v236, base.I32_wrap_i64(v237), base.I32_wrap_i64(int64(base.Ui64(v237)>>(uint(v239)%64))), base.I32_wrap_i64(v242), base.I32_wrap_i64(int64(base.Ui64(v242)>>(uint(v239)%64))), int32(0))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L11
	} else {
		goto L64
	}
L63:
	;
	goto L61
L64:
	;
	if v250 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v257 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v256 - v257
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 160, 1))))
	if v260 == v257 {
		v507 = v232
		goto L1
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	if v269 != 0 {
		__phi232 = v269
		__phi234 = v232 + int32(8)
		v232 = __phi232
		v234 = __phi234
		goto L62
	} else {
		goto L69
	}
L68:
	;
	v264 = v260 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 160, 1))) = uint8(v264)
	goto L67
L69:
	;
	goto L63
L70:
	;
	__phi282 = v276
	__phi284 = l0 + int32(8)
	v282 = __phi282
	v284 = __phi284
	goto L73
L71:
	;
	goto L72
L72:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v326 != 0 {
		goto L81
	} else {
		goto L82
	}
L73:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 20, 8)))
	v289 = int64(32)
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 108, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
	v300 = m.T0[v299].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v286, base.I32_wrap_i64(v287), base.I32_wrap_i64(int64(base.Ui64(v287)>>(uint(v289)%64))), base.I32_wrap_i64(v292), base.I32_wrap_i64(int64(base.Ui64(v292)>>(uint(v289)%64))), int32(0))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L11
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	if v300 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4))) = v304
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v306 - int32(1)
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 160, 1))))
	if v310 == int32(2) {
		v507 = v282
		goto L1
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 12, 4)))
	if v319 != 0 {
		__phi282 = v319
		__phi284 = v282 + int32(12)
		v282 = __phi282
		v284 = __phi284
		goto L73
	} else {
		goto L80
	}
L79:
	;
	v314 = v310 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 160, 1))) = uint8(v314)
	goto L78
L80:
	;
	goto L74
L81:
	;
	__phi332 = v326
	__phi334 = l0 + int32(12)
	v332 = __phi332
	v334 = __phi334
	goto L84
L82:
	;
	goto L83
L83:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v376 != 0 {
		goto L92
	} else {
		goto L93
	}
L84:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 20, 8)))
	v339 = int64(32)
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 108, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
	v350 = m.T0[v349].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v336, base.I32_wrap_i64(v337), base.I32_wrap_i64(int64(base.Ui64(v337)>>(uint(v339)%64))), base.I32_wrap_i64(v342), base.I32_wrap_i64(int64(base.Ui64(v342)>>(uint(v339)%64))), int32(0))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L11
	} else {
		goto L86
	}
L85:
	;
	goto L83
L86:
	;
	if v350 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = v354
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v356 - int32(1)
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 160, 1))))
	if v360 == int32(2) {
		v507 = v332
		goto L1
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 12, 4)))
	if v369 != 0 {
		__phi332 = v369
		__phi334 = v332 + int32(12)
		v332 = __phi332
		v334 = __phi334
		goto L84
	} else {
		goto L91
	}
L90:
	;
	v364 = v360 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 160, 1))) = uint8(v364)
	goto L89
L91:
	;
	goto L85
L92:
	;
	__phi382 = v376
	__phi384 = l0 + int32(16)
	v382 = __phi382
	v384 = __phi384
	goto L95
L93:
	;
	goto L94
L94:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v426 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L95:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 20, 8)))
	v389 = int64(32)
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 108, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 4, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v386, base.I32_wrap_i64(v387), base.I32_wrap_i64(int64(base.Ui64(v387)>>(uint(v389)%64))), base.I32_wrap_i64(v392), base.I32_wrap_i64(int64(base.Ui64(v392)>>(uint(v389)%64))), int32(0))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L11
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	if v400 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v404
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v406 - int32(1)
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 160, 1))))
	if v410 == int32(4) {
		v507 = v382
		goto L1
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 16, 4)))
	if v419 != 0 {
		__phi382 = v419
		__phi384 = v382 + int32(16)
		v382 = __phi382
		v384 = __phi384
		goto L95
	} else {
		goto L102
	}
L101:
	;
	v414 = v410 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 160, 1))) = uint8(v414)
	goto L100
L102:
	;
	goto L96
L103:
	;
	return int32(0)
L104:
	;
	goto L105
L105:
	;
	__phi436 = v426
	__phi438 = l0 + int32(20)
	v436 = __phi436
	v438 = __phi438
	goto L106
L106:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 20, 8)))
	v443 = int64(32)
	v446 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 108, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 4, 4)))
	v454 = m.T0[v453].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v440, base.I32_wrap_i64(v441), base.I32_wrap_i64(int64(base.Ui64(v441)>>(uint(v443)%64))), base.I32_wrap_i64(v446), base.I32_wrap_i64(int64(base.Ui64(v446)>>(uint(v443)%64))), int32(0))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L11
	} else {
		goto L108
	}
L107:
	;
	return int32(0)
L108:
	;
	if v454 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = v458
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v460 - int32(1)
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 160, 1))))
	if v464 == int32(4) {
		v507 = v436
		goto L1
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4)))
	if v473 != 0 {
		__phi436 = v473
		__phi438 = v436 + int32(16)
		v436 = __phi436
		v438 = __phi438
		goto L106
	} else {
		goto L113
	}
L112:
	;
	v468 = v464 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 160, 1))) = uint8(v468)
	goto L111
L113:
	;
	goto L107
L114:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 20, 8)))
	v486 = int64(32)
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 108, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4)))
	v497 = m.T0[v496].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v483, base.I32_wrap_i64(v484), base.I32_wrap_i64(int64(base.Ui64(v484)>>(uint(v486)%64))), base.I32_wrap_i64(v489), base.I32_wrap_i64(int64(base.Ui64(v489)>>(uint(v486)%64))), int32(0))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L11
	} else {
		goto L116
	}
L115:
	;
	v507 = int32(0)
	goto L1
L116:
	;
	if v497 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	return v476
L118:
	;
	goto L119
L119:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 16, 4)))
	if v503 != 0 {
		v476 = v503
		goto L114
	} else {
		goto L120
	}
L120:
	;
	goto L115
}
func F__ZN19Table_triggers_listD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v199 int32
	_ = v199
	v6 = m.G0
	goto L1
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v7 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L85
	} else {
		goto L86
	}
L4:
	;
	v9 = v7
	goto L7
L5:
	;
	goto L6
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v28 != 0 {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 1))))
	if v14&(int32(0)-v14) == int32(4) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	F__ZN7sp_head7destroyEPS_(m, v20)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v13 != 0 {
		v9 = v13
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	goto L8
L14:
	;
	v30 = v28
	goto L17
L15:
	;
	goto L16
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v49 != 0 {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 160, 1))))
	if v35&(int32(0)-v35) == int32(4) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	F__ZN7sp_head7destroyEPS_(m, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L3
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if v34 != 0 {
		v30 = v34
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
	v51 = v49
	goto L27
L25:
	;
	goto L26
L26:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v70 != 0 {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 160, 1))))
	if v56&(int32(0)-v56) == int32(2) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	F__ZN7sp_head7destroyEPS_(m, v62)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if v55 != 0 {
		v51 = v55
		goto L27
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	goto L28
L34:
	;
	v72 = v70
	goto L37
L35:
	;
	goto L36
L36:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v91 != 0 {
		goto L44
	} else {
		goto L45
	}
L37:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 160, 1))))
	if v77&(int32(0)-v77) == int32(2) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	F__ZN7sp_head7destroyEPS_(m, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L3
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	if v76 != 0 {
		v72 = v76
		goto L37
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	goto L38
L44:
	;
	v93 = v91
	goto L47
L45:
	;
	goto L46
L46:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v112 != 0 {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 160, 1))))
	if v98&(int32(0)-v98) == int32(1) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	F__ZN7sp_head7destroyEPS_(m, v104)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L3
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v97 != 0 {
		v93 = v97
		goto L47
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	goto L48
L54:
	;
	v114 = v112
	goto L57
L55:
	;
	goto L56
L56:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v133 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L57:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 160, 1))))
	if v119&(int32(0)-v119) == int32(1) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L56
L59:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	F__ZN7sp_head7destroyEPS_(m, v125)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L3
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	if v118 != 0 {
		v114 = v118
		goto L57
	} else {
		goto L63
	}
L62:
	;
	goto L61
L63:
	;
	goto L58
L64:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v164 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L65:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v136 == int32(0) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v142 = v136
	v143 = v133 + int32(4)
	goto L67
L67:
	;
	goto L69
L68:
	;
	goto L64
L69:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 372, 4)))
	m.T0[v147].(func(*base.Module, int32))(m, v142)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v156 != 0 {
		v142 = v156
		v143 = v143 + int32(4)
		goto L67
	} else {
		goto L74
	}
L71:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L3
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	goto L68
L75:
	;
	return
L76:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v167 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v173 = v167
	v174 = v164 + int32(4)
	goto L78
L78:
	;
	goto L80
L79:
	;
	goto L75
L80:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
	m.T0[v178].(func(*base.Module, int32))(m, v173)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	if v181 != 0 {
		v173 = v181
		v174 = v174 + int32(4)
		goto L78
	} else {
		goto L84
	}
L82:
	;
	goto L3
L83:
	;
	goto L81
L84:
	;
	goto L79
L85:
	;
	return
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

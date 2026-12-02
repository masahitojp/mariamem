package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	v9 = m.G0
	v11 = v9 - int32(560)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l3, v13, v13+v14, l2, v11+int32(548))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4))) = v13
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4)))
		if v25 == int32(0) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 4)))
			if v28 == v29-v13 {
				v79 = int32(0)
				m.G0 = v11 + int32(560)
				return v79
			} else {
				v32 = int32(1)
				if l4 != 0 {
					v79 = v32
					m.G0 = v11 + int32(560)
					return v79
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v36 = v11 + int32(24)
					v38 = int32(512)
					base.MemoryFill(m, v36, int32(0), v38)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v34
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(16058220)
					v46 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v36, v38, v33, v34, l3)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if l1 != 0 {
							v48 = m.G1
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2516, 4)))
							v53 = int32(1000)
							v56 = base.I32_div_u_s(l1-v53, v53)
							v57 = int32(2)
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v56<<(uint(v57)%32))), 0, 4)))
							v62 = base.I32_rem_u_s(l1, v53)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v62<<(uint(v57)%32))), 0, 4)))
							v68 = v66
						} else {
							v68 = int32(8951523)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v68
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v36
						F_my_error(m, int32(1470), int32(0), v11)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							v79 = v32
							m.G0 = v11 + int32(560)
							return v79
						}
					}
				}
			}
		} else {
			v32 = int32(1)
			if l4 != 0 {
				v79 = v32
				m.G0 = v11 + int32(560)
				return v79
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v36 = v11 + int32(24)
				v38 = int32(512)
				base.MemoryFill(m, v36, int32(0), v38)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(16058220)
				v46 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v36, v38, v33, v34, l3)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					if l1 != 0 {
						v48 = m.G1
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2516, 4)))
						v53 = int32(1000)
						v56 = base.I32_div_u_s(l1-v53, v53)
						v57 = int32(2)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v56<<(uint(v57)%32))), 0, 4)))
						v62 = base.I32_rem_u_s(l1, v53)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v62<<(uint(v57)%32))), 0, 4)))
						v68 = v66
					} else {
						v68 = int32(8951523)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v68
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v36
					F_my_error(m, int32(1470), int32(0), v11)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						v79 = v32
						m.G0 = v11 + int32(560)
						return v79
					}
				}
			}
		}
	}
}
func F__Z24ddl_log_execute_recoveryv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int64
	_ = v241
	var v243 int64
	_ = v243
	var v250 int64
	_ = v250
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	v1 = int32(0)
	v4, v4__h = 0x0, 0x0
	v11 = m.G0
	v13 = v11 - int32(1200)
	m.G0 = v13
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498802, 0, 1))))
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498788, 0, 4)))
	if v62 == int32(0) {
		v446 = v1
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498803, 0, 1))))
	if v18&int32(1) != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27399940, 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126852, 0, 4)))
	v29 = F_fn_format(m, v13+int32(672), v24, v26, int32(8596534), int32(2))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27399940, 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126852, 0, 4)))
	v41 = F_fn_format(m, v13+int32(160), v36, v38, int32(8596509), int32(2))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v48 = F_my_copy(m, v13+int32(672), v13+int32(160), int32(16))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v50 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1199, 1))) = uint8(v50)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v59 = F_my_pwrite(m, v53, v13+int32(1199), v50, int64(8), int32(20))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L1
L9:
	;
	m.G0 = v13 + int32(1200)
	return v446
L10:
	;
	goto L11
L11:
	;
	v67 = F_my_malloc(m, int32(16552), int32(4120))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v67 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L4
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v446 = int32(1)
	goto L9
L17:
	;
	goto L18
L18:
	;
	goto L19
L19:
	;
	v80 = F__ZN3THDC2Eybb(m, v67, int64(0), int32(0))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v95 = m.G1
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(372))), 0, 4)))
	goto L28
L21:
	;
	v82 = int32(m.ExcTag)
	v83 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	goto L23
L22:
	;
	goto L20
L23:
	;
	F_my_free(m, v67)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	{
		m.ExcTag = uint32(v82)
		m.ExcVals[0] = uint64(v83)
		m.ExcPending = 1
	}
	goto L4
L25:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	F__Z15set_current_thdP3THD(m, v80)
	mBase = m.M
	v102 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7396, 4))) = v102
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 120, 8))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7396, 4)))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 10320, 8)))
	if v107 == int64(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	F__ZN3THD4initEv(m, v80)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L4
	} else {
		goto L37
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 10328, 4))) = int32(0)
	v117 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 10308, 4))) = v117
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	F_my_get_stack_bounds(m, v80+int32(5428), v114+int32(108), v124)
	mBase = m.M
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 576, 4)))
	if v126 != 0 {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 10320, 8))) = v110
	v114 = v106
	goto L30
L32:
	;
	goto L33
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 128, 8))) = v107
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7396, 4)))
	v114 = v113
	goto L30
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 660, 4))) = v80
	goto L36
L35:
	;
	goto L36
L36:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7396, 4)))
	F_thr_lock_info_init(m, v80+int32(5192), v130)
	mBase = m.M
	goto L29
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 68, 4))) = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 64, 4))) = int32(8410180)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 72, 4))) = v139
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 7541, 1))) = uint8(base.B2i32(base.Ui32(int32(2)) < base.Ui32(v142)))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
	if v147 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v151 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v151)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
	F_my_free(m, v154)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L4
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v158, v158__h = 0x0, 0x0
	base.Simd_p_v128_store(m, int32(27498436), int32(0), v158, v158__h)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))))
	if v162 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))) = uint8(v166)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
	F_my_free(m, v169)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L4
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	base.Simd_p_v128_store(m, int32(27498460), int32(0), v4, v4__h)
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498500, 0, 1))))
	if v176 == int32(1) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L44
L46:
	;
	v180 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498500, 0, 1))) = uint8(v180)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498484, 0, 4)))
	F_my_free(m, v183)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L4
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	base.Simd_p_v128_store(m, int32(27498484), int32(0), v4, v4__h)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498524, 0, 1))))
	if v190 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L48
L50:
	;
	v194 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498524, 0, 1))) = uint8(v194)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498508, 0, 4)))
	F_my_free(m, v197)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L4
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v201 = int32(0)
	base.Simd_p_v128_store(m, int32(27498508), v201, v4, v4__h)
	v203 = int32(18629072)
	v204 = F_strlen(m, v203)
	mBase = m.M
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2484, 4)))
	v207 = v80 + int32(5216)
	v208 = F___pthread_mutex_lock(m, v207)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 72, 4))) = v205
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 68, 4))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 64, 4))) = v203
	v213 = F___pthread_mutex_unlock(m, v207)
	mBase = m.M
	v215 = F___pthread_mutex_lock(m, int32(27498744))
	mBase = m.M
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498788, 0, 4)))
	if v218 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L52
L54:
	;
	v221 = int32(1)
	v224 = v1
	v225 = v201
	goto L57
L55:
	;
	v342 = v1
	v343 = v201
	goto L56
L56:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
	if v349 == int32(1) {
		goto L90
	} else {
		goto L91
	}
L57:
	;
	v232 = F__ZL18read_ddl_log_entryjP16st_ddl_log_entry(m, v221, v13+int32(40))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L4
	} else {
		goto L60
	}
L58:
	;
	v342 = v329
	v343 = v330
	goto L56
L59:
	;
	v334 = v221 + int32(1)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498788, 0, 4)))
	if base.Ui32(v334) <= base.Ui32(v336) {
		v221 = v334
		v224 = v329
		v225 = v330
		goto L57
	} else {
		goto L89
	}
L60:
	;
	if v232 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v329 = int32(-1)
	v330 = v225
	goto L59
L62:
	;
	goto L63
L63:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
	if v235 != int32(1) {
		v329 = v224
		v330 = v225
		goto L59
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498728, 0, 4))) = v221
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27498736, 0, 8))) = v241
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8)))
	if v243&int64(252) != int64(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v329 = int32(-1)
	v330 = v225
	goto L59
L66:
	;
	goto L67
L67:
	;
	v250 = v243 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8))) = v250
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 672, 8))) = v250
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
	v265 = F_my_pwrite(m, v254, v13+int32(672), int32(8), base.I64_extend_i32_u(v259*v221+int32(34)), int32(20))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L4
	} else {
		goto L68
	}
L68:
	;
	if v265 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v272 = F_my_sync(m, v270, int32(16))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L4
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	if v250&int64(4) != int64(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L71
L73:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v221
	F__Z15sql_print_errorPKcz(m, int32(8494105), v13+int32(16))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L4
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v288 = base.I32_wrap_i64(int64(base.Ui64(v250) >> (uint(int64(8)) % 64)))
	if v288 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v329 = int32(-1)
	v330 = v225
	goto L59
L77:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 4)))
	F__ZL29ddl_log_execute_entry_no_lockP3THDj(m, v80, v324)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L4
	} else {
		goto L88
	}
L78:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
	v301 = F_my_pread(m, v292, v13+int32(672), int32(1), base.I64_extend_i32_u(v297*v288), int32(20))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L4
	} else {
		goto L79
	}
L79:
	;
	if v301 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 672, 1))))
	if v305 != int32(1) {
		goto L77
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v308 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 672, 1))) = uint8(v308)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
	v321 = F_my_pwrite(m, v312, v13+int32(672), int32(1), base.I64_extend_i32_u(v317*v221), int32(20))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L4
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	if v321 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v323 = int32(-1)
	goto L87
L86:
	;
	v323 = v224
	goto L87
L87:
	;
	v329 = v323
	v330 = v225
	goto L59
L88:
	;
	v329 = v224
	v330 = v225 + int32(1)
	goto L59
L89:
	;
	goto L58
L90:
	;
	v353 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v353)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
	F_my_free(m, v356)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L4
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	base.Simd_p_v128_store(m, int32(27498436), int32(0), v4, v4__h)
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))))
	if v363 == int32(1) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L92
L94:
	;
	v367 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))) = uint8(v367)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
	F_my_free(m, v370)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L4
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	base.Simd_p_v128_store(m, int32(27498460), int32(0), v4, v4__h)
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498500, 0, 1))))
	if v377 == int32(1) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L96
L98:
	;
	v381 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498500, 0, 1))) = uint8(v381)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498484, 0, 4)))
	F_my_free(m, v384)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L4
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	base.Simd_p_v128_store(m, int32(27498484), int32(0), v4, v4__h)
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498524, 0, 1))))
	if v391 == int32(1) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L100
L102:
	;
	v395 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498524, 0, 1))) = uint8(v395)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498508, 0, 4)))
	F_my_free(m, v398)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L4
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v402 = int32(0)
	base.Simd_p_v128_store(m, int32(27498508), v402, v4, v4__h)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	if v402 <= v405 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L104
L106:
	;
	v409 = F_my_close(m, v405, int32(16))
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L4
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v415 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498801, 0, 1))) = uint8(v415)
	v418 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	v419 = F___pthread_mutex_lock(m, v207)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 72, 4))) = int32(18519724)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 64, 8))) = int64(0)
	v424 = F___pthread_mutex_unlock(m, v207)
	mBase = m.M
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 4, 4)))
	m.T0[v426].(func(*base.Module, int32))(m, v80)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L4
	} else {
		goto L110
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4))) = int32(-1)
	goto L108
L110:
	;
	v429 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429+int32(372))), 0, 4))) = v98
	goto L111
L111:
	;
	v433 = F__ZL14create_ddl_logv(m)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L4
	} else {
		goto L112
	}
L112:
	;
	if v343 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v343
	F__Z21sql_print_informationPKcz(m, int32(8493999), v13)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L4
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	if v433 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L115
L117:
	;
	v440 = int32(1)
	goto L119
L118:
	;
	v440 = v342
	goto L119
L119:
	;
	v441 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+int32(372))), 0, 4))) = v98
	goto L120
L120:
	;
	v446 = v440
	goto L9
}
func F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	v4 = F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m, l0, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v47
L2:
	;
	return int32(0)
L3:
	;
	if v4 != 0 {
		v47 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 808, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v10 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	goto L8
L8:
	;
	v17 = v10 + int32(132)
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 1))))
	if v18 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v22 = v21
	goto L11
L10:
	;
	v22 = v17
	goto L11
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v24 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	goto L14
L14:
	;
	v29 = v23
	v31 = v24
	goto L15
L15:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 284, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v31)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	if v34 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v38 = F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m, v31, l1)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L2
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v42 != 0 {
		v29 = v41
		v31 = v42
		goto L15
	} else {
		goto L23
	}
L21:
	;
	if v38 != 0 {
		v47 = v38
		goto L1
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	goto L16
}
func F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	v6 = F___wrap_calloc(m, int32(1), int32(56))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = l1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v12 == int32(0) {
			if v11 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576574), int32(8701920), int32(67))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v6
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
				return v6
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
			return v6
		}
	}
}
func F__Z24innodb_decryption_failedP3THDP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v11 | int32(8388608)
	if l0 == int32(0) {
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
		v21 = v20
	} else {
		v21 = l0
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v23 = int32(47)
	v24 = F___strchrnul(m, v22, v23)
	mBase = m.M
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v26 == v23 {
		v30 = v24
	} else {
		v30 = int32(0)
	}
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v22
	if v30 != 0 {
		v42 = v30 - v22
	} else {
		v42 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v42
	v45 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v42 + v22 + v45
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v21, v45, int32(192), int32(8852498), v9)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		return int32(0)
	} else {
		m.G0 = v9 + int32(32)
		return int32(63)
	}
}
func F__Z24que_graph_free_recursivePv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int64
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v342 int64
	_ = v342
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v430 int64
	_ = v430
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v451 int64
	_ = v451
	var v454 int32
	_ = v454
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	v6 = m.G0
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 8, 4)))
	if v399 != 0 {
		goto L158
	} else {
		goto L159
	}
L2:
	;
	return
L3:
	;
	v9 = l0
	goto L12
L4:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
	F__Z24que_graph_free_recursivePv(m, v327)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L24
	} else {
		goto L134
	}
L5:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	F__Z24que_graph_free_recursivePv(m, v306)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L24
	} else {
		goto L126
	}
L6:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	F__Z24que_graph_free_recursivePv(m, v288)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L24
	} else {
		goto L119
	}
L7:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	if v275 == int32(0) {
		goto L2
	} else {
		goto L114
	}
L8:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	if v230 != 0 {
		goto L95
	} else {
		goto L96
	}
L9:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	if v217 == int32(0) {
		goto L2
	} else {
		goto L90
	}
L10:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	if v204 == int32(0) {
		goto L2
	} else {
		goto L85
	}
L11:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
	if v191 == int32(0) {
		goto L2
	} else {
		goto L80
	}
L12:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	switch v14 - int32(1) {
	case 0, 10, 11, 17, 18, 22, 23, 24, 27, 28, 31:
		goto L2
	case 1:
		goto L16
	case 2, 4, 6, 15, 16, 19, 20, 21, 25, 26, 30:
		goto L14
	case 3:
		goto L4
	case 5:
		goto L17
	case 7:
		goto L19
	case 8:
		goto L15
	case 9:
		goto L18
	case 12:
		goto L1
	case 13:
		goto L5
	case 14:
		goto L6
	case 29:
		goto L9
	default:
		goto L20
	}
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704776), int32(357))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L24
	} else {
		goto L79
	}
L14:
	;
	goto L13
L15:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
	if v185 != 0 {
		v9 = v185
		goto L12
	} else {
		goto L78
	}
L16:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	F__Z24que_graph_free_recursivePv(m, v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L24
	} else {
		goto L61
	}
L17:
	;
	v42 = int32(0)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
	if v43 == v42 {
		goto L32
	} else {
		goto L33
	}
L18:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 228, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	if v31 == int32(0) {
		goto L2
	} else {
		goto L27
	}
L19:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L21
	}
L20:
	;
	switch v14 - int32(1044) {
	case 0:
		goto L7
	case 1:
		goto L8
	case 2:
		goto L10
	default:
		goto L14
	case 7:
		goto L11
	}
L21:
	;
	v22 = v19
	goto L22
L22:
	;
	F__Z24que_graph_free_recursivePv(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L2
L24:
	;
	return
L25:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 4)))
	if v29 != 0 {
		v22 = v29
		goto L22
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	v34 = v31
	goto L28
L28:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v30, v34)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L24
	} else {
		goto L30
	}
L29:
	;
	goto L2
L30:
	;
	if v39 != 0 {
		v34 = v39
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	return
L33:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
	if v46 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v52 = v42
	goto L35
L35:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
	v57 = v54 + v52*int32(336)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 100, 4)))
	if v58 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L32
L37:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 4)))
	if v71 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	F_dlfree(m, v58)
	mBase = m.M
	goto L37
L39:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v62 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v66 = F_malloc_usable_size(m, v58)
	mBase = m.M
	v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
	goto L38
L41:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v71, int32(1))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L24
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v75 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 56, 4))) = v75
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 96, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 88, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v75
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 316, 4)))
	if v87 == v75 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L43
L45:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 264, 4)))
	if v100 != 0 {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	F_dlfree(m, v87)
	mBase = m.M
	goto L45
L47:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v91 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v95 = F_malloc_usable_size(m, v87)
	mBase = m.M
	v98 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v95))
	goto L46
L49:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v100, int32(1))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L24
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v104 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 272, 4))) = v104
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 264, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 312, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 304, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 236, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 228, 4))) = v104
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 328, 4)))
	if v116 == v104 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L51
L53:
	;
	v136 = v52 + int32(1)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
	if base.Ui32(v136) < base.Ui32(v137) {
		v52 = v136
		goto L35
	} else {
		goto L60
	}
L54:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
	if v119 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v124 = v119
	goto L56
L56:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v116, v124)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L24
	} else {
		goto L58
	}
L57:
	;
	goto L53
L58:
	;
	if v127 != 0 {
		v124 = v127
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	goto L36
L61:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
	if v148 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v150 = v148
	goto L65
L63:
	;
	goto L64
L64:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
	if v168 == int32(0) {
		goto L2
	} else {
		goto L73
	}
L65:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4)))
	goto L67
L66:
	;
	goto L64
L67:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v147, v150)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v154 != 0 {
		v150 = v154
		goto L65
	} else {
		goto L72
	}
L69:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L24
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	goto L66
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v168
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
	if v168 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	return
L75:
	;
	F_dlfree(m, v168)
	mBase = m.M
	goto L74
L76:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v176 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v180 = F_malloc_usable_size(m, v168)
	mBase = m.M
	v183 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v180))
	goto L75
L78:
	;
	goto L2
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L80:
	;
	v194 = v191
	goto L81
L81:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(8))), 0, 4)))
	F__Z24que_graph_free_recursivePv(m, v194)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L24
	} else {
		goto L83
	}
L82:
	;
	goto L2
L83:
	;
	if v201 != 0 {
		v194 = v201
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	v207 = v204
	goto L86
L86:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(8))), 0, 4)))
	F__Z24que_graph_free_recursivePv(m, v207)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L24
	} else {
		goto L88
	}
L87:
	;
	goto L2
L88:
	;
	if v214 != 0 {
		v207 = v214
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v220 = v217
	goto L91
L91:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(8))), 0, 4)))
	F__Z24que_graph_free_recursivePv(m, v220)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L24
	} else {
		goto L93
	}
L92:
	;
	goto L2
L93:
	;
	if v227 != 0 {
		v220 = v227
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v232 = v230
	goto L98
L96:
	;
	goto L97
L97:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v246 != 0 {
		goto L102
	} else {
		goto L103
	}
L98:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+int32(8))), 0, 4)))
	F__Z24que_graph_free_recursivePv(m, v232)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L24
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	if v238 != 0 {
		v232 = v238
		goto L98
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	v248 = v246
	goto L105
L103:
	;
	goto L104
L104:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	if v262 == int32(0) {
		goto L2
	} else {
		goto L109
	}
L105:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(8))), 0, 4)))
	F__Z24que_graph_free_recursivePv(m, v248)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L24
	} else {
		goto L107
	}
L106:
	;
	goto L104
L107:
	;
	if v254 != 0 {
		v248 = v254
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v265 = v262
	goto L110
L110:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(8))), 0, 4)))
	F__Z24que_graph_free_recursivePv(m, v265)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L24
	} else {
		goto L112
	}
L111:
	;
	goto L2
L112:
	;
	if v272 != 0 {
		v265 = v272
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v278 = v275
	goto L115
L115:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+int32(8))), 0, 4)))
	F__Z24que_graph_free_recursivePv(m, v278)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L24
	} else {
		goto L117
	}
L116:
	;
	goto L2
L117:
	;
	if v285 != 0 {
		v278 = v285
		goto L115
	} else {
		goto L118
	}
L118:
	;
	goto L116
L119:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	F__Z24que_graph_free_recursivePv(m, v291)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L24
	} else {
		goto L120
	}
L120:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 8, 4)))
	if v295 == int32(0) {
		goto L2
	} else {
		goto L121
	}
L121:
	;
	v298 = v295
	goto L122
L122:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v294, v298)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L24
	} else {
		goto L124
	}
L123:
	;
	goto L2
L124:
	;
	if v303 != 0 {
		v298 = v303
		goto L122
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	F__Z24que_graph_free_recursivePv(m, v309)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L24
	} else {
		goto L127
	}
L127:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	F__Z24que_graph_free_recursivePv(m, v312)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L24
	} else {
		goto L128
	}
L128:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 4)))
	if v316 == int32(0) {
		goto L2
	} else {
		goto L129
	}
L129:
	;
	v319 = v316
	goto L130
L130:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v315, v319)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L24
	} else {
		goto L132
	}
L131:
	;
	goto L2
L132:
	;
	if v324 != 0 {
		v319 = v324
		goto L130
	} else {
		goto L133
	}
L133:
	;
	goto L131
L134:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 92, 4)))
	if v331 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 92, 4))) = int32(0)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
	if v347 != 0 {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	F_dlfree(m, v331)
	mBase = m.M
	goto L135
L137:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v335 == int32(0) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v339 = F_malloc_usable_size(m, v331)
	mBase = m.M
	v342 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v339))
	goto L136
L139:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 8, 4)))
	if v348 != 0 {
		goto L142
	} else {
		goto L143
	}
L140:
	;
	goto L141
L141:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
	F__Z24que_graph_free_recursivePv(m, v369)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L24
	} else {
		goto L149
	}
L142:
	;
	v350 = v348
	goto L145
L143:
	;
	goto L144
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = int32(0)
	goto L141
L145:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v347, v350)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L24
	} else {
		goto L147
	}
L146:
	;
	goto L144
L147:
	;
	if v354 != 0 {
		v350 = v354
		goto L145
	} else {
		goto L148
	}
L148:
	;
	goto L146
L149:
	;
	v372 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = v372
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4)))
	if v374 == v372 {
		goto L2
	} else {
		goto L150
	}
L150:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 4)))
	if v377 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v379 = v377
	goto L154
L152:
	;
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = int32(0)
	return
L154:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v374, v379)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L24
	} else {
		goto L156
	}
L155:
	;
	goto L153
L156:
	;
	if v383 != 0 {
		v379 = v383
		goto L154
	} else {
		goto L157
	}
L157:
	;
	goto L155
L158:
	;
	v401 = v399
	goto L161
L159:
	;
	goto L160
L160:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 240, 4)))
	if v413 != 0 {
		goto L165
	} else {
		goto L166
	}
L161:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v398, v401)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L24
	} else {
		goto L163
	}
L162:
	;
	goto L160
L163:
	;
	if v405 != 0 {
		v401 = v405
		goto L161
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v415 = v413
	goto L168
L166:
	;
	goto L167
L167:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 4))) = int32(0)
	if v437 != 0 {
		goto L175
	} else {
		goto L176
	}
L168:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	if v415 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L169:
	;
	goto L167
L170:
	;
	if v419 != 0 {
		v415 = v419
		goto L168
	} else {
		goto L174
	}
L171:
	;
	F_dlfree(m, v415)
	mBase = m.M
	goto L170
L172:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v423 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v427 = F_malloc_usable_size(m, v415)
	mBase = m.M
	v430 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v427))
	goto L171
L174:
	;
	goto L169
L175:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 4)))
	if v437 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	goto L177
L177:
	;
	v454 = v9 + int32(208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 20, 4))) = int32(0)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 8, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 4)))
	v465 = (v461 - v462) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v465) {
		goto L183
	} else {
		goto L184
	}
L178:
	;
	goto L177
L179:
	;
	F_dlfree(m, v437)
	mBase = m.M
	goto L178
L180:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v444 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v448 = F_malloc_usable_size(m, v437)
	mBase = m.M
	v451 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v448))
	goto L179
L182:
	;
	return
L183:
	;
	v469 = v462
	goto L186
L184:
	;
	v486 = v462
	v487 = v461
	v488 = v465
	goto L185
L185:
	;
	switch v488 - int32(1) {
	case 0:
		v494 = int32(128)
		goto L190
	case 1:
		goto L191
	default:
		goto L189
	}
L186:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
	F___wrap_free(m, v473)
	mBase = m.M
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 4)))
	v477 = v475 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 4))) = v477
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 8, 4)))
	v481 = int32(2)
	v482 = (v479 - v477) >> (uint(v481) % 32)
	if base.Ui32(v481) < base.Ui32(v482) {
		v469 = v477
		goto L186
	} else {
		goto L188
	}
L187:
	;
	v486 = v477
	v487 = v479
	v488 = v482
	goto L185
L188:
	;
	goto L187
L189:
	;
	if v486 == v487 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 16, 4))) = v494
	goto L189
L191:
	;
	v494 = int32(256)
	goto L190
L192:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	if v523 != 0 {
		goto L198
	} else {
		goto L199
	}
L193:
	;
	v499 = v486
	goto L194
L194:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4)))
	F___wrap_free(m, v503)
	mBase = m.M
	v506 = v499 + int32(4)
	if v506 != v487 {
		v499 = v506
		goto L194
	} else {
		goto L196
	}
L195:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 8, 4)))
	if v508 == v509 {
		goto L192
	} else {
		goto L197
	}
L196:
	;
	goto L195
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 8, 4))) = v509 + (v508-v509+int32(3))&int32(-4)
	goto L192
L198:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 12, 4)))
	F___wrap_free(m, v523)
	mBase = m.M
	goto L200
L199:
	;
	goto L200
L200:
	;
	goto L182
}
func F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v139 int32
	_ = v139
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(24))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v26 = int32(base.Ui32(v22)>>(uint(int32(10))%32)) & int32(1023)
	v27 = int32(20)
	v28 = v26 * v27
	v32 = (v28 + v27) & int32(65528)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(36))), 0, 4)))
	v36 = v32 + v35
	if base.Ui32(v19) < base.Ui32(v36) {
		v40 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l3, v28+int32(16))
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return int32(0)
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(36))), 0, 4)))
			v48 = v40
			v49 = v46 + v32
			v50 = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(36))), 0, 4))) = v49
			v54 = int32(0)
			v55 = v48 + v50
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 6, 2))) = uint16(v54)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 2))) = uint16(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v54)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = v54
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v55 + int32(16)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 2))) = uint16(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
			if v26 != 0 {
				v79 = v26
				v83 = v54
				v84 = int32(16)
				for {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
					v89 = v88 + v84
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v83)), 0, 4)))
					v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 1))))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
					v97 = v93 | v94&int32(-256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v97
					v100 = v89 - int32(4)
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v101
					v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 5, 2))))
					v108 = v97&int32(-16776961) | v105<<(uint(int32(8))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v108
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
					v115 = v108&int32(-117440513) | v112&int32(117440512)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v115
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v115&int32(-939524097) | v119&int32(939524096)
					v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
					if v124&int32(16) == int32(0) {
					} else {
						if v93 != int32(14) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v101 | int32(2048)
						}
					}
					v139 = v79 - int32(1)
					if v139 != 0 {
						v79 = v139
						v83 = v83 + int32(12)
						v84 = v84 + int32(20)
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			if v26 != 0 {
				v151 = l0
				v154 = v54
				for {
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
					v164 = v14 + int32(12)
					v166 = v14 + int32(8)
					v168 = v14 + int32(4)
					v171 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
					if int32(0) <= v171 {
						v230 = int32(1)
						v231 = v171 & int32(255)
					} else {
						if base.Ui32(v171) <= base.Ui32(int32(-65)) {
							v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
							v181 = int32(8)
							v230 = int32(2)
							v231 = (v180<<(uint(v181)%32) | int32(base.Ui32(v180)>>(uint(v181)%32))) & int32(16383)
						} else {
							if base.Ui32(v171) <= base.Ui32(int32(-33)) {
								v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(2))), 0, 1))))
								v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
								v230 = int32(3)
								v231 = v193 | (v194<<(uint(int32(16))%32)|v194)&int32(2096896)
							} else {
								if base.Ui32(v171) <= base.Ui32(int32(-17)) {
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
									v206 = v204 & int32(-241)
									v212 = int32(8)
									v230 = int32(4)
									v231 = int32(base.Ui32((v204^base.I32_rotr(v206, int32(16)))&int32(-16711936))>>(uint(v212)%32)) ^ base.I32_rotr(v206, v212)
								} else {
									v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 1, 4)))
									v224 = int32(8)
									v230 = int32(5)
									v231 = int32(base.Ui32((v218^base.I32_rotr(v218, int32(16)))&int32(-16711936))>>(uint(v224)%32)) ^ base.I32_rotr(v218, v224)
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v231
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(0)
					v235 = v151 + v230
					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
					if v236 != int32(-16385) {
						if v236 != int32(-1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v235
							v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
							if base.Ui32(int32(-16385)) <= base.Ui32(v378) {
								v392 = v235 + (v378+int32(16385))&int32(-12289)
							} else {
								v392 = v235 + v378
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(0)
							v392 = v235
						}
					} else {
						v243 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
						if int32(0) <= v243 {
							v302 = int32(1)
							v303 = v243 & int32(255)
						} else {
							if base.Ui32(v243) <= base.Ui32(int32(-65)) {
								v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 2))))
								v253 = int32(8)
								v302 = int32(2)
								v303 = (v252<<(uint(v253)%32) | int32(base.Ui32(v252)>>(uint(v253)%32))) & int32(16383)
							} else {
								if base.Ui32(v243) <= base.Ui32(int32(-33)) {
									v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(2))), 0, 1))))
									v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 2))))
									v302 = int32(3)
									v303 = v265 | (v266<<(uint(int32(16))%32)|v266)&int32(2096896)
								} else {
									if base.Ui32(v243) <= base.Ui32(int32(-17)) {
										v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
										v278 = v276 & int32(-241)
										v284 = int32(8)
										v302 = int32(4)
										v303 = int32(base.Ui32((v276^base.I32_rotr(v278, int32(16)))&int32(-16711936))>>(uint(v284)%32)) ^ base.I32_rotr(v278, v284)
									} else {
										v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1, 4)))
										v296 = int32(8)
										v302 = int32(5)
										v303 = int32(base.Ui32((v290^base.I32_rotr(v290, int32(16)))&int32(-16711936))>>(uint(v296)%32)) ^ base.I32_rotr(v290, v296)
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v303
						v305 = v235 + v302
						v306 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
						if int32(0) <= v306 {
							v365 = int32(1)
							v366 = v306 & int32(255)
						} else {
							if base.Ui32(v306) <= base.Ui32(int32(-65)) {
								v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 2))))
								v316 = int32(8)
								v365 = int32(2)
								v366 = (v315<<(uint(v316)%32) | int32(base.Ui32(v315)>>(uint(v316)%32))) & int32(16383)
							} else {
								if base.Ui32(v306) <= base.Ui32(int32(-33)) {
									v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+int32(2))), 0, 1))))
									v329 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 2))))
									v365 = int32(3)
									v366 = v328 | (v329<<(uint(int32(16))%32)|v329)&int32(2096896)
								} else {
									if base.Ui32(v306) <= base.Ui32(int32(-17)) {
										v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
										v341 = v339 & int32(-241)
										v347 = int32(8)
										v365 = int32(4)
										v366 = int32(base.Ui32((v339^base.I32_rotr(v341, int32(16)))&int32(-16711936))>>(uint(v347)%32)) ^ base.I32_rotr(v341, v347)
									} else {
										v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 4)))
										v359 = int32(8)
										v365 = int32(5)
										v366 = int32(base.Ui32((v353^base.I32_rotr(v353, int32(16)))&int32(-16711936))>>(uint(v359)%32)) ^ base.I32_rotr(v353, v359)
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v366
						v368 = v305 + v365
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v368
						v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v370 - int32(16385)
						v392 = v368 + v370&int32(-12289)
					}
					v393 = v154 + v162
					v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4))) = v394
					v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(8))), 0, 4))) = v398
					v401 = v393 + int32(4)
					v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
					v404 = v402 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v404)
					v407 = v154 + int32(20)
					if v28 != v407 {
						v151 = v392
						v154 = v407
						continue
					} else {
						break
					}
					break
				}
				v409 = v392
			} else {
				v409 = l0
			}
			m.G0 = v14 + int32(16)
			return v409
		}
	} else {
		v48 = v16
		v49 = v36
		v50 = v35
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(36))), 0, 4))) = v49
		v54 = int32(0)
		v55 = v48 + v50
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 6, 2))) = uint16(v54)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 2))) = uint16(v26)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v54)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = v54
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v55 + int32(16)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 2))) = uint16(v26)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
		if v26 != 0 {
			v79 = v26
			v83 = v54
			v84 = int32(16)
			for {
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
				v89 = v88 + v84
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v83)), 0, 4)))
				v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 1))))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
				v97 = v93 | v94&int32(-256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v97
				v100 = v89 - int32(4)
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v101
				v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 5, 2))))
				v108 = v97&int32(-16776961) | v105<<(uint(int32(8))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v108
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
				v115 = v108&int32(-117440513) | v112&int32(117440512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v115
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v115&int32(-939524097) | v119&int32(939524096)
				v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
				if v124&int32(16) == int32(0) {
				} else {
					if v93 != int32(14) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v101 | int32(2048)
					}
				}
				v139 = v79 - int32(1)
				if v139 != 0 {
					v79 = v139
					v83 = v83 + int32(12)
					v84 = v84 + int32(20)
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		if v26 != 0 {
			v151 = l0
			v154 = v54
			for {
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
				v164 = v14 + int32(12)
				v166 = v14 + int32(8)
				v168 = v14 + int32(4)
				v171 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
				if int32(0) <= v171 {
					v230 = int32(1)
					v231 = v171 & int32(255)
				} else {
					if base.Ui32(v171) <= base.Ui32(int32(-65)) {
						v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
						v181 = int32(8)
						v230 = int32(2)
						v231 = (v180<<(uint(v181)%32) | int32(base.Ui32(v180)>>(uint(v181)%32))) & int32(16383)
					} else {
						if base.Ui32(v171) <= base.Ui32(int32(-33)) {
							v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(2))), 0, 1))))
							v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
							v230 = int32(3)
							v231 = v193 | (v194<<(uint(int32(16))%32)|v194)&int32(2096896)
						} else {
							if base.Ui32(v171) <= base.Ui32(int32(-17)) {
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
								v206 = v204 & int32(-241)
								v212 = int32(8)
								v230 = int32(4)
								v231 = int32(base.Ui32((v204^base.I32_rotr(v206, int32(16)))&int32(-16711936))>>(uint(v212)%32)) ^ base.I32_rotr(v206, v212)
							} else {
								v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 1, 4)))
								v224 = int32(8)
								v230 = int32(5)
								v231 = int32(base.Ui32((v218^base.I32_rotr(v218, int32(16)))&int32(-16711936))>>(uint(v224)%32)) ^ base.I32_rotr(v218, v224)
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v231
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(0)
				v235 = v151 + v230
				v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
				if v236 != int32(-16385) {
					if v236 != int32(-1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v235
						v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
						if base.Ui32(int32(-16385)) <= base.Ui32(v378) {
							v392 = v235 + (v378+int32(16385))&int32(-12289)
						} else {
							v392 = v235 + v378
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(0)
						v392 = v235
					}
				} else {
					v243 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
					if int32(0) <= v243 {
						v302 = int32(1)
						v303 = v243 & int32(255)
					} else {
						if base.Ui32(v243) <= base.Ui32(int32(-65)) {
							v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 2))))
							v253 = int32(8)
							v302 = int32(2)
							v303 = (v252<<(uint(v253)%32) | int32(base.Ui32(v252)>>(uint(v253)%32))) & int32(16383)
						} else {
							if base.Ui32(v243) <= base.Ui32(int32(-33)) {
								v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(2))), 0, 1))))
								v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 2))))
								v302 = int32(3)
								v303 = v265 | (v266<<(uint(int32(16))%32)|v266)&int32(2096896)
							} else {
								if base.Ui32(v243) <= base.Ui32(int32(-17)) {
									v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
									v278 = v276 & int32(-241)
									v284 = int32(8)
									v302 = int32(4)
									v303 = int32(base.Ui32((v276^base.I32_rotr(v278, int32(16)))&int32(-16711936))>>(uint(v284)%32)) ^ base.I32_rotr(v278, v284)
								} else {
									v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1, 4)))
									v296 = int32(8)
									v302 = int32(5)
									v303 = int32(base.Ui32((v290^base.I32_rotr(v290, int32(16)))&int32(-16711936))>>(uint(v296)%32)) ^ base.I32_rotr(v290, v296)
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v303
					v305 = v235 + v302
					v306 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
					if int32(0) <= v306 {
						v365 = int32(1)
						v366 = v306 & int32(255)
					} else {
						if base.Ui32(v306) <= base.Ui32(int32(-65)) {
							v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 2))))
							v316 = int32(8)
							v365 = int32(2)
							v366 = (v315<<(uint(v316)%32) | int32(base.Ui32(v315)>>(uint(v316)%32))) & int32(16383)
						} else {
							if base.Ui32(v306) <= base.Ui32(int32(-33)) {
								v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+int32(2))), 0, 1))))
								v329 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 2))))
								v365 = int32(3)
								v366 = v328 | (v329<<(uint(int32(16))%32)|v329)&int32(2096896)
							} else {
								if base.Ui32(v306) <= base.Ui32(int32(-17)) {
									v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
									v341 = v339 & int32(-241)
									v347 = int32(8)
									v365 = int32(4)
									v366 = int32(base.Ui32((v339^base.I32_rotr(v341, int32(16)))&int32(-16711936))>>(uint(v347)%32)) ^ base.I32_rotr(v341, v347)
								} else {
									v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 4)))
									v359 = int32(8)
									v365 = int32(5)
									v366 = int32(base.Ui32((v353^base.I32_rotr(v353, int32(16)))&int32(-16711936))>>(uint(v359)%32)) ^ base.I32_rotr(v353, v359)
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v366
					v368 = v305 + v365
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v368
					v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v370 - int32(16385)
					v392 = v368 + v370&int32(-12289)
				}
				v393 = v154 + v162
				v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4))) = v394
				v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(8))), 0, 4))) = v398
				v401 = v393 + int32(4)
				v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
				v404 = v402 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v404)
				v407 = v154 + int32(20)
				if v28 != v407 {
					v151 = v392
					v154 = v407
					continue
				} else {
					break
				}
				break
			}
			v409 = v392
		} else {
			v409 = l0
		}
		m.G0 = v14 + int32(16)
		return v409
	}
}

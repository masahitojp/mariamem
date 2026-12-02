package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10Alter_info14add_alter_listEP3THD25st_mysql_const_lex_stringS2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int64
	_ = v55
	v5 = l4
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(24))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(0)
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v24
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v30 = F_alloc_root(m, v28, int32(8))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v30 == int32(0) {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(18584248)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v30
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v49
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v51 + int32(1)
				}
				v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v55 | int64(536870912)
				return base.B2i32(v11 == int32(0))
			}
		} else {
			return base.B2i32(v11 == int32(0))
		}
	}
}
func F__ZN10Gcalc_heap5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v5 != 0 {
		v6 = m.G0
		v8 = v6 - int32(16)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		if v9 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
		} else {
		}
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v12
		if v12 == int32(0) {
			v26 = v8 + int32(12)
		} else {
			v19 = v12
			for {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				if v22 != 0 {
					v19 = v22
					continue
				} else {
					break
				}
				break
			}
			v26 = v19
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v27
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l0 + int32(40)
	return
}
func F__ZN10MDL_ticket14accept_visitorEP26MDL_wait_for_graph_visitor(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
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
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v421 int32
	_ = v421
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v14 = v12 + int32(396)
	v15 = F___pthread_mutex_lock(m, v14)
	mBase = m.M
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = v16 + int32(1)
	v20 = F___pthread_mutex_unlock(m, v14)
	mBase = m.M
	goto L2
L1:
	;
	return v421
L2:
	;
	v21 = F___pthread_mutex_lock(m, v11)
	mBase = m.M
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
	v23 = F___pthread_mutex_unlock(m, v11)
	mBase = m.M
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))))
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	goto L5
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, l1, v11)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L15
	} else {
		goto L16
	}
L6:
	;
	v421 = int32(0)
	goto L1
L7:
	;
	v42 = F___pthread_mutex_unlock(m, v14)
	mBase = m.M
	goto L6
L8:
	;
	v40 = F_pthread_cond_signal(m, v12+int32(420))
	mBase = m.M
	goto L7
L9:
	;
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))) = uint8(v26)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v28 != 0 {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v29 = F___pthread_mutex_lock(m, v14)
	mBase = m.M
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	v32 = v30 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = v32
	if v32 != 0 {
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L7
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v34 == int32(0) {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L8
L15:
	;
	return int32(0)
L16:
	;
	if v46 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))))
	if v51 != 0 {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	goto L19
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 484, 4)))
	v72 = v12 + int32(484)
	if v70 != v72 {
		goto L31
	} else {
		goto L32
	}
L20:
	;
	v421 = int32(1)
	goto L1
L21:
	;
	v68 = F___pthread_mutex_unlock(m, v14)
	mBase = m.M
	goto L20
L22:
	;
	v66 = F_pthread_cond_signal(m, v12+int32(420))
	mBase = m.M
	goto L21
L23:
	;
	v52 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))) = uint8(v52)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v54 != 0 {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v55 = F___pthread_mutex_lock(m, v14)
	mBase = m.M
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	v58 = v56 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = v58
	if v58 != 0 {
		goto L21
	} else {
		goto L27
	}
L26:
	;
	goto L21
L27:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v60 == int32(0) {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	goto L22
L29:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	m.T0[v389].(func(*base.Module, int32, int32))(m, l1, v11)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L15
	} else {
		goto L121
	}
L30:
	;
	v383 = int32(1)
	goto L29
L31:
	;
	v76 = v70
	goto L34
L32:
	;
	goto L33
L33:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4)))
	v125 = v12 + int32(552)
	if v123 != v125 {
		goto L43
	} else {
		goto L44
	}
L34:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 36, 4)))
	if v84 == v11 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L33
L36:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v111 != v72 {
		v76 = v111
		goto L34
	} else {
		goto L42
	}
L37:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 32, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 632, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L15
	} else {
		goto L38
	}
L38:
	;
	v94 = int32(1)
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v86<<(uint(v94)%32))), 0, 2))))
	if int32(base.Ui32(v97)>>(uint(v87)%32))&v94 == int32(0) {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 36, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, l1, v103)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L15
	} else {
		goto L40
	}
L40:
	;
	if v106 != 0 {
		goto L30
	} else {
		goto L41
	}
L41:
	;
	goto L36
L42:
	;
	goto L35
L43:
	;
	v129 = v123
	goto L46
L44:
	;
	goto L45
L45:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if v72 != v176 {
		goto L55
	} else {
		goto L56
	}
L46:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 36, 4)))
	if v137 == v11 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L45
L48:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	if v164 != v125 {
		v129 = v164
		goto L46
	} else {
		goto L54
	}
L49:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 632, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	v145 = m.T0[v144].(func(*base.Module, int32) int32)(m, v142)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L15
	} else {
		goto L50
	}
L50:
	;
	v147 = int32(1)
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v139<<(uint(v147)%32))), 0, 2))))
	if int32(base.Ui32(v150)>>(uint(v140)%32))&v147 == int32(0) {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 36, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32, int32) int32)(m, l1, v156)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L15
	} else {
		goto L52
	}
L52:
	;
	if v159 != 0 {
		goto L30
	} else {
		goto L53
	}
L53:
	;
	goto L48
L54:
	;
	goto L47
L55:
	;
	v180 = v176
	goto L58
L56:
	;
	goto L57
L57:
	;
	v276 = int32(0)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v277 == v125 {
		v383 = v276
		goto L29
	} else {
		goto L89
	}
L58:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 36, 4)))
	if v188 == v11 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	if v264 != v72 {
		v180 = v264
		goto L58
	} else {
		goto L88
	}
L61:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 32, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 40, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 632, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32) int32)(m, v193)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L15
	} else {
		goto L62
	}
L62:
	;
	v198 = int32(1)
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v190<<(uint(v198)%32))), 0, 2))))
	if int32(base.Ui32(v201)>>(uint(v191)%32))&v198 == int32(0) {
		goto L60
	} else {
		goto L63
	}
L63:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 36, 4)))
	v209 = v207 + int32(104)
	v210 = F___pthread_mutex_lock(m, v209)
	mBase = m.M
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 72, 4))) = v211 + int32(1)
	v215 = F___pthread_mutex_unlock(m, v209)
	mBase = m.M
	goto L64
L64:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 192, 4)))
	if v216 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 80, 1))))
	if v220 != 0 {
		goto L71
	} else {
		goto L72
	}
L66:
	;
	goto L67
L67:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 4)))
	v240 = m.T0[v239].(func(*base.Module, int32, int32) int32)(m, v216, l1)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L15
	} else {
		goto L77
	}
L68:
	;
	goto L60
L69:
	;
	v237 = F___pthread_mutex_unlock(m, v209)
	mBase = m.M
	goto L68
L70:
	;
	v235 = F_pthread_cond_signal(m, v207+int32(128))
	mBase = m.M
	goto L69
L71:
	;
	v221 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 80, 1))) = uint8(v221)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 76, 4)))
	if v223 != 0 {
		goto L70
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v224 = F___pthread_mutex_lock(m, v209)
	mBase = m.M
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 72, 4)))
	v227 = v225 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 72, 4))) = v227
	if v227 != 0 {
		goto L69
	} else {
		goto L75
	}
L74:
	;
	goto L69
L75:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 76, 4)))
	if v229 == int32(0) {
		goto L69
	} else {
		goto L76
	}
L76:
	;
	goto L70
L77:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 80, 1))))
	if v243 != 0 {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	if v240 != 0 {
		goto L30
	} else {
		goto L87
	}
L79:
	;
	v260 = F___pthread_mutex_unlock(m, v209)
	mBase = m.M
	goto L78
L80:
	;
	v258 = F_pthread_cond_signal(m, v207+int32(128))
	mBase = m.M
	goto L79
L81:
	;
	v244 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 80, 1))) = uint8(v244)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 76, 4)))
	if v246 != 0 {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v247 = F___pthread_mutex_lock(m, v209)
	mBase = m.M
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 72, 4)))
	v250 = v248 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 72, 4))) = v250
	if v250 != 0 {
		goto L79
	} else {
		goto L85
	}
L84:
	;
	goto L79
L85:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 76, 4)))
	if v252 == int32(0) {
		goto L79
	} else {
		goto L86
	}
L86:
	;
	goto L80
L87:
	;
	goto L60
L88:
	;
	goto L59
L89:
	;
	v281 = v277
	goto L90
L90:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 36, 4)))
	if v289 == v11 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v383 = v276
	goto L29
L92:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	if v365 != v125 {
		v281 = v365
		goto L90
	} else {
		goto L120
	}
L93:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 32, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 40, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 632, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	v297 = m.T0[v296].(func(*base.Module, int32) int32)(m, v294)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L15
	} else {
		goto L94
	}
L94:
	;
	v299 = int32(1)
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v291<<(uint(v299)%32))), 0, 2))))
	if int32(base.Ui32(v302)>>(uint(v292)%32))&v299 == int32(0) {
		goto L92
	} else {
		goto L95
	}
L95:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 36, 4)))
	v310 = v308 + int32(104)
	v311 = F___pthread_mutex_lock(m, v310)
	mBase = m.M
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 72, 4))) = v312 + int32(1)
	v316 = F___pthread_mutex_unlock(m, v310)
	mBase = m.M
	goto L96
L96:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 192, 4)))
	if v317 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 80, 1))))
	if v321 != 0 {
		goto L103
	} else {
		goto L104
	}
L98:
	;
	goto L99
L99:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4)))
	v341 = m.T0[v340].(func(*base.Module, int32, int32) int32)(m, v317, l1)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L15
	} else {
		goto L109
	}
L100:
	;
	goto L92
L101:
	;
	v338 = F___pthread_mutex_unlock(m, v310)
	mBase = m.M
	goto L100
L102:
	;
	v336 = F_pthread_cond_signal(m, v308+int32(128))
	mBase = m.M
	goto L101
L103:
	;
	v322 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 80, 1))) = uint8(v322)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 76, 4)))
	if v324 != 0 {
		goto L102
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v325 = F___pthread_mutex_lock(m, v310)
	mBase = m.M
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 72, 4)))
	v328 = v326 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 72, 4))) = v328
	if v328 != 0 {
		goto L101
	} else {
		goto L107
	}
L106:
	;
	goto L101
L107:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 76, 4)))
	if v330 == int32(0) {
		goto L101
	} else {
		goto L108
	}
L108:
	;
	goto L102
L109:
	;
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 80, 1))))
	if v344 != 0 {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	if v341 != 0 {
		goto L30
	} else {
		goto L119
	}
L111:
	;
	v361 = F___pthread_mutex_unlock(m, v310)
	mBase = m.M
	goto L110
L112:
	;
	v359 = F_pthread_cond_signal(m, v308+int32(128))
	mBase = m.M
	goto L111
L113:
	;
	v345 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 80, 1))) = uint8(v345)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 76, 4)))
	if v347 != 0 {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v348 = F___pthread_mutex_lock(m, v310)
	mBase = m.M
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 72, 4)))
	v351 = v349 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 72, 4))) = v351
	if v351 != 0 {
		goto L111
	} else {
		goto L117
	}
L116:
	;
	goto L111
L117:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 76, 4)))
	if v353 == int32(0) {
		goto L111
	} else {
		goto L118
	}
L118:
	;
	goto L112
L119:
	;
	goto L92
L120:
	;
	goto L91
L121:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))))
	if v393 != 0 {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v421 = v383
	goto L1
L123:
	;
	v410 = F___pthread_mutex_unlock(m, v14)
	mBase = m.M
	goto L122
L124:
	;
	v408 = F_pthread_cond_signal(m, v12+int32(420))
	mBase = m.M
	goto L123
L125:
	;
	v394 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))) = uint8(v394)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v396 != 0 {
		goto L124
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v397 = F___pthread_mutex_lock(m, v14)
	mBase = m.M
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	v400 = v398 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = v400
	if v400 != 0 {
		goto L123
	} else {
		goto L129
	}
L128:
	;
	goto L123
L129:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v402 == int32(0) {
		goto L123
	} else {
		goto L130
	}
L130:
	;
	goto L124
}
func F__ZN10SEL_IMERGE23or_sel_tree_with_checksEP15RANGE_OPT_PARAMjP8SEL_TREEbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v63 int64
	_ = v63
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v122 int32
	_ = v122
	var v126 int64
	_ = v126
	var v136 int64
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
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
	var v193 int64
	_ = v193
	var v196 int64
	_ = v196
	var v203 int64
	_ = v203
	var v204 int64
	_ = v204
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v243 int32
	_ = v243
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v343 int32
	_ = v343
	v5 = l4
	v7 = int32(0)
	v22 = m.G0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v5)
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v36 = v24
	v41 = v7
	v42 = v7
	goto L5
L3:
	;
	goto L4
L4:
	;
	if v5 == int32(0) {
		v319 = l3
		goto L61
	} else {
		goto L62
	}
L5:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(24))), 0, 8)))
	v51 = v46 & v50
	if v51 == int64(0) {
		v265 = v41
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v265 != 0 {
		goto L1
	} else {
		goto L60
	}
L7:
	;
	v273 = v42 + int32(1)
	if v273 != l2 {
		v36 = v36 + int32(4)
		v41 = v265
		v42 = v273
		goto L5
	} else {
		goto L59
	}
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v63 = v51
	v69 = v51
	v71 = v51
	goto L9
L9:
	;
	v78 = base.I64_ctz(v69)
	v79 = base.I64_rotl(int64(-2), v78)
	v80 = v63 & v79
	v83 = base.I32_wrap_i64(v78) << (uint(int32(2)) % 32)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v83)), 0, 4)))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 3, 1))))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v54)), 0, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 3, 1))))
	v90 = base.B2i32(v86 == v89)
	if v86 == v89 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v91 == int64(0) {
		v265 = v41
		goto L7
	} else {
		goto L18
	}
L11:
	;
	v91 = v63
	goto L13
L12:
	;
	v91 = v80
	goto L13
L13:
	;
	if v86 == v89 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v92 = v71
	goto L16
L15:
	;
	v92 = v80
	goto L16
L16:
	;
	v93 = v69 & v79
	if v93 != int64(0) {
		v63 = v91
		v69 = v93
		v71 = v92
		goto L9
	} else {
		goto L17
	}
L17:
	;
	goto L10
L18:
	;
	v99 = F__ZL22sel_trees_must_be_oredP15RANGE_OPT_PARAMP8SEL_TREES2_6BitmapILj64EE(m, l1, v47, l3, v92)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v106
	v265 = int32(1)
	goto L7
L20:
	;
	v243 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v243
	return v243
L21:
	;
	if v106 == int32(0) {
		v265 = v41
		goto L7
	} else {
		goto L58
	}
L22:
	;
	return int32(0)
L23:
	;
	if v99 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v103 = int32(0)
	goto L26
L25:
	;
	v103 = v5
	goto L26
L26:
	;
	if v103 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v107 == int32(0) {
		goto L21
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v216)
	v265 = v41
	goto L7
L30:
	;
	v110 = int64(0)
	v111 = int32(0)
	v120 = v111
	v121 = v110
	v122 = v111
	v126 = v110
	goto L31
L31:
	;
	v136 = int64(1) << (uint(v121) % 64)
	if v136&v92 == int64(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 24, 8))) = v196
	if v196 == int64(0) {
		goto L20
	} else {
		goto L56
	}
L33:
	;
	v203 = v121 + int64(1)
	v204 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	if base.Ui64(v203) < base.Ui64(v204) {
		v120 = v120 + int32(4)
		v121 = v203
		v122 = v122 + int32(1)
		v126 = v196
		goto L31
	} else {
		goto L55
	}
L34:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v120)), 0, 4))) = int32(0)
	v196 = v126
	goto L33
L35:
	;
	goto L36
L36:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v120)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v120)), 0, 4)))
	v151 = int32(1)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 48, 4)))
	if v153 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4))) = v181 + int32(1)
	v185 = F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_(m, l1, v147, v150)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L22
	} else {
		goto L50
	}
L38:
	;
	goto L37
L39:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 12, 4))) = v156 + v151
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 48, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 28, 4)))
	if v160 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v168 = v159
	goto L41
L41:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 28, 4)))
	if v169 != int32(18558896) {
		v168 = v169
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v172 = v168
	goto L44
L43:
	;
	goto L42
L44:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 48, 4)))
	if v175 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L38
L46:
	;
	F__ZN7SEL_ARG19increment_use_countEl(m, v172, (v163-v151)*v151)
	mBase = m.M
	goto L48
L47:
	;
	goto L48
L48:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 36, 4)))
	if v177 != 0 {
		v172 = v177
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	v187 = F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG(m, l1, v122, v185)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L22
	} else {
		goto L51
	}
L51:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v120)), 0, 4))) = v187
	if v187 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v193 = v136
	goto L54
L53:
	;
	v193 = int64(0)
	goto L54
L54:
	;
	v196 = v193 | v126
	goto L33
L55:
	;
	goto L32
L56:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v209-int32(1)) {
		goto L19
	} else {
		goto L57
	}
L57:
	;
	return int32(1)
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 24, 8))) = int64(0)
	goto L20
L59:
	;
	goto L6
L60:
	;
	goto L4
L61:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v321 == v322 {
		goto L74
	} else {
		goto L75
	}
L62:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v298 != 0 {
		v319 = l3
		goto L61
	} else {
		goto L63
	}
L63:
	;
	goto L64
L64:
	;
	v299 = m.G1
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(372))), 0, 4)))
	goto L67
L65:
	;
	if v304 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L22
	} else {
		goto L69
	}
L67:
	;
	v304 = F_thd_alloc(m, v302, int32(80))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	goto L65
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	return int32(-1)
L71:
	;
	goto L72
L72:
	;
	v317 = F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM(m, v304, l3, int32(0), l1)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L22
	} else {
		goto L73
	}
L73:
	;
	v319 = v317
	goto L61
L74:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v326 = v321 - v325
	v329 = F_alloc_root(m, v324, v326<<(uint(int32(1))%32))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L22
	} else {
		goto L77
	}
L75:
	;
	v343 = v321
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v343 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4))) = v319
	goto L1
L77:
	;
	if v329 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	return int32(-1)
L79:
	;
	goto L80
L80:
	;
	if v326 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	base.MemoryCopy(m, v329, v335, v326)
	goto L83
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v329 + v326<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v329
	v343 = v326 + v329
	goto L76
}
func F__ZN10SQL_SELECTC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10, v10__h uint64
	_, _ = v10, v10__h
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v2
	v10, v10__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(248), v10, v10__h)
	return l0
}
func F__ZN10Send_fieldC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18767672)
	v6, v6__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(4), v6, v6__h)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	m.T0[v10].(func(*base.Module, int32, int32, int32))(m, l2, l1, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v18 != int32(1) {
				return l0
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25 != int32(4) {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
						v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v29)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							if v32 != int32(5) {
							} else {
								v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								if base.Ui32(v37) < base.Ui32(int32(32)) {
								} else {
									v40 = int32(31)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v40)
								}
							}
							return l0
						}
					} else {
						v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
						if base.Ui32(v37) < base.Ui32(int32(32)) {
						} else {
							v40 = int32(31)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v40)
						}
						return l0
					}
				}
			}
		}
	}
}
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int64
	_ = v135
	var v145 int32
	_ = v145
	var v151 int64
	_ = v151
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v200 int64
	_ = v200
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int64
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v364 int32
	_ = v364
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v436 int32
	_ = v436
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v478 int32
	_ = v478
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v537 int64
	_ = v537
	var v539 int64
	_ = v539
	var v540 int64
	_ = v540
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v680 int32
	_ = v680
	var v685 int32
	_ = v685
	var v702 int32
	_ = v702
	v17 = m.G0
	v19 = v17 - int32(624)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v22&int32(-2) == int32(4) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F_abort(m)
	mBase = m.M
	v702 = m.ExcPending
	if v702 != 0 {
		goto L6
	} else {
		goto L144
	}
L2:
	;
	m.G0 = v19 + int32(624)
	return v685
L3:
	;
	v29 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, l0, base.B2i32(v22 == int32(4)), v21, l1, l2)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v40 != 0 {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	return int32(0)
L7:
	;
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v685 = int32(3)
	goto L2
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l1 & int32(-97)
	v685 = int32(2)
	goto L2
L11:
	;
	v304 = int32(0)
	v307 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v304, int32(256), v304)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L6
	} else {
		goto L80
	}
L12:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l2, v112, v285)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L6
	} else {
		goto L78
	}
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8500704), int32(8702957), int32(338))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L6
	} else {
		goto L77
	}
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8500735), int32(8702957), int32(337))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L6
	} else {
		goto L76
	}
L15:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8500717), int32(8702957), int32(336))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L6
	} else {
		goto L75
	}
L16:
	;
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 2))))
	if v41 == int32(0) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8699915), int32(8702957), int32(335))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L6
	} else {
		goto L74
	}
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	if base.Ui32(int32(base.Ui32(v44)>>(uint(int32(20))%32))&int32(1023)) < base.Ui32(v41) {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 2))))
	if v50 == int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	if l1&int32(-5) != int32(1) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v59 = F__Z23buf_page_optimistic_fixP11buf_block_t9page_id_t(m, v57, v58)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	if v59 == int32(0) {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	if l1 == int32(5) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(3)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v239 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L26:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 168, 4)))
	v70 = int32(0)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v216 = F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t(m, v59, l1, v215, l2)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L6
	} else {
		goto L67
	}
L29:
	;
	v86 = base.AtomicRmwCmpxchg32(m, v59, int32(156), v70, v70+int32(1))
	v87 = base.B2i32(v86 == v70)
	if v87 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v94 = v59 + int32(32)
	if v87 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if int32(0) <= v86 {
		v70 = v86
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	goto L33
L35:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v94)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L6
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	v100 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 2))))
	v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4))))
	v106 = base.AtomicRmwSub32(m, v59, int32(156), int32(1))
	if v106 == int32(-2147483647) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L37
L39:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v94)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L6
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v111 = v100<<(uint(int64(32))%64) | v103
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if base.Ui32(v113) <= base.Ui32(v112) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L41
L43:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l2+int32(20), l2+int32(32), int32(8))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L6
	} else {
		goto L46
	}
L44:
	;
	v123 = v112
	goto L45
L45:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v127 = v124 + v123<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v59
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v131 + int32(1)
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	if v111 != v135 {
		goto L12
	} else {
		goto L47
	}
L46:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v123 = v122
	goto L45
L47:
	;
	if v99 == int32(-1) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t(m, l2, v112, int32(1))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L6
	} else {
		goto L61
	}
L49:
	;
	v188 = int32(0)
	goto L48
L50:
	;
	goto L51
L51:
	;
	v145 = int32(8)
	v151 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))))
	v157 = base.AtomicLoad32_16u(m, v59, int32(178))
	goto L52
L52:
	;
	goto L54
L54:
	;
	v164 = int32(0)
	v167 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v99^base.I32_rotr(v99, int32(16)))&int32(-16711936))>>(uint(v145)%32))^base.I32_rotr(v99, v145))|v151<<(uint(int64(32))%64), int32(1), v164, int32(16), l2, v164)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	if v167 == int32(0) {
		goto L12
	} else {
		goto L56
	}
L56:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 168, 4)))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 42, 1))))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 168, 4)))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 42, 1))))
	if base.I32_extend8_s(v172^v174) < int32(0) {
		goto L12
	} else {
		goto L57
	}
L57:
	;
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 2))))
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 2))))
	if v179 != v180 {
		goto L12
	} else {
		goto L58
	}
L58:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 66, 8)))
	v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 66, 8)))
	if v182 != v183 {
		goto L12
	} else {
		goto L59
	}
L59:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v167, v185)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L6
	} else {
		goto L60
	}
L60:
	;
	v188 = v167
	goto L48
L61:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v59, v196)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L6
	} else {
		goto L62
	}
L62:
	;
	v199 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4))))
	v200 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 2))))
	if v199|v200<<(uint(int64(32))%64) != v111 {
		goto L12
	} else {
		goto L63
	}
L63:
	;
	v206 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v59, int32(180), 4)))))
	if base.Ui32(v206) < base.Ui32(int32(1073741824)) {
		goto L12
	} else {
		goto L64
	}
L64:
	;
	if v188 == int32(0) {
		goto L25
	} else {
		goto L65
	}
L65:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 168, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v212 != v213 {
		goto L12
	} else {
		goto L66
	}
L66:
	;
	goto L25
L67:
	;
	if v216 == int32(0) {
		goto L11
	} else {
		goto L68
	}
L68:
	;
	goto L25
L69:
	;
	v685 = int32(0)
	goto L2
L70:
	;
	goto L71
L71:
	;
	v243 = int32(2)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v247 = int32(65535)
	v249 = v244 & (v246 + v247)
	switch v249&v247 - int32(99) {
	case 0, 2:
		v685 = v243
		goto L2
	default:
		goto L72
	}
L72:
	;
	if v249&int32(65531) == int32(112) {
		v685 = v243
		goto L2
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(2)
	v685 = v243
	goto L2
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	goto L11
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 620, 4))) = v307
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 2))))
	v324 = int32(20)
	v325 = v323 * v324
	v329 = (v325 + v324) & int32(4194296)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(36))), 0, 4)))
	v333 = v329 + v332
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(24))), 0, 4)))
	if base.Ui32(v336) < base.Ui32(v333) {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	if v307 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v321 = v312
	goto L79
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 4))) = v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4))) = v307
	v321 = v307
	goto L79
L84:
	;
	v340 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v307, v325+int32(16))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L6
	} else {
		goto L87
	}
L85:
	;
	v346 = v332
	v347 = v321
	v348 = v333
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(36))), 0, 4))) = v348
	v352 = v346 + v347
	v353 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 6, 2))) = uint16(v353)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 2, 2))) = uint16(v323)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))) = uint8(v353)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 12, 4))) = v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 4))) = v352 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 2))) = uint16(v323)
	v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 2))))
	if v364 != 0 {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+int32(36))), 0, 4)))
	v346 = v344
	v347 = v340
	v348 = v344 + v329
	goto L86
L88:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 2))))
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 2))))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 620, 4)))
	F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t(m, v352, v448, v21, v449, v450, v451)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L6
	} else {
		goto L98
	}
L89:
	;
	v376 = v364
	v380 = v353
	v381 = int32(16)
	goto L92
L90:
	;
	goto L91
L91:
	;
	goto L88
L92:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 4)))
	v386 = v385 + v381
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+v380)), 0, 4)))
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 4, 1))))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	v394 = v390 | v391&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v394
	v397 = v386 - int32(4)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))) = v398
	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 5, 2))))
	v405 = v394&int32(-16776961) | v402<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v405
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 4, 4)))
	v412 = v405&int32(-117440513) | v409&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v412
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v412&int32(-939524097) | v416&int32(939524096)
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 25, 1))))
	if v421&int32(16) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L91
L94:
	;
	v436 = v376 - int32(1)
	if v436 != 0 {
		v376 = v436
		v380 = v380 + int32(12)
		v381 = v381 + int32(20)
		goto L92
	} else {
		goto L97
	}
L95:
	;
	if v390 != int32(14) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))) = v398 | int32(2048)
	goto L94
L97:
	;
	goto L93
L98:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v456 = v454 - int32(1)
	if base.Ui32(int32(3)) <= base.Ui32(v456) {
		goto L1
	} else {
		goto L99
	}
L99:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(3)
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 16874400, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l1 & int32(-97)
	v469 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, l0, v352, v464, l1, l2)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L6
	} else {
		goto L100
	}
L100:
	;
	if v469 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v471 = int32(3)
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 8, 4)))
	if v472 == int32(0) {
		v685 = v471
		goto L2
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v459
	v495 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 2))) = uint16(v495)
	v497 = int32(2)
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v498 != int32(1) {
		v630 = v497
		goto L109
	} else {
		goto L110
	}
L104:
	;
	v478 = v472
	goto L105
L105:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v451, v478)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L6
	} else {
		goto L107
	}
L106:
	;
	v685 = v471
	goto L2
L107:
	;
	if v491 != 0 {
		v478 = v491
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 620, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4)))
	if v643 != 0 {
		goto L136
	} else {
		goto L137
	}
L110:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v504 = int32(65535)
	v506 = v501 & (v503 + v504)
	switch v506&v504 - int32(99) {
	case 0, 2:
		v630 = v497
		goto L109
	default:
		goto L111
	}
L111:
	;
	if v506&int32(65531) == int32(112) {
		v630 = v497
		goto L109
	} else {
		goto L112
	}
L112:
	;
	v515 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 14, 2))) = uint16(v515)
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	v527 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v501, v21, v19+int32(16), int32(base.Ui32(v519)>>(uint(int32(20))%32))&int32(1023), int32(-1), v19+int32(620))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L6
	} else {
		goto L113
	}
L113:
	;
	v529 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 2))))
	v532 = F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt(m, v352, v501, v21, v527, v529, v19+int32(14))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L6
	} else {
		goto L114
	}
L114:
	;
	if v532 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v537 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v537
	v539 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 24, 4))))
	v540 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 28, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v539 | v540<<(uint(int64(32))%64)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 620, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 8, 4)))
	if v546 != 0 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	v587 = int32(base.Ui32(v583)>>(uint(int32(10))%32)) & int32(1023)
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 14, 2))))
	if base.Ui32(v588) < base.Ui32(v587) {
		v630 = v497
		goto L109
	} else {
		goto L125
	}
L118:
	;
	v550 = v546
	goto L121
L119:
	;
	goto L120
L120:
	;
	v685 = int32(0)
	goto L2
L121:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v545, v550)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L6
	} else {
		goto L123
	}
L122:
	;
	goto L120
L123:
	;
	if v563 != 0 {
		v550 = v563
		goto L121
	} else {
		goto L124
	}
L124:
	;
	goto L122
L125:
	;
	v590 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 33, 2))))
	if v590&int32(4092) == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v630 = int32(1)
	goto L109
L127:
	;
	goto L128
L128:
	;
	if v587 != 0 {
		v598 = v587
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 4)))
	v605 = v599 + int32(8)
	v607 = v598
	goto L132
L130:
	;
	v596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 2, 2))))
	if v596 != 0 {
		v598 = v596
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v630 = int32(1)
	goto L109
L132:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 4)))
	if v618 == int32(-1) {
		v630 = v497
		goto L109
	} else {
		goto L134
	}
L133:
	;
	v630 = int32(1)
	goto L109
L134:
	;
	v624 = v607 - int32(1)
	if v624 != 0 {
		v605 = v605 + int32(20)
		v607 = v624
		goto L132
	} else {
		goto L135
	}
L135:
	;
	goto L133
L136:
	;
	v647 = v643
	goto L139
L137:
	;
	goto L138
L138:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, l0)
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L6
	} else {
		goto L143
	}
L139:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v642, v647)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L6
	} else {
		goto L141
	}
L140:
	;
	goto L138
L141:
	;
	if v660 != 0 {
		v647 = v660
		goto L139
	} else {
		goto L142
	}
L142:
	;
	goto L140
L143:
	;
	v685 = v630
	goto L2
L144:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	goto L3
L1:
	;
	F_abort(m)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L14
	} else {
		goto L16
	}
L2:
	;
	m.G0 = v10 + int32(16)
	return
L3:
	;
	v15 = l1
	v18 = v12
	v20 = v13
	goto L7
L5:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	v38 = m.G1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v22
	F__Z15sql_print_errorPKcz(m, int32(8430078), v10)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L13
	}
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = F___wrap_pwrite(m, v21, v20, v18, v15)
	mBase = m.M
	if v22 <= int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893354), int32(8704523), int32(178))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L12
	}
L9:
	;
	v25 = v18 - v22
	if v25 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if base.Ui32(v25) < base.Ui32(v31) {
		v15 = v15 + base.I64_extend_i32_u(v22)
		v18 = v25
		v20 = v22 + v20
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	goto L1
L14:
	;
	return
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN10upd_node_t18vers_update_fieldsEPK5trx_tm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v171 int64
	_ = v171
	var v173 int64
	_ = v173
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v180 int64
	_ = v180
	var v182 int64
	_ = v182
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v319 int32
	_ = v319
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
	v14 = int32(20)
	v16 = v13 + l2*v14
	v17 = int32(-1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
	v23 = int32(base.Ui32(v19)>>(uint(v14)%32)) & int32(1023)
	if v23 == int32(0) {
		v56 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
	if v63 != 0 {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	v30 = v26
	v31 = int32(0)
	goto L3
L3:
	;
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(8))), 0, 2))))
	if v41&int32(4095) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v56 = v17
	goto L1
L5:
	;
	v49 = v31 + int32(1)
	if v23 != v49 {
		v30 = v30 + int32(12)
		v31 = v49
		goto L3
	} else {
		goto L8
	}
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v44 != v16 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v56 = v31
	goto L1
L8:
	;
	goto L4
L9:
	;
	v164 = v156 + int32(20)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))))
	if v165 == int32(6) {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4)))
	v67 = v64
	v68 = v63
	goto L13
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4))) = v63 + int32(1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v101 = v97 + v98<<(uint(int32(5))%32)
	v104 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101-int32(30))), 0, 2))) = uint16(v104)
	v107 = v101 - int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 2))) = uint16(v56)
	v109 = int32(8)
	v110 = v101 - v109
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(40))), 0, 4)))
	v116 = int32(12)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v56&int32(65535)*v116)), 0, 4)))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 1))))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v124 = v120 | v121&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v124
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101-v116)), 0, 4))) = v128
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 5, 2))))
	v135 = v124&int32(-16776961) | v132<<(uint(v109)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v135
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v142 = v135&int32(-117440513) | v139&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v142
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v142&int32(-939524097) | v146&int32(939524096)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v154 = v107
	v156 = v151
	goto L9
L13:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))))
	if v56 == v76 {
		v154 = v67
		v156 = v62
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v81 = v68 - int32(1)
	if v81 != 0 {
		v67 = v67 + int32(32)
		v68 = v81
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 5, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4))) = v210
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4))) = v209 + int32(20)
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 1))))
	v217 = v215 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 1))) = uint8(v217)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(46))), 0, 2))))
	if v222&int32(16368) != 0 {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
	v169 = int64(56)
	v171 = int64(65280)
	v173 = int64(40)
	v176 = int64(16711680)
	v178 = int64(24)
	v180 = int64(4278190080)
	v182 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8))) = v168<<(uint(v169)%64) | v168&v171<<(uint(v173)%64) | (v168&v176<<(uint(v178)%64) | v168&v180<<(uint(v182)%64)) | (int64(base.Ui64(v168)>>(uint(v182)%64))&v180 | int64(base.Ui64(v168)>>(uint(v178)%64))&v176 | (int64(base.Ui64(v168)>>(uint(v173)%64))&v171 | int64(base.Ui64(v168)>>(uint(v169)%64))))
	goto L17
L19:
	;
	goto L20
L20:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
	F__Z24thd_get_query_start_dataP3THDPc(m, v205, v164)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return
L22:
	;
	goto L17
L23:
	;
	v231 = int32(0)
	v232 = v219
	goto L26
L24:
	;
	goto L25
L25:
	;
	return
L26:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 56, 4)))
	v240 = v237 + v231<<(uint(int32(5))%32)
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 9, 1))))
	if v241&int32(4) == int32(0) {
		v359 = v232
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	v365 = v231 + int32(1)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+int32(44))), 0, 4)))
	if base.Ui32(v365) < base.Ui32(int32(base.Ui32(v368)>>(uint(int32(20))%32))&int32(1023)) {
		v231 = v365
		v232 = v359
		goto L26
	} else {
		goto L50
	}
L29:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 4)))
	v248 = v246 & int32(1023)
	if v248 == int32(0) {
		v359 = v232
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	v255 = v252
	v256 = v248
	goto L31
L31:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 4)))
	if (v251^v265)&int32(1023) != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 12, 4)))
	if v274 == int32(0) {
		v359 = v232
		goto L28
	} else {
		goto L37
	}
L33:
	;
	v272 = v256 - int32(1)
	if v272 != 0 {
		v255 = v255 + int32(4)
		v256 = v272
		goto L31
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	v359 = v232
	goto L28
L37:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 16, 4)))
	v282 = int32(0)
	v286 = v282
	v287 = v282
	v288 = v281
	goto L38
L38:
	;
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
	if v295 == int32(base.Ui32(v246)>>(uint(int32(10))%32))&int32(1023) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v359 = v232
	goto L28
L40:
	;
	v298 = v274 - int32(1)
	if base.Ui32(v287) < base.Ui32(v298) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v346 = int32(32)
	v351 = v287 + int32(1)
	if v274 != v351 {
		v286 = v286 + v346
		v287 = v351
		v288 = v288 + v346
		goto L38
	} else {
		goto L49
	}
L43:
	;
	v302 = v286
	v303 = v287
	goto L46
L44:
	;
	v337 = v298
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 12, 4))) = v337
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v359 = v345
	goto L28
L46:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 16, 4)))
	v312 = v311 + v302
	v315 = int32(0)
	v319 = int32(32)
	base.Simd_p_fx973(m, v312)
	v327 = int32(1)
	v328 = v303 + v327
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 12, 4)))
	v331 = v329 - v327
	if base.Ui32(v328) < base.Ui32(v331) {
		v302 = v302 + v319
		v303 = v328
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v337 = v331
	goto L45
L48:
	;
	goto L47
L49:
	;
	goto L39
L50:
	;
	goto L27
}
func F__ZN11Column_stat13update_columnEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3232, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32, int32, int32) int32)(m, v4, v5, v6, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v18 = F__ZN7handler13ha_update_rowEPKhS1_(m, v15, v16, v17)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v18 != 0 {
				v23 = base.B2i32(v18 != int32(169))
			} else {
				v23 = int32(0)
			}
			if v23 != 0 {
				v25 = v18
			} else {
				v25 = int32(0)
			}
			return v25
		}
	}
}
func F__ZN11Gis_polygon14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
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
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 float64
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 float64
	_ = v75
	var v77 float64
	_ = v77
	var v80 float64
	_ = v80
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v148 int32
	_ = v148
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v11 != int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v148 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v148
	return v148
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v15 = int32(1)
	v16 = int32(4)
	v17 = l3 + v16
	v20 = F__ZN13Binary_string7reserveEmm(m, v17, v16, int32(512))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v127
L4:
	;
	return int32(0)
L5:
	;
	if v20 != 0 {
		v127 = v15
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v24 + int32(4)
	v28 = F_json_scan_next(m, l1)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v14)), 0, 4))) = v98
	v127 = int32(0)
	goto L3
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(5)
	return int32(1)
L9:
	;
	if v28 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v37 = int32(0)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v105 != 0 {
		v127 = v15
		goto L3
	} else {
		goto L36
	}
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v42 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v102 != 0 {
		v127 = int32(1)
		goto L3
	} else {
		goto L34
	}
L15:
	;
	goto L14
L16:
	;
	if v42 != int32(5) {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v45 = int32(1)
	v46 = F_json_read_value(m, l1)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v98 = v37
	goto L15
L20:
	;
	if v46 != 0 {
		v127 = v45
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v48 != int32(2) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v52 = F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String(m, l1, l1, l2, l3)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	if v52 != 0 {
		v127 = v45
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if base.Ui32(v54) < base.Ui32(v51+int32(4)) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v91 = v37 + int32(1)
	v92 = F_json_scan_next(m, l1)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L32
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(3)
	return int32(1)
L27:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v59 = v58 + v51
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	switch v60 {
	case 0:
		goto L26
	case 1:
		goto L25
	default:
		goto L28
	}
L28:
	;
	v62 = int32(4)
	if base.Ui32(int32(base.Ui32(v54-v51-v62)>>(uint(v62)%32))) < base.Ui32(v60) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 8)))
	v68 = int32(4)
	v72 = v59 + v68 + v60<<(uint(v68)%32)
	v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72-int32(16))), 0, 8)))
	if base.F64_ne(v67, v75) != 0 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v77 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 8)))
	v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72-int32(8))), 0, 8)))
	if base.F64_eq(v77, v80) != 0 {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	goto L26
L32:
	;
	if v92 == int32(0) {
		v37 = v91
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v98 = v91
	goto L15
L34:
	;
	if v98 != 0 {
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v118 = l1 + int32(16)
	goto L8
L36:
	;
	v118 = l1 + int32(16)
	goto L8
}
func F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE3getEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var __phi159 int32
	_ = __phi159
	var v160 int32
	_ = v160
	var __phi160 int32
	_ = __phi160
	var v162 int32
	_ = v162
	var __phi162 int32
	_ = __phi162
	var v164 int32
	_ = v164
	var __phi164 int32
	_ = __phi164
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var __phi257 int32
	_ = __phi257
	var v258 int32
	_ = v258
	var __phi258 int32
	_ = __phi258
	var v260 int32
	_ = v260
	var __phi260 int32
	_ = __phi260
	var v262 int32
	_ = v262
	var __phi262 int32
	_ = __phi262
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var __phi410 int32
	_ = __phi410
	var v411 int32
	_ = v411
	var __phi411 int32
	_ = __phi411
	var v413 int32
	_ = v413
	var __phi413 int32
	_ = __phi413
	var v415 int32
	_ = v415
	var __phi415 int32
	_ = __phi415
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v484 int32
	_ = v484
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int64
	_ = v540
	var v544 int32
	_ = v544
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v570 int64
	_ = v570
	var v574 int64
	_ = v574
	var v578 int64
	_ = v578
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	v22 = m.G0
	v24 = v22 - int32(160)
	m.G0 = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4))) = int32(1)
	v29 = l0 + int32(16)
	v47 = int32(0)
	goto L1
L1:
	;
	v51 = F___pthread_mutex_lock(m, v29)
	mBase = m.M
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v55 = int32(2)
	v56 = (v53 - v52) >> (uint(v55) % 32)
	v57 = base.I32_div_u_s(v47, v56)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+(v47-v57*v56)<<(uint(v55)%32))), 0, 4)))
	v64 = F___pthread_mutex_unlock(m, v29)
	mBase = m.M
	v65 = int32(0)
	v69 = v63 + int32(32)
	v70 = F___pthread_mutex_lock(m, v69)
	mBase = m.M
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
	if v71 != v72 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v493 = F___pthread_mutex_unlock(m, v69)
	mBase = m.M
	if v484 != 0 {
		goto L80
	} else {
		goto L81
	}
L4:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4))) = v468 - int32(4)
	v484 = v459
	goto L3
L5:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v76 = int32(2)
	v77 = (v72 - v71) >> (uint(v76) % 32)
	if v77 < v76 {
		v459 = v74
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if base.Ui32(v197) <= base.Ui32(v196) {
		v484 = v65
		goto L3
	} else {
		goto L35
	}
L8:
	;
	v85 = v65
	v90 = v71
	goto L9
L9:
	;
	v105 = int32(1)
	v106 = v85 << (uint(v105) % 32)
	v108 = v106 | v105
	v109 = int32(2)
	v111 = v90 + v85<<(uint(v109)%32)
	v113 = v111 + int32(4)
	v115 = v106 + v109
	if v77 <= v115 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v135 = v72 - int32(4)
	if v135 == v127 {
		goto L25
	} else {
		goto L26
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v128
	if v131 <= int32(base.Ui32(v77-int32(2))>>(uint(int32(1))%32)) {
		v85 = v131
		v90 = v127
		goto L9
	} else {
		goto L24
	}
L12:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v127 = v113
	v128 = v117
	v131 = v108
	goto L11
L13:
	;
	goto L14
L14:
	;
	v119 = v111 + int32(8)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v122 = base.B2i32(base.Ui32(v120) < base.Ui32(v121))
	if base.Ui32(v120) < base.Ui32(v121) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v123 = v120
	goto L17
L16:
	;
	v123 = v121
	goto L17
L17:
	;
	if base.Ui32(v120) < base.Ui32(v121) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v124 = v119
	goto L20
L19:
	;
	v124 = v113
	goto L20
L20:
	;
	if base.Ui32(v120) < base.Ui32(v121) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v125 = v115
	goto L23
L22:
	;
	v125 = v108
	goto L23
L23:
	;
	v127 = v124
	v128 = v123
	v131 = v125
	goto L11
L24:
	;
	goto L10
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v74
	v459 = v74
	goto L4
L26:
	;
	goto L27
L27:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v74
	v144 = int32(2)
	v145 = (v127 - v71 + int32(4)) >> (uint(v144) % 32)
	if v145 < v144 {
		v459 = v74
		goto L4
	} else {
		goto L28
	}
L28:
	;
	v148 = int32(2)
	v151 = int32(base.Ui32(v145-v148) >> (uint(int32(1)) % 32))
	v154 = v71 + v151<<(uint(v148)%32)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if base.Ui32(v155) <= base.Ui32(v156) {
		v459 = v74
		goto L4
	} else {
		goto L29
	}
L29:
	;
	__phi159 = v151
	__phi160 = v127
	__phi162 = v155
	__phi164 = v154
	v159 = __phi159
	v160 = __phi160
	v162 = __phi162
	v164 = __phi164
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v162
	if v159 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v156
	v459 = v74
	goto L4
L32:
	;
	goto L31
L33:
	;
	v182 = int32(1)
	v185 = int32(base.Ui32(v159-v182) >> (uint(v182) % 32))
	v188 = v71 + v185<<(uint(int32(2))%32)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	if base.Ui32(v156) < base.Ui32(v189) {
		__phi159 = v185
		__phi160 = v164
		__phi162 = v189
		__phi164 = v188
		v159 = __phi159
		v160 = __phi160
		v162 = __phi162
		v164 = __phi164
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v202 = v63 + int32(12)
	v205 = base.I32_div_s(v197-v196, int32(1856))
	v208 = v196
	v220 = v65
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v63
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	F__ZN10TrxFactory4initEP5trx_t(m, v228-int32(-64))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
	v326 = int32(2)
	v327 = (v324 - v322) >> (uint(v326) % 32)
	if v327 < v326 {
		v459 = v323
		goto L4
	} else {
		goto L50
	}
L38:
	;
	return int32(0)
L39:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v63+int32(16), v202)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	v240 = int32(2)
	v241 = (v237 - v238) >> (uint(v240) % 32)
	if v241 < v240 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v317 = v315 + int32(1856)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v317
	v320 = v220 + int32(1)
	if v320 != v205 {
		v208 = v317
		v220 = v320
		goto L36
	} else {
		goto L49
	}
L42:
	;
	v244 = int32(2)
	v247 = int32(base.Ui32(v241-v244) >> (uint(int32(1)) % 32))
	v250 = v238 + v247<<(uint(v244)%32)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v253 = v237 - int32(4)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	if base.Ui32(v251) <= base.Ui32(v254) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	__phi257 = v250
	__phi258 = v247
	__phi260 = v253
	__phi262 = v251
	v257 = __phi257
	v258 = __phi258
	v260 = __phi260
	v262 = __phi262
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = v262
	if v258 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4))) = v254
	goto L41
L46:
	;
	goto L45
L47:
	;
	v280 = int32(1)
	v283 = int32(base.Ui32(v258-v280) >> (uint(v280) % 32))
	v286 = v238 + v283<<(uint(int32(2))%32)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	if base.Ui32(v254) < base.Ui32(v287) {
		__phi257 = v286
		__phi258 = v283
		__phi260 = v257
		__phi262 = v287
		v257 = __phi257
		v258 = __phi258
		v260 = __phi260
		v262 = __phi262
		goto L44
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	goto L37
L50:
	;
	v336 = int32(0)
	v341 = v322
	goto L51
L51:
	;
	v356 = int32(1)
	v357 = v336 << (uint(v356) % 32)
	v359 = v357 | v356
	v360 = int32(2)
	v362 = v341 + v336<<(uint(v360)%32)
	v364 = v362 + int32(4)
	v366 = v357 + v360
	if v327 <= v366 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v386 = v324 - int32(4)
	if v386 == v378 {
		goto L67
	} else {
		goto L68
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4))) = v379
	if v382 <= int32(base.Ui32(v327-int32(2))>>(uint(int32(1))%32)) {
		v336 = v382
		v341 = v378
		goto L51
	} else {
		goto L66
	}
L54:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	v378 = v364
	v379 = v368
	v382 = v359
	goto L53
L55:
	;
	goto L56
L56:
	;
	v370 = v362 + int32(8)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	v373 = base.B2i32(base.Ui32(v371) < base.Ui32(v372))
	if base.Ui32(v371) < base.Ui32(v372) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v374 = v371
	goto L59
L58:
	;
	v374 = v372
	goto L59
L59:
	;
	if base.Ui32(v371) < base.Ui32(v372) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v375 = v370
	goto L62
L61:
	;
	v375 = v364
	goto L62
L62:
	;
	if base.Ui32(v371) < base.Ui32(v372) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v376 = v366
	goto L65
L64:
	;
	v376 = v359
	goto L65
L65:
	;
	v378 = v375
	v379 = v374
	v382 = v376
	goto L53
L66:
	;
	goto L52
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v323
	v459 = v323
	goto L4
L68:
	;
	goto L69
L69:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v323
	v395 = int32(2)
	v396 = (v378 - v322 + int32(4)) >> (uint(v395) % 32)
	if v396 < v395 {
		v459 = v323
		goto L4
	} else {
		goto L70
	}
L70:
	;
	v399 = int32(2)
	v402 = int32(base.Ui32(v396-v399) >> (uint(int32(1)) % 32))
	v405 = v322 + v402<<(uint(v399)%32)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	if base.Ui32(v406) <= base.Ui32(v407) {
		v459 = v323
		goto L4
	} else {
		goto L71
	}
L71:
	;
	__phi410 = v402
	__phi411 = v378
	__phi413 = v406
	__phi415 = v405
	v410 = __phi410
	v411 = __phi411
	v413 = __phi413
	v415 = __phi415
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4))) = v413
	if v410 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4))) = v407
	v459 = v323
	goto L4
L74:
	;
	goto L73
L75:
	;
	v433 = int32(1)
	v436 = int32(base.Ui32(v410-v433) >> (uint(v433) % 32))
	v439 = v322 + v436<<(uint(int32(2))%32)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	if base.Ui32(v407) < base.Ui32(v440) {
		__phi410 = v436
		__phi411 = v415
		__phi413 = v440
		__phi415 = v439
		v410 = __phi410
		v411 = __phi411
		v413 = __phi413
		v415 = __phi415
		goto L72
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	v47 = v47 + int32(1)
	goto L1
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4))) = v611
	goto L77
L79:
	;
	F__ZN2ib5errorD2Ev(m, v512)
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L38
	} else {
		goto L99
	}
L80:
	;
	v497 = v484 - int32(-64)
	goto L82
L81:
	;
	v497 = int32(0)
	goto L82
L82:
	;
	if v497 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	if base.Ui32(v57) < base.Ui32(int32(3)) {
		goto L77
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	m.G0 = v24 + int32(160)
	return v497
L86:
	;
	v503 = F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE8add_poolEm(m, l0, v56)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L38
	} else {
		goto L87
	}
L87:
	;
	if v503 != 0 {
		v611 = int32(1)
		goto L78
	} else {
		goto L88
	}
L88:
	;
	v506 = v24 + int32(8)
	base.MemoryFill(m, v506, int32(0), int32(140))
	v512 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v506)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L38
	} else {
		goto L89
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 156, 4))) = int32(8921131)
	goto L90
L90:
	;
	v518 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v512, v24+int32(156))
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v539 = int32(m.ExcTag)
	v540 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN2ib5errorD2Ev(m, v512)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L38
	} else {
		goto L98
	}
L93:
	;
	v520 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v518, l0)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 156, 4))) = int32(8918008)
	v526 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v520, v24+int32(156))
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L92
	} else {
		goto L95
	}
L95:
	;
	v530 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v526, v24+int32(152))
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 156, 4))) = int32(8657194)
	v536 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v530, v24+int32(156))
	mBase = m.M
	v537 = m.ExcPending
	if v537 != 0 {
		goto L92
	} else {
		goto L97
	}
L97:
	;
	goto L79
L98:
	;
	{
		m.ExcTag = uint32(v539)
		m.ExcVals[0] = uint64(v540)
		m.ExcPending = 1
	}
	goto L38
L99:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
	if v552 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v611 = v608 << (uint(int32(1)) % 32)
	goto L78
L101:
	;
	v608 = int32(0)
	goto L100
L102:
	;
	goto L103
L103:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = base.I64_extend_i32_u(v552) * int64(1000000000)
	v566 = m.G0
	v568 = v566 - int32(16)
	m.G0 = v568
	v570 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 8)))
	if v570 <= int64(0) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
	if base.Ui32(int32(31)) < base.Ui32(v605) {
		goto L77
	} else {
		goto L114
	}
L105:
	;
	m.G0 = v568 + int32(16)
	goto L104
L106:
	;
	v574 = base.I64_div_u_s(v570, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 8))) = v574
	v578 = v574*int64(3294967296) + v570
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 8, 4))) = uint32(v578)
	v580 = m.G1
	goto L107
L107:
	;
	v586 = F_clock_nanosleep(m, v568)
	mBase = m.M
	if v586 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L105
L109:
	;
	v587 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4))) = v586
	v591 = int32(-1)
	goto L111
L110:
	;
	v591 = int32(0)
	goto L111
L111:
	;
	if v591 != int32(-1) {
		goto L105
	} else {
		goto L112
	}
L112:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4)))
	if v594 == int32(27) {
		goto L107
	} else {
		goto L113
	}
L113:
	;
	goto L108
L114:
	;
	v608 = v605
	goto L100
}
func F__ZN11Sys_var_setC2EPKcS1_ilm8CMD_LINEPS1_yP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_Pi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32, l9 int32, l10 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v47 int32
	_ = v47
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v57 int32
	_ = v57
	var v79 int32
	_ = v79
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int64
	_ = v151
	var v158 int64
	_ = v158
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	v12 = int32(0)
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	v18 = int32(27470980)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	v29 = m.G0
	v31 = v29 - int32(16)
	m.G0 = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = l8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16763088)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	v47 = F_strlen(m, l1)
	mBase = m.M
	v48, v48__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v48, v48__h)
	base.Simd_p_v128_store(m, l0, int32(80), v48, v48__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v47
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = l7
	v57 = int32(64)
	base.Simd_p_v128_store(m, l0, v57, v48, v48__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = base.I32_wrap_i64(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l4 + int32(27400680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32(l3)>>(uint(int32(8))%32)) & v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = base.I32_wrap_i64(int64(base.Ui64(v19) >> (uint(int64(32)) % 64)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l0
	if l3&int32(2047) != int32(1024) {
	} else {
	}
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470980, 4, 4)))
	if v79 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = l0
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470980, 0, 4))) = l0
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470980, 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(18559016)
	m.G0 = v31 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16845636)
	v91 = l0 + int32(128)
	v93 = l6
	v98 = int32(0)
	for {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v98
		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
		if v109 != 0 {
			v93 = v93 + int32(4)
			v98 = v98 + int32(1)
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = l10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(8951523)
	v116 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16847136)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(0)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v125 | int32(13)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(27400680))), 0, 8))) = l7
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v135 = v133 + int32(27401664)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v139 = v137 & int32(1023)
	if v139 == int32(1) {
		v142 = v135
	} else {
		v142 = v116
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v142
	if v139 == int32(1) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 8))) = int64(-1)
	} else {
	}
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v148 != 0 {
		if base.Ui32(int32(65)) <= base.Ui32(v148) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(8812924)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = l1
			v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
			v185 = F_fprintf(m, v181, int32(8950671), v14+int32(-48))
			mBase = m.M
			v186 = m.ExcPending
			if v186 != 0 {
				return
			} else {
				F_exit(m, int32(255))
				mBase = m.M
				v189 = m.ExcPending
				if v189 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			v151 = int64(-1)
			v158 = int64(1)
			if base.Ui64((v151<<(uint(base.I64_extend_i32_u(v148-int32(1)))%64)^v151)<<(uint(v158)%64)|v158) < base.Ui64(l7) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = int32(8867973)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = l1
				v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
				v198 = F_fprintf(m, v194, int32(8950671), v14+int32(-32))
				mBase = m.M
				v199 = m.ExcPending
				if v199 != 0 {
					return
				} else {
					F_exit(m, int32(255))
					mBase = m.M
					v202 = m.ExcPending
					if v202 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				m.G0 = v16 - int32(-64)
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8822302)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l1
		v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
		v172 = F_fprintf(m, v170, int32(8950671), v16)
		mBase = m.M
		v173 = m.ExcPending
		if v173 != 0 {
			return
		} else {
			F_exit(m, int32(255))
			mBase = m.M
			v176 = m.ExcPending
			if v176 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZN11With_clause16add_with_elementEP12With_element(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v4 == int32(64) {
		v8 = int32(0)
		F_my_error(m, int32(4003), v8, v8)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v4 == int32(64))
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v15
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1420, 4))) = l1
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v19 + int32(1)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
		return base.B2i32(v4 == int32(64))
	}
}
func F__ZN11rec_printerD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(16879620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16879600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853964)
	v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
	if v9 < int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if v13 == int32(0) {
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v17 == int32(0) {
			} else {
				v21 = F_malloc_usable_size(m, v13)
				mBase = m.M
				v24 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v21))
			}
		}
		F_dlfree(m, v13)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853556)
	v32 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return
	} else {
		v34 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return
		} else {
			if l0 == int32(0) {
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v39 == int32(0) {
				} else {
					v43 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v46 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v43))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	}
}
func F__ZN12Explain_node24print_explain_json_cacheEP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		return base.B2i32(v6 != int32(0))
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
			m.T0[v11].(func(*base.Module, int32))(m, v9)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v17 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8649582))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					F__ZN11Json_writer12start_objectEv(m, v17)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
						if v22 != int32(2) {
							v26 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8621591))
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return int32(0)
							} else {
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29<<(uint(int32(2))%32))), 18767368, 4)))
								F__ZN11Json_writer7add_strEPKc(m, v26, v32)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									if l2 == int32(0) {
										return base.B2i32(v6 != int32(0))
									} else {
										v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
										v41 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8468744))
										mBase = m.M
										v42 = m.ExcPending
										if v42 != 0 {
											return int32(0)
										} else {
											v43 = v39 + v38
											F__ZN11Json_writer6add_llEx(m, v41, base.I64_extend_i32_u(v43))
											mBase = m.M
											v46 = m.ExcPending
											if v46 != 0 {
												return int32(0)
											} else {
												if v43 == int32(0) {
													return base.B2i32(v6 != int32(0))
												} else {
													v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
													v52 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8543834))
													mBase = m.M
													v53 = m.ExcPending
													if v53 != 0 {
														return int32(0)
													} else {
														F__ZN11Json_writer10add_doubleEd(m, v52, base.F64_mul(base.F64_div(base.F64_convert_i32_u(v50), base.F64_convert_i32_u(v43)), float64(100)))
														mBase = m.M
														v60 = m.ExcPending
														if v60 != 0 {
															return int32(0)
														} else {
															return base.B2i32(v6 != int32(0))
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							if l2 == int32(0) {
								return base.B2i32(v6 != int32(0))
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
								v41 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8468744))
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return int32(0)
								} else {
									v43 = v39 + v38
									F__ZN11Json_writer6add_llEx(m, v41, base.I64_extend_i32_u(v43))
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return int32(0)
									} else {
										if v43 == int32(0) {
											return base.B2i32(v6 != int32(0))
										} else {
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
											v52 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8543834))
											mBase = m.M
											v53 = m.ExcPending
											if v53 != 0 {
												return int32(0)
											} else {
												F__ZN11Json_writer10add_doubleEd(m, v52, base.F64_mul(base.F64_div(base.F64_convert_i32_u(v50), base.F64_convert_i32_u(v43)), float64(100)))
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return int32(0)
												} else {
													return base.B2i32(v6 != int32(0))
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
			v17 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8649582))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				F__ZN11Json_writer12start_objectEv(m, v17)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
					if v22 != int32(2) {
						v26 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8621591))
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							return int32(0)
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29<<(uint(int32(2))%32))), 18767368, 4)))
							F__ZN11Json_writer7add_strEPKc(m, v26, v32)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return int32(0)
							} else {
								if l2 == int32(0) {
									return base.B2i32(v6 != int32(0))
								} else {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
									v41 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8468744))
									mBase = m.M
									v42 = m.ExcPending
									if v42 != 0 {
										return int32(0)
									} else {
										v43 = v39 + v38
										F__ZN11Json_writer6add_llEx(m, v41, base.I64_extend_i32_u(v43))
										mBase = m.M
										v46 = m.ExcPending
										if v46 != 0 {
											return int32(0)
										} else {
											if v43 == int32(0) {
												return base.B2i32(v6 != int32(0))
											} else {
												v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
												v52 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8543834))
												mBase = m.M
												v53 = m.ExcPending
												if v53 != 0 {
													return int32(0)
												} else {
													F__ZN11Json_writer10add_doubleEd(m, v52, base.F64_mul(base.F64_div(base.F64_convert_i32_u(v50), base.F64_convert_i32_u(v43)), float64(100)))
													mBase = m.M
													v60 = m.ExcPending
													if v60 != 0 {
														return int32(0)
													} else {
														return base.B2i32(v6 != int32(0))
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						if l2 == int32(0) {
							return base.B2i32(v6 != int32(0))
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
							v41 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8468744))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v43 = v39 + v38
								F__ZN11Json_writer6add_llEx(m, v41, base.I64_extend_i32_u(v43))
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return int32(0)
								} else {
									if v43 == int32(0) {
										return base.B2i32(v6 != int32(0))
									} else {
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
										v52 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8543834))
										mBase = m.M
										v53 = m.ExcPending
										if v53 != 0 {
											return int32(0)
										} else {
											F__ZN11Json_writer10add_doubleEd(m, v52, base.F64_mul(base.F64_div(base.F64_convert_i32_u(v50), base.F64_convert_i32_u(v43)), float64(100)))
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												return base.B2i32(v6 != int32(0))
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
func F__ZN12Value_source28Converter_double_to_longlong12push_warningEP3THDdb(m *base.Module, l0 int32, l1 float64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(544)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3664, 4)))
	v15 = v9 + int32(16)
	base.MemoryFill(m, v15, v4, int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(16058324)
	v27 = v15 | int32(4)
	v29 = F_my_gcvt(m, l1, int32(1), int32(512), v27, v4)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return
	} else {
		if l2 != 0 {
			v33 = int32(8725899)
		} else {
			v33 = int32(8725908)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v27
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1916), v13, v9)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return
		} else {
			m.G0 = v9 + int32(544)
			return
		}
	}
}
func F__ZN12in_timestamp11create_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(112))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = F__ZN4ItemC2EP3THD(m, v6, l1)
			mBase = m.M
			v17 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 1))) = uint8(v17)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = int32(16285720)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16284848)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(18519836)
		} else {
		}
		return v6
	}
}
func F__ZN13PageConverter3runERK14fil_iterator_tP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int64
	_ = v71
	var v78 int32
	_ = v78
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v166 int64
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int64
	_ = v191
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v422 int32
	_ = v422
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v457 int32
	_ = v457
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v509 int32
	_ = v509
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v665 int32
	_ = v665
	var v666 int64
	_ = v666
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v725 int64
	_ = v725
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v742 int64
	_ = v742
	var v743 int32
	_ = v743
	var v745 int64
	_ = v745
	var v752 int64
	_ = v752
	var v755 int64
	_ = v755
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v763 int64
	_ = v763
	var v769 int32
	_ = v769
	var v772 int64
	_ = v772
	var v775 int64
	_ = v775
	var v776 int64
	_ = v776
	var v780 int32
	_ = v780
	var v782 int64
	_ = v782
	var v783 int64
	_ = v783
	var v785 int64
	_ = v785
	var v790 int64
	_ = v790
	var v797 int64
	_ = v797
	var v798 int64
	_ = v798
	var v803 int64
	_ = v803
	var v810 int64
	_ = v810
	var v811 int64
	_ = v811
	var v816 int64
	_ = v816
	var v823 int64
	_ = v823
	var v824 int64
	_ = v824
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v831 int64
	_ = v831
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v895 int32
	_ = v895
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v919 int32
	_ = v919
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v932 int32
	_ = v932
	var v937 int32
	_ = v937
	var v943 int32
	_ = v943
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v960 int32
	_ = v960
	var v961 int64
	_ = v961
	var v962 int32
	_ = v962
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1007 int32
	_ = v1007
	var v1012 int32
	_ = v1012
	var v1018 int32
	_ = v1018
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1035 int32
	_ = v1035
	var v1036 int64
	_ = v1036
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1048 int64
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1051 int64
	_ = v1051
	var v1058 int64
	_ = v1058
	var v1061 int64
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1069 int64
	_ = v1069
	var v1075 int32
	_ = v1075
	var v1078 int64
	_ = v1078
	var v1081 int64
	_ = v1081
	var v1082 int64
	_ = v1082
	var v1086 int32
	_ = v1086
	var v1088 int64
	_ = v1088
	var v1089 int64
	_ = v1089
	var v1091 int64
	_ = v1091
	var v1096 int64
	_ = v1096
	var v1103 int64
	_ = v1103
	var v1104 int64
	_ = v1104
	var v1109 int64
	_ = v1109
	var v1116 int64
	_ = v1116
	var v1117 int64
	_ = v1117
	var v1122 int64
	_ = v1122
	var v1129 int64
	_ = v1129
	var v1130 int64
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1137 int64
	_ = v1137
	var v1142 int32
	_ = v1142
	var v1149 int32
	_ = v1149
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1167 int32
	_ = v1167
	var v1168 int64
	_ = v1168
	var v1170 int64
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1186 int32
	_ = v1186
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1268 int32
	_ = v1268
	var v1297 int32
	_ = v1297
	var v1301 int32
	_ = v1301
	var v1304 int64
	_ = v1304
	var v1310 int32
	_ = v1310
	v4 = int32(0)
	v31 = m.G0
	v33 = v31 - int32(176)
	m.G0 = v33
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	goto L3
L1:
	;
	m.G0 = v33 + int32(176)
	return v1310
L2:
	;
	if v55 == int32(0) {
		goto L255
	} else {
		goto L256
	}
L3:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620192, 0, 4)))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 1))))
	if v42 != 0 {
		v53 = int32(131072)
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v1261 = F__ZN2ib4warnD2Ev(m, v1192)
	mBase = m.M
	v1262 = m.ExcPending
	if v1262 != 0 {
		goto L251
	} else {
		goto L253
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v33
	F__ZSt9terminatev(m)
	mBase = m.M
	v1260 = m.ExcPending
	if v1260 != 0 {
		goto L251
	} else {
		goto L252
	}
L6:
	;
	v55 = F___wrap_malloc(m, v38+v53)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L5
	} else {
		goto L10
	}
L7:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620256, 0, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 1))))
	if v46 != int32(1) {
		v53 = int32(0)
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v53 = v50
	goto L6
L10:
	;
	if v55 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v1310 = int32(13)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v64 = v62 & int32(16)
	if v35 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v67 = int32(512) << (uint(v35) % 32)
	goto L16
L15:
	;
	v67 = v38
	goto L16
L16:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v78 = int32(0)
	v82 = v71
	v86 = v4
	v88 = base.I64_extend_i32_u(v36 * v67)
	v93 = int32(1)
	v103 = v4
	goto L17
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 160, 8))) = v82
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.Ui64(v105) <= base.Ui64(v82) {
		v1268 = v78
		goto L2
	} else {
		goto L19
	}
L18:
	;
	v1186 = v33 + int32(20)
	base.MemoryFill(m, v1186, int32(0), int32(140))
	v1192 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1186)
	mBase = m.M
	v1193 = m.ExcPending
	if v1193 != 0 {
		goto L5
	} else {
		goto L244
	}
L19:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v108 = F__Z18trx_is_interruptedPK5trx_t(m, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	if v108 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v1268 = int32(12)
	goto L2
L22:
	;
	goto L23
L23:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v111
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v114 = v113 - v82
	if base.Ui64(v114) < base.Ui64(v88) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v116 = v114
	goto L26
L25:
	;
	v116 = v88
	goto L26
L26:
	;
	v117 = base.I32_wrap_i64(v116)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	if v118 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v119 = v118
	goto L29
L28:
	;
	v119 = v111
	goto L29
L29:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v122 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v141 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16857248), v121, v139, v82, v117, int32(0))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L5
	} else {
		goto L39
	}
L31:
	;
	v138 = int32(0)
	v139 = v119
	goto L30
L32:
	;
	goto L33
L33:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4)))
	if v126 != int32(1) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v129 = int32(0)
	if v126 != 0 {
		v138 = v129
		v139 = v119
		goto L30
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v138 = int32(1)
	v139 = v136
	goto L30
L37:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	if v131 == int32(0) {
		v138 = v129
		v139 = v119
		goto L30
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	if v141 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v144 = v33 + int32(20)
	base.MemoryFill(m, v144, int32(0), int32(140))
	v150 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v144)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L5
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v160 = base.I64_div_u_s(v82, base.I64_extend_i32_u(v67))
	v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))))
	v166 = v160&int64(4294967295) | v163<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v166
	v168 = base.I32_div_u_s(v117, v67)
	v169 = int32(0)
	v183 = v169
	v184 = v169
	v186 = v86
	v191 = v166
	v203 = v103
	goto L47
L43:
	;
	v152 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v150, l1+int32(4))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L5
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(8685689)
	v156 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v152, v33)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	F__ZN2ib5errorD2Ev(m, v150)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L5
	} else {
		goto L46
	}
L46:
	;
	v1268 = v141
	goto L2
L47:
	;
	if base.Ui32(v183) < base.Ui32(v168) {
		goto L58
	} else {
		goto L59
	}
L48:
	;
	goto L18
L49:
	;
	goto L48
L50:
	;
	v1168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v1170 = v1168 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v1170
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v1172 + v67
	v183 = v183 + int32(1)
	v184 = v1162
	v186 = v1163
	v191 = v1170
	v203 = v1167
	goto L47
L51:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 12, 4)))
	v614 = m.T0[v613].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L5
	} else {
		goto L158
	}
L52:
	;
	v606 = v571
	v607 = v528
	v608 = v570
	v609 = int32(0)
	v610 = v573
	goto L51
L53:
	;
	v597 = int32(0)
	if v596 != 0 {
		goto L150
	} else {
		goto L151
	}
L54:
	;
	if base.B2i32(v64 != v169)&v138 != 0 {
		goto L52
	} else {
		goto L149
	}
L55:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v584 = F__Z19fil_page_decompressPhS_j(m, v55, v578, v583)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L5
	} else {
		goto L147
	}
L56:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v532&int32(16) != 0 {
		goto L124
	} else {
		goto L125
	}
L57:
	;
	v523 = v205 + v119
	if v138 != 0 {
		v527 = int32(0)
		v528 = v523
		goto L56
	} else {
		goto L122
	}
L58:
	;
	v205 = v183 * v67
	v206 = v139 + v205
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	if v207 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L59:
	;
	goto L60
L60:
	;
	if v186&v93&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L61:
	;
	v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 24, 2))))
	v252 = int32(8)
	v256 = v251<<(uint(v252)%32) | int32(base.Ui32(v251)>>(uint(v252)%32))
	if v64 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L62:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 34, 4)))
	v244 = int32(8)
	v250 = int32(base.Ui32((v238^base.I32_rotr(v238, int32(16)))&int32(-16711936))>>(uint(v244)%32)) ^ base.I32_rotr(v238, v244)
	goto L61
L63:
	;
	if base.I32_wrap_i64(v191) == int32(0) {
		goto L62
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v232 = int32(8)
	if base.I32_wrap_i64(v191) == int32(base.Ui32((v207^base.I32_rotr(v207, int32(16)))&int32(-16711936))>>(uint(v232)%32))^base.I32_rotr(v207, v232) {
		v250 = v203
		goto L61
	} else {
		goto L69
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v206
	v216 = v33 + int32(12)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	v221 = F_memcmp(m, v217, v219, v220)
	mBase = m.M
	goto L67
L67:
	;
	if base.B2i32(v221 == int32(0)) == int32(0) {
		goto L49
	} else {
		goto L68
	}
L68:
	;
	v1162 = v184
	v1163 = v186
	v1167 = v203
	goto L50
L69:
	;
	goto L49
L70:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	if v297 != 0 {
		goto L49
	} else {
		goto L85
	}
L71:
	;
	v290 = v256 & int32(65535)
	if v290 == int32(37401) {
		goto L70
	} else {
		goto L83
	}
L72:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v259&int32(65536) == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v268 = int32(0)
	if int32(base.Ui32(v259)>>(uint(int32(4))%32))&base.B2i32(v259&int32(224) != v268) == v268 {
		goto L71
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	if v259&int32(16) != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L75
L77:
	;
	v281 = int32(base.Ui32(v251&int32(128)) >> (uint(int32(7)) % 32))
	goto L79
L78:
	;
	v281 = base.B2i32(v251 == int32(12934))
	goto L79
L79:
	;
	if v281 != 0 {
		goto L70
	} else {
		goto L80
	}
L80:
	;
	v283 = v256 & int32(65535)
	if v283 == int32(34354) {
		goto L70
	} else {
		goto L81
	}
L81:
	;
	if v283 == int32(37401) {
		goto L70
	} else {
		goto L82
	}
L82:
	;
	goto L57
L83:
	;
	if v290 != int32(34354) {
		goto L57
	} else {
		goto L84
	}
L84:
	;
	goto L70
L85:
	;
	v298 = v205 + v119
	v299 = int32(0)
	v300 = int32(1)
	if v138 == v299 {
		v578 = v298
		v580 = v299
		v582 = v300
		goto L55
	} else {
		goto L86
	}
L86:
	;
	v527 = v300
	v528 = v298
	goto L56
L87:
	;
	v78 = v494
	v82 = v82 + v116
	v86 = v186
	v88 = v116
	v93 = v509
	v103 = v203
	goto L17
L88:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v487 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16857264), v485, v486, v139, v82, v117)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L5
	} else {
		goto L120
	}
L89:
	;
	v448 = int32(0)
	v450 = base.B2i32(v422 == v448)
	if (v450|v310)&int32(1) != 0 {
		v494 = v422
		v509 = v450
		goto L87
	} else {
		goto L119
	}
L90:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v308 = int32(1)
	v310 = v184 ^ v308
	if (v308|v310)&v308 != 0 {
		v422 = int32(105)
		goto L89
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if v184&int32(1) != 0 {
		goto L116
	} else {
		goto L117
	}
L93:
	;
	v314 = int32(1)
	if v116 == int64(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v78 = int32(0)
	v82 = v82 + v116
	v86 = v186
	v88 = v116
	v93 = v314
	v103 = v203
	goto L17
L95:
	;
	goto L96
L96:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v325 = int32(0)
	v331 = v321
	goto L97
L97:
	;
	if base.B2i32(v325 == int32(0))&base.B2i32(v82 == int64(0)) != 0 {
		v395 = v331
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v78 = int32(0)
	v82 = v82 + v116
	v86 = v186
	v88 = v116
	v93 = v314
	v103 = v203
	goto L17
L99:
	;
	v410 = v325 + v409
	if base.Ui32(v410) < base.Ui32(v117) {
		v325 = v410
		v331 = v409
		goto L97
	} else {
		goto L115
	}
L100:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v402 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16857264), v397, v398, v325+v139, v82+base.I64_extend_i32_u(v325), v395)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L5
	} else {
		goto L113
	}
L101:
	;
	v357 = v325 + v139
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 24, 2))))
	v359 = int32(8)
	v363 = v358<<(uint(v359)%32) | int32(base.Ui32(v358)>>(uint(v359)%32))
	v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 38, 2))))
	v369 = v364<<(uint(v359)%32) | int32(base.Ui32(v364)>>(uint(v359)%32))
	if (v363|v369)&int32(65535) == int32(0) {
		v409 = v331
		goto L99
	} else {
		goto L102
	}
L102:
	;
	if v64 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v375 = base.I32_extend16_s(v363)
	if int32(0) <= v375 {
		v395 = v331
		goto L100
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	if v358 == int32(6546) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	v381 = v375 & int32(32767) << (uint(int32(8)) % 32)
	if base.Ui32(v381) < base.Ui32(v331) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v383 = v381
	goto L109
L108:
	;
	v383 = v331
	goto L109
L109:
	;
	v395 = v383
	goto L100
L110:
	;
	v390 = int32(42)
	goto L112
L111:
	;
	v390 = int32(40)
	goto L112
L112:
	;
	v395 = v369&int32(65535) + v390
	goto L100
L113:
	;
	if v402 != 0 {
		v422 = v402
		goto L89
	} else {
		goto L114
	}
L114:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v409 = v405
	goto L99
L115:
	;
	goto L98
L116:
	;
	v457 = v93
	goto L88
L117:
	;
	goto L118
L118:
	;
	v78 = int32(0)
	v82 = v82 + v116
	v86 = v186
	v88 = v116
	v103 = v203
	goto L17
L119:
	;
	v457 = v448
	goto L88
L120:
	;
	if v487 != 0 {
		v1268 = v487
		goto L2
	} else {
		goto L121
	}
L121:
	;
	v494 = int32(0)
	v509 = v457
	goto L87
L122:
	;
	v592 = v523
	v593 = v184
	v594 = int32(0)
	v596 = int32(1)
	goto L53
L123:
	;
	v572 = int32(0)
	v573 = base.B2i32(v537 != v572)
	if v527 == v572 {
		goto L54
	} else {
		goto L146
	}
L124:
	;
	v535 = int32(0)
	goto L126
L125:
	;
	v535 = int32(26)
	goto L126
L126:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v535)), 0, 4)))
	if v537 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	if v207 != 0 {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	goto L129
L129:
	;
	v553 = F__Z30buf_page_verify_crypt_checksumPKhj(m, v206, v532)
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L5
	} else {
		goto L139
	}
L130:
	;
	if base.B2i32(v251 == int32(2304))|v527 != 0 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	if v540 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4))) = v206
	v570 = v184
	v571 = int32(0)
	goto L123
L133:
	;
	if v67 != 0 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	if v548 != 0 {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v206
	v570 = v184
	v571 = int32(0)
	goto L123
L136:
	;
	base.MemoryCopy(m, v528, v206, v67)
	goto L138
L137:
	;
	goto L138
L138:
	;
	v570 = v184
	v571 = int32(1)
	goto L123
L139:
	;
	if v553 == int32(0) {
		goto L49
	} else {
		goto L140
	}
L140:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v560 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v560 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v564 = int32(512) << (uint(v560) % 32)
	goto L143
L142:
	;
	v564 = v563
	goto L143
L143:
	;
	v565 = F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m, v250, v557, v558, v528, v564, v206)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L5
	} else {
		goto L144
	}
L144:
	;
	v567 = int32(1)
	if v565 != 0 {
		v1268 = v565
		goto L2
	} else {
		goto L145
	}
L145:
	;
	v570 = v567
	v571 = v567
	goto L123
L146:
	;
	v578 = v528
	v580 = v573
	v582 = v571
	goto L55
L147:
	;
	if v584 == int32(0) {
		goto L49
	} else {
		goto L148
	}
L148:
	;
	v588 = int32(1)
	v606 = v582
	v607 = v578
	v608 = v588
	v609 = v588
	v610 = v580
	goto L51
L149:
	;
	v592 = v528
	v593 = v570
	v594 = v573
	v596 = v571
	goto L53
L150:
	;
	v599 = v592
	goto L152
L151:
	;
	v599 = v206
	goto L152
L152:
	;
	if v138 != 0 {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v600 = v599
	goto L155
L154:
	;
	v600 = v206
	goto L155
L155:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v602 = F__Z21buf_page_is_corruptedbPKhj(m, v597, v600, v601)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L5
	} else {
		goto L156
	}
L156:
	;
	if v602 != 0 {
		goto L49
	} else {
		goto L157
	}
L157:
	;
	v606 = v596
	v607 = v592
	v608 = v593
	v609 = v597
	v610 = v594
	goto L51
L158:
	;
	if v614 != 0 {
		v1268 = v614
		goto L2
	} else {
		goto L159
	}
L159:
	;
	v616 = int32(1)
	if v608&v616 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v624 = base.B2i32(v621 != int32(0))
	goto L162
L161:
	;
	v624 = v616
	goto L162
L162:
	;
	if v138 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	if v606 != 0 {
		goto L170
	} else {
		goto L171
	}
L164:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v627 == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	if v630 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v634 = v633
	goto L168
L167:
	;
	v634 = v630
	goto L168
L168:
	;
	if v67 == int32(0) {
		goto L163
	} else {
		goto L169
	}
L169:
	;
	base.MemoryCopy(m, v206, v634, v67)
	goto L163
L170:
	;
	if v609 == int32(0) {
		v660 = v624
		goto L175
	} else {
		goto L176
	}
L171:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	if v639 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4))) = v607
	goto L170
L173:
	;
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v607
	goto L170
L175:
	;
	if v610 == int32(0) {
		v688 = v660
		goto L183
	} else {
		goto L184
	}
L176:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v646 = F__Z17fil_page_compressPKhPhjmb(m, v607, v55, v644, int32(512), v138)
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L5
	} else {
		goto L177
	}
L177:
	;
	v648 = int32(1)
	if v646 == int32(0) {
		v660 = v648
		goto L175
	} else {
		goto L178
	}
L178:
	;
	if v646 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	base.MemoryCopy(m, v607, v55, v646)
	goto L181
L180:
	;
	goto L181
L181:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v654 = v653 - v646
	if v654 == int32(0) {
		v660 = v648
		goto L175
	} else {
		goto L182
	}
L182:
	;
	base.MemoryFill(m, v646+v607, int32(0), v654)
	v660 = v648
	goto L175
L183:
	;
	v691 = int32(0)
	if base.B2i32(v64 == v691)|(v609^int32(1)) == v691 {
		goto L191
	} else {
		goto L192
	}
L184:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v666 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v673 = base.AtomicLoad32_16u(m, l2, int32(178))
	v675 = v673 & int32(7)
	if v675 != 0 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v678 = int32(512) << (uint(v675) % 32)
	goto L187
L186:
	;
	v678 = int32(0)
	goto L187
L187:
	;
	v681 = F__Z15fil_encrypt_bufP17fil_space_crypt_tmmPKhmPhb(m, v665, base.I32_wrap_i64(int64(base.Ui64(v666)>>(uint(int64(32))%64))), base.I32_wrap_i64(v666), v607, v678, v206, base.B2i32(v64 != int32(0)))
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L5
	} else {
		goto L188
	}
L188:
	;
	v683 = int32(1)
	if v681 != v607 {
		v688 = v683
		goto L183
	} else {
		goto L189
	}
L189:
	;
	if v67 == int32(0) {
		v688 = v683
		goto L183
	} else {
		goto L190
	}
L190:
	;
	base.MemoryCopy(m, v206, v607, v67)
	v688 = v683
	goto L183
L191:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v701 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 24, 2))))
	v702 = int32(8)
	v707 = base.I32_extend16_s(v701<<(uint(v702)%32) | int32(base.Ui32(v701)>>(uint(v702)%32)))
	if v707 < int32(0) {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	v1158 = v609
	goto L193
L193:
	;
	v1162 = v688
	v1163 = v1158
	v1167 = v250
	goto L50
L194:
	;
	v713 = v707 & int32(32767) << (uint(int32(8)) % 32)
	if base.Ui32(v713) < base.Ui32(v699) {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	v717 = v699
	goto L196
L196:
	;
	v719 = v717 - int32(4)
	v725 = base.I64_extend_i32_u(int32(-1))
	v726 = v206 + v719
	v730 = (v206 + int32(15)) & int32(-16)
	if base.Ui32(v726) < base.Ui32(v730) {
		goto L202
	} else {
		goto L203
	}
L197:
	;
	v715 = v713
	goto L199
L198:
	;
	v715 = v699
	goto L199
L199:
	;
	v717 = v715
	goto L196
L200:
	;
	v1149 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v719)), 0, 4))) = int32(base.Ui32((v1142^base.I32_rotr(v1142, int32(16)))&int32(-16711936))>>(uint(v1149)%32)) ^ base.I32_rotr(v1142, v1149)
	v1158 = int32(1)
	goto L193
L201:
	;
	v834 = v726 - v830
	if int32(16) <= v834 {
		goto L219
	} else {
		goto L220
	}
L202:
	;
	v830 = v206
	v831 = v725
	goto L201
L203:
	;
	goto L204
L204:
	;
	if v206 == v730 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v830 = v206
	v831 = v725
	goto L201
L206:
	;
	goto L207
L207:
	;
	v733 = int32(0)
	v736 = (v733 - v206) & int32(3)
	if v736 == v733 {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v206-v730) {
		v830 = v730
		v831 = v763
		goto L201
	} else {
		goto L215
	}
L209:
	;
	v760 = v206
	v763 = v725
	goto L208
L210:
	;
	goto L211
L211:
	;
	v739 = v206
	v742 = v725
	v743 = v736
	goto L212
L212:
	;
	v745 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 0, 1))))
	v752 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v745^v742&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v755 = v752 ^ int64(base.Ui64(v742)>>(uint(int64(8))%64))
	v756 = int32(1)
	v757 = v739 + v756
	v759 = v743 - v756
	if v759 != 0 {
		v739 = v757
		v742 = v755
		v743 = v759
		goto L212
	} else {
		goto L214
	}
L213:
	;
	v760 = v757
	v763 = v755
	goto L208
L214:
	;
	goto L213
L215:
	;
	v769 = v760
	v772 = v763
	goto L216
L216:
	;
	v775 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 1))))
	v776 = int64(255)
	v780 = int32(2)
	v782 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v775^v772&v776)<<(uint(v780)%32))), 16320896, 4))))
	v783 = int64(8)
	v785 = v782 ^ int64(base.Ui64(v772)>>(uint(v783)%64))
	v790 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769+int32(1))), 0, 1))))
	v797 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v790^v785&v776)<<(uint(v780)%32))), 16320896, 4))))
	v798 = int64(base.Ui64(v785)>>(uint(v783)%64)) ^ v797
	v803 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769+v780)), 0, 1))))
	v810 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v803^v798&v776)<<(uint(v780)%32))), 16320896, 4))))
	v811 = int64(base.Ui64(v798)>>(uint(v783)%64)) ^ v810
	v816 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769+int32(3))), 0, 1))))
	v823 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v816^v811&v776)<<(uint(v780)%32))), 16320896, 4))))
	v824 = int64(base.Ui64(v811)>>(uint(v783)%64)) ^ v823
	v826 = v769 + int32(4)
	if v826 != v730 {
		v769 = v826
		v772 = v824
		goto L216
	} else {
		goto L218
	}
L217:
	;
	v830 = v730
	v831 = v824
	goto L201
L218:
	;
	goto L217
L219:
	;
	v839 = base.I32_wrap_i64(v831)
	v841 = v830
	v843 = v726 - v830
	goto L222
L220:
	;
	v960 = v830
	v961 = v831
	v962 = v834
	goto L221
L221:
	;
	if int32(8) <= v962 {
		goto L225
	} else {
		goto L226
	}
L222:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841+int32(12))), 0, 4)))
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841+int32(8))), 0, 4)))
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841+int32(4))), 0, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 4)))
	v855 = v854 ^ v839
	v856 = int32(6)
	v858 = int32(1020)
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v855)>>(uint(v856)%32))&v858)), 16322944, 4)))
	v861 = int32(255)
	v863 = int32(2)
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855&v861<<(uint(v863)%32))), 16321920, 4)))
	v867 = int32(14)
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v855)>>(uint(v867)%32))&v858)), 16323968, 4)))
	v873 = int32(22)
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v855)>>(uint(v873)%32))&v858)), 16320896, 4)))
	v879 = v853 ^ (v860 ^ v865 ^ v871 ^ v877)
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v879)>>(uint(v856)%32))&v858)), 16322944, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879&v861<<(uint(v863)%32))), 16321920, 4)))
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v879)>>(uint(v867)%32))&v858)), 16323968, 4)))
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v879)>>(uint(v873)%32))&v858)), 16320896, 4)))
	v903 = v850 ^ (v884 ^ v889 ^ v895 ^ v901)
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v903)>>(uint(v856)%32))&v858)), 16322944, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903&v861<<(uint(v863)%32))), 16321920, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v903)>>(uint(v867)%32))&v858)), 16323968, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v903)>>(uint(v873)%32))&v858)), 16320896, 4)))
	v927 = v847 ^ (v908 ^ v913 ^ v919 ^ v925)
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v927)>>(uint(v856)%32))&v858)), 16322944, 4)))
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927&v861<<(uint(v863)%32))), 16321920, 4)))
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v927)>>(uint(v867)%32))&v858)), 16323968, 4)))
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v927)>>(uint(v873)%32))&v858)), 16320896, 4)))
	v950 = v932 ^ v937 ^ v943 ^ v949
	v951 = int32(16)
	v952 = v841 + v951
	v954 = v843 - v951
	if int32(15) < v954 {
		v839 = v950
		v841 = v952
		v843 = v954
		goto L222
	} else {
		goto L224
	}
L223:
	;
	v960 = v952
	v961 = base.I64_extend_i32_u(v950)
	v962 = v954
	goto L221
L224:
	;
	goto L223
L225:
	;
	v968 = base.I32_wrap_i64(v961)
	v970 = v960
	v972 = v726 - v960
	goto L228
L226:
	;
	v1035 = v960
	v1036 = v961
	goto L227
L227:
	;
	if v1035 == v726 {
		v1137 = v1036
		goto L231
	} else {
		goto L232
	}
L228:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(4))), 0, 4)))
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 4)))
	v978 = v977 ^ v968
	v979 = int32(6)
	v981 = int32(1020)
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v978)>>(uint(v979)%32))&v981)), 16322944, 4)))
	v984 = int32(255)
	v986 = int32(2)
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978&v984<<(uint(v986)%32))), 16321920, 4)))
	v990 = int32(14)
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v978)>>(uint(v990)%32))&v981)), 16323968, 4)))
	v996 = int32(22)
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v978)>>(uint(v996)%32))&v981)), 16320896, 4)))
	v1002 = v976 ^ (v983 ^ v988 ^ v994 ^ v1000)
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1002)>>(uint(v979)%32))&v981)), 16322944, 4)))
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002&v984<<(uint(v986)%32))), 16321920, 4)))
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1002)>>(uint(v990)%32))&v981)), 16323968, 4)))
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1002)>>(uint(v996)%32))&v981)), 16320896, 4)))
	v1025 = v1007 ^ v1012 ^ v1018 ^ v1024
	v1026 = int32(8)
	v1027 = v970 + v1026
	v1029 = v972 - v1026
	if int32(7) < v1029 {
		v968 = v1025
		v970 = v1027
		v972 = v1029
		goto L228
	} else {
		goto L230
	}
L229:
	;
	v1035 = v1027
	v1036 = base.I64_extend_i32_u(v1025)
	goto L227
L230:
	;
	goto L229
L231:
	;
	v1142 = base.I32_wrap_i64(v1137) ^ int32(-1)
	goto L200
L232:
	;
	v1042 = (v726 - v1035) & int32(3)
	if v1042 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1035-v726) {
		v1137 = v1069
		goto L231
	} else {
		goto L240
	}
L234:
	;
	v1066 = v1035
	v1069 = v1036
	goto L233
L235:
	;
	goto L236
L236:
	;
	v1045 = v1035
	v1048 = v1036
	v1049 = v1042
	goto L237
L237:
	;
	v1051 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 0, 1))))
	v1058 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1051^v1048&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1061 = v1058 ^ int64(base.Ui64(v1048)>>(uint(int64(8))%64))
	v1062 = int32(1)
	v1063 = v1045 + v1062
	v1065 = v1049 - v1062
	if v1065 != 0 {
		v1045 = v1063
		v1048 = v1061
		v1049 = v1065
		goto L237
	} else {
		goto L239
	}
L238:
	;
	v1066 = v1063
	v1069 = v1061
	goto L233
L239:
	;
	goto L238
L240:
	;
	v1075 = v1066
	v1078 = v1069
	goto L241
L241:
	;
	v1081 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 0, 1))))
	v1082 = int64(255)
	v1086 = int32(2)
	v1088 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1081^v1078&v1082)<<(uint(v1086)%32))), 16320896, 4))))
	v1089 = int64(8)
	v1091 = v1088 ^ int64(base.Ui64(v1078)>>(uint(v1089)%64))
	v1096 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(1))), 0, 1))))
	v1103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1096^v1091&v1082)<<(uint(v1086)%32))), 16320896, 4))))
	v1104 = int64(base.Ui64(v1091)>>(uint(v1089)%64)) ^ v1103
	v1109 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+v1086)), 0, 1))))
	v1116 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1109^v1104&v1082)<<(uint(v1086)%32))), 16320896, 4))))
	v1117 = int64(base.Ui64(v1104)>>(uint(v1089)%64)) ^ v1116
	v1122 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(3))), 0, 1))))
	v1129 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1122^v1117&v1082)<<(uint(v1086)%32))), 16320896, 4))))
	v1130 = int64(base.Ui64(v1117)>>(uint(v1089)%64)) ^ v1129
	v1132 = v1075 + int32(4)
	if v1132 != v726 {
		v1075 = v1132
		v1078 = v1130
		goto L241
	} else {
		goto L243
	}
L242:
	;
	v1137 = v1130
	goto L231
L243:
	;
	goto L242
L244:
	;
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))) = v1194
	v1198 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1192, v33+int32(8))
	mBase = m.M
	v1199 = m.ExcPending
	if v1199 != 0 {
		goto L5
	} else {
		goto L245
	}
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(8924124)
	v1202 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1198, v33)
	mBase = m.M
	v1203 = m.ExcPending
	if v1203 != 0 {
		goto L5
	} else {
		goto L246
	}
L246:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8))) = v160
	v1205 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v1202, v33)
	mBase = m.M
	v1206 = m.ExcPending
	if v1206 != 0 {
		goto L5
	} else {
		goto L247
	}
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 172, 4))) = int32(8916525)
	v1211 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1205, v33+int32(172))
	mBase = m.M
	v1212 = m.ExcPending
	if v1212 != 0 {
		goto L5
	} else {
		goto L248
	}
L248:
	;
	v1215 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v1211, v33+int32(160))
	mBase = m.M
	v1216 = m.ExcPending
	if v1216 != 0 {
		goto L5
	} else {
		goto L249
	}
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 172, 4))) = int32(8852594)
	v1221 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1215, v33+int32(172))
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L5
	} else {
		goto L250
	}
L250:
	;
	goto L4
L251:
	;
	return int32(0)
L252:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L253:
	;
	v1268 = int32(37)
	goto L2
L254:
	;
	v1310 = v1268
	goto L1
L255:
	;
	F_dlfree(m, v55)
	mBase = m.M
	goto L254
L256:
	;
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1297 == int32(0) {
		goto L255
	} else {
		goto L257
	}
L257:
	;
	v1301 = F_malloc_usable_size(m, v55)
	mBase = m.M
	v1304 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1301))
	goto L255
}
func F__ZN13SysTablespace15check_file_specEPbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v102 int32
	_ = v102
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v117 int32
	_ = v117
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v208 int32
	_ = v208
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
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
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int64
	_ = v294
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int64
	_ = v347
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int64
	_ = v383
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int64
	_ = v453
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int64
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int64
	_ = v537
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int64
	_ = v572
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int64
	_ = v650
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v703 int64
	_ = v703
	var v707 int32
	_ = v707
	var v711 int32
	_ = v711
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v735 int32
	_ = v735
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v768 int32
	_ = v768
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(160)
	m.G0 = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v4)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = v19 - v20
	v23 = base.I32_div_s(v21, int32(208))
	if base.Ui32(int32(1000)) <= base.Ui32(v23) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(160)
	return v768
L2:
	;
	F__ZN2ib5errorD2Ev(m, v33)
	mBase = m.M
	v761 = m.ExcPending
	if v761 != 0 {
		goto L6
	} else {
		goto L201
	}
L3:
	;
	v27 = v15 + int32(16)
	base.MemoryFill(m, v27, int32(0), int32(140))
	v33 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v27)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v67 != 0 {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8916194)
	goto L8
L8:
	;
	v41 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v33, v15+int32(156))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v60 = int32(m.ExcTag)
	v61 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN2ib5errorD2Ev(m, v33)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L6
	} else {
		goto L14
	}
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v47 = base.I32_div_s(v43-v44, int32(208))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v47
	v51 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v41, v15+int32(12))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8853398)
	v57 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v51, v15+int32(156))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L2
L14:
	;
	{
		m.ExcTag = uint32(v60)
		m.ExcVals[0] = uint64(v61)
		m.ExcPending = 1
	}
	goto L6
L15:
	;
	F__ZN2ib5errorD2Ev(m, v181)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L6
	} else {
		goto L200
	}
L16:
	;
	if v19 != v20 {
		goto L42
	} else {
		goto L43
	}
L17:
	;
	if v19 == v20 {
		v165 = v4
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(base.Ui32(l2)>>(uint(v171)%32))) <= base.Ui32(v165) {
		goto L16
	} else {
		goto L30
	}
L19:
	;
	v69 = int32(208)
	v70 = v21 - v69
	v72 = base.I32_div_u_s(v70, v69)
	if base.Ui32(int32(624)) <= base.Ui32(v70) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v78 = v72 + int32(1)
	v80 = v78 & int32(67108860)
	v88 = v80
	v91 = v20 + int32(644)
	v94, v94__h = 0x0, 0x0
	goto L23
L21:
	;
	v132 = v20
	v134 = v4
	goto L22
L22:
	;
	v144 = v132
	v146 = v134
	goto L27
L23:
	;
	v102 = int32(0)
	v113, v113__h = base.Simd_p_fx176(m, v91-int32(624), v91-int32(416), v91-int32(208), v91, v94, v94__h)
	v117 = v88 - int32(4)
	if v117 != 0 {
		v88 = v117
		v91 = v91 + int32(832)
		v94, v94__h = v113, v113__h
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v120, v120__h = base.Simd_p_fx96(m, v113, v113__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v120, v120__h)
	v125 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v80 == v78 {
		v165 = v125
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v132 = v20 + v80*int32(208)
	v134 = v125
	goto L22
L27:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(20))), 0, 4)))
	v154 = v153 + v146
	v156 = v144 + int32(208)
	if v156 != v19 {
		v144 = v156
		v146 = v154
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v165 = v154
	goto L18
L29:
	;
	goto L28
L30:
	;
	v175 = v15 + int32(16)
	base.MemoryFill(m, v175, int32(0), int32(140))
	v181 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v175)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8916246)
	goto L32
L32:
	;
	v187 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v181, v15+int32(156))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v203 = int32(m.ExcTag)
	v204 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN2ib5errorD2Ev(m, v181)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L6
	} else {
		goto L38
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(base.Ui32(l2) >> (uint(int32(20)) % 32))
	v194 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v187, v15+int32(12))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8796621)
	v200 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v194, v15+int32(156))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L15
L38:
	;
	{
		m.ExcTag = uint32(v203)
		m.ExcVals[0] = uint64(v204)
		m.ExcPending = 1
	}
	goto L6
L39:
	;
	if v406 != int32(1000) {
		v768 = v406
		goto L1
	} else {
		goto L198
	}
L40:
	;
	F__ZN2ib5errorD2Ev(m, v619)
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L6
	} else {
		goto L197
	}
L41:
	;
	F__ZN2ib5errorD2Ev(m, v666)
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L6
	} else {
		goto L196
	}
L42:
	;
	v230 = v20
	goto L45
L43:
	;
	goto L44
L44:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892492), int32(8705450), int32(836))
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L6
	} else {
		goto L195
	}
L45:
	;
	v236 = v15 + int32(12)
	v237 = m.G0
	v239 = v237 - int32(4224)
	m.G0 = v239
	v242 = v239 + int32(152)
	v243 = int32(0)
	base.MemoryFill(m, v242, v243, int32(4064))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	v258 = F__Z18os_file_get_statusPKcP14os_file_stat_tbb(m, v246, v242, int32(1), (v250^int32(-1))&base.B2i32(v254 != v243))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L6
	} else {
		goto L47
	}
L46:
	;
	v768 = int32(0)
	goto L1
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = int32(0)
	if v258 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	m.G0 = v239 + int32(4224)
	if v406 != 0 {
		goto L95
	} else {
		goto L96
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v402
	v406 = int32(11)
	goto L48
L50:
	;
	F__ZN2ib5errorD2Ev(m, v271)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L6
	} else {
		goto L93
	}
L51:
	;
	if v258 != int32(1000) {
		v406 = v258
		goto L48
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4152, 4)))
	if v300 == int32(1) {
		goto L64
	} else {
		goto L65
	}
L54:
	;
	v265 = v239 + int32(12)
	base.MemoryFill(m, v265, int32(0), int32(140))
	v271 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v265)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4220, 4))) = int32(8910242)
	goto L56
L56:
	;
	v277 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v271, v239+int32(4220))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v293 = int32(m.ExcTag)
	v294 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v239
	F__ZN2ib5errorD2Ev(m, v271)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L6
	} else {
		goto L62
	}
L59:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 4))) = v279
	v283 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v277, v239+int32(8))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4220, 4))) = int32(8475464)
	v289 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v283, v239+int32(4220))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L50
L62:
	;
	{
		m.ExcTag = uint32(v293)
		m.ExcVals[0] = uint64(v294)
		m.ExcPending = 1
	}
	goto L6
L63:
	;
	F__ZN2ib5errorD2Ev(m, v312)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L6
	} else {
		goto L92
	}
L64:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4208, 1))))
	if v304 != 0 {
		v406 = int32(0)
		goto L48
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v354 = v239 + int32(12)
	base.MemoryFill(m, v354, int32(0), int32(140))
	v360 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v354)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L6
	} else {
		goto L83
	}
L67:
	;
	v306 = v239 + int32(12)
	base.MemoryFill(m, v306, int32(0), int32(140))
	v312 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v306)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L6
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4220, 4))) = int32(8641593)
	goto L69
L69:
	;
	v318 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v312, v239+int32(4220))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v346 = int32(m.ExcTag)
	v347 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v239
	F__ZN2ib5errorD2Ev(m, v312)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L6
	} else {
		goto L82
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4220, 4))) = int32(8911145)
	v324 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v318, v239+int32(4220))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 4))) = v326
	v330 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v324, v239+int32(8))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L71
	} else {
		goto L74
	}
L74:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v333 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	if v336 != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v339 = int32(8642663)
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4220, 4))) = v339
	v343 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v330, v239+int32(4220))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L71
	} else {
		goto L81
	}
L78:
	;
	v337 = int32(8642663)
	goto L80
L79:
	;
	v337 = int32(8648975)
	goto L80
L80:
	;
	v339 = v337
	goto L77
L81:
	;
	goto L63
L82:
	;
	{
		m.ExcTag = uint32(v346)
		m.ExcVals[0] = uint64(v347)
		m.ExcPending = 1
	}
	goto L6
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4220, 4))) = int32(8910880)
	goto L84
L84:
	;
	v366 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v360, v239+int32(4220))
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	F__ZN2ib5errorD2Ev(m, v360)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L6
	} else {
		goto L91
	}
L86:
	;
	v382 = int32(m.ExcTag)
	v383 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v239
	F__ZN2ib5errorD2Ev(m, v360)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L6
	} else {
		goto L90
	}
L87:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 4))) = v368
	v372 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v366, v239+int32(8))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4220, 4))) = int32(8847871)
	v378 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v372, v239+int32(4220))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L85
L90:
	;
	{
		m.ExcTag = uint32(v382)
		m.ExcVals[0] = uint64(v383)
		m.ExcPending = 1
	}
	goto L6
L91:
	;
	v402 = int32(3)
	goto L49
L92:
	;
	v402 = int32(2)
	goto L49
L93:
	;
	v402 = int32(1)
	goto L49
L94:
	;
	v735 = v230 + int32(208)
	if v735 != v19 {
		v230 = v735
		goto L45
	} else {
		goto L194
	}
L95:
	;
	if v406 == int32(1502) {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v656 == int32(1) {
		goto L175
	} else {
		goto L176
	}
L98:
	;
	v414 = m.G0
	v416 = v414 - int32(160)
	m.G0 = v416
	v418 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 44, 1))) = uint8(v418)
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	if v420 != 0 {
		goto L104
	} else {
		goto L105
	}
L99:
	;
	goto L100
L100:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v609 != int32(2) {
		goto L39
	} else {
		goto L160
	}
L101:
	;
	m.G0 = v416 + int32(160)
	if v601 == int32(0) {
		goto L94
	} else {
		goto L159
	}
L102:
	;
	F__ZN2ib5errorD2Ev(m, v430)
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L6
	} else {
		goto L158
	}
L103:
	;
	F__ZN2ib5errorD2Ev(m, v471)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L6
	} else {
		goto L157
	}
L104:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v500 == v230 {
		goto L131
	} else {
		goto L132
	}
L105:
	;
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v422 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v424 = v416 + int32(16)
	base.MemoryFill(m, v424, int32(0), int32(140))
	v430 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v424)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L6
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v460 == int32(0) {
		goto L104
	} else {
		goto L117
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 156, 4))) = int32(8910577)
	goto L110
L110:
	;
	v436 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v430, v416+int32(156))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v452 = int32(m.ExcTag)
	v453 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v416
	F__ZN2ib5errorD2Ev(m, v430)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L6
	} else {
		goto L116
	}
L113:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 12, 4))) = v438
	v442 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v436, v416+int32(12))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 156, 4))) = int32(8453459)
	v448 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v442, v416+int32(156))
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L112
	} else {
		goto L115
	}
L115:
	;
	goto L102
L116:
	;
	{
		m.ExcTag = uint32(v452)
		m.ExcVals[0] = uint64(v453)
		m.ExcPending = 1
	}
	goto L6
L117:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v463 != 0 {
		goto L104
	} else {
		goto L118
	}
L118:
	;
	v465 = v416 + int32(16)
	base.MemoryFill(m, v465, int32(0), int32(140))
	v471 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v465)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L6
	} else {
		goto L119
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 156, 4))) = int32(8910577)
	goto L120
L120:
	;
	v477 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v471, v416+int32(156))
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v493 = int32(m.ExcTag)
	v494 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v416
	F__ZN2ib5errorD2Ev(m, v471)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L6
	} else {
		goto L126
	}
L123:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 12, 4))) = v479
	v483 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v477, v416+int32(12))
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 156, 4))) = int32(8453421)
	v489 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v483, v416+int32(156))
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L122
	} else {
		goto L125
	}
L125:
	;
	goto L103
L126:
	;
	{
		m.ExcTag = uint32(v493)
		m.ExcVals[0] = uint64(v494)
		m.ExcPending = 1
	}
	goto L6
L127:
	;
	v589 = int32(0)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 32, 4)))
	switch v590 {
	case 0:
		goto L156
	case 1, 2:
		goto L155
	default:
		v601 = v589
		goto L101
	}
L128:
	;
	F__ZN2ib4infoD2Ev(m, v515)
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L6
	} else {
		goto L154
	}
L129:
	;
	F__ZN2ib4infoD2Ev(m, v550)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L6
	} else {
		goto L153
	}
L130:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8707885), int32(8705450), int32(749))
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L6
	} else {
		goto L152
	}
L131:
	;
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v502 == int32(1) {
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v544 = v416 + int32(16)
	base.MemoryFill(m, v544, int32(0), int32(140))
	v550 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v544)
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L6
	} else {
		goto L144
	}
L134:
	;
	v505 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v505)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v507 != 0 {
		goto L127
	} else {
		goto L135
	}
L135:
	;
	v509 = v416 + int32(16)
	base.MemoryFill(m, v509, int32(0), int32(140))
	v515 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v509)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L6
	} else {
		goto L136
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 156, 4))) = int32(8910827)
	goto L137
L137:
	;
	v521 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v515, v416+int32(156))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v536 = int32(m.ExcTag)
	v537 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v416
	F__ZN2ib4infoD2Ev(m, v515)
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L6
	} else {
		goto L143
	}
L140:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 12, 4))) = v523
	v527 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v521, v416+int32(12))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 156, 4))) = int32(8914158)
	v533 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v527, v416+int32(156))
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L139
	} else {
		goto L142
	}
L142:
	;
	goto L128
L143:
	;
	{
		m.ExcTag = uint32(v536)
		m.ExcVals[0] = uint64(v537)
		m.ExcPending = 1
	}
	goto L6
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 156, 4))) = int32(8910794)
	goto L145
L145:
	;
	v556 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v550, v416+int32(156))
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v571 = int32(m.ExcTag)
	v572 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v416
	F__ZN2ib4infoD2Ev(m, v550)
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L6
	} else {
		goto L151
	}
L148:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 12, 4))) = v558
	v562 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v556, v416+int32(12))
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 156, 4))) = int32(8861881)
	v568 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v562, v416+int32(156))
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L147
	} else {
		goto L150
	}
L150:
	;
	goto L129
L151:
	;
	{
		m.ExcTag = uint32(v571)
		m.ExcVals[0] = uint64(v572)
		m.ExcPending = 1
	}
	goto L6
L152:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L153:
	;
	goto L127
L154:
	;
	goto L127
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4))) = int32(3)
	v601 = v589
	goto L101
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4))) = int32(0)
	v601 = v589
	goto L101
L157:
	;
	v601 = int32(11)
	goto L101
L158:
	;
	v601 = int32(11)
	goto L101
L159:
	;
	v768 = v601
	goto L1
L160:
	;
	v613 = v15 + int32(16)
	base.MemoryFill(m, v613, int32(0), int32(140))
	v619 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v613)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L6
	} else {
		goto L161
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8910880)
	goto L162
L162:
	;
	v625 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v619, v15+int32(156))
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v649 = int32(m.ExcTag)
	v650 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN2ib5errorD2Ev(m, v619)
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L6
	} else {
		goto L174
	}
L165:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v629
	v633 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v625, v15+int32(8))
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v636 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v639 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	if v639 != 0 {
		goto L170
	} else {
		goto L171
	}
L168:
	;
	v642 = int32(8642663)
	goto L169
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = v642
	v646 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v633, v15+int32(156))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L164
	} else {
		goto L173
	}
L170:
	;
	v640 = int32(8642663)
	goto L172
L171:
	;
	v640 = int32(8648975)
	goto L172
L172:
	;
	v642 = v640
	goto L169
L173:
	;
	goto L40
L174:
	;
	{
		m.ExcTag = uint32(v649)
		m.ExcVals[0] = uint64(v650)
		m.ExcPending = 1
	}
	goto L6
L175:
	;
	v660 = v15 + int32(16)
	base.MemoryFill(m, v660, int32(0), int32(140))
	v666 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v660)
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L6
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	v711 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(44))), 0, 1))) = uint8(v711)
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(32))), 0, 4)))
	switch v716 {
	case 0:
		goto L190
	case 1, 2:
		v722 = int32(3)
		goto L189
	default:
		goto L188
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8910880)
	goto L179
L179:
	;
	v672 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v666, v15+int32(156))
	mBase = m.M
	v673 = m.ExcPending
	if v673 != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v702 = int32(m.ExcTag)
	v703 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN2ib5errorD2Ev(m, v666)
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L6
	} else {
		goto L187
	}
L182:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v674
	v678 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v672, v15+int32(8))
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8910039)
	v684 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v678, v15+int32(156))
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		goto L181
	} else {
		goto L184
	}
L184:
	;
	v686 = int32(4)
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+v686)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v688
	v692 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v684, v15+v686)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L181
	} else {
		goto L185
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8831311)
	v698 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v692, v15+int32(156))
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L181
	} else {
		goto L186
	}
L186:
	;
	goto L41
L187:
	;
	{
		m.ExcTag = uint32(v702)
		m.ExcVals[0] = uint64(v703)
		m.ExcPending = 1
	}
	goto L6
L188:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(base.B2i32(v716 == int32(1)))
	goto L94
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(16))), 0, 4))) = v722
	goto L188
L190:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v230 == v719 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v721 = int32(2)
	goto L193
L192:
	;
	v721 = int32(1)
	goto L193
L193:
	;
	v722 = v721
	goto L189
L194:
	;
	goto L46
L195:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L196:
	;
	v768 = int32(11)
	goto L1
L197:
	;
	goto L39
L198:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8762005), int32(8705450), int32(867))
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L6
	} else {
		goto L199
	}
L199:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L200:
	;
	v768 = int32(11)
	goto L1
L201:
	;
	v768 = int32(11)
	goto L1
}
func F__ZN14Gtid_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
	return v2&int32(2) + int32(19)
}
func F__ZN14PolyLock_mutex6rdlockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = F___pthread_mutex_lock(m, v2)
	mBase = m.M
	return
}
func F__ZN14store_key_item10copy_innerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
		if v17 == int32(1) {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 4)))
			m.T0[v20].(func(*base.Module, int32, int32))(m, v15, v14)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16248, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 556, 4)))
				v33 = base.B2i32(v30 == int32(5))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
				if v35 != 0 {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 102, 1))))
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
					v41 = v36 & v37
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 506, 1))))
					v41 = v40
				}
				if v41&int32(255) != 0 {
					v47 = int32(1)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 74, 1))))
					v47 = v46
				}
				v48 = int32(1)
				v49 = v47 & v48
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v49)
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
				if v53 != 0 {
					v54 = v48
				} else {
					v54 = v33
				}
				if base.Ui32(int32(2)) < base.Ui32(v33) {
					v57 = v48
				} else {
					v57 = v54
				}
				return v57
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, v15, v14, int32(1))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v33 = v25
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16248, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 556, 4)))
					v33 = base.B2i32(v30 == int32(5))
				}
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
				if v35 != 0 {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 102, 1))))
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
					v41 = v36 & v37
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 506, 1))))
					v41 = v40
				}
				if v41&int32(255) != 0 {
					v47 = int32(1)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 74, 1))))
					v47 = v46
				}
				v48 = int32(1)
				v49 = v47 & v48
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v49)
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
				if v53 != 0 {
					v54 = v48
				} else {
					v54 = v33
				}
				if base.Ui32(int32(2)) < base.Ui32(v33) {
					v57 = v48
				} else {
					v57 = v54
				}
				return v57
			}
		}
	}
}
func F__ZN15Alter_table_ctxC2EP3THDP10TABLE_LISTjPK25st_mysql_const_lex_stringS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v150 int64
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int64
	_ = v168
	var v171 int64
	_ = v171
	var v173 int64
	_ = v173
	var v177 int64
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int64
	_ = v185
	var v188 int64
	_ = v188
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v200 int64
	_ = v200
	var v202 int64
	_ = v202
	var v206 int64
	_ = v206
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int64
	_ = v329
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390, v390__h uint64
	_, _ = v390, v390__h
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v8
	v16, v16__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(12), v16, v16__h)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v19
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 582, 1))) = uint8(v8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4))) = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1108, 1))) = uint8(v8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 1))) = uint8(v8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 591, 4))) = v8
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v37
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v39
	v44 = l0 + int32(20)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v46 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v49 = l2 + int32(44)
	goto L3
L2:
	;
	v49 = v44
	goto L3
L3:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8))) = v50
	v52 = base.I32_wrap_i64(v19)
	if v52 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v76 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v55 = int64(32)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 108, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v54, v52, base.I32_wrap_i64(int64(base.Ui64(v19)>>(uint(v55)%64))), base.I32_wrap_i64(v37), base.I32_wrap_i64(int64(base.Ui64(v37)>>(uint(v55)%64))), int32(0))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v73 = v37
	goto L7
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v73
	goto L4
L8:
	;
	return int32(0)
L9:
	;
	if v65 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 8)))
	v73 = v71
	goto L7
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(193)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = l0 + int32(1508)
	F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc(m, l1, l0+int32(68), int32(8529984))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L8
	} else {
		goto L33
	}
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v206
	goto L11
L13:
	;
	v78 = l0 + int32(1308)
	v80 = l0 + int32(1108)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	switch v82 - int32(1) {
	case 0:
		goto L19
	case 1:
		goto L18
	default:
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v200
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8)))
	v206 = v202
	goto L12
L16:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v179 != v180 {
		goto L11
	} else {
		goto L30
	}
L17:
	;
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v173
	v177 = v173
	goto L16
L18:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v127 != v128 {
		goto L25
	} else {
		goto L26
	}
L19:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v85 != v86 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 104, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v89, v85, v90, v80, int32(192))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L8
	} else {
		goto L23
	}
L21:
	;
	v107 = v76
	goto L22
L22:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 104, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 36, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v109, v107, v110, v78, int32(192))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L8
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v94
	v98 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v94)), 0, 1))) = uint8(v98)
	v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = base.I64_extend_i32_u(v80) | v101<<(uint(int64(32))%64)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v107 = v106
	goto L22
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4))) = v114
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v114)), 0, 1))) = uint8(v118)
	v121 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4))))
	v124 = base.I64_extend_i32_u(v78) | v121<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v124
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v124
	v177 = v124
	goto L16
L25:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 104, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 36, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v131, v127, v132, v80, int32(192))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L8
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v150
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 104, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 36, 4)))
	v161 = m.T0[v160].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v153, base.I32_wrap_i64(v150), base.I32_wrap_i64(int64(base.Ui64(v150)>>(uint(int64(32))%64))), v78, int32(192))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L8
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v136
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v136)), 0, 1))) = uint8(v140)
	v143 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = base.I64_extend_i32_u(v80) | v143<<(uint(int64(32))%64)
	goto L27
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4))) = v161
	v165 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v161)), 0, 1))) = uint8(v165)
	v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4))))
	v171 = base.I64_extend_i32_u(v78) | v168<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v171
	v177 = v171
	goto L16
L30:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v185 = int64(32)
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 108, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v183, base.I32_wrap_i64(v177), base.I32_wrap_i64(int64(base.Ui64(v177)>>(uint(v185)%64))), base.I32_wrap_i64(v188), base.I32_wrap_i64(int64(base.Ui64(v188)>>(uint(v185)%64))), int32(0))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L8
	} else {
		goto L31
	}
L31:
	;
	if v196 != 0 {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v198
	v206 = v198
	goto L12
L33:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 552, 4)))
	if v226 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v384
	if v384 != 0 {
		goto L65
	} else {
		goto L66
	}
L35:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v236 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l0+int32(1701), int32(512), v232, v233, int32(8951523), int32(0))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L8
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v265 = m.G0
	v267 = v265 - int32(32)
	m.G0 = v267
	v270 = l0 + int32(2727)
	v271 = int32(27403808)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 36, 4)))
	if v275 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v245 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l0+int32(2214), int32(512), v241, v242, int32(8951523), int32(0))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v254 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l0+int32(595), int32(512), v250, v251, int32(27399392), int32(0))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L8
	} else {
		goto L40
	}
L40:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v263 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l0+int32(2727), int32(512), v259, v260, int32(8951523), int32(3))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L8
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	goto L51
L43:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 28, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v300 = v279
	goto L42
L44:
	;
	goto L45
L45:
	;
	v281 = int32(27403848)
	v282 = F___pthread_mutex_lock(m, v281)
	mBase = m.M
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 28, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 32, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283+v284<<(uint(int32(2))%32))), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 36, 4)))
	if v284 != v292 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v294 = v284 + int32(1)
	goto L48
L47:
	;
	v294 = int32(0)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 32, 4))) = v294
	v296 = F___pthread_mutex_unlock(m, v281)
	mBase = m.M
	v300 = v288
	goto L42
L49:
	;
	v323 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v323)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10332, 4)))
	v326 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10332, 4))) = v325 + v326
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10312, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(24))), 0, 4))) = v325
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(16))), 0, 8))) = v329
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396192, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 8, 4))) = v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4))) = int32(8642653)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4))) = int32(8573955)
	v344 = v319 + v326
	v349 = F_my_snprintf(m, v344, l0+int32(3240)-v344, int32(8421948), v267)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L8
	} else {
		goto L56
	}
L50:
	;
	goto L49
L51:
	;
	v305 = v270
	v306 = v300
	v307 = int32(511)
	goto L52
L52:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))) = uint8(v309)
	if v309 == int32(0) {
		v319 = v305
		goto L50
	} else {
		goto L54
	}
L53:
	;
	v319 = v314
	goto L50
L54:
	;
	v313 = int32(1)
	v314 = v305 + v313
	v318 = v307 - v313
	if v318 != 0 {
		v305 = v314
		v306 = v306 + v313
		v307 = v318
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v352 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519880, 0, 4)))
	v360 = int32(0)
	goto L61
L58:
	;
	goto L59
L59:
	;
	v369 = F_unpack_filename(m, v270, v270)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L8
	} else {
		goto L64
	}
L60:
	;
	goto L59
L61:
	;
	v362 = v344 + v360
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v363)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))) = uint8(v365)
	if v365 != 0 {
		v360 = v360 + int32(1)
		goto L61
	} else {
		goto L63
	}
L62:
	;
	goto L60
L63:
	;
	goto L62
L64:
	;
	m.G0 = v267 + int32(32)
	v374 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 594, 1))) = uint8(v374)
	goto L34
L65:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 236, 4)))
	base.Simd_p_fx342(m, v388, l0)
	goto L67
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = l0 + int32(180)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 816, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32) int32)(m, v397)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L8
	} else {
		goto L68
	}
L68:
	;
	v403 = l0 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v403
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 1))) = uint8(v400)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 444, 4)))
	v410 = m.T0[v409].(func(*base.Module, int32) int32)(m, v407)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L8
	} else {
		goto L69
	}
L69:
	;
	goto L72
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0 + int32(388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v434 - v403
	return l0
L71:
	;
	goto L70
L72:
	;
	v414 = v403
	v415 = v410
	v416 = int32(191)
	goto L75
L74:
	;
	v432 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))) = uint8(v432)
	v434 = v423
	goto L71
L75:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 1))) = uint8(v418)
	if v418 == int32(0) {
		v434 = v414
		goto L71
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	v422 = int32(1)
	v423 = v414 + v422
	v427 = v416 - v422
	if v427 != 0 {
		v414 = v423
		v415 = v415 + v422
		v416 = v427
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
}
func F__ZN15Cached_item_strD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16770564)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))))
	if v8 == int32(1) {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN15Gtid_index_base10alloc_pageEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412608, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v11 = F_my_malloc(m, v7+int32(8), int32(32))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, l0, int32(8654161))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				return v11
			}
		} else {
			return v11
		}
	}
}
func F__ZN15LEX_MASTER_INFOD2Ev(m *base.Module, l0 int32) {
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
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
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
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L4
L2:
	;
	goto L3
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v17 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	m.T0[v6].(func(*base.Module, int32))(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	return
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	goto L13
L11:
	;
	goto L12
L12:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v28 != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	m.T0[v17].(func(*base.Module, int32))(m, v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	goto L21
L19:
	;
	goto L20
L20:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v39 != 0 {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	m.T0[v28].(func(*base.Module, int32))(m, v29)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L8
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	goto L29
L27:
	;
	goto L28
L28:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v50 != 0 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	m.T0[v39].(func(*base.Module, int32))(m, v40)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L8
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	goto L37
L35:
	;
	goto L36
L36:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v61 != 0 {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	m.T0[v50].(func(*base.Module, int32))(m, v51)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L8
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	goto L45
L43:
	;
	goto L44
L44:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v72 != 0 {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	m.T0[v61].(func(*base.Module, int32))(m, v62)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L44
L47:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L8
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	goto L53
L51:
	;
	goto L52
L52:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	if v83 != 0 {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	m.T0[v72].(func(*base.Module, int32))(m, v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L8
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	goto L61
L59:
	;
	goto L60
L60:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v94 != 0 {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	m.T0[v83].(func(*base.Module, int32))(m, v84)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L60
L63:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L8
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	goto L69
L67:
	;
	goto L68
L68:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v105 != 0 {
		goto L74
	} else {
		goto L75
	}
L69:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	m.T0[v94].(func(*base.Module, int32))(m, v95)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L68
L71:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L8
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
	goto L77
L75:
	;
	goto L76
L76:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v116 != 0 {
		goto L82
	} else {
		goto L83
	}
L77:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	m.T0[v105].(func(*base.Module, int32))(m, v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L8
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L82:
	;
	goto L85
L83:
	;
	goto L84
L84:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	if v127 != 0 {
		goto L90
	} else {
		goto L91
	}
L85:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	m.T0[v116].(func(*base.Module, int32))(m, v117)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L84
L87:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L8
	} else {
		goto L89
	}
L88:
	;
	goto L86
L89:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L90:
	;
	goto L93
L91:
	;
	goto L92
L92:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v138 != 0 {
		goto L98
	} else {
		goto L99
	}
L93:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	m.T0[v127].(func(*base.Module, int32))(m, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L92
L95:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L8
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L98:
	;
	goto L101
L99:
	;
	goto L100
L100:
	;
	return
L101:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	m.T0[v138].(func(*base.Module, int32))(m, v139)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	goto L100
L103:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L8
	} else {
		goto L105
	}
L104:
	;
	goto L102
L105:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v230 int32
	_ = v230
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v230
L2:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v104 = m.G0
	v106 = v104 - int32(16)
	m.G0 = v106
	v108 = int32(1)
	if base.Ui32(v103-int32(193)) < base.Ui32(int32(-192)) {
		v218 = v108
		goto L30
	} else {
		goto L31
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if v15 == int32(35) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v23 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L5:
	;
	v20 = F_strncmp(m, v13, int32(8912097), int32(9))
	mBase = m.M
	v23 = base.B2i32(v20 == int32(0))
	goto L7
L6:
	;
	v23 = int32(0)
	goto L7
L7:
	;
	goto L4
L8:
	;
	v26 = int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v27-int32(202)) < base.Ui32(int32(-192)) {
		v230 = v26
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = v32 + v27
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-int32(1))), 0, 1))))
	if v36 == int32(32) {
		v230 = v26
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v42 = v32 + int32(9)
	v45 = int32(1)
	v47 = v3
	goto L11
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, int32(18482912), v42, v33)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v230 = v93 | base.B2i32(base.Ui32(int32(64)) < base.Ui32(v97))
	goto L1
L13:
	;
	v97 = v47 + int32(1)
	if v95 != v33 {
		v42 = v95
		v45 = v93
		v47 = v97
		goto L11
	} else {
		goto L29
	}
L14:
	;
	return int32(0)
L15:
	;
	if int32(2) <= v54 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v93 = int32(0)
	v95 = v42 + v54
	goto L13
L17:
	;
	goto L18
L18:
	;
	v62 = int32(1)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if base.Ui32(v63-int32(46)) < base.Ui32(int32(2)) {
		v230 = v62
		goto L1
	} else {
		goto L19
	}
L19:
	;
	if v63 == int32(92) {
		v230 = v62
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v63 == int32(126) {
		v230 = v62
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v45 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v93 = int32(1)
	v95 = v42 + v78
	goto L13
L23:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483688, 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(18483584), v11+int32(12), v42, v33)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L14
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v84 == int32(0) {
		v230 = int32(1)
		goto L1
	} else {
		goto L28
	}
L26:
	;
	if int32(0) < v78 {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v93 = int32(0)
	v95 = v42 + int32(1)
	goto L13
L29:
	;
	goto L12
L30:
	;
	m.G0 = v106 + int32(16)
	v230 = v218
	goto L1
L31:
	;
	v113 = v102 + v103
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(1))), 0, 1))))
	if v116 == int32(32) {
		v218 = v108
		goto L30
	} else {
		goto L32
	}
L32:
	;
	if l1 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v218 = v211 | base.B2i32(base.Ui32(int32(64)) < base.Ui32(v208))
	goto L30
L34:
	;
	v123 = int32(0)
	v124 = v102
	goto L37
L35:
	;
	goto L36
L36:
	;
	v153 = int32(0)
	v154 = v102
	v156 = int32(1)
	goto L46
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 88, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32, int32, int32) int32)(m, int32(18482912), v124, v113)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L14
	} else {
		goto L40
	}
L38:
	;
	v208 = v148
	v211 = v3
	goto L33
L39:
	;
	v148 = v123 + int32(1)
	if v146 != v113 {
		v123 = v148
		v124 = v146
		goto L37
	} else {
		goto L45
	}
L40:
	;
	if int32(2) <= v134 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v146 = v134 + v124
	goto L39
L42:
	;
	goto L43
L43:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v140 == int32(0) {
		v218 = int32(1)
		goto L30
	} else {
		goto L44
	}
L44:
	;
	v146 = v124 + int32(1)
	goto L39
L45:
	;
	goto L38
L46:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 88, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32, int32) int32)(m, int32(18482912), v154, v113)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L14
	} else {
		goto L49
	}
L47:
	;
	v208 = v205
	v211 = v201
	goto L33
L48:
	;
	v205 = v153 + int32(1)
	if v203 != v113 {
		v153 = v205
		v154 = v203
		v156 = v201
		goto L46
	} else {
		goto L63
	}
L49:
	;
	if int32(2) <= v164 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v201 = int32(0)
	v203 = v164 + v154
	goto L48
L51:
	;
	goto L52
L52:
	;
	v170 = int32(1)
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if base.Ui32(v171-int32(46)) < base.Ui32(int32(2)) {
		v218 = v170
		goto L30
	} else {
		goto L53
	}
L53:
	;
	if v171 == int32(92) {
		v218 = v170
		goto L30
	} else {
		goto L54
	}
L54:
	;
	if v171 == int32(126) {
		v218 = v170
		goto L30
	} else {
		goto L55
	}
L55:
	;
	if v156 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v201 = int32(1)
	v203 = v186 + v154
	goto L48
L57:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483688, 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 20, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(18483584), v106+int32(12), v154, v113)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L14
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v192 == int32(0) {
		v218 = int32(1)
		goto L30
	} else {
		goto L62
	}
L60:
	;
	if int32(0) < v186 {
		goto L56
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v201 = int32(0)
	v203 = v154 + int32(1)
	goto L48
L63:
	;
	goto L47
}
func F__ZN15Query_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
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
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v180 int32
	_ = v180
	var v182 int64
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int64
	_ = v275
	var v276 int64
	_ = v276
	var v283 int64
	_ = v283
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int64
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v323 int32
	_ = v323
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v344 int64
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v461 int32
	_ = v461
	v13 = m.G0
	v15 = v13 - int32(976)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v17 == int32(0) {
		v461 = int32(1)
		m.G0 = v15 + int32(976)
		return v461
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v21
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v23
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 1))) = uint8(v25)
		v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 9, 2))) = uint16(v27)
		v30 = v15 | int32(13)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
		if v31 != 0 {
			v32 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 13, 1))) = uint8(v32)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 14, 4))) = v34
			v38 = v15 + int32(18)
		} else {
			v38 = v30
		}
		v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
		if v39 == int32(1) {
			v42 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v42)
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 8))) = v44
			v48 = v38 + int32(9)
		} else {
			v48 = v38
		}
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		if v49 != 0 {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))) = uint8(v49)
			v52 = int32(6)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v52)
			v55 = v48 + int32(2)
			if v49 != 0 {
				base.MemoryCopy(m, v55, v50, v49)
			} else {
			}
			v58 = v55 + v49
		} else {
			v58 = v48
		}
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		if v60 == int32(1) {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			if v63 == int32(1) {
				v74 = v58
			} else {
				v66 = int32(3)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v66)
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 2))) = uint16(v68)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3, 2))) = uint16(v70)
				v74 = v58 + int32(5)
			}
		} else {
			v66 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v66)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 2))) = uint16(v68)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3, 2))) = uint16(v70)
			v74 = v58 + int32(5)
		}
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		if v75 == int32(0) {
			v128 = v74
		} else {
			v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 180, 1))))
			if v78&int32(16) == int32(0) {
				v128 = v74
			} else {
				v83 = int32(131)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v83)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2640, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 1))) = uint8(v86)
				v89 = v74 + int32(2)
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2640, 4)))
				if v90 == int32(0) {
					v128 = v89
				} else {
					v98 = v89
					v99 = v85 + int32(2580)
					v100 = int32(0)
					for {
						v108 = int32(4)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99-v108)), 0, 4)))
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 2))) = uint16(v111)
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(2))), 0, 2))) = uint16(v116)
						v121 = v98 + v108
						v123 = v100 + int32(1)
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2640, 4)))
						if base.Ui32(v123) < base.Ui32(v124) {
							v98 = v121
							v99 = v99 + int32(8)
							v100 = v123
							continue
						} else {
							break
						}
						break
					}
					v128 = v121
				}
			}
		}
		v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
		if v138 == int32(1) {
			v141 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))) = uint8(v141)
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1, 4))) = v143
			v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 5, 2))) = uint16(v145)
			v149 = v128 + int32(7)
		} else {
			v149 = v128
		}
		v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		if v150 != 0 {
			v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 1, 1))) = uint8(v150)
			v153 = int32(5)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v153)
			v156 = v149 + int32(2)
			if v150 != 0 {
				base.MemoryCopy(m, v156, v151, v150)
			} else {
			}
			v159 = v156 + v150
		} else {
			v159 = v149
		}
		v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
		if v161 != 0 {
			v162 = int32(7)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))) = uint8(v162)
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 1, 2))) = uint16(v164)
			v168 = v159 + int32(3)
		} else {
			v168 = v159
		}
		v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
		if v169 != 0 {
			v170 = int32(8)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v170)
			v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1, 2))) = uint16(v172)
			v176 = v168 + int32(3)
		} else {
			v176 = v168
		}
		v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
		if v177 != int64(0) {
			v180 = int32(9)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v180)
			v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 1, 8))) = v182
			v186 = v176 + v180
		} else {
			v186 = v176
		}
		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		if v187 == int32(0) {
			v323 = v186
		} else {
			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16252, 4)))
			if v190 == int32(0) {
				v242 = v186
				v243 = v187
				v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 180, 1))))
				if v248&int32(4) != 0 {
					v251 = int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v251)
					v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v253 != 0 {
						v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v297 = v254
					} else {
						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						if v255 != 0 {
							v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7416, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v256
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7420, 4)))
							v295 = v258
						} else {
							v259 = m.G1
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(372))), 0, 4)))
							if v262 != 0 {
								v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7416, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v263
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7420, 4)))
								v295 = v265
							} else {
								v269 = m.G0
								v270 = int32(16)
								v271 = v269 - v270
								m.G0 = v271
								v274 = F___clock_gettime(m, int32(0), v271)
								mBase = m.M
								v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
								v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))))
								m.G0 = v271 + v270
								v283 = base.I64_div_u_s(v276, int64(1000))
								v284 = v275*int64(1000000) + v283
								v285 = int64(1000000)
								v286 = base.I64_div_u_s(v284, v285)
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v286)
								v295 = base.I32_wrap_i64(v284 - v286*v285)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v295
						v297 = v295
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1, 2))) = uint16(v297)
					v302 = int32(base.Ui32(v297) >> (uint(int32(16)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 3, 1))) = uint8(v302)
					v305 = v242 + int32(4)
					v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					if v306 == int32(0) {
						v323 = v305
					} else {
						v309 = v305
						v310 = v306
						v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
						if v313 == int64(0) {
							v323 = v309
						} else {
							v316 = int32(129)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
							v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
							v323 = v309 + int32(9)
						}
					}
				} else {
					v309 = v242
					v310 = v243
					v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
					if v313 == int64(0) {
						v323 = v309
					} else {
						v316 = int32(129)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
						v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
						v323 = v309 + int32(9)
					}
				}
			} else {
				v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 10446, 1))))
				if v193 != int32(1) {
					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 7160, 4)))
					if v190 == int32(1) {
						v209 = v203 + int32(1041)
						v210 = F_strlen(m, v209)
						mBase = m.M
						v217 = v203 + int32(12)
						v218 = v209
						v219 = v210
					} else {
						v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 4)))
						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784356, 0, 4)))
						v217 = v203 + int32(1297)
						v218 = v214
						v219 = v216
					}
					v220 = F_strlen(m, v217)
					mBase = m.M
					if v220 == int32(0) {
						v242 = v186
						v243 = v187
						v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 180, 1))))
						if v248&int32(4) != 0 {
							v251 = int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v251)
							v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v253 != 0 {
								v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v297 = v254
							} else {
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
								if v255 != 0 {
									v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7416, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v256
									v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7420, 4)))
									v295 = v258
								} else {
									v259 = m.G1
									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(372))), 0, 4)))
									if v262 != 0 {
										v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7416, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v263
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7420, 4)))
										v295 = v265
									} else {
										v269 = m.G0
										v270 = int32(16)
										v271 = v269 - v270
										m.G0 = v271
										v274 = F___clock_gettime(m, int32(0), v271)
										mBase = m.M
										v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
										v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))))
										m.G0 = v271 + v270
										v283 = base.I64_div_u_s(v276, int64(1000))
										v284 = v275*int64(1000000) + v283
										v285 = int64(1000000)
										v286 = base.I64_div_u_s(v284, v285)
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v286)
										v295 = base.I32_wrap_i64(v284 - v286*v285)
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v295
								v297 = v295
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1, 2))) = uint16(v297)
							v302 = int32(base.Ui32(v297) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 3, 1))) = uint8(v302)
							v305 = v242 + int32(4)
							v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							if v306 == int32(0) {
								v323 = v305
							} else {
								v309 = v305
								v310 = v306
								v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
								if v313 == int64(0) {
									v323 = v309
								} else {
									v316 = int32(129)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
									v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
									v323 = v309 + int32(9)
								}
							}
						} else {
							v309 = v242
							v310 = v243
							v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
							if v313 == int64(0) {
								v323 = v309
							} else {
								v316 = int32(129)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
								v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
								v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
								v323 = v309 + int32(9)
							}
						}
					} else {
						v223 = v220
						v224 = v219
						v225 = v217
						v226 = v218
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))) = uint8(v223)
						v228 = int32(11)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))) = uint8(v228)
						v231 = v186 + int32(2)
						if v223 != 0 {
							base.MemoryCopy(m, v231, v225, v223)
						} else {
						}
						v233 = v231 + v223
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v224)
						v236 = v233 + int32(1)
						if v224 != 0 {
							base.MemoryCopy(m, v236, v226, v224)
						} else {
						}
						v238 = v236 + v224
						v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						if v239 == int32(0) {
							v323 = v238
						} else {
							v242 = v238
							v243 = v239
							v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 180, 1))))
							if v248&int32(4) != 0 {
								v251 = int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v251)
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v253 != 0 {
									v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v297 = v254
								} else {
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									if v255 != 0 {
										v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7416, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v256
										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7420, 4)))
										v295 = v258
									} else {
										v259 = m.G1
										v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(372))), 0, 4)))
										if v262 != 0 {
											v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7416, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v263
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7420, 4)))
											v295 = v265
										} else {
											v269 = m.G0
											v270 = int32(16)
											v271 = v269 - v270
											m.G0 = v271
											v274 = F___clock_gettime(m, int32(0), v271)
											mBase = m.M
											v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
											v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))))
											m.G0 = v271 + v270
											v283 = base.I64_div_u_s(v276, int64(1000))
											v284 = v275*int64(1000000) + v283
											v285 = int64(1000000)
											v286 = base.I64_div_u_s(v284, v285)
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v286)
											v295 = base.I32_wrap_i64(v284 - v286*v285)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v295
									v297 = v295
								}
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1, 2))) = uint16(v297)
								v302 = int32(base.Ui32(v297) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 3, 1))) = uint8(v302)
								v305 = v242 + int32(4)
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
								if v306 == int32(0) {
									v323 = v305
								} else {
									v309 = v305
									v310 = v306
									v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
									if v313 == int64(0) {
										v323 = v309
									} else {
										v316 = int32(129)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
										v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
										v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
										v323 = v309 + int32(9)
									}
								}
							} else {
								v309 = v242
								v310 = v243
								v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
								if v313 == int64(0) {
									v323 = v309
								} else {
									v316 = int32(129)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
									v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
									v323 = v309 + int32(9)
								}
							}
						}
					}
				} else {
					v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16260, 4)))
					if v196 == int32(0) {
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 7160, 4)))
						if v190 == int32(1) {
							v209 = v203 + int32(1041)
							v210 = F_strlen(m, v209)
							mBase = m.M
							v217 = v203 + int32(12)
							v218 = v209
							v219 = v210
						} else {
							v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 4)))
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784356, 0, 4)))
							v217 = v203 + int32(1297)
							v218 = v214
							v219 = v216
						}
						v220 = F_strlen(m, v217)
						mBase = m.M
						if v220 == int32(0) {
							v242 = v186
							v243 = v187
							v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 180, 1))))
							if v248&int32(4) != 0 {
								v251 = int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v251)
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v253 != 0 {
									v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v297 = v254
								} else {
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									if v255 != 0 {
										v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7416, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v256
										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7420, 4)))
										v295 = v258
									} else {
										v259 = m.G1
										v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(372))), 0, 4)))
										if v262 != 0 {
											v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7416, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v263
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7420, 4)))
											v295 = v265
										} else {
											v269 = m.G0
											v270 = int32(16)
											v271 = v269 - v270
											m.G0 = v271
											v274 = F___clock_gettime(m, int32(0), v271)
											mBase = m.M
											v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
											v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))))
											m.G0 = v271 + v270
											v283 = base.I64_div_u_s(v276, int64(1000))
											v284 = v275*int64(1000000) + v283
											v285 = int64(1000000)
											v286 = base.I64_div_u_s(v284, v285)
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v286)
											v295 = base.I32_wrap_i64(v284 - v286*v285)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v295
									v297 = v295
								}
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1, 2))) = uint16(v297)
								v302 = int32(base.Ui32(v297) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 3, 1))) = uint8(v302)
								v305 = v242 + int32(4)
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
								if v306 == int32(0) {
									v323 = v305
								} else {
									v309 = v305
									v310 = v306
									v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
									if v313 == int64(0) {
										v323 = v309
									} else {
										v316 = int32(129)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
										v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
										v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
										v323 = v309 + int32(9)
									}
								}
							} else {
								v309 = v242
								v310 = v243
								v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
								if v313 == int64(0) {
									v323 = v309
								} else {
									v316 = int32(129)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
									v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
									v323 = v309 + int32(9)
								}
							}
						} else {
							v223 = v220
							v224 = v219
							v225 = v217
							v226 = v218
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))) = uint8(v223)
							v228 = int32(11)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))) = uint8(v228)
							v231 = v186 + int32(2)
							if v223 != 0 {
								base.MemoryCopy(m, v231, v225, v223)
							} else {
							}
							v233 = v231 + v223
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v224)
							v236 = v233 + int32(1)
							if v224 != 0 {
								base.MemoryCopy(m, v236, v226, v224)
							} else {
							}
							v238 = v236 + v224
							v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							if v239 == int32(0) {
								v323 = v238
							} else {
								v242 = v238
								v243 = v239
								v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 180, 1))))
								if v248&int32(4) != 0 {
									v251 = int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v251)
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v253 != 0 {
										v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v297 = v254
									} else {
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
										if v255 != 0 {
											v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7416, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v256
											v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7420, 4)))
											v295 = v258
										} else {
											v259 = m.G1
											v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(372))), 0, 4)))
											if v262 != 0 {
												v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7416, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v263
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7420, 4)))
												v295 = v265
											} else {
												v269 = m.G0
												v270 = int32(16)
												v271 = v269 - v270
												m.G0 = v271
												v274 = F___clock_gettime(m, int32(0), v271)
												mBase = m.M
												v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
												v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))))
												m.G0 = v271 + v270
												v283 = base.I64_div_u_s(v276, int64(1000))
												v284 = v275*int64(1000000) + v283
												v285 = int64(1000000)
												v286 = base.I64_div_u_s(v284, v285)
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v286)
												v295 = base.I32_wrap_i64(v284 - v286*v285)
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v295
										v297 = v295
									}
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1, 2))) = uint16(v297)
									v302 = int32(base.Ui32(v297) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 3, 1))) = uint8(v302)
									v305 = v242 + int32(4)
									v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									if v306 == int32(0) {
										v323 = v305
									} else {
										v309 = v305
										v310 = v306
										v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
										if v313 == int64(0) {
											v323 = v309
										} else {
											v316 = int32(129)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
											v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
											v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
											v323 = v309 + int32(9)
										}
									}
								} else {
									v309 = v242
									v310 = v243
									v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
									if v313 == int64(0) {
										v323 = v309
									} else {
										v316 = int32(129)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
										v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
										v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
										v323 = v309 + int32(9)
									}
								}
							}
						}
					} else {
						v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16264, 4)))
						v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16268, 4)))
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16256, 4)))
						v223 = v196
						v224 = v200
						v225 = v201
						v226 = v199
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))) = uint8(v223)
						v228 = int32(11)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))) = uint8(v228)
						v231 = v186 + int32(2)
						if v223 != 0 {
							base.MemoryCopy(m, v231, v225, v223)
						} else {
						}
						v233 = v231 + v223
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v224)
						v236 = v233 + int32(1)
						if v224 != 0 {
							base.MemoryCopy(m, v236, v226, v224)
						} else {
						}
						v238 = v236 + v224
						v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						if v239 == int32(0) {
							v323 = v238
						} else {
							v242 = v238
							v243 = v239
							v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 180, 1))))
							if v248&int32(4) != 0 {
								v251 = int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v251)
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v253 != 0 {
									v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v297 = v254
								} else {
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									if v255 != 0 {
										v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7416, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v256
										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 7420, 4)))
										v295 = v258
									} else {
										v259 = m.G1
										v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(372))), 0, 4)))
										if v262 != 0 {
											v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7416, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v263
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 7420, 4)))
											v295 = v265
										} else {
											v269 = m.G0
											v270 = int32(16)
											v271 = v269 - v270
											m.G0 = v271
											v274 = F___clock_gettime(m, int32(0), v271)
											mBase = m.M
											v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
											v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))))
											m.G0 = v271 + v270
											v283 = base.I64_div_u_s(v276, int64(1000))
											v284 = v275*int64(1000000) + v283
											v285 = int64(1000000)
											v286 = base.I64_div_u_s(v284, v285)
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v286)
											v295 = base.I32_wrap_i64(v284 - v286*v285)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v295
									v297 = v295
								}
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1, 2))) = uint16(v297)
								v302 = int32(base.Ui32(v297) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 3, 1))) = uint8(v302)
								v305 = v242 + int32(4)
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
								if v306 == int32(0) {
									v323 = v305
								} else {
									v309 = v305
									v310 = v306
									v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
									if v313 == int64(0) {
										v323 = v309
									} else {
										v316 = int32(129)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
										v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
										v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
										v323 = v309 + int32(9)
									}
								}
							} else {
								v309 = v242
								v310 = v243
								v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 9608, 8)))
								if v313 == int64(0) {
									v323 = v309
								} else {
									v316 = int32(129)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v316)
									v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 9608, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1, 8))) = v319
									v323 = v309 + int32(9)
								}
							}
						}
					}
				}
			}
		}
		v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))))
		if v331 == int32(0) {
			v348 = v323
		} else {
			v334 = int32(130)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v334)
			v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 1, 1))) = uint8(v336)
			if v336&int32(12) == int32(0) {
				v348 = v323 + int32(2)
			} else {
				v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 2, 8))) = v344
				v348 = v323 + int32(10)
			}
		}
		v350 = v348 - v30
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 2))) = uint16(v350)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 11, 2))) = uint16(v350)
		v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 48, 4)))
		v356 = m.T0[v355].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v359 = m.ExcPending
		if v359 != 0 {
			return int32(0)
		} else {
			v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v368 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v356+(v348-v15)+v362+v364+int32(1))
			mBase = m.M
			v369 = m.ExcPending
			if v369 != 0 {
				return int32(0)
			} else {
				if v368 != 0 {
					v461 = int32(1)
					m.G0 = v15 + int32(976)
					return v461
				} else {
					v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					if v370 != 0 {
						v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						v373 = F_crc32_z(m, v371, v15, int32(13))
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v373
					} else {
					}
					v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v376 = int32(1)
					v378 = l1 + v375>>(uint(v376)%32)
					v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v375&v376 != 0 {
						v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+v379)), 0, 4)))
						v385 = v384
					} else {
						v385 = v379
					}
					v386 = int32(1)
					v388 = m.T0[v385].(func(*base.Module, int32, int32, int32) int32)(m, v378, v15, int32(13))
					mBase = m.M
					v389 = m.ExcPending
					if v389 != 0 {
						return int32(0)
					} else {
						if v388 != 0 {
							v461 = v386
							m.G0 = v15 + int32(976)
							return v461
						} else {
							v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 44, 4)))
							v392 = m.T0[v391].(func(*base.Module, int32, int32) int32)(m, l0, l1)
							mBase = m.M
							v393 = m.ExcPending
							if v393 != 0 {
								return int32(0)
							} else {
								if v392 != 0 {
									v461 = v386
									m.G0 = v15 + int32(976)
									return v461
								} else {
									v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 2))))
									if v394 == int32(0) {
										v420 = int32(1)
										v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										v423 = v421 + v420
										if v423 == int32(0) {
											v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
											v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
											v452 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v450, v451)
											mBase = m.M
											v453 = m.ExcPending
											if v453 != 0 {
												return int32(0)
											} else {
												if v452 != 0 {
													v461 = v420
													m.G0 = v15 + int32(976)
													return v461
												} else {
													v454 = F__ZN16Log_event_writer12write_footerEv(m, l1)
													mBase = m.M
													v455 = m.ExcPending
													if v455 != 0 {
														return int32(0)
													} else {
														v461 = base.B2i32(v454 != int32(0))
														m.G0 = v15 + int32(976)
														return v461
													}
												}
											}
										} else {
											v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											if v427 != 0 {
												v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
												v429 = F_crc32_z(m, v428, v426, v423)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v429
											} else {
											}
											v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v433 = int32(1)
											v435 = l1 + v432>>(uint(v433)%32)
											if v432&v433 != 0 {
												v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
												v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+v431)), 0, 4)))
												v441 = v440
											} else {
												v441 = v431
											}
											v442 = m.T0[v441].(func(*base.Module, int32, int32, int32) int32)(m, v435, v426, v423)
											mBase = m.M
											v443 = m.ExcPending
											if v443 != 0 {
												return int32(0)
											} else {
												if v442 == int32(0) {
													v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
													v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
													v452 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v450, v451)
													mBase = m.M
													v453 = m.ExcPending
													if v453 != 0 {
														return int32(0)
													} else {
														if v452 != 0 {
															v461 = v420
															m.G0 = v15 + int32(976)
															return v461
														} else {
															v454 = F__ZN16Log_event_writer12write_footerEv(m, l1)
															mBase = m.M
															v455 = m.ExcPending
															if v455 != 0 {
																return int32(0)
															} else {
																v461 = base.B2i32(v454 != int32(0))
																m.G0 = v15 + int32(976)
																return v461
															}
														}
													}
												} else {
													v461 = v420
													m.G0 = v15 + int32(976)
													return v461
												}
											}
										}
									} else {
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										if v397 != 0 {
											v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
											v399 = F_crc32_z(m, v398, v30, v394)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v399
										} else {
										}
										v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v403 = int32(1)
										v405 = l1 + v402>>(uint(v403)%32)
										if v402&v403 != 0 {
											v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
											v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+v401)), 0, 4)))
											v411 = v410
										} else {
											v411 = v401
										}
										v412 = m.T0[v411].(func(*base.Module, int32, int32, int32) int32)(m, v405, v30, v394)
										mBase = m.M
										v413 = m.ExcPending
										if v413 != 0 {
											return int32(0)
										} else {
											if v412 == int32(0) {
												v420 = int32(1)
												v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
												v423 = v421 + v420
												if v423 == int32(0) {
													v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
													v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
													v452 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v450, v451)
													mBase = m.M
													v453 = m.ExcPending
													if v453 != 0 {
														return int32(0)
													} else {
														if v452 != 0 {
															v461 = v420
															m.G0 = v15 + int32(976)
															return v461
														} else {
															v454 = F__ZN16Log_event_writer12write_footerEv(m, l1)
															mBase = m.M
															v455 = m.ExcPending
															if v455 != 0 {
																return int32(0)
															} else {
																v461 = base.B2i32(v454 != int32(0))
																m.G0 = v15 + int32(976)
																return v461
															}
														}
													}
												} else {
													v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
													v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
													if v427 != 0 {
														v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
														v429 = F_crc32_z(m, v428, v426, v423)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v429
													} else {
													}
													v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v433 = int32(1)
													v435 = l1 + v432>>(uint(v433)%32)
													if v432&v433 != 0 {
														v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
														v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+v431)), 0, 4)))
														v441 = v440
													} else {
														v441 = v431
													}
													v442 = m.T0[v441].(func(*base.Module, int32, int32, int32) int32)(m, v435, v426, v423)
													mBase = m.M
													v443 = m.ExcPending
													if v443 != 0 {
														return int32(0)
													} else {
														if v442 == int32(0) {
															v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
															v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
															v452 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v450, v451)
															mBase = m.M
															v453 = m.ExcPending
															if v453 != 0 {
																return int32(0)
															} else {
																if v452 != 0 {
																	v461 = v420
																	m.G0 = v15 + int32(976)
																	return v461
																} else {
																	v454 = F__ZN16Log_event_writer12write_footerEv(m, l1)
																	mBase = m.M
																	v455 = m.ExcPending
																	if v455 != 0 {
																		return int32(0)
																	} else {
																		v461 = base.B2i32(v454 != int32(0))
																		m.G0 = v15 + int32(976)
																		return v461
																	}
																}
															}
														} else {
															v461 = v420
															m.G0 = v15 + int32(976)
															return v461
														}
													}
												}
											} else {
												v461 = int32(1)
												m.G0 = v15 + int32(976)
												return v461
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
func F__ZN15Query_log_eventC2EPKhmPK28Format_description_log_event14Log_event_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v23 int32
	_ = v23
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int64
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v304 int64
	_ = v304
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v362 int64
	_ = v362
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v382 int64
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int64
	_ = v418
	var v420 int64
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int64
	_ = v464
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	v6 = int32(0)
	v18, v18__h = 0x0, 0x0
	v23 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(4294967295)
	if base.Ui32(l2) <= base.Ui32(int32(18)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v52 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8))) = v52
	v54 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = int64(4294967297)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 8))) = v52
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 2))) = uint16(v54)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v54
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 2))) = uint16(v54)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v52
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 2))) = uint16(v51)
	v75, v75__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(56), v75, v75__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v52
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v54)
	base.Simd_p_v128_store(m, l0, int32(176), v18, v18__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752132)
	if l4 == int32(18) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v38 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v38
	v51 = v6
	goto L1
L3:
	;
	goto L4
L4:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v46
	v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 13, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v48
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 17, 2))))
	v51 = v50
	goto L1
L5:
	;
	return l0
L6:
	;
	v90 = int32(26)
	goto L8
L7:
	;
	v90 = int32(13)
	goto L8
L8:
	;
	v92 = v90 + int32(19)
	if base.Ui32(l2) < base.Ui32(v92) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 19, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v94
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = base.I64_extend_i32_u(v94)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 23, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v98
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 27, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v100
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 2))) = uint16(v102)
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 30, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 2))) = uint16(v104)
	v106 = int32(954)
	v107 = l2 - v92
	if base.Ui32(v106) <= base.Ui32(v107) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v110 = v106
	goto L12
L11:
	;
	v110 = v107
	goto L12
L12:
	;
	if base.Ui32(v110) < base.Ui32(v104) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L14:
	;
	goto L15
L15:
	;
	v116 = l0 + int32(56)
	v119 = l1 + int32(19) + v90
	v120 = v119 + v104
	if v104 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v416 = v107 - v104
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 124, 4)))
	if v417 != 0 {
		goto L125
	} else {
		goto L126
	}
L17:
	;
	v398 = int32(0)
	v403 = v6
	v404 = v6
	v405 = int32(1)
	v406 = v6
	goto L16
L18:
	;
	goto L19
L19:
	;
	v128 = l0 + int32(160)
	v132 = v119
	v135 = int32(0)
	v140 = v6
	v141 = v6
	v142 = int32(1)
	v143 = v6
	goto L20
L20:
	;
	v154 = v132 + int32(1)
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	switch v155 {
	case 0:
		goto L38
	case 1:
		goto L37
	case 2:
		goto L31
	case 3:
		goto L35
	case 4:
		goto L34
	case 5:
		goto L32
	case 6:
		goto L36
	case 7:
		goto L30
	case 8:
		goto L29
	case 9:
		goto L28
	case 10:
		goto L27
	case 11:
		goto L26
	default:
		v398 = v135
		v403 = v140
		v404 = v141
		v405 = v142
		v406 = v143
		goto L16
	case 128:
		goto L25
	case 129:
		goto L24
	case 130:
		goto L23
	case 131:
		goto L33
	}
L21:
	;
	v398 = v385
	v403 = v388
	v404 = v389
	v405 = v390
	v406 = v391
	goto L16
L22:
	;
	if base.Ui32(v384) < base.Ui32(v120) {
		v132 = v384
		v135 = v385
		v140 = v388
		v141 = v389
		v142 = v390
		v143 = v391
		goto L20
	} else {
		goto L124
	}
L23:
	;
	v365 = v132 + int32(2)
	if base.Ui32(v120) < base.Ui32(v365) {
		goto L115
	} else {
		goto L116
	}
L24:
	;
	v357 = v132 + int32(9)
	if base.Ui32(v120) < base.Ui32(v357) {
		goto L112
	} else {
		goto L113
	}
L25:
	;
	v343 = v132 + int32(4)
	if base.Ui32(v120) < base.Ui32(v343) {
		goto L109
	} else {
		goto L110
	}
L26:
	;
	v315 = v132 + int32(2)
	if base.Ui32(v120) < base.Ui32(v315) {
		goto L97
	} else {
		goto L98
	}
L27:
	;
	v307 = v132 + int32(5)
	if base.Ui32(v120) < base.Ui32(v307) {
		goto L94
	} else {
		goto L95
	}
L28:
	;
	v299 = v132 + int32(9)
	if base.Ui32(v120) < base.Ui32(v299) {
		goto L91
	} else {
		goto L92
	}
L29:
	;
	v291 = v132 + int32(3)
	if base.Ui32(v120) < base.Ui32(v291) {
		goto L88
	} else {
		goto L89
	}
L30:
	;
	v283 = v132 + int32(3)
	if base.Ui32(v120) < base.Ui32(v283) {
		goto L85
	} else {
		goto L86
	}
L31:
	;
	v266 = v132 + int32(2)
	if base.Ui32(v120) < base.Ui32(v266) {
		goto L78
	} else {
		goto L79
	}
L32:
	;
	if base.Ui32(v154) < base.Ui32(v120) {
		goto L69
	} else {
		goto L70
	}
L33:
	;
	v220 = v132 + int32(2)
	if base.Ui32(v120) < base.Ui32(v220) {
		goto L60
	} else {
		goto L61
	}
L34:
	;
	v208 = v132 + int32(7)
	if base.Ui32(v120) < base.Ui32(v208) {
		goto L57
	} else {
		goto L58
	}
L35:
	;
	v198 = v132 + int32(5)
	if base.Ui32(v120) < base.Ui32(v198) {
		goto L54
	} else {
		goto L55
	}
L36:
	;
	if base.Ui32(v154) < base.Ui32(v120) {
		goto L45
	} else {
		goto L46
	}
L37:
	;
	v167 = v132 + int32(9)
	if base.Ui32(v120) < base.Ui32(v167) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v157 = v132 + int32(5)
	if base.Ui32(v120) < base.Ui32(v157) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L40:
	;
	goto L41
L41:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v162
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v164
	v384 = v157
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L43:
	;
	goto L44
L44:
	;
	v172 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v172)
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v174
	v384 = v167
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L45:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v177 != 0 {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L48:
	;
	if v178-v120 == int32(-1) {
		v384 = v154
		v385 = v135
		v388 = v140
		v389 = v141
		v390 = v142
		v391 = v143
		goto L22
	} else {
		goto L53
	}
L49:
	;
	v178 = v154 + v177
	if base.Ui32(v120) <= base.Ui32(v178) {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v177
	v384 = v154 + v177 + int32(1)
	v385 = v177
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v132 + int32(2)
	goto L51
L53:
	;
	goto L47
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L55:
	;
	goto L56
L56:
	;
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 1, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v203
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 3, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v205
	v384 = v198
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L58:
	;
	goto L59
L59:
	;
	v213 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v213)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v215
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 2))) = uint16(v217)
	v384 = v208
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L61:
	;
	goto L62
L62:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if base.Ui32(int32(9)) <= base.Ui32(v225) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L64:
	;
	goto L65
L65:
	;
	v234 = v225 << (uint(int32(2)) % 32) & int32(252)
	v235 = v220 + v234
	if base.Ui32(v120) < base.Ui32(v235) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v234 | int32(1)
	v384 = v235
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L69:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v245 != 0 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L72:
	;
	if v246-v120 == int32(-1) {
		v384 = v154
		v385 = v135
		v388 = v140
		v389 = v141
		v390 = v142
		v391 = v143
		goto L22
	} else {
		goto L77
	}
L73:
	;
	v246 = v154 + v245
	if base.Ui32(v120) <= base.Ui32(v246) {
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v245
	v384 = v154 + v245 + int32(1)
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v245
	goto L22
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v132 + int32(2)
	goto L75
L77:
	;
	goto L71
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L79:
	;
	goto L80
L80:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v271
	if v271 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v266
	goto L83
L82:
	;
	goto L83
L83:
	;
	v277 = v271 + v154 + int32(2)
	if base.Ui32(v277) <= base.Ui32(v120) {
		v384 = v277
		v385 = v271
		v388 = v140
		v389 = v141
		v390 = int32(0)
		v391 = v143
		goto L22
	} else {
		goto L84
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L86:
	;
	goto L87
L87:
	;
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(176))), 0, 4))) = v288
	v384 = v283
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L89:
	;
	goto L90
L90:
	;
	v296 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v296
	v384 = v291
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L92:
	;
	goto L93
L93:
	;
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v304
	v384 = v299
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L95:
	;
	goto L96
L96:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v312
	v384 = v307
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L98:
	;
	goto L99
L99:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v320
	v322 = v315 + v320
	if base.Ui32(v120) < base.Ui32(v322) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L101:
	;
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v315
	v329 = v322 + int32(1)
	if base.Ui32(v120) < base.Ui32(v329) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L104:
	;
	goto L105
L105:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v334
	v336 = v329 + v334
	if base.Ui32(v120) < base.Ui32(v336) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L107:
	;
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v329
	v384 = v336
	v385 = v135
	v388 = v334
	v389 = v320
	v390 = v142
	v391 = v143
	goto L22
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L110:
	;
	goto L111
L111:
	;
	v348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 1, 2))))
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v348 | v351<<(uint(int32(16))%32)
	v384 = v343
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L113:
	;
	goto L114
L114:
	;
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v362
	v384 = v357
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L116:
	;
	goto L117
L117:
	;
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v370)
	if v370&int32(12) == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v384 = v365
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L119:
	;
	goto L120
L120:
	;
	v377 = v132 + int32(10)
	if base.Ui32(v120) < base.Ui32(v377) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	return l0
L122:
	;
	goto L123
L123:
	;
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8))) = v382
	v384 = v377
	v385 = v135
	v388 = v140
	v389 = v141
	v390 = v142
	v391 = v143
	goto L22
L124:
	;
	goto L21
L125:
	;
	goto L136
L126:
	;
	v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v420 = v418 & int64(4294967295)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v420
	v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 120, 2))))
	v423 = int32(8)
	v429 = (v422<<(uint(v423)%32) | int32(base.Ui32(v422)>>(uint(v423)%32))) & int32(65535)
	if v429 != int32(1286) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	if v440 < int32(0) {
		goto L125
	} else {
		goto L134
	}
L128:
	;
	if base.Ui32(v429) < base.Ui32(int32(1286)) {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(122))), 0, 1))))
	v440 = v439
	goto L127
L131:
	;
	v436 = int32(-1)
	goto L133
L132:
	;
	v436 = int32(1)
	goto L133
L133:
	;
	v440 = v436
	goto L127
L134:
	;
	if v418&int64(4294967296) != int64(0) {
		goto L125
	} else {
		goto L135
	}
L135:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v420 | int64(17179869184)
	goto L125
L136:
	;
	v461 = F_my_malloc(m, v416+v100+v398+v406+v404+v403+int32(84), int32(16))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v461
	if v461 == int32(0) {
		goto L5
	} else {
		goto L142
	}
L138:
	;
	v463 = int32(m.ExcTag)
	v464 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v467 = F__ZN9Log_eventD2Ev(m, l0)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	goto L137
L140:
	;
	return int32(0)
L141:
	;
	{
		m.ExcTag = uint32(v463)
		m.ExcVals[0] = uint64(v464)
		m.ExcPending = 1
	}
	goto L140
L142:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v475 == int32(0) {
		v494 = v461
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v497 != 0 {
		goto L154
	} else {
		goto L155
	}
L144:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v405 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	if v475 != 0 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L147
L147:
	;
	v487 = v475 + int32(1)
	if v487 != 0 {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	base.MemoryCopy(m, v461, v478, v475)
	goto L150
L149:
	;
	goto L150
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v461
	v481 = v461 + v475
	v482 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))) = uint8(v482)
	v494 = v481 + int32(1)
	goto L143
L151:
	;
	base.MemoryCopy(m, v461, v478, v487)
	goto L153
L152:
	;
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v461
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v494 = v461 + v490 + int32(1)
	goto L143
L154:
	;
	if v497 != 0 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	v506 = v494
	goto L156
L156:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v507 != 0 {
		goto L161
	} else {
		goto L162
	}
L157:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	base.MemoryCopy(m, v494, v498, v497)
	goto L159
L158:
	;
	goto L159
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v494
	v501 = v494 + v497
	v502 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v502)
	v506 = v501 + int32(1)
	goto L156
L160:
	;
	v519 = v517 + int32(1)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v520 != 0 {
		goto L168
	} else {
		goto L169
	}
L161:
	;
	if v507 != 0 {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v506
	v515 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 1))) = uint8(v515)
	v517 = v506
	goto L160
L164:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	base.MemoryCopy(m, v506, v508, v507)
	goto L166
L165:
	;
	goto L166
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v506
	v511 = v506 + v507
	v512 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 1))) = uint8(v512)
	v517 = v511
	goto L160
L167:
	;
	if v416 != 0 {
		goto L174
	} else {
		goto L175
	}
L168:
	;
	if v520 != 0 {
		goto L171
	} else {
		goto L172
	}
L169:
	;
	goto L170
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v519
	v530 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v530)
	v535 = v517 + int32(2)
	goto L167
L171:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	base.MemoryCopy(m, v519, v521, v520)
	goto L173
L172:
	;
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v519
	v524 = v519 + v520
	v525 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 1))) = uint8(v525)
	v535 = v524 + int32(1)
	goto L167
L174:
	;
	base.MemoryCopy(m, v535, v120, v416)
	goto L176
L175:
	;
	goto L176
L176:
	;
	v537 = v535 + v416
	v538 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))) = uint8(v538)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v535
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v416 + (v541 ^ int32(-1))
	v547 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v535 + v541 + v547
	if base.Ui32(v416) < base.Ui32(v541+v547) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v553 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v553
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v553
	return l0
L178:
	;
	goto L179
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1, 4))) = v541
	goto L5
}
func F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v59 int64
	_ = v59
	var v75 int64
	_ = v75
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(152))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v21 = int32(1)
		if v11 == int32(0) {
			v130 = v21
			return v130
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(18767492)
			v26, v26__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v11, int32(8), v26, v26__h)
			v29 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v29
			v31 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8))) = v31
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 34, 1))) = uint8(v29)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = int32(18519724)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8))) = v31
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = v29
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v29
			base.Simd_p_v128_store(m, v11, int32(96), v26, v26__h)
			v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = v59
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 149, 1))) = uint8(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v11 + int32(76)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v29
			base.Simd_p_v128_store(m, v11, int32(116), v26, v26__h)
			v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8))) = v75
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(18767780)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = l3 | int32(4097)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v78
			v85 = int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v85)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(6)
			v89 = F__ZN17Column_definition5checkEP3THD(m, v11, l0)
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
				return int32(0)
			} else {
				if v89 != 0 {
					v130 = v21
					return v130
				} else {
					v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8))) = v91 | int64(1)
					v95 = m.G1
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(372))), 0, 4)))
					v100 = F_thd_alloc(m, v98, int32(8))
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v100 == int32(0) {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
							v111 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v111
							return v111
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4))) = v11
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(18584248)
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v100
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v121
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4))) = v123 + int32(1)
							v130 = int32(0)
							return v130
						}
					}
				}
			}
		}
	}
}
func F__ZN15st_ha_check_opt4initEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v9 = m.G0
	v10 = int32(16)
	v11 = v9 - v10
	m.G0 = v11
	v14 = F___clock_gettime(m, v2, v11)
	mBase = m.M
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
	v16 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))))
	m.G0 = v11 + v10
	v23 = base.I64_div_u_s(v16, int64(1000))
	v26 = base.I64_div_u_s(v15*int64(1000000)+v23, int64(1000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v26
	return
}
func F__ZN15wait_for_commit18prior_commit_errorEP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 556, 4)))
	if v3 == int32(0) {
		v7 = int32(0)
		F_my_error(m, int32(1964), v7, v7)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN15wait_for_commit26wakeup_subsequent_commits2Ei(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v5 == int32(0) {
		v8 = F___pthread_mutex_lock(m, l0)
		mBase = m.M
		v9 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
		v14 = F___pthread_mutex_unlock(m, l0)
		mBase = m.M
		if v11 != 0 {
			v17 = v11
			for {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4)))
				v20 = F___pthread_mutex_lock(m, v17)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = l1
				v22 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(88), 4))), uint32(v22))
				v26 = v17 + int32(28)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				if v28 == v22 {
					v32 = F___private_cond_signal(m, v26, int32(1))
					mBase = m.M
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
					if v33 != 0 {
						v35 = v17 + int32(36)
						for {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v42 = base.AtomicRmwCmpxchg32(m, v35, int32(0), v38, v38+int32(1))
							if v38 != v42 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v35, int32(1))
						mBase = m.M
					} else {
					}
				}
				v52 = F___pthread_mutex_unlock(m, v17)
				mBase = m.M
				if v19 != 0 {
					v17 = v19
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v57 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v57)
	} else {
	}
	return
}
func F__ZN16AbstractCallback4initEyPK11buf_block_t(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int64
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v316 int64
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	v11 = m.G0
	v13 = v11 - int32(176)
	m.G0 = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 8))) = l1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(54))), 0, 4)))
	v20 = int32(16)
	v25 = int32(8)
	v29 = int32(base.Ui32((v19^base.I32_rotr(v19, v20))&int32(-16711936))>>(uint(v25)%32)) ^ base.I32_rotr(v19, v25)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v29
	if v29&v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v13 + int32(176)
	return v346
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v145 & int32(-1025)
	v160 = v145 & int32(16)
	if v160 != 0 {
		goto L49
	} else {
		goto L50
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v138
	v145 = v138
	goto L2
L4:
	;
	if base.Ui32(v29) <= base.Ui32(int32(223)) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if v19 == int32(0) {
		v145 = v29
		goto L2
	} else {
		goto L12
	}
L7:
	;
	if base.Ui32(v29&int32(15)-int32(3)) < base.Ui32(int32(5)) {
		v145 = v29
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v19 != int32(-1) {
		v138 = v29
		goto L3
	} else {
		goto L11
	}
L10:
	;
	goto L9
L11:
	;
	v346 = int32(37)
	goto L1
L12:
	;
	v47 = v29 & int32(33)
	if v29&int32(-67584) != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v83 = int32(37)
	if base.Ui32(int32(262143)) < base.Ui32(v29) {
		v346 = v83
		goto L1
	} else {
		goto L31
	}
L14:
	;
	if v47 == int32(32) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v55 = int32(base.Ui32(v29)>>(uint(int32(6))%32)) & int32(15)
	if int32(1)<<(uint(v55)%32)&int32(38) != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v63 = base.B2i32(base.Ui32(v55) <= base.Ui32(int32(5)))
	goto L18
L17:
	;
	v63 = int32(0)
	goto L18
L18:
	;
	if v63 != 0 {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	if v29&int32(512) != 0 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v69 = int32(base.Ui32(v29)>>(uint(int32(1))%32)) & int32(7)
	if v69 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v47 != int32(33) {
		goto L13
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v55 == int32(0) {
		v145 = v29
		goto L2
	} else {
		goto L29
	}
L24:
	;
	if v55 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v73 = v55
	goto L27
L26:
	;
	v73 = int32(5)
	goto L27
L27:
	;
	if base.Ui32(v73) < base.Ui32(v69) {
		goto L13
	} else {
		goto L28
	}
L28:
	;
	goto L23
L29:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v78 != int32(16384) {
		v145 = v29
		goto L2
	} else {
		goto L30
	}
L30:
	;
	goto L13
L31:
	;
	if v47 == int32(32) {
		v346 = v83
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v88 = int32(6144)
	if v29&v88 == v88 {
		v346 = v83
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v93 = int32(base.Ui32(v29) >> (uint(int32(6)) % 32))
	v97 = int32(base.Ui32(v29)>>(uint(int32(7))%32)) & int32(15)
	if (v93^base.B2i32(v97 != int32(0)))&int32(1) != 0 {
		v346 = v83
		goto L1
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(int32(9)) < base.Ui32(v97) {
		v346 = v83
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v108 = int32(base.Ui32(v29)>>(uint(int32(13))%32)) & int32(15)
	if int32(1)<<(uint(v108)%32)&int32(38) != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v116 = base.B2i32(base.Ui32(v108) <= base.Ui32(int32(5)))
	goto L38
L37:
	;
	v116 = int32(0)
	goto L38
L38:
	;
	if v116 != 0 {
		v346 = v83
		goto L1
	} else {
		goto L39
	}
L39:
	;
	if v29&int32(65536) != 0 {
		v346 = v83
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v122 = int32(base.Ui32(v29)>>(uint(int32(1))%32)) & int32(7)
	if v122 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if v47 != int32(33) {
		v346 = v83
		goto L1
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v138 = v93<<(uint(int32(16))%32)&int32(65536) | (v29&int32(47) | v108<<(uint(int32(6))%32))
	goto L3
L44:
	;
	if v108 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v126 = v108
	goto L47
L46:
	;
	v126 = int32(5)
	goto L47
L47:
	;
	if base.Ui32(v126) < base.Ui32(v122) {
		v346 = v83
		goto L1
	} else {
		goto L48
	}
L48:
	;
	goto L43
L49:
	;
	v161 = int32(0)
	goto L51
L50:
	;
	v161 = int32(base.Ui32(v145)>>(uint(int32(1))%32)) & int32(15)
	goto L51
L51:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v161)
	if v160 != 0 {
		goto L59
	} else {
		goto L60
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 4))) = v178
	if v160 != 0 {
		goto L66
	} else {
		goto L67
	}
L53:
	;
	v178 = int32(0)
	goto L52
L54:
	;
	v178 = int32(65536)
	goto L52
L55:
	;
	v178 = int32(32768)
	goto L52
L56:
	;
	if v160 != 0 {
		goto L62
	} else {
		goto L63
	}
L57:
	;
	v178 = v160 << (uint(int32(10)) % 32)
	goto L52
L58:
	;
	v178 = int32(8192)
	goto L52
L59:
	;
	v166 = v145
	goto L61
L60:
	;
	v166 = int32(base.Ui32(v145) >> (uint(int32(6)) % 32))
	goto L61
L61:
	;
	switch v166 & int32(15) {
	case 0:
		goto L56
	default:
		goto L53
	case 3:
		v178 = int32(4096)
		goto L52
	case 4:
		goto L58
	case 5:
		goto L57
	case 6:
		goto L55
	case 7:
		goto L54
	}
L62:
	;
	v174 = int32(0)
	goto L64
L63:
	;
	v174 = int32(16384)
	goto L64
L64:
	;
	v178 = v174
	goto L52
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v200
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v203 != v178 {
		goto L74
	} else {
		goto L75
	}
L66:
	;
	v184 = v145&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v184) {
		v200 = int32(0)
		goto L65
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v194 = int32(base.Ui32(v145)>>(uint(int32(1))%32)) & int32(7)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v194 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184<<(uint(int32(2))%32))), 16857456, 4)))
	v200 = v189
	goto L65
L70:
	;
	v198 = int32(512) << (uint(v194) % 32)
	goto L72
L71:
	;
	v198 = v197
	goto L72
L72:
	;
	v200 = v198
	goto L65
L73:
	;
	F__ZN2ib5errorD2Ev(m, v212)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L77
	} else {
		goto L122
	}
L74:
	;
	v206 = v13 + int32(12)
	base.MemoryFill(m, v206, int32(0), int32(140))
	v212 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v206)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	if l1&base.I64_extend_i32_u(v200-int32(1)) != int64(0) {
		goto L88
	} else {
		goto L89
	}
L77:
	;
	return int32(0)
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = int32(8921297)
	goto L79
L79:
	;
	v220 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v212, v13+int32(172))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v236 = int32(m.ExcTag)
	v237 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib5errorD2Ev(m, v212)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L77
	} else {
		goto L86
	}
L82:
	;
	v224 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v220, v13+int32(156))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = int32(8921206)
	v230 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v224, v13+int32(172))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v233 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v230, int32(27619104))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L81
	} else {
		goto L85
	}
L85:
	;
	goto L73
L86:
	;
	{
		m.ExcTag = uint32(v236)
		m.ExcVals[0] = uint64(v237)
		m.ExcPending = 1
	}
	goto L77
L87:
	;
	F__ZN2ib5errorD2Ev(m, v256)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L77
	} else {
		goto L121
	}
L88:
	;
	v250 = v13 + int32(12)
	base.MemoryFill(m, v250, int32(0), int32(140))
	v256 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v250)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L77
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v286 == int32(-1) {
		goto L100
	} else {
		goto L101
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = int32(8921177)
	goto L92
L92:
	;
	v262 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v256, v13+int32(172))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v279 = int32(m.ExcTag)
	v280 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib5errorD2Ev(m, v256)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L77
	} else {
		goto L99
	}
L95:
	;
	v266 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v262, v13+int32(160))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = int32(8921260)
	v272 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v266, v13+int32(172))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v276 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v272, v13+int32(152))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L94
	} else {
		goto L98
	}
L98:
	;
	goto L87
L99:
	;
	{
		m.ExcTag = uint32(v279)
		m.ExcVals[0] = uint64(v280)
		m.ExcPending = 1
	}
	goto L77
L100:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 38, 4)))
	v295 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v289^base.I32_rotr(v289, int32(16)))&int32(-16711936))>>(uint(v295)%32)) ^ base.I32_rotr(v289, v295)
	goto L102
L101:
	;
	goto L102
L102:
	;
	v302 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v302
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v305 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	if v305 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 170, 4)))
	if v320 == int32(16777216) {
		v346 = v302
		goto L1
	} else {
		goto L110
	}
L106:
	;
	goto L105
L107:
	;
	F_dlfree(m, v305)
	mBase = m.M
	goto L106
L108:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v309 == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v313 = F_malloc_usable_size(m, v305)
	mBase = m.M
	v316 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v313))
	goto L107
L110:
	;
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v324 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v328 = int32(512) << (uint(v324) % 32)
	goto L113
L112:
	;
	v328 = v327
	goto L113
L113:
	;
	v330 = F__ZnwmRKSt9nothrow_t(m, v328, int32(16486836))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L77
	} else {
		goto L114
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v330
	if v330 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v346 = int32(13)
	goto L1
L116:
	;
	goto L117
L117:
	;
	if v328 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	base.MemoryCopy(m, v330, v16, v328)
	goto L120
L119:
	;
	goto L120
L120:
	;
	v346 = int32(0)
	goto L1
L121:
	;
	v346 = int32(37)
	goto L1
L122:
	;
	v346 = int32(37)
	goto L1
}
func F__ZN16Global_read_lock21lock_global_read_lockEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	v6 = m.G0
	v8 = v6 - int32(448)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 != 0 {
		v80 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(448)
	return v80
L2:
	;
	v12 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 440, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 436, 4))) = int32(16781456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(-1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10352, 4)))
	if v20 != int32(5) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v24 = int32(0)
	F_my_error(m, int32(4145), v24, v24)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	F__Z24mysql_ha_cleanup_no_freeP3THD(m, l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	v80 = int32(1)
	goto L1
L8:
	;
	v36 = int32(8951523)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v8+int32(12), int32(0), v36, v36, int32(5), int32(2), int32(8704322), int32(1133))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L10
L10:
	;
	v51 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 444, 1))) = uint8(v51)
	v54 = v8 + int32(436)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	if v63 != 0 {
		v80 = int32(1)
		goto L1
	} else {
		goto L19
	}
L12:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2128, 4)))
	v63 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l1+int32(296), v8+int32(12), base.F64_convert_i32_u(v61))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L6
	} else {
		goto L16
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v56
	goto L15
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v54
	goto L12
L16:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v66
	goto L17
L17:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 444, 1))))
	if v68 != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	v80 = int32(0)
	goto L1
}
func F__ZN16Json_schema_type14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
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
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v74 int32
	_ = v74
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	switch v12 - int32(2) {
	case 0:
		goto L5
	case 1:
		goto L4
	default:
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v74
L2:
	;
	v74 = int32(1)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8631775)
	F_my_error(m, int32(4193), int32(0), v10)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L7
	} else {
		goto L19
	}
L4:
	;
	v51 = F__Z16json_assign_typePjP16st_json_engine_t(m, l0+int32(32), l3)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L7
	} else {
		goto L18
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	v16 = F_json_scan_next(m, l3)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v74 = base.B2i32(v46 != int32(0))
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	if v16 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L10
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
	if v29 < v15 {
		goto L6
	} else {
		goto L12
	}
L11:
	;
	goto L6
L12:
	;
	v31 = F_json_read_value(m, l3)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if v31 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v33 = F__Z16json_assign_typePjP16st_json_engine_t(m, l0+int32(32), l3)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v35 = F_json_scan_next(m, l3)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	if v35 == int32(0) {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L11
L18:
	;
	v74 = v51
	goto L1
L19:
	;
	goto L2
}
func F__ZN16Mrr_index_reader8positionEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 36, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 316, 4)))
	m.T0[v6].(func(*base.Module, int32, int32))(m, v2, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZN16Rowid_seq_cursorD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023368)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v7 != 0 {
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v10 == int32(0) {
				return l0
			} else {
				F_end_slave_io_cache(m, v10)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					F_my_free(m, v15)
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				}
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v10 == int32(0) {
			return l0
		} else {
			F_end_slave_io_cache(m, v10)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				F_my_free(m, v15)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			}
		}
	}
}
func F__ZN16Sys_var_keycache13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v10 != 0 {
		v11 = l2 + int32(24)
	} else {
		v11 = int32(18584136)
	}
	v12 = F__Z13get_key_cachePK25st_mysql_const_lex_string(m, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v26 = v12
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 66, 1))))
			if v27 != 0 {
				return int32(1)
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				v32 = m.T0[v31].(func(*base.Module, int32, int32, int32, int64) int32)(m, l1, v26, v30, v6)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					return v32
				}
			}
		} else {
			if v6 == int64(0) {
				return int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = F__Z16create_key_cachePKcm(m, v20, v21)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v22 != 0 {
						v26 = v22
						v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 66, 1))))
						if v27 != 0 {
							return int32(1)
						} else {
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
							v32 = m.T0[v31].(func(*base.Module, int32, int32, int32, int64) int32)(m, l1, v26, v30, v6)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								return v32
							}
						}
					} else {
						return int32(1)
					}
				}
			}
		}
	}
}
func F__ZN16chunk_data_flush9copy_dataEPhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l3 != 0 {
		base.MemoryFill(m, l2, int32(255), l3)
	} else {
	}
	v7 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
	return
}
func F__ZN16cmp_item_decimal11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	v6 = l0 + int32(12)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 168, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int32)(m, l1, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v9 == int32(0) {
		} else {
			if v9 == v6 {
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v14
				v16 = int32(0)
				base.Simd_p_fx0(m, v9, v6)
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v20
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v22
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v24
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v26
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v28
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v30
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v32
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v34
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l0 + int32(32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v36
			}
		}
		v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v42)
		return
	}
}
func F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int64
	_ = v67
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int64
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v132 float64
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 float64
	_ = v143
	var v145 int32
	_ = v145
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
	var v159 float64
	_ = v159
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v194 int64
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v243 int64
	_ = v243
	var v245 int64
	_ = v245
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v259 int64
	_ = v259
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v315 int32
	_ = v315
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))))
	if v18 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v22 = v21
	goto L3
L2:
	;
	v22 = v17
	goto L3
L3:
	;
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v315
L5:
	;
	v32 = v22
	v33 = v18 ^ int32(1)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v315 = int32(0)
	goto L4
L8:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 25, 1))))
	if v41&int32(28) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v46 = m.G0
	v48 = v46 - int32(80)
	m.G0 = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = v50 + v33*int32(28)
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 8))) = v54
	base.Simd_p_fx972(m, v53, v48)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v65 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4))) = v65
	v67 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 8))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 8))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v62
	v79 = v64 + v33<<(uint(int32(4))%32)
	if v64 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v286 = v33
	goto L12
L12:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 60, 4)))
	if v294 != 0 {
		v32 = v294
		v33 = v286
		goto L8
	} else {
		goto L80
	}
L13:
	;
	v81 = v79
	goto L15
L14:
	;
	v81 = v65
	goto L15
L15:
	;
	goto L16
L16:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
	if v82 != 0 {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	if v206 != 0 {
		goto L58
	} else {
		goto L59
	}
L18:
	;
	v212 = int32(m.ExcTag)
	v213 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v48
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4)))
	if v216 != 0 {
		goto L50
	} else {
		goto L51
	}
L19:
	;
	v206 = F__ZN7BtrBulk6finishE7dberr_t(m, v48+int32(24), v200)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L18
	} else {
		goto L49
	}
L20:
	;
	v183 = int32(0)
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 1))))
	if v184&int32(64) == v183 {
		v200 = v183
		goto L19
	} else {
		goto L46
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1500, 4))) = v62
	v200 = v178
	goto L19
L22:
	;
	if v175 == int32(0) {
		goto L20
	} else {
		goto L45
	}
L23:
	;
	v150 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 32, 4)))
	v153 = int32(0)
	v159 = float64(0)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v165 != v150 {
		goto L41
	} else {
		goto L42
	}
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 32, 4)))
	v84 = int32(1023)
	v85 = v83 & v84
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4)))
	v90 = int32(base.Ui32(v86)>>(uint(int32(10))%32)) & v84
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 1))))
	if v93&int32(128) != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 32, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v132 = float64(0)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v135 = F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m, l2, v48+int32(4), v81, v128, l0+int32(12), int32(1), v132, v132, v134)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L18
	} else {
		goto L38
	}
L27:
	;
	if v81 == int32(0) {
		goto L23
	} else {
		goto L34
	}
L28:
	;
	F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm(m, v62, v90, v85, v48+int32(4), v92, v91, int32(0), v82)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L18
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v105 = int32(0)
	F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm(m, v62, v90, v85, v105, v92, v91, v105, v82)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L18
	} else {
		goto L33
	}
L31:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	if v102 == int32(0) {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v178 = int32(17)
	goto L21
L33:
	;
	goto L27
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v112 == int32(-1) {
		goto L23
	} else {
		goto L35
	}
L35:
	;
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8))) = v115 + base.I64_extend_i32_u(v82)
	v119 = F__ZN16row_merge_bulk_t17write_to_tmp_fileEm(m, l0, v33)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L18
	} else {
		goto L36
	}
L36:
	;
	if v119 != 0 {
		v178 = v119
		goto L21
	} else {
		goto L37
	}
L37:
	;
	goto L26
L38:
	;
	if v135 != 0 {
		v178 = v135
		goto L21
	} else {
		goto L39
	}
L39:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 32, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v143 = float64(0)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v148 = F__ZL29row_merge_insert_index_tuplesP5trx_tP12dict_index_tPK12dict_table_tRK13pfs_os_file_tPhPK15row_merge_buf_tP7BtrBulkyddS9_mP16ut_stage_alter_tP12merge_file_t(m, l2, v62, v63, v79, v138, int32(0), v48+int32(24), int64(0), v143, v143, v145, l0+int32(32))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L18
	} else {
		goto L40
	}
L40:
	;
	v175 = v148
	goto L22
L41:
	;
	v168 = l0 + int32(32)
	goto L43
L42:
	;
	v168 = v153
	goto L43
L43:
	;
	v169 = F__ZL29row_merge_insert_index_tuplesP5trx_tP12dict_index_tPK12dict_table_tRK13pfs_os_file_tPhPK15row_merge_buf_tP7BtrBulkyddS9_mP16ut_stage_alter_tP12merge_file_t(m, l2, v62, v63, v48, v153, v48+int32(48), v48+int32(24), int64(0), v159, v159, v153, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L18
	} else {
		goto L44
	}
L44:
	;
	v175 = v169
	goto L22
L45:
	;
	v178 = v175
	goto L21
L46:
	;
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 48, 2))))
	if v189&int32(1023) == int32(0) {
		v200 = v183
		goto L19
	} else {
		goto L47
	}
L47:
	;
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 320, 8)))
	F__Z17btr_write_autoincP5trx_tP12dict_index_tyb(m, l2, v62, v194-int64(1), int32(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L18
	} else {
		goto L48
	}
L48:
	;
	v200 = v183
	goto L19
L49:
	;
	goto L17
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 4))) = v216
	if v216 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	goto L52
L52:
	;
	{
		m.ExcTag = uint32(v212)
		m.ExcVals[0] = uint64(v213)
		m.ExcPending = 1
	}
	goto L57
L53:
	;
	goto L52
L54:
	;
	F_dlfree(m, v216)
	mBase = m.M
	goto L53
L55:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v221 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v225 = F_malloc_usable_size(m, v216)
	mBase = m.M
	v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
	goto L54
L57:
	;
	return int32(0)
L58:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4)))
	if v247 != 0 {
		goto L65
	} else {
		goto L66
	}
L59:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 1))))
	if v233&int32(64) == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	if v81 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 232, 8))) = v245
	goto L58
L62:
	;
	v245 = base.I64_extend_i32_u(v82)
	goto L61
L63:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v240 == int32(-1) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8)))
	v245 = v243
	goto L61
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 4))) = v247
	if v247 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	goto L67
L67:
	;
	m.G0 = v48 + int32(80)
	if v206 != 0 {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	goto L67
L69:
	;
	F_dlfree(m, v247)
	mBase = m.M
	goto L68
L70:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v252 == int32(0) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v256 = F_malloc_usable_size(m, v247)
	mBase = m.M
	v259 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v256))
	goto L69
L72:
	;
	if v206 != int32(17) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v286 = v33 + int32(1)
	goto L12
L75:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v266&int32(6291456) == int32(0) {
		v315 = v206
		goto L4
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1500, 4))) = v32
	return int32(17)
L78:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	F__Z15my_error_innodb7dberr_tPKcm(m, v206, v271, v266&int32(16383))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L57
	} else {
		goto L79
	}
L79:
	;
	return v206
L80:
	;
	goto L9
}
func F__ZN16rpl_binlog_state11drop_domainEP16st_dynamic_arrayP21rpl_binlog_state_basePcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v206 int32
	_ = v206
	var v227 int32
	_ = v227
	var v237 int32
	_ = v237
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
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
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int64
	_ = v311
	var v312 int64
	_ = v312
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v454 int32
	_ = v454
	var v463 int32
	_ = v463
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	v4 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(224)
	m.G0 = v22
	v27 = int32(4)
	v33 = F_init_dynamic_array2(m, v4, v22+int32(188), v27, v22+int32(112), int32(16), v27, v4)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v38 = F___pthread_mutex_lock(m, int32(27468816))
	mBase = m.M
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v39)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v41 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v55 = v4
	goto L6
L4:
	;
	goto L5
L5:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v227 != 0 {
		goto L46
	} else {
		goto L47
	}
L6:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v55) < base.Ui32(v66) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 4)))
	if v74 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v55*int32(12))), 8, 4)))
	v73 = v72
	goto L11
L10:
	;
	v73 = int32(0)
	goto L11
L11:
	;
	goto L8
L12:
	;
	v76 = v73 + int32(4)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4)))
	v84 = int32(0)
	goto L15
L13:
	;
	goto L14
L14:
	;
	v206 = v55 + int32(1)
	if v206 != v41 {
		v55 = v206
		goto L6
	} else {
		goto L44
	}
L15:
	;
	if base.Ui32(v84) < base.Ui32(v77) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L14
L17:
	;
	v184 = v84 + int32(1)
	if base.Ui32(v184) <= base.Ui32(v77) {
		v84 = v184
		goto L15
	} else {
		goto L43
	}
L18:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 220, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 216, 4))) = v111
	v119 = F_my_hash_search(m, int32(27468748), v22+int32(220), int32(4))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L29
	}
L19:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
	if base.Ui32(v84) < base.Ui32(v100) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 4)))
	v110 = v109
	goto L18
L22:
	;
	if v107 != v74 {
		v110 = v107
		goto L18
	} else {
		goto L26
	}
L23:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v84*int32(12))), 8, 4)))
	v107 = v106
	goto L25
L24:
	;
	v107 = int32(0)
	goto L25
L25:
	;
	goto L22
L26:
	;
	goto L17
L27:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v161 != 0 {
		goto L38
	} else {
		goto L39
	}
L28:
	;
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 8)))
	if base.Ui64(v141) <= base.Ui64(v140) {
		goto L27
	} else {
		goto L36
	}
L29:
	;
	if v119 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v121 = int32(4)
	v126 = F_my_hash_search(m, v119+v121, v22+int32(216), v121)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L1
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4))) = v130
	v138 = F_snprintf(m, l2, int32(512), int32(8673401), v22+int32(48))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	if v126 != 0 {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	goto L27
L36:
	;
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(88))), 0, 8))) = v141
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(80))), 0, 8))) = v144
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 8))) = v140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 8))) = v143
	v153 = F_snprintf(m, l2, int32(512), int32(8558476), v22-int32(-64))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	goto L27
L38:
	;
	v162 = m.G1
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(372))), 0, 4)))
	goto L41
L39:
	;
	goto L40
L40:
	;
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v175)
	goto L17
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = l2
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v165, int32(1), int32(1076), int32(8836877), v22+int32(32))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	goto L16
L44:
	;
	goto L7
L45:
	;
	v517 = F___pthread_mutex_unlock(m, int32(27468816))
	mBase = m.M
	F_delete_dynamic(m, v22+int32(188))
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L1
	} else {
		goto L98
	}
L46:
	;
	v237 = int32(0)
	goto L49
L47:
	;
	goto L48
L48:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 4)))
	if v454 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4))) = int32(0)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v254 = v251 + v252*v237
	v256 = F_my_hash_search(m, int32(27468748), v254, int32(4))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L1
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4))) = v256
	if v256 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v432 = v237 + int32(1)
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v432) < base.Ui32(v433) {
		v237 = v432
		goto L49
	} else {
		goto L86
	}
L53:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 16, 4)))
	if v259 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	v401 = m.G1
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(372))), 0, 4)))
	goto L84
L56:
	;
	v265 = v256
	v266 = int32(0)
	goto L59
L57:
	;
	v332 = v256
	goto L58
L58:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 4)))
	if v347 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L59:
	;
	v281 = v265 + int32(4)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 4)))
	if base.Ui32(v266) < base.Ui32(v283) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v332 = v325
	goto L58
L61:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 220, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 216, 4))) = v291
	v298 = F_my_hash_search(m, l1, v22+int32(220), int32(4))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L1
	} else {
		goto L67
	}
L62:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 20, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v266*int32(12))), 8, 4)))
	v290 = v289
	goto L64
L63:
	;
	v290 = int32(0)
	goto L64
L64:
	;
	goto L61
L65:
	;
	v324 = v266 + int32(1)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 16, 4)))
	if base.Ui32(v324) < base.Ui32(v326) {
		v265 = v325
		v266 = v324
		goto L59
	} else {
		goto L73
	}
L66:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v315
	v321 = F_snprintf(m, l2, int32(512), int32(8489573), v22+int32(16))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L1
	} else {
		goto L72
	}
L67:
	;
	if v298 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v302 = int32(4)
	v307 = F_my_hash_search(m, v298+v302, v22+int32(216), v302)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L1
	} else {
		goto L69
	}
L69:
	;
	if v307 == int32(0) {
		goto L66
	} else {
		goto L70
	}
L70:
	;
	v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 8)))
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 8, 8)))
	if v311 == v312 {
		goto L65
	} else {
		goto L71
	}
L71:
	;
	goto L66
L72:
	;
	v499 = l2
	goto L45
L73:
	;
	goto L60
L74:
	;
	v399 = F_insert_dynamic(m, v22+int32(188), v22+int32(108))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L1
	} else {
		goto L83
	}
L75:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 204, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 188, 4)))
	v357 = v351
	v359 = v347
	goto L76
L76:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if v332 != v371 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v359 != 0 {
		goto L52
	} else {
		goto L82
	}
L78:
	;
	v375 = v359 - int32(1)
	if v375 != 0 {
		v357 = v357 + v350
		v359 = v375
		goto L76
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	goto L74
L82:
	;
	goto L74
L83:
	;
	goto L52
L84:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v405
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v404, int32(1), int32(1076), int32(8621310), v22)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L1
	} else {
		goto L85
	}
L85:
	;
	goto L52
L86:
	;
	goto L50
L87:
	;
	v499 = int32(8951523)
	goto L45
L88:
	;
	goto L89
L89:
	;
	v463 = int32(0)
	goto L90
L90:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 188, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 204, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+v479*v463)), 0, 4)))
	F_my_hash_free(m, v482+int32(4))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L1
	} else {
		goto L92
	}
L91:
	;
	if v492 != 0 {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	v488 = F_my_hash_delete(m, int32(27468748), v482)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L1
	} else {
		goto L93
	}
L93:
	;
	v491 = v463 + int32(1)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 4)))
	if base.Ui32(v491) < base.Ui32(v492) {
		v463 = v491
		goto L90
	} else {
		goto L94
	}
L94:
	;
	goto L91
L95:
	;
	v496 = int32(0)
	goto L97
L96:
	;
	v496 = int32(8951523)
	goto L97
L97:
	;
	v499 = v496
	goto L45
L98:
	;
	m.G0 = v22 + int32(224)
	return v499
}
func F__ZN16subselect_engine11may_be_nullEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	return v2
}
func F__ZN17Aggregator_simple11arg_is_nullEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4)))
	if l1 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v55
L2:
	;
	if v6 == int32(0) {
		v55 = v3
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	if v6 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v12 = v7
	v14 = v6
	goto L6
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 2))))
	if v17&int32(1) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v55 = v3
	goto L1
L8:
	;
	v35 = v14 - int32(1)
	if v35 != 0 {
		v12 = v12 + int32(4)
		v14 = v35
		goto L6
	} else {
		goto L13
	}
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 348, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v24 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	return int32(1)
L13:
	;
	goto L7
L14:
	;
	return int32(0)
L15:
	;
	goto L16
L16:
	;
	v42 = v7
	v43 = v6 - int32(1)
	goto L17
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 74, 1))))
	if v47 != 0 {
		v55 = v47
		goto L1
	} else {
		goto L19
	}
L18:
	;
	v55 = v47
	goto L1
L19:
	;
	if v43 != 0 {
		v42 = v42 + int32(4)
		v43 = v43 - int32(1)
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
}
func F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v5 = int32(0)
	v12 = m.G0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if v21 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v14 = F_strdup_root(m, l1, v13)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L1
L5:
	;
	return
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14
	if v14 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	return
L8:
	;
	return
L9:
	;
	goto L10
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v30 = v24
	v31 = int32(16)
	v35 = v5
	v36 = v5
	goto L11
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v31-int32(16))), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4)))
	v42 = F_strlen(m, v41)
	mBase = m.M
	v44 = v42 + int32(1)
	v45 = F_alloc_root(m, l1, v44)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	return
L13:
	;
	goto L12
L14:
	;
	if v45 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v44 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	base.MemoryCopy(m, v45, v41, v44)
	goto L18
L17:
	;
	goto L18
L18:
	;
	goto L19
L19:
	;
	v51 = F_alloc_root(m, l1, int32(8))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v51 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L5
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v31)), 0, 4)))
	v79 = v78 + v35
	if base.Ui32(l3) <= base.Ui32(v79) {
		goto L13
	} else {
		goto L28
	}
L25:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(18584248)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v51
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v72 + int32(1)
	goto L24
L28:
	;
	v84 = v36 + int32(1)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if base.Ui32(v84) < base.Ui32(v85) {
		v30 = v76
		v31 = v31 + int32(28)
		v35 = v79
		v36 = v84
		goto L11
	} else {
		goto L29
	}
L29:
	;
	goto L13
}
func F__ZN17Firstmatch_picker13set_from_prevEP8POSITION(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 1))))
	if v3 == int32(1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(61)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v8
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v10
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v12
	}
	v14 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v14)
	return
}
func F__ZN17Firstmatch_picker9mark_usedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v2)
	return
}
func F__ZN17IndexDefragmenter15get_child_pagesEP11buf_block_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 float32
	_ = v246
	var v247 int32
	_ = v247
	var v250 float32
	_ = v250
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 float32
	_ = v289
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int64
	_ = v322
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v335 int64
	_ = v335
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v400 int32
	_ = v400
	var v413 int32
	_ = v413
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v508 int32
	_ = v508
	v3 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(32)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(99))), 0, 2))))
	v28 = int32(8)
	v34 = (v27<<(uint(v28)%32) | int32(base.Ui32(v27)>>(uint(v28)%32))) & int32(65535)
	if base.Ui32(v34) <= base.Ui32(int32(115)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v22 + int32(32)
	return v508
L2:
	;
	v74 = v64
	goto L10
L3:
	;
	v64 = int32(0)
	v66 = v24 + int32(116)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v42 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v46 = (v24 + int32(101)) & (v42 - v44)
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(40))), 0, 2))))
	v52 = int32(8)
	if base.Ui32(v34) <= base.Ui32((v51<<(uint(v52)%32)|int32(base.Ui32(v51)>>(uint(v52)%32)))&int32(65535)) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v60 = v46 + v34
	goto L8
L7:
	;
	v60 = v42
	goto L8
L8:
	;
	v62 = v24 + int32(116)
	if v60 == v62 {
		v508 = v3
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v64 = v60
	v66 = v62
	goto L2
L10:
	;
	goto L14
L11:
	;
	v508 = v3
	goto L1
L12:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v450 = int32(65535)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 8))) = base.I64_extend_i32_u(v109&(v446-int32(1))&v450)<<(uint(int64(32))%64) | v108
	v459 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(2))), 0, 2))))
	v460 = int32(8)
	v466 = (v459<<(uint(v460)%32) | int32(base.Ui32(v459)>>(uint(v460)%32))) & v450
	if base.Ui32(int32(116)) <= base.Ui32(v466) {
		goto L110
	} else {
		goto L111
	}
L13:
	;
	v508 = int32(37)
	goto L1
L14:
	;
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(4))), 0, 2))))
	v100 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v74, (int32(base.Ui32(v88)>>(uint(int32(9))%32))|v88<<(uint(int32(7))%32))&int32(1023)-int32(1), v22+int32(12))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L108
	} else {
		goto L109
	}
L17:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v102 != int32(4) {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v106) <= base.Ui32(v100) {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v109 = v100 + v74
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v116 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(base.Ui32((v110^base.I32_rotr(v110, int32(16)))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v110, v116)
	v123 = v22 + v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v123
	v127 = int32(0)
	v128 = m.G0
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v133 = v22 + int32(24)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v134 == v127 {
		v218 = v127
		goto L21
	} else {
		goto L22
	}
L20:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 1))) = uint8(v413)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = v400
	goto L12
L21:
	;
	v236 = F__Znwm(m, int32(24))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L16
	} else {
		goto L52
	}
L22:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v138 = int32(1)
	v141 = base.I32_popcnt(v134)
	if base.Ui32(v141) <= base.Ui32(v138) {
		v146 = (v134 - v138) & v131
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v146<<(uint(int32(2))%32))), 0, 4)))
	if v150 == int32(0) {
		v218 = v146
		goto L21
	} else {
		goto L26
	}
L24:
	;
	if base.Ui32(v131) < base.Ui32(v134) {
		v146 = v131
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v145 = base.I32_rem_u_s(v131, v134)
	v146 = v145
	goto L23
L26:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	if v153 == int32(0) {
		v218 = v146
		goto L21
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(v141) < base.Ui32(int32(2)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v166 = v153
	goto L31
L29:
	;
	goto L30
L30:
	;
	v193 = v153
	goto L40
L31:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	if v131 != v179 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v218 = v146
	goto L21
L33:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	if v186 != 0 {
		v166 = v186
		goto L31
	} else {
		goto L39
	}
L34:
	;
	if v179&(v134-int32(1)) != v146 {
		v218 = v146
		goto L21
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4)))
	if v183 != v131 {
		goto L33
	} else {
		goto L38
	}
L37:
	;
	goto L33
L38:
	;
	v400 = v166
	v413 = int32(0)
	goto L20
L39:
	;
	goto L32
L40:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	if v131 != v206 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v218 = v146
	goto L21
L42:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	if v215 != 0 {
		v193 = v215
		goto L40
	} else {
		goto L51
	}
L43:
	;
	if base.Ui32(v134) <= base.Ui32(v206) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 4)))
	if v212 != v131 {
		goto L42
	} else {
		goto L50
	}
L46:
	;
	v209 = base.I32_rem_u_s(v206, v134)
	v210 = v209
	goto L48
L47:
	;
	v210 = v206
	goto L48
L48:
	;
	if v210 != v146 {
		v218 = v146
		goto L21
	} else {
		goto L49
	}
L49:
	;
	goto L42
L50:
	;
	v400 = v193
	v413 = int32(0)
	goto L20
L51:
	;
	goto L41
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = int32(0)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(20))), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 4))) = v242
	v246 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v250 = base.F32_convert_i32_u(v247 + int32(1))
	if v134 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v356 = v353 + v349<<(uint(int32(2))%32)
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	if v357 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L54:
	;
	if base.F32_lt(base.F32_mul(v246, base.F32_convert_i32_u(v134)), v250) == int32(0) {
		v349 = v218
		v350 = v134
		goto L53
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	goto L59
L57:
	;
	goto L56
L58:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v342 = v340 - int32(1)
	if v340&v342 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L59:
	;
	v257 = int32(1)
	v267 = base.B2i32(v134&(v134-v257) != int32(0)) | base.B2i32(base.Ui32(v134) < base.Ui32(int32(3))) | v134<<(uint(v257)%32)
	v270 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(v250, v246)))
	if base.Ui32(v270) < base.Ui32(v267) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	goto L58
L61:
	;
	v321 = int32(m.ExcTag)
	v322 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v128
	if v236 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L62:
	;
	if base.Ui32(v283) <= base.Ui32(v284) {
		goto L71
	} else {
		goto L72
	}
L63:
	;
	v272 = v267
	goto L65
L64:
	;
	v272 = v270
	goto L65
L65:
	;
	if v272 == int32(1) {
		v283 = int32(2)
		v284 = v134
		goto L62
	} else {
		goto L66
	}
L66:
	;
	if v272&(v272-int32(1)) == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v283 = v272
	v284 = v134
	goto L62
L68:
	;
	goto L69
L69:
	;
	v280 = F__ZNSt3__212__next_primeEm(m, v272)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L61
	} else {
		goto L70
	}
L70:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v283 = v280
	v284 = v282
	goto L62
L71:
	;
	if base.Ui32(v284) <= base.Ui32(v283) {
		goto L58
	} else {
		goto L74
	}
L72:
	;
	v314 = v283
	goto L73
L73:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m, l0, v314)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L61
	} else {
		goto L87
	}
L74:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v289 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v292 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(v287), v289)))
	if base.Ui32(v284) < base.Ui32(int32(3)) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if base.Ui32(v310) < base.Ui32(v283) {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	v308 = F__ZNSt3__212__next_primeEm(m, v292)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L61
	} else {
		goto L82
	}
L77:
	;
	if base.Ui32(int32(1)) < base.Ui32(base.I32_popcnt(v284)) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v298 = int32(1)
	if base.Ui32(v292) < base.Ui32(int32(2)) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v307 = v292
	goto L81
L80:
	;
	v307 = v298 << (uint(int32(32)-base.I32_clz(v292-v298)) % 32)
	goto L81
L81:
	;
	v310 = v307
	goto L75
L82:
	;
	v310 = v308
	goto L75
L83:
	;
	v312 = v283
	goto L85
L84:
	;
	v312 = v310
	goto L85
L85:
	;
	if base.Ui32(v284) <= base.Ui32(v312) {
		goto L58
	} else {
		goto L86
	}
L86:
	;
	v314 = v312
	goto L73
L87:
	;
	goto L60
L88:
	;
	{
		m.ExcTag = uint32(v321)
		m.ExcVals[0] = uint64(v322)
		m.ExcPending = 1
	}
	goto L16
L89:
	;
	F_dlfree(m, v236)
	mBase = m.M
	goto L88
L90:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v328 == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v332 = F_malloc_usable_size(m, v236)
	mBase = m.M
	v335 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v332))
	goto L89
L92:
	;
	v349 = v342 & v131
	v350 = v340
	goto L53
L93:
	;
	goto L94
L94:
	;
	if base.Ui32(v131) < base.Ui32(v340) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v349 = v131
	v350 = v340
	goto L53
L96:
	;
	goto L97
L97:
	;
	v348 = base.I32_rem_u_s(v131, v340)
	v349 = v348
	v350 = v340
	goto L53
L98:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v390 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v389 + v390
	v400 = v236
	v413 = v390
	goto L20
L99:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = l0 + int32(8)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	if v366 == int32(0) {
		goto L98
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v236
	goto L98
L102:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
	v371 = v350 - int32(1)
	if v350&v371 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v378<<(uint(int32(2))%32))), 0, 4))) = v236
	goto L98
L104:
	;
	v378 = v371 & v369
	goto L103
L105:
	;
	goto L106
L106:
	;
	if base.Ui32(v369) < base.Ui32(v350) {
		v378 = v369
		goto L103
	} else {
		goto L107
	}
L107:
	;
	v377 = base.I32_rem_u_s(v369, v350)
	v378 = v377
	goto L103
L108:
	;
	return int32(0)
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	v469 = int32(0)
	v471 = (v469 - v446) & v74
	v476 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+int32(40))), 0, 2))))
	v477 = int32(8)
	if base.Ui32(v466) <= base.Ui32((v476<<(uint(v477)%32)|int32(base.Ui32(v476)>>(uint(v477)%32)))&int32(65535)) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v488 = int32(0)
	goto L112
L112:
	;
	if v66 != v488 {
		v74 = v488
		goto L10
	} else {
		goto L116
	}
L113:
	;
	v485 = v471 + v466
	goto L115
L114:
	;
	v485 = v469
	goto L115
L115:
	;
	v488 = v485
	goto L112
L116:
	;
	goto L11
}
func F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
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
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = v15 - v16
	if base.Ui32(int32(4)) <= base.Ui32(v17) {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v16 + int32(4)
		v60 = v20
	} else {
		if v16 == v15 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v29 = v26 + v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v26 + v31
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v29 + int32(4)
			v60 = v34
		} else {
			if v17 != 0 {
				base.MemoryCopy(m, v13+int32(12), v16, v17)
			} else {
			}
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v42
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v45 = v42 + v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v42 + v47
			v51 = int32(4) - v17
			if v51 != 0 {
				base.MemoryCopy(m, v13+int32(12)+v17, v45, v51)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51 + v45
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			v60 = v58
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v60
	v65 = F_alloc_root(m, l1, v60+int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		return int32(0)
	} else {
		if v65 != 0 {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v71 = v69 - v70
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if base.Ui32(v72) <= base.Ui32(v71) {
				v99 = v65
				v100 = v72
				v106 = v70
			} else {
				v75 = v65
				v76 = v72
				v78 = v71
				v82 = v70
				for {
					if v78 != 0 {
						base.MemoryCopy(m, v75, v82, v78)
					} else {
					}
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v86
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v89 = v86 + v88
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v86 + v91
					v94 = v76 - v78
					v95 = v75 + v78
					v96 = v91 - v88
					if base.Ui32(v96) < base.Ui32(v94) {
						v75 = v95
						v76 = v94
						v78 = v96
						v82 = v89
						continue
					} else {
						break
					}
					break
				}
				v99 = v95
				v100 = v94
				v106 = v89
			}
			if v100 != 0 {
				base.MemoryCopy(m, v99, v106, v100)
			} else {
			}
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v109 + v100
			v113 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v100)), 0, 1))) = uint8(v113)
		} else {
		}
		m.G0 = v13 + int32(16)
		return v65
	}
}
func F__ZN17XID_cache_element19lf_hash_initializerEP10st_lf_hashPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v14 = v10 + v11 + int32(12)
	if v14 != 0 {
		base.MemoryCopy(m, l1+int32(12), v9, v14)
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = l1
	return
}
func F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int32
	_ = v38
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v7 != 0 {
		v22 = int32(0)
	} else {
		v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))))
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v9 == v10+base.I64_extend_i32_s(v11-v12) {
			v22 = int32(1)
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))))
			v22 = base.B2i32(v17&int32(10) == int32(0))
		}
	}
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v23 != 0 {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 200, 4)))
		m.T0[v28].(func(*base.Module, int32))(m, l0+int32(176))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
			v32 = v31
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 8))) = int64(0)
			v35, v35__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(192), v35, v35__h)
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v38
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			if v32 != 0 {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
				m.T0[v44].(func(*base.Module, int32))(m, v32)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = int32(0)
					v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))))
					v53 = F_reinit_io_cache(m, l0, int32(2), v42+v49, int32(0))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(0)
						v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v61
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v61 + v64
						if v22 != 0 {
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v68 + int32(1)
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
							if v72 == int32(0) {
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v76 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
							}
						}
						v83 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v83)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v83
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(-1)
						return
					}
				}
			} else {
				v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))))
				v53 = F_reinit_io_cache(m, l0, int32(2), v42+v49, int32(0))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(0)
					v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v61
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v61 + v64
					if v22 != 0 {
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v68 + int32(1)
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						if v72 == int32(0) {
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v76 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
						}
					}
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v83)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v83
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(-1)
					return
				}
			}
		}
	} else {
		v32 = v7
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 8))) = int64(0)
		v35, v35__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(192), v35, v35__h)
		v38 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v38)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v38
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		if v32 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
			m.T0[v44].(func(*base.Module, int32))(m, v32)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = int32(0)
				v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))))
				v53 = F_reinit_io_cache(m, l0, int32(2), v42+v49, int32(0))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(0)
					v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v61
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v61 + v64
					if v22 != 0 {
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v68 + int32(1)
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						if v72 == int32(0) {
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v76 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
						}
					}
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v83)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v83
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(-1)
					return
				}
			}
		} else {
			v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))))
			v53 = F_reinit_io_cache(m, l0, int32(2), v42+v49, int32(0))
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(0)
				v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v59
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v61
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v61 + v64
				if v22 != 0 {
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v68 + int32(1)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					if v72 == int32(0) {
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v76 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
					}
				}
				v83 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v83)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v83
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(-1)
				return
			}
		}
	}
}
func F__ZN17partition_elementC2EPS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v3
	v6 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l0 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l0 + int32(16)
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v20
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(48), v22, v22__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v3
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v35
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 2))) = uint16(v37)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 91, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 91, 1))) = uint8(v41)
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v43)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v45
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v47)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v53
	return
}
func F__ZN18Open_table_context24recover_from_failed_openEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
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
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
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
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int64
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219, v219__h uint64
	_, _ = v219, v219__h
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int64
	_ = v240
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int64
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int64
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v427 int64
	_ = v427
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int64
	_ = v466
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v512, v512__h uint64
	_, _ = v512, v512__h
	var v515 int32
	_ = v515
	var v517 int64
	_ = v517
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v571 int32
	_ = v571
	var v578 int32
	_ = v578
	var v585 int32
	_ = v585
	var v597 int32
	_ = v597
	var v604 int32
	_ = v604
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v640 int32
	_ = v640
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v661, v661__h uint64
	_, _ = v661, v661__h
	var v664 int64
	_ = v664
	var v673 int32
	_ = v673
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v716 int32
	_ = v716
	var v749, v749__h uint64
	_, _ = v749, v749__h
	var v775 int64
	_ = v775
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v862 int64
	_ = v862
	var v865 int32
	_ = v865
	var v869 int32
	_ = v869
	var v870 int64
	_ = v870
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v900 int64
	_ = v900
	var v910, v910__h uint64
	_, _ = v910, v910__h
	var v953 int32
	_ = v953
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1010 int32
	_ = v1010
	var v1014 int64
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1045 int32
	_ = v1045
	var v1050 int32
	_ = v1050
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1080 int32
	_ = v1080
	var v1084 int32
	_ = v1084
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1100 int64
	_ = v1100
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1140 int32
	_ = v1140
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1161 int32
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1172 int32
	_ = v1172
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1201 int32
	_ = v1201
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1218 int32
	_ = v1218
	var v1243 int32
	_ = v1243
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1269, v1269__h uint64
	_, _ = v1269, v1269__h
	var v1270 int32
	_ = v1270
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1287 int32
	_ = v1287
	var v1289 int32
	_ = v1289
	var v1290 int64
	_ = v1290
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1308 int32
	_ = v1308
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1313 int64
	_ = v1313
	var v1341 int32
	_ = v1341
	var v1344 int32
	_ = v1344
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1380 int32
	_ = v1380
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1395 int32
	_ = v1395
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1404 int32
	_ = v1404
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1432 int32
	_ = v1432
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1438 int32
	_ = v1438
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1450 int32
	_ = v1450
	var v1456 int32
	_ = v1456
	var v1480 int32
	_ = v1480
	var v1486 int32
	_ = v1486
	var v1490 int32
	_ = v1490
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1515 int32
	_ = v1515
	v2 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(752)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = int32(16769572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = v2
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = v26 + int32(32)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10680, 4)))
	if v36 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v39-int32(3)) {
		v1490 = v2
		goto L5
	} else {
		goto L6
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v36
	goto L4
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10680, 4))) = v34
	goto L1
L5:
	;
	v1511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 10680, 4)))
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 10680, 4))) = v1513
	goto L295
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 232, 4)))
	if v45 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v1480+int32(296), l0+int32(8))
	mBase = m.M
	v1486 = m.ExcPending
	if v1486 != 0 {
		goto L18
	} else {
		goto L294
	}
L8:
	;
	v1442 = int32(1)
	v1443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 1))))
	if v1443 == v1442 {
		goto L285
	} else {
		goto L286
	}
L9:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v457 = F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej(m, v452, v454, int32(13), int32(131104))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L18
	} else {
		goto L149
	}
L10:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v452 = v451
	goto L9
L11:
	;
	v447 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, v187, v188, int32(21), int32(0))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L18
	} else {
		goto L147
	}
L12:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 656, 8))) = int64(0)
	v219, v219__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(664), v219, v219__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 204, 4))) = int32(18519724)
	base.Simd_p_v128_store(m, v26, int32(208), v219, v219__h)
	v227 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 2))) = uint16(v227)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 584, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 580, 4))) = v26 + int32(576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 576, 4))) = int32(18584248)
	goto L73
L13:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16248, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 688, 4)))
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 10192, 8)))
	F__ZN12Warning_info5clearEy(m, v136, v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L18
	} else {
		goto L47
	}
L14:
	;
	if v59 != int32(5) {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v55 = F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m, v44, v48+int32(3528), v51, v52, v53, v52)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v61 = v44
	v62 = v39
	goto L17
L17:
	;
	if v62 == int32(5) {
		v452 = v61
		goto L9
	} else {
		goto L21
	}
L18:
	;
	return int32(0)
L19:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v55 != 0 {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v61 = v60
	v62 = v59
	goto L17
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 28, 4)))
	F__Z16tdc_remove_tableP3THDPKcS2_(m, v61, v66, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	switch v70 - int32(3) {
	case 0:
		goto L13
	case 1:
		goto L12
	case 2:
		goto L10
	default:
		goto L7
	}
L23:
	;
	v1490 = int32(1)
	goto L5
L24:
	;
	goto L25
L25:
	;
	v76 = int32(1)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v81 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, v77, v78, v76, int32(0))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	if v81 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 828, 1))) = uint8(v83)
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v81)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L18
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16248, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	if v89 != int32(1205) {
		v1490 = v76
		goto L5
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 556, 4)))
	if v92 == int32(5) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v95 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 544, 8))) = v95
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v95
	v99 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 17, 2))) = uint16(v99)
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 564, 1))))
	if v101 == v99 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	goto L34
L34:
	;
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10464, 1))) = uint8(v118)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10404, 4)))
	if v121 == int32(2) {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	goto L34
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 536, 8))) = int64(0)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 688, 4)))
	v109 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 80, 4))) = v109
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v109)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 560, 4)))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 564, 1))))
	if v115 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v116 = v113
	goto L41
L40:
	;
	v116 = v109
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 556, 4))) = v116
	goto L35
L42:
	;
	F__ZN3THD12reset_killedEv(m, v87)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L18
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v126 = m.G1
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+int32(368))), 0, 4)))
	goto L46
L45:
	;
	goto L44
L46:
	;
	v130 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v130
	v1490 = v118
	goto L5
L47:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16248, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 556, 4)))
	if v142 == int32(5) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v145 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 544, 8))) = v145
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 8))) = v145
	v149 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 17, 2))) = uint16(v149)
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 564, 1))))
	if v151 == v149 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 10464, 1))) = uint8(v168)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 10404, 4)))
	if v170 == int32(2) {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	goto L50
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 536, 8))) = int64(0)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 688, 4)))
	v159 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 80, 4))) = v159
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 1))) = uint8(v159)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 560, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 564, 1))))
	if v165 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v166 = v163
	goto L57
L56:
	;
	v166 = v159
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 556, 4))) = v166
	goto L51
L58:
	;
	F__ZN3THD12reset_killedEv(m, v140)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L18
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v175 = m.G1
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(368))), 0, 4)))
	goto L62
L61:
	;
	goto L60
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4))) = int32(16769056)
	v183, v183__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(44), v183, v183__h)
	v186 = int32(1)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 656, 4)))
	if v189 != v186 {
		goto L11
	} else {
		goto L63
	}
L63:
	;
	v193 = v26 + int32(40)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 10680, 4)))
	if v195 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v202 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, v198, v199, int32(21), int32(0))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L18
	} else {
		goto L68
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4))) = v195
	goto L67
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 10680, 4))) = v193
	goto L64
L68:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 10680, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 10680, 4))) = v206
	goto L69
L69:
	;
	if v202 != 0 {
		goto L7
	} else {
		goto L70
	}
L70:
	;
	v208 = int32(1)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	if v209 <= int32(0) {
		v1490 = v208
		goto L5
	} else {
		goto L71
	}
L71:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4)))
	if v212 == int32(0) {
		goto L7
	} else {
		goto L72
	}
L72:
	;
	v1490 = v208
	goto L5
L73:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 16248, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 556, 4)))
	if v237 == int32(5) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v426 = int32(m.ExcTag)
	v427 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 1))))
	if v430 == int32(1) {
		goto L139
	} else {
		goto L140
	}
L76:
	;
	v240 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 544, 8))) = v240
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 8))) = v240
	v244 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 17, 2))) = uint16(v244)
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 564, 1))))
	if v246 == v244 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 10464, 1))) = uint8(v263)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 10404, 4)))
	if v265 == int32(2) {
		goto L86
	} else {
		goto L87
	}
L79:
	;
	goto L78
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 536, 8))) = int64(0)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 688, 4)))
	v254 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 80, 4))) = v254
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 16, 1))) = uint8(v254)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 560, 4)))
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 564, 1))))
	if v260 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v261 = v258
	goto L85
L84:
	;
	v261 = v254
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 556, 4))) = v261
	goto L79
L86:
	;
	F__ZN3THD12reset_killedEv(m, v216)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L75
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v270 = m.G1
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+int32(368))), 0, 4)))
	goto L90
L89:
	;
	goto L88
L90:
	;
	v274 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v274
	v276 = int32(1)
	v279 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, v216, v215, v276, v274)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L75
	} else {
		goto L91
	}
L91:
	;
	if v279 == int32(0) {
		v1441 = v276
		goto L8
	} else {
		goto L92
	}
L92:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395780, 0, 4)))
	v293 = int32(0)
	v295 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, v216, v279, v215+int32(44), int32(33), int32(8), v288|int32(32), v26+int32(40), v293, v293)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L75
	} else {
		goto L96
	}
L93:
	;
	F__Z27tdc_remove_referenced_shareP3THDP11TABLE_SHARE(m, v279)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L75
	} else {
		goto L138
	}
L94:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 16248, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 556, 4)))
	if v375 == int32(5) {
		goto L122
	} else {
		goto L123
	}
L95:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 16248, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 556, 4)))
	if v313 == int32(5) {
		goto L103
	} else {
		goto L104
	}
L96:
	;
	if v295 != 0 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
	if v297 == int32(0) {
		goto L95
	} else {
		goto L98
	}
L98:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 504, 4)))
	v302 = m.T0[v301].(func(*base.Module, int32) int32)(m, v297)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L75
	} else {
		goto L99
	}
L99:
	;
	if v302 == int32(0) {
		goto L94
	} else {
		goto L100
	}
L100:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
	v307 = F__ZN7handler19ha_check_and_repairEP3THD(m, v306, v216)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L75
	} else {
		goto L101
	}
L101:
	;
	if v307 == int32(0) {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	goto L95
L103:
	;
	v316 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 544, 8))) = v316
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 8, 8))) = v316
	v320 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 17, 2))) = uint16(v320)
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 564, 1))))
	if v322 == v320 {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	goto L105
L105:
	;
	v339 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 10464, 1))) = uint8(v339)
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 10404, 4)))
	if v341 == int32(2) {
		goto L113
	} else {
		goto L114
	}
L106:
	;
	goto L105
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 536, 8))) = int64(0)
	goto L109
L108:
	;
	goto L109
L109:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 688, 4)))
	v330 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 80, 4))) = v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 16, 1))) = uint8(v330)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 560, 4)))
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 564, 1))))
	if v336 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v337 = v334
	goto L112
L111:
	;
	v337 = v330
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 556, 4))) = v337
	goto L106
L113:
	;
	F__ZN3THD12reset_killedEv(m, v216)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L75
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v346 = m.G1
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(368))), 0, 4)))
	goto L117
L116:
	;
	goto L115
L117:
	;
	v350 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v350
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v352
	F_my_error(m, int32(1034), v350, v26+int32(16))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L75
	} else {
		goto L118
	}
L118:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 344, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v361
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v360
	F__Z15sql_print_errorPKcz(m, int32(8506099), v26)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L75
	} else {
		goto L119
	}
L119:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
	if v367 == int32(0) {
		v420 = v276
		goto L93
	} else {
		goto L120
	}
L120:
	;
	F__Z8closefrmP5TABLE(m, v26+int32(40))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L75
	} else {
		goto L121
	}
L121:
	;
	v420 = v276
	goto L93
L122:
	;
	v378 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 544, 8))) = v378
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 8))) = v378
	v382 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 17, 2))) = uint16(v382)
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 564, 1))))
	if v384 == v382 {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	goto L124
L124:
	;
	v401 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 10464, 1))) = uint8(v401)
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 10404, 4)))
	if v403 == int32(2) {
		goto L132
	} else {
		goto L133
	}
L125:
	;
	goto L124
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 536, 8))) = int64(0)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 688, 4)))
	v392 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 80, 4))) = v392
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 1))) = uint8(v392)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 560, 4)))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 564, 1))))
	if v398 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v399 = v396
	goto L131
L130:
	;
	v399 = v392
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 556, 4))) = v399
	goto L125
L132:
	;
	F__ZN3THD12reset_killedEv(m, v216)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L75
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v408 = m.G1
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(368))), 0, 4)))
	goto L136
L135:
	;
	goto L134
L136:
	;
	v412 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4))) = v412
	F__Z8closefrmP5TABLE(m, v26+int32(40))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L75
	} else {
		goto L137
	}
L137:
	;
	v420 = v412
	goto L93
L138:
	;
	v1441 = v420
	goto L8
L139:
	;
	v433 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 1))) = uint8(v433)
	goto L142
L140:
	;
	goto L141
L141:
	;
	{
		m.ExcTag = uint32(v426)
		m.ExcVals[0] = uint64(v427)
		m.ExcPending = 1
	}
	goto L18
L142:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
	F_my_free(m, v435)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	goto L141
L144:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L18
	} else {
		goto L146
	}
L145:
	;
	goto L143
L146:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L147:
	;
	if v447 == int32(0) {
		v1490 = v186
		goto L5
	} else {
		goto L148
	}
L148:
	;
	goto L7
L149:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v457 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 16248, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 556, 4)))
	if v463 == int32(5) {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	goto L152
L152:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v504 = m.G0
	v506 = v504 - int32(4000)
	m.G0 = v506
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3836, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3832, 4))) = int32(8777238)
	v512, v512__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v506, int32(3840), v512, v512__h)
	v515 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3856, 1))) = uint8(v515)
	v517 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3860, 8))) = v517
	base.Simd_p_v128_store(m, v506, int32(3868), v512, v512__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3884, 1))) = uint8(v515)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3920, 8))) = v517
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3888, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3892, 8))) = v517
	base.Simd_p_v128_store(m, v506, int32(3900), v512, v512__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3916, 1))) = uint8(v515)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3440, 4))) = v515
	base.Simd_p_v128_store(m, v506, int32(3416), v512, v512__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3452, 4))) = v515
	v543 = v506 + int32(3432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3436, 4))) = v543
	v545 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3432, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3464, 4))) = v515
	v550 = v506 + int32(3444)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3448, 4))) = v550
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3444, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3476, 4))) = v515
	v557 = v506 + int32(3456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3460, 4))) = v557
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3456, 4))) = v545
	v562 = v506 + int32(3468)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3472, 4))) = v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3468, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3504, 4))) = v515
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3488, 8))) = v517
	v571 = v506 + int32(3480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3484, 4))) = v571
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3480, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3516, 4))) = v515
	v578 = v506 + int32(3496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3500, 4))) = v578
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3496, 4))) = v545
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3548, 8))) = v517
	v585 = v506 + int32(3508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3512, 4))) = v585
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3508, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3536, 4))) = v515
	base.Simd_p_v128_store(m, v506, int32(3520), v512, v512__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3564, 4))) = v515
	v597 = v506 + int32(3540)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3544, 4))) = v597
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3540, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3576, 4))) = v515
	v604 = v506 + int32(3556)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3560, 4))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3556, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3588, 4))) = v515
	v611 = v506 + int32(3568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3572, 4))) = v611
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3568, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3600, 4))) = v515
	v618 = v506 + int32(3580)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3584, 4))) = v618
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3580, 4))) = v545
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3604, 8))) = int64(5)
	v625 = v506 + int32(3592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3596, 4))) = v625
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3592, 4))) = v545
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 10620, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 204, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 48, 4)))
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 204, 4))) = v515
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3412, 1))) = uint8(v515)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3400, 4))) = v515
	v640 = v506 + int32(3384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3388, 4))) = v640
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3380, 8))) = v517
	v645 = v506 + int32(3300)
	base.MemoryCopy(m, v645, v631+int32(4), int32(80))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 80, 4))) = v651
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 84, 4))) = v653
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 92, 4)))
	if v651 != 0 {
		goto L169
	} else {
		goto L170
	}
L153:
	;
	v466 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 544, 8))) = v466
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 8))) = v466
	v470 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 17, 2))) = uint16(v470)
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 564, 1))))
	if v472 == v470 {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	goto L155
L155:
	;
	v489 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 10464, 1))) = uint8(v489)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 10404, 4)))
	if v491 == int32(2) {
		goto L163
	} else {
		goto L164
	}
L156:
	;
	goto L155
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 536, 8))) = int64(0)
	goto L159
L158:
	;
	goto L159
L159:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 688, 4)))
	v480 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 80, 4))) = v480
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 16, 1))) = uint8(v480)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 560, 4)))
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 564, 1))))
	if v486 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v487 = v484
	goto L162
L161:
	;
	v487 = v480
	goto L162
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 556, 4))) = v487
	goto L156
L163:
	;
	F__ZN3THD12reset_killedEv(m, v459)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L18
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v496 = m.G1
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496+int32(368))), 0, 4)))
	goto L167
L166:
	;
	goto L165
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4))) = int32(0)
	goto L7
L168:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 48, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 4058, 4))) = v685 | int32(1024)
	v689 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3440, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3452, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3436, 4))) = v543
	v694 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3432, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3464, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3448, 4))) = v550
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3444, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3476, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3460, 4))) = v557
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3456, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3488, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3472, 4))) = v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3468, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3504, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3484, 4))) = v571
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3480, 4))) = v694
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3516, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3500, 4))) = v578
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3496, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3508, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3512, 4))) = v585
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3564, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3556, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3560, 4))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3576, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3568, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3572, 4))) = v611
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3588, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3580, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3584, 4))) = v618
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3600, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3596, 4))) = v625
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3592, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3492, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3552, 4))) = v689
	v749, v749__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v506, int32(3520), v749, v749__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3548, 4))) = v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3540, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3544, 4))) = v597
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3604, 8))) = int64(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3528, 4))) = int32(32770)
	base.MemoryFill(m, v506+int32(3616), v689, int32(216))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3836, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3832, 4))) = int32(8777238)
	base.Simd_p_v128_store(m, v506, int32(3840), v749, v749__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3856, 1))) = uint8(v689)
	v775 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3860, 8))) = v775
	base.Simd_p_v128_store(m, v506, int32(3868), v749, v749__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3884, 1))) = uint8(v689)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3892, 8))) = v775
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3888, 4))) = int32(-1)
	base.Simd_p_v128_store(m, v506, int32(3900), v749, v749__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3916, 1))) = uint8(v689)
	base.Simd_p_v128_store(m, v506, int32(3920), v749, v749__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3933, 8))) = v775
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3944, 4))) = v689
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3948, 1))) = uint8(v689)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3976, 4))) = v689
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3968, 8))) = v775
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3957, 8))) = v775
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3952, 8))) = v775
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3936, 4))) = v506 + int32(3416)
	v811 = int32(1)
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 0, 4)))
	v820 = F__ZN15Alter_table_ctxC2EP3THDP10TABLE_LISTjPK25st_mysql_const_lex_stringS6_(m, v506+int32(60), v459, v502, v811, v815+int32(344), v815+int32(352))
	mBase = m.M
	v821 = m.ExcPending
	if v821 != 0 {
		goto L18
	} else {
		goto L172
	}
L169:
	;
	v658 = v655
	goto L171
L170:
	;
	v658 = v640
	goto L171
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 88, 4))) = v658
	base.Simd_p_fx575(m, v631, v645)
	v664 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 109, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 105, 8))) = v664
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 12, 4))) = v631 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 4, 8))) = int64(162)
	v673 = int32(0)
	base.MemoryFill(m, v631+int32(16), v673, int32(76))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 108, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 100, 4))) = v673
	v681 = v631 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 96, 4))) = v681
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 92, 4))) = v681
	goto L168
L172:
	;
	v823 = v502 + int32(756)
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 20, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 28, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v823, int32(2), v825, v826, int32(7), int32(1), int32(8703504), int32(934))
	mBase = m.M
	v832 = m.ExcPending
	if v832 != 0 {
		goto L18
	} else {
		goto L173
	}
L173:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 2128, 4)))
	v837 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v459+int32(296), v823, base.F64_convert_i32_u(v835))
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L18
	} else {
		goto L176
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 204, 4))) = v630
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 10620, 4))) = v629
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 48, 4)))
	F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list(m, v1344, v506+int32(3300))
	mBase = m.M
	v1348 = m.ExcPending
	if v1348 != 0 {
		goto L18
	} else {
		goto L260
	}
L175:
	;
	v1243 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3991, 1))) = uint8(v1243)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 59, 1))) = uint8(v1243)
	v1255 = F__Z21prep_alter_part_tableP3THDP5TABLEP10Alter_infoP14HA_CREATE_INFOPbS7_(m, v459, v716, v506+int32(3416), v506+int32(3616), v506+int32(3991), v506+int32(59))
	mBase = m.M
	v1256 = m.ExcPending
	if v1256 != 0 {
		goto L18
	} else {
		goto L245
	}
L176:
	;
	if v837 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 664, 4))) = v841
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 0, 4)))
	v844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 727, 1))))
	if v844 != 0 {
		v852 = v811
		goto L180
	} else {
		goto L181
	}
L178:
	;
	goto L179
L179:
	;
	v1341 = int32(1)
	goto L174
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3744, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3756, 4))) = v852
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 252, 4)))
	v857 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 780, 2))))
	v858 = int32(2)
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856+v857<<(uint(v858)%32))), 0, 4)))
	v862 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3868, 8))) = v862
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3840, 8))) = v862
	v865 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 782, 2))))
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856+v865<<(uint(v858)%32))), 0, 4)))
	v870 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3848, 8))) = v870
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 3876, 8))) = v870
	goto L185
L181:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 432, 4)))
	if v845 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v852 = int32(0)
	goto L180
L183:
	;
	goto L184
L184:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845+int32(36))), 0, 4)))
	v852 = v851
	goto L180
L185:
	;
	v873 = m.G1
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(372))), 0, 4)))
	goto L188
L186:
	;
	if v878 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L187:
	;
	m.ExcPending = 0
	m.G0 = v506
	F__ZSt9terminatev(m)
	mBase = m.M
	v885 = m.ExcPending
	if v885 != 0 {
		goto L18
	} else {
		goto L190
	}
L188:
	;
	v878 = F_thd_alloc(m, v876, int32(392))
	mBase = m.M
	v879 = m.ExcPending
	if v879 != 0 {
		goto L187
	} else {
		goto L189
	}
L189:
	;
	goto L186
L190:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L191:
	;
	v889 = int32(0)
	F_my_error(m, int32(1041), v889, v889)
	mBase = m.M
	v892 = m.ExcPending
	if v892 != 0 {
		goto L18
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	v894 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 368, 4))) = v894
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 364, 2))) = uint16(v894)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 272, 4))) = v894
	v900 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 264, 8))) = v900
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 220, 8))) = v900
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 216, 1))) = uint8(v894)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 72, 4))) = v894
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 64, 8))) = v900
	v910, v910__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v878, int32(88), v910, v910__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 104, 4))) = v894
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 136, 8))) = v900
	base.Simd_p_v128_store(m, v878, int32(144), v910, v910__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 160, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 256, 4))) = v894
	base.Simd_p_v128_store(m, v878, int32(240), v910, v910__h)
	base.Simd_p_v128_store(m, v878, int32(344), v910, v910__h)
	base.Simd_p_v128_store(m, v878, int32(328), v910, v910__h)
	base.Simd_p_v128_store(m, v878, int32(312), v910, v910__h)
	base.Simd_p_v128_store(m, v878, v894, v910, v910__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 372, 4))) = int32(65537)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 24, 4))) = v894
	base.Simd_p_v128_store(m, v878, int32(280), v910, v910__h)
	base.Simd_p_v128_store(m, v878, int32(296), v910, v910__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 376, 8))) = v900
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 384, 1))) = uint8(v894)
	v953 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 16, 4))) = v953
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 20, 4))) = v878 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 36, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 28, 4))) = v953
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 32, 4))) = v878 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 48, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 40, 4))) = v953
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 44, 4))) = v878 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 60, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 328, 4))) = v503
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 56, 4))) = v878 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 52, 4))) = v953
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 660, 4)))
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 332, 4))) = v981
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 660, 4)))
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 320, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 384, 1))) = uint8(v894)
	v987 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 378, 1))) = uint8(v987)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 316, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 320, 4))) = v984
	goto L195
L194:
	;
	v1341 = int32(1)
	goto L174
L195:
	;
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 20, 4)))
	v994 = F_alloc_root(m, v992, int32(88))
	mBase = m.M
	v995 = m.ExcPending
	if v995 != 0 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	if v994 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L197:
	;
	m.ExcPending = 0
	m.G0 = v506
	F__ZSt9terminatev(m)
	mBase = m.M
	v1001 = m.ExcPending
	if v1001 != 0 {
		goto L18
	} else {
		goto L199
	}
L198:
	;
	goto L196
L199:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L200:
	;
	v1004 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 224, 4))) = v1004
	F_my_error(m, int32(1041), v1004, v1004)
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L18
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	v1014 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 76, 8))) = v1014
	v1016 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 72, 1))) = uint8(v1016)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 64, 8))) = v1014
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 56, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 224, 4))) = v994
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 10620, 4))) = v878
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 4, 4)))
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 660, 4)))
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 328, 4)))
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 316, 4)))
	if v1027 != int32(4) {
		v1172 = v1026
		goto L204
	} else {
		goto L205
	}
L203:
	;
	v1341 = int32(1)
	goto L174
L204:
	;
	v1189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878+int32(376))), 0, 1))))
	if v1189 != 0 {
		goto L175
	} else {
		goto L231
	}
L205:
	;
	v1031 = v1026 - int32(1)
	if v503 == int32(0) {
		v1172 = v1031
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 272, 4)))
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 660, 4)))
	v1037 = v1035 + int32(16)
	v1045 = v1031
	v1050 = int32(0)
	goto L207
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 48, 4))) = v1045
	v1069 = F_snprintf(m, v506+int32(3991), int32(9), int32(8428851), v506+int32(48))
	mBase = m.M
	v1070 = m.ExcPending
	if v1070 != 0 {
		goto L18
	} else {
		goto L209
	}
L208:
	;
	v1172 = v1157 - v503
	goto L204
L209:
	;
	if base.Ui32(int32(8)) < base.Ui32(v1069) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v1172 = int32(0)
	goto L204
L211:
	;
	goto L212
L212:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 0, 4)))
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 4, 4)))
	if v1075 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v1080 = v1074
	v1084 = v1045
	v1090 = v1075
	v1091 = v1069
	goto L216
L214:
	;
	v1140 = v1045
	goto L215
L215:
	;
	v1156 = int32(1)
	v1157 = v1140 + v1156
	if base.Ui32(v1045) < base.Ui32(v1140) {
		goto L224
	} else {
		goto L225
	}
L216:
	;
	v1100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 56, 8)))
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 4, 4)))
	v1111 = m.T0[v1110].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v1100), base.I32_wrap_i64(int64(base.Ui64(v1100)>>(uint(int64(32))%64))), v506+int32(3991), v1091, int32(0))
	mBase = m.M
	v1112 = m.ExcPending
	if v1112 != 0 {
		goto L18
	} else {
		goto L219
	}
L217:
	;
	v1140 = v1128
	goto L215
L218:
	;
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 4)))
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1130)), 4, 4)))
	if v1131 != 0 {
		v1080 = v1130
		v1084 = v1128
		v1090 = v1131
		v1091 = v1129
		goto L216
	} else {
		goto L223
	}
L219:
	;
	if v1111 != 0 {
		v1127 = v1080
		v1128 = v1084
		v1129 = v1091
		goto L218
	} else {
		goto L220
	}
L220:
	;
	v1114 = v1084 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 32, 4))) = v1114
	v1122 = F_snprintf(m, v506+int32(3991), int32(9), int32(8428851), v506+int32(32))
	mBase = m.M
	v1123 = m.ExcPending
	if v1123 != 0 {
		goto L18
	} else {
		goto L221
	}
L221:
	;
	if base.Ui32(v1122) <= base.Ui32(int32(8)) {
		v1127 = v1037
		v1128 = v1114
		v1129 = v1122
		goto L218
	} else {
		goto L222
	}
L222:
	;
	v1172 = int32(0)
	goto L204
L223:
	;
	goto L217
L224:
	;
	v1161 = v1156
	goto L226
L225:
	;
	v1161 = v1050 + v1156
	goto L226
L226:
	;
	if v1050 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1163 = v1161
	goto L229
L228:
	;
	v1163 = int32(1)
	goto L229
L229:
	;
	if base.Ui32(v1163) < base.Ui32(v503) {
		v1045 = v1157
		v1050 = v1163
		goto L207
	} else {
		goto L230
	}
L230:
	;
	goto L208
L231:
	;
	v1190 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 376, 1))) = uint8(v1190)
	v1192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 372, 1))))
	if v1192 == v1190 {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 20, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 20, 4))) = v1210
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 16, 4))) = v1209
	F_my_error(m, int32(4189), int32(2048), v506+int32(16))
	mBase = m.M
	v1218 = m.ExcPending
	if v1218 != 0 {
		goto L18
	} else {
		goto L242
	}
L233:
	;
	v1196 = F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj(m, v878, v459, v1024, int32(0), v1172)
	mBase = m.M
	v1197 = m.ExcPending
	if v1197 != 0 {
		goto L18
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 320, 4)))
	if v1198 == int32(0) {
		goto L175
	} else {
		goto L238
	}
L236:
	;
	if v1196 != 0 {
		goto L232
	} else {
		goto L237
	}
L237:
	;
	goto L235
L238:
	;
	v1201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 374, 1))))
	if v1201 != int32(1) {
		goto L175
	} else {
		goto L239
	}
L239:
	;
	v1205 = F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO(m, v878, v459, v1024, int32(0))
	mBase = m.M
	v1206 = m.ExcPending
	if v1206 != 0 {
		goto L18
	} else {
		goto L240
	}
L240:
	;
	if v1205 == int32(0) {
		goto L175
	} else {
		goto L241
	}
L241:
	;
	goto L232
L242:
	;
	goto L179
L243:
	;
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 16248, 4)))
	v1290 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 544, 8))) = v1290
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 8, 8))) = v1290
	v1294 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 17, 2))) = uint16(v1294)
	v1296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 564, 1))))
	if v1296 == v1294 {
		goto L254
	} else {
		goto L255
	}
L244:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 20, 4)))
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4))) = v1281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4))) = v1280
	F_my_error(m, int32(4189), int32(2048), v506)
	mBase = m.M
	v1287 = m.ExcPending
	if v1287 != 0 {
		goto L18
	} else {
		goto L252
	}
L245:
	;
	if v1255 != 0 {
		goto L244
	} else {
		goto L246
	}
L246:
	;
	v1257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 59, 1))))
	if v1257&int32(1) == int32(0) {
		goto L244
	} else {
		goto L247
	}
L247:
	;
	v1266 = F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx(m, v459, v716, v506+int32(3616), v506+int32(3416), v820)
	mBase = m.M
	v1267 = m.ExcPending
	if v1267 != 0 {
		goto L18
	} else {
		goto L248
	}
L248:
	;
	if v1266 != 0 {
		goto L244
	} else {
		goto L249
	}
L249:
	;
	v1270 = int32(3416)
	base.Simd_p_fx954(m, v820, v506)
	v1276 = F__Z26fast_alter_partition_tableP3THDP5TABLEP10Alter_infoP15Alter_table_ctxP14HA_CREATE_INFOP10TABLE_LIST(m, v459, v716, v506+v1270, v820, v506+int32(3616), v502)
	mBase = m.M
	v1277 = m.ExcPending
	if v1277 != 0 {
		goto L18
	} else {
		goto L250
	}
L250:
	;
	if v1276 == int32(0) {
		goto L243
	} else {
		goto L251
	}
L251:
	;
	goto L244
L252:
	;
	v1341 = int32(1)
	goto L174
L253:
	;
	v1313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 1904, 8))) = v1313 | int64(68727865344)
	v1341 = int32(0)
	goto L174
L254:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 536, 8))) = int64(0)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 688, 4)))
	v1304 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 80, 4))) = v1304
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 16, 1))) = uint8(v1304)
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 560, 4)))
	v1310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 564, 1))))
	if v1310 != 0 {
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v1311 = v1308
	goto L259
L258:
	;
	v1311 = v1304
	goto L259
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 556, 4))) = v1311
	goto L253
L260:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 48, 4)))
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1349)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1349)), 4058, 4))) = v1350&int32(-1025) | v632&int32(1024)
	m.G0 = v506 + int32(4000)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 9936, 4)))
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 24, 4)))
	if v1364 != 0 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v1365 = F__Z17trans_commit_stmtP3THD(m, v1362)
	mBase = m.M
	v1366 = m.ExcPending
	if v1366 != 0 {
		goto L18
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	if v1341 != 0 {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	goto L263
L265:
	;
	v1490 = int32(1)
	goto L5
L266:
	;
	goto L267
L267:
	;
	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 232, 4)))
	switch v1369 {
	case 0:
		goto L269
	default:
		goto L7
	case 2:
		goto L268
	}
L268:
	;
	v1380 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4))) = v1380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = v1380
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 8))) = int64(9255686058880)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4))) = v1368
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 380, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = v1387
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 384, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = v1389
	if v1387|v1389 == v1380 {
		goto L274
	} else {
		goto L275
	}
L269:
	;
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 224, 4)))
	v1371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1370)), 16, 1))))
	if v1371&int32(2) != 0 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1377 = v1368
	goto L272
L271:
	;
	F_my_free(m, v1370)
	mBase = m.M
	v1375 = m.ExcPending
	if v1375 != 0 {
		goto L18
	} else {
		goto L273
	}
L272:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 224, 4))) = int32(0)
	goto L7
L273:
	;
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1377 = v1376
	goto L272
L274:
	;
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 388, 4)))
	v1398 = base.B2i32(v1395 != int32(0))
	goto L276
L275:
	;
	v1398 = int32(1)
	goto L276
L276:
	;
	v1399 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4))) = v1399
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 70, 2))) = uint16(v1399)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 1))) = uint8(v1398)
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1407 = F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m, v1368, v1404, v26+int32(40))
	mBase = m.M
	v1408 = m.ExcPending
	if v1408 != 0 {
		goto L18
	} else {
		goto L277
	}
L277:
	;
	if v1407 != 0 {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v1490 = int32(1)
	goto L5
L279:
	;
	goto L280
L280:
	;
	v1410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 148, 4)))
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 7528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 552, 4))) = v1413
	v1415 = int32(1)
	v1416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 10452, 1))) = uint8(v1415)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4))) = v1411
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1425 = F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m, v1420, v26+int32(28), v1415, int32(18539))
	mBase = m.M
	v1426 = m.ExcPending
	if v1426 != 0 {
		goto L18
	} else {
		goto L281
	}
L281:
	;
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1428 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 10452, 1))) = uint8(v1428)
	if v1425 == v1428 {
		v1490 = v1415
		goto L5
	} else {
		goto L282
	}
L282:
	;
	v1432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 224, 4)))
	v1434 = F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m, v1433, v1425, v1432)
	mBase = m.M
	v1435 = m.ExcPending
	if v1435 != 0 {
		goto L18
	} else {
		goto L283
	}
L283:
	;
	if v1434 == int32(0) {
		v1490 = v1415
		goto L5
	} else {
		goto L284
	}
L284:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1438)), 224, 4))) = v1434
	goto L7
L285:
	;
	v1446 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 1))) = uint8(v1446)
	goto L288
L286:
	;
	goto L287
L287:
	;
	if v1441 != 0 {
		v1490 = v1442
		goto L5
	} else {
		goto L293
	}
L288:
	;
	v1448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 208, 4)))
	F_my_free(m, v1448)
	mBase = m.M
	v1450 = m.ExcPending
	if v1450 != 0 {
		goto L290
	} else {
		goto L291
	}
L289:
	;
	goto L287
L290:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v1456 = m.ExcPending
	if v1456 != 0 {
		goto L18
	} else {
		goto L292
	}
L291:
	;
	goto L289
L292:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L293:
	;
	goto L7
L294:
	;
	v1490 = int32(0)
	goto L5
L295:
	;
	v1515 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 2))) = uint16(v1515)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1515
	m.G0 = v26 + int32(752)
	return v1490
}
func F__ZN18cmp_item_timestampD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16240688)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN19Cached_item_decimal3cmpEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v13 = F__ZN4VDecC2EP4Item(m, v6+int32(-60), v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		if v17 == base.B2i32(v18 == int32(0)) {
			if v18 == int32(0) {
				v82 = v2
			} else {
				v25 = l0 + int32(12)
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 1))))
				if v28 == v29 {
					v32 = F_do_sub(m, v18, v25, int32(0))
					mBase = m.M
					v39 = v32
				} else {
					if base.I32_extend8_s(v29) < base.I32_extend8_s(v28) {
						v38 = int32(-1)
					} else {
						v38 = int32(1)
					}
					v39 = v38
				}
				if v39 == int32(0) {
					v82 = v2
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					v43 = v42
					v45 = base.B2i32(v43 == int32(0))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v45)
					if v43 == int32(0) {
						v82 = v2
					} else {
						v49 = int32(1)
						v51 = l0 + int32(12)
						if v51 == v43 {
							v82 = v49
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4))) = v53
							v55 = int32(0)
							v56, v56__h = base.Simd_p_fx119(m, v43, v55, v51)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v61
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v63
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v65
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v67
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v69
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v71
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v73
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 52, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l0 + int32(32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v75
							v82 = v49
						}
					}
				}
			}
		} else {
			v43 = v18
			v45 = base.B2i32(v43 == int32(0))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v45)
			if v43 == int32(0) {
				v82 = v2
			} else {
				v49 = int32(1)
				v51 = l0 + int32(12)
				if v51 == v43 {
					v82 = v49
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4))) = v53
					v55 = int32(0)
					v56, v56__h = base.Simd_p_fx119(m, v43, v55, v51)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v61
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v63
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v65
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v67
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v69
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v71
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v73
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l0 + int32(32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v75
					v82 = v49
				}
			}
		}
		m.G0 = v8 - int32(-64)
		return v82
	}
}
func F__ZN19FetchIndexRootPagesclEP11buf_block_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v64 int64
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v193 int32
	_ = v193
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v18 = F__Z18trx_is_interruptedPK5trx_t(m, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != 0 {
			v193 = int32(12)
			m.G0 = v14 + int32(16)
			return v193
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
			if v22 != 0 {
				v24 = v22
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
				v24 = v23
			}
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(66))), 0, 8)))
			v28 = int64(56)
			v30 = int64(65280)
			v32 = int64(40)
			v35 = int64(16711680)
			v37 = int64(24)
			v39 = int64(4278190080)
			v41 = int64(8)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v27<<(uint(v28)%64) | v27&v30<<(uint(v32)%64) | (v27&v35<<(uint(v37)%64) | v27&v39<<(uint(v41)%64)) | (int64(base.Ui64(v27)>>(uint(v41)%64))&v39 | int64(base.Ui64(v27)>>(uint(v37)%64))&v35 | (int64(base.Ui64(v27)>>(uint(v32)%64))&v30 | int64(base.Ui64(v27)>>(uint(v28)%64))))
			v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = uint32(v64)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 36, 4)))
			v71 = F__Z20dict_tf_to_fsp_flagsj(m, v68&int32(16383))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				v74 = v71 & int32(134217727)
				if v66 == v74 {
					v160 = int32(0)
					v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
					v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 42, 1))))
					if (base.B2i32(v160 <= v162<<(uint(int32(24))%32))^v68)&int32(1) != 0 {
						v193 = v160
						m.G0 = v14 + int32(16)
						return v193
					} else {
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 1464, 4)))
						F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v171, int32(2), int32(1808), int32(8593256), int32(0))
						mBase = m.M
						v177 = m.ExcPending
						if v177 != 0 {
							return int32(0)
						} else {
							v193 = int32(37)
							m.G0 = v14 + int32(16)
							return v193
						}
					}
				} else {
					v76 = int32(0)
					if v66 == v76 {
						v141 = v76
						if v74 == v141 {
							v160 = int32(0)
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
							v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 42, 1))))
							if (base.B2i32(v160 <= v162<<(uint(int32(24))%32))^v68)&int32(1) != 0 {
								v193 = v160
								m.G0 = v14 + int32(16)
								return v193
							} else {
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 1464, 4)))
								F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v171, int32(2), int32(1808), int32(8593256), int32(0))
								mBase = m.M
								v177 = m.ExcPending
								if v177 != 0 {
									return int32(0)
								} else {
									v193 = int32(37)
									m.G0 = v14 + int32(16)
									return v193
								}
							}
						} else {
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
							F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
							mBase = m.M
							v155 = m.ExcPending
							if v155 != 0 {
								return int32(0)
							} else {
								v193 = int32(37)
								m.G0 = v14 + int32(16)
								return v193
							}
						}
					} else {
						if v66&int32(16) != 0 {
							v141 = v66
							if v74 == v141 {
								v160 = int32(0)
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
								v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 42, 1))))
								if (base.B2i32(v160 <= v162<<(uint(int32(24))%32))^v68)&int32(1) != 0 {
									v193 = v160
									m.G0 = v14 + int32(16)
									return v193
								} else {
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 1464, 4)))
									F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v171, int32(2), int32(1808), int32(8593256), int32(0))
									mBase = m.M
									v177 = m.ExcPending
									if v177 != 0 {
										return int32(0)
									} else {
										v193 = int32(37)
										m.G0 = v14 + int32(16)
										return v193
									}
								}
							} else {
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
								F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
								mBase = m.M
								v155 = m.ExcPending
								if v155 != 0 {
									return int32(0)
								} else {
									v193 = int32(37)
									m.G0 = v14 + int32(16)
									return v193
								}
							}
						} else {
							if base.Ui32(int32(262143)) < base.Ui32(v66) {
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
								F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
								mBase = m.M
								v155 = m.ExcPending
								if v155 != 0 {
									return int32(0)
								} else {
									v193 = int32(37)
									m.G0 = v14 + int32(16)
									return v193
								}
							} else {
								v84 = v66 & int32(33)
								if v84 == int32(32) {
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
									F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
									mBase = m.M
									v155 = m.ExcPending
									if v155 != 0 {
										return int32(0)
									} else {
										v193 = int32(37)
										m.G0 = v14 + int32(16)
										return v193
									}
								} else {
									v87 = int32(6144)
									if v66&v87 == v87 {
										v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
										F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
										mBase = m.M
										v155 = m.ExcPending
										if v155 != 0 {
											return int32(0)
										} else {
											v193 = int32(37)
											m.G0 = v14 + int32(16)
											return v193
										}
									} else {
										v92 = int32(base.Ui32(v66) >> (uint(int32(6)) % 32))
										v96 = int32(base.Ui32(v66)>>(uint(int32(7))%32)) & int32(15)
										if (v92^base.B2i32(v96 != int32(0)))&int32(1) != 0 {
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
											F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
											mBase = m.M
											v155 = m.ExcPending
											if v155 != 0 {
												return int32(0)
											} else {
												v193 = int32(37)
												m.G0 = v14 + int32(16)
												return v193
											}
										} else {
											if base.Ui32(int32(9)) < base.Ui32(v96) {
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
												F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return int32(0)
												} else {
													v193 = int32(37)
													m.G0 = v14 + int32(16)
													return v193
												}
											} else {
												v107 = int32(base.Ui32(v66)>>(uint(int32(13))%32)) & int32(15)
												if int32(1)<<(uint(v107)%32)&int32(38) != 0 {
													v115 = base.B2i32(base.Ui32(v107) <= base.Ui32(int32(5)))
												} else {
													v115 = int32(0)
												}
												if v115 != 0 {
													v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
													F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
													mBase = m.M
													v155 = m.ExcPending
													if v155 != 0 {
														return int32(0)
													} else {
														v193 = int32(37)
														m.G0 = v14 + int32(16)
														return v193
													}
												} else {
													if v66&int32(65536) != 0 {
														v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
														v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
														F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return int32(0)
														} else {
															v193 = int32(37)
															m.G0 = v14 + int32(16)
															return v193
														}
													} else {
														v121 = int32(base.Ui32(v66)>>(uint(int32(1))%32)) & int32(7)
														if v121 != 0 {
															if v84 != int32(33) {
																v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
																F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
																mBase = m.M
																v155 = m.ExcPending
																if v155 != 0 {
																	return int32(0)
																} else {
																	v193 = int32(37)
																	m.G0 = v14 + int32(16)
																	return v193
																}
															} else {
																if v107 != 0 {
																	v125 = v107
																} else {
																	v125 = int32(5)
																}
																if base.Ui32(v125) < base.Ui32(v121) {
																	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
																	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
																	mBase = m.M
																	v155 = m.ExcPending
																	if v155 != 0 {
																		return int32(0)
																	} else {
																		v193 = int32(37)
																		m.G0 = v14 + int32(16)
																		return v193
																	}
																} else {
																	v141 = v92<<(uint(int32(16))%32)&int32(65536) | (v66&int32(47) | v107<<(uint(int32(6))%32))
																	if v74 == v141 {
																		v160 = int32(0)
																		v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
																		v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 42, 1))))
																		if (base.B2i32(v160 <= v162<<(uint(int32(24))%32))^v68)&int32(1) != 0 {
																			v193 = v160
																			m.G0 = v14 + int32(16)
																			return v193
																		} else {
																			v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																			v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 1464, 4)))
																			F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v171, int32(2), int32(1808), int32(8593256), int32(0))
																			mBase = m.M
																			v177 = m.ExcPending
																			if v177 != 0 {
																				return int32(0)
																			} else {
																				v193 = int32(37)
																				m.G0 = v14 + int32(16)
																				return v193
																			}
																		}
																	} else {
																		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																		v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
																		F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
																		mBase = m.M
																		v155 = m.ExcPending
																		if v155 != 0 {
																			return int32(0)
																		} else {
																			v193 = int32(37)
																			m.G0 = v14 + int32(16)
																			return v193
																		}
																	}
																}
															}
														} else {
															v141 = v92<<(uint(int32(16))%32)&int32(65536) | (v66&int32(47) | v107<<(uint(int32(6))%32))
															if v74 == v141 {
																v160 = int32(0)
																v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
																v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 42, 1))))
																if (base.B2i32(v160 <= v162<<(uint(int32(24))%32))^v68)&int32(1) != 0 {
																	v193 = v160
																	m.G0 = v14 + int32(16)
																	return v193
																} else {
																	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 1464, 4)))
																	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v171, int32(2), int32(1808), int32(8593256), int32(0))
																	mBase = m.M
																	v177 = m.ExcPending
																	if v177 != 0 {
																		return int32(0)
																	} else {
																		v193 = int32(37)
																		m.G0 = v14 + int32(16)
																		return v193
																	}
																}
															} else {
																v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1464, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v66
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v71
																F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v148, int32(2), int32(1808), int32(8828198), v14)
																mBase = m.M
																v155 = m.ExcPending
																if v155 != 0 {
																	return int32(0)
																} else {
																	v193 = int32(37)
																	m.G0 = v14 + int32(16)
																	return v193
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
		}
	}
}
func F__ZN19Gtid_list_log_event13get_type_codeEv(m *base.Module, l0 int32) int32 {
	return int32(163)
}
func F__ZN19Row_definition_list11append_uniqEP11st_mem_rootP16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v27 int64
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v93 int32
	_ = v93
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v93
L2:
	;
	if v52 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L3:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v60
	F_my_error(m, int32(1060), int32(0), v10)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L9
	} else {
		goto L18
	}
L4:
	;
	v17 = v13
	v20 = v12
	goto L7
L5:
	;
	goto L6
L6:
	;
	goto L13
L7:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
	v24 = int64(32)
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v22), base.I32_wrap_i64(int64(base.Ui64(v22)>>(uint(v24)%64))), base.I32_wrap_i64(v27), base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(v24)%64))), int32(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	if v36 == int32(0) {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v43 != 0 {
		v17 = v43
		v20 = v42
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	v52 = F_alloc_root(m, l1, int32(8))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L9
	} else {
		goto L17
	}
L16:
	;
	goto L2
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v93 = int32(1)
	goto L1
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(0)
	v93 = int32(1)
	goto L1
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(18584248)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v52
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v81 + int32(1)
	v93 = int32(0)
	goto L1
}
func F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325, v325__h uint64
	_, _ = v325, v325__h
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v404 int32
	_ = v404
	v20 = m.G0
	v22 = v20 - int32(80)
	m.G0 = v22
	v24 = m.G1
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(372))), 0, 4)))
	goto L3
L1:
	;
	m.G0 = v22 + int32(80)
	return v404
L2:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	F__ZL17my_coll_agg_errorPP4ItemjPKci(m, l2, l3, v381, l4)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L15
	} else {
		goto L92
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4162, 1))))
	if v29&int32(11) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = l3 & int32(-2)
	if v35 == int32(2) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v404 = int32(0)
	goto L1
L7:
	;
	v52 = v27 + int32(184)
	v63 = l3
	v64 = l2
	goto L12
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+l4<<(uint(int32(2))%32))), 0, 4)))
	v47 = v38
	v48 = v42
	goto L7
L9:
	;
	goto L10
L10:
	;
	v43 = int32(0)
	if l3 == v43 {
		v404 = v43
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v47 = int32(0)
	v48 = int32(0)
	goto L7
L12:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 776, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v72, v27, v73)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L6
L14:
	;
	v360 = v63 - int32(1)
	if v360 != 0 {
		v63 = v360
		v64 = v64 + l4<<(uint(int32(2))%32)
		goto L12
	} else {
		goto L91
	}
L15:
	;
	return int32(0)
L16:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v76 == v80 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	if v76 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if v35 == int32(2) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 1))))
	if v181&int32(4) != 0 {
		goto L43
	} else {
		goto L44
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+l4<<(uint(int32(2))%32))), 0, 4))) = v48
	goto L2
L22:
	;
	goto L23
L23:
	;
	if l3 != int32(1) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	if l5 == int32(0) {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))))
	if v96 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(4))), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v108 = int32(8749509)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(16))), 0, 4)))
	if base.Ui32(v112) <= base.Ui32(int32(8)) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(16))), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	v148 = int32(8749509)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(4))), 0, 4)))
	if base.Ui32(v152) <= base.Ui32(int32(8)) {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(int32(2))%32))), 16320844, 4)))
	v118 = v117
	goto L31
L30:
	;
	v118 = v108
	goto L31
L31:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(24))), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
	if base.Ui32(v102) <= base.Ui32(int32(8)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(int32(2))%32))), 16320844, 4)))
	v126 = v125
	goto L34
L33:
	;
	v126 = v108
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(16))), 0, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v119
	F_my_error(m, int32(1267), int32(0), v22)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L15
	} else {
		goto L35
	}
L35:
	;
	v404 = int32(1)
	goto L1
L36:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(int32(2))%32))), 16320844, 4)))
	v158 = v157
	goto L38
L37:
	;
	v158 = v148
	goto L38
L38:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(24))), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 24, 4)))
	if base.Ui32(v142) <= base.Ui32(int32(8)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142<<(uint(int32(2))%32))), 16320844, 4)))
	v166 = v165
	goto L41
L40:
	;
	v166 = v148
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(48))), 0, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = v159
	F_my_error(m, int32(1267), int32(0), v22+int32(32))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L15
	} else {
		goto L42
	}
L42:
	;
	v404 = int32(1)
	goto L1
L43:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 9964, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 12, 4)))
	if v192 != int32(3) {
		goto L48
	} else {
		goto L49
	}
L44:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 44, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32, int32, int32) int32)(m, v76, v27, v64)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L15
	} else {
		goto L45
	}
L45:
	;
	if v186 == int32(0) {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	v404 = int32(1)
	goto L1
L47:
	;
	if v236 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L48:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2320, 4)))
	v197 = int32(0)
	if base.B2i32(v196 == v197)&base.B2i32(v192 <= int32(2)) == v197 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v76
	goto L14
L51:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v52, v64, v244, v245)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L15
	} else {
		goto L65
	}
L52:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 497, 1))))
	if v204&int32(64) == int32(0) {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = int32(16780264)
	v211 = int32(0)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	if v212 == int32(5) {
		v233 = v211
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L54
L56:
	;
	goto L60
L57:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4)))
	if v215 == v216 {
		v233 = v211
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v219 = v22 + int32(60)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 8, 4))) = v220
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4))) = v222
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 12, 4))) = v224
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v226
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v228
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v230
	goto L59
L59:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 9964, 4)))
	v233 = v232
	goto L56
L60:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v236 = F_alloc_root(m, v234, int32(164))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L15
	} else {
		goto L64
	}
L63:
	;
	goto L47
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	goto L50
L66:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v294
	if v233 != 0 {
		goto L78
	} else {
		goto L79
	}
L67:
	;
	if v233 != 0 {
		goto L74
	} else {
		goto L75
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v255 = int32(0)
	v257 = int32(16784352)
	v260 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v236, v27, v255, v255, v257, v257, v255)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L15
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = int32(16272972)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 160, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 152, 4))) = v260 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = v260
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 44, 4)))
	v273 = m.T0[v272].(func(*base.Module, int32, int32, int32) int32)(m, v260, v27, v22+int32(56))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L15
	} else {
		goto L72
	}
L72:
	;
	if v273 == int32(0) {
		goto L66
	} else {
		goto L73
	}
L73:
	;
	goto L67
L74:
	;
	v280 = v22 + int32(60)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4))) = v281
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4))) = v283
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 12, 4))) = v285
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v287
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v289
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v291
	goto L77
L75:
	;
	goto L76
L76:
	;
	v404 = int32(1)
	goto L1
L77:
	;
	goto L76
L78:
	;
	v297 = v22 + int32(60)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4))) = v298
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4))) = v300
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 12, 4))) = v302
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v304
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v306
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v308
	goto L81
L79:
	;
	v311 = v294
	goto L80
L80:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 152, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 9964, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 12, 4)))
	if v314 != int32(3) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4)))
	v311 = v310
	goto L80
L82:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v52, v312, v317, v318)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L15
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = v76
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 152, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v324 = int32(4)
	base.Simd_p_fx113(m, v323, v311)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 20, 4))) = v328
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 70, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 70, 2))) = uint16(v331)
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 68, 2))))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 68, 2))))
	v340 = v333 | v335&int32(1) | v324
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 68, 2))) = uint16(v340)
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 147, 1))))
	if v342 != 0 {
		goto L14
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 112, 4)))
	v346 = m.T0[v345].(func(*base.Module, int32) int32)(m, v343)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L15
	} else {
		goto L87
	}
L87:
	;
	if v346 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v352 = int32(1)
	goto L90
L89:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 152, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 147, 1))))
	v352 = v351
	goto L90
L90:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 147, 1))) = uint8(v352)
	goto L14
L91:
	;
	goto L13
L92:
	;
	v404 = int32(1)
	goto L1
}
func F__ZN19my_var_sp_row_field3setEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v11 = F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m, l0, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v19 = F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item(m, v11, l1, v15, v16, v7+int32(12))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v19 != int32(0))
		}
	}
}
func F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v37 int32
	_ = v37
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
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
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v182 int64
	_ = v182
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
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
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v252 int64
	_ = v252
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v7 == int32(1) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		if v11 != int32(8) {
			if base.Ui32(v11) <= base.Ui32(int32(255)) {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11<<(uint(int32(2))%32))), 16990664, 4)))
				v21 = v20
			} else {
				v21 = int32(18767864)
			}
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
			if v22 == int32(1) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 140, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v21)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int64(0)
				} else {
					v31 = v27
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 440, 4)))
					v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, v31, int32(0))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int64(0)
					} else {
						v45 = int64(-1)<<(uint(base.I64_extend_i32_u(v36<<(uint(int32(3))%32)))%64) ^ int64(-1)
						v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						if base.Ui64(v46) < base.Ui64(v45) {
							v48 = v46
						} else {
							v48 = v45
						}
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
						if v50&int32(1) != 0 {
							v53 = v48
						} else {
							v53 = int64(0)
						}
						if int64(0) <= v46 {
							v56 = v48
						} else {
							v56 = v53
						}
						return v56
					}
				}
			} else {
				v31 = v21
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 440, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, v31, int32(0))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int64(0)
				} else {
					v45 = int64(-1)<<(uint(base.I64_extend_i32_u(v36<<(uint(int32(3))%32)))%64) ^ int64(-1)
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					if base.Ui64(v46) < base.Ui64(v45) {
						v48 = v46
					} else {
						v48 = v45
					}
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
					if v50&int32(1) != 0 {
						v53 = v48
					} else {
						v53 = int64(0)
					}
					if int64(0) <= v46 {
						v56 = v48
					} else {
						v56 = v53
					}
					return v56
				}
			}
		} else {
			v45 = int64(-1)
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			if base.Ui64(v46) < base.Ui64(v45) {
				v48 = v46
			} else {
				v48 = v45
			}
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
			if v50&int32(1) != 0 {
				v53 = v48
			} else {
				v53 = int64(0)
			}
			if int64(0) <= v46 {
				v56 = v48
			} else {
				v56 = v53
			}
			return v56
		}
	} else {
		v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
		v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		if base.Ui32(v60) <= base.Ui32(int32(255)) {
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(int32(2))%32))), 16990664, 4)))
			v68 = v67
		} else {
			v68 = int32(18767864)
		}
		v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
		if v58 != int32(1) {
			if v69&int32(1) != 0 {
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 140, 4)))
				v100 = m.T0[v99].(func(*base.Module, int32) int32)(m, v68)
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					return int64(0)
				} else {
					v102 = v100
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 440, 4)))
					v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v102, int32(0))
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						return int64(0)
					} else {
						v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
						v109 = int64(-1)
						if v109<<(uint(base.I64_extend_i32_u(v106<<(uint(int32(3))%32)-int32(1)))%64)^v109 < v59 {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v121 = v108 & int32(1)
							if v121 == int32(0) {
								if v121 != 0 {
									v182 = int64(0)
									return v182 ^ int64(-1)
								} else {
									if base.Ui32(v119) <= base.Ui32(int32(255)) {
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
										v160 = v159
									} else {
										v160 = int32(18767864)
									}
									v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v161 == int32(1) {
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 140, 4)))
										v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int64(0)
										} else {
											v168 = v166
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
											v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
											mBase = m.M
											v174 = m.ExcPending
											if v174 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
												return v182 ^ int64(-1)
											}
										}
									} else {
										v168 = v160
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
										v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
										mBase = m.M
										v174 = m.ExcPending
										if v174 != 0 {
											return int64(0)
										} else {
											v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
											return v182 ^ int64(-1)
										}
									}
								}
							} else {
								if v119 == int32(8) {
									if v121 != 0 {
										v182 = int64(0)
										return v182 ^ int64(-1)
									} else {
										if base.Ui32(v119) <= base.Ui32(int32(255)) {
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
											v160 = v159
										} else {
											v160 = int32(18767864)
										}
										v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
										if v161 == int32(1) {
											v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 140, 4)))
											v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int64(0)
											} else {
												v168 = v166
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
												v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
												mBase = m.M
												v174 = m.ExcPending
												if v174 != 0 {
													return int64(0)
												} else {
													v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
													return v182 ^ int64(-1)
												}
											}
										} else {
											v168 = v160
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
											v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
											mBase = m.M
											v174 = m.ExcPending
											if v174 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
												return v182 ^ int64(-1)
											}
										}
									}
								} else {
									if base.Ui32(v119) <= base.Ui32(int32(255)) {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
										v133 = v132
									} else {
										v133 = int32(18767864)
									}
									v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v134 == int32(1) {
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 140, 4)))
										v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v133)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											return int64(0)
										} else {
											v141 = v139
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 440, 4)))
											v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v141, int32(0))
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v146<<(uint(int32(3))%32))) % 64)
												return v182 ^ int64(-1)
											}
										}
									} else {
										v141 = v133
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 440, 4)))
										v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v141, int32(0))
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return int64(0)
										} else {
											v182 = int64(-1) << (uint(base.I64_extend_i32_u(v146<<(uint(int32(3))%32))) % 64)
											return v182 ^ int64(-1)
										}
									}
								}
							}
						} else {
							if v108&int32(1) != 0 {
								v218 = int64(0)
								if v218 <= v59 {
									v252 = v59
									return v252
								} else {
									v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v221 != 0 {
										v252 = int64(0)
										return v252
									} else {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
										if base.Ui32(v222) <= base.Ui32(int32(255)) {
											v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
											v230 = v229
										} else {
											v230 = int32(18767864)
										}
										v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
										if v231 == int32(1) {
											v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
											v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
											v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
											mBase = m.M
											v237 = m.ExcPending
											if v237 != 0 {
												return int64(0)
											} else {
												v238 = v236
												v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
												v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
												v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
												mBase = m.M
												v244 = m.ExcPending
												if v244 != 0 {
													return int64(0)
												} else {
													v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
													return v252
												}
											}
										} else {
											v238 = v230
											v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
											v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
											mBase = m.M
											v244 = m.ExcPending
											if v244 != 0 {
												return int64(0)
											} else {
												v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
												return v252
											}
										}
									}
								}
							} else {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								if base.Ui32(v188) <= base.Ui32(int32(255)) {
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188<<(uint(int32(2))%32))), 16990664, 4)))
									v196 = v195
								} else {
									v196 = int32(18767864)
								}
								v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
								if v197 == int32(1) {
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 140, 4)))
									v202 = m.T0[v201].(func(*base.Module, int32) int32)(m, v196)
									mBase = m.M
									v203 = m.ExcPending
									if v203 != 0 {
										return int64(0)
									} else {
										v204 = v202
										v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 440, 4)))
										v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v204, int32(0))
										mBase = m.M
										v210 = m.ExcPending
										if v210 != 0 {
											return int64(0)
										} else {
											v218 = int64(-1) << (uint(base.I64_extend_i32_u(v209<<(uint(int32(3))%32)-int32(1))) % 64)
											if v218 <= v59 {
												v252 = v59
												return v252
											} else {
												v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
												if v221 != 0 {
													v252 = int64(0)
													return v252
												} else {
													v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
													if base.Ui32(v222) <= base.Ui32(int32(255)) {
														v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
														v230 = v229
													} else {
														v230 = int32(18767864)
													}
													v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
													if v231 == int32(1) {
														v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
														v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
														v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
														mBase = m.M
														v237 = m.ExcPending
														if v237 != 0 {
															return int64(0)
														} else {
															v238 = v236
															v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
															v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
															mBase = m.M
															v244 = m.ExcPending
															if v244 != 0 {
																return int64(0)
															} else {
																v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
																return v252
															}
														}
													} else {
														v238 = v230
														v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
														v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
														mBase = m.M
														v244 = m.ExcPending
														if v244 != 0 {
															return int64(0)
														} else {
															v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
															return v252
														}
													}
												}
											}
										}
									}
								} else {
									v204 = v196
									v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 440, 4)))
									v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v204, int32(0))
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return int64(0)
									} else {
										v218 = int64(-1) << (uint(base.I64_extend_i32_u(v209<<(uint(int32(3))%32)-int32(1))) % 64)
										if v218 <= v59 {
											v252 = v59
											return v252
										} else {
											v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
											if v221 != 0 {
												v252 = int64(0)
												return v252
											} else {
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												if base.Ui32(v222) <= base.Ui32(int32(255)) {
													v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
													v230 = v229
												} else {
													v230 = int32(18767864)
												}
												v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
												if v231 == int32(1) {
													v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
													v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
													v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
													mBase = m.M
													v237 = m.ExcPending
													if v237 != 0 {
														return int64(0)
													} else {
														v238 = v236
														v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
														v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
														mBase = m.M
														v244 = m.ExcPending
														if v244 != 0 {
															return int64(0)
														} else {
															v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
															return v252
														}
													}
												} else {
													v238 = v230
													v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
													v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
													mBase = m.M
													v244 = m.ExcPending
													if v244 != 0 {
														return int64(0)
													} else {
														v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
														return v252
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
				v102 = v68
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 440, 4)))
				v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v102, int32(0))
				mBase = m.M
				v107 = m.ExcPending
				if v107 != 0 {
					return int64(0)
				} else {
					v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
					v109 = int64(-1)
					if v109<<(uint(base.I64_extend_i32_u(v106<<(uint(int32(3))%32)-int32(1)))%64)^v109 < v59 {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v121 = v108 & int32(1)
						if v121 == int32(0) {
							if v121 != 0 {
								v182 = int64(0)
								return v182 ^ int64(-1)
							} else {
								if base.Ui32(v119) <= base.Ui32(int32(255)) {
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
									v160 = v159
								} else {
									v160 = int32(18767864)
								}
								v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
								if v161 == int32(1) {
									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 140, 4)))
									v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
									mBase = m.M
									v167 = m.ExcPending
									if v167 != 0 {
										return int64(0)
									} else {
										v168 = v166
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
										v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
										mBase = m.M
										v174 = m.ExcPending
										if v174 != 0 {
											return int64(0)
										} else {
											v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
											return v182 ^ int64(-1)
										}
									}
								} else {
									v168 = v160
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
									v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
									mBase = m.M
									v174 = m.ExcPending
									if v174 != 0 {
										return int64(0)
									} else {
										v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
										return v182 ^ int64(-1)
									}
								}
							}
						} else {
							if v119 == int32(8) {
								if v121 != 0 {
									v182 = int64(0)
									return v182 ^ int64(-1)
								} else {
									if base.Ui32(v119) <= base.Ui32(int32(255)) {
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
										v160 = v159
									} else {
										v160 = int32(18767864)
									}
									v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v161 == int32(1) {
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 140, 4)))
										v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int64(0)
										} else {
											v168 = v166
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
											v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
											mBase = m.M
											v174 = m.ExcPending
											if v174 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
												return v182 ^ int64(-1)
											}
										}
									} else {
										v168 = v160
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
										v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
										mBase = m.M
										v174 = m.ExcPending
										if v174 != 0 {
											return int64(0)
										} else {
											v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
											return v182 ^ int64(-1)
										}
									}
								}
							} else {
								if base.Ui32(v119) <= base.Ui32(int32(255)) {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
									v133 = v132
								} else {
									v133 = int32(18767864)
								}
								v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
								if v134 == int32(1) {
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 140, 4)))
									v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v133)
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
										return int64(0)
									} else {
										v141 = v139
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 440, 4)))
										v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v141, int32(0))
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return int64(0)
										} else {
											v182 = int64(-1) << (uint(base.I64_extend_i32_u(v146<<(uint(int32(3))%32))) % 64)
											return v182 ^ int64(-1)
										}
									}
								} else {
									v141 = v133
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 440, 4)))
									v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v141, int32(0))
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return int64(0)
									} else {
										v182 = int64(-1) << (uint(base.I64_extend_i32_u(v146<<(uint(int32(3))%32))) % 64)
										return v182 ^ int64(-1)
									}
								}
							}
						}
					} else {
						if v108&int32(1) != 0 {
							v218 = int64(0)
							if v218 <= v59 {
								v252 = v59
								return v252
							} else {
								v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
								if v221 != 0 {
									v252 = int64(0)
									return v252
								} else {
									v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
									if base.Ui32(v222) <= base.Ui32(int32(255)) {
										v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
										v230 = v229
									} else {
										v230 = int32(18767864)
									}
									v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v231 == int32(1) {
										v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
										v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
										v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
										mBase = m.M
										v237 = m.ExcPending
										if v237 != 0 {
											return int64(0)
										} else {
											v238 = v236
											v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
											v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
											mBase = m.M
											v244 = m.ExcPending
											if v244 != 0 {
												return int64(0)
											} else {
												v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
												return v252
											}
										}
									} else {
										v238 = v230
										v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
										v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
										v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
										mBase = m.M
										v244 = m.ExcPending
										if v244 != 0 {
											return int64(0)
										} else {
											v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
											return v252
										}
									}
								}
							}
						} else {
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							if base.Ui32(v188) <= base.Ui32(int32(255)) {
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188<<(uint(int32(2))%32))), 16990664, 4)))
								v196 = v195
							} else {
								v196 = int32(18767864)
							}
							v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
							if v197 == int32(1) {
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 140, 4)))
								v202 = m.T0[v201].(func(*base.Module, int32) int32)(m, v196)
								mBase = m.M
								v203 = m.ExcPending
								if v203 != 0 {
									return int64(0)
								} else {
									v204 = v202
									v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 440, 4)))
									v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v204, int32(0))
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return int64(0)
									} else {
										v218 = int64(-1) << (uint(base.I64_extend_i32_u(v209<<(uint(int32(3))%32)-int32(1))) % 64)
										if v218 <= v59 {
											v252 = v59
											return v252
										} else {
											v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
											if v221 != 0 {
												v252 = int64(0)
												return v252
											} else {
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												if base.Ui32(v222) <= base.Ui32(int32(255)) {
													v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
													v230 = v229
												} else {
													v230 = int32(18767864)
												}
												v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
												if v231 == int32(1) {
													v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
													v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
													v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
													mBase = m.M
													v237 = m.ExcPending
													if v237 != 0 {
														return int64(0)
													} else {
														v238 = v236
														v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
														v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
														mBase = m.M
														v244 = m.ExcPending
														if v244 != 0 {
															return int64(0)
														} else {
															v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
															return v252
														}
													}
												} else {
													v238 = v230
													v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
													v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
													mBase = m.M
													v244 = m.ExcPending
													if v244 != 0 {
														return int64(0)
													} else {
														v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
														return v252
													}
												}
											}
										}
									}
								}
							} else {
								v204 = v196
								v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 440, 4)))
								v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v204, int32(0))
								mBase = m.M
								v210 = m.ExcPending
								if v210 != 0 {
									return int64(0)
								} else {
									v218 = int64(-1) << (uint(base.I64_extend_i32_u(v209<<(uint(int32(3))%32)-int32(1))) % 64)
									if v218 <= v59 {
										v252 = v59
										return v252
									} else {
										v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
										if v221 != 0 {
											v252 = int64(0)
											return v252
										} else {
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
											if base.Ui32(v222) <= base.Ui32(int32(255)) {
												v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
												v230 = v229
											} else {
												v230 = int32(18767864)
											}
											v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
											if v231 == int32(1) {
												v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
												v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
												v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
												mBase = m.M
												v237 = m.ExcPending
												if v237 != 0 {
													return int64(0)
												} else {
													v238 = v236
													v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
													v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
													mBase = m.M
													v244 = m.ExcPending
													if v244 != 0 {
														return int64(0)
													} else {
														v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
														return v252
													}
												}
											} else {
												v238 = v230
												v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
												v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
												v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
												mBase = m.M
												v244 = m.ExcPending
												if v244 != 0 {
													return int64(0)
												} else {
													v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
													return v252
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
			if int64(0) <= v59 {
				if v69&int32(1) != 0 {
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 140, 4)))
					v100 = m.T0[v99].(func(*base.Module, int32) int32)(m, v68)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return int64(0)
					} else {
						v102 = v100
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 440, 4)))
						v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v102, int32(0))
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return int64(0)
						} else {
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
							v109 = int64(-1)
							if v109<<(uint(base.I64_extend_i32_u(v106<<(uint(int32(3))%32)-int32(1)))%64)^v109 < v59 {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								v121 = v108 & int32(1)
								if v121 == int32(0) {
									if v121 != 0 {
										v182 = int64(0)
										return v182 ^ int64(-1)
									} else {
										if base.Ui32(v119) <= base.Ui32(int32(255)) {
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
											v160 = v159
										} else {
											v160 = int32(18767864)
										}
										v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
										if v161 == int32(1) {
											v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 140, 4)))
											v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int64(0)
											} else {
												v168 = v166
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
												v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
												mBase = m.M
												v174 = m.ExcPending
												if v174 != 0 {
													return int64(0)
												} else {
													v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
													return v182 ^ int64(-1)
												}
											}
										} else {
											v168 = v160
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
											v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
											mBase = m.M
											v174 = m.ExcPending
											if v174 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
												return v182 ^ int64(-1)
											}
										}
									}
								} else {
									if v119 == int32(8) {
										if v121 != 0 {
											v182 = int64(0)
											return v182 ^ int64(-1)
										} else {
											if base.Ui32(v119) <= base.Ui32(int32(255)) {
												v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
												v160 = v159
											} else {
												v160 = int32(18767864)
											}
											v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
											if v161 == int32(1) {
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 140, 4)))
												v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
												mBase = m.M
												v167 = m.ExcPending
												if v167 != 0 {
													return int64(0)
												} else {
													v168 = v166
													v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
													v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
													mBase = m.M
													v174 = m.ExcPending
													if v174 != 0 {
														return int64(0)
													} else {
														v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
														return v182 ^ int64(-1)
													}
												}
											} else {
												v168 = v160
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
												v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
												mBase = m.M
												v174 = m.ExcPending
												if v174 != 0 {
													return int64(0)
												} else {
													v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
													return v182 ^ int64(-1)
												}
											}
										}
									} else {
										if base.Ui32(v119) <= base.Ui32(int32(255)) {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
											v133 = v132
										} else {
											v133 = int32(18767864)
										}
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
										if v134 == int32(1) {
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 140, 4)))
											v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v133)
											mBase = m.M
											v140 = m.ExcPending
											if v140 != 0 {
												return int64(0)
											} else {
												v141 = v139
												v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 440, 4)))
												v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v141, int32(0))
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return int64(0)
												} else {
													v182 = int64(-1) << (uint(base.I64_extend_i32_u(v146<<(uint(int32(3))%32))) % 64)
													return v182 ^ int64(-1)
												}
											}
										} else {
											v141 = v133
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 440, 4)))
											v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v141, int32(0))
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v146<<(uint(int32(3))%32))) % 64)
												return v182 ^ int64(-1)
											}
										}
									}
								}
							} else {
								if v108&int32(1) != 0 {
									v218 = int64(0)
									if v218 <= v59 {
										v252 = v59
										return v252
									} else {
										v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
										if v221 != 0 {
											v252 = int64(0)
											return v252
										} else {
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
											if base.Ui32(v222) <= base.Ui32(int32(255)) {
												v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
												v230 = v229
											} else {
												v230 = int32(18767864)
											}
											v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
											if v231 == int32(1) {
												v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
												v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
												v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
												mBase = m.M
												v237 = m.ExcPending
												if v237 != 0 {
													return int64(0)
												} else {
													v238 = v236
													v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
													v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
													mBase = m.M
													v244 = m.ExcPending
													if v244 != 0 {
														return int64(0)
													} else {
														v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
														return v252
													}
												}
											} else {
												v238 = v230
												v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
												v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
												v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
												mBase = m.M
												v244 = m.ExcPending
												if v244 != 0 {
													return int64(0)
												} else {
													v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
													return v252
												}
											}
										}
									}
								} else {
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
									if base.Ui32(v188) <= base.Ui32(int32(255)) {
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188<<(uint(int32(2))%32))), 16990664, 4)))
										v196 = v195
									} else {
										v196 = int32(18767864)
									}
									v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v197 == int32(1) {
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 140, 4)))
										v202 = m.T0[v201].(func(*base.Module, int32) int32)(m, v196)
										mBase = m.M
										v203 = m.ExcPending
										if v203 != 0 {
											return int64(0)
										} else {
											v204 = v202
											v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
											v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 440, 4)))
											v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v204, int32(0))
											mBase = m.M
											v210 = m.ExcPending
											if v210 != 0 {
												return int64(0)
											} else {
												v218 = int64(-1) << (uint(base.I64_extend_i32_u(v209<<(uint(int32(3))%32)-int32(1))) % 64)
												if v218 <= v59 {
													v252 = v59
													return v252
												} else {
													v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
													if v221 != 0 {
														v252 = int64(0)
														return v252
													} else {
														v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
														if base.Ui32(v222) <= base.Ui32(int32(255)) {
															v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
															v230 = v229
														} else {
															v230 = int32(18767864)
														}
														v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
														if v231 == int32(1) {
															v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
															v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
															v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
															mBase = m.M
															v237 = m.ExcPending
															if v237 != 0 {
																return int64(0)
															} else {
																v238 = v236
																v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
																v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
																v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
																mBase = m.M
																v244 = m.ExcPending
																if v244 != 0 {
																	return int64(0)
																} else {
																	v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
																	return v252
																}
															}
														} else {
															v238 = v230
															v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
															v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
															mBase = m.M
															v244 = m.ExcPending
															if v244 != 0 {
																return int64(0)
															} else {
																v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
																return v252
															}
														}
													}
												}
											}
										}
									} else {
										v204 = v196
										v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 440, 4)))
										v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v204, int32(0))
										mBase = m.M
										v210 = m.ExcPending
										if v210 != 0 {
											return int64(0)
										} else {
											v218 = int64(-1) << (uint(base.I64_extend_i32_u(v209<<(uint(int32(3))%32)-int32(1))) % 64)
											if v218 <= v59 {
												v252 = v59
												return v252
											} else {
												v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
												if v221 != 0 {
													v252 = int64(0)
													return v252
												} else {
													v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
													if base.Ui32(v222) <= base.Ui32(int32(255)) {
														v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
														v230 = v229
													} else {
														v230 = int32(18767864)
													}
													v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
													if v231 == int32(1) {
														v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
														v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
														v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
														mBase = m.M
														v237 = m.ExcPending
														if v237 != 0 {
															return int64(0)
														} else {
															v238 = v236
															v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
															v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
															mBase = m.M
															v244 = m.ExcPending
															if v244 != 0 {
																return int64(0)
															} else {
																v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
																return v252
															}
														}
													} else {
														v238 = v230
														v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
														v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
														mBase = m.M
														v244 = m.ExcPending
														if v244 != 0 {
															return int64(0)
														} else {
															v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
															return v252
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
					v102 = v68
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 440, 4)))
					v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v102, int32(0))
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						return int64(0)
					} else {
						v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
						v109 = int64(-1)
						if v109<<(uint(base.I64_extend_i32_u(v106<<(uint(int32(3))%32)-int32(1)))%64)^v109 < v59 {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v121 = v108 & int32(1)
							if v121 == int32(0) {
								if v121 != 0 {
									v182 = int64(0)
									return v182 ^ int64(-1)
								} else {
									if base.Ui32(v119) <= base.Ui32(int32(255)) {
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
										v160 = v159
									} else {
										v160 = int32(18767864)
									}
									v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v161 == int32(1) {
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 140, 4)))
										v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int64(0)
										} else {
											v168 = v166
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
											v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
											mBase = m.M
											v174 = m.ExcPending
											if v174 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
												return v182 ^ int64(-1)
											}
										}
									} else {
										v168 = v160
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
										v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
										mBase = m.M
										v174 = m.ExcPending
										if v174 != 0 {
											return int64(0)
										} else {
											v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
											return v182 ^ int64(-1)
										}
									}
								}
							} else {
								if v119 == int32(8) {
									if v121 != 0 {
										v182 = int64(0)
										return v182 ^ int64(-1)
									} else {
										if base.Ui32(v119) <= base.Ui32(int32(255)) {
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
											v160 = v159
										} else {
											v160 = int32(18767864)
										}
										v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
										if v161 == int32(1) {
											v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 140, 4)))
											v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int64(0)
											} else {
												v168 = v166
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
												v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
												mBase = m.M
												v174 = m.ExcPending
												if v174 != 0 {
													return int64(0)
												} else {
													v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
													return v182 ^ int64(-1)
												}
											}
										} else {
											v168 = v160
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 440, 4)))
											v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v168, int32(0))
											mBase = m.M
											v174 = m.ExcPending
											if v174 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v173<<(uint(int32(3))%32)-int32(1))) % 64)
												return v182 ^ int64(-1)
											}
										}
									}
								} else {
									if base.Ui32(v119) <= base.Ui32(int32(255)) {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 16990664, 4)))
										v133 = v132
									} else {
										v133 = int32(18767864)
									}
									v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v134 == int32(1) {
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 140, 4)))
										v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v133)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											return int64(0)
										} else {
											v141 = v139
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 440, 4)))
											v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v141, int32(0))
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return int64(0)
											} else {
												v182 = int64(-1) << (uint(base.I64_extend_i32_u(v146<<(uint(int32(3))%32))) % 64)
												return v182 ^ int64(-1)
											}
										}
									} else {
										v141 = v133
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 440, 4)))
										v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v141, int32(0))
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return int64(0)
										} else {
											v182 = int64(-1) << (uint(base.I64_extend_i32_u(v146<<(uint(int32(3))%32))) % 64)
											return v182 ^ int64(-1)
										}
									}
								}
							}
						} else {
							if v108&int32(1) != 0 {
								v218 = int64(0)
								if v218 <= v59 {
									v252 = v59
									return v252
								} else {
									v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
									if v221 != 0 {
										v252 = int64(0)
										return v252
									} else {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
										if base.Ui32(v222) <= base.Ui32(int32(255)) {
											v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
											v230 = v229
										} else {
											v230 = int32(18767864)
										}
										v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
										if v231 == int32(1) {
											v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
											v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
											v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
											mBase = m.M
											v237 = m.ExcPending
											if v237 != 0 {
												return int64(0)
											} else {
												v238 = v236
												v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
												v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
												v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
												mBase = m.M
												v244 = m.ExcPending
												if v244 != 0 {
													return int64(0)
												} else {
													v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
													return v252
												}
											}
										} else {
											v238 = v230
											v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
											v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
											mBase = m.M
											v244 = m.ExcPending
											if v244 != 0 {
												return int64(0)
											} else {
												v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
												return v252
											}
										}
									}
								}
							} else {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								if base.Ui32(v188) <= base.Ui32(int32(255)) {
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188<<(uint(int32(2))%32))), 16990664, 4)))
									v196 = v195
								} else {
									v196 = int32(18767864)
								}
								v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
								if v197 == int32(1) {
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 140, 4)))
									v202 = m.T0[v201].(func(*base.Module, int32) int32)(m, v196)
									mBase = m.M
									v203 = m.ExcPending
									if v203 != 0 {
										return int64(0)
									} else {
										v204 = v202
										v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 440, 4)))
										v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v204, int32(0))
										mBase = m.M
										v210 = m.ExcPending
										if v210 != 0 {
											return int64(0)
										} else {
											v218 = int64(-1) << (uint(base.I64_extend_i32_u(v209<<(uint(int32(3))%32)-int32(1))) % 64)
											if v218 <= v59 {
												v252 = v59
												return v252
											} else {
												v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
												if v221 != 0 {
													v252 = int64(0)
													return v252
												} else {
													v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
													if base.Ui32(v222) <= base.Ui32(int32(255)) {
														v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
														v230 = v229
													} else {
														v230 = int32(18767864)
													}
													v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
													if v231 == int32(1) {
														v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
														v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
														v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
														mBase = m.M
														v237 = m.ExcPending
														if v237 != 0 {
															return int64(0)
														} else {
															v238 = v236
															v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
															v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
															mBase = m.M
															v244 = m.ExcPending
															if v244 != 0 {
																return int64(0)
															} else {
																v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
																return v252
															}
														}
													} else {
														v238 = v230
														v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
														v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
														mBase = m.M
														v244 = m.ExcPending
														if v244 != 0 {
															return int64(0)
														} else {
															v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
															return v252
														}
													}
												}
											}
										}
									}
								} else {
									v204 = v196
									v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 440, 4)))
									v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v204, int32(0))
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return int64(0)
									} else {
										v218 = int64(-1) << (uint(base.I64_extend_i32_u(v209<<(uint(int32(3))%32)-int32(1))) % 64)
										if v218 <= v59 {
											v252 = v59
											return v252
										} else {
											v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
											if v221 != 0 {
												v252 = int64(0)
												return v252
											} else {
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												if base.Ui32(v222) <= base.Ui32(int32(255)) {
													v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(int32(2))%32))), 16990664, 4)))
													v230 = v229
												} else {
													v230 = int32(18767864)
												}
												v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
												if v231 == int32(1) {
													v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
													v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 140, 4)))
													v236 = m.T0[v235].(func(*base.Module, int32) int32)(m, v230)
													mBase = m.M
													v237 = m.ExcPending
													if v237 != 0 {
														return int64(0)
													} else {
														v238 = v236
														v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
														v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
														mBase = m.M
														v244 = m.ExcPending
														if v244 != 0 {
															return int64(0)
														} else {
															v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
															return v252
														}
													}
												} else {
													v238 = v230
													v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 440, 4)))
													v243 = m.T0[v242].(func(*base.Module, int32, int32) int32)(m, v238, int32(0))
													mBase = m.M
													v244 = m.ExcPending
													if v244 != 0 {
														return int64(0)
													} else {
														v252 = int64(-1) << (uint(base.I64_extend_i32_u(v243<<(uint(int32(3))%32)-int32(1))) % 64)
														return v252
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
				if v69&int32(1) != 0 {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 140, 4)))
					v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, v68)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int64(0)
					} else {
						v80 = v78
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 440, 4)))
						v85 = m.T0[v84].(func(*base.Module, int32, int32) int32)(m, v80, int32(0))
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return int64(0)
						} else {
							return int64(-1)<<(uint(base.I64_extend_i32_u(v85<<(uint(int32(3))%32)-int32(1)))%64) ^ int64(-1)
						}
					}
				} else {
					v80 = v68
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 440, 4)))
					v85 = m.T0[v84].(func(*base.Module, int32, int32) int32)(m, v80, int32(0))
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int64(0)
					} else {
						return int64(-1)<<(uint(base.I64_extend_i32_u(v85<<(uint(int32(3))%32)-int32(1)))%64) ^ int64(-1)
					}
				}
			}
		}
	}
}

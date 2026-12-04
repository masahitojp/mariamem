package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v4 = F_alloc_root(m, v3, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_thd_decrement_pending_ops(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	v6 = l0 + int32(16404)
	v7 = F___pthread_mutex_lock(m, v6)
	mBase = m.M
	v8 = int32(1)
	v10 = base.AtomicRmwSub32(m, l0, int32(16484), v8)
	v12 = base.B2i32(v10 != v8)
	if v12 == int32(0) {
		v16 = l0 + int32(16432)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		if v18 == int32(0) {
			v22 = F___private_cond_signal(m, v16, int32(1))
			mBase = m.M
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			if v23 != 0 {
				v25 = l0 + int32(16440)
				for {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					v32 = base.AtomicRmwCmpxchg32(m, v25, int32(0), v28, v28+int32(1))
					if v28 != v32 {
						continue
					} else {
						break
					}
					break
				}
				F___wasilibc_futex_wake_wasix(m, v25, int32(1))
				mBase = m.M
			} else {
			}
		}
	} else {
	}
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16388, 4)))
	v43 = F___pthread_mutex_unlock(m, v6)
	mBase = m.M
	if v10 != v8 {
		return
	} else {
		if v42 != int32(1) {
			return
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
			m.T0[v47].(func(*base.Module, int32))(m, l0)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_thd_get_error_context_description(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v522 int32
	_ = v522
	var v523 int64
	_ = v523
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(304)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 288, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 280, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 276, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 292, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4))) = l2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 296, 2))) = uint16(v5)
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10308, 4)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v25
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = uint32(v24)
	goto L3
L1:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 280, 4)))
	if l1 != v549 {
		goto L165
	} else {
		goto L166
	}
L2:
	;
	v546 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544+v502)), 0, 1))) = uint8(v546)
	goto L1
L3:
	;
	v34 = F_my_snprintf(m, v13+int32(16), int32(256), int32(8426429), v13)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v510 != 0 {
		goto L1
	} else {
		goto L164
	}
L5:
	;
	v522 = int32(m.ExcTag)
	v523 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 296, 1))))
	if v526 == int32(1) {
		goto L155
	} else {
		goto L156
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4))) = int32(0)
	v42 = F__ZN6String6appendEPKcm(m, v13+int32(276), v13+int32(16), v34)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5440, 4)))
	if v44 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v45 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 303, 1))) = uint8(v45)
	v52 = F__ZN6String6appendEPKcm(m, v13+int32(276), v13+int32(303), int32(1))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5448, 4)))
	if v61 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5440, 4)))
	v57 = F_strlen(m, v56)
	mBase = m.M
	v58 = F__ZN6String6appendEPKcm(m, v13+int32(276), v56, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v62 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 303, 1))) = uint8(v62)
	v69 = F__ZN6String6appendEPKcm(m, v13+int32(276), v13+int32(303), int32(1))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5444, 4)))
	if v78 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5448, 4)))
	v74 = F_strlen(m, v73)
	mBase = m.M
	v75 = F__ZN6String6appendEPKcm(m, v13+int32(276), v73, v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v79 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 303, 1))) = uint8(v79)
	v86 = F__ZN6String6appendEPKcm(m, v13+int32(276), v13+int32(303), int32(1))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L5
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v96 = l0 + int32(5216)
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v103&int32(15) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5444, 4)))
	v91 = F_strlen(m, v90)
	mBase = m.M
	v92 = F__ZN6String6appendEPKcm(m, v13+int32(276), v90, v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	if v244 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L24:
	;
	v109 = int32(10)
	v111 = base.AtomicRmwCmpxchg32(m, v96, int32(4), int32(0), v109)
	v244 = v111 & v109
	goto L23
L25:
	;
	goto L26
L26:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	v117 = v115 & int32(1073741823)
	v118 = m.G1
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(4))), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 20, 4)))
	if v117 != v122 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v244 = v237
	goto L23
L28:
	;
	v237 = v231
	goto L27
L29:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = v207
	v210 = v121 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4))) = v210
	v213 = l0 + int32(5232)
	if v207 != v210 {
		goto L66
	} else {
		goto L67
	}
L30:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	if v194 == int32(0) {
		v204 = v191
		goto L29
	} else {
		goto L62
	}
L31:
	;
	v147 = int32(56)
	if v117 == int32(1073741822) {
		v231 = v147
		goto L28
	} else {
		goto L38
	}
L32:
	;
	if v114&int32(8) == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if v114&int32(3) != int32(1) {
		goto L31
	} else {
		goto L36
	}
L34:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	if int32(0) <= v128 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = int32(0)
	v191 = v115 & int32(1073741824)
	goto L30
L36:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v140) {
		v231 = int32(6)
		goto L28
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v140 + int32(1)
	v237 = int32(0)
	goto L27
L38:
	;
	if v117 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v114&int32(128) != 0 {
		goto L45
	} else {
		goto L46
	}
L40:
	;
	if v115 == int32(0) {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v237 = int32(10)
	goto L27
L43:
	;
	if v114&int32(4) != 0 {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 76, 4)))
	if v159 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v172 = v122
	goto L47
L47:
	;
	v177 = base.AtomicRmwCmpxchg32(m, v96, int32(4), v115, v172|v115&int32(1073741824))
	if v115 != v177 {
		goto L54
	} else {
		goto L55
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 76, 4))) = int32(-12)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 4))) = l0 + int32(5232)
	if v164 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v170 = v122 | int32(-2147483648)
	goto L53
L52:
	;
	v170 = v122
	goto L53
L53:
	;
	v172 = v170
	goto L47
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 4))) = int32(0)
	v181 = int32(12)
	if v114&v181 == v181 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	if v114&int32(8) == int32(0) {
		v204 = v115
		goto L29
	} else {
		goto L61
	}
L57:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	if v185 != 0 {
		v231 = v147
		goto L28
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v237 = int32(10)
	goto L27
L60:
	;
	goto L59
L61:
	;
	v191 = v115
	goto L30
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 4))) = int32(0)
	if v114&int32(4) != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v203 = int32(56)
	goto L65
L64:
	;
	v203 = int32(10)
	goto L65
L65:
	;
	v237 = v203
	goto L27
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-int32(4))), 0, 4))) = v213
	goto L68
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 72, 4))) = v213
	v219 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 4))) = v219
	if v204 == v219 {
		v231 = v219
		goto L28
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = int32(0)
	v231 = int32(62)
	goto L28
L70:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7404, 4)))
	if v248 == int32(0) {
		v452 = int32(8953159)
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 280, 4)))
	if v503 != 0 {
		goto L150
	} else {
		goto L151
	}
L73:
	;
	v457 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 303, 1))) = uint8(v457)
	v464 = F__ZN6String6appendEPKcm(m, v13+int32(276), v13+int32(303), int32(1))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L5
	} else {
		goto L137
	}
L74:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
	if v251 != 0 {
		v452 = v251
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v253 = l0 + int32(5244)
	v260 = v5
	goto L77
L76:
	;
	v452 = int32(8953159)
	goto L73
L77:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))))
	if v270&int32(15) == int32(0) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	if v429 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L79:
	;
	if v411 != 0 {
		goto L126
	} else {
		goto L127
	}
L80:
	;
	v276 = int32(10)
	v278 = base.AtomicRmwCmpxchg32(m, v253, int32(4), int32(0), v276)
	v411 = v278 & v276
	goto L79
L81:
	;
	goto L82
L82:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4)))
	v284 = v282 & int32(1073741823)
	v285 = m.G1
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(4))), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 20, 4)))
	if v284 != v289 {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	v411 = v404
	goto L79
L84:
	;
	v404 = v398
	goto L83
L85:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 16, 4))) = v374
	v377 = v288 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 12, 4))) = v377
	v380 = l0 + int32(5260)
	if v374 != v377 {
		goto L122
	} else {
		goto L123
	}
L86:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4)))
	if v361 == int32(0) {
		v371 = v358
		goto L85
	} else {
		goto L118
	}
L87:
	;
	v314 = int32(56)
	if v284 == int32(1073741822) {
		v398 = v314
		goto L84
	} else {
		goto L94
	}
L88:
	;
	if v281&int32(8) == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	if v281&int32(3) != int32(1) {
		goto L87
	} else {
		goto L92
	}
L90:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 20, 4)))
	if int32(0) <= v295 {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 20, 4))) = int32(0)
	v358 = v282 & int32(1073741824)
	goto L86
L92:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v307) {
		v398 = int32(6)
		goto L84
	} else {
		goto L93
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 20, 4))) = v307 + int32(1)
	v404 = int32(0)
	goto L83
L94:
	;
	if v284 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v281&int32(128) != 0 {
		goto L101
	} else {
		goto L102
	}
L96:
	;
	if v282 == int32(0) {
		goto L95
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v404 = int32(10)
	goto L83
L99:
	;
	if v281&int32(4) != 0 {
		goto L95
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 76, 4)))
	if v326 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	v339 = v289
	goto L103
L103:
	;
	v344 = base.AtomicRmwCmpxchg32(m, v253, int32(4), v282, v339|v282&int32(1073741824))
	if v282 != v344 {
		goto L110
	} else {
		goto L111
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 76, 4))) = int32(-12)
	goto L106
L105:
	;
	goto L106
L106:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 80, 4))) = l0 + int32(5260)
	if v331 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v337 = v289 | int32(-2147483648)
	goto L109
L108:
	;
	v337 = v289
	goto L109
L109:
	;
	v339 = v337
	goto L103
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 80, 4))) = int32(0)
	v348 = int32(12)
	if v281&v348 == v348 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L112
L112:
	;
	if v281&int32(8) == int32(0) {
		v371 = v282
		goto L85
	} else {
		goto L117
	}
L113:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4)))
	if v352 != 0 {
		v398 = v314
		goto L84
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v404 = int32(10)
	goto L83
L116:
	;
	goto L115
L117:
	;
	v358 = v282
	goto L86
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 80, 4))) = int32(0)
	if v281&int32(4) != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v370 = int32(56)
	goto L121
L120:
	;
	v370 = int32(10)
	goto L121
L121:
	;
	v404 = v370
	goto L83
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374-int32(4))), 0, 4))) = v380
	goto L124
L123:
	;
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 72, 4))) = v380
	v386 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 80, 4))) = v386
	if v371 == v386 {
		v398 = v386
		goto L84
	} else {
		goto L125
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 20, 4))) = int32(0)
	v398 = int32(62)
	goto L84
L126:
	;
	v418 = int32(-200)
	goto L129
L127:
	;
	goto L128
L128:
	;
	goto L78
L129:
	;
	v424 = v418 + int32(10)
	if v424 != 0 {
		v418 = v424
		goto L129
	} else {
		goto L131
	}
L130:
	;
	v426 = v260 + int32(1)
	if v426 != int32(100) {
		v260 = v426
		goto L77
	} else {
		goto L132
	}
L131:
	;
	goto L130
L132:
	;
	goto L76
L133:
	;
	v432 = F___pthread_mutex_unlock(m, v253)
	mBase = m.M
	goto L76
L134:
	;
	goto L135
L135:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 96, 4)))
	v434 = F___pthread_mutex_unlock(m, v253)
	mBase = m.M
	if v433 != 0 {
		v452 = int32(8663315)
		goto L73
	} else {
		goto L136
	}
L136:
	;
	goto L76
L137:
	;
	v468 = F_strlen(m, v452)
	mBase = m.M
	v469 = F__ZN6String6appendEPKcm(m, v13+int32(276), v452, v468)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L5
	} else {
		goto L138
	}
L138:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v471 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v473 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 303, 1))) = uint8(v473)
	v480 = F__ZN6String6appendEPKcm(m, v13+int32(276), v13+int32(303), int32(1))
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L5
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v491 = F___pthread_mutex_unlock(m, v96)
	mBase = m.M
	goto L72
L142:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v472) < base.Ui32(l3) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v486 = v472
	goto L145
L144:
	;
	v486 = l3
	goto L145
L145:
	;
	if l3 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v487 = v486
	goto L148
L147:
	;
	v487 = v472
	goto L148
L148:
	;
	v488 = F__ZN6String6appendEPKcm(m, v13+int32(276), v484, v487)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L5
	} else {
		goto L149
	}
L149:
	;
	goto L141
L150:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 288, 4)))
	if base.Ui32(v502) < base.Ui32(v504) {
		v544 = v503
		goto L2
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v510 = F__ZN13Binary_string11realloc_rawEm(m, v13+int32(280), v502+int32(1))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L5
	} else {
		goto L154
	}
L153:
	;
	goto L152
L154:
	;
	goto L4
L155:
	;
	v529 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 296, 1))) = uint8(v529)
	goto L158
L156:
	;
	goto L157
L157:
	;
	{
		m.ExcTag = uint32(v522)
		m.ExcVals[0] = uint64(v523)
		m.ExcPending = 1
	}
	goto L162
L158:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 280, 4)))
	F_my_free(m, v531)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L157
L160:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	goto L159
L162:
	;
	return int32(0)
L163:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L164:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 280, 4)))
	v544 = v543
	goto L2
L165:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4)))
	v553 = l2 - int32(1)
	if base.Ui32(v551) < base.Ui32(v553) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L167
L167:
	;
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 296, 1))))
	if v562 == int32(1) {
		goto L174
	} else {
		goto L175
	}
L168:
	;
	v555 = v551
	goto L170
L169:
	;
	v555 = v553
	goto L170
L170:
	;
	if v555 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	base.MemoryCopy(m, l1, v549, v555)
	goto L173
L172:
	;
	goto L173
L173:
	;
	v558 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555+l1)), 0, 1))) = uint8(v558)
	goto L167
L174:
	;
	v565 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 296, 1))) = uint8(v565)
	goto L177
L175:
	;
	goto L176
L176:
	;
	m.G0 = v13 + int32(304)
	return l1
L177:
	;
	F_my_free(m, v549)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	goto L176
L179:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L162
	} else {
		goto L181
	}
L180:
	;
	goto L178
L181:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F_thd_mdl_context(m *base.Module, l0 int32) int32 {
	return l0 + int32(296)
}
func F_thd_set_ha_data(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = l0 + int32(5216)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v11 = l0 + int32(7552)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v12<<(uint(v13)%32))), 0, 4))) = l2
	v17 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	v20 = v11 + v6<<(uint(v13)%32)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	if l2 != 0 {
		if v21 != 0 {
			return
		} else {
			v23 = F__Z14ha_lock_engineP3THDPK10handlerton(m, int32(0), l1)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v31 = v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v31
				return
			}
		}
	} else {
		if v21 == int32(0) {
			return
		} else {
			v27 = int32(0)
			F__Z13plugin_unlockP3THDP13st_plugin_int(m, v27, v21)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				v31 = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v31
				return
			}
		}
	}
}

package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZNSt3__26localeC1ERKS0_(m, v8, l1+int32(28))
	mBase = m.M
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(27464776)
	v18 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464776), int32(0), 4)))))
	if v18 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464776), v8+int32(8), int32(6967))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v61 = int32(m.ExcTag)
			v62 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v65 = F__ZNSt3__26localeD1Ev(m, v8)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
			} else {
				{
					m.ExcTag = uint32(v61)
					m.ExcVals[0] = uint64(v62)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
			v36 = v34 - int32(1)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			if base.Ui32(v36) < base.Ui32((v37-v38)>>(uint(int32(2))%32)) {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v36<<(uint(int32(2))%32))), 0, 4)))
				if v46 != 0 {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
					v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v46)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						v61 = int32(m.ExcTag)
						v62 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v65 = F__ZNSt3__26localeD1Ev(m, v8)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v61)
								m.ExcVals[0] = uint64(v62)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v52
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
						m.T0[v56].(func(*base.Module, int32, int32))(m, l0, v46)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							v61 = int32(m.ExcTag)
							v62 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v65 = F__ZNSt3__26localeD1Ev(m, v8)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
							} else {
								{
									m.ExcTag = uint32(v61)
									m.ExcVals[0] = uint64(v62)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v68 = F__ZNSt3__26localeD1Ev(m, v8)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return
							} else {
								m.G0 = v8 + int32(16)
								return
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						v61 = int32(m.ExcTag)
						v62 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v65 = F__ZNSt3__26localeD1Ev(m, v8)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v61)
								m.ExcVals[0] = uint64(v62)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v65 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v61)
							m.ExcVals[0] = uint64(v62)
							m.ExcPending = 1
						}
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
		v36 = v34 - int32(1)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
		if base.Ui32(v36) < base.Ui32((v37-v38)>>(uint(int32(2))%32)) {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v36<<(uint(int32(2))%32))), 0, 4)))
			if v46 != 0 {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
				v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v46)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v65 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v61)
							m.ExcVals[0] = uint64(v62)
							m.ExcPending = 1
						}
					}
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v52
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
					m.T0[v56].(func(*base.Module, int32, int32))(m, l0, v46)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						v61 = int32(m.ExcTag)
						v62 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v65 = F__ZNSt3__26localeD1Ev(m, v8)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v61)
								m.ExcVals[0] = uint64(v62)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v68 = F__ZNSt3__26localeD1Ev(m, v8)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return
						} else {
							m.G0 = v8 + int32(16)
							return
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v65 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v61)
							m.ExcVals[0] = uint64(v62)
							m.ExcPending = 1
						}
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v65 = F__ZNSt3__26localeD1Ev(m, v8)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
				} else {
					{
						m.ExcTag = uint32(v61)
						m.ExcVals[0] = uint64(v62)
						m.ExcPending = 1
					}
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__29__num_putIwE23__widen_and_group_floatEPcS2_S2_PwRS3_S4_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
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
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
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
	var v466 int32
	_ = v466
	var v482 int32
	_ = v482
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v555 int64
	_ = v555
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v588 int32
	_ = v588
	var v589 int64
	_ = v589
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v607 int64
	_ = v607
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v23 = int32(27464704)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v23
	v27 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(0), 4)))))
	if v27 != int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v20 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v20 + int32(12)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464704), v20+int32(28), int32(6967))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	goto L6
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
	v45 = v43 - int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if base.Ui32((v46-v47)>>(uint(int32(2))%32)) <= base.Ui32(v45) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v588 = int32(m.ExcTag)
	v589 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v592 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v592 < int32(0) {
		goto L127
	} else {
		goto L128
	}
L9:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v295 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v295 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L10:
	;
	v228 = v118
	goto L54
L11:
	;
	goto L50
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45<<(uint(int32(2))%32))), 0, 4)))
	if v55 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v59 = int32(27464776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v59
	v63 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v59, int32(0), 4)))))
	if v63 != int32(-1) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v20 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v20 + int32(12)
	goto L17
L15:
	;
	goto L16
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
	v81 = v79 - int32(1)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	if base.Ui32((v82-v83)>>(uint(int32(2))%32)) <= base.Ui32(v81) {
		goto L11
	} else {
		goto L21
	}
L17:
	;
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464776), v20+int32(28), int32(6967))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	goto L8
L20:
	;
	goto L18
L21:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
	if v91 == int32(0) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	goto L23
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	m.T0[v97].(func(*base.Module, int32, int32))(m, v20+int32(12), v91)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	switch v101 - int32(43) {
	case 0, 2:
		goto L28
	default:
		v118 = l0
		goto L27
	}
L25:
	;
	goto L8
L26:
	;
	goto L24
L27:
	;
	if l2-v118 <= int32(1) {
		goto L10
	} else {
		goto L30
	}
L28:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 44, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32) int32)(m, v55, base.I32_extend8_s(v101))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L8
	} else {
		goto L29
	}
L29:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v109 + int32(4)
	v118 = l0 + int32(1)
	goto L27
L30:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v122 != int32(48) {
		goto L10
	} else {
		goto L31
	}
L31:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))))
	if v125|int32(32) != int32(120) {
		goto L10
	} else {
		goto L32
	}
L32:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 44, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32) int32)(m, v55, int32(48))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L8
	} else {
		goto L33
	}
L33:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v135 + int32(4)
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 44, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32) int32)(m, v55, v140)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L8
	} else {
		goto L34
	}
L34:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v145 + int32(4)
	v151 = v118 + int32(2)
	v159 = v151
	goto L35
L35:
	;
	if base.Ui32(l2) <= base.Ui32(v159) {
		v284 = v159
		v288 = v151
		goto L9
	} else {
		goto L37
	}
L37:
	;
	v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v173 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
	if v173&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	goto L48
L39:
	;
	v177 = F___cxa_guard_acquire(m, int32(27464524))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L8
	} else {
		goto L40
	}
L40:
	;
	if v177 == int32(0) {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L42
L42:
	;
	v182 = F___newlocale(m, int32(8796641))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v182
	F___cxa_guard_release(m, int32(27464524))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L8
	} else {
		goto L47
	}
L44:
	;
	v184 = int32(m.ExcTag)
	v185 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F___cxa_guard_abort(m, int32(27464524))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L8
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	{
		m.ExcTag = uint32(v184)
		m.ExcVals[0] = uint64(v185)
		m.ExcPending = 1
	}
	goto L8
L47:
	;
	goto L38
L48:
	;
	if base.B2i32(base.Ui32(v170-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v170|int32(32)-int32(97)) < base.Ui32(int32(6))) == int32(0) {
		v284 = v159
		v288 = v151
		goto L9
	} else {
		goto L49
	}
L49:
	;
	v159 = v159 + int32(1)
	goto L35
L50:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	goto L8
L53:
	;
	goto L51
L54:
	;
	if base.Ui32(l2) <= base.Ui32(v228) {
		v284 = v228
		v288 = v118
		goto L9
	} else {
		goto L56
	}
L56:
	;
	v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	v242 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
	if v242&int32(1) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	goto L67
L58:
	;
	v246 = F___cxa_guard_acquire(m, int32(27464524))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L8
	} else {
		goto L59
	}
L59:
	;
	if v246 == int32(0) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L61
L61:
	;
	v251 = F___newlocale(m, int32(8796641))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v251
	F___cxa_guard_release(m, int32(27464524))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L8
	} else {
		goto L66
	}
L63:
	;
	v253 = int32(m.ExcTag)
	v254 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F___cxa_guard_abort(m, int32(27464524))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L8
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	{
		m.ExcTag = uint32(v253)
		m.ExcVals[0] = uint64(v254)
		m.ExcPending = 1
	}
	goto L8
L66:
	;
	goto L57
L67:
	;
	if base.B2i32(base.Ui32(v239-int32(48)) < base.Ui32(int32(10))) == int32(0) {
		v284 = v228
		v288 = v118
		goto L9
	} else {
		goto L68
	}
L68:
	;
	v228 = v228 + int32(1)
	goto L54
L69:
	;
	v494 = v284
	v499 = v482
	goto L107
L70:
	;
	v298 = v294
	goto L72
L71:
	;
	v298 = v295
	goto L72
L72:
	;
	if v298 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 48, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32, int32, int32, int32) int32)(m, v55, v288, v284, v301)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L8
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	if v284 == v288 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v310 = v306 + (v284-v288)<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v310
	v482 = v310
	goto L69
L77:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 16, 4)))
	v361 = m.T0[v360].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L8
	} else {
		goto L83
	}
L78:
	;
	v314 = v284 - int32(1)
	if base.Ui32(v314) <= base.Ui32(v288) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v322 = v314
	v325 = v288
	goto L80
L80:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 1))))
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 1))) = uint8(v334)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v333)
	v337 = int32(1)
	v338 = v325 + v337
	v340 = v322 - v337
	if base.Ui32(v338) < base.Ui32(v340) {
		v322 = v340
		v325 = v338
		goto L80
	} else {
		goto L82
	}
L81:
	;
	goto L77
L82:
	;
	goto L81
L83:
	;
	v363 = int32(0)
	v371 = v288
	v374 = v363
	v378 = v363
	goto L84
L84:
	;
	if base.Ui32(v284) <= base.Ui32(v371) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v386 = l3 + (v288-l0)<<(uint(int32(2))%32)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v386 == v387 {
		v482 = v387
		goto L69
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v421 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v421 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L89:
	;
	v390 = v387 - int32(4)
	if base.Ui32(v390) <= base.Ui32(v386) {
		v482 = v387
		goto L69
	} else {
		goto L90
	}
L90:
	;
	v398 = v386
	v401 = v390
	goto L91
L91:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = v410
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4))) = v409
	v413 = int32(4)
	v414 = v398 + v413
	v416 = v401 - v413
	if base.Ui32(v414) < base.Ui32(v416) {
		v398 = v414
		v401 = v416
		goto L91
	} else {
		goto L93
	}
L92:
	;
	v482 = v387
	goto L69
L93:
	;
	goto L92
L94:
	;
	v456 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 44, 4)))
	v459 = m.T0[v458].(func(*base.Module, int32, int32) int32)(m, v55, v456)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L8
	} else {
		goto L106
	}
L95:
	;
	v424 = v418
	goto L97
L96:
	;
	v424 = v20 + int32(12)
	goto L97
L97:
	;
	v426 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+v378)), 0, 1))))
	if v426 <= int32(0) {
		v453 = v374
		v455 = v378
		goto L94
	} else {
		goto L98
	}
L98:
	;
	v431 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v431 < int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v434 = v418
	goto L101
L100:
	;
	v434 = v20 + int32(12)
	goto L101
L101:
	;
	v436 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+v378)), 0, 1))))
	if v374 != v436 {
		v453 = v374
		v455 = v378
		goto L94
	} else {
		goto L102
	}
L102:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = v361
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v438 + int32(4)
	v443 = int32(0)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v445 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v445 < v443 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v448 = v444
	goto L105
L104:
	;
	v448 = v445
	goto L105
L105:
	;
	v453 = v443
	v455 = v378 + base.B2i32(base.Ui32(v378) < base.Ui32(v448-int32(1)))
	goto L94
L106:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4))) = v459
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v461 + int32(4)
	v466 = int32(1)
	v371 = v371 + v466
	v374 = v453 + v466
	v378 = v455
	goto L84
L107:
	;
	if base.Ui32(v494) < base.Ui32(l2) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 44, 4)))
	v562 = m.T0[v561].(func(*base.Module, int32, int32) int32)(m, v55, v505)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L8
	} else {
		goto L126
	}
L110:
	;
	v505 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 1))))
	if v505 != int32(46) {
		goto L109
	} else {
		goto L113
	}
L111:
	;
	v520 = v494
	v522 = v499
	goto L112
L112:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 48, 4)))
	v525 = m.T0[v524].(func(*base.Module, int32, int32, int32, int32) int32)(m, v55, v520, l2, v522)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L8
	} else {
		goto L115
	}
L113:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 12, 4)))
	v510 = m.T0[v509].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L8
	} else {
		goto L114
	}
L114:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v510
	v515 = v512 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v515
	v520 = v494 + int32(1)
	v522 = v515
	goto L112
L115:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v529 = int32(2)
	v531 = v527 + (l2-v520)<<(uint(v529)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v531
	if l1 == l2 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v538 = v531
	goto L118
L117:
	;
	v538 = l3 + (l1-l0)<<(uint(v529)%32)
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v538
	v540 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v540 < int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v544 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	goto L121
L121:
	;
	m.G0 = v20 + int32(32)
	return
L122:
	;
	goto L121
L123:
	;
	F_dlfree(m, v544)
	mBase = m.M
	goto L122
L124:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v548 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v552 = F_malloc_usable_size(m, v544)
	mBase = m.M
	v555 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v552))
	goto L123
L126:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4))) = v562
	v567 = v564 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v567
	v494 = v494 + int32(1)
	v499 = v567
	goto L107
L127:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v596 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	goto L129
L129:
	;
	{
		m.ExcTag = uint32(v588)
		m.ExcVals[0] = uint64(v589)
		m.ExcPending = 1
	}
	goto L4
L130:
	;
	goto L129
L131:
	;
	F_dlfree(m, v596)
	mBase = m.M
	goto L130
L132:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v600 == int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v604 = F_malloc_usable_size(m, v596)
	mBase = m.M
	v607 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v604))
	goto L131
}

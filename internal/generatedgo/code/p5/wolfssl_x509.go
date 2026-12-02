package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_CRL_dup(m *base.Module, l0 int32) int32 {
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
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			if v5 != 0 {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 44, 4)))
				v13 = v11
			} else {
				v13 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v13
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8))) = int64(0)
			v19 = v7 + int32(12)
			v21 = int32(0)
			v23 = F_pthread_mutex_init(m, v19, v21)
			mBase = m.M
			if v23 != 0 {
				v24 = int32(-106)
			} else {
				v24 = v21
			}
			if v24 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = int32(0)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v30 = F_DupCRL_list(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v30
					if v30 != 0 {
						v56 = v7
						return v56
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
						if v33 != 0 {
							F_wolfSSL_sk_X509_NAME_pop_free(m, v33, int32(0))
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = int32(0)
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
								if v39 != 0 {
									F_wolfSSL_Free(m, v39)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
										v46 = F_pthread_mutex_destroy(m, v19)
										mBase = m.M
										F_wolfSSL_Free(m, v7)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											v56 = int32(0)
											return v56
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
									v46 = F_pthread_mutex_destroy(m, v19)
									mBase = m.M
									F_wolfSSL_Free(m, v7)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										v56 = int32(0)
										return v56
									}
								}
							}
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
							if v39 != 0 {
								F_wolfSSL_Free(m, v39)
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
									v46 = F_pthread_mutex_destroy(m, v19)
									mBase = m.M
									F_wolfSSL_Free(m, v7)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										v56 = int32(0)
										return v56
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
								v46 = F_pthread_mutex_destroy(m, v19)
								mBase = m.M
								F_wolfSSL_Free(m, v7)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									v56 = int32(0)
									return v56
								}
							}
						}
					}
				}
			} else {
				F_wolfSSL_Free(m, v7)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					v56 = int32(0)
					return v56
				}
			}
		} else {
			v56 = int32(0)
			return v56
		}
	}
}
func F_wolfSSL_X509_CRL_get_issuer_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v2 = int32(0)
	if l0 == v2 {
		v10 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v5 == int32(0) {
			v10 = v2
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
			v10 = v8
		}
	}
	return v10
}
func F_wolfSSL_X509_CRL_get_nextUpdate(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(0)
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v4 == int32(0) {
			return int32(0)
		} else {
			v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 208, 1))))
			if v7 == int32(0) {
				return int32(0)
			} else {
				return v4 + int32(208)
			}
		}
	}
}
func F_wolfSSL_X509_CRL_print(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601, v601__h uint64
	_, _ = v601, v601__h
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v712 int32
	_ = v712
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v739 int32
	_ = v739
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(2400)
	m.G0 = v12
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8927214, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 184, 1))) = uint8(v15)
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8927206, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 8))) = v18
	if l0 == v3 {
		v739 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(2400)
	return v739
L2:
	;
	if l1 == int32(0) {
		v739 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v24 == int32(0) {
		v739 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v29 = F_wolfSSL_BIO_write(m, l0, int32(8945951), int32(35))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v29 <= int32(0) {
		v739 = v3
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 256, 4)))
	v38 = v36
	goto L10
L9:
	;
	v38 = int32(0)
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = int32(8806981)
	v51 = F_snprintf(m, v12+int32(192), int32(80), int32(8505577), v12+int32(160))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	v79 = int32(0)
	v82 = F_wolfSSL_BIO_write(m, l0, v12+int32(192), v73)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L5
	} else {
		goto L19
	}
L12:
	;
	v739 = int32(0)
	goto L1
L13:
	;
	if base.Ui32(int32(79)) < base.Ui32(v51) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v57 = F_wolfSSL_BIO_write(m, l0, v12+int32(192), v51)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	if v57 <= int32(0) {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4))) = v38&int32(255) - int32(1)
	v73 = F_snprintf(m, v12+int32(192), int32(80), int32(8949422), v12+int32(144))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v73) < base.Ui32(int32(80)) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L12
L19:
	;
	if v82 <= int32(0) {
		v739 = v79
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v88 = F_X509CRLPrintSignature(m, l0, l1, int32(1), int32(8))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	if v88 == int32(0) {
		v739 = v79
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v92 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 4))) = int32(8927680)
	v147 = F_snprintf(m, v12+int32(192), int32(80), int32(8505577), v12+int32(112))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L5
	} else {
		goto L36
	}
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if v95 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v12 + int32(176)
	v111 = F_snprintf(m, v12+int32(192), int32(80), int32(8505577), v12+int32(128))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	if int32(79) < v111 {
		v739 = v79
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v117 = F_wolfSSL_BIO_write(m, l0, v12+int32(192), v111)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L5
	} else {
		goto L28
	}
L28:
	;
	if v117 <= int32(0) {
		v739 = v79
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v123 = F_wolfSSL_X509_NAME_print_ex(m, l0, v95, int32(1), int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	if v123 == int32(0) {
		v739 = v79
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v129 = F_wolfSSL_BIO_write(m, l0, int32(8951472), int32(1))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L5
	} else {
		goto L32
	}
L32:
	;
	if v129 <= int32(0) {
		v739 = v79
		goto L1
	} else {
		goto L33
	}
L33:
	;
	goto L23
L34:
	;
	v254 = F_wolfSSL_BIO_write(m, l0, int32(8951472), int32(1))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L5
	} else {
		goto L62
	}
L35:
	;
	v739 = int32(0)
	goto L1
L36:
	;
	if int32(79) < v147 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v152 = v12 + int32(192)
	v155 = F_strlen(m, v152)
	mBase = m.M
	v156 = F_wolfSSL_BIO_write(m, l0, v152, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	if v156 <= int32(0) {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 101, 1))))
	if v161 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v178 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 271, 1))) = uint8(v178)
	v181 = v12 + int32(192)
	v184 = F_strlen(m, v181)
	mBase = m.M
	v185 = F_wolfSSL_BIO_write(m, l0, v181, v184)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L5
	} else {
		goto L46
	}
L41:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 165, 1))))
	v169 = F_GetTimeString(m, v160+int32(101), v164, v12+int32(192), int32(80), int32(32))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L5
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	base.MemoryCopy(m, v12+int32(192), int32(15927984), int32(79))
	goto L40
L44:
	;
	if v169 == int32(1) {
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L35
L46:
	;
	if v185 <= int32(0) {
		goto L35
	} else {
		goto L47
	}
L47:
	;
	v191 = F_wolfSSL_BIO_write(m, l0, int32(8951472), int32(1))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L5
	} else {
		goto L48
	}
L48:
	;
	if v191 <= int32(0) {
		goto L35
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4))) = int32(8927666)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 4))) = int32(8951523)
	v207 = F_snprintf(m, v12+int32(192), int32(80), int32(8505577), v12+int32(96))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L5
	} else {
		goto L50
	}
L50:
	;
	if int32(79) < v207 {
		goto L35
	} else {
		goto L51
	}
L51:
	;
	v212 = v12 + int32(192)
	v215 = F_strlen(m, v212)
	mBase = m.M
	v216 = F_wolfSSL_BIO_write(m, l0, v212, v215)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L5
	} else {
		goto L52
	}
L52:
	;
	if v216 <= int32(0) {
		goto L35
	} else {
		goto L53
	}
L53:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 133, 1))))
	if v221 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v238 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 271, 1))) = uint8(v238)
	v242 = v12 + int32(192)
	v245 = F_strlen(m, v242)
	mBase = m.M
	v246 = F_wolfSSL_BIO_write(m, l0, v242, v245)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L5
	} else {
		goto L60
	}
L55:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 166, 1))))
	v229 = F_GetTimeString(m, v220+int32(133), v224, v12+int32(192), int32(80), int32(32))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L5
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	base.MemoryCopy(m, v12+int32(192), int32(15927984), int32(79))
	goto L54
L58:
	;
	if v229 == int32(1) {
		goto L54
	} else {
		goto L59
	}
L59:
	;
	goto L35
L60:
	;
	if int32(0) < v246 {
		goto L34
	} else {
		goto L61
	}
L61:
	;
	goto L35
L62:
	;
	if v254 <= int32(0) {
		v739 = v238
		goto L1
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = int32(8806793)
	v266 = int32(80)
	v270 = F_snprintf(m, v12+int32(2320), v266, int32(8933545), v12+v266)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L5
	} else {
		goto L64
	}
L64:
	;
	v273 = v12 + int32(2320)
	v276 = F_strlen(m, v273)
	mBase = m.M
	v277 = F_wolfSSL_BIO_write(m, l0, v273, v276)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L5
	} else {
		goto L65
	}
L65:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 304, 1))))
	if v280&int32(2) != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v545 = int32(0)
	v546 = m.G0
	v548 = v546 - int32(144)
	m.G0 = v548
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 252, 4)))
	if v545 < v551 {
		goto L118
	} else {
		goto L119
	}
L67:
	;
	v284 = v12 + int32(192)
	if v284 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	v373 = v279
	v374 = v280
	goto L69
L69:
	;
	if v374&int32(1) == int32(0) {
		goto L66
	} else {
		goto L85
	}
L70:
	;
	if v297 != 0 {
		v739 = v238
		goto L1
	} else {
		goto L74
	}
L71:
	;
	v297 = int32(-98)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v288 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 2))) = uint16(v288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 8, 4))) = v288
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 1))) = uint8(v288)
	v294 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 2, 2))) = uint16(v294)
	v297 = v288
	goto L70
L74:
	;
	v299 = v12 + int32(192)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v304 = F_sp_read_radix(m, v299, v300+int32(40), int32(16))
	mBase = m.M
	v308 = v12 + int32(2256)
	if v299 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = int32(8806942)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = int32(12)
	v335 = F_snprintf(m, v12+int32(2320), int32(80), int32(8933545), v12-int32(-64))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L5
	} else {
		goto L81
	}
L76:
	;
	goto L75
L77:
	;
	if v308 == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	switch int32(0) {
	case 0:
		goto L79
	default:
		goto L76
	case 6:
		goto L80
	}
L79:
	;
	v319 = F_sp_todecimal(m, v299, v308)
	mBase = m.M
	goto L76
L80:
	;
	v318 = F_sp_tohex(m, v299, v308)
	mBase = m.M
	goto L75
L81:
	;
	v338 = v12 + int32(2320)
	v341 = F_strlen(m, v338)
	mBase = m.M
	v342 = F_wolfSSL_BIO_write(m, l0, v338, v341)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L5
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v12 + int32(2256)
	v357 = F_snprintf(m, v12+int32(2320), int32(80), int32(8933545), v12+int32(48))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L5
	} else {
		goto L83
	}
L83:
	;
	v360 = v12 + int32(2320)
	v363 = F_strlen(m, v360)
	mBase = m.M
	v364 = F_wolfSSL_BIO_write(m, l0, v360, v363)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L5
	} else {
		goto L84
	}
L84:
	;
	base.MemoryFill(m, v12+int32(2320), int32(0), int32(80))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 304, 1))))
	v373 = v371
	v374 = v372
	goto L69
L85:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 284, 1))))
	if v379 == int32(0) {
		goto L66
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = int32(8806891)
	v395 = F_snprintf(m, v12+int32(2320), int32(80), int32(8505577), v12+int32(32))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L5
	} else {
		goto L87
	}
L87:
	;
	v398 = v12 + int32(2320)
	v403 = F_strlen(m, v398)
	mBase = m.M
	v404 = int32(79) - v403
	v407 = F_strlen(m, v398)
	mBase = m.M
	v408 = v407 + v398
	if v404 == int32(0) {
		v429 = v408
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v433 = F_strlen(m, v398)
	mBase = m.M
	v434 = F_wolfSSL_BIO_write(m, l0, v398, v433)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L5
	} else {
		goto L95
	}
L89:
	;
	v431 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 1))) = uint8(v431)
	goto L88
L90:
	;
	v412 = int32(8951472)
	v413 = v404
	v414 = v408
	goto L91
L91:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))))
	if v416 == int32(0) {
		v429 = v414
		goto L89
	} else {
		goto L93
	}
L92:
	;
	v429 = v421
	goto L89
L93:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 1))) = uint8(v416)
	v420 = int32(1)
	v421 = v414 + v420
	v425 = v413 - v420
	if v425 != 0 {
		v412 = v412 + v420
		v413 = v425
		v414 = v421
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	base.MemoryFill(m, v398, int32(0), int32(80))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(8665646)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8951523)
	v443 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v443
	v449 = F_snprintf(m, v398, int32(79), int32(8505577), v12+v443)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L5
	} else {
		goto L96
	}
L96:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 284, 1))))
	if v452 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v457 = int32(0)
	v459 = v451
	goto L100
L98:
	;
	goto L99
L99:
	;
	v529 = F_strlen(m, v398)
	mBase = m.M
	v531 = int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529+v398)), 0, 2))) = uint16(v531)
	v533 = F_strlen(m, v398)
	mBase = m.M
	v534 = F_wolfSSL_BIO_write(m, l0, v398, v533)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L5
	} else {
		goto L115
	}
L100:
	;
	v462 = F_strlen(m, v398)
	mBase = m.M
	if base.Ui32(int32(75)) <= base.Ui32(v462) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L99
L102:
	;
	v465 = F_wolfSSL_BIO_write(m, l0, v398, v462)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L5
	} else {
		goto L105
	}
L103:
	;
	v470 = v459
	goto L104
L104:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470+v457+int32(284))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v474
	v480 = F_snprintf(m, v12+int32(192), int32(5), int32(8721448), v12)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L5
	} else {
		goto L106
	}
L105:
	;
	v467 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))) = uint8(v467)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v470 = v469
	goto L104
L106:
	;
	v487 = F_strlen(m, v398)
	mBase = m.M
	goto L109
L107:
	;
	v514 = v457 + int32(1)
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v518 = F_strlen(m, v515+int32(284))
	mBase = m.M
	if base.Ui32(v514) < base.Ui32(v518) {
		v457 = v514
		v459 = v515
		goto L100
	} else {
		goto L114
	}
L108:
	;
	v511 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 1))) = uint8(v511)
	goto L107
L109:
	;
	v492 = v12 + int32(192)
	v493 = int32(5)
	v494 = v487 + v398
	goto L110
L110:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))))
	if v496 == int32(0) {
		v509 = v494
		goto L108
	} else {
		goto L112
	}
L111:
	;
	v509 = v501
	goto L108
L112:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 1))) = uint8(v496)
	v500 = int32(1)
	v501 = v494 + v500
	v505 = v493 - v500
	if v505 != 0 {
		v492 = v492 + v500
		v493 = v505
		v494 = v501
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	goto L101
L115:
	;
	goto L66
L116:
	;
	m.G0 = v548 + int32(144)
	if v712 == int32(0) {
		v739 = v238
		goto L1
	} else {
		goto L154
	}
L117:
	;
	v712 = int32(1)
	goto L116
L118:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 24, 4))) = int32(8806828)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 20, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4))) = int32(0)
	v567 = F_snprintf(m, v548+int32(32), int32(80), int32(8933545), v548+int32(16))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L5
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v694 = F_wolfSSL_BIO_write(m, l0, int32(8946707), int32(25))
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L5
	} else {
		goto L152
	}
L121:
	;
	if int32(79) < v567 {
		v712 = v545
		goto L116
	} else {
		goto L122
	}
L122:
	;
	v572 = v548 + int32(32)
	v575 = F_strlen(m, v572)
	mBase = m.M
	v576 = F_wolfSSL_BIO_write(m, l0, v572, v575)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L5
	} else {
		goto L123
	}
L123:
	;
	if v576 <= int32(0) {
		v712 = v545
		goto L116
	} else {
		goto L124
	}
L124:
	;
	v582 = int32(0)
	base.MemoryFill(m, v548+int32(32), v582, int32(80))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 252, 4)))
	if v586 <= v582 {
		goto L117
	} else {
		goto L125
	}
L125:
	;
	v595 = v554
	v597 = v3
	goto L126
L126:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 32, 4)))
	if v598 <= int32(0) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L117
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 8, 4))) = int32(8927694)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 4, 4))) = int32(8951523)
	v624 = int32(0)
	v629 = F_snprintf(m, v548+int32(32), int32(80), int32(8505577), v548)
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L5
	} else {
		goto L135
	}
L129:
	;
	v601, v601__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v548, int32(128), v601, v601__h)
	base.Simd_p_v128_store(m, v548, int32(112), v601, v601__h)
	if base.Ui32(int32(32)) < base.Ui32(v598) {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	if v598 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	base.MemoryCopy(m, v548+int32(112), v595, v598)
	goto L133
L132:
	;
	goto L133
L133:
	;
	F_X509PrintSerial_ex(m, l0, v548+int32(112), v598, int32(0), int32(4))
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L5
	} else {
		goto L134
	}
L134:
	;
	goto L128
L135:
	;
	if int32(79) < v629 {
		v712 = v624
		goto L116
	} else {
		goto L136
	}
L136:
	;
	v634 = v548 + int32(32)
	v637 = F_strlen(m, v634)
	mBase = m.M
	v638 = F_wolfSSL_BIO_write(m, l0, v634, v637)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L5
	} else {
		goto L137
	}
L137:
	;
	if v638 <= int32(0) {
		v712 = v624
		goto L116
	} else {
		goto L138
	}
L138:
	;
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 40, 1))))
	if v642 != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v669 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 111, 1))) = uint8(v669)
	v672 = v548 + int32(32)
	v675 = F_strlen(m, v672)
	mBase = m.M
	v676 = F_wolfSSL_BIO_write(m, l0, v672, v675)
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L5
	} else {
		goto L147
	}
L140:
	;
	v644 = v595 + int32(40)
	v646 = int32(32)
	v650 = F_GetTimeString(m, v644, int32(23), v548+v646, int32(80), v646)
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L5
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	base.MemoryCopy(m, v548+int32(32), int32(15927984), int32(79))
	goto L139
L143:
	;
	if v650 == int32(1) {
		goto L139
	} else {
		goto L144
	}
L144:
	;
	v655 = int32(32)
	v659 = F_GetTimeString(m, v644, int32(24), v548+v655, int32(80), v655)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L5
	} else {
		goto L145
	}
L145:
	;
	if v659 == int32(1) {
		goto L139
	} else {
		goto L146
	}
L146:
	;
	v712 = v624
	goto L116
L147:
	;
	if v676 <= int32(0) {
		v712 = v624
		goto L116
	} else {
		goto L148
	}
L148:
	;
	v682 = F_wolfSSL_BIO_write(m, l0, int32(8951472), int32(1))
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L5
	} else {
		goto L149
	}
L149:
	;
	if v682 <= int32(0) {
		v712 = v624
		goto L116
	} else {
		goto L150
	}
L150:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 36, 4)))
	v688 = v597 + int32(1)
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 252, 4)))
	if v688 < v690 {
		v595 = v686
		v597 = v688
		goto L126
	} else {
		goto L151
	}
L151:
	;
	goto L127
L152:
	;
	if int32(0) < v694 {
		goto L117
	} else {
		goto L153
	}
L153:
	;
	v712 = v545
	goto L116
L154:
	;
	v724 = F_X509CRLPrintSignature(m, l0, l1, int32(0), int32(4))
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L5
	} else {
		goto L155
	}
L155:
	;
	if v724 == int32(0) {
		v739 = v238
		goto L1
	} else {
		goto L156
	}
L156:
	;
	v730 = F_wolfSSL_BIO_write(m, l0, int32(15927370), int32(1))
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L5
	} else {
		goto L157
	}
L157:
	;
	v739 = base.B2i32(int32(0) < v730)
	goto L1
}
func F_wolfSSL_X509_CRL_set_signature_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	v3 = int32(0)
	if l0 == v3 {
		v12 = v3
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v6 == int32(0) {
			v12 = v3
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 272, 4))) = l1
			v12 = int32(1)
		}
	}
	return v12
}
func F_wolfSSL_X509_NAME_add_entry(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	v5 = int32(0)
	if l0 == v5 {
		v274 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v274
L2:
	;
	if l1 == int32(0) {
		v274 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v14 == int32(0) {
		v274 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l2 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v86 = l0 + v83*int32(20)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 608, 4)))
	if v87 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	if v23 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	if v19 != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if base.Ui32(l2) <= base.Ui32(int32(15)) {
		v83 = l2
		goto L5
	} else {
		goto L11
	}
L10:
	;
	v83 = int32(0)
	goto L5
L11:
	;
	v274 = v5
	goto L1
L12:
	;
	v83 = int32(1)
	goto L5
L13:
	;
	goto L14
L14:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	if v27 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v83 = int32(2)
	goto L5
L16:
	;
	goto L17
L17:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 668, 4)))
	if v31 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v83 = int32(3)
	goto L5
L19:
	;
	goto L20
L20:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	if v35 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v83 = int32(4)
	goto L5
L22:
	;
	goto L23
L23:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	if v39 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v83 = int32(5)
	goto L5
L25:
	;
	goto L26
L26:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	if v43 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v83 = int32(6)
	goto L5
L28:
	;
	goto L29
L29:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	if v47 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v83 = int32(7)
	goto L5
L31:
	;
	goto L32
L32:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4)))
	if v51 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v83 = int32(8)
	goto L5
L34:
	;
	goto L35
L35:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	if v55 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v83 = int32(9)
	goto L5
L37:
	;
	goto L38
L38:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v59 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v83 = int32(10)
	goto L5
L40:
	;
	goto L41
L41:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4)))
	if v63 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v83 = int32(11)
	goto L5
L43:
	;
	goto L44
L44:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
	if v67 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v83 = int32(12)
	goto L5
L46:
	;
	goto L47
L47:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 868, 4)))
	if v71 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v83 = int32(13)
	goto L5
L49:
	;
	goto L50
L50:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4)))
	if v75 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v83 = int32(14)
	goto L5
L52:
	;
	goto L53
L53:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 908, 4)))
	if v79 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	return int32(0)
L55:
	;
	goto L56
L56:
	;
	v83 = int32(15)
	goto L5
L57:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 68, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 64, 4)))
	F_wolfssl_x509_name_entry_set(m, v86+int32(596), v110, v111, v107, v112)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L66
	} else {
		goto L67
	}
L58:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4))) = v90 + int32(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v94 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v103 == int32(0) {
		v274 = v5
		goto L1
	} else {
		goto L65
	}
L61:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 76, 4)))
	if v95 != 0 {
		v106 = v94
		v107 = v95
		goto L57
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4))) = v97 - int32(1)
	return int32(0)
L64:
	;
	goto L63
L65:
	;
	v106 = v14
	v107 = v103
	goto L57
L66:
	;
	return int32(0)
L67:
	;
	v117 = int32(0)
	v120 = v117
	v123 = v117
	goto L68
L68:
	;
	v127 = l0 + v120
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(608))), 0, 4)))
	if v130 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v165 != 0 {
		goto L81
	} else {
		goto L82
	}
L70:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(604))), 0, 4)))
	v135 = v127 + int32(596)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v137 = F_wolfSSL_OBJ_nid2obj_ex(m, v133, v136)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L66
	} else {
		goto L73
	}
L71:
	;
	v159 = v123
	goto L72
L72:
	;
	v162 = v120 + int32(20)
	if v162 != int32(320) {
		v120 = v162
		v123 = v159
		goto L68
	} else {
		goto L80
	}
L73:
	;
	if v137 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	return int32(0)
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v137
	v146 = F_strlen(m, v137+int32(8))
	mBase = m.M
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(600))), 0, 4)))
	if v149 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 64, 4)))
	v152 = v150
	goto L79
L78:
	;
	v152 = int32(0)
	goto L79
L79:
	;
	v159 = v152 + (v146 + v123) + int32(2)
	goto L72
L80:
	;
	goto L69
L81:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v166 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	if v159 <= int32(359) {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	F_wolfSSL_Free(m, v166)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L66
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	goto L83
L87:
	;
	goto L86
L88:
	;
	v190 = int32(0)
	v193 = v190
	v194 = v190
	v198 = v5
	goto L96
L89:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v189 = v177
	goto L88
L90:
	;
	goto L91
L91:
	;
	v180 = F_wolfSSL_Malloc(m, v159+int32(1))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L66
	} else {
		goto L92
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v180
	if v180 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	return int32(0)
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
	v189 = v180
	goto L88
L96:
	;
	v200 = l0 + v193
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(608))), 0, 4)))
	if v203 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v259 = int32(0)
	if v253 < v259 {
		v274 = v259
		goto L1
	} else {
		goto L115
	}
L98:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(604))), 0, 4)))
	v208 = v200 + int32(596)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v210 = F_wolfSSL_OBJ_nid2obj_ex(m, v206, v209)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L66
	} else {
		goto L101
	}
L99:
	;
	v250 = v194
	v253 = v198
	goto L100
L100:
	;
	v256 = v193 + int32(20)
	if v256 != int32(320) {
		v193 = v256
		v194 = v250
		v198 = v253
		goto L96
	} else {
		goto L114
	}
L101:
	;
	if v210 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	return int32(0)
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v210
	v218 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+v189)), 0, 1))) = uint8(v218)
	v221 = v194 + int32(1)
	v223 = v210 + int32(8)
	v224 = F_strlen(m, v223)
	mBase = m.M
	if v224 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	base.MemoryCopy(m, v221+v189, v223, v224)
	goto L107
L106:
	;
	goto L107
L107:
	;
	v227 = v221 + v224
	v229 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v227)), 0, 1))) = uint8(v229)
	v232 = v227 + int32(1)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(600))), 0, 4)))
	if v235 == int32(0) {
		v245 = v232
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v250 = v245
	v253 = v198 + int32(1)
	goto L100
L109:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 76, 4)))
	if v238 == int32(0) {
		v245 = v232
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v241 = F_strlen(m, v238)
	mBase = m.M
	if v241 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	base.MemoryCopy(m, v232+v189, v238, v241)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v245 = v232 + v241
	goto L108
L114:
	;
	goto L97
L115:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v264 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v250)), 0, 1))) = uint8(v264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4))) = v253
	v267 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v250 + v267
	v274 = v267
	goto L1
}
func F_wolfSSL_X509_NAME_add_entry_by_txt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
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
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	v8 = int32(0)
	if l0 == v8 {
		v176 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v176
L2:
	;
	if l1 == int32(0) {
		v176 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = F_strlen(m, l1)
	mBase = m.M
	v23 = int32(-2180)
	goto L4
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(18529408))), 0, 4)))
	v30 = F_strlen(m, v29)
	mBase = m.M
	if v30 == v16 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	if l3 == int32(0) {
		v176 = v8
		goto L1
	} else {
		goto L46
	}
L6:
	;
	goto L5
L7:
	;
	if v16 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(18529412))), 0, 4)))
	v86 = F_strlen(m, v85)
	mBase = m.M
	if v86 == v16 {
		goto L26
	} else {
		goto L27
	}
L10:
	;
	if v80 == int32(0) {
		goto L6
	} else {
		goto L25
	}
L11:
	;
	v80 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v37 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v80 = v71 - v73
	goto L10
L15:
	;
	v69 = l1
	v71 = int32(0)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v41 = int32(1)
	v45 = v29 + v41
	v46 = l1
	v47 = v16 - v41
	v48 = v37
	goto L19
L18:
	;
	v69 = v65
	v71 = v67
	goto L14
L19:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v48 != v50 {
		v65 = v46
		v67 = v48
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v65 = v59
	v67 = int32(0)
	goto L18
L21:
	;
	if v50 == int32(0) {
		v65 = v46
		v67 = v48
		goto L18
	} else {
		goto L22
	}
L22:
	;
	if v47 == int32(0) {
		v65 = v46
		v67 = v48
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v56 = int32(1)
	v59 = v46 + v56
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v60 != 0 {
		v45 = v45 + v56
		v46 = v59
		v47 = v47 - v56
		v48 = v60
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	goto L9
L26:
	;
	if v16 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	v140 = v23 + int32(20)
	if v140 != 0 {
		v23 = v140
		goto L4
	} else {
		goto L45
	}
L29:
	;
	if v136 == int32(0) {
		goto L6
	} else {
		goto L44
	}
L30:
	;
	v136 = int32(0)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v93 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v136 = v127 - v129
	goto L29
L34:
	;
	v125 = l1
	v127 = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v97 = int32(1)
	v101 = v85 + v97
	v102 = l1
	v103 = v16 - v97
	v104 = v93
	goto L38
L37:
	;
	v125 = v121
	v127 = v123
	goto L33
L38:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v104 != v106 {
		v121 = v102
		v123 = v104
		goto L37
	} else {
		goto L40
	}
L39:
	;
	v121 = v115
	v123 = int32(0)
	goto L37
L40:
	;
	if v106 == int32(0) {
		v121 = v102
		v123 = v104
		goto L37
	} else {
		goto L41
	}
L41:
	;
	if v103 == int32(0) {
		v121 = v102
		v123 = v104
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v112 = int32(1)
	v115 = v102 + v112
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v116 != 0 {
		v101 = v101 + v112
		v102 = v115
		v103 = v103 - v112
		v104 = v116
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	goto L28
L45:
	;
	v176 = v8
	goto L1
L46:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(18529396))), 0, 4)))
	v150 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	return int32(0)
L48:
	;
	if v150 == int32(0) {
		v176 = v8
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v156 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4))) = v156
	v158, v158__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v150, v156, v158, v158__h)
	F_wolfssl_x509_name_entry_set(m, v150, v148, l2, l3, l4)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v163 = F_wolfSSL_X509_NAME_add_entry(m, l0, v150, l5, v150)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	F_wolfSSL_X509_NAME_ENTRY_free(m, v150)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v176 = v163
	goto L1
}
func F_wolfSSL_X509_NAME_print_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v372 int32
	_ = v372
	v5 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(400)
	m.G0 = v22
	if l0 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v22 + int32(400)
	return v372
L2:
	;
	v372 = v5
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v372 = v5
	goto L1
L6:
	;
	goto L7
L7:
	;
	v31 = l3 & int32(8388608)
	if v31 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v32 = int32(2112800)
	goto L10
L9:
	;
	v32 = int32(61)
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 396, 4))) = v32
	if l2 <= int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 592, 4)))
	if v86 <= int32(0) {
		v372 = int32(1)
		goto L1
	} else {
		goto L21
	}
L12:
	;
	v39 = l2
	goto L13
L13:
	;
	v58 = F_wolfSSL_BIO_write(m, l0, int32(8929410), int32(1))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v372 = int32(0)
	goto L1
L15:
	;
	return int32(0)
L16:
	;
	if v58 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v65 = v39 - int32(1)
	if v65 != 0 {
		v39 = v65
		goto L13
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L14
L20:
	;
	goto L11
L21:
	;
	v91 = int32(1)
	v94 = int32(base.Ui32(v31) >> (uint(int32(22)) % 32))
	v104 = l1 + int32(596)
	v117 = v5
	goto L22
L22:
	;
	if l3&int32(1048577) != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	F_wolfSSL_Free(m, v320)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L15
	} else {
		goto L91
	}
L24:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	if v150 == int32(0) {
		v372 = v148
		goto L1
	} else {
		goto L32
	}
L25:
	;
	v128 = int32(0)
	v131 = v86 + (v117 ^ int32(-1))
	if base.Ui32(int32(15)) < base.Ui32(v131) {
		v372 = v128
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v138 = int32(0)
	if base.Ui32(int32(15)) < base.Ui32(v117) {
		v372 = v138
		goto L1
	} else {
		goto L30
	}
L28:
	;
	v136 = v104 + v131*int32(20)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4)))
	if v137 != 0 {
		v148 = v128
		v149 = v136
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v372 = v128
	goto L1
L30:
	;
	v143 = v104 + v117*int32(20)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
	if v144 == int32(0) {
		v372 = v138
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v148 = v138
	v149 = v143
	goto L24
L32:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 64, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 76, 4)))
	if l3&v91 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v277 = int32(2)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
	switch v278 - int32(4) {
	case 0:
		goto L65
	case 1:
		goto L57
	case 2:
		goto L73
	case 3:
		goto L72
	case 4:
		goto L71
	case 5:
		goto L70
	case 6:
		goto L69
	case 7:
		goto L68
	case 8, 9, 11, 12, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 98, 99, 100, 101, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168:
		v372 = v148
		goto L1
	case 10:
		v316 = v277
		v317 = int32(8756770)
		goto L53
	case 13:
		goto L67
	case 21:
		goto L60
	case 44:
		goto L66
	case 46:
		goto L59
	case 96:
		goto L64
	case 97:
		goto L61
	case 102:
		goto L56
	case 169:
		goto L62
	case 170:
		goto L63
	default:
		goto L74
	}
L34:
	;
	v258 = v154
	v259 = v153
	goto L33
L35:
	;
	goto L36
L36:
	;
	if v154 == int32(0) {
		v372 = v148
		goto L1
	} else {
		goto L37
	}
L37:
	;
	if v153 == int32(0) {
		v372 = v148
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v162 = int32(32)
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	switch v164 - v162 {
	case 0, 2, 3, 11, 12, 27, 28, 30, 60:
		goto L40
	default:
		v170 = int32(1)
		v171 = v22 + v162
		goto L39
	}
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v164)
	if v153 != int32(1) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v167 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 1))) = uint8(v167)
	v170 = int32(2)
	v171 = v22 + int32(32) | v91
	goto L39
L41:
	;
	v175 = int32(1)
	v181 = v170
	v182 = v153 - v175
	v183 = v154 + v175
	goto L44
L42:
	;
	v233 = v170
	goto L43
L43:
	;
	v251 = v22 + int32(32)
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v233)), 0, 1))) = uint8(v253)
	v258 = v251
	v259 = v233
	goto L33
L44:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	if base.B2i32(v182 == int32(1))&base.B2i32(v200 == int32(32)) != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	if v216 == int32(359) {
		v372 = v148
		goto L1
	} else {
		goto L52
	}
L46:
	;
	if base.Ui32(int32(359)) < base.Ui32(v216) {
		v372 = v148
		goto L1
	} else {
		goto L50
	}
L47:
	;
	if base.Ui32(int32(359)) < base.Ui32(v181) {
		v372 = v148
		goto L1
	} else {
		goto L49
	}
L48:
	;
	switch v200 - int32(34) {
	case 0, 9, 10, 25, 26, 28, 58:
		goto L47
	default:
		v216 = v181
		goto L46
	}
L49:
	;
	v212 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(32)+v181)), 0, 1))) = uint8(v212)
	v216 = v181 + int32(1)
	goto L46
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(32)+v216)), 0, 1))) = uint8(v200)
	v223 = int32(1)
	v226 = v216 + v223
	v228 = v182 - v223
	if v228 != 0 {
		v181 = v226
		v182 = v228
		v183 = v183 + v223
		goto L44
	} else {
		goto L51
	}
L51:
	;
	goto L45
L52:
	;
	v233 = v226
	goto L43
L53:
	;
	v318 = v259 + v316
	v319 = v94 | int32(4) + v318
	v320 = F_wolfSSL_Malloc(m, v319)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L15
	} else {
		goto L75
	}
L54:
	;
	v316 = int32(4)
	v317 = v314
	goto L53
L55:
	;
	v314 = int32(8576623)
	goto L54
L56:
	;
	v316 = int32(5)
	v317 = int32(8638210)
	goto L53
L57:
	;
	v316 = int32(12)
	v317 = int32(8535629)
	goto L53
L58:
	;
	v316 = int32(3)
	v317 = int32(8787556)
	goto L53
L59:
	;
	v316 = int32(11)
	v317 = int32(8631791)
	goto L53
L60:
	;
	v316 = v277
	v317 = int32(8796101)
	goto L53
L61:
	;
	v316 = int32(8)
	v317 = int32(8478664)
	goto L53
L62:
	;
	v314 = int32(8637830)
	goto L54
L63:
	;
	v316 = int32(11)
	v317 = int32(8531944)
	goto L53
L64:
	;
	v316 = v277
	v317 = int32(8756180)
	goto L53
L65:
	;
	v316 = v277
	v317 = int32(8749626)
	goto L53
L66:
	;
	v316 = int32(12)
	v317 = int32(8465655)
	goto L53
L67:
	;
	v316 = int32(10)
	v317 = int32(8657004)
	goto L53
L68:
	;
	v316 = v277
	v317 = int32(8722163)
	goto L53
L69:
	;
	v316 = int32(1)
	v317 = int32(8749365)
	goto L53
L70:
	;
	v316 = int32(6)
	v317 = int32(8455345)
	goto L53
L71:
	;
	v316 = v277
	v317 = int32(8724403)
	goto L53
L72:
	;
	v316 = int32(1)
	v317 = int32(8763089)
	goto L53
L73:
	;
	v316 = int32(1)
	v317 = int32(8796173)
	goto L53
L74:
	;
	switch v278 - int32(458) {
	case 0:
		goto L58
	default:
		v372 = v148
		goto L1
	case 2:
		goto L55
	}
L75:
	;
	if v320 == int32(0) {
		v372 = v148
		goto L1
	} else {
		goto L76
	}
L76:
	;
	if v117 < v86-v91 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L23
L78:
	;
	v353 = F_wolfSSL_BIO_write(m, l0, v320, v352)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L15
	} else {
		goto L87
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v22 + int32(396)
	v331 = F_snprintf(m, v320, v319, int32(8929261), v22)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L15
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v22 + int32(396)
	v343 = F_snprintf(m, v320, v319, int32(8505684), v22+int32(16))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L15
	} else {
		goto L84
	}
L82:
	;
	if v319 <= v331 {
		goto L77
	} else {
		goto L83
	}
L83:
	;
	v352 = v318 + (v94 + int32(3))
	goto L78
L84:
	;
	if v319 <= v343 {
		goto L77
	} else {
		goto L85
	}
L85:
	;
	v346 = v318 + (v94 | v91)
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	switch v347 - int32(4) {
	case 0, 2:
		v352 = v346
		goto L78
	default:
		goto L86
	}
L86:
	;
	v352 = v346 + int32(1)
	goto L78
L87:
	;
	if v353 != v352 {
		goto L77
	} else {
		goto L88
	}
L88:
	;
	F_wolfSSL_Free(m, v320)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L15
	} else {
		goto L89
	}
L89:
	;
	v358 = int32(1)
	v360 = v117 + v358
	if v360 != v86 {
		v117 = v360
		goto L22
	} else {
		goto L90
	}
L90:
	;
	v372 = v358
	goto L1
L91:
	;
	v372 = v148
	goto L1
}
func F_wolfSSL_X509_OBJECT_get0_X509(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v2 = int32(0)
	if l0 == v2 {
		v9 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v5 != int32(1) {
			v9 = v2
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v9 = v8
		}
	}
	return v9
}
func F_wolfSSL_X509_PUBKEY_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v3 != 0 {
			F_wolfSSL_X509_ALGOR_free(m, v3)
			mBase = m.M
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v6 != 0 {
					F_wolfSSL_EVP_PKEY_free(m, v6)
					mBase = m.M
					v8 = m.ExcPending
					if v8 != 0 {
						return
					} else {
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v10 = m.ExcPending
						if v10 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v10 = m.ExcPending
					if v10 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v6 != 0 {
				F_wolfSSL_EVP_PKEY_free(m, v6)
				mBase = m.M
				v8 = m.ExcPending
				if v8 != 0 {
					return
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v10 = m.ExcPending
					if v10 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_X509_STORE_CTX_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v5 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v10 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	return
L8:
	;
	goto L6
L9:
	;
	v12 = v10
	goto L12
L10:
	;
	goto L11
L11:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v22 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L7
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	if v15 != 0 {
		v12 = v15
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v63 != 0 {
		goto L33
	} else {
		goto L34
	}
L17:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v25) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v53 = v22
	goto L29
L19:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v25)%32))&int32(1) == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v40 = v22
	goto L21
L21:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
	if v44 != int32(5) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L16
L23:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	m.T0[v38].(func(*base.Module, int32))(m, v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L7
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	F_wolfSSL_Free(m, v40)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L7
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	if v43 != 0 {
		v40 = v43
		goto L21
	} else {
		goto L28
	}
L28:
	;
	goto L22
L29:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	F_wolfSSL_Free(m, v53)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L7
	} else {
		goto L31
	}
L30:
	;
	goto L16
L31:
	;
	if v56 != 0 {
		v53 = v56
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 160, 1))))
	if v64 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L7
	} else {
		goto L41
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	goto L35
L37:
	;
	v69 = int32(1)
	v71 = base.AtomicRmwSub32(m, v63+int32(164), int32(0), v69)
	if v71 != v69 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	F_FreeX509(m, v63)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L7
	} else {
		goto L39
	}
L39:
	;
	F_wolfSSL_Free(m, v63)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L7
	} else {
		goto L40
	}
L40:
	;
	goto L36
L41:
	;
	goto L3
}
func F_wolfSSL_X509_STORE_CTX_get1_issuer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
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
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v261 int32
	_ = v261
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	v6 = int32(-1)
	if l0 == int32(0) {
		v316 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v316
L2:
	;
	if l1 == int32(0) {
		v316 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v316 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	v15 = int32(0)
	if l2 == v15 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v310 = int32(1)
	v315 = base.AtomicRmwAdd32(m, v309+int32(164), int32(0), v310)
	v316 = v310
	goto L1
L6:
	;
	if v155 == int32(1) {
		goto L46
	} else {
		goto L47
	}
L7:
	;
	v155 = int32(-1)
	goto L6
L8:
	;
	goto L9
L9:
	;
	if v14 == int32(0) {
		v140 = v15
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v155 = v140
	goto L6
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v26 <= int32(0) {
		v140 = v15
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v34 = v15
	goto L13
L13:
	;
	if v34 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v140 = int32(0)
	goto L10
L15:
	;
	v42 = v34
	v43 = v14
	goto L18
L16:
	;
	v62 = int32(0)
	v63 = v14
	goto L17
L17:
	;
	if v63 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v49 = v42 - int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	if v50 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v62 = base.B2i32(v49 != int32(0))
	v63 = v50
	goto L17
L20:
	;
	goto L19
L21:
	;
	if base.Ui32(int32(1)) < base.Ui32(v42) {
		v42 = v49
		v43 = v50
		goto L18
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v134 = v34 + int32(1)
	if v134 != v26 {
		v34 = v134
		goto L13
	} else {
		goto L45
	}
L24:
	;
	if v62 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if v70 == int32(0) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 760, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2052, 4)))
	if v73 != v74 {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 752, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2044, 4)))
	v78 = F_memcmp(m, v76, v77, v73)
	mBase = m.M
	if v78 != 0 {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	if v79 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v91 = int32(0)
	if v34 != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 176, 4)))
	if v82 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 328, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 336, 4)))
	if v85 != v86 {
		goto L23
	} else {
		goto L32
	}
L32:
	;
	v88 = F_memcmp(m, v79, v82, v85)
	mBase = m.M
	if v88 != 0 {
		goto L23
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	v93 = v14
	v97 = v34
	goto L37
L35:
	;
	v114 = v14
	v122 = int32(0)
	goto L36
L36:
	;
	if v114 == int32(0) {
		v126 = v91
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v102 = v97 - int32(1)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
	if v103 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v114 = v103
	v122 = base.B2i32(v102 != int32(0))
	goto L36
L39:
	;
	goto L38
L40:
	;
	if base.Ui32(int32(1)) < base.Ui32(v97) {
		v93 = v103
		v97 = v102
		goto L37
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v126
	v155 = int32(1)
	goto L6
L43:
	;
	if v122 != 0 {
		v126 = v91
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	v126 = v125
	goto L42
L45:
	;
	goto L14
L46:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v158 != 0 {
		v309 = v158
		goto L5
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 40, 4)))
	v162 = int32(0)
	if l2 == v162 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L48
L50:
	;
	if v302 != int32(1) {
		v316 = v302
		goto L1
	} else {
		goto L90
	}
L51:
	;
	v302 = int32(-1)
	goto L50
L52:
	;
	goto L53
L53:
	;
	if v161 == int32(0) {
		v287 = v162
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v302 = v287
	goto L50
L55:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v173 <= int32(0) {
		v287 = v162
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v181 = v162
	goto L57
L57:
	;
	if v181 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v287 = int32(0)
	goto L54
L59:
	;
	v189 = v181
	v190 = v161
	goto L62
L60:
	;
	v209 = int32(0)
	v210 = v161
	goto L61
L61:
	;
	if v210 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	v196 = v189 - int32(1)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 4)))
	if v197 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v209 = base.B2i32(v196 != int32(0))
	v210 = v197
	goto L61
L64:
	;
	goto L63
L65:
	;
	if base.Ui32(int32(1)) < base.Ui32(v189) {
		v189 = v196
		v190 = v197
		goto L62
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v281 = v181 + int32(1)
	if v281 != v173 {
		v181 = v281
		goto L57
	} else {
		goto L89
	}
L68:
	;
	if v209 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
	if v217 == int32(0) {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 760, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2052, 4)))
	if v220 != v221 {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 752, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2044, 4)))
	v225 = F_memcmp(m, v223, v224, v220)
	mBase = m.M
	if v225 != 0 {
		goto L67
	} else {
		goto L72
	}
L72:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	if v226 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v238 = int32(0)
	if v181 != 0 {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 176, 4)))
	if v229 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 328, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 336, 4)))
	if v232 != v233 {
		goto L67
	} else {
		goto L76
	}
L76:
	;
	v235 = F_memcmp(m, v226, v229, v232)
	mBase = m.M
	if v235 != 0 {
		goto L67
	} else {
		goto L77
	}
L77:
	;
	goto L73
L78:
	;
	v240 = v161
	v244 = v181
	goto L81
L79:
	;
	v261 = v161
	v269 = int32(0)
	goto L80
L80:
	;
	if v261 == int32(0) {
		v273 = v238
		goto L86
	} else {
		goto L87
	}
L81:
	;
	v249 = v244 - int32(1)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4)))
	if v250 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v261 = v250
	v269 = base.B2i32(v249 != int32(0))
	goto L80
L83:
	;
	goto L82
L84:
	;
	if base.Ui32(int32(1)) < base.Ui32(v244) {
		v240 = v250
		v244 = v249
		goto L81
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v273
	v302 = int32(1)
	goto L50
L87:
	;
	if v269 != 0 {
		v273 = v238
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4)))
	v273 = v272
	goto L86
L89:
	;
	goto L58
L90:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v305 != 0 {
		v309 = v305
		goto L5
	} else {
		goto L91
	}
L91:
	;
	return int32(1)
}
func F_wolfSSL_X509_STORE_add_lookup(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	v3 = int32(0)
	if l0 == v3 {
		v13 = v3
	} else {
		if l1 == int32(0) {
			v13 = v3
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l0
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v9
			v13 = l0 + int32(8)
		}
	}
	return v13
}
func F_wolfSSL_X509_STORE_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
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
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v8 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = l0 + int32(32)
	v13 = int32(1)
	v15 = base.AtomicRmwSub32(m, v12, int32(0), v13)
	if v15 != v13 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v20 = v18 + int32(128)
	v21 = int32(1)
	v23 = base.AtomicRmwSub32(m, v20, int32(0), v21)
	if v23 == v21 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v49 != 0 {
		goto L22
	} else {
		goto L23
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	if v26 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L7
L11:
	;
	F_FreeCRL(m, v26, int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	F_FreeSignerTable(m, v18, int32(11), v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L14
	} else {
		goto L16
	}
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	v38 = F_pthread_mutex_destroy(m, v18+int32(92))
	mBase = m.M
	goto L18
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(0)
	F_wolfSSL_Free(m, v18)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L14
	} else {
		goto L21
	}
L18:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	goto L10
L22:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v50) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v98 != 0 {
		goto L41
	} else {
		goto L42
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	goto L24
L26:
	;
	v79 = v49
	goto L37
L27:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v50)%32))&int32(1) == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v65 = v49
	goto L29
L29:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	if v70 != int32(5) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L25
L31:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	m.T0[v63].(func(*base.Module, int32))(m, v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L14
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	F_wolfSSL_Free(m, v65)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L14
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	if v69 != 0 {
		v65 = v69
		goto L29
	} else {
		goto L36
	}
L36:
	;
	goto L30
L37:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 4)))
	F_wolfSSL_Free(m, v79)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L14
	} else {
		goto L39
	}
L38:
	;
	goto L25
L39:
	;
	if v83 != 0 {
		v79 = v83
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v99) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v147 != 0 {
		goto L60
	} else {
		goto L61
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(0)
	goto L43
L45:
	;
	v128 = v98
	goto L56
L46:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v99)%32))&int32(1) == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v114 = v98
	goto L48
L48:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 20, 4)))
	if v119 != int32(5) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L44
L50:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	m.T0[v112].(func(*base.Module, int32))(m, v122)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L14
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	F_wolfSSL_Free(m, v114)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L14
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	if v118 != 0 {
		v114 = v118
		goto L48
	} else {
		goto L55
	}
L55:
	;
	goto L49
L56:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
	F_wolfSSL_Free(m, v128)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L14
	} else {
		goto L58
	}
L57:
	;
	goto L44
L58:
	;
	if v132 != 0 {
		v128 = v132
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v148) {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	goto L62
L62:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v196 != 0 {
		goto L79
	} else {
		goto L80
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
	goto L62
L64:
	;
	v177 = v147
	goto L75
L65:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v148)%32))&int32(1) == int32(0) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v163 = v147
	goto L67
L67:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 16, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4)))
	if v168 != int32(5) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L63
L69:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	m.T0[v161].(func(*base.Module, int32))(m, v171)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L14
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	F_wolfSSL_Free(m, v163)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L14
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	if v167 != 0 {
		v163 = v167
		goto L67
	} else {
		goto L74
	}
L74:
	;
	goto L68
L75:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4)))
	F_wolfSSL_Free(m, v177)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L14
	} else {
		goto L77
	}
L76:
	;
	goto L63
L77:
	;
	if v181 != 0 {
		v177 = v181
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	F_wolfSSL_Free(m, v196)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L14
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v201 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L81
L83:
	;
	v206 = F_pthread_mutex_destroy(m, v201+int32(4))
	mBase = m.M
	goto L87
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(0)
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L14
	} else {
		goto L94
	}
L86:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v208 != 0 {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	goto L89
L89:
	;
	goto L86
L90:
	;
	F_wolfSSL_Free(m, v208)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L14
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	goto L85
L93:
	;
	goto L92
L94:
	;
	goto L1
}
func F_wolfSSL_X509_STORE_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	v5 = F_wolfSSL_Malloc(m, int32(52))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 == int32(0) {
			return int32(0)
		} else {
			v13, v13__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v5, int32(16), v13, v13__h)
			v16 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4))) = v16
			v19 = int32(32)
			base.Simd_p_v128_store(m, v5, v19, v13, v13__h)
			base.Simd_p_v128_store(m, v5, v16, v13, v13__h)
			v24 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+v19)), 0, 4))) = v24
			v31 = F_wolfSSL_CertManagerNew_ex(m, v16)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v31
				if v31 == int32(0) {
					F_wolfSSL_X509_STORE_free(m, v5)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					v37 = F_wolfSSL_Malloc(m, int32(24))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 == int32(0) {
							v109 = int32(36)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v5)), 0, 4))) = int32(0)
							F_wolfSSL_X509_STORE_free(m, v5)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8))) = int64(0)
							v44, v44__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v37, int32(0), v44, v44__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4))) = v37
							v49 = F_wolfSSL_Malloc(m, int32(24))
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								if v49 == int32(0) {
									v109 = int32(44)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v5)), 0, 4))) = int32(0)
									F_wolfSSL_X509_STORE_free(m, v5)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 8))) = int64(0)
									v56, v56__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v49, int32(0), v56, v56__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 44, 4))) = v49
									v61 = F_wolfSSL_Malloc(m, int32(24))
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										if v61 == int32(0) {
											v109 = int32(40)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v5)), 0, 4))) = int32(0)
											F_wolfSSL_X509_STORE_free(m, v5)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 8))) = int64(0)
											v68, v68__h = 0x0, 0x0
											v69 = int32(0)
											base.Simd_p_v128_store(m, v61, v69, v68, v68__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4))) = v61
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 48, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4))) = v69
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 4))) = v73
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 124, 4))) = v5
											v79 = F_wolfSSL_Malloc(m, int32(336))
											mBase = m.M
											v80 = m.ExcPending
											if v80 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4))) = v79
												if v79 == int32(0) {
													F_wolfSSL_X509_STORE_free(m, v5)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												} else {
													base.MemoryFill(m, v79, int32(0), int32(336))
													v88 = F_wolfSSL_Malloc(m, int32(28))
													mBase = m.M
													v89 = m.ExcPending
													if v89 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4))) = v88
														if v88 == int32(0) {
															F_wolfSSL_X509_STORE_free(m, v5)
															mBase = m.M
															v116 = m.ExcPending
															if v116 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														} else {
															v93 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 24, 4))) = v93
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 8))) = int64(0)
															v97, v97__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v88, v93, v97, v97__h)
															v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
															v106 = F_pthread_mutex_init(m, v100+int32(4), v93)
															mBase = m.M
															if v106 != 0 {
																F_wolfSSL_X509_STORE_free(m, v5)
																mBase = m.M
																v116 = m.ExcPending
																if v116 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															} else {
																return v5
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
func F_wolfSSL_X509_add_ext(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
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
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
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
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v579 int32
	_ = v579
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v623 int32
	_ = v623
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	v4 = int32(0)
	if l0 == v4 {
		v725 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v725
L2:
	;
	if l1 == int32(0) {
		v725 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(0) <= l2 {
		v725 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v15 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	if v15 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L6:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	if v648 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L7:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	if v603 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L8:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	if v107 != 0 {
		goto L39
	} else {
		goto L40
	}
L9:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	if v69 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v26 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v20 = v15 + int32(48)
	goto L13
L12:
	;
	v20 = l1 + int32(80)
	goto L13
L13:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	switch base.I32_rotl(v21-int32(2145000874), int32(16)) {
	case 0:
		goto L6
	default:
		v725 = v4
		goto L1
	case 2:
		goto L10
	case 18:
		goto L5
	case 20:
		goto L8
	case 22:
		goto L7
	case 23:
		goto L9
	}
L14:
	;
	F_wolfSSL_Free(m, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	if v33 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	return int32(0)
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = int64(0)
	goto L16
L19:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	v63 = int32(1)
	v65 = v59&int32(254) | v62&v63
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))) = uint8(v65)
	return v63
L20:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v36 <= int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v39 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	F_wolfSSL_Free(m, v39)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L17
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v42
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v46 = F_wolfSSL_Malloc(m, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L17
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v46
	if v46 == int32(0) {
		v725 = v42
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v51
	if v51 == int32(0) {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	base.MemoryCopy(m, v46, v55, v51)
	goto L19
L29:
	;
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v103 = v95<<(uint(int32(9))%32)&int32(512) | v100&int32(65023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v103)
	return int32(1)
L30:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v72 <= int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v75 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	F_wolfSSL_Free(m, v75)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L17
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v78
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v82 = F_wolfSSL_Malloc(m, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L17
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v82
	if v82 == int32(0) {
		v725 = v78
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v87
	if v87 == int32(0) {
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	base.MemoryCopy(m, v82, v91, v87)
	goto L29
L39:
	;
	v113 = v107
	goto L42
L40:
	;
	goto L41
L41:
	;
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v590 = v588 | int32(8192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v590)
	v592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v599 = v592<<(uint(int32(14))%32)&int32(16384) | v590&int32(49151)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v599)
	return int32(1)
L42:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v116 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	return int32(0)
L45:
	;
	goto L46
L46:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	if v122 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4)))
	if v579 != 0 {
		v113 = v579
		goto L42
	} else {
		goto L200
	}
L48:
	;
	v125 = int32(0)
	if v121 == v125 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	if v121 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L51:
	;
	if v312 == int32(0) {
		v725 = v125
		goto L1
	} else {
		goto L109
	}
L52:
	;
	v312 = v125
	goto L51
L53:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	if v134 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 64, 4)))
	goto L55
L55:
	;
	v141 = int32(2)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 60, 4)))
	v146 = v138 + v141
	if base.Ui32(int32(128)) <= base.Ui32(v146) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v312 = v143 + v138 + v176 + v177
	goto L51
L59:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v138) {
		goto L71
	} else {
		goto L72
	}
L60:
	;
	if base.Ui32(v138) <= base.Ui32(int32(16777215)) {
		v167 = v163
		goto L59
	} else {
		goto L70
	}
L61:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v146) {
		v163 = int32(6)
		goto L60
	} else {
		goto L64
	}
L62:
	;
	v160 = v141
	goto L63
L63:
	;
	if base.Ui32(v138) < base.Ui32(int32(128)) {
		v176 = v160
		v177 = v141
		goto L58
	} else {
		goto L69
	}
L64:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v146) {
		v167 = int32(5)
		goto L59
	} else {
		goto L65
	}
L65:
	;
	if base.Ui32(v146) < base.Ui32(int32(256)) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v159 = int32(3)
	goto L68
L67:
	;
	v159 = int32(4)
	goto L68
L68:
	;
	v160 = v159
	goto L63
L69:
	;
	v163 = v160
	goto L60
L70:
	;
	v176 = v163
	v177 = int32(6)
	goto L58
L71:
	;
	v176 = v167
	v177 = int32(5)
	goto L58
L72:
	;
	goto L73
L73:
	;
	if base.Ui32(v138) < base.Ui32(int32(256)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v175 = int32(3)
	goto L76
L75:
	;
	v175 = int32(4)
	goto L76
L76:
	;
	v176 = v167
	v177 = v175
	goto L58
L109:
	;
	v315 = F_wolfSSL_Malloc(m, v312)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L17
	} else {
		goto L110
	}
L110:
	;
	if v315 == int32(0) {
		v725 = v125
		goto L1
	} else {
		goto L111
	}
L111:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4)))
	if v319 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v507 = F_AltNameNew(m, v506)
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		goto L17
	} else {
		goto L171
	}
L113:
	;
	goto L112
L114:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4)))
	if v327 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 64, 4)))
	if v315 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 60, 4)))
	v339 = v331 + int32(2)
	if base.Ui32(int32(128)) <= base.Ui32(v339) {
		goto L122
	} else {
		goto L123
	}
L117:
	;
	goto L118
L118:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 76, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 60, 4)))
	if v376 != 0 {
		goto L138
	} else {
		goto L139
	}
L119:
	;
	goto L112
L120:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v331) {
		goto L132
	} else {
		goto L133
	}
L121:
	;
	if base.Ui32(v331) <= base.Ui32(int32(16777215)) {
		goto L120
	} else {
		goto L131
	}
L122:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v339) {
		goto L121
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	if base.Ui32(v331) < base.Ui32(int32(128)) {
		goto L119
	} else {
		goto L130
	}
L125:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v339) {
		goto L120
	} else {
		goto L126
	}
L126:
	;
	goto L127
L127:
	;
	goto L129
L129:
	;
	goto L124
L130:
	;
	goto L121
L131:
	;
	goto L119
L132:
	;
	goto L119
L133:
	;
	goto L134
L134:
	;
	goto L135
L135:
	;
	goto L137
L137:
	;
	goto L119
L138:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 4, 4)))
	base.MemoryCopy(m, v315, v377, v376)
	goto L140
L139:
	;
	goto L140
L140:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 60, 4)))
	v381 = v315 + v380
	v382 = int32(160)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v382)
	v384 = int32(2)
	v386 = v331 + v384
	if base.Ui32(v386) <= base.Ui32(int32(127)) {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v434 = v427 + v381
	v435 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))) = uint8(v435)
	if base.Ui32(v331) <= base.Ui32(int32(127)) {
		goto L155
	} else {
		goto L156
	}
L142:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1, 1))) = uint8(v386)
	v427 = v384
	goto L141
L143:
	;
	goto L144
L144:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v386) {
		v401 = int32(4)
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v403 = v401 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1, 1))) = uint8(v403)
	v405 = v384
	v407 = v401
	goto L151
L146:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v386) {
		v401 = int32(3)
		goto L145
	} else {
		goto L147
	}
L147:
	;
	if base.Ui32(v386) < base.Ui32(int32(256)) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v400 = int32(1)
	goto L150
L149:
	;
	v400 = int32(2)
	goto L150
L150:
	;
	v401 = v400
	goto L145
L151:
	;
	v413 = int32(255)
	v419 = int32(base.Ui32(v386) >> (uint(v407&v413<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v381)), 0, 1))) = uint8(v419)
	v421 = int32(1)
	v422 = v405 + v421
	v424 = v407 - v421
	if v424&v413 != 0 {
		v405 = v422
		v407 = v424
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v427 = v422
	goto L141
L153:
	;
	goto L152
L154:
	;
	if v331 != 0 {
		goto L167
	} else {
		goto L168
	}
L155:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 1, 1))) = uint8(v331)
	v481 = int32(2)
	goto L154
L156:
	;
	goto L157
L157:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v331) {
		v452 = int32(4)
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v454 = v452 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 1, 1))) = uint8(v454)
	v458 = v452
	v459 = int32(2)
	goto L164
L159:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v331) {
		v452 = int32(3)
		goto L158
	} else {
		goto L160
	}
L160:
	;
	if base.Ui32(v331) < base.Ui32(int32(256)) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v451 = int32(1)
	goto L163
L162:
	;
	v451 = int32(2)
	goto L163
L163:
	;
	v452 = v451
	goto L158
L164:
	;
	v465 = int32(255)
	v471 = int32(base.Ui32(v331) >> (uint(v458&v465<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459+v434)), 0, 1))) = uint8(v471)
	v473 = int32(1)
	v474 = v459 + v473
	v476 = v458 - v473
	if v476&v465 != 0 {
		v458 = v476
		v459 = v474
		goto L164
	} else {
		goto L166
	}
L165:
	;
	v481 = v474
	goto L154
L166:
	;
	goto L165
L167:
	;
	base.MemoryCopy(m, v481+v434, v374, v331)
	goto L169
L168:
	;
	goto L169
L169:
	;
	goto L113
L170:
	;
	if v312 != 0 {
		goto L179
	} else {
		goto L180
	}
L171:
	;
	if v507 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v511 = F_wolfSSL_Malloc(m, v312+int32(1))
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L17
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	F_wolfSSL_Free(m, v315)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L17
	} else {
		goto L178
	}
L175:
	;
	if v511 != 0 {
		goto L170
	} else {
		goto L176
	}
L176:
	;
	F_wolfSSL_Free(m, v507)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L17
	} else {
		goto L177
	}
L177:
	;
	goto L174
L178:
	;
	return int32(0)
L179:
	;
	base.MemoryCopy(m, v511, v315, v312)
	goto L181
L180:
	;
	goto L181
L181:
	;
	v522 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+v312)), 0, 1))) = uint8(v522)
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 16, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 12, 4))) = v511
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 8, 4))) = v312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 4, 4))) = v522
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4))) = v524
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v507
	F_wolfSSL_Free(m, v315)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L17
	} else {
		goto L182
	}
L182:
	;
	goto L47
L183:
	;
	return int32(0)
L184:
	;
	goto L185
L185:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 76, 4)))
	if v539 == int32(0) {
		goto L47
	} else {
		goto L186
	}
L186:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 64, 4)))
	if v542 == int32(0) {
		goto L47
	} else {
		goto L187
	}
L187:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v546 = F_AltNameNew(m, v545)
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L17
	} else {
		goto L188
	}
L188:
	;
	if v546 == int32(0) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	return int32(0)
L190:
	;
	goto L191
L191:
	;
	v554 = F_wolfSSL_Malloc(m, v542+int32(1))
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L17
	} else {
		goto L192
	}
L192:
	;
	if v554 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	F_wolfSSL_Free(m, v546)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L17
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	if v542 != 0 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	return int32(0)
L197:
	;
	base.MemoryCopy(m, v554, v539, v542)
	goto L199
L198:
	;
	goto L199
L199:
	;
	v564 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+v554)), 0, 1))) = uint8(v564)
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 16, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 12, 4))) = v554
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 8, 4))) = v542
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 4, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4))) = v566
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v546
	goto L47
L200:
	;
	goto L43
L201:
	;
	return int32(1)
L202:
	;
	goto L203
L203:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v608 == int32(2) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v611 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 2))) = uint16(v611)
	v613 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v616 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v623 = v613&int32(65487) | v616<<(uint(int32(5))%32)&int32(32) | int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v623)
	return int32(1)
L205:
	;
	goto L206
L206:
	;
	if v608 <= int32(0) {
		v725 = v4
		goto L1
	} else {
		goto L207
	}
L207:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v632 = F_ParseKeyUsageStr(m, v603, l0+int32(312), v631)
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L17
	} else {
		goto L208
	}
L208:
	;
	if v632 != 0 {
		v725 = v4
		goto L1
	} else {
		goto L209
	}
L209:
	;
	v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v637 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v644 = v634&int32(65487) | v637<<(uint(int32(5))%32)&int32(32) | int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v644)
	return int32(1)
L210:
	;
	return int32(1)
L211:
	;
	goto L212
L212:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v653 == int32(1) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 1))) = uint8(v656)
	v658 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v663 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v666 = v658<<(uint(int32(6))%32)&int32(64) | v663&int32(65471)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v666)
	return int32(1)
L214:
	;
	goto L215
L215:
	;
	if v653 <= int32(0) {
		v725 = v4
		goto L1
	} else {
		goto L216
	}
L216:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v675 = F_ParseExtKeyUsageStr(m, v648, l0+int32(340), v674)
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L17
	} else {
		goto L217
	}
L217:
	;
	if v675 != 0 {
		v725 = v4
		goto L1
	} else {
		goto L218
	}
L218:
	;
	v677 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v682 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v685 = v677<<(uint(int32(6))%32)&int32(64) | v682&int32(65471)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v685)
	return int32(1)
L219:
	;
	return int32(1)
L220:
	;
	goto L221
L221:
	;
	v693 = int32(1)
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))))
	v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 1))))
	v700 = v694&int32(254) | v697&v693
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))) = uint8(v700)
	v702 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v707 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v710 = v702<<(uint(int32(11))%32)&int32(2048) | v707&int32(-2049)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v710)
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 68, 4)))
	if v713 != 0 {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v714
	v718 = v710 | int32(4352)
	goto L224
L223:
	;
	v718 = v710
	goto L224
L224:
	;
	v720 = v718 | int32(1024)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v720)
	v725 = v693
	goto L1
}
func F_wolfSSL_X509_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	v6 = int32(-173)
	if l0 == int32(0) {
		v59 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v59
L2:
	;
	if l1 == int32(0) {
		v59 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = int32(-1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v12 == int32(0) {
		v59 = v11
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v15 == int32(0) {
		v59 = v11
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	if v18 == int32(0) {
		v59 = v11
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v21 == int32(0) {
		v59 = v11
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v24 != v25 {
		v59 = v11
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v28 = int32(0)
	if v24 == v28 {
		v53 = v28
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v53 != 0 {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	goto L9
L11:
	;
	v34 = v15
	v35 = v21
	v36 = v24
	goto L12
L12:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v40 == v41 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v53 = v40 - v41
	goto L10
L14:
	;
	v43 = int32(1)
	v48 = v36 - v43
	if v48 != 0 {
		v34 = v34 + v43
		v35 = v35 + v43
		v36 = v48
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
	v53 = v28
	goto L10
L18:
	;
	v56 = int32(-1)
	goto L20
L19:
	;
	v56 = v28
	goto L20
L20:
	;
	v59 = v56
	goto L1
}
func F_wolfSSL_X509_d2i_fp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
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
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v42 int32
	_ = v42
	v3 = int32(0)
	if l1 == v3 {
		v36 = v3
		if l0 == int32(0) {
			v42 = v36
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v36
			v42 = v36
		}
		return v42
	} else {
		v10 = F_fseek(m, l1, int32(0), int32(2))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 != 0 {
				v42 = v3
				return v42
			} else {
				v14 = F_ftell(m, l1)
				mBase = m.M
				v15 = int32(0)
				v17 = F_fseek(m, l1, v15, v15)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					if base.Ui32(int32(4194304)) < base.Ui32(v14) {
						v42 = v3
						return v42
					} else {
						if v17 != 0 {
							v42 = v3
							return v42
						} else {
							v21 = F_wolfSSL_Malloc(m, v14)
							mBase = m.M
							v22 = m.ExcPending
							if v22 != 0 {
								return int32(0)
							} else {
								if v21 == int32(0) {
									v36 = v3
									if l0 == int32(0) {
										v42 = v36
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v36
										v42 = v36
									}
									return v42
								} else {
									v26 = F_fread(m, v21, int32(1), v14, l1)
									mBase = m.M
									v27 = m.ExcPending
									if v27 != 0 {
										return int32(0)
									} else {
										if v26 == v14 {
											v29 = int32(0)
											v31 = F_wolfSSL_X509_d2i_ex(m, v29, v21, v14, v29)
											mBase = m.M
											v32 = m.ExcPending
											if v32 != 0 {
												return int32(0)
											} else {
												v33 = v31
												F_wolfSSL_Free(m, v21)
												mBase = m.M
												v35 = m.ExcPending
												if v35 != 0 {
													return int32(0)
												} else {
													v36 = v33
													if l0 == int32(0) {
														v42 = v36
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v36
														v42 = v36
													}
													return v42
												}
											}
										} else {
											v33 = v3
											F_wolfSSL_Free(m, v21)
											mBase = m.M
											v35 = m.ExcPending
											if v35 != 0 {
												return int32(0)
											} else {
												v36 = v33
												if l0 == int32(0) {
													v42 = v36
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v36
													v42 = v36
												}
												return v42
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
func F_wolfSSL_X509_digest(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 == v5 {
		v102 = v5
	} else {
		if l1 == int32(0) {
			v102 = v5
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v16 == int32(0) {
				v102 = v5
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v21 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v21
				if l2 == v21 {
					v102 = v5
				} else {
					if v20 == int32(0) {
						v102 = v5
					} else {
						v28 = v10 + int32(12)
						v30 = v10 + int32(8)
						v31 = int32(0)
						v33 = F_strlen(m, l1)
						mBase = m.M
						if base.Ui32(v33) < base.Ui32(int32(3)) {
							v88 = v31
						} else {
							v36 = int32(4)
							v38 = F_strcmp(m, int32(8799805), l1)
							mBase = m.M
							if v38 == int32(0) {
								v78 = v36
								if v28 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
								} else {
								}
								v80 = F_wc_HashGetDigestSize(m, v78)
								mBase = m.M
								if v30 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
								} else {
								}
								v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
							} else {
								v42 = F_strcmp(m, int32(8817347), l1)
								mBase = m.M
								if v42 == int32(0) {
									v78 = v36
									if v28 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
									} else {
									}
									v80 = F_wc_HashGetDigestSize(m, v78)
									mBase = m.M
									if v30 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
									} else {
									}
									v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
								} else {
									v46 = F_strcmp(m, int32(8813221), l1)
									mBase = m.M
									if v46 == int32(0) {
										v78 = int32(5)
										if v28 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
										} else {
										}
										v80 = F_wc_HashGetDigestSize(m, v78)
										mBase = m.M
										if v30 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
										} else {
										}
										v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
									} else {
										v51 = F_strcmp(m, int32(8810609), l1)
										mBase = m.M
										if v51 == int32(0) {
											v78 = int32(6)
											if v28 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
											} else {
											}
											v80 = F_wc_HashGetDigestSize(m, v78)
											mBase = m.M
											if v30 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
											} else {
											}
											v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
										} else {
											v56 = F_strcmp(m, int32(8812810), l1)
											mBase = m.M
											if v56 == int32(0) {
												v78 = int32(7)
												if v28 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
												} else {
												}
												v80 = F_wc_HashGetDigestSize(m, v78)
												mBase = m.M
												if v30 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
												} else {
												}
												v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
											} else {
												v61 = F_strcmp(m, int32(8816124), l1)
												mBase = m.M
												if v61 == int32(0) {
													v78 = int32(8)
													if v28 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
													} else {
													}
													v80 = F_wc_HashGetDigestSize(m, v78)
													mBase = m.M
													if v30 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
													} else {
													}
													v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
												} else {
													v66 = F_strcmp(m, int32(8813249), l1)
													mBase = m.M
													if v66 == int32(0) {
														v78 = int32(16)
														if v28 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
														} else {
														}
														v80 = F_wc_HashGetDigestSize(m, v78)
														mBase = m.M
														if v30 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
														} else {
														}
														v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
													} else {
														v71 = F_strcmp(m, int32(8810708), l1)
														mBase = m.M
														if v71 == int32(0) {
															v78 = int32(17)
															if v28 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
															} else {
															}
															v80 = F_wc_HashGetDigestSize(m, v78)
															mBase = m.M
															if v30 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
															} else {
															}
															v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
														} else {
															v76 = F_strcmp(m, int32(8811604), l1)
															mBase = m.M
															if v76 != 0 {
																v88 = v31
															} else {
																v78 = int32(3)
																if v28 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v78
																} else {
																}
																v80 = F_wc_HashGetDigestSize(m, v78)
																mBase = m.M
																if v30 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v80
																} else {
																}
																v88 = int32(base.Ui32(v80^int32(-1)) >> (uint(int32(31)) % 32))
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
						if v88 == int32(0) {
							v102 = v5
						} else {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v95 = F_wc_Hash_ex(m, v91, v20, v19, l2, v92, int32(0), int32(-2))
							mBase = m.M
							if v95 != 0 {
								v102 = v5
							} else {
								v96 = int32(1)
								if l3 == int32(0) {
									v102 = v96
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v92
									v102 = v96
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v102
}
func F_wolfSSL_X509_get0_subject_key_id(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	v2 = int32(0)
	v6, v6__h = 0x0, 0x0
	if l0 == v2 {
		v112 = v2
		return v112
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 1))))
		if v9&int32(128) == int32(0) {
			v112 = v2
			return v112
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			if v14 != 0 {
				v112 = v14
				return v112
			} else {
				v16 = F_wolfSSL_Malloc(m, int32(88))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					if v16 == int32(0) {
						v109 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
						v112 = v109
						return v112
					} else {
						base.MemoryFill(m, v16, int32(0), int32(88))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v16
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
						if v28 != 0 {
							v29 = v26
						} else {
							v29 = int32(1)
						}
						if v29 == int32(0) {
							v86 = v16
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
							if v89 <= int32(0) {
								F_wolfSSL_Free(m, v86)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									v109 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
									v112 = v109
									return v112
								}
							} else {
								v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
								if v92&int32(1) == int32(0) {
									F_wolfSSL_Free(m, v86)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										v109 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
										v112 = v109
										return v112
									}
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
									if v97 == int32(0) {
										F_wolfSSL_Free(m, v86)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											v109 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
											v112 = v109
											return v112
										}
									} else {
										F_wolfSSL_Free(m, v97)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v86)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												v109 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
												v112 = v109
												return v112
											}
										}
									}
								}
							}
						} else {
							if v28 < int32(0) {
								v34 = F_strlen(m, v26)
								mBase = m.M
								if v34 < int32(0) {
									v86 = v16
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
									if v89 <= int32(0) {
										F_wolfSSL_Free(m, v86)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											v109 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
											v112 = v109
											return v112
										}
									} else {
										v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
										if v92&int32(1) == int32(0) {
											F_wolfSSL_Free(m, v86)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												v109 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
												v112 = v109
												return v112
											}
										} else {
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
											if v97 == int32(0) {
												F_wolfSSL_Free(m, v86)
												mBase = m.M
												v104 = m.ExcPending
												if v104 != 0 {
													return int32(0)
												} else {
													v109 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
													v112 = v109
													return v112
												}
											} else {
												F_wolfSSL_Free(m, v97)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v86)
													mBase = m.M
													v104 = m.ExcPending
													if v104 != 0 {
														return int32(0)
													} else {
														v109 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
														v112 = v109
														return v112
													}
												}
											}
										}
									}
								} else {
									v37 = v34
									v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
									if v38&int32(1) != 0 {
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
										if v41 != 0 {
											F_wolfSSL_Free(m, v41)
											mBase = m.M
											v43 = m.ExcPending
											if v43 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = int32(0)
												if base.Ui32(int32(64)) <= base.Ui32(v37) {
													v51 = F_wolfSSL_Malloc(m, v37+int32(1))
													mBase = m.M
													v52 = m.ExcPending
													if v52 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v51
														if v51 == int32(0) {
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
															if v83 == int32(0) {
																v109 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																v112 = v109
																return v112
															} else {
																v86 = v83
																v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
																if v89 <= int32(0) {
																	F_wolfSSL_Free(m, v86)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v109 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																		v112 = v109
																		return v112
																	}
																} else {
																	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
																	if v92&int32(1) == int32(0) {
																		F_wolfSSL_Free(m, v86)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v109 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																			v112 = v109
																			return v112
																		}
																	} else {
																		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
																		if v97 == int32(0) {
																			F_wolfSSL_Free(m, v86)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v109 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																				v112 = v109
																				return v112
																			}
																		} else {
																			F_wolfSSL_Free(m, v97)
																			mBase = m.M
																			v101 = m.ExcPending
																			if v101 != 0 {
																				return int32(0)
																			} else {
																				F_wolfSSL_Free(m, v86)
																				mBase = m.M
																				v104 = m.ExcPending
																				if v104 != 0 {
																					return int32(0)
																				} else {
																					v109 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																					v112 = v109
																					return v112
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
															v72 = v51
															v73 = v56 | int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
															if v26 != 0 {
																if v37 != 0 {
																	base.MemoryCopy(m, v72, v26, v37)
																} else {
																}
																v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
																v78 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
															return v81
														}
													}
												} else {
													v59, v59__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v16, int32(48), v59, v59__h)
													base.Simd_p_v128_store(m, v16, int32(32), v6, v6__h)
													base.Simd_p_v128_store(m, v16, int32(16), v6, v6__h)
													base.Simd_p_v128_store(m, v16, int32(0), v6, v6__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v16
													v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
													v72 = v16
													v73 = v69 & int32(-2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
													if v26 != 0 {
														if v37 != 0 {
															base.MemoryCopy(m, v72, v26, v37)
														} else {
														}
														v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
														v78 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
													return v81
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = int32(0)
											if base.Ui32(int32(64)) <= base.Ui32(v37) {
												v51 = F_wolfSSL_Malloc(m, v37+int32(1))
												mBase = m.M
												v52 = m.ExcPending
												if v52 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v51
													if v51 == int32(0) {
														v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
														if v83 == int32(0) {
															v109 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
															v112 = v109
															return v112
														} else {
															v86 = v83
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
															if v89 <= int32(0) {
																F_wolfSSL_Free(m, v86)
																mBase = m.M
																v104 = m.ExcPending
																if v104 != 0 {
																	return int32(0)
																} else {
																	v109 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																	v112 = v109
																	return v112
																}
															} else {
																v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
																if v92&int32(1) == int32(0) {
																	F_wolfSSL_Free(m, v86)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v109 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																		v112 = v109
																		return v112
																	}
																} else {
																	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
																	if v97 == int32(0) {
																		F_wolfSSL_Free(m, v86)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v109 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																			v112 = v109
																			return v112
																		}
																	} else {
																		F_wolfSSL_Free(m, v97)
																		mBase = m.M
																		v101 = m.ExcPending
																		if v101 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_Free(m, v86)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v109 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																				v112 = v109
																				return v112
																			}
																		}
																	}
																}
															}
														}
													} else {
														v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
														v72 = v51
														v73 = v56 | int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
														if v26 != 0 {
															if v37 != 0 {
																base.MemoryCopy(m, v72, v26, v37)
															} else {
															}
															v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
															v78 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
														return v81
													}
												}
											} else {
												v59, v59__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v16, int32(48), v59, v59__h)
												base.Simd_p_v128_store(m, v16, int32(32), v6, v6__h)
												base.Simd_p_v128_store(m, v16, int32(16), v6, v6__h)
												base.Simd_p_v128_store(m, v16, int32(0), v6, v6__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v16
												v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
												v72 = v16
												v73 = v69 & int32(-2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
												if v26 != 0 {
													if v37 != 0 {
														base.MemoryCopy(m, v72, v26, v37)
													} else {
													}
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
													v78 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
												return v81
											}
										}
									} else {
										if base.Ui32(int32(64)) <= base.Ui32(v37) {
											v51 = F_wolfSSL_Malloc(m, v37+int32(1))
											mBase = m.M
											v52 = m.ExcPending
											if v52 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v51
												if v51 == int32(0) {
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
													if v83 == int32(0) {
														v109 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
														v112 = v109
														return v112
													} else {
														v86 = v83
														v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
														if v89 <= int32(0) {
															F_wolfSSL_Free(m, v86)
															mBase = m.M
															v104 = m.ExcPending
															if v104 != 0 {
																return int32(0)
															} else {
																v109 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																v112 = v109
																return v112
															}
														} else {
															v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
															if v92&int32(1) == int32(0) {
																F_wolfSSL_Free(m, v86)
																mBase = m.M
																v104 = m.ExcPending
																if v104 != 0 {
																	return int32(0)
																} else {
																	v109 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																	v112 = v109
																	return v112
																}
															} else {
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
																if v97 == int32(0) {
																	F_wolfSSL_Free(m, v86)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v109 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																		v112 = v109
																		return v112
																	}
																} else {
																	F_wolfSSL_Free(m, v97)
																	mBase = m.M
																	v101 = m.ExcPending
																	if v101 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_Free(m, v86)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v109 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																			v112 = v109
																			return v112
																		}
																	}
																}
															}
														}
													}
												} else {
													v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
													v72 = v51
													v73 = v56 | int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
													if v26 != 0 {
														if v37 != 0 {
															base.MemoryCopy(m, v72, v26, v37)
														} else {
														}
														v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
														v78 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
													return v81
												}
											}
										} else {
											v59, v59__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v16, int32(48), v59, v59__h)
											base.Simd_p_v128_store(m, v16, int32(32), v6, v6__h)
											base.Simd_p_v128_store(m, v16, int32(16), v6, v6__h)
											base.Simd_p_v128_store(m, v16, int32(0), v6, v6__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v16
											v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
											v72 = v16
											v73 = v69 & int32(-2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
											if v26 != 0 {
												if v37 != 0 {
													base.MemoryCopy(m, v72, v26, v37)
												} else {
												}
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
												v78 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
											return v81
										}
									}
								}
							} else {
								v37 = v28
								v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
								if v38&int32(1) != 0 {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
									if v41 != 0 {
										F_wolfSSL_Free(m, v41)
										mBase = m.M
										v43 = m.ExcPending
										if v43 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = int32(0)
											if base.Ui32(int32(64)) <= base.Ui32(v37) {
												v51 = F_wolfSSL_Malloc(m, v37+int32(1))
												mBase = m.M
												v52 = m.ExcPending
												if v52 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v51
													if v51 == int32(0) {
														v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
														if v83 == int32(0) {
															v109 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
															v112 = v109
															return v112
														} else {
															v86 = v83
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
															if v89 <= int32(0) {
																F_wolfSSL_Free(m, v86)
																mBase = m.M
																v104 = m.ExcPending
																if v104 != 0 {
																	return int32(0)
																} else {
																	v109 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																	v112 = v109
																	return v112
																}
															} else {
																v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
																if v92&int32(1) == int32(0) {
																	F_wolfSSL_Free(m, v86)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v109 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																		v112 = v109
																		return v112
																	}
																} else {
																	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
																	if v97 == int32(0) {
																		F_wolfSSL_Free(m, v86)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v109 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																			v112 = v109
																			return v112
																		}
																	} else {
																		F_wolfSSL_Free(m, v97)
																		mBase = m.M
																		v101 = m.ExcPending
																		if v101 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_Free(m, v86)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v109 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																				v112 = v109
																				return v112
																			}
																		}
																	}
																}
															}
														}
													} else {
														v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
														v72 = v51
														v73 = v56 | int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
														if v26 != 0 {
															if v37 != 0 {
																base.MemoryCopy(m, v72, v26, v37)
															} else {
															}
															v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
															v78 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
														return v81
													}
												}
											} else {
												v59, v59__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v16, int32(48), v59, v59__h)
												base.Simd_p_v128_store(m, v16, int32(32), v6, v6__h)
												base.Simd_p_v128_store(m, v16, int32(16), v6, v6__h)
												base.Simd_p_v128_store(m, v16, int32(0), v6, v6__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v16
												v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
												v72 = v16
												v73 = v69 & int32(-2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
												if v26 != 0 {
													if v37 != 0 {
														base.MemoryCopy(m, v72, v26, v37)
													} else {
													}
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
													v78 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
												return v81
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = int32(0)
										if base.Ui32(int32(64)) <= base.Ui32(v37) {
											v51 = F_wolfSSL_Malloc(m, v37+int32(1))
											mBase = m.M
											v52 = m.ExcPending
											if v52 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v51
												if v51 == int32(0) {
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
													if v83 == int32(0) {
														v109 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
														v112 = v109
														return v112
													} else {
														v86 = v83
														v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
														if v89 <= int32(0) {
															F_wolfSSL_Free(m, v86)
															mBase = m.M
															v104 = m.ExcPending
															if v104 != 0 {
																return int32(0)
															} else {
																v109 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																v112 = v109
																return v112
															}
														} else {
															v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
															if v92&int32(1) == int32(0) {
																F_wolfSSL_Free(m, v86)
																mBase = m.M
																v104 = m.ExcPending
																if v104 != 0 {
																	return int32(0)
																} else {
																	v109 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																	v112 = v109
																	return v112
																}
															} else {
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
																if v97 == int32(0) {
																	F_wolfSSL_Free(m, v86)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v109 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																		v112 = v109
																		return v112
																	}
																} else {
																	F_wolfSSL_Free(m, v97)
																	mBase = m.M
																	v101 = m.ExcPending
																	if v101 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_Free(m, v86)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v109 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																			v112 = v109
																			return v112
																		}
																	}
																}
															}
														}
													}
												} else {
													v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
													v72 = v51
													v73 = v56 | int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
													if v26 != 0 {
														if v37 != 0 {
															base.MemoryCopy(m, v72, v26, v37)
														} else {
														}
														v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
														v78 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
													return v81
												}
											}
										} else {
											v59, v59__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v16, int32(48), v59, v59__h)
											base.Simd_p_v128_store(m, v16, int32(32), v6, v6__h)
											base.Simd_p_v128_store(m, v16, int32(16), v6, v6__h)
											base.Simd_p_v128_store(m, v16, int32(0), v6, v6__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v16
											v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
											v72 = v16
											v73 = v69 & int32(-2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
											if v26 != 0 {
												if v37 != 0 {
													base.MemoryCopy(m, v72, v26, v37)
												} else {
												}
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
												v78 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
											return v81
										}
									}
								} else {
									if base.Ui32(int32(64)) <= base.Ui32(v37) {
										v51 = F_wolfSSL_Malloc(m, v37+int32(1))
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v51
											if v51 == int32(0) {
												v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
												if v83 == int32(0) {
													v109 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
													v112 = v109
													return v112
												} else {
													v86 = v83
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
													if v89 <= int32(0) {
														F_wolfSSL_Free(m, v86)
														mBase = m.M
														v104 = m.ExcPending
														if v104 != 0 {
															return int32(0)
														} else {
															v109 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
															v112 = v109
															return v112
														}
													} else {
														v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
														if v92&int32(1) == int32(0) {
															F_wolfSSL_Free(m, v86)
															mBase = m.M
															v104 = m.ExcPending
															if v104 != 0 {
																return int32(0)
															} else {
																v109 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																v112 = v109
																return v112
															}
														} else {
															v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
															if v97 == int32(0) {
																F_wolfSSL_Free(m, v86)
																mBase = m.M
																v104 = m.ExcPending
																if v104 != 0 {
																	return int32(0)
																} else {
																	v109 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																	v112 = v109
																	return v112
																}
															} else {
																F_wolfSSL_Free(m, v97)
																mBase = m.M
																v101 = m.ExcPending
																if v101 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v86)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v109 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v109
																		v112 = v109
																		return v112
																	}
																}
															}
														}
													}
												}
											} else {
												v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
												v72 = v51
												v73 = v56 | int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
												if v26 != 0 {
													if v37 != 0 {
														base.MemoryCopy(m, v72, v26, v37)
													} else {
													}
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
													v78 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
												return v81
											}
										}
									} else {
										v59, v59__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v16, int32(48), v59, v59__h)
										base.Simd_p_v128_store(m, v16, int32(32), v6, v6__h)
										base.Simd_p_v128_store(m, v16, int32(16), v6, v6__h)
										base.Simd_p_v128_store(m, v16, int32(0), v6, v6__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v16
										v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))))
										v72 = v16
										v73 = v69 & int32(-2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 1))) = uint8(v73)
										if v26 != 0 {
											if v37 != 0 {
												base.MemoryCopy(m, v72, v26, v37)
											} else {
											}
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
											v78 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v37
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
										return v81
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
func F_wolfSSL_X509_get_ext_d2i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177, v177__h uint64
	_, _ = v177, v177__h
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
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
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v461 int64
	_ = v461
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v480 int64
	_ = v480
	var v483, v483__h uint64
	_, _ = v483, v483__h
	var v486 int32
	_ = v486
	var v489 int64
	_ = v489
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v552 int32
	_ = v552
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v609 int32
	_ = v609
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v690 int32
	_ = v690
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v718 int64
	_ = v718
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v737 int64
	_ = v737
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v792 int32
	_ = v792
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v833 int32
	_ = v833
	var v838 int32
	_ = v838
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v900, v900__h uint64
	_, _ = v900, v900__h
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v929, v929__h uint64
	_, _ = v929, v929__h
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v976 int32
	_ = v976
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v987 int32
	_ = v987
	var v993 int32
	_ = v993
	var v1007 int32
	_ = v1007
	v9, v9__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v1007
L2:
	;
	v1007 = int32(0)
	goto L1
L3:
	;
	if l2 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(-1)
	goto L6
L5:
	;
	goto L6
L6:
	;
	if l1 <= int32(2145459625) {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 4, 4))) = v946
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v945)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 60, 4))) = v949
	v952 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L28
	} else {
		goto L319
	}
L8:
	;
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v868 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L9:
	;
	v855 = v542
	goto L283
L10:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v33, int32(0))
	mBase = m.M
	v853 = m.ExcPending
	if v853 != 0 {
		goto L28
	} else {
		goto L282
	}
L11:
	;
	if v816 == int32(0) {
		goto L10
	} else {
		goto L276
	}
L12:
	;
	v690 = int32(0)
	goto L246
L13:
	;
	v656 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	if v656&int32(16) == int32(0) {
		goto L2
	} else {
		goto L235
	}
L14:
	;
	v617 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	if int32(0) <= v617 {
		goto L2
	} else {
		goto L224
	}
L15:
	;
	v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	if v586&int32(4) == int32(0) {
		goto L2
	} else {
		goto L217
	}
L16:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v552) {
		goto L9
	} else {
		goto L207
	}
L17:
	;
	F_wolfSSL_GENERAL_NAME_type_free(m, v525)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L28
	} else {
		goto L203
	}
L18:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v502 = F_wolfSSL_ASN1_STRING_set(m, v499, v500, v501)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L28
	} else {
		goto L191
	}
L19:
	;
	if l1 <= int32(2145131945) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	if l1 <= int32(2146311593) {
		goto L47
	} else {
		goto L48
	}
L22:
	;
	if l1 == int32(67109166) {
		goto L15
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if l1 == int32(2145131946) {
		goto L14
	} else {
		goto L32
	}
L25:
	;
	if l1 != int32(2145000874) {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v28 == int32(0) {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v28
	v33 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	if v33 == int32(0) {
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v39, v39__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v33, int32(0), v39, v39__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 8))) = int64(12884901888)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v44 != 0 {
		goto L12
	} else {
		goto L31
	}
L31:
	;
	v815 = v28
	v816 = int32(1)
	v823 = int32(0)
	goto L11
L32:
	;
	if l1 != int32(2145394090) {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	if v51&int32(1) == int32(0) {
		goto L2
	} else {
		goto L34
	}
L34:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v56 == int32(0) {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	if l2 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v59 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(base.Ui32(v51)>>(uint(v59)%32)) & v59
	goto L38
L37:
	;
	goto L38
L38:
	;
	v65 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L28
	} else {
		goto L39
	}
L39:
	;
	if v65 == int32(0) {
		goto L2
	} else {
		goto L40
	}
L40:
	;
	v69, v69__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v65, int32(0), v69, v69__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 8))) = int64(64424509440)
	v74 = F_wolfSSL_GENERAL_NAME_new(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L28
	} else {
		goto L41
	}
L41:
	;
	if v74 == int32(0) {
		v542 = v65
		goto L16
	} else {
		goto L42
	}
L42:
	;
	v79 = F_wolfSSL_GENERAL_NAME_set_type(m, v74, int32(6))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L28
	} else {
		goto L43
	}
L43:
	;
	if v79 == int32(1) {
		goto L18
	} else {
		goto L44
	}
L44:
	;
	v523 = v65
	v524 = int32(0)
	v525 = v74
	goto L17
L45:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 354, 1))))
	if v164&int32(32) == int32(0) {
		goto L2
	} else {
		goto L68
	}
L46:
	;
	v141, v141__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v103, int32(16), v141, v141__h)
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 40, 4))) = v144
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v103, v144, v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 28, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4))) = v103
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 36, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4))) = v103
	if l2 == v144 {
		v1007 = v96
		goto L1
	} else {
		goto L67
	}
L47:
	;
	if l1 == int32(2145459626) {
		goto L8
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if l1 == int32(2146311594) {
		goto L45
	} else {
		goto L58
	}
L50:
	;
	if l1 != int32(2146180522) {
		goto L2
	} else {
		goto L51
	}
L51:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 354, 1))))
	if v90&int32(4) == int32(0) {
		goto L2
	} else {
		goto L52
	}
L52:
	;
	v96 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L28
	} else {
		goto L53
	}
L53:
	;
	if v96 == int32(0) {
		goto L2
	} else {
		goto L54
	}
L54:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8))) = int64(0)
	v103 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L28
	} else {
		goto L55
	}
L55:
	;
	if v103 != 0 {
		goto L46
	} else {
		goto L56
	}
L56:
	;
	F_wolfSSL_BASIC_CONSTRAINTS_free(m, v96)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L28
	} else {
		goto L57
	}
L57:
	;
	goto L2
L58:
	;
	if l1 == int32(2146442666) {
		goto L13
	} else {
		goto L59
	}
L59:
	;
	if l1 != int32(2146508202) {
		goto L2
	} else {
		goto L60
	}
L60:
	;
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	if v113&int32(128) == int32(0) {
		goto L2
	} else {
		goto L61
	}
L61:
	;
	if l2 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(base.Ui32(v113)>>(uint(int32(9))%32)) & int32(1)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v124 = F_wolfSSL_Malloc(m, int32(176))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L28
	} else {
		goto L65
	}
L65:
	;
	if v124 == int32(0) {
		goto L2
	} else {
		goto L66
	}
L66:
	;
	v129 = int32(176)
	base.MemoryFill(m, v124, int32(0), v129)
	v131 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 72, 1))) = uint8(v131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 168, 4))) = v124 + int32(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 48, 8))) = int64(27916311978)
	v943 = l0 + v129
	v944 = v124
	v945 = int32(336)
	goto L7
L67:
	;
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(base.Ui32(v158)>>(uint(int32(11))%32)) & int32(1)
	v1007 = v96
	goto L1
L68:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v169 == int32(0) {
		goto L2
	} else {
		goto L69
	}
L69:
	;
	v173 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L28
	} else {
		goto L70
	}
L70:
	;
	if v173 == int32(0) {
		goto L2
	} else {
		goto L71
	}
L71:
	;
	v177, v177__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v173, int32(0), v177, v177__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 16, 8))) = int64(4294967296)
	if l2 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	if v184 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v193 == int32(0) {
		v1007 = v173
		goto L1
	} else {
		goto L78
	}
L75:
	;
	v190 = int32(-2)
	goto L77
L76:
	;
	v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v190 = int32(base.Ui32(v185)>>(uint(int32(14))%32)) & int32(1)
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v190
	goto L74
L78:
	;
	v201 = v193
	goto L79
L79:
	;
	v208 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L28
	} else {
		goto L81
	}
L80:
	;
	v1007 = v173
	goto L1
L81:
	;
	if v208 == int32(0) {
		v542 = v173
		goto L16
	} else {
		goto L82
	}
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 8))) = int64(0)
	v215 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L28
	} else {
		goto L83
	}
L83:
	;
	if v215 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4))) = int32(0)
	F_wolfSSL_GENERAL_NAME_type_free(m, v208)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L28
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	base.MemoryFill(m, v215, int32(0), int32(88))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4))) = v215
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4)))
	switch v231 {
	case 0:
		goto L93
	default:
		goto L91
	case 4:
		goto L94
	case 7:
		goto L92
	}
L87:
	;
	F_wolfSSL_Free(m, v208)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L28
	} else {
		goto L88
	}
L88:
	;
	v542 = v173
	goto L16
L89:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	if v455 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 64, 4))) = v442
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 68, 4))) = v443
	goto L89
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v231
	v385 = int32(0)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
	if v388 != 0 {
		goto L151
	} else {
		goto L152
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = int32(7)
	v327 = int32(0)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
	if v330 != 0 {
		goto L127
	} else {
		goto L128
	}
L93:
	;
	v322 = F_wolfssl_dns_entry_othername_to_gn(m, v201, v208)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L28
	} else {
		goto L125
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = int32(4)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
	v237 = F_wolfSSL_Malloc(m, v234+int32(6))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L28
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v237
	if v237 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v523 = v173
	v524 = int32(0)
	v525 = v208
	goto L17
L97:
	;
	goto L98
L98:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
	v244 = int32(0)
	if v237 == v244 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
	if v306 != 0 {
		goto L119
	} else {
		goto L120
	}
L100:
	;
	v305 = v301 + int32(1)
	goto L99
L101:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v243) {
		v273 = int32(4)
		goto L107
	} else {
		goto L108
	}
L102:
	;
	v249 = int32(1)
	if base.Ui32(v243) < base.Ui32(int32(128)) {
		v301 = v249
		goto L100
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v252 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v252)
	v254 = int32(1)
	v256 = v237 + v254
	if base.Ui32(int32(127)) < base.Ui32(v243) {
		v260 = v254
		v261 = v256
		goto L101
	} else {
		goto L106
	}
L105:
	;
	v260 = v249
	v261 = v244
	goto L101
L106:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))) = uint8(v243)
	v301 = v254
	goto L100
L107:
	;
	if v237 != 0 {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v243) {
		v273 = int32(3)
		goto L107
	} else {
		goto L109
	}
L109:
	;
	if base.Ui32(v243) < base.Ui32(int32(256)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v272 = int32(1)
	goto L112
L111:
	;
	v272 = int32(2)
	goto L112
L112:
	;
	v273 = v272
	goto L107
L113:
	;
	v275 = v273 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))) = uint8(v275)
	v279 = v260
	v280 = v273
	goto L116
L114:
	;
	goto L115
L115:
	;
	v301 = v273 + int32(1)
	goto L100
L116:
	;
	v283 = int32(255)
	v289 = int32(base.Ui32(v243) >> (uint(v280&v283<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+v261)), 0, 1))) = uint8(v289)
	v291 = int32(1)
	v292 = v279 + v291
	v294 = v280 - v291
	if v294&v283 != 0 {
		v279 = v292
		v280 = v294
		goto L116
	} else {
		goto L118
	}
L117:
	;
	v301 = v292
	goto L100
L118:
	;
	goto L117
L119:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
	base.MemoryCopy(m, v305+v237, v308, v306)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v310 = int32(0)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
	v316 = F_wolfSSL_d2i_X509_NAME(m, v310, v14+int32(12), v314+v305)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L28
	} else {
		goto L122
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4))) = v316
	F_wolfSSL_Free(m, v237)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L28
	} else {
		goto L123
	}
L123:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	if v321 != 0 {
		goto L89
	} else {
		goto L124
	}
L124:
	;
	v523 = v173
	v524 = v310
	v525 = v208
	goto L17
L125:
	;
	if v322 != 0 {
		goto L89
	} else {
		goto L126
	}
L126:
	;
	v523 = v173
	v524 = int32(0)
	v525 = v208
	goto L17
L127:
	;
	v331 = v328
	goto L129
L128:
	;
	v331 = int32(1)
	goto L129
L129:
	;
	if v331 == int32(0) {
		v523 = v173
		v524 = v327
		v525 = v208
		goto L17
	} else {
		goto L130
	}
L130:
	;
	if int32(0) <= v330 {
		v339 = v330
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 84, 1))))
	if v340&int32(1) != 0 {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	v336 = F_strlen(m, v328)
	mBase = m.M
	if int32(0) <= v336 {
		v339 = v336
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v523 = v173
	v524 = v327
	v525 = v208
	goto L17
L134:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4)))
	if v343 != 0 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	goto L136
L136:
	;
	if base.Ui32(int32(64)) <= base.Ui32(v339) {
		goto L142
	} else {
		goto L143
	}
L137:
	;
	F_wolfSSL_Free(m, v343)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L28
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4))) = int32(0)
	goto L136
L140:
	;
	goto L139
L141:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 84, 1))) = uint8(v374)
	v376 = int32(4)
	if v328 == int32(0) {
		v442 = v339
		v443 = v376
		goto L90
	} else {
		goto L147
	}
L142:
	;
	v353 = F_wolfSSL_Malloc(m, v339+int32(1))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L28
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	base.Simd_p_v128_store(m, v215, int32(48), v9, v9__h)
	base.Simd_p_v128_store(m, v215, int32(32), v9, v9__h)
	base.Simd_p_v128_store(m, v215, int32(16), v9, v9__h)
	base.Simd_p_v128_store(m, v215, int32(0), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4))) = v215
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 84, 1))))
	v373 = v215
	v374 = v370 & int32(-2)
	goto L141
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4))) = v353
	if v353 == int32(0) {
		v523 = v173
		v524 = v327
		v525 = v208
		goto L17
	} else {
		goto L146
	}
L146:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 84, 1))))
	v373 = v353
	v374 = v358 | int32(1)
	goto L141
L147:
	;
	if v339 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	base.MemoryCopy(m, v373, v328, v339)
	goto L150
L149:
	;
	goto L150
L150:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4)))
	v382 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v339)), 0, 1))) = uint8(v382)
	v442 = v339
	v443 = v376
	goto L90
L151:
	;
	v389 = v386
	goto L153
L152:
	;
	v389 = int32(1)
	goto L153
L153:
	;
	if v389 == int32(0) {
		v523 = v173
		v524 = v385
		v525 = v208
		goto L17
	} else {
		goto L154
	}
L154:
	;
	if int32(0) <= v388 {
		v397 = v388
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 84, 1))))
	if v398&int32(1) != 0 {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	v394 = F_strlen(m, v386)
	mBase = m.M
	if int32(0) <= v394 {
		v397 = v394
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v523 = v173
	v524 = v385
	v525 = v208
	goto L17
L158:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4)))
	if v401 != 0 {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	goto L160
L160:
	;
	if base.Ui32(int32(64)) <= base.Ui32(v397) {
		goto L166
	} else {
		goto L167
	}
L161:
	;
	F_wolfSSL_Free(m, v401)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L28
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4))) = int32(0)
	goto L160
L164:
	;
	goto L163
L165:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 84, 1))) = uint8(v432)
	v434 = int32(22)
	if v386 == int32(0) {
		v442 = v397
		v443 = v434
		goto L90
	} else {
		goto L171
	}
L166:
	;
	v411 = F_wolfSSL_Malloc(m, v397+int32(1))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L28
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	base.Simd_p_v128_store(m, v215, int32(48), v9, v9__h)
	base.Simd_p_v128_store(m, v215, int32(32), v9, v9__h)
	base.Simd_p_v128_store(m, v215, int32(16), v9, v9__h)
	base.Simd_p_v128_store(m, v215, int32(0), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4))) = v215
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 84, 1))))
	v431 = v215
	v432 = v428 & int32(-2)
	goto L165
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4))) = v411
	if v411 == int32(0) {
		v523 = v173
		v524 = v385
		v525 = v208
		goto L17
	} else {
		goto L170
	}
L170:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 84, 1))))
	v431 = v411
	v432 = v416 | int32(1)
	goto L165
L171:
	;
	if v397 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	base.MemoryCopy(m, v431, v386, v397)
	goto L174
L173:
	;
	goto L174
L174:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 76, 4)))
	v440 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+v397)), 0, 1))) = uint8(v440)
	v442 = v397
	v443 = v434
	goto L90
L175:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 20, 4)))
	if v458 == int32(5) {
		goto L178
	} else {
		goto L179
	}
L176:
	;
	goto L177
L177:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
	v469 = int32(0)
	v471 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L28
	} else {
		goto L183
	}
L178:
	;
	v461 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 8))) = v461
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = int32(1)
	if v454 != 0 {
		v201 = v454
		goto L79
	} else {
		goto L181
	}
L179:
	;
	goto L180
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4))) = v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = int32(1)
	if v454 != 0 {
		v201 = v454
		goto L79
	} else {
		goto L182
	}
L181:
	;
	v1007 = v173
	goto L1
L182:
	;
	v1007 = v173
	goto L1
L183:
	;
	if v471 == int32(0) {
		v523 = v173
		v524 = v469
		v525 = v208
		goto L17
	} else {
		goto L184
	}
L184:
	;
	v475 = int32(0)
	base.Simd_p_v128_store(m, v471, v475, v9, v9__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 12, 4))) = v468
	v480 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 16, 8))) = v480
	base.Simd_p_fx0(m, v173, v471)
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 20, 4)))
	if v486 == int32(5) {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 16, 4))) = v471
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v493 + int32(1)
	if base.Ui32(int32(2147483646)) < base.Ui32(v493) {
		v523 = v173
		v524 = v469
		v525 = v208
		goto L17
	} else {
		goto L189
	}
L186:
	;
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 8))) = v489
	goto L185
L187:
	;
	goto L188
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4))) = v208
	goto L185
L189:
	;
	if v454 != 0 {
		v201 = v454
		goto L79
	} else {
		goto L190
	}
L190:
	;
	goto L80
L191:
	;
	if v502 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v523 = v65
	v524 = int32(0)
	v525 = v74
	goto L17
L193:
	;
	goto L194
L194:
	;
	v507 = F_wolfSSL_DIST_POINT_new(m)
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		goto L28
	} else {
		goto L195
	}
L195:
	;
	if v507 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v523 = v65
	v524 = int32(0)
	v525 = v74
	goto L17
L197:
	;
	goto L198
L198:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 4, 4)))
	v514 = F_wolfSSL_sk_X509_NAME_push(m, v513, v74)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L28
	} else {
		goto L199
	}
L199:
	;
	if v514 <= int32(0) {
		v523 = v65
		v524 = v507
		v525 = v74
		goto L17
	} else {
		goto L200
	}
L200:
	;
	v518 = F_wolfSSL_sk_X509_push(m, v65, v507)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L28
	} else {
		goto L201
	}
L201:
	;
	if int32(0) < v518 {
		v1007 = v65
		goto L1
	} else {
		goto L202
	}
L202:
	;
	v523 = v65
	v524 = v507
	v525 = v74
	goto L17
L203:
	;
	F_wolfSSL_Free(m, v525)
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L28
	} else {
		goto L204
	}
L204:
	;
	if v524 == int32(0) {
		v542 = v523
		goto L16
	} else {
		goto L205
	}
L205:
	;
	F_wolfSSL_DIST_POINT_free(m, v524)
	mBase = m.M
	v540 = m.ExcPending
	if v540 != 0 {
		goto L28
	} else {
		goto L206
	}
L206:
	;
	v542 = v523
	goto L16
L207:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v552)%32))&int32(1) == int32(0) {
		goto L9
	} else {
		goto L208
	}
L208:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v567 = v542
	goto L209
L209:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 16, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 20, 4)))
	if v578 != int32(5) {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	goto L2
L211:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 4, 4)))
	m.T0[v565].(func(*base.Module, int32))(m, v581)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L28
	} else {
		goto L214
	}
L212:
	;
	goto L213
L213:
	;
	F_wolfSSL_Free(m, v567)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L28
	} else {
		goto L215
	}
L214:
	;
	goto L213
L215:
	;
	if v577 != 0 {
		v567 = v577
		goto L209
	} else {
		goto L216
	}
L216:
	;
	goto L210
L217:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v591 == int32(0) {
		goto L2
	} else {
		goto L218
	}
L218:
	;
	if l2 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(base.Ui32(v586)>>(uint(int32(3))%32)) & int32(1)
	goto L221
L220:
	;
	goto L221
L221:
	;
	v600 = F_wolfSSL_Malloc(m, int32(176))
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L28
	} else {
		goto L222
	}
L222:
	;
	if v600 == int32(0) {
		goto L2
	} else {
		goto L223
	}
L223:
	;
	base.MemoryFill(m, v600, int32(0), int32(176))
	v609 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 72, 1))) = uint8(v609)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 168, 4))) = v600 + int32(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 48, 8))) = int64(25836912942)
	v943 = l0 + int32(196)
	v944 = v600
	v945 = int32(324)
	goto L7
L224:
	;
	v622 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L28
	} else {
		goto L225
	}
L225:
	;
	if v622 == int32(0) {
		v1007 = int32(0)
		goto L1
	} else {
		goto L226
	}
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 8))) = int64(0)
	if l2 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v630 & int32(1)
	goto L229
L228:
	;
	goto L229
L229:
	;
	v635 = F_wolfSSL_Malloc(m, int32(176))
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L28
	} else {
		goto L230
	}
L230:
	;
	if v635 == int32(0) {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	F_wolfSSL_AUTHORITY_KEYID_free(m, v622)
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L28
	} else {
		goto L234
	}
L232:
	;
	goto L233
L233:
	;
	base.MemoryFill(m, v635, int32(0), int32(176))
	v644 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 72, 1))) = uint8(v644)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 168, 4))) = v635 + int32(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 48, 8))) = int64(27914935722)
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 4, 4))) = v651
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 60, 4))) = v653
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 4, 4))) = v635
	v1007 = v622
	goto L1
L234:
	;
	goto L2
L235:
	;
	if l2 != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(base.Ui32(v656)>>(uint(int32(5))%32)) & int32(1)
	goto L238
L237:
	;
	goto L238
L238:
	;
	v666 = int32(0)
	v668 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L28
	} else {
		goto L239
	}
L239:
	;
	if v668 == int32(0) {
		v1007 = v666
		goto L1
	} else {
		goto L240
	}
L240:
	;
	base.MemoryFill(m, v668, int32(0), int32(88))
	v678 = F_wolfSSL_ASN1_STRING_set(m, v668, l0+int32(312), int32(2))
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L28
	} else {
		goto L241
	}
L241:
	;
	if v678 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	F_wolfSSL_ASN1_STRING_free(m, v668)
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L28
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 68, 4))) = int32(2146442666)
	v1007 = v668
	goto L1
L245:
	;
	v1007 = v666
	goto L1
L246:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v706 = F_wolfSSL_d2i_ASN1_OBJECT(m, int32(0), v14+int32(8), v701+(v702-v703))
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L28
	} else {
		goto L248
	}
L247:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v815 = v809
	v816 = base.B2i32(v805 == v806)
	v823 = base.B2i32(v690 != int32(0))
	goto L11
L248:
	;
	if v706 == int32(0) {
		goto L10
	} else {
		goto L249
	}
L249:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 48, 8))) = int64(27914804650)
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v712 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	v805 = v690 + int32(1)
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if base.Ui32(v805) < base.Ui32(v806) {
		v690 = v805
		goto L246
	} else {
		goto L275
	}
L251:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	if v715 == int32(5) {
		goto L255
	} else {
		goto L256
	}
L252:
	;
	goto L253
L253:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	v725 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L28
	} else {
		goto L258
	}
L254:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
	goto L250
L255:
	;
	v718 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 8))) = v718
	goto L254
L256:
	;
	goto L257
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v706
	goto L254
L258:
	;
	if v725 != 0 {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	base.Simd_p_v128_store(m, v725, int32(0), v9, v9__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 12, 4))) = v723
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 20, 4))) = v733
	if v733 == int32(5) {
		goto L263
	} else {
		goto L264
	}
L260:
	;
	goto L261
L261:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v706)
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L28
	} else {
		goto L274
	}
L262:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v740 + int32(1)
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	if v744 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L263:
	;
	v737 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 4, 8))) = v737
	goto L262
L264:
	;
	goto L265
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 4, 4))) = v706
	goto L262
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 4))) = v765
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 16, 4))) = v774
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 16, 4))) = v725
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if int32(0) < v777 {
		goto L250
	} else {
		goto L273
	}
L267:
	;
	v765 = v732
	v766 = v33
	goto L266
L268:
	;
	goto L269
L269:
	;
	v750 = v732
	v752 = v744
	goto L270
L270:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 4))) = v750
	v760 = v750 - int32(1)
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 16, 4)))
	if v761 != 0 {
		v750 = v760
		v752 = v761
		goto L270
	} else {
		goto L272
	}
L271:
	;
	v765 = v760
	v766 = v752
	goto L266
L272:
	;
	goto L271
L273:
	;
	goto L261
L274:
	;
	goto L10
L275:
	;
	goto L247
L276:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v826 != v815-v827 {
		goto L10
	} else {
		goto L277
	}
L277:
	;
	if l2 == int32(0) {
		v1007 = v33
		goto L1
	} else {
		goto L278
	}
L278:
	;
	if v823 != 0 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v838 = int32(-2)
	goto L281
L280:
	;
	v833 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v838 = int32(base.Ui32(v833)>>(uint(int32(6))%32)) & int32(1)
	goto L281
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v838
	v1007 = v33
	goto L1
L282:
	;
	goto L2
L283:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 16, 4)))
	F_wolfSSL_Free(m, v855)
	mBase = m.M
	v867 = m.ExcPending
	if v867 != 0 {
		goto L28
	} else {
		goto L285
	}
L284:
	;
	goto L2
L285:
	;
	if v865 != 0 {
		v855 = v865
		goto L283
	} else {
		goto L286
	}
L286:
	;
	goto L284
L287:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v871 == int32(0) {
		goto L2
	} else {
		goto L290
	}
L288:
	;
	goto L289
L289:
	;
	if l2 != 0 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	goto L289
L291:
	;
	v874 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v874 & int32(1)
	goto L293
L292:
	;
	goto L293
L293:
	;
	v878 = int32(0)
	v880 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v881 = m.ExcPending
	if v881 != 0 {
		goto L28
	} else {
		goto L294
	}
L294:
	;
	if v880 == int32(0) {
		v1007 = v878
		goto L1
	} else {
		goto L295
	}
L295:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 8))) = int64(0)
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v886 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v915 == int32(0) {
		goto L306
	} else {
		goto L307
	}
L297:
	;
	v890 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v891 = m.ExcPending
	if v891 != 0 {
		goto L28
	} else {
		goto L298
	}
L298:
	;
	if v890 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 4))) = int32(0)
	F_wolfSSL_NAME_CONSTRAINTS_free(m, v880)
	mBase = m.M
	v897 = m.ExcPending
	if v897 != 0 {
		goto L28
	} else {
		goto L302
	}
L300:
	;
	goto L301
L301:
	;
	v898 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 16, 4))) = v898
	v900, v900__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v890, v898, v900, v900__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 4))) = v890
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 20, 4))) = int32(19)
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 4)))
	v908 = F_ConvertBaseEntryToSubtreeStack(m, v906, v907)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L28
	} else {
		goto L303
	}
L302:
	;
	v1007 = v878
	goto L1
L303:
	;
	if v908 == int32(0) {
		goto L296
	} else {
		goto L304
	}
L304:
	;
	F_wolfSSL_NAME_CONSTRAINTS_free(m, v880)
	mBase = m.M
	v913 = m.ExcPending
	if v913 != 0 {
		goto L28
	} else {
		goto L305
	}
L305:
	;
	v1007 = v878
	goto L1
L306:
	;
	v1007 = v880
	goto L1
L307:
	;
	goto L308
L308:
	;
	v919 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v920 = m.ExcPending
	if v920 != 0 {
		goto L28
	} else {
		goto L309
	}
L309:
	;
	if v919 == int32(0) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 4, 4))) = int32(0)
	F_wolfSSL_NAME_CONSTRAINTS_free(m, v880)
	mBase = m.M
	v926 = m.ExcPending
	if v926 != 0 {
		goto L28
	} else {
		goto L313
	}
L311:
	;
	goto L312
L312:
	;
	v927 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 16, 4))) = v927
	v929, v929__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v919, v927, v929, v929__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 4, 4))) = v919
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 20, 4))) = int32(19)
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 4, 4)))
	v937 = F_ConvertBaseEntryToSubtreeStack(m, v935, v936)
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L28
	} else {
		goto L314
	}
L313:
	;
	v1007 = v878
	goto L1
L314:
	;
	if v937 == int32(0) {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v1007 = v880
	goto L1
L316:
	;
	goto L317
L317:
	;
	F_wolfSSL_NAME_CONSTRAINTS_free(m, v880)
	mBase = m.M
	v942 = m.ExcPending
	if v942 != 0 {
		goto L28
	} else {
		goto L318
	}
L318:
	;
	v1007 = v878
	goto L1
L319:
	;
	if v952 != 0 {
		goto L320
	} else {
		goto L321
	}
L320:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 8, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 16, 8))) = int64(12884901888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 4, 4))) = v944
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 0, 4))) = int32(1)
	v1007 = v952
	goto L1
L321:
	;
	goto L322
L322:
	;
	v961 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 72, 1))))
	if v961&int32(2) != 0 {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 4, 4)))
	if v964 != 0 {
		goto L326
	} else {
		goto L327
	}
L324:
	;
	goto L325
L325:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 68, 4)))
	if v970 != 0 {
		goto L330
	} else {
		goto L331
	}
L326:
	;
	F_wolfSSL_Free(m, v964)
	mBase = m.M
	v966 = m.ExcPending
	if v966 != 0 {
		goto L28
	} else {
		goto L329
	}
L327:
	;
	goto L328
L328:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 4, 4))) = int32(0)
	goto L325
L329:
	;
	goto L328
L330:
	;
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 32, 1))))
	if v971&int32(1) == int32(0) {
		goto L333
	} else {
		goto L334
	}
L331:
	;
	goto L332
L332:
	;
	v987 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 72, 1))))
	if v987&int32(1) == int32(0) {
		goto L2
	} else {
		goto L338
	}
L333:
	;
	F_wolfSSL_Free(m, v970)
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L28
	} else {
		goto L337
	}
L334:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 24, 4)))
	if v976 == int32(0) {
		goto L333
	} else {
		goto L335
	}
L335:
	;
	F_wolfSSL_Free(m, v976)
	mBase = m.M
	v980 = m.ExcPending
	if v980 != 0 {
		goto L28
	} else {
		goto L336
	}
L336:
	;
	goto L333
L337:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 68, 4))) = int32(0)
	goto L332
L338:
	;
	F_wolfSSL_Free(m, v944)
	mBase = m.M
	v993 = m.ExcPending
	if v993 != 0 {
		goto L28
	} else {
		goto L339
	}
L339:
	;
	goto L2
}
func F_wolfSSL_X509_get_extension_flags(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
		v11 = int32(base.Ui32(v7)>>(uint(int32(3))%32)) & int32(2)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		if v14 != 0 {
			v15 = v11 | int32(4)
		} else {
			v15 = v11
		}
		return v15
	}
}
func F_wolfSSL_X509_get_notBefore(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 + int32(24)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfSSL_X509_get_pubkey_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		return v6
	}
}
func F_wolfSSL_X509_get_signature_nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	if l0 == int32(0) {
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v7 <= int32(1296794134) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	return v84
L5:
	;
	v50 = int32(0)
	goto L31
L6:
	;
	return int32(912)
L7:
	;
	return int32(796)
L8:
	;
	return int32(795)
L9:
	;
	return int32(793)
L10:
	;
	return int32(416)
L11:
	;
	return int32(670)
L12:
	;
	return int32(669)
L13:
	;
	return int32(668)
L14:
	;
	return int32(671)
L15:
	;
	return int32(65)
L16:
	;
	return int32(99)
L17:
	;
	goto L5
L18:
	;
	if v7 == int32(826901015) {
		goto L10
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	switch v7 - int32(2025223200) {
	case 0:
		v84 = int32(9)
		goto L4
	case 1, 2, 3, 4, 5, 10, 11, 13:
		goto L17
	case 6:
		goto L16
	case 7:
		goto L15
	case 8:
		goto L6
	case 9:
		goto L13
	case 12:
		goto L14
	case 14:
		goto L12
	case 15:
		goto L11
	default:
		goto L24
	}
L21:
	;
	if v7 == int32(1246462487) {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	if v7 != int32(1280016919) {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	return int32(794)
L24:
	;
	if v7 == int32(1296794135) {
		goto L8
	} else {
		goto L25
	}
L25:
	;
	if v7 == int32(1330348567) {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	goto L17
L27:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v84 = v82
	goto L4
L28:
	;
	v81 = v50 + int32(18527236)
	goto L27
L29:
	;
	v81 = v50 + int32(18527256)
	goto L27
L30:
	;
	v81 = v50 + int32(18527276)
	goto L27
L31:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18527220))), 0, 4)))
	if v7 != v53 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v81 = v50 + int32(18527216)
	goto L27
L33:
	;
	if v50 == int32(2160) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	return int32(-1)
L37:
	;
	goto L38
L38:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18527240))), 0, 4)))
	if v61 == v7 {
		goto L28
	} else {
		goto L39
	}
L39:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18527260))), 0, 4)))
	if v65 == v7 {
		goto L29
	} else {
		goto L40
	}
L40:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18527280))), 0, 4)))
	if v69 == v7 {
		goto L30
	} else {
		goto L41
	}
L41:
	;
	v50 = v50 + int32(80)
	goto L31
}
func F_wolfSSL_X509_load_certificate_file(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(1024)
	m.G0 = v10
	if l0 == v3 {
		v69 = v3
		m.G0 = v10 + int32(1024)
		return v69
	} else {
		if base.Ui32(l1-int32(3)) < base.Ui32(int32(-2)) {
			v69 = v3
			m.G0 = v10 + int32(1024)
			return v69
		} else {
			v19 = F_fopen(m, l0, int32(8707508))
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v19 == int32(0) {
					v69 = v3
					m.G0 = v10 + int32(1024)
					return v69
				} else {
					v27 = F_fseek(m, v19, int32(0), int32(2))
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						if v27 != 0 {
							v29 = F_fclose(m, v19)
							v30 = m.ExcPending
							if v30 != 0 {
								return int32(0)
							} else {
								v69 = v3
								m.G0 = v10 + int32(1024)
								return v69
							}
						} else {
							v31 = F_ftell(m, v19)
							v32 = int32(0)
							v34 = F_fseek(m, v19, v32, v32)
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								if v34 != 0 {
									v36 = F_fclose(m, v19)
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										v69 = v3
										m.G0 = v10 + int32(1024)
										return v69
									}
								} else {
									if base.Ui32(int32(4194305)) <= base.Ui32(v31) {
										v40 = F_fclose(m, v19)
										v41 = m.ExcPending
										if v41 != 0 {
											return int32(0)
										} else {
											v69 = v3
											m.G0 = v10 + int32(1024)
											return v69
										}
									} else {
										if base.Ui32(v31) < base.Ui32(int32(1025)) {
											v48 = v10
											v50 = F_fread(m, v48, int32(1), v31, v19)
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												v52 = F_fclose(m, v19)
												v53 = m.ExcPending
												if v53 != 0 {
													return int32(0)
												} else {
													if v31 != v50 {
														if base.Ui32(int32(1025)) <= base.Ui32(v31) {
															v64 = v3
															F_wolfSSL_Free(m, v48)
															v66 = m.ExcPending
															if v66 != 0 {
																return int32(0)
															} else {
																v69 = v64
																m.G0 = v10 + int32(1024)
																return v69
															}
														} else {
															v69 = v3
															m.G0 = v10 + int32(1024)
															return v69
														}
													} else {
														v57 = int32(0)
														v60 = F_loadX509orX509REQFromBuffer(m, v48, v31, l1, v57, v57, v57)
														v61 = m.ExcPending
														if v61 != 0 {
															return int32(0)
														} else {
															if base.Ui32(v31) < base.Ui32(int32(1025)) {
																v69 = v60
																m.G0 = v10 + int32(1024)
																return v69
															} else {
																v64 = v60
																F_wolfSSL_Free(m, v48)
																v66 = m.ExcPending
																if v66 != 0 {
																	return int32(0)
																} else {
																	v69 = v64
																	m.G0 = v10 + int32(1024)
																	return v69
																}
															}
														}
													}
												}
											}
										} else {
											v44 = F_wolfSSL_Malloc(m, v31)
											v45 = m.ExcPending
											if v45 != 0 {
												return int32(0)
											} else {
												if v44 != 0 {
													v48 = v44
													v50 = F_fread(m, v48, int32(1), v31, v19)
													v51 = m.ExcPending
													if v51 != 0 {
														return int32(0)
													} else {
														v52 = F_fclose(m, v19)
														v53 = m.ExcPending
														if v53 != 0 {
															return int32(0)
														} else {
															if v31 != v50 {
																if base.Ui32(int32(1025)) <= base.Ui32(v31) {
																	v64 = v3
																	F_wolfSSL_Free(m, v48)
																	v66 = m.ExcPending
																	if v66 != 0 {
																		return int32(0)
																	} else {
																		v69 = v64
																		m.G0 = v10 + int32(1024)
																		return v69
																	}
																} else {
																	v69 = v3
																	m.G0 = v10 + int32(1024)
																	return v69
																}
															} else {
																v57 = int32(0)
																v60 = F_loadX509orX509REQFromBuffer(m, v48, v31, l1, v57, v57, v57)
																v61 = m.ExcPending
																if v61 != 0 {
																	return int32(0)
																} else {
																	if base.Ui32(v31) < base.Ui32(int32(1025)) {
																		v69 = v60
																		m.G0 = v10 + int32(1024)
																		return v69
																	} else {
																		v64 = v60
																		F_wolfSSL_Free(m, v48)
																		v66 = m.ExcPending
																		if v66 != 0 {
																			return int32(0)
																		} else {
																			v69 = v64
																			m.G0 = v10 + int32(1024)
																			return v69
																		}
																	}
																}
															}
														}
													}
												} else {
													v46 = F_fclose(m, v19)
													v47 = m.ExcPending
													if v47 != 0 {
														return int32(0)
													} else {
														v69 = v3
														m.G0 = v10 + int32(1024)
														return v69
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
func F_wolfSSL_X509_set_subject_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	v3 = int32(0)
	if l0 == v3 {
		v37 = v3
		return v37
	} else {
		if l1 == int32(0) {
			v37 = v3
			return v37
		} else {
			v9 = l0 + int32(2044)
			F_FreeX509Name(m, v9)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				if v9 != 0 {
					v18 = int32(0)
					base.MemoryFill(m, l0+int32(2052), v18, int32(1280))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1288, 4))) = v15
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0 + int32(2056)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v18
				} else {
				}
				v27 = F_wolfSSL_X509_NAME_copy(m, l1, v9)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if v27 != int32(1) {
						F_FreeX509Name(m, v9)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2960, 4))) = l0
						v37 = int32(1)
						return v37
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_sign_ctx(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v3 = int32(0)
	if l0 == v3 {
		v36 = v3
		return v36
	} else {
		if l1 == int32(0) {
			v36 = v3
			return v36
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4)))
			if v9 == int32(0) {
				v36 = v3
				return v36
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				if v12 == int32(0) {
					v36 = v3
					return v36
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 560, 4)))
					if v17 != 0 {
						v30 = int32(8796163)
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
						v21 = v19 - int32(3)
						if base.Ui32(int32(14)) < base.Ui32(v21) {
							v30 = int32(0)
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21<<(uint(int32(2))%32)+int32(18534248))), 0, 4)))
							v30 = v28
						}
					}
					v31 = F_wolfSSL_X509_sign(m, l0, v12, v30)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v36 = v31
						return v36
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_time_adj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	if l2 != 0 {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v16 = v10
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v16 + base.I64_extend_i32_s(l1)
		v25 = F_GetFormattedTime(m, v8+int32(8), v8+int32(16), int32(25))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 <= int32(0) {
				v74 = int32(0)
				m.G0 = v8 + int32(48)
				return v74
			} else {
				if l0 != 0 {
					v42 = l0
					v45 = F_strlen(m, v8+int32(16))
					mBase = m.M
					if v42 == int32(0) {
						if l0 == v42 {
							v74 = v42
							m.G0 = v8 + int32(48)
							return v74
						} else {
							if v45 < int32(32) {
								v74 = v42
								m.G0 = v8 + int32(48)
								return v74
							} else {
								if v42 == int32(0) {
									v74 = int32(0)
									m.G0 = v8 + int32(48)
									return v74
								} else {
									F_wolfSSL_Free(m, v42)
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										return int32(0)
									} else {
										v74 = int32(0)
										m.G0 = v8 + int32(48)
										return v74
									}
								}
							}
						}
					} else {
						if int32(31) < v45 {
							if l0 == v42 {
								v74 = v42
								m.G0 = v8 + int32(48)
								return v74
							} else {
								if v45 < int32(32) {
									v74 = v42
									m.G0 = v8 + int32(48)
									return v74
								} else {
									if v42 == int32(0) {
										v74 = int32(0)
										m.G0 = v8 + int32(48)
										return v74
									} else {
										F_wolfSSL_Free(m, v42)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											v74 = int32(0)
											m.G0 = v8 + int32(48)
											return v74
										}
									}
								}
							}
						} else {
							v51 = v45 + int32(1)
							if v51 != 0 {
								base.MemoryCopy(m, v42, v8+int32(16), v51)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v45
							if v51 == int32(14) {
								v60 = int32(23)
							} else {
								v60 = int32(24)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v60
							v74 = v42
							m.G0 = v8 + int32(48)
							return v74
						}
					}
				} else {
					v30 = F_wolfSSL_Malloc(m, int32(40))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						if v30 == int32(0) {
							v42 = int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 8))) = int64(0)
							v37, v37__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v30, int32(16), v37, v37__h)
							base.Simd_p_v128_store(m, v30, int32(0), v5, v5__h)
							v42 = v30
						}
						v45 = F_strlen(m, v8+int32(16))
						mBase = m.M
						if v42 == int32(0) {
							if l0 == v42 {
								v74 = v42
								m.G0 = v8 + int32(48)
								return v74
							} else {
								if v45 < int32(32) {
									v74 = v42
									m.G0 = v8 + int32(48)
									return v74
								} else {
									if v42 == int32(0) {
										v74 = int32(0)
										m.G0 = v8 + int32(48)
										return v74
									} else {
										F_wolfSSL_Free(m, v42)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											v74 = int32(0)
											m.G0 = v8 + int32(48)
											return v74
										}
									}
								}
							}
						} else {
							if int32(31) < v45 {
								if l0 == v42 {
									v74 = v42
									m.G0 = v8 + int32(48)
									return v74
								} else {
									if v45 < int32(32) {
										v74 = v42
										m.G0 = v8 + int32(48)
										return v74
									} else {
										if v42 == int32(0) {
											v74 = int32(0)
											m.G0 = v8 + int32(48)
											return v74
										} else {
											F_wolfSSL_Free(m, v42)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
												return int32(0)
											} else {
												v74 = int32(0)
												m.G0 = v8 + int32(48)
												return v74
											}
										}
									}
								}
							} else {
								v51 = v45 + int32(1)
								if v51 != 0 {
									base.MemoryCopy(m, v42, v8+int32(16), v51)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v45
								if v51 == int32(14) {
									v60 = int32(23)
								} else {
									v60 = int32(24)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v60
								v74 = v42
								m.G0 = v8 + int32(48)
								return v74
							}
						}
					}
				}
			}
		}
	} else {
		v12 = F_wc_Time(m, int32(0))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = v12
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v16 + base.I64_extend_i32_s(l1)
			v25 = F_GetFormattedTime(m, v8+int32(8), v8+int32(16), int32(25))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				if v25 <= int32(0) {
					v74 = int32(0)
					m.G0 = v8 + int32(48)
					return v74
				} else {
					if l0 != 0 {
						v42 = l0
						v45 = F_strlen(m, v8+int32(16))
						mBase = m.M
						if v42 == int32(0) {
							if l0 == v42 {
								v74 = v42
								m.G0 = v8 + int32(48)
								return v74
							} else {
								if v45 < int32(32) {
									v74 = v42
									m.G0 = v8 + int32(48)
									return v74
								} else {
									if v42 == int32(0) {
										v74 = int32(0)
										m.G0 = v8 + int32(48)
										return v74
									} else {
										F_wolfSSL_Free(m, v42)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											v74 = int32(0)
											m.G0 = v8 + int32(48)
											return v74
										}
									}
								}
							}
						} else {
							if int32(31) < v45 {
								if l0 == v42 {
									v74 = v42
									m.G0 = v8 + int32(48)
									return v74
								} else {
									if v45 < int32(32) {
										v74 = v42
										m.G0 = v8 + int32(48)
										return v74
									} else {
										if v42 == int32(0) {
											v74 = int32(0)
											m.G0 = v8 + int32(48)
											return v74
										} else {
											F_wolfSSL_Free(m, v42)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
												return int32(0)
											} else {
												v74 = int32(0)
												m.G0 = v8 + int32(48)
												return v74
											}
										}
									}
								}
							} else {
								v51 = v45 + int32(1)
								if v51 != 0 {
									base.MemoryCopy(m, v42, v8+int32(16), v51)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v45
								if v51 == int32(14) {
									v60 = int32(23)
								} else {
									v60 = int32(24)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v60
								v74 = v42
								m.G0 = v8 + int32(48)
								return v74
							}
						}
					} else {
						v30 = F_wolfSSL_Malloc(m, int32(40))
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							if v30 == int32(0) {
								v42 = int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 8))) = int64(0)
								v37, v37__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v30, int32(16), v37, v37__h)
								base.Simd_p_v128_store(m, v30, int32(0), v5, v5__h)
								v42 = v30
							}
							v45 = F_strlen(m, v8+int32(16))
							mBase = m.M
							if v42 == int32(0) {
								if l0 == v42 {
									v74 = v42
									m.G0 = v8 + int32(48)
									return v74
								} else {
									if v45 < int32(32) {
										v74 = v42
										m.G0 = v8 + int32(48)
										return v74
									} else {
										if v42 == int32(0) {
											v74 = int32(0)
											m.G0 = v8 + int32(48)
											return v74
										} else {
											F_wolfSSL_Free(m, v42)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
												return int32(0)
											} else {
												v74 = int32(0)
												m.G0 = v8 + int32(48)
												return v74
											}
										}
									}
								}
							} else {
								if int32(31) < v45 {
									if l0 == v42 {
										v74 = v42
										m.G0 = v8 + int32(48)
										return v74
									} else {
										if v45 < int32(32) {
											v74 = v42
											m.G0 = v8 + int32(48)
											return v74
										} else {
											if v42 == int32(0) {
												v74 = int32(0)
												m.G0 = v8 + int32(48)
												return v74
											} else {
												F_wolfSSL_Free(m, v42)
												mBase = m.M
												v68 = m.ExcPending
												if v68 != 0 {
													return int32(0)
												} else {
													v74 = int32(0)
													m.G0 = v8 + int32(48)
													return v74
												}
											}
										}
									}
								} else {
									v51 = v45 + int32(1)
									if v51 != 0 {
										base.MemoryCopy(m, v42, v8+int32(16), v51)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v45
									if v51 == int32(14) {
										v60 = int32(23)
									} else {
										v60 = int32(24)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v60
									v74 = v42
									m.G0 = v8 + int32(48)
									return v74
								}
							}
						}
					}
				}
			}
		}
	}
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z19alter_stats_rebuildP12dict_table_tP5trx_tb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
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
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v10 == int32(0) {
		m.G0 = v8 + int32(16)
		return
	} else {
		v14 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
		if v14&int32(2) == int32(0) {
			if v14&int32(4) != 0 {
				m.G0 = v8 + int32(16)
				return
			} else {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744924, 0, 1))))
				if v22 == int32(0) {
					m.G0 = v8 + int32(16)
					return
				} else {
					if l2 != 0 {
						v25 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
						v27 = F_strstr(m, v25, int32(8573955))
						mBase = m.M
						if v27 == int32(0) {
							m.G0 = v8 + int32(16)
							return
						} else {
							v30 = F__Z35dict_stats_persistent_storage_checkb(m)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return
							} else {
								if v30 != 0 {
									m.G0 = v8 + int32(16)
									return
								} else {
									v32 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, l1, l0)
									mBase = m.M
									v33 = m.ExcPending
									if v33 != 0 {
										return
									} else {
										if v32 == int32(0) {
											m.G0 = v8 + int32(16)
											return
										} else {
											v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
											v37 = F__Z9ut_strerr7dberr_t(m, v32)
											mBase = m.M
											v38 = m.ExcPending
											if v38 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v50 = m.ExcPending
												if v50 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v37
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v36, int32(1), int32(1088), int32(8516240), v8)
												mBase = m.M
												v44 = m.ExcPending
												if v44 != 0 {
													m.ExcPending = 0
													m.G0 = v8
													F__ZSt9terminatev(m)
													mBase = m.M
													v50 = m.ExcPending
													if v50 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v8 + int32(16)
													return
												}
											}
										}
									}
								}
							}
						}
					} else {
						v30 = F__Z35dict_stats_persistent_storage_checkb(m)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return
						} else {
							if v30 != 0 {
								m.G0 = v8 + int32(16)
								return
							} else {
								v32 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, l1, l0)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return
								} else {
									if v32 == int32(0) {
										m.G0 = v8 + int32(16)
										return
									} else {
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
										v37 = F__Z9ut_strerr7dberr_t(m, v32)
										mBase = m.M
										v38 = m.ExcPending
										if v38 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v37
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v36, int32(1), int32(1088), int32(8516240), v8)
											mBase = m.M
											v44 = m.ExcPending
											if v44 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v50 = m.ExcPending
												if v50 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v8 + int32(16)
												return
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
			if l2 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
				v27 = F_strstr(m, v25, int32(8573955))
				mBase = m.M
				if v27 == int32(0) {
					m.G0 = v8 + int32(16)
					return
				} else {
					v30 = F__Z35dict_stats_persistent_storage_checkb(m)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						if v30 != 0 {
							m.G0 = v8 + int32(16)
							return
						} else {
							v32 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, l1, l0)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return
							} else {
								if v32 == int32(0) {
									m.G0 = v8 + int32(16)
									return
								} else {
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
									v37 = F__Z9ut_strerr7dberr_t(m, v32)
									mBase = m.M
									v38 = m.ExcPending
									if v38 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v37
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v36, int32(1), int32(1088), int32(8516240), v8)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v8 + int32(16)
											return
										}
									}
								}
							}
						}
					}
				}
			} else {
				v30 = F__Z35dict_stats_persistent_storage_checkb(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					if v30 != 0 {
						m.G0 = v8 + int32(16)
						return
					} else {
						v32 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, l1, l0)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return
						} else {
							if v32 == int32(0) {
								m.G0 = v8 + int32(16)
								return
							} else {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
								v37 = F__Z9ut_strerr7dberr_t(m, v32)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v37
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v36, int32(1), int32(1088), int32(8516240), v8)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v8 + int32(16)
										return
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
func F__Z19compute_window_funcP3THDR4ListI16Item_window_funcERS1_I14Cursor_managerEP5TABLEP9SORT_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v227 int32
	_ = v227
	var v232 int64
	_ = v232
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
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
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
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v544 int32
	_ = v544
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v624 int64
	_ = v624
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v701 int32
	_ = v701
	var v702 int64
	_ = v702
	var v708 int32
	_ = v708
	var v716 int32
	_ = v716
	var v726 int32
	_ = v726
	var v736 int32
	_ = v736
	var v742 int32
	_ = v742
	v6 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(112)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4))) = v6
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+16)) = v6
	goto L2
L1:
	;
	goto L173
L2:
	;
	v24 = m.G1
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(372))), 0, 4)))
	goto L5
L4:
	;
	v701 = int32(m.ExcTag)
	v702 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	goto L167
L5:
	;
	v28 = int32(1)
	v31 = int32(0)
	v35 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v18+int32(16), v27, l3, v31, l4, v31, v28, v31)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v35 != 0 {
		v726 = v28
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v44 = l2
	goto L8
L8:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	if v53 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+4)) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+12)) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8)) = v18 + int32(4)
	v98 = l1
	goto L17
L10:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v59 = v54
	goto L13
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if v70 == int32(0) {
		v44 = v52
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	m.T0[v76].(func(*base.Module, int32, int32))(m, v70, v18+int32(16))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v59))))
	v59 = v79
	goto L13
L17:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	if v103 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v205 != 0 {
		goto L164
	} else {
		goto L165
	}
L20:
	;
	v105 = F__Znwm(m, int32(16))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L4
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 396, 4)))
	v216 = F_my_malloc(m, v214, int32(0))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L4
	} else {
		goto L54
	}
L23:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 120, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+4)) = v105
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	if v114 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v122 = v114
	goto L27
L25:
	;
	goto L26
L26:
	;
	v198 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 1))) = uint8(v198)
	goto L48
L27:
	;
	goto L29
L28:
	;
	goto L26
L29:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v133 = F__Z15new_Cached_itemP3THDP4Itemb(m, l0, v131, int32(1))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L37
L31:
	;
	v135 = int32(m.ExcTag)
	v136 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	if v105 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L30
L33:
	;
	{
		m.ExcTag = uint32(v135)
		m.ExcVals[0] = uint64(v136)
		m.ExcPending = 1
	}
	goto L4
L34:
	;
	F_dlfree(m, v105)
	mBase = m.M
	goto L33
L35:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v142 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v146 = F_malloc_usable_size(m, v105)
	mBase = m.M
	v149 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v146))
	goto L34
L37:
	;
	v152 = m.G1
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(372))), 0, 4)))
	goto L40
L38:
	;
	if v157 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L4
	} else {
		goto L42
	}
L40:
	;
	v157 = F_thd_alloc(m, v155, int32(8))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	goto L38
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	v182 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v122))))
	if v182 != 0 {
		v122 = v182
		goto L27
	} else {
		goto L47
	}
L44:
	;
	v167 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+4))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = int32(0)
	goto L43
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4))) = v133
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v157)))) = int32(18586424)
	v173 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+4))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v157
	v175 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+4))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+4)) = v176
	v178 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+8))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+8)) = v178 + int32(1)
	goto L43
L47:
	;
	goto L28
L48:
	;
	v200 = m.G1
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(372))), 0, 4)))
	goto L51
L50:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L4
	} else {
		goto L53
	}
L51:
	;
	v205 = F_thd_alloc(m, v203, int32(8))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	goto L19
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v227 = int32(0)
	v232 = int64(0)
	goto L55
L55:
	;
	v236 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+24))
	v237 = m.T0[v236].(func(*base.Module, int32) int32)(m, v18+int32(16))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L4
	} else {
		goto L58
	}
L57:
	;
	v227 = v435
	v232 = v232 + int64(1)
	goto L55
L58:
	;
	if v237 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v241 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+4))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 316, 4)))
	m.T0[v244].(func(*base.Module, int32, int32))(m, v241, v242)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L4
	} else {
		goto L62
	}
L60:
	;
	v544 = v227
	goto L61
L61:
	;
	F_my_free(m, v216)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L4
	} else {
		goto L136
	}
L62:
	;
	v247 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+4))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 396, 4)))
	if v248 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v249 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v247))+124))
	base.MemoryCopy(m, v216, v249, v248)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v262 = l1
	v264 = v18 + int32(4)
	v267 = l2
	goto L66
L66:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4)))
	if v269 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 548, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+4))
	v442 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+36))
	v443 = F__ZN7handler10ha_rnd_posEPhS0_(m, v441, v442, v216)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L4
	} else {
		goto L112
	}
L68:
	;
	goto L67
L69:
	;
	v435 = v227
	goto L68
L70:
	;
	goto L71
L71:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
	if v273 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v435 = v227
	goto L68
L73:
	;
	goto L74
L74:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 4, 4)))
	if v277 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v435 = v227
	goto L68
L76:
	;
	goto L77
L77:
	;
	v280 = F__Z21test_if_group_changedR4ListI11Cached_itemE(m, v273)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L4
	} else {
		goto L82
	}
L78:
	;
	v410 = int32(1)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 556, 4)))
	if v412 == int32(5) {
		v435 = v410
		goto L68
	} else {
		goto L107
	}
L79:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
	if v347 == int32(0) {
		goto L78
	} else {
		goto L98
	}
L80:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 84, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 896, 4)))
	m.T0[v294].(func(*base.Module, int32))(m, v292)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L4
	} else {
		goto L88
	}
L81:
	;
	if v232 != int64(0) {
		goto L79
	} else {
		goto L87
	}
L82:
	;
	if v280 < int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 12, 1))))
	if v284 != int32(1) {
		goto L81
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v287 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 12, 1))) = uint8(v287)
	goto L80
L86:
	;
	goto L85
L87:
	;
	goto L80
L88:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
	if v298 == int32(0) {
		goto L78
	} else {
		goto L89
	}
L89:
	;
	v305 = v298
	v306 = v297
	goto L90
L90:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4)))
	m.T0[v317].(func(*base.Module, int32, int64))(m, v305, v232)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L4
	} else {
		goto L92
	}
L91:
	;
	v322 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v277))))
	v327 = v322
	goto L94
L92:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 4, 4)))
	if v321 != 0 {
		v305 = v321
		v306 = v320
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	if v338 == int32(0) {
		goto L78
	} else {
		goto L96
	}
L96:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 8, 4)))
	m.T0[v342].(func(*base.Module, int32, int64))(m, v338, v232)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L4
	} else {
		goto L97
	}
L97:
	;
	v345 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v327))))
	v327 = v345
	goto L94
L98:
	;
	v354 = v347
	v355 = v346
	goto L99
L99:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 12, 4)))
	m.T0[v366].(func(*base.Module, int32))(m, v354)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L4
	} else {
		goto L101
	}
L100:
	;
	v371 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v277))))
	v376 = v371
	goto L103
L101:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	if v370 != 0 {
		v354 = v370
		v355 = v369
		goto L99
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 4, 4)))
	if v387 == int32(0) {
		goto L78
	} else {
		goto L105
	}
L105:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 16, 4)))
	m.T0[v391].(func(*base.Module, int32))(m, v387)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L4
	} else {
		goto L106
	}
L106:
	;
	v394 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v376))))
	v376 = v394
	goto L103
L107:
	;
	v415 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 24, 4)))
	v417 = m.T0[v416].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L4
	} else {
		goto L108
	}
L108:
	;
	if v417 != 0 {
		v435 = v410
		goto L68
	} else {
		goto L109
	}
L109:
	;
	v419 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+4))
	v420 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+36))
	v421 = F__ZN7handler10ha_rnd_posEPhS0_(m, v419, v420, v216)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L4
	} else {
		goto L110
	}
L110:
	;
	if v421 == int32(0) {
		v262 = v268
		v264 = v272
		v267 = v276
		goto L66
	} else {
		goto L111
	}
L111:
	;
	v435 = v410
	goto L68
L112:
	;
	v445 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 424, 4)))
	if v446 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v447 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+40))
	v448 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+36))
	base.MemoryCopy(m, v447, v448, v446)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v456 = v450
	goto L116
L116:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4)))
	if v466 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 736, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 32, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4)))
	if v476 != 0 {
		goto L122
	} else {
		goto L123
	}
L118:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 80, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v466))))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 64, 4)))
	v471 = m.T0[v470].(func(*base.Module, int32, int32, int32) int32)(m, v466, v467, int32(1))
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L4
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	v473 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v456))))
	v456 = v473
	goto L116
L122:
	;
	v481 = v476
	v484 = v475
	goto L125
L123:
	;
	goto L124
L124:
	;
	v526 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+4))
	v527 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+40))
	v528 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+36))
	v529 = F__ZN7handler13ha_update_rowEPKhS1_(m, v526, v527, v528)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L4
	} else {
		goto L133
	}
L125:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 70, 1))))
	if v492&int32(2) == int32(0) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	goto L124
L127:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 4, 4)))
	if v510 != 0 {
		v481 = v510
		v484 = v484 + int32(4)
		goto L125
	} else {
		goto L132
	}
L128:
	;
	v497 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v481))))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 112, 4)))
	v499 = m.T0[v498].(func(*base.Module, int32) int32)(m, v481)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L4
	} else {
		goto L129
	}
L129:
	;
	if v499 == int32(3) {
		goto L127
	} else {
		goto L130
	}
L130:
	;
	v504 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v481))))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 372, 4)))
	m.T0[v505].(func(*base.Module, int32, int32))(m, v481, int32(1))
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L4
	} else {
		goto L131
	}
L131:
	;
	goto L127
L132:
	;
	goto L126
L133:
	;
	if v529 == int32(169) {
		goto L57
	} else {
		goto L134
	}
L134:
	;
	if v529 == int32(0) {
		goto L57
	} else {
		goto L135
	}
L135:
	;
	v544 = int32(1)
	goto L61
L136:
	;
	v553 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+4))
	if v553 != int32(18586424) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v563 = v553
	goto L140
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+4)) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+12)) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8)) = v18 + int32(4)
	F__Z15end_read_recordP11READ_RECORD(m, v18+int32(16))
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L4
	} else {
		goto L163
	}
L140:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 4, 4)))
	v572 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v563))))
	if v571 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	goto L139
L142:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 4)))
	if v573 != int32(18586424) {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	goto L144
L144:
	;
	if v572 != int32(18586424) {
		v563 = v572
		goto L140
	} else {
		goto L162
	}
L145:
	;
	v580 = v573
	goto L148
L146:
	;
	goto L147
L147:
	;
	if v571 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L148:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 4, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v580))))
	if v591 != 0 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	goto L147
L150:
	;
	goto L153
L151:
	;
	goto L152
L152:
	;
	if v592 != int32(18586424) {
		v580 = v592
		goto L148
	} else {
		goto L157
	}
L153:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 12, 4)))
	m.T0[v594].(func(*base.Module, int32))(m, v591)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	goto L152
L155:
	;
	goto L4
L156:
	;
	goto L154
L157:
	;
	goto L149
L158:
	;
	goto L144
L159:
	;
	F_dlfree(m, v571)
	mBase = m.M
	goto L158
L160:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v617 == int32(0) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v621 = F_malloc_usable_size(m, v571)
	mBase = m.M
	v624 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v621))
	goto L159
L162:
	;
	goto L141
L163:
	;
	v726 = v544
	goto L1
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4))) = v105
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v205)))) = int32(18586424)
	v674 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4))) = v205
	v676 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8)) = v677
	v679 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+12))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+12)) = v679 + int32(1)
	v98 = v102
	goto L17
L165:
	;
	v683 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4))) = int32(0)
	v98 = v102
	goto L17
L167:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v18+int32(16))
	mBase = m.M
	v708 = m.ExcPending
	if v708 != 0 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	{
		m.ExcTag = uint32(v701)
		m.ExcVals[0] = uint64(v702)
		m.ExcPending = 1
	}
	goto L171
L169:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	goto L168
L171:
	;
	return int32(0)
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L173:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v18+int32(16))
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	m.G0 = v18 + int32(112)
	return v726 & int32(1)
L175:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L171
	} else {
		goto L177
	}
L176:
	;
	goto L174
L177:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z19copy_if_not_allocedP6StringS0_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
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
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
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
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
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
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	v4 = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v21 == v4 {
		if l0 == l1 {
			v67 = l2 + int32(1)
			if base.Ui32(v67) <= base.Ui32(v21) {
				v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
				v117 = v69
				v124 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
				return l1
			} else {
				v73 = v67&int32(-8) + int32(8)
				if base.Ui32(v73) <= base.Ui32(v67) {
					return l1
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
					if v78 == int32(1) {
						v81 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
						v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
						v83 = int32(16)
						v87 = F_my_realloc(m, v81, v73, v82<<(uint(v83)%32)|v83)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							if v87 != 0 {
								v110 = v87
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12)) = v73
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4)) = v110
								v117 = v110
								v124 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
								return l1
							} else {
								return l1
							}
						}
					} else {
						v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
						v91 = int32(16)
						v95 = F_my_malloc(m, v73, v90<<(uint(v91)%32)|v91)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							if v95 == int32(0) {
								return l1
							} else {
								v100 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
								if v100 != 0 {
									if v100 != 0 {
										v101 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
										base.MemoryCopy(m, v95, v101, v100)
									} else {
									}
									v103 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
									v104 = v103
								} else {
									v104 = v4
								}
								v106 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v95)), 0, 1))) = uint8(v106)
								v108 = int32(1)
								*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+20)) = uint8(v108)
								v110 = v95
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12)) = v73
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4)) = v110
								v117 = v110
								v124 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
								return l1
							}
						}
					}
				}
			}
		} else {
			v128 = l0 + int32(4)
			v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
			if v129 != int32(1) {
				v375 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
				if v375 != 0 {
					v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
				} else {
					v378 = int32(0)
				}
				if v378 == int32(0) {
					v384 = l2&int32(-8) + int32(8)
					if base.Ui32(v384) <= base.Ui32(l2) {
						return l1
					} else {
						*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = int32(0)
						if base.Ui32(v384) <= base.Ui32(v375) {
							v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
							v412 = v390
							v415 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
							v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
							if base.Ui32(v421) < base.Ui32(l2) {
								v423 = v421
							} else {
								v423 = l2
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
							if v423 == int32(0) {
							} else {
								if v423 == int32(0) {
								} else {
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
									base.MemoryCopy(m, v429, v430, v423)
								}
							}
							v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
							*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
							return l0
						} else {
							if v129 != 0 {
								v391 = int32(0)
								*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v391)
								v393 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
								F_my_free(m, v393)
								mBase = m.M
								v395 = m.ExcPending
								if v395 != 0 {
									return int32(0)
								} else {
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
									v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
									v399 = int32(16)
									v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
									mBase = m.M
									v404 = m.ExcPending
									if v404 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
										if v403 == int32(0) {
											return l1
										} else {
											v409 = int32(1)
											*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
											v412 = v403
											v415 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
											v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
											if base.Ui32(v421) < base.Ui32(l2) {
												v423 = v421
											} else {
												v423 = l2
											}
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
											if v423 == int32(0) {
											} else {
												if v423 == int32(0) {
												} else {
													v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
													v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
													base.MemoryCopy(m, v429, v430, v423)
												}
											}
											v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
											return l0
										}
									}
								}
							} else {
								v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
								v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
								v399 = int32(16)
								v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
								mBase = m.M
								v404 = m.ExcPending
								if v404 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
									if v403 == int32(0) {
										return l1
									} else {
										v409 = int32(1)
										*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
										v412 = v403
										v415 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
										v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
										if base.Ui32(v421) < base.Ui32(l2) {
											v423 = v421
										} else {
											v423 = l2
										}
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
										if v423 == int32(0) {
										} else {
											if v423 == int32(0) {
											} else {
												v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
												v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
												base.MemoryCopy(m, v429, v430, v423)
											}
										}
										v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
										return l0
									}
								}
							}
						}
					}
				} else {
					v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
					if base.Ui32(v421) < base.Ui32(l2) {
						v423 = v421
					} else {
						v423 = l2
					}
					*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
					if v423 == int32(0) {
					} else {
						if v423 == int32(0) {
						} else {
							v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
							v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
							base.MemoryCopy(m, v429, v430, v423)
						}
					}
					v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
					*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
					return l0
				}
			} else {
				v132 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
				if base.Ui32(v132) < base.Ui32(v133) {
					v375 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
					if v375 != 0 {
						v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
					} else {
						v378 = int32(0)
					}
					if v378 == int32(0) {
						v384 = l2&int32(-8) + int32(8)
						if base.Ui32(v384) <= base.Ui32(l2) {
							return l1
						} else {
							*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = int32(0)
							if base.Ui32(v384) <= base.Ui32(v375) {
								v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
								v412 = v390
								v415 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
								v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
								if base.Ui32(v421) < base.Ui32(l2) {
									v423 = v421
								} else {
									v423 = l2
								}
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
								if v423 == int32(0) {
								} else {
									if v423 == int32(0) {
									} else {
										v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
										v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
										base.MemoryCopy(m, v429, v430, v423)
									}
								}
								v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
								return l0
							} else {
								if v129 != 0 {
									v391 = int32(0)
									*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v391)
									v393 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
									F_my_free(m, v393)
									mBase = m.M
									v395 = m.ExcPending
									if v395 != 0 {
										return int32(0)
									} else {
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
										v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v399 = int32(16)
										v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
										mBase = m.M
										v404 = m.ExcPending
										if v404 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
											if v403 == int32(0) {
												return l1
											} else {
												v409 = int32(1)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
												v412 = v403
												v415 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
												v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
												if base.Ui32(v421) < base.Ui32(l2) {
													v423 = v421
												} else {
													v423 = l2
												}
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
												if v423 == int32(0) {
												} else {
													if v423 == int32(0) {
													} else {
														v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
														base.MemoryCopy(m, v429, v430, v423)
													}
												}
												v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
												return l0
											}
										}
									}
								} else {
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
									v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
									v399 = int32(16)
									v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
									mBase = m.M
									v404 = m.ExcPending
									if v404 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
										if v403 == int32(0) {
											return l1
										} else {
											v409 = int32(1)
											*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
											v412 = v403
											v415 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
											v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
											if base.Ui32(v421) < base.Ui32(l2) {
												v423 = v421
											} else {
												v423 = l2
											}
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
											if v423 == int32(0) {
											} else {
												if v423 == int32(0) {
												} else {
													v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
													v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
													base.MemoryCopy(m, v429, v430, v423)
												}
											}
											v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
											return l0
										}
									}
								}
							}
						}
					} else {
						v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
						if base.Ui32(v421) < base.Ui32(l2) {
							v423 = v421
						} else {
							v423 = l2
						}
						*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
						if v423 == int32(0) {
						} else {
							if v423 == int32(0) {
							} else {
								v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
								v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
								base.MemoryCopy(m, v429, v430, v423)
							}
						}
						v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
						*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
						return l0
					}
				} else {
					v135 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
					if base.Ui32(v133+v135) <= base.Ui32(v132) {
						v375 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
						if v375 != 0 {
							v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
						} else {
							v378 = int32(0)
						}
						if v378 == int32(0) {
							v384 = l2&int32(-8) + int32(8)
							if base.Ui32(v384) <= base.Ui32(l2) {
								return l1
							} else {
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = int32(0)
								if base.Ui32(v384) <= base.Ui32(v375) {
									v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v412 = v390
									v415 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
									v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
									if base.Ui32(v421) < base.Ui32(l2) {
										v423 = v421
									} else {
										v423 = l2
									}
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
									if v423 == int32(0) {
									} else {
										if v423 == int32(0) {
										} else {
											v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
											base.MemoryCopy(m, v429, v430, v423)
										}
									}
									v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
									return l0
								} else {
									if v129 != 0 {
										v391 = int32(0)
										*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v391)
										v393 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
										F_my_free(m, v393)
										mBase = m.M
										v395 = m.ExcPending
										if v395 != 0 {
											return int32(0)
										} else {
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
											v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v399 = int32(16)
											v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
											mBase = m.M
											v404 = m.ExcPending
											if v404 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
												if v403 == int32(0) {
													return l1
												} else {
													v409 = int32(1)
													*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
													v412 = v403
													v415 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
													v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
													if base.Ui32(v421) < base.Ui32(l2) {
														v423 = v421
													} else {
														v423 = l2
													}
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
													if v423 == int32(0) {
													} else {
														if v423 == int32(0) {
														} else {
															v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
															v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
															base.MemoryCopy(m, v429, v430, v423)
														}
													}
													v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
													return l0
												}
											}
										}
									} else {
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
										v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v399 = int32(16)
										v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
										mBase = m.M
										v404 = m.ExcPending
										if v404 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
											if v403 == int32(0) {
												return l1
											} else {
												v409 = int32(1)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
												v412 = v403
												v415 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
												v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
												if base.Ui32(v421) < base.Ui32(l2) {
													v423 = v421
												} else {
													v423 = l2
												}
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
												if v423 == int32(0) {
												} else {
													if v423 == int32(0) {
													} else {
														v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
														base.MemoryCopy(m, v429, v430, v423)
													}
												}
												v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
												return l0
											}
										}
									}
								}
							}
						} else {
							v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
							if base.Ui32(v421) < base.Ui32(l2) {
								v423 = v421
							} else {
								v423 = l2
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
							if v423 == int32(0) {
							} else {
								if v423 == int32(0) {
								} else {
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
									base.MemoryCopy(m, v429, v430, v423)
								}
							}
							v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
							*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
							return l0
						}
					} else {
						v138 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
						v140 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
						v143 = v132 + v138 - (v133 + v140) + v140
						*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v143
						v145 = v132 - v133
						if base.Ui32(v143) < base.Ui32(v145) {
							v302 = l2 + int32(1)
							v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
							if base.Ui32(v302) <= base.Ui32(v303) {
								v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
								v352 = v305
								v360 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
								v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
								return l0
							} else {
								v309 = v302&int32(-8) + int32(8)
								if base.Ui32(v309) <= base.Ui32(v302) {
									v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
									return l0
								} else {
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
									v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
									if v313 == int32(1) {
										v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
										v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v318 = int32(16)
										v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
										mBase = m.M
										v323 = m.ExcPending
										if v323 != 0 {
											return int32(0)
										} else {
											if v322 != 0 {
												v344 = v322
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
												v352 = v344
												v360 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
											} else {
											}
											v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
											return l0
										}
									} else {
										v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v325 = int32(16)
										v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
										mBase = m.M
										v330 = m.ExcPending
										if v330 != 0 {
											return int32(0)
										} else {
											if v329 == int32(0) {
											} else {
												v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
												if v334 != 0 {
													if v334 != 0 {
														v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
														base.MemoryCopy(m, v329, v335, v334)
													} else {
													}
													v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
													v338 = v337
												} else {
													v338 = int32(0)
												}
												v340 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
												v342 = int32(1)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
												v344 = v329
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
												v352 = v344
												v360 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
											}
											v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
											return l0
										}
									}
								}
							}
						} else {
							if int32(0) < v145 {
								v149 = v143 - v145
								if v149 == int32(0) {
								} else {
									base.MemoryCopy(m, v133, v133+v145, v149)
								}
								v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v296 - v145
								v302 = l2 + int32(1)
								v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
								if base.Ui32(v302) <= base.Ui32(v303) {
									v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
									v352 = v305
									v360 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
									v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
									return l0
								} else {
									v309 = v302&int32(-8) + int32(8)
									if base.Ui32(v309) <= base.Ui32(v302) {
										v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
										return l0
									} else {
										v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
										v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
										if v313 == int32(1) {
											v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
											v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v318 = int32(16)
											v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
											mBase = m.M
											v323 = m.ExcPending
											if v323 != 0 {
												return int32(0)
											} else {
												if v322 != 0 {
													v344 = v322
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
													v352 = v344
													v360 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
												} else {
												}
												v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
												return l0
											}
										} else {
											v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v325 = int32(16)
											v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
											mBase = m.M
											v330 = m.ExcPending
											if v330 != 0 {
												return int32(0)
											} else {
												if v329 == int32(0) {
												} else {
													v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
													if v334 != 0 {
														if v334 != 0 {
															v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
															base.MemoryCopy(m, v329, v335, v334)
														} else {
														}
														v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
														v338 = v337
													} else {
														v338 = int32(0)
													}
													v340 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
													v342 = int32(1)
													*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
													v344 = v329
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
													v352 = v344
													v360 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
												}
												v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
												return l0
											}
										}
									}
								}
							} else {
								if v133 == v132 {
									v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v296 - v145
									v302 = l2 + int32(1)
									v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
									if base.Ui32(v302) <= base.Ui32(v303) {
										v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
										v352 = v305
										v360 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
										v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
										return l0
									} else {
										v309 = v302&int32(-8) + int32(8)
										if base.Ui32(v309) <= base.Ui32(v302) {
											v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
											return l0
										} else {
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
											v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
											if v313 == int32(1) {
												v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
												v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v318 = int32(16)
												v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
												mBase = m.M
												v323 = m.ExcPending
												if v323 != 0 {
													return int32(0)
												} else {
													if v322 != 0 {
														v344 = v322
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
														v352 = v344
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													} else {
													}
													v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
													return l0
												}
											} else {
												v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v325 = int32(16)
												v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
												mBase = m.M
												v330 = m.ExcPending
												if v330 != 0 {
													return int32(0)
												} else {
													if v329 == int32(0) {
													} else {
														v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
														if v334 != 0 {
															if v334 != 0 {
																v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																base.MemoryCopy(m, v329, v335, v334)
															} else {
															}
															v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
															v338 = v337
														} else {
															v338 = int32(0)
														}
														v340 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
														v342 = int32(1)
														*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
														v344 = v329
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
														v352 = v344
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													}
													v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
													return l0
												}
											}
										}
									}
								} else {
									v155 = v143 - v145
									if base.Ui32(v155) < base.Ui32(v135) {
										v158 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v155)), 0, 1))) = uint8(v158)
										v162 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
										v163 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
										v164 = v162 + v163
										v165 = v164 - v145
										v166 = v162 - v145
										if v166 == int32(0) {
										} else {
											if base.Ui32(v166) < base.Ui32(int32(16)) {
												v208 = v165
												v209 = v164
												v213 = v166
												v219 = v213 & int32(3)
												if v219 != 0 {
													v222 = v208
													v223 = v209
													v225 = v219
													for {
														v230 = int32(1)
														v231 = v222 - v230
														v233 = v223 - v230
														v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
														v237 = v225 - v230
														if v237 != 0 {
															v222 = v231
															v223 = v233
															v225 = v237
															continue
														} else {
															break
														}
														break
													}
													v238 = v231
													v239 = v233
													v243 = v213 & int32(-4)
												} else {
													v238 = v208
													v239 = v209
													v243 = v213
												}
												if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v248 = int32(4)
													v255 = v238 - v248
													v256 = v239 - v248
													v257 = v243
													for {
														v260 = int32(3)
														v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
														v266 = int32(2)
														v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
														v272 = int32(1)
														v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
														v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
														v280 = int32(4)
														v285 = v257 - v280
														if v285 != 0 {
															v255 = v255 - v280
															v256 = v256 - v280
															v257 = v285
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												if base.Ui32(int32(-16)) < base.Ui32(v165-v164) {
													v208 = v165
													v209 = v164
													v213 = v166
													v219 = v213 & int32(3)
													if v219 != 0 {
														v222 = v208
														v223 = v209
														v225 = v219
														for {
															v230 = int32(1)
															v231 = v222 - v230
															v233 = v223 - v230
															v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
															v237 = v225 - v230
															if v237 != 0 {
																v222 = v231
																v223 = v233
																v225 = v237
																continue
															} else {
																break
															}
															break
														}
														v238 = v231
														v239 = v233
														v243 = v213 & int32(-4)
													} else {
														v238 = v208
														v239 = v209
														v243 = v213
													}
													if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
													} else {
														v248 = int32(4)
														v255 = v238 - v248
														v256 = v239 - v248
														v257 = v243
														for {
															v260 = int32(3)
															v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
															v266 = int32(2)
															v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
															v272 = int32(1)
															v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
															v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
															v280 = int32(4)
															v285 = v257 - v280
															if v285 != 0 {
																v255 = v255 - v280
																v256 = v256 - v280
																v257 = v285
																continue
															} else {
																break
															}
															break
														}
													}
												} else {
													v179 = int32(16)
													v186 = v166 & int32(-16)
													v192 = v164 - v179
													v193 = v165 - v179
													v196 = v186
													for {
														v197 = int32(0)
														v198, v198__h = base.Simd_p_fx119(m, v192, v197, v193)
														v201 = int32(16)
														v206 = v196 - v201
														if v206 != 0 {
															v192 = v192 - v201
															v193 = v193 - v201
															v196 = v206
															continue
														} else {
															break
														}
														break
													}
													if v166 == v186 {
													} else {
														v208 = v165 - v186
														v209 = v164 - v186
														v213 = v166 & int32(15)
														v219 = v213 & int32(3)
														if v219 != 0 {
															v222 = v208
															v223 = v209
															v225 = v219
															for {
																v230 = int32(1)
																v231 = v222 - v230
																v233 = v223 - v230
																v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																v237 = v225 - v230
																if v237 != 0 {
																	v222 = v231
																	v223 = v233
																	v225 = v237
																	continue
																} else {
																	break
																}
																break
															}
															v238 = v231
															v239 = v233
															v243 = v213 & int32(-4)
														} else {
															v238 = v208
															v239 = v209
															v243 = v213
														}
														if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v248 = int32(4)
															v255 = v238 - v248
															v256 = v239 - v248
															v257 = v243
															for {
																v260 = int32(3)
																v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																v266 = int32(2)
																v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																v272 = int32(1)
																v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																v280 = int32(4)
																v285 = v257 - v280
																if v285 != 0 {
																	v255 = v255 - v280
																	v256 = v256 - v280
																	v257 = v285
																	continue
																} else {
																	break
																}
																break
															}
														}
													}
												}
											}
										}
										v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v296 - v145
										v302 = l2 + int32(1)
										v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
										if base.Ui32(v302) <= base.Ui32(v303) {
											v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
											v352 = v305
											v360 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
											v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
											return l0
										} else {
											v309 = v302&int32(-8) + int32(8)
											if base.Ui32(v309) <= base.Ui32(v302) {
												v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
												return l0
											} else {
												v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
												v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
												if v313 == int32(1) {
													v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
													v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v318 = int32(16)
													v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
													mBase = m.M
													v323 = m.ExcPending
													if v323 != 0 {
														return int32(0)
													} else {
														if v322 != 0 {
															v344 = v322
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
															v352 = v344
															v360 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														} else {
														}
														v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
														return l0
													}
												} else {
													v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v325 = int32(16)
													v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
													mBase = m.M
													v330 = m.ExcPending
													if v330 != 0 {
														return int32(0)
													} else {
														if v329 == int32(0) {
														} else {
															v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
															if v334 != 0 {
																if v334 != 0 {
																	v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																	base.MemoryCopy(m, v329, v335, v334)
																} else {
																}
																v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																v338 = v337
															} else {
																v338 = int32(0)
															}
															v340 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
															v342 = int32(1)
															*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
															v344 = v329
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
															v352 = v344
															v360 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														}
														v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
														return l0
													}
												}
											}
										}
									} else {
										v160 = F__ZN13Binary_string18realloc_with_extraEm(m, v128, v155)
										mBase = m.M
										v161 = m.ExcPending
										if v161 != 0 {
											return int32(0)
										} else {
											if v160 != 0 {
											} else {
												v162 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
												v163 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
												v164 = v162 + v163
												v165 = v164 - v145
												v166 = v162 - v145
												if v166 == int32(0) {
												} else {
													if base.Ui32(v166) < base.Ui32(int32(16)) {
														v208 = v165
														v209 = v164
														v213 = v166
														v219 = v213 & int32(3)
														if v219 != 0 {
															v222 = v208
															v223 = v209
															v225 = v219
															for {
																v230 = int32(1)
																v231 = v222 - v230
																v233 = v223 - v230
																v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																v237 = v225 - v230
																if v237 != 0 {
																	v222 = v231
																	v223 = v233
																	v225 = v237
																	continue
																} else {
																	break
																}
																break
															}
															v238 = v231
															v239 = v233
															v243 = v213 & int32(-4)
														} else {
															v238 = v208
															v239 = v209
															v243 = v213
														}
														if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v248 = int32(4)
															v255 = v238 - v248
															v256 = v239 - v248
															v257 = v243
															for {
																v260 = int32(3)
																v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																v266 = int32(2)
																v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																v272 = int32(1)
																v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																v280 = int32(4)
																v285 = v257 - v280
																if v285 != 0 {
																	v255 = v255 - v280
																	v256 = v256 - v280
																	v257 = v285
																	continue
																} else {
																	break
																}
																break
															}
														}
													} else {
														if base.Ui32(int32(-16)) < base.Ui32(v165-v164) {
															v208 = v165
															v209 = v164
															v213 = v166
															v219 = v213 & int32(3)
															if v219 != 0 {
																v222 = v208
																v223 = v209
																v225 = v219
																for {
																	v230 = int32(1)
																	v231 = v222 - v230
																	v233 = v223 - v230
																	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																	v237 = v225 - v230
																	if v237 != 0 {
																		v222 = v231
																		v223 = v233
																		v225 = v237
																		continue
																	} else {
																		break
																	}
																	break
																}
																v238 = v231
																v239 = v233
																v243 = v213 & int32(-4)
															} else {
																v238 = v208
																v239 = v209
																v243 = v213
															}
															if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
															} else {
																v248 = int32(4)
																v255 = v238 - v248
																v256 = v239 - v248
																v257 = v243
																for {
																	v260 = int32(3)
																	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																	v266 = int32(2)
																	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																	v272 = int32(1)
																	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																	v280 = int32(4)
																	v285 = v257 - v280
																	if v285 != 0 {
																		v255 = v255 - v280
																		v256 = v256 - v280
																		v257 = v285
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														} else {
															v179 = int32(16)
															v186 = v166 & int32(-16)
															v192 = v164 - v179
															v193 = v165 - v179
															v196 = v186
															for {
																v197 = int32(0)
																v198, v198__h = base.Simd_p_fx119(m, v192, v197, v193)
																v201 = int32(16)
																v206 = v196 - v201
																if v206 != 0 {
																	v192 = v192 - v201
																	v193 = v193 - v201
																	v196 = v206
																	continue
																} else {
																	break
																}
																break
															}
															if v166 == v186 {
															} else {
																v208 = v165 - v186
																v209 = v164 - v186
																v213 = v166 & int32(15)
																v219 = v213 & int32(3)
																if v219 != 0 {
																	v222 = v208
																	v223 = v209
																	v225 = v219
																	for {
																		v230 = int32(1)
																		v231 = v222 - v230
																		v233 = v223 - v230
																		v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																		v237 = v225 - v230
																		if v237 != 0 {
																			v222 = v231
																			v223 = v233
																			v225 = v237
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v238 = v231
																	v239 = v233
																	v243 = v213 & int32(-4)
																} else {
																	v238 = v208
																	v239 = v209
																	v243 = v213
																}
																if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																} else {
																	v248 = int32(4)
																	v255 = v238 - v248
																	v256 = v239 - v248
																	v257 = v243
																	for {
																		v260 = int32(3)
																		v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																		v266 = int32(2)
																		v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																		v272 = int32(1)
																		v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																		v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																		v280 = int32(4)
																		v285 = v257 - v280
																		if v285 != 0 {
																			v255 = v255 - v280
																			v256 = v256 - v280
																			v257 = v285
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															}
														}
													}
												}
												v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v296 - v145
											}
											v302 = l2 + int32(1)
											v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
											if base.Ui32(v302) <= base.Ui32(v303) {
												v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
												v352 = v305
												v360 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
												v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
												return l0
											} else {
												v309 = v302&int32(-8) + int32(8)
												if base.Ui32(v309) <= base.Ui32(v302) {
													v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
													return l0
												} else {
													v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
													v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
													if v313 == int32(1) {
														v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
														v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
														v318 = int32(16)
														v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
														mBase = m.M
														v323 = m.ExcPending
														if v323 != 0 {
															return int32(0)
														} else {
															if v322 != 0 {
																v344 = v322
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
																v352 = v344
																v360 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
															} else {
															}
															v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
															return l0
														}
													} else {
														v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
														v325 = int32(16)
														v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
														mBase = m.M
														v330 = m.ExcPending
														if v330 != 0 {
															return int32(0)
														} else {
															if v329 == int32(0) {
															} else {
																v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																if v334 != 0 {
																	if v334 != 0 {
																		v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																		base.MemoryCopy(m, v329, v335, v334)
																	} else {
																	}
																	v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																	v338 = v337
																} else {
																	v338 = int32(0)
																}
																v340 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
																v342 = int32(1)
																*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
																v344 = v329
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
																v352 = v344
																v360 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
															}
															v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
															return l0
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
	} else {
		if base.Ui32(l2) <= base.Ui32(v21) {
			return l1
		} else {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
			if v26 != int32(1) {
				if l0 == l1 {
					v67 = l2 + int32(1)
					if base.Ui32(v67) <= base.Ui32(v21) {
						v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
						v117 = v69
						v124 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
						return l1
					} else {
						v73 = v67&int32(-8) + int32(8)
						if base.Ui32(v73) <= base.Ui32(v67) {
							return l1
						} else {
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
							if v78 == int32(1) {
								v81 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
								v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
								v83 = int32(16)
								v87 = F_my_realloc(m, v81, v73, v82<<(uint(v83)%32)|v83)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									if v87 != 0 {
										v110 = v87
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12)) = v73
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4)) = v110
										v117 = v110
										v124 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
										return l1
									} else {
										return l1
									}
								}
							} else {
								v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
								v91 = int32(16)
								v95 = F_my_malloc(m, v73, v90<<(uint(v91)%32)|v91)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									if v95 == int32(0) {
										return l1
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
										if v100 != 0 {
											if v100 != 0 {
												v101 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
												base.MemoryCopy(m, v95, v101, v100)
											} else {
											}
											v103 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
											v104 = v103
										} else {
											v104 = v4
										}
										v106 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v95)), 0, 1))) = uint8(v106)
										v108 = int32(1)
										*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+20)) = uint8(v108)
										v110 = v95
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12)) = v73
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4)) = v110
										v117 = v110
										v124 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
										return l1
									}
								}
							}
						}
					}
				} else {
					v128 = l0 + int32(4)
					v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
					if v129 != int32(1) {
						v375 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
						if v375 != 0 {
							v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
						} else {
							v378 = int32(0)
						}
						if v378 == int32(0) {
							v384 = l2&int32(-8) + int32(8)
							if base.Ui32(v384) <= base.Ui32(l2) {
								return l1
							} else {
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = int32(0)
								if base.Ui32(v384) <= base.Ui32(v375) {
									v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v412 = v390
									v415 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
									v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
									if base.Ui32(v421) < base.Ui32(l2) {
										v423 = v421
									} else {
										v423 = l2
									}
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
									if v423 == int32(0) {
									} else {
										if v423 == int32(0) {
										} else {
											v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
											base.MemoryCopy(m, v429, v430, v423)
										}
									}
									v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
									return l0
								} else {
									if v129 != 0 {
										v391 = int32(0)
										*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v391)
										v393 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
										F_my_free(m, v393)
										mBase = m.M
										v395 = m.ExcPending
										if v395 != 0 {
											return int32(0)
										} else {
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
											v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v399 = int32(16)
											v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
											mBase = m.M
											v404 = m.ExcPending
											if v404 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
												if v403 == int32(0) {
													return l1
												} else {
													v409 = int32(1)
													*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
													v412 = v403
													v415 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
													v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
													if base.Ui32(v421) < base.Ui32(l2) {
														v423 = v421
													} else {
														v423 = l2
													}
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
													if v423 == int32(0) {
													} else {
														if v423 == int32(0) {
														} else {
															v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
															v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
															base.MemoryCopy(m, v429, v430, v423)
														}
													}
													v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
													return l0
												}
											}
										}
									} else {
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
										v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v399 = int32(16)
										v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
										mBase = m.M
										v404 = m.ExcPending
										if v404 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
											if v403 == int32(0) {
												return l1
											} else {
												v409 = int32(1)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
												v412 = v403
												v415 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
												v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
												if base.Ui32(v421) < base.Ui32(l2) {
													v423 = v421
												} else {
													v423 = l2
												}
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
												if v423 == int32(0) {
												} else {
													if v423 == int32(0) {
													} else {
														v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
														base.MemoryCopy(m, v429, v430, v423)
													}
												}
												v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
												return l0
											}
										}
									}
								}
							}
						} else {
							v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
							if base.Ui32(v421) < base.Ui32(l2) {
								v423 = v421
							} else {
								v423 = l2
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
							if v423 == int32(0) {
							} else {
								if v423 == int32(0) {
								} else {
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
									base.MemoryCopy(m, v429, v430, v423)
								}
							}
							v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
							*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
							return l0
						}
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
						if base.Ui32(v132) < base.Ui32(v133) {
							v375 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
							if v375 != 0 {
								v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
							} else {
								v378 = int32(0)
							}
							if v378 == int32(0) {
								v384 = l2&int32(-8) + int32(8)
								if base.Ui32(v384) <= base.Ui32(l2) {
									return l1
								} else {
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = int32(0)
									if base.Ui32(v384) <= base.Ui32(v375) {
										v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
										v412 = v390
										v415 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
										v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
										if base.Ui32(v421) < base.Ui32(l2) {
											v423 = v421
										} else {
											v423 = l2
										}
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
										if v423 == int32(0) {
										} else {
											if v423 == int32(0) {
											} else {
												v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
												v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
												base.MemoryCopy(m, v429, v430, v423)
											}
										}
										v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
										return l0
									} else {
										if v129 != 0 {
											v391 = int32(0)
											*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v391)
											v393 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
											F_my_free(m, v393)
											mBase = m.M
											v395 = m.ExcPending
											if v395 != 0 {
												return int32(0)
											} else {
												v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
												v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v399 = int32(16)
												v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
												mBase = m.M
												v404 = m.ExcPending
												if v404 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
													if v403 == int32(0) {
														return l1
													} else {
														v409 = int32(1)
														*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
														v412 = v403
														v415 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
														v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
														if base.Ui32(v421) < base.Ui32(l2) {
															v423 = v421
														} else {
															v423 = l2
														}
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
														if v423 == int32(0) {
														} else {
															if v423 == int32(0) {
															} else {
																v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
																base.MemoryCopy(m, v429, v430, v423)
															}
														}
														v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
														return l0
													}
												}
											}
										} else {
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
											v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v399 = int32(16)
											v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
											mBase = m.M
											v404 = m.ExcPending
											if v404 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
												if v403 == int32(0) {
													return l1
												} else {
													v409 = int32(1)
													*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
													v412 = v403
													v415 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
													v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
													if base.Ui32(v421) < base.Ui32(l2) {
														v423 = v421
													} else {
														v423 = l2
													}
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
													if v423 == int32(0) {
													} else {
														if v423 == int32(0) {
														} else {
															v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
															v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
															base.MemoryCopy(m, v429, v430, v423)
														}
													}
													v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
													return l0
												}
											}
										}
									}
								}
							} else {
								v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
								if base.Ui32(v421) < base.Ui32(l2) {
									v423 = v421
								} else {
									v423 = l2
								}
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
								if v423 == int32(0) {
								} else {
									if v423 == int32(0) {
									} else {
										v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
										v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
										base.MemoryCopy(m, v429, v430, v423)
									}
								}
								v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
								return l0
							}
						} else {
							v135 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
							if base.Ui32(v133+v135) <= base.Ui32(v132) {
								v375 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
								if v375 != 0 {
									v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
								} else {
									v378 = int32(0)
								}
								if v378 == int32(0) {
									v384 = l2&int32(-8) + int32(8)
									if base.Ui32(v384) <= base.Ui32(l2) {
										return l1
									} else {
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = int32(0)
										if base.Ui32(v384) <= base.Ui32(v375) {
											v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v412 = v390
											v415 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
											v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
											if base.Ui32(v421) < base.Ui32(l2) {
												v423 = v421
											} else {
												v423 = l2
											}
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
											if v423 == int32(0) {
											} else {
												if v423 == int32(0) {
												} else {
													v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
													v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
													base.MemoryCopy(m, v429, v430, v423)
												}
											}
											v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
											return l0
										} else {
											if v129 != 0 {
												v391 = int32(0)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v391)
												v393 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
												F_my_free(m, v393)
												mBase = m.M
												v395 = m.ExcPending
												if v395 != 0 {
													return int32(0)
												} else {
													v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
													v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v399 = int32(16)
													v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
													mBase = m.M
													v404 = m.ExcPending
													if v404 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
														if v403 == int32(0) {
															return l1
														} else {
															v409 = int32(1)
															*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
															v412 = v403
															v415 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
															v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
															if base.Ui32(v421) < base.Ui32(l2) {
																v423 = v421
															} else {
																v423 = l2
															}
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
															if v423 == int32(0) {
															} else {
																if v423 == int32(0) {
																} else {
																	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																	v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
																	base.MemoryCopy(m, v429, v430, v423)
																}
															}
															v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
															return l0
														}
													}
												}
											} else {
												v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
												v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v399 = int32(16)
												v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
												mBase = m.M
												v404 = m.ExcPending
												if v404 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v403
													if v403 == int32(0) {
														return l1
													} else {
														v409 = int32(1)
														*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v409)
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v384
														v412 = v403
														v415 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
														v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
														if base.Ui32(v421) < base.Ui32(l2) {
															v423 = v421
														} else {
															v423 = l2
														}
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
														if v423 == int32(0) {
														} else {
															if v423 == int32(0) {
															} else {
																v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
																base.MemoryCopy(m, v429, v430, v423)
															}
														}
														v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
														return l0
													}
												}
											}
										}
									}
								} else {
									v421 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
									if base.Ui32(v421) < base.Ui32(l2) {
										v423 = v421
									} else {
										v423 = l2
									}
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v423
									if v423 == int32(0) {
									} else {
										if v423 == int32(0) {
										} else {
											v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v430 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
											base.MemoryCopy(m, v429, v430, v423)
										}
									}
									v432 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v432
									return l0
								}
							} else {
								v138 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
								v140 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
								v143 = v132 + v138 - (v133 + v140) + v140
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v143
								v145 = v132 - v133
								if base.Ui32(v143) < base.Ui32(v145) {
									v302 = l2 + int32(1)
									v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
									if base.Ui32(v302) <= base.Ui32(v303) {
										v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
										v352 = v305
										v360 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
										v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
										return l0
									} else {
										v309 = v302&int32(-8) + int32(8)
										if base.Ui32(v309) <= base.Ui32(v302) {
											v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
											return l0
										} else {
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
											v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
											if v313 == int32(1) {
												v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
												v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v318 = int32(16)
												v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
												mBase = m.M
												v323 = m.ExcPending
												if v323 != 0 {
													return int32(0)
												} else {
													if v322 != 0 {
														v344 = v322
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
														v352 = v344
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													} else {
													}
													v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
													return l0
												}
											} else {
												v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v325 = int32(16)
												v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
												mBase = m.M
												v330 = m.ExcPending
												if v330 != 0 {
													return int32(0)
												} else {
													if v329 == int32(0) {
													} else {
														v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
														if v334 != 0 {
															if v334 != 0 {
																v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																base.MemoryCopy(m, v329, v335, v334)
															} else {
															}
															v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
															v338 = v337
														} else {
															v338 = int32(0)
														}
														v340 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
														v342 = int32(1)
														*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
														v344 = v329
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
														v352 = v344
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													}
													v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
													return l0
												}
											}
										}
									}
								} else {
									if int32(0) < v145 {
										v149 = v143 - v145
										if v149 == int32(0) {
										} else {
											base.MemoryCopy(m, v133, v133+v145, v149)
										}
										v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v296 - v145
										v302 = l2 + int32(1)
										v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
										if base.Ui32(v302) <= base.Ui32(v303) {
											v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
											v352 = v305
											v360 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
											v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
											return l0
										} else {
											v309 = v302&int32(-8) + int32(8)
											if base.Ui32(v309) <= base.Ui32(v302) {
												v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
												return l0
											} else {
												v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
												v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
												if v313 == int32(1) {
													v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
													v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v318 = int32(16)
													v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
													mBase = m.M
													v323 = m.ExcPending
													if v323 != 0 {
														return int32(0)
													} else {
														if v322 != 0 {
															v344 = v322
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
															v352 = v344
															v360 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														} else {
														}
														v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
														return l0
													}
												} else {
													v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v325 = int32(16)
													v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
													mBase = m.M
													v330 = m.ExcPending
													if v330 != 0 {
														return int32(0)
													} else {
														if v329 == int32(0) {
														} else {
															v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
															if v334 != 0 {
																if v334 != 0 {
																	v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																	base.MemoryCopy(m, v329, v335, v334)
																} else {
																}
																v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																v338 = v337
															} else {
																v338 = int32(0)
															}
															v340 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
															v342 = int32(1)
															*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
															v344 = v329
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
															v352 = v344
															v360 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														}
														v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
														return l0
													}
												}
											}
										}
									} else {
										if v133 == v132 {
											v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v296 - v145
											v302 = l2 + int32(1)
											v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
											if base.Ui32(v302) <= base.Ui32(v303) {
												v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
												v352 = v305
												v360 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
												v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
												return l0
											} else {
												v309 = v302&int32(-8) + int32(8)
												if base.Ui32(v309) <= base.Ui32(v302) {
													v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
													return l0
												} else {
													v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
													v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
													if v313 == int32(1) {
														v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
														v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
														v318 = int32(16)
														v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
														mBase = m.M
														v323 = m.ExcPending
														if v323 != 0 {
															return int32(0)
														} else {
															if v322 != 0 {
																v344 = v322
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
																v352 = v344
																v360 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
															} else {
															}
															v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
															return l0
														}
													} else {
														v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
														v325 = int32(16)
														v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
														mBase = m.M
														v330 = m.ExcPending
														if v330 != 0 {
															return int32(0)
														} else {
															if v329 == int32(0) {
															} else {
																v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																if v334 != 0 {
																	if v334 != 0 {
																		v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																		base.MemoryCopy(m, v329, v335, v334)
																	} else {
																	}
																	v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																	v338 = v337
																} else {
																	v338 = int32(0)
																}
																v340 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
																v342 = int32(1)
																*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
																v344 = v329
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
																v352 = v344
																v360 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
															}
															v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
															return l0
														}
													}
												}
											}
										} else {
											v155 = v143 - v145
											if base.Ui32(v155) < base.Ui32(v135) {
												v158 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v155)), 0, 1))) = uint8(v158)
												v162 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
												v163 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
												v164 = v162 + v163
												v165 = v164 - v145
												v166 = v162 - v145
												if v166 == int32(0) {
												} else {
													if base.Ui32(v166) < base.Ui32(int32(16)) {
														v208 = v165
														v209 = v164
														v213 = v166
														v219 = v213 & int32(3)
														if v219 != 0 {
															v222 = v208
															v223 = v209
															v225 = v219
															for {
																v230 = int32(1)
																v231 = v222 - v230
																v233 = v223 - v230
																v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																v237 = v225 - v230
																if v237 != 0 {
																	v222 = v231
																	v223 = v233
																	v225 = v237
																	continue
																} else {
																	break
																}
																break
															}
															v238 = v231
															v239 = v233
															v243 = v213 & int32(-4)
														} else {
															v238 = v208
															v239 = v209
															v243 = v213
														}
														if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v248 = int32(4)
															v255 = v238 - v248
															v256 = v239 - v248
															v257 = v243
															for {
																v260 = int32(3)
																v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																v266 = int32(2)
																v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																v272 = int32(1)
																v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																v280 = int32(4)
																v285 = v257 - v280
																if v285 != 0 {
																	v255 = v255 - v280
																	v256 = v256 - v280
																	v257 = v285
																	continue
																} else {
																	break
																}
																break
															}
														}
													} else {
														if base.Ui32(int32(-16)) < base.Ui32(v165-v164) {
															v208 = v165
															v209 = v164
															v213 = v166
															v219 = v213 & int32(3)
															if v219 != 0 {
																v222 = v208
																v223 = v209
																v225 = v219
																for {
																	v230 = int32(1)
																	v231 = v222 - v230
																	v233 = v223 - v230
																	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																	v237 = v225 - v230
																	if v237 != 0 {
																		v222 = v231
																		v223 = v233
																		v225 = v237
																		continue
																	} else {
																		break
																	}
																	break
																}
																v238 = v231
																v239 = v233
																v243 = v213 & int32(-4)
															} else {
																v238 = v208
																v239 = v209
																v243 = v213
															}
															if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
															} else {
																v248 = int32(4)
																v255 = v238 - v248
																v256 = v239 - v248
																v257 = v243
																for {
																	v260 = int32(3)
																	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																	v266 = int32(2)
																	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																	v272 = int32(1)
																	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																	v280 = int32(4)
																	v285 = v257 - v280
																	if v285 != 0 {
																		v255 = v255 - v280
																		v256 = v256 - v280
																		v257 = v285
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														} else {
															v179 = int32(16)
															v186 = v166 & int32(-16)
															v192 = v164 - v179
															v193 = v165 - v179
															v196 = v186
															for {
																v197 = int32(0)
																v198, v198__h = base.Simd_p_fx119(m, v192, v197, v193)
																v201 = int32(16)
																v206 = v196 - v201
																if v206 != 0 {
																	v192 = v192 - v201
																	v193 = v193 - v201
																	v196 = v206
																	continue
																} else {
																	break
																}
																break
															}
															if v166 == v186 {
															} else {
																v208 = v165 - v186
																v209 = v164 - v186
																v213 = v166 & int32(15)
																v219 = v213 & int32(3)
																if v219 != 0 {
																	v222 = v208
																	v223 = v209
																	v225 = v219
																	for {
																		v230 = int32(1)
																		v231 = v222 - v230
																		v233 = v223 - v230
																		v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																		v237 = v225 - v230
																		if v237 != 0 {
																			v222 = v231
																			v223 = v233
																			v225 = v237
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v238 = v231
																	v239 = v233
																	v243 = v213 & int32(-4)
																} else {
																	v238 = v208
																	v239 = v209
																	v243 = v213
																}
																if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																} else {
																	v248 = int32(4)
																	v255 = v238 - v248
																	v256 = v239 - v248
																	v257 = v243
																	for {
																		v260 = int32(3)
																		v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																		v266 = int32(2)
																		v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																		v272 = int32(1)
																		v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																		v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																		v280 = int32(4)
																		v285 = v257 - v280
																		if v285 != 0 {
																			v255 = v255 - v280
																			v256 = v256 - v280
																			v257 = v285
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															}
														}
													}
												}
												v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
												*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v296 - v145
												v302 = l2 + int32(1)
												v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
												if base.Ui32(v302) <= base.Ui32(v303) {
													v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
													v352 = v305
													v360 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
													return l0
												} else {
													v309 = v302&int32(-8) + int32(8)
													if base.Ui32(v309) <= base.Ui32(v302) {
														v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
														return l0
													} else {
														v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
														v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
														if v313 == int32(1) {
															v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
															v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
															v318 = int32(16)
															v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
															mBase = m.M
															v323 = m.ExcPending
															if v323 != 0 {
																return int32(0)
															} else {
																if v322 != 0 {
																	v344 = v322
																	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
																	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
																	v352 = v344
																	v360 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
																} else {
																}
																v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
																return l0
															}
														} else {
															v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
															v325 = int32(16)
															v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
															mBase = m.M
															v330 = m.ExcPending
															if v330 != 0 {
																return int32(0)
															} else {
																if v329 == int32(0) {
																} else {
																	v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																	if v334 != 0 {
																		if v334 != 0 {
																			v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																			base.MemoryCopy(m, v329, v335, v334)
																		} else {
																		}
																		v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																		v338 = v337
																	} else {
																		v338 = int32(0)
																	}
																	v340 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
																	v342 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
																	v344 = v329
																	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
																	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
																	v352 = v344
																	v360 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
																}
																v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
																return l0
															}
														}
													}
												}
											} else {
												v160 = F__ZN13Binary_string18realloc_with_extraEm(m, v128, v155)
												mBase = m.M
												v161 = m.ExcPending
												if v161 != 0 {
													return int32(0)
												} else {
													if v160 != 0 {
													} else {
														v162 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
														v163 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
														v164 = v162 + v163
														v165 = v164 - v145
														v166 = v162 - v145
														if v166 == int32(0) {
														} else {
															if base.Ui32(v166) < base.Ui32(int32(16)) {
																v208 = v165
																v209 = v164
																v213 = v166
																v219 = v213 & int32(3)
																if v219 != 0 {
																	v222 = v208
																	v223 = v209
																	v225 = v219
																	for {
																		v230 = int32(1)
																		v231 = v222 - v230
																		v233 = v223 - v230
																		v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																		v237 = v225 - v230
																		if v237 != 0 {
																			v222 = v231
																			v223 = v233
																			v225 = v237
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v238 = v231
																	v239 = v233
																	v243 = v213 & int32(-4)
																} else {
																	v238 = v208
																	v239 = v209
																	v243 = v213
																}
																if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																} else {
																	v248 = int32(4)
																	v255 = v238 - v248
																	v256 = v239 - v248
																	v257 = v243
																	for {
																		v260 = int32(3)
																		v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																		v266 = int32(2)
																		v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																		v272 = int32(1)
																		v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																		v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																		v280 = int32(4)
																		v285 = v257 - v280
																		if v285 != 0 {
																			v255 = v255 - v280
																			v256 = v256 - v280
																			v257 = v285
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															} else {
																if base.Ui32(int32(-16)) < base.Ui32(v165-v164) {
																	v208 = v165
																	v209 = v164
																	v213 = v166
																	v219 = v213 & int32(3)
																	if v219 != 0 {
																		v222 = v208
																		v223 = v209
																		v225 = v219
																		for {
																			v230 = int32(1)
																			v231 = v222 - v230
																			v233 = v223 - v230
																			v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																			v237 = v225 - v230
																			if v237 != 0 {
																				v222 = v231
																				v223 = v233
																				v225 = v237
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v238 = v231
																		v239 = v233
																		v243 = v213 & int32(-4)
																	} else {
																		v238 = v208
																		v239 = v209
																		v243 = v213
																	}
																	if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																	} else {
																		v248 = int32(4)
																		v255 = v238 - v248
																		v256 = v239 - v248
																		v257 = v243
																		for {
																			v260 = int32(3)
																			v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																			v266 = int32(2)
																			v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																			v272 = int32(1)
																			v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																			v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																			v280 = int32(4)
																			v285 = v257 - v280
																			if v285 != 0 {
																				v255 = v255 - v280
																				v256 = v256 - v280
																				v257 = v285
																				continue
																			} else {
																				break
																			}
																			break
																		}
																	}
																} else {
																	v179 = int32(16)
																	v186 = v166 & int32(-16)
																	v192 = v164 - v179
																	v193 = v165 - v179
																	v196 = v186
																	for {
																		v197 = int32(0)
																		v198, v198__h = base.Simd_p_fx119(m, v192, v197, v193)
																		v201 = int32(16)
																		v206 = v196 - v201
																		if v206 != 0 {
																			v192 = v192 - v201
																			v193 = v193 - v201
																			v196 = v206
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	if v166 == v186 {
																	} else {
																		v208 = v165 - v186
																		v209 = v164 - v186
																		v213 = v166 & int32(15)
																		v219 = v213 & int32(3)
																		if v219 != 0 {
																			v222 = v208
																			v223 = v209
																			v225 = v219
																			for {
																				v230 = int32(1)
																				v231 = v222 - v230
																				v233 = v223 - v230
																				v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																				v237 = v225 - v230
																				if v237 != 0 {
																					v222 = v231
																					v223 = v233
																					v225 = v237
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v238 = v231
																			v239 = v233
																			v243 = v213 & int32(-4)
																		} else {
																			v238 = v208
																			v239 = v209
																			v243 = v213
																		}
																		if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																		} else {
																			v248 = int32(4)
																			v255 = v238 - v248
																			v256 = v239 - v248
																			v257 = v243
																			for {
																				v260 = int32(3)
																				v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																				v266 = int32(2)
																				v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																				v272 = int32(1)
																				v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																				v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																				v280 = int32(4)
																				v285 = v257 - v280
																				if v285 != 0 {
																					v255 = v255 - v280
																					v256 = v256 - v280
																					v257 = v285
																					continue
																				} else {
																					break
																				}
																				break
																			}
																		}
																	}
																}
															}
														}
														v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v296 - v145
													}
													v302 = l2 + int32(1)
													v303 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
													if base.Ui32(v302) <= base.Ui32(v303) {
														v305 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))))
														v352 = v305
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
														*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
														return l0
													} else {
														v309 = v302&int32(-8) + int32(8)
														if base.Ui32(v309) <= base.Ui32(v302) {
															v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
															return l0
														} else {
															v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
															v313 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)))
															if v313 == int32(1) {
																v316 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
																v318 = int32(16)
																v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
																mBase = m.M
																v323 = m.ExcPending
																if v323 != 0 {
																	return int32(0)
																} else {
																	if v322 != 0 {
																		v344 = v322
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
																		v352 = v344
																		v360 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
																	} else {
																	}
																	v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
																	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
																	return l0
																}
															} else {
																v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
																v325 = int32(16)
																v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
																mBase = m.M
																v330 = m.ExcPending
																if v330 != 0 {
																	return int32(0)
																} else {
																	if v329 == int32(0) {
																	} else {
																		v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																		if v334 != 0 {
																			if v334 != 0 {
																				v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
																				base.MemoryCopy(m, v329, v335, v334)
																			} else {
																			}
																			v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
																			v338 = v337
																		} else {
																			v338 = int32(0)
																		}
																		v340 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
																		v342 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = uint8(v342)
																		v344 = v329
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v309
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v344
																		v352 = v344
																		v360 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
																	}
																	v369 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
																	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v369
																	return l0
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
			} else {
				v30 = l2 + int32(1)
				if base.Ui32(v30) <= base.Ui32(v21) {
					v32 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
					v56 = v32
					v62 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+l2)), 0, 1))) = uint8(v62)
					return l1
				} else {
					v36 = v30&int32(-8) + int32(8)
					if base.Ui32(v36) <= base.Ui32(v30) {
						return l1
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
						v43 = int32(16)
						v47 = F_my_realloc(m, v41, v36, v42<<(uint(v43)%32)|v43)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v47 == int32(0) {
								return l1
							} else {
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12)) = v36
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4)) = v47
								v56 = v47
								v62 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+l2)), 0, 1))) = uint8(v62)
								return l1
							}
						}
					}
				}
			}
		}
	}
}
func F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	v5 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, l0, int32(1), l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v5 == int32(3) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	goto L5
L5:
	;
	goto L6
L6:
	;
	v16 = F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m, l0, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	return v16
L8:
	;
	if v16 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L11
L11:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-int32(6))), 0, 1))))
	if v24&int32(32) != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
}
func F__Z19fix_delay_key_writeP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397968, 0, 4)))
	switch v6 {
	case 0:
		v9 = int32(27397956)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397956, 0, 4)))
		*(*int32)(unsafe.Add(mBase, _consts[981])) = v11 & int32(-9)
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999641, 0, 1))) = uint8(v16)
		v37 = int32(0)
	case 1:
		v19 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999641, 0, 1))) = uint8(v19)
		v21 = int32(27397956)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397956, 0, 4)))
		*(*int32)(unsafe.Add(mBase, _consts[981])) = v23 & int32(-9)
		v37 = int32(1)
	case 2:
		v28 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999641, 0, 1))) = uint8(v28)
		v30 = int32(27397956)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397956, 0, 4)))
		*(*int32)(unsafe.Add(mBase, _consts[981])) = v32 | int32(8)
		v37 = int32(1)
	default:
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999641, 0, 1))))
		v37 = v8
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395705, 0, 1))) = uint8(v37)
	return int32(0)
}
func F__Z19get_default_definerP3THDP8LEX_USERb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	if l2 != 0 {
		v6 = v4 + int32(1297)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v9
		v19 = v6
	} else {
		v12 = v4 + int32(1041)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v12
		v15 = v4 + int32(12)
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l1)))) = v15
		v17 = F_strlen(m, v12)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v17
		v19 = v15
	}
	v21 = F_strlen(m, v19)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4)) = v21
	return
}
func F__Z19ha_close_connectionP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v8 = int32(7580)
	goto L1
L1:
	;
	v12 = l0 + v8
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return
L3:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = int32(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(36))), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v19 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v31 = v8 + int32(32)
	if v31 != int32(9628) {
		v8 = v31
		goto L1
	} else {
		goto L13
	}
L6:
	;
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	F_thd_set_ha_data(m, l0, v18, int32(0))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L9
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	goto L8
L11:
	;
	F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v13)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	goto L2
}
func F__Z19ibuf_upgrade_neededv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	v6 = m.G0
	v8 = v6 - int32(736)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if v11 != int32(6) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L4
L2:
	;
	v190 = int32(0)
	goto L3
L3:
	;
	m.G0 = v8 + int32(736)
	return v190
L4:
	;
	goto L7
L5:
	;
	v187 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+12))
	F__ZN5mtr_tD2Ev(m, v15)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L49
	} else {
		goto L51
	}
L6:
	;
	v178 = int32(m.ExcTag)
	v179 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F__ZN5mtr_tD2Ev(m, v15)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L49
	} else {
		goto L50
	}
L7:
	;
	v15 = v8 + int32(16)
	v16 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 688, 4))) = v16
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+160)) = v16
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v15))+24)) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+12)) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+20)) = v8 + int32(48)
	v31 = v8 + int32(180)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+176)) = v31
	v34 = v8 + int32(188)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+168)) = v34
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+164)) = v34
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+172)) = v31
	goto L10
L8:
	;
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+688)) = v38
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+160)) = v38
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v15))+4)) = uint16(v38)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15)))) = v38
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v15))+696)) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+16)) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 712, 4))) = v38
	v55 = v8 + int32(180)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+176)) = v55
	v58 = v8 + int32(188)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+168)) = v58
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+164)) = v58
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v15))+172)) = v55
	v62 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v15))+6)))
	v64 = v62 & int32(192)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v15))+6)) = uint8(v64)
	goto L11
L10:
	;
	goto L8
L11:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v15, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(0)
	v75 = F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m, int64(3), v15, v8+int32(12))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L6
	} else {
		goto L15
	}
L13:
	;
	F__ZN5mtr_t6commitEv(m, v15)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L6
	} else {
		goto L48
	}
L14:
	;
	F__Z15sql_print_errorPKcz(m, int32(8672369), int32(0))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L6
	} else {
		goto L47
	}
L15:
	;
	if v75 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v82 = F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m, int64(4), v15, v8+int32(12))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	if v82 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v88 = *(*int32)(unsafe.Add(mBase, _consts[1111]))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 192, 1))))
	if v89&int32(16) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v96 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v88))+132))
	if v96 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v98 = int32(24)
	goto L21
L21:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 168, 4)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 8)))
	if v100 == int64(-1) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v97 = int32(34)
	goto L24
L23:
	;
	v97 = int32(24)
	goto L24
L24:
	;
	v98 = v97
	goto L21
L25:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v110 = v107 - v98 - int32(8)
	v111 = int32(0)
	if v110 == v111 {
		v135 = v111
		goto L29
	} else {
		goto L30
	}
L26:
	;
	goto L27
L27:
	;
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 42, 1))))
	if v140 < int32(0) {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	if v135 == int32(0) {
		goto L13
	} else {
		goto L37
	}
L29:
	;
	goto L28
L30:
	;
	v116 = v99 + v98
	v117 = v105
	v118 = v110
	goto L31
L31:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v122 == v123 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v135 = v122 - v123
	goto L29
L33:
	;
	v125 = int32(1)
	v130 = v118 - v125
	if v130 != 0 {
		v116 = v116 + v125
		v117 = v117 + v125
		v118 = v130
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
	v135 = v111
	goto L29
L37:
	;
	goto L27
L38:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v154 != 0 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+12)) = int32(37)
	goto L14
L40:
	;
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(66))), 0, 8)))
	if v145 != int64(4294967295) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v148 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v99))+24)))
	if v148 == int32(48965) {
		goto L38
	} else {
		goto L42
	}
L42:
	;
	goto L39
L43:
	;
	F__Z15sql_print_errorPKcz(m, int32(8534215), int32(0))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L6
	} else {
		goto L46
	}
L44:
	;
	v161 = int32(1000)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+12)) = v161
	goto L13
L46:
	;
	v161 = int32(54)
	goto L45
L47:
	;
	goto L13
L48:
	;
	goto L5
L49:
	;
	return int32(0)
L50:
	;
	{
		m.ExcTag = uint32(v178)
		m.ExcVals[0] = uint64(v179)
		m.ExcPending = 1
	}
	goto L49
L51:
	;
	v190 = v187
	goto L3
}
func F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v15 int32
	_ = v15
	var v19 int64
	_ = v19
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10332, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[928]))) = v15 + int32(1)
	v19 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[679])))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(24))), 0, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 8))) = v19
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398368, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v27
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+4)) = l2
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v11)))) = int32(8573956)
	v33 = F_my_snprintf(m, v14, v13, int32(8421948), v11)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4)) = v33
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
		if v37 != 0 {
			v38 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522056, 0, 4)))
			v46 = int32(0)
			for {
				v48 = v38 + v46
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
				v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v49)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, uint64(uint32(v48)))) = uint8(v51)
				if v51 != 0 {
					v46 = v46 + int32(1)
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		m.G0 = v11 + int32(32)
		return
	}
}
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v5&int32(32) != 0 {
		v13 = int32(1)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
		v13 = base.B2i32(v8&int32(2) == int32(0))
	}
	v14 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m, l0, l1, v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		return v14
	}
}
func F__Z19resolve_engine_listP3THDPKcmbb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v181 int32
	_ = v181
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(560)
	m.G0 = v14
	v16 = l0 + l1
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = l0
	v23 = v3
	goto L4
L2:
	;
	v46 = v3
	goto L3
L3:
	;
	v54 = v46<<(uint(int32(2))%32) + int32(4)
	v56 = F_my_malloc(m, v54, int32(48))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v28 != int32(44) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v46 = v36
	goto L3
L6:
	;
	v32 = v19 + int32(1)
	if v32 != v16 {
		v19 = v32
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v34 = v19
	goto L8
L8:
	;
	v35 = int32(1)
	v36 = v23 + v35
	v38 = v34 + v35
	if base.Ui32(v38) < base.Ui32(v16) {
		v19 = v38
		v23 = v36
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v34 = v16
	goto L8
L10:
	;
	goto L5
L11:
	;
	m.G0 = v14 + int32(560)
	return v181
L12:
	;
	return int32(0)
L13:
	;
	if v56 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v54
	v63 = int32(0)
	F_my_error(m, int32(1037), v63, v14)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if l1 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v181 = v63
	goto L11
L18:
	;
	v181 = v56
	goto L11
L19:
	;
	v70 = l0
	v75 = v3
	goto L20
L20:
	;
	v83 = v70
	goto L23
L21:
	;
	goto L18
L22:
	;
	if base.Ui32(v46) <= base.Ui32(v75) {
		goto L18
	} else {
		goto L27
	}
L23:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v92 == int32(44) {
		v98 = v83
		goto L22
	} else {
		goto L25
	}
L24:
	;
	v98 = v16
	goto L22
L25:
	;
	v96 = v83 + int32(1)
	if v96 != v16 {
		v83 = v96
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 552, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 556, 4))) = v98 - v70
	v103 = int32(0)
	v107 = F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m, v103, v14+int32(552), v103)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L12
	} else {
		goto L31
	}
L28:
	;
	v166 = v98 + int32(1)
	if base.Ui32(v166) < base.Ui32(v16) {
		v70 = v166
		v75 = v159
		goto L20
	} else {
		goto L43
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v75<<(uint(int32(2))%32))), 0, 4))) = v107
	v159 = v75 + int32(1)
	goto L28
L30:
	;
	v114 = v56
	v115 = v75
	goto L36
L31:
	;
	if v107 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if v75 == int32(0) {
		goto L29
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v159 = v75
	goto L28
L35:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4)))
	goto L30
L36:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(36))), 0, 4)))
	if v113 != v128 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v107)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L12
	} else {
		goto L42
	}
L38:
	;
	v133 = v115 - int32(1)
	if v133 != 0 {
		v114 = v114 + int32(4)
		v115 = v133
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	goto L29
L42:
	;
	v159 = v75
	goto L28
L43:
	;
	goto L21
}
func F__Z19rtr_page_get_fatherP5mtr_tP9btr_cur_tS2_P9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v5 = int32(0)
	v9 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v5, int32(100), v5)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v9))+12)) = int64(16)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9)))) = int32(1)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8)) = v9
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+4)) = v9
	goto L5
L4:
	;
	goto L5
L5:
	;
	v21 = F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m, v9, l1, l2, l3, l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v27 = v23
	goto L10
L8:
	;
	goto L9
L9:
	;
	return base.B2i32(v21 != int32(0))
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v9, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	if v29 != 0 {
		v27 = v29
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
}
func F__Z19send_variant_2_listP11st_mem_rootP8ProtocolP4ListI6StringEPKcPS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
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
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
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
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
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
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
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
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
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
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v14 = F_alloc_root(m, l0, v11<<(uint(int32(2))%32))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))+8))
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	return int32(-1)
L4:
	;
	return int32(0)
L5:
	;
	v191 = v14
	v193 = v20
	goto L36
L6:
	;
	v19 = int32(2)
	v20 = v18 << (uint(v19) % 32)
	v22 = v20 - int32(4)
	v28 = (int32(base.Ui32(v22)>>(uint(v19)%32)) + int32(1)) & int32(7)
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
	F_my_qsort(m, v14, int32(0), int32(4), int32(10914))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L1
	} else {
		goto L35
	}
L9:
	;
	v31 = v14
	v36 = l2
	v38 = v28 << (uint(int32(2)) % 32)
	goto L12
L10:
	;
	v48 = v14
	v53 = l2
	goto L11
L11:
	;
	if base.Ui32(int32(28)) <= base.Ui32(v22) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v42
	v44 = int32(4)
	v45 = v31 + v44
	v47 = v38 - v44
	if v47 != 0 {
		v31 = v45
		v36 = v41
		v38 = v47
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v48 = v45
	v53 = v41
	goto L11
L14:
	;
	goto L13
L15:
	;
	v61 = v48
	v66 = v53
	goto L18
L16:
	;
	goto L17
L17:
	;
	v122 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))+8))
	F_my_qsort(m, v14, v122, int32(4), int32(10914))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L1
	} else {
		goto L21
	}
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v72
	v76 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v71))))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(4))), 0, 4))) = v77
	v81 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v76))))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(8))), 0, 4))) = v82
	v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v81))))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(12))), 0, 4))) = v87
	v91 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v86))))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(16))), 0, 4))) = v92
	v96 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v91))))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(20))), 0, 4))) = v97
	v101 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(24))), 0, 4))) = v102
	v106 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v101))))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(28))), 0, 4))) = v107
	v110 = v61 + int32(32)
	if v110 != v14+v20 {
		v61 = v110
		v66 = v106
		goto L18
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	goto L19
L21:
	;
	if l4 == int32(0) {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v135 = v14
	v137 = v20
	goto L23
L23:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 56, 4)))
	m.T0[v140].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L4
L25:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l4))))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 2488, 4)))
	goto L26
L26:
	;
	v148 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 84, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v143, v144, v145, v147)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v152))))
	v156 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+32))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2488, 4)))
	goto L28
L28:
	;
	v158 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 84, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v153, v154, v155, v157)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v164 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+32))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2488, 4)))
	goto L30
L30:
	;
	v166 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 84, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l3, int32(1), int32(18522012), v165)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v170 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 40, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	if v172 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	v174 = int32(4)
	v177 = v137 - v174
	if v177 != 0 {
		v135 = v135 + v174
		v137 = v177
		goto L23
	} else {
		goto L34
	}
L34:
	;
	goto L24
L35:
	;
	return int32(0)
L36:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 56, 4)))
	m.T0[v196].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L1
	} else {
		goto L38
	}
L37:
	;
	goto L4
L38:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v199))))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 2488, 4)))
	goto L39
L39:
	;
	v205 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 84, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v200, v201, v202, v204)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v211 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+32))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 2488, 4)))
	goto L41
L41:
	;
	v213 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 84, 4)))
	v215 = m.T0[v214].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l3, int32(1), int32(18522012), v212)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v217 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 40, 4)))
	v219 = m.T0[v218].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	if v219 != 0 {
		goto L3
	} else {
		goto L44
	}
L44:
	;
	v221 = int32(4)
	v224 = v193 - v221
	if v224 != 0 {
		v191 = v191 + v221
		v193 = v224
		goto L36
	} else {
		goto L45
	}
L45:
	;
	goto L37
}
func F__Z19simple_remove_constP8st_orderP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v3 = int32(0)
	if l0 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l0
L2:
	;
	goto L3
L3:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return l0
L5:
	;
	goto L6
L6:
	;
	v11 = l0
	v13 = v3
	v14 = v3
	goto L7
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = int32(0)
	v19 = F__Z25const_expression_in_whereP4ItemS0_P5FieldPS0_(m, l1, v16, v17, v17)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v27 != 0 {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	return int32(0)
L10:
	;
	if v19 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v14 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v27 = v13
	v28 = v14
	goto L13
L13:
	;
	v29 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v11))))
	if v29 != 0 {
		v11 = v29
		v13 = v27
		v14 = v28
		goto L7
	} else {
		goto L20
	}
L14:
	;
	v25 = v14
	goto L16
L15:
	;
	v25 = v11
	goto L16
L16:
	;
	if v13 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v11
	goto L19
L18:
	;
	goto L19
L19:
	;
	v27 = v11
	v28 = v25
	goto L13
L20:
	;
	goto L8
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(0)
	goto L23
L22:
	;
	goto L23
L23:
	;
	return v28
}
